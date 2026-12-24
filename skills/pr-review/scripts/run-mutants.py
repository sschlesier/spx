#!/usr/bin/env python3
"""Apply each mutant from a list to a worktree, run its test command, and report the result.

usage: run-mutants.py <mutants.json> <worktree> [--timeout <seconds>]

The list is a JSON array of objects with `file` (relative to the worktree), `old`, `new`
and `test` (a shell command run in the worktree). A mutant is applied by replacing `old`,
which must occur exactly once in the file, with `new`.

Prints one line per mutant, `<n> <status> <file>`, where status is one of:
  killed         the test command failed
  survived       the test command passed
  compile-error  the test command exited 125 (the mutant did not build) or was killed by
                 a signal, directly or as the shell's 128+n for a crash signal (SIGILL,
                 SIGABRT, SIGFPE, SIGBUS, SIGKILL, SIGSEGV): no test verdict
  not-applied    `old` was not found exactly once, a field was missing, or the file
                 could not be read or lies outside the worktree
  timed-out      the test command ran past --timeout (default 300 seconds)
The last line counts each status. Mutants run serially. The file is restored after each
mutant, also on interrupt. Before the file is changed its original is journaled in the
system temp directory; if the runner is killed beyond catching (SIGKILL), the next run on
that worktree restores the file first. Exits 0 when every mutant ran, 2 on bad arguments or an
unreadable list.
"""
import base64
import hashlib
import json
import os
import signal
import subprocess
import sys
import tempfile

STATUSES = ("killed", "survived", "compile-error", "not-applied", "timed-out")
COMPILE_ERROR_EXIT = 125
# A shell reports a child killed by signal n as exit 128+n.
CRASH_SIGNALS = (signal.SIGILL, signal.SIGABRT, signal.SIGFPE, signal.SIGBUS,
                 signal.SIGKILL, signal.SIGSEGV)
SHELL_CRASH_EXITS = frozenset(128 + int(s) for s in CRASH_SIGNALS)
DEFAULT_TIMEOUT = 300


class Interrupted(Exception):
    pass


def usage(message):
    print(f"run-mutants: {message}", file=sys.stderr)
    print("usage: run-mutants.py <mutants.json> <worktree> [--timeout <seconds>]", file=sys.stderr)
    sys.exit(2)


def parse_args(argv):
    timeout = DEFAULT_TIMEOUT
    positional = []
    i = 0
    while i < len(argv):
        arg = argv[i]
        if arg == "--timeout" or arg.startswith("--timeout="):
            if arg == "--timeout":
                i += 1
                value = argv[i] if i < len(argv) else ""
            else:
                value = arg.split("=", 1)[1]
            try:
                timeout = float(value)
            except ValueError:
                usage(f"--timeout needs a number of seconds, got {value!r}")
            if timeout <= 0:
                usage("--timeout must be positive")
        elif arg.startswith("-"):
            usage(f"unknown flag {arg}")
        else:
            positional.append(arg)
        i += 1
    if len(positional) != 2:
        usage("need a mutant list and a worktree path")
    return positional[0], positional[1], timeout


def load_list(path):
    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
    except (OSError, ValueError) as e:
        usage(f"cannot read mutant list {path}: {e}")
    if not isinstance(data, list):
        usage("the mutant list must be a JSON array")
    return data


def fields(mutant):
    """Return (file, old, new, test), or None when the entry cannot be applied."""
    if not isinstance(mutant, dict):
        return None
    values = []
    for key in ("file", "old", "new", "test"):
        v = mutant.get(key)
        if not isinstance(v, str) or (key in ("file", "old", "test") and v == ""):
            return None
        values.append(v)
    return tuple(values)


def inside(root, path):
    root = os.path.realpath(root)
    path = os.path.realpath(path)
    return path == root or path.startswith(root + os.sep)


def run_test(command, cwd, timeout):
    proc = subprocess.Popen(command, shell=True, cwd=cwd, stdin=subprocess.DEVNULL,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                            start_new_session=True)
    try:
        code = proc.wait(timeout=timeout)
    except subprocess.TimeoutExpired:
        kill_group(proc)
        return "timed-out"
    except BaseException:
        kill_group(proc)
        raise
    if code == COMPILE_ERROR_EXIT or code < 0 or code in SHELL_CRASH_EXITS:
        return "compile-error"
    return "survived" if code == 0 else "killed"


def kill_group(proc):
    try:
        os.killpg(proc.pid, signal.SIGKILL)
    except OSError:
        pass
    proc.wait()


def journal_path(worktree):
    key = hashlib.sha256(os.path.realpath(worktree).encode()).hexdigest()[:16]
    return os.path.join(tempfile.gettempdir(), f"run-mutants-{key}.json")


def recover(worktree):
    """Restore a file left mutated by a runner that was killed beyond catching."""
    journal = journal_path(worktree)
    try:
        with open(journal, encoding="utf-8") as f:
            entry = json.load(f)
        with open(entry["path"], "wb") as f:
            f.write(base64.b64decode(entry["original"]))
    except FileNotFoundError:
        return
    except (OSError, ValueError, KeyError) as e:
        print(f"run-mutants: cannot recover from {journal}: {e}", file=sys.stderr)
        return
    os.remove(journal)
    print(f"run-mutants: restored {entry['path']} left mutated by an earlier run", file=sys.stderr)


def run_mutant(mutant, worktree, timeout):
    parts = fields(mutant)
    if parts is None:
        return "not-applied", str(mutant.get("file", "?")) if isinstance(mutant, dict) else "?"
    file, old, new, test = parts
    path = os.path.join(worktree, file)
    if not inside(worktree, path):
        return "not-applied", file
    try:
        with open(path, "rb") as f:
            original = f.read()
        text = original.decode("utf-8")
    except (OSError, UnicodeDecodeError):
        return "not-applied", file
    if text.count(old) != 1:
        return "not-applied", file
    journal = journal_path(worktree)
    with open(journal, "w", encoding="utf-8") as f:
        json.dump({"path": path, "original": base64.b64encode(original).decode()}, f)
    try:
        with open(path, "wb") as f:
            f.write(text.replace(old, new).encode("utf-8"))
        return run_test(test, worktree, timeout), file
    finally:
        with open(path, "wb") as f:
            f.write(original)
        os.remove(journal)


def on_signal(signum, frame):
    raise Interrupted(signum)


def main(argv):
    list_path, worktree, timeout = parse_args(argv)
    mutants = load_list(list_path)
    if not os.path.isdir(worktree):
        usage(f"worktree {worktree} is not a directory")
    recover(worktree)
    signal.signal(signal.SIGTERM, on_signal)
    signal.signal(signal.SIGHUP, on_signal)
    counts = {s: 0 for s in STATUSES}
    try:
        for n, mutant in enumerate(mutants, 1):
            status, file = run_mutant(mutant, worktree, timeout)
            counts[status] += 1
            print(f"{n} {status} {file}", flush=True)
    except (KeyboardInterrupt, Interrupted):
        print("run-mutants: interrupted; the mutated file was restored", file=sys.stderr)
        return 130
    print(" ".join(f"{s}={counts[s]}" for s in STATUSES), flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
