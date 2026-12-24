"""Tests for run-mutants.py. Run with: python3 -m unittest (from this directory)."""
import importlib.util
import json
import os
import signal
import subprocess
import sys
import tempfile
import time
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
RUNNER = os.path.join(HERE, "run-mutants.py")

# The fake test command reads target.txt: "bad" fails, "build" exits 125, "hang" sleeps.
FAKE = ("if grep -q hang target.txt; then sleep 30; "
        "elif grep -q build target.txt; then exit 125; "
        "elif grep -q bad target.txt; then exit 1; fi")


class RunnerTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.wt = os.path.join(self.tmp.name, "wt")
        os.mkdir(self.wt)
        self.target = os.path.join(self.wt, "target.txt")
        self.write("good once\n")

    def write(self, text):
        with open(self.target, "w") as f:
            f.write(text)

    def read(self):
        with open(self.target) as f:
            return f.read()

    def mutant(self, old="good", new="bad", test=FAKE, **kw):
        m = {"file": "target.txt", "old": old, "new": new, "test": test}
        m.update(kw)
        return m

    def run_runner(self, mutants, *flags):
        lst = os.path.join(self.tmp.name, "list.json")
        with open(lst, "w") as f:
            json.dump(mutants, f)
        return subprocess.run([sys.executable, RUNNER, lst, self.wt, *flags],
                              capture_output=True, text=True, timeout=60)

    def statuses(self, r):
        lines = r.stdout.strip().splitlines()
        return [l.split()[1] for l in lines[:-1]], lines[-1]

    def test_each_status(self):
        r = self.run_runner([
            self.mutant(new="bad"),                 # killed
            self.mutant(new="fine"),                # survived
            self.mutant(new="build"),               # compile-error
            self.mutant(old="absent"),              # not-applied
            self.mutant(new="hang"),                # timed-out
        ], "--timeout", "1")
        self.assertEqual(r.returncode, 0, r.stderr)
        got, summary = self.statuses(r)
        self.assertEqual(got, ["killed", "survived", "compile-error", "not-applied", "timed-out"])
        self.assertEqual(summary, "killed=1 survived=1 compile-error=1 not-applied=1 timed-out=1")
        self.assertEqual(self.read(), "good once\n")

    def test_old_text_found_twice_is_not_applied(self):
        self.write("good good\n")
        got, _ = self.statuses(self.run_runner([self.mutant()]))
        self.assertEqual(got, ["not-applied"])
        self.assertEqual(self.read(), "good good\n")

    def test_missing_field_and_bad_file_are_not_applied(self):
        m = self.mutant()
        del m["new"]
        got, summary = self.statuses(self.run_runner([
            m, self.mutant(file="nope.txt"), self.mutant(file="../escape.txt"), "junk"]))
        self.assertEqual(got, ["not-applied"] * 4)
        self.assertTrue(summary.endswith("not-applied=4 timed-out=0"))

    def test_timeout_is_not_killed_and_kills_the_process_group(self):
        marker = os.path.join(self.tmp.name, "marker")
        test = f"(sleep 3; touch {marker}) & sleep 30"
        start = time.time()
        got, _ = self.statuses(self.run_runner([self.mutant(test=test)], "--timeout", "1"))
        self.assertEqual(got, ["timed-out"])
        self.assertLess(time.time() - start, 10)
        time.sleep(3.5)
        self.assertFalse(os.path.exists(marker))

    def test_exit_125_is_compile_error_and_other_failures_are_killed(self):
        got, _ = self.statuses(self.run_runner([
            self.mutant(test="exit 125"), self.mutant(test="exit 124"), self.mutant(test="exit 126")]))
        self.assertEqual(got, ["compile-error", "killed", "killed"])

    def test_command_killed_by_a_signal_is_compile_error(self):
        got, _ = self.statuses(self.run_runner([self.mutant(test="kill -SEGV $$")]))
        self.assertEqual(got, ["compile-error"])

    def test_signal_killing_a_child_of_the_shell_is_compile_error(self):
        got, _ = self.statuses(self.run_runner([
            self.mutant(test="true && sh -c 'kill -SEGV $$'"),
            self.mutant(test="true && sh -c 'kill -KILL $$'"),
            self.mutant(test="true && exit 1")]))
        self.assertEqual(got, ["compile-error", "compile-error", "killed"])

    def journals(self):
        mod = importlib.util.spec_from_file_location("rm", RUNNER)
        m = importlib.util.module_from_spec(mod)
        mod.loader.exec_module(m)
        return m.journal_path(self.wt)

    def test_journal_is_gone_after_a_run_and_a_second_recovery_is_a_noop(self):
        journal = self.journals()
        self.run_runner([self.mutant(new="bad")])
        self.assertFalse(os.path.exists(journal))
        with open(journal, "w") as f:
            json.dump({"path": self.target, "original": "b2xk"}, f)  # "old"
        r = self.run_runner([])
        self.assertIn("restored", r.stderr)
        self.assertEqual(self.read(), "old")
        self.assertFalse(os.path.exists(journal))
        self.write("edited later\n")
        r = self.run_runner([])
        self.assertNotIn("restored", r.stderr)
        self.assertEqual(self.read(), "edited later\n")

    def test_sigkilled_runner_is_recovered_by_the_next_run(self):
        lst = os.path.join(self.tmp.name, "list.json")
        with open(lst, "w") as f:
            json.dump([self.mutant(new="hang", test="sleep 3")], f)
        p = subprocess.Popen([sys.executable, RUNNER, lst, self.wt],
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        deadline = time.time() + 10
        while "hang" not in self.read() and time.time() < deadline:
            time.sleep(0.05)
        p.kill()
        p.communicate(timeout=20)
        self.assertIn("hang", self.read())
        r = self.run_runner([])
        self.assertEqual(self.read(), "good once\n")
        self.assertIn("restored", r.stderr)

    def test_file_restored_byte_for_byte(self):
        with open(self.target, "wb") as f:
            f.write(b"good\r\nline\r\n")
        self.run_runner([self.mutant(new="bad")])
        with open(self.target, "rb") as f:
            self.assertEqual(f.read(), b"good\r\nline\r\n")

    def test_interrupt_restores_the_file(self):
        lst = os.path.join(self.tmp.name, "list.json")
        with open(lst, "w") as f:
            json.dump([self.mutant(new="hang", test=FAKE)], f)
        p = subprocess.Popen([sys.executable, RUNNER, lst, self.wt],
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        deadline = time.time() + 10
        while "hang" not in self.read() and time.time() < deadline:
            time.sleep(0.05)
        self.assertIn("hang", self.read())
        p.send_signal(signal.SIGTERM)
        p.communicate(timeout=20)
        self.assertEqual(self.read(), "good once\n")
        self.assertEqual(p.returncode, 130)

    def test_bad_arguments_and_unreadable_list_exit_2(self):
        for args in ([], ["only-one"], ["a", "b", "--timeout", "x"], ["a", "b", "--nope"],
                     [os.path.join(self.tmp.name, "missing.json"), self.wt]):
            r = subprocess.run([sys.executable, RUNNER, *args], capture_output=True, text=True)
            self.assertEqual(r.returncode, 2, args)
        bad = os.path.join(self.tmp.name, "bad.json")
        with open(bad, "w") as f:
            f.write("{not json")
        r = subprocess.run([sys.executable, RUNNER, bad, self.wt], capture_output=True, text=True)
        self.assertEqual(r.returncode, 2)

    def load_module(self):
        spec = importlib.util.spec_from_file_location("run_mutants", RUNNER)
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        return mod

    def test_default_timeout_is_300_seconds(self):
        mod = self.load_module()
        self.assertEqual(mod.parse_args(["a", "b"])[2], 300)
        self.assertEqual(mod.parse_args(["a", "b", "--timeout", "7"])[2], 7)

    def test_file_outside_the_worktree_is_not_applied(self):
        outside = os.path.join(self.tmp.name, "wt-sibling")
        os.mkdir(outside)
        with open(os.path.join(outside, "x.txt"), "w") as f:
            f.write("good")
        got, _ = self.statuses(self.run_runner([
            self.mutant(file="../wt-sibling/x.txt"), self.mutant(file="../wt-sibling")]))
        self.assertEqual(got, ["not-applied", "not-applied"])
        with open(os.path.join(outside, "x.txt")) as f:
            self.assertEqual(f.read(), "good")

    def test_timeout_must_be_positive_and_extra_arguments_are_refused(self):
        for args in (["--timeout", "0"], ["--timeout=-1"], ["extra"]):
            lst = os.path.join(self.tmp.name, "list.json")
            with open(lst, "w") as f:
                f.write("[]")
            r = subprocess.run([sys.executable, RUNNER, lst, self.wt, *args],
                               capture_output=True, text=True)
            self.assertEqual(r.returncode, 2, args)

    def test_empty_new_text_deletes_the_old_text(self):
        got, _ = self.statuses(self.run_runner([
            self.mutant(old="good once\n", new="", test="test -s target.txt")]))
        self.assertEqual(got, ["killed"])

    def test_empty_list_prints_zero_counts(self):
        r = self.run_runner([])
        self.assertEqual(r.returncode, 0)
        self.assertEqual(r.stdout.strip(), "killed=0 survived=0 compile-error=0 not-applied=0 timed-out=0")


if __name__ == "__main__":
    unittest.main()
