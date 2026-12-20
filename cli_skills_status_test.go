package main

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func statusStub(fsys fstest.MapFS, target string) result {
	var stdout, stderr bytes.Buffer
	in := skillInstaller{fsys: fsys, target: target, version: "v"}
	code := in.status(env{stdout: &stdout, stderr: &stderr})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func TestSkillsStatusStates(t *testing.T) {
	installed := stubSkills(map[string]string{"skills/a/more.md": "more"})
	for name, c := range map[string]struct {
		change func(dir, elsewhere string) error
		state  string
	}{
		"untouched": {func(string, string) error { return nil }, "current"},
		"edited": {func(dir, _ string) error {
			return os.WriteFile(filepath.Join(dir, "more.md"), []byte("mine"), 0o644)
		}, "modified"},
		"added": {func(dir, _ string) error {
			return os.WriteFile(filepath.Join(dir, "mine.md"), []byte("mine"), 0o644)
		}, "modified"},
		"removed":   {func(dir, _ string) error { return os.Remove(filepath.Join(dir, "more.md")) }, "modified"},
		"no record": {func(dir, _ string) error { return os.Remove(filepath.Join(dir, skillRecordName)) }, "foreign"},
		"a file": {func(dir, _ string) error {
			return errors.Join(os.RemoveAll(dir), os.WriteFile(dir, []byte("mine"), 0o644))
		}, "foreign"},
		"a symlink to an install": {func(dir, elsewhere string) error {
			moved := filepath.Join(elsewhere, "a")
			return errors.Join(os.Rename(dir, moved), os.Symlink(moved, dir))
		}, "foreign"},
		"gone": {func(dir, _ string) error { return os.RemoveAll(dir) }, "missing"},
	} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			wantResult(t, installStub(installed, target, false), 0, "a\tinstalled\nb\tinstalled\n")
			if err := c.change(filepath.Join(target, "a"), t.TempDir()); err != nil {
				t.Fatal(err)
			}
			before := tree(t, target)
			code := 3
			if c.state == "current" {
				code = 0
			}
			wantResult(t, statusStub(installed, target), code, "a\t"+c.state+"\nb\tcurrent\n")
			if after := tree(t, target); !maps.Equal(after, before) {
				t.Errorf("status changed the target: %v, was %v", after, before)
			}
		})
	}
}

// The version is the same on both sides, so only content can tell the sets apart.
func TestSkillsStatusOutdatedByContent(t *testing.T) {
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	newer := stubSkills(map[string]string{"skills/b/added.md": "added"})
	wantResult(t, statusStub(newer, target), 3, "a\tcurrent\nb\toutdated\n")
}

func TestSkillsStatusOfTwoTargets(t *testing.T) {
	fsys := stubSkills(map[string]string{"skills/a/doc.md": "{{skill_dir}}"})
	first, second := t.TempDir(), t.TempDir()
	for _, target := range []string{first, second} {
		wantResult(t, installStub(fsys, target, false), 0, "a\tinstalled\nb\tinstalled\n")
	}
	for _, target := range []string{first, second} {
		wantResult(t, statusStub(fsys, target), 0, "a\tcurrent\nb\tcurrent\n")
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(first, moved); err != nil {
		t.Fatal(err)
	}
	wantResult(t, statusStub(fsys, moved), 3, "a\toutdated\nb\tcurrent\n")
}

func TestSkillsStatusUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	for name, state := range map[string]string{"SKILL.md": "modified", skillRecordName: "foreign"} {
		target := t.TempDir()
		wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
		if err := os.Chmod(filepath.Join(target, "a", name), 0); err != nil {
			t.Fatal(err)
		}
		r := statusStub(stubSkills(nil), target)
		wantResult(t, r, 3, "a\t"+state+"\nb\tcurrent\n")
		if !strings.Contains(r.stderr, "can't be read: ") {
			t.Errorf("%s: stderr = %q", name, r.stderr)
		}
	}
}

