package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// oldGitStore is a committed git store in the pre-3.0 layout with two specs in project p.
func oldGitStore(t *testing.T) string {
	t.Helper()
	root := makeStore(t, "p")
	for rel, text := range map[string]string{
		"p/draft/one.md":   "---\ntitle: One\n---\n\nBody\n",
		"p/started/two.md": "---\ntitle: Two\nstatus: in-progress\n---\n\nBody\n",
		"p/dropped/old.md": "---\ntitle: Old\n---\n",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "seed"},
	} {
		git(t, root, args...)
	}
	return root
}

// answering makes the next runs read answer from a terminal, or no terminal when answer is nil.
func answering(t *testing.T, answer *string) {
	t.Helper()
	oldIn, oldTerm := stdin, stdinIsTerminal
	t.Cleanup(func() { stdin, stdinIsTerminal = oldIn, oldTerm })
	stdinIsTerminal = func() bool { return answer != nil }
	if answer != nil {
		stdin = strings.NewReader(*answer)
	}
}

func TestOldLayoutWithoutATerminalExits6AndChangesNothing(t *testing.T) {
	root := oldGitStore(t)
	answering(t, nil)
	head := git(t, root, "rev-parse", "HEAD")
	for _, args := range [][]string{{}, {"-d"}, {"rev", "p/one"}, {"log", "p/one", "x"}, {"new", "p", "nothing.md"}, {"epic", "p/one"}} {
		r := runCLI(t, t.TempDir(), args...)
		if r.code != 6 || r.model != nil || r.stdout != "" {
			t.Errorf("%q: code=%d stdout=%q model=%v", args, r.code, r.stdout, r.model != nil)
		}
		for _, want := range []string{"old layout", "2 specs in 1 project", "cannot be confirmed", "terminal", "2.x"} {
			if !strings.Contains(r.stderr, want) {
				t.Errorf("%q: stderr lacks %q: %q", args, want, r.stderr)
			}
		}
	}
	if git(t, root, "rev-parse", "HEAD") != head || git(t, root, "status", "--porcelain") != "" {
		t.Error("the store changed")
	}
}

func TestOldLayoutDeclinedExits6AndChangesNothing(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", "", "maybe\n"} {
		root := oldGitStore(t)
		answering(t, &answer)
		head := git(t, root, "rev-parse", "HEAD")
		r := runCLI(t, t.TempDir(), "rev", "p/one")
		if r.code != 6 || !strings.Contains(r.stderr, "Migrate now? [y/N]") || !strings.Contains(r.stderr, "2.x") {
			t.Errorf("answer %q: code=%d stderr=%q", answer, r.code, r.stderr)
		}
		if git(t, root, "rev-parse", "HEAD") != head || git(t, root, "status", "--porcelain") != "" {
			t.Errorf("answer %q: the store changed", answer)
		}
	}
}

func TestOldLayoutConfirmedMigratesThenRunsTheCommand(t *testing.T) {
	for _, answer := range []string{"y\n", "Yes\n"} {
		root := oldGitStore(t)
		answering(t, &answer)
		before := git(t, root, "rev-list", "--count", "HEAD")
		r := runCLI(t, t.TempDir(), "rev", "p/two")
		if r.code != 0 || len(strings.TrimSpace(r.stdout)) != 12 {
			t.Fatalf("answer %q: code=%d stdout=%q stderr=%q", answer, r.code, r.stdout, r.stderr)
		}
		if got := git(t, root, "log", "-1", "--format=%s"); got != "spx: migrate store to flat layout" {
			t.Errorf("subject %q", got)
		}
		if n := git(t, root, "rev-list", "--count", "HEAD"); n == before || git(t, root, "rev-list", "--count", "HEAD~1") != before {
			t.Errorf("commits %s, before %s", n, before)
		}
		if got := read(t, filepath.Join(root, "p/two.md")); !strings.Contains(got, "stage: started\n") || !strings.Contains(got, "status: in-progress\n") {
			t.Errorf("two.md:\n%s", got)
		}
		if _, err := os.Stat(filepath.Join(root, "p/started")); err == nil {
			t.Error("p/started left behind")
		}
		// The next run asks nothing.
		answering(t, nil)
		if r := runCLI(t, t.TempDir(), "rev", "p/one"); r.code != 0 {
			t.Errorf("second run: %+v", r)
		}
	}
}

func TestOldLayoutRefusedMigrationExits4(t *testing.T) {
	root := oldGitStore(t)
	answer := "y\n"
	answering(t, &answer)
	if err := os.WriteFile(filepath.Join(root, "p/notes.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := runCLI(t, t.TempDir(), "rev", "p/one")
	if r.code != 4 || !strings.Contains(r.stderr, "uncommitted") {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p/draft/one.md")); err != nil {
		t.Error("a spec moved")
	}
}

func TestHelpAndVersionNeverTouchAnOldStore(t *testing.T) {
	root := oldGitStore(t)
	answering(t, nil)
	for _, args := range [][]string{{"--version"}, {"help"}, {"help", "--brief"}, {"-h"}, {"rev"}} {
		if r := runCLI(t, t.TempDir(), args...); r.code == 6 {
			t.Errorf("%q: exit 6", args)
		}
	}
	if git(t, root, "status", "--porcelain") != "" {
		t.Error("the store changed")
	}
}

func TestRealTerminalCheckRejectsAPipeAndDevNull(t *testing.T) {
	pipeR, pipeW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pipeR.Close()
	defer pipeW.Close()
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	old := os.Stdin
	defer func() { os.Stdin = old }()
	for name, f := range map[string]*os.File{"pipe": pipeR, "devnull": null} {
		os.Stdin = f
		if stdinIsTerminal() {
			t.Errorf("%s counts as a terminal", name)
		}
	}
}
