package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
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
			if after := tree(t, target); len(after) != len(before) {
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