func TestSkillsStatusCommand(t *testing.T) {
	t.Setenv("AGENT_SPECS_DIR", filepath.Join(t.TempDir(), "nope"))
	t.Setenv("PATH", t.TempDir())
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)

	wantResult(t, runCLI(t, dir, "skills", "status", "--target", "~/s"), 3, allShipped("missing"))
	if got := len(tree(t, home)) + len(tree(t, dir)); got != 0 {
		t.Errorf("status wrote %d entries", got)
	}
	for arg, installAt := range map[string]string{"~/s": filepath.Join(home, "s"), "rel": filepath.Join(dir, "rel")} {
		wantResult(t, runCLI(t, t.TempDir(), "skills", "install", "--target", installAt), 0, allShipped("installed"))
		wantResult(t, runCLI(t, dir, "skills", "status", "--target="+arg), 0, allShipped("current"))
	}
	for _, args := range [][]string{
		{}, {"--target"}, {"--target="}, {"--target", "x", "y"}, {"--target", "x", "--force"},
		{"--target", "--force"}, {"--target", "a\nb"},
	} {
		r := runCLI(t, dir, append([]string{"skills", "status"}, args...)...)
		if r.code != 2 || r.stdout != "" || !strings.HasSuffix(r.stderr, skillsCommand.Usage+"\n") {
			t.Errorf("%q: code=%d stdout=%q stderr=%q", args, r.code, r.stdout, r.stderr)
		}
	}
}

func uninstallStub(target string, force bool) result {
	var stdout, stderr bytes.Buffer
	in := skillInstaller{fsys: stubSkills(nil), target: target, version: "v", force: force}
	code := in.uninstall(env{stdout: &stdout, stderr: &stderr})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func TestSkillsUninstallLeavesSiblings(t *testing.T) {
	t.Setenv("AGENT_SPECS_DIR", filepath.Join(t.TempDir(), "nope"))
	t.Setenv("PATH", t.TempDir())
	target := t.TempDir()
	writeFixture(t, filepath.Join(target, "notes.md"), "mine")
	writeFixture(t, filepath.Join(target, "other-skill", "SKILL.md"), "mine")
	before := tree(t, target)
	run := func(sub string) result {
		return runCLI(t, t.TempDir(), "skills", sub, "--target", target)
	}

	wantResult(t, run("install"), 0, allShipped("installed"))
	wantResult(t, run("status"), 0, allShipped("current"))
	wantResult(t, run("uninstall"), 0, allShipped("removed"))
	wantResult(t, run("status"), 3, allShipped("missing"))
	wantResult(t, run("uninstall"), 0, allShipped("missing"))
	after := tree(t, target)
	if len(after) != len(before) {
		t.Errorf("after uninstall: %v, want %v", after, before)
	}
	for p, was := range before {
		if after[p] != was {
			t.Errorf("%s changed", p)
		}
	}
}

func TestSkillsUninstallOutdated(t *testing.T) {
	target := t.TempDir()
	older := stubSkills(map[string]string{"skills/a/old.md": "old"})
	wantResult(t, installStub(older, target, false), 0, "a\tinstalled\nb\tinstalled\n")
	wantResult(t, uninstallStub(target, false), 0, "a\tremoved\nb\tremoved\n")
	if got := tree(t, target); len(got) != 0 {
		t.Errorf("left %v", got)
	}
}

func TestSkillsUninstallRefusesWithoutForce(t *testing.T) {
	elsewhere := t.TempDir()
	writeFixture(t, filepath.Join(elsewhere, "SKILL.md"), "mine")
	for name, change := range map[string]func(dir string) error{
		"modified": func(dir string) error { return os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("mine"), 0o644) },
		"foreign":  func(dir string) error { return os.Remove(filepath.Join(dir, skillRecordName)) },
		"symlink":  func(dir string) error { return errors.Join(os.RemoveAll(dir), os.Symlink(elsewhere, dir)) },
	} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
			if err := change(filepath.Join(target, "a")); err != nil {
				t.Fatal(err)
			}
			before := tree(t, target)

			r := uninstallStub(target, false)
			wantResult(t, r, 3, "a\trefused\nb\tremoved\n")
			if !strings.Contains(r.stderr, filepath.Join(target, "a")+": ") || !strings.Contains(r.stderr, "--force removes it") {
				t.Errorf("stderr = %q", r.stderr)
			}
			for p, was := range tree(t, target) {
				if before[p] != was {
					t.Errorf("%s changed", p)
				}
			}
			if _, err := os.Lstat(filepath.Join(target, "a")); err != nil {
				t.Fatal("refused skill removed:", err)
			}

			wantResult(t, uninstallStub(target, true), 0, "a\tremoved\nb\tmissing\n")
			if got := tree(t, target); len(got) != 0 {
				t.Errorf("after --force: %v", got)
			}
			if got := tree(t, elsewhere); len(got) != 1 || got["SKILL.md"] != "mine" {
				t.Errorf("--force changed what a symlink pointed to: %v", got)
			}
		})
	}
}

func TestSkillsUninstallCommandArguments(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{}, {"--force"}, {"--target", "--force"}, {"--target="}, {"--target", "a\nb"}} {
		r := runCLI(t, dir, append([]string{"skills", "uninstall"}, args...)...)
		if r.code != 2 || r.stdout != "" || !strings.HasSuffix(r.stderr, skillsCommand.Usage+"\n") {
			t.Errorf("%q: code=%d stdout=%q stderr=%q", args, r.code, r.stdout, r.stderr)
		}
	}
	wantResult(t, runCLI(t, dir, "skills", "uninstall", "--target", "nope", "--force"), 0, allShipped("missing"))
	if got := tree(t, dir); len(got) != 0 {
		t.Errorf("uninstall wrote %v", got)
	}
}

func TestSkillsUninstallFailedDeleteLeavesNoPartialSkill(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root deletes from a read-only directory")
	}
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(map[string]string{"skills/a/scripts/s": "s"}), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	if err := os.Chmod(filepath.Join(target, "a", "scripts"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		left, _ := filepath.Glob(filepath.Join(target, ".a.new-*.old", "scripts"))
		for _, dir := range left {
			os.Chmod(dir, 0o755)
		}
	})
	r := uninstallStub(target, false)
	wantResult(t, r, 5, "a\tremoved\nb\tremoved\n")
	if !strings.Contains(r.stderr, "files of the removed skill are left: in "+filepath.Join(target, ".a.new-")) {
		t.Errorf("stderr = %q", r.stderr)
	}
	wantResult(t, statusStub(stubSkills(nil), target), 3, "a\tmissing\nb\tmissing\n")
}

func TestSkillsStatusAndUninstallOfAFileTargetExit5(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	writeFixture(t, file, "x")
	for _, sub := range []string{"status", "uninstall"} {
		r := runCLI(t, t.TempDir(), "skills", sub, "--target", file)
		if r.code != 5 || r.stdout != "" || r.stderr == "" {
			t.Errorf("%s: code=%d stdout=%q stderr=%q", sub, r.code, r.stdout, r.stderr)
		}
	}
}

func TestBriefNamesTheSkillsSubcommands(t *testing.T) {
	_, line, _ := strings.Cut(briefGuide(), "\n- skills: ")
	line, _, _ = strings.Cut(line, "\n")
	for _, sub := range []string{"status", "install", "uninstall"} {
		if !slices.Contains(strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == ',' }), sub) {
			t.Errorf("skills line %q lacks %s", line, sub)
		}
	}
}

func TestSkillsUninstallForceFreesTheNameOfAReadOnlySkill(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to a read-only directory")
	}
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	if err := os.Chmod(filepath.Join(target, "a"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		left, _ := filepath.Glob(filepath.Join(target, ".a.new-*.old"))
		for _, dir := range left {
			os.Chmod(dir, 0o755)
		}
	})
	r := uninstallStub(target, true)
	wantResult(t, r, 5, "a\tremoved\nb\tremoved\n")
	if !strings.Contains(r.stderr, "files of the removed skill are left: ") {
		t.Errorf("stderr = %q", r.stderr)
	}
	wantResult(t, statusStub(stubSkills(nil), target), 3, "a\tmissing\nb\tmissing\n")
}

func TestSkillsUninstallFailedRemovalExits5(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to a read-only directory")
	}
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	before := tree(t, target)
	if err := os.Chmod(target, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(target, 0o755) })
	r := uninstallStub(target, false)
	if r.code != 5 || r.stdout != "" || r.stderr == "" {
		t.Errorf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if after := tree(t, target); !maps.Equal(after, before) {
		t.Errorf("target changed: %v", after)
	}
}

func TestSkillsSymlinkedTargetIsTheSameTarget(t *testing.T) {
	fsys := stubSkills(map[string]string{"skills/a/doc.md": "{{skill_dir}}"})
	for _, throughLink := range []bool{false, true} {
		real := t.TempDir()
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(real, link); err != nil {
			t.Fatal(err)
		}
		at, other := real, link
		if throughLink {
			at, other = link, real
		}
		wantResult(t, installStub(fsys, at, false), 0, "a\tinstalled\nb\tinstalled\n")
		wantResult(t, statusStub(fsys, other), 0, "a\tcurrent\nb\tcurrent\n")
		wantResult(t, installStub(fsys, other, false), 0, "a\tunchanged\nb\tunchanged\n")
		if !throughLink {
			continue
		}
		// The installed files name a path that no longer leads here.
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		wantResult(t, statusStub(fsys, real), 3, "a\toutdated\nb\tcurrent\n")
		wantResult(t, installStub(fsys, real, false), 0, "a\tupgraded\nb\tunchanged\n")
		wantResult(t, statusStub(fsys, real), 0, "a\tcurrent\nb\tcurrent\n")
	}
}

func TestSkillsErrorOnOneSkillDoesNotStopTheOthers(t *testing.T) {
	// A name too long for the file system fails for that skill alone.
	long := strings.Repeat("a", 300)
	fsys := stubSkills(map[string]string{"skills/" + long + "/SKILL.md": "---\nname: " + long + "\ndescription: L.\n---\n"})
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")

	r := statusStub(fsys, target)
	wantResult(t, r, 5, "a\tcurrent\nb\tcurrent\n")
	if !strings.Contains(r.stderr, "spx: "+long+": ") {
		t.Errorf("stderr = %q", r.stderr)
	}
	var stdout, stderr bytes.Buffer
	in := skillInstaller{fsys: fsys, target: target}
	code := in.uninstall(env{stdout: &stdout, stderr: &stderr})
	wantResult(t, result{code: code, stdout: stdout.String(), stderr: stderr.String()}, 5, "a\tremoved\nb\tremoved\n")
}

// The recorded directory still exists, but it is not the one asked about.
func TestSkillsCopiedInstallIsOutdated(t *testing.T) {
	fsys := stubSkills(map[string]string{"skills/a/doc.md": "{{skill_dir}}"})
	first, second := t.TempDir(), t.TempDir()
	wantResult(t, installStub(fsys, first, false), 0, "a\tinstalled\nb\tinstalled\n")
	for _, name := range []string{"a", "b"} {
		if err := os.CopyFS(filepath.Join(second, name), os.DirFS(filepath.Join(first, name))); err != nil {
			t.Fatal(err)
		}
	}
	wantResult(t, statusStub(fsys, second), 3, "a\toutdated\nb\tcurrent\n")
}
