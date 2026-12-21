package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func gitIn(t *testing.T, root, date string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date,
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC) }

func byslug(specs []Spec, slug string) Spec {
	for _, s := range specs {
		if s.Slug == slug {
			return s
		}
	}
	return Spec{}
}

func TestWithDatesFromHistory(t *testing.T) {
	root := t.TempDir()
	gitIn(t, root, "2026-01-01T12:00:00Z", "init", "-q", "-b", "main")
	write(t, root, "p/a.md", spec("A", "2"))
	write(t, root, "p/b.md", spec("B", "2"))
	gitIn(t, root, "2026-01-01T12:00:00Z", "add", "-A")
	gitIn(t, root, "2026-01-01T12:00:00Z", "commit", "-qm", "add")
	write(t, root, "p/a.md", spec("A2", "2"))
	gitIn(t, root, "2026-02-01T12:00:00Z", "commit", "-qam", "edit a")
	if err := os.MkdirAll(filepath.Join(root, "p", "dropped"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "2026-03-01T12:00:00Z", "mv", "p/b.md", "p/dropped/b.md")
	gitIn(t, root, "2026-03-01T12:00:00Z", "commit", "-qm", "drop b")
	// c is edited but not committed; d is new and untracked.
	write(t, root, "p/c.md", spec("C", "2"))
	gitIn(t, root, "2026-03-05T12:00:00Z", "add", "-A")
	gitIn(t, root, "2026-03-05T12:00:00Z", "commit", "-qm", "add c")
	write(t, root, "p/c.md", spec("C2", "2"))
	write(t, root, "p/d.md", spec("D", "2"))
	mt := day(2026, 4, 1)
	for _, f := range []string{"p/c.md", "p/d.md"} {
		if err := os.Chtimes(filepath.Join(root, f), mt, mt); err != nil {
			t.Fatal(err)
		}
	}

	specs, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	specs = WithDates(root, specs)
	want := map[string][2]time.Time{
		"a": {day(2026, 1, 1), day(2026, 2, 1)},
		"b": {day(2026, 1, 1), day(2026, 3, 1)}, // the move keeps the created date
		"c": {day(2026, 3, 5), mt},              // dirty: mtime as modified
		"d": {mt, mt},                           // untracked: mtime for both
	}
	for slug, w := range want {
		s := byslug(specs, slug)
		if !s.Created.Equal(w[0]) || !s.Modified.Equal(w[1]) {
			t.Errorf("%s: created %v modified %v, want %v and %v", slug, s.Created, s.Modified, w[0], w[1])
		}
	}
}

func TestWithDatesWithoutGitUsesMtime(t *testing.T) {
	root := t.TempDir()
	write(t, root, "p/a.md", spec("A", "2"))
	mt := day(2025, 5, 5)
	if err := os.Chtimes(filepath.Join(root, "p/a.md"), mt, mt); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	specs, _ := Load(root)
	specs = WithDates(root, specs)
	if s := specs[0]; !s.Created.Equal(mt) || !s.Modified.Equal(mt) {
		t.Errorf("created %v modified %v, want mtime %v for both", s.Created, s.Modified, mt)
	}
}

func TestWithDatesStagedChangeUsesMtime(t *testing.T) {
	root := t.TempDir()
	gitIn(t, root, "2026-01-01T12:00:00Z", "init", "-q", "-b", "main")
	write(t, root, "p/a.md", spec("A", "2"))
	gitIn(t, root, "2026-01-01T12:00:00Z", "add", "-A")
	gitIn(t, root, "2026-01-01T12:00:00Z", "commit", "-qm", "add")
	write(t, root, "p/a.md", spec("A2", "2"))
	gitIn(t, root, "2026-02-01T12:00:00Z", "add", "-A")
	mt := day(2026, 6, 1)
	if err := os.Chtimes(filepath.Join(root, "p/a.md"), mt, mt); err != nil {
		t.Fatal(err)
	}
	specs, _ := Load(root)
	if s := WithDates(root, specs)[0]; !s.Created.Equal(day(2026, 1, 1)) || !s.Modified.Equal(mt) {
		t.Errorf("created %v modified %v, want Jan 1 and the mtime %v", s.Created, s.Modified, mt)
	}
}

func TestWithDatesDeletedAndReadded(t *testing.T) {
	root := t.TempDir()
	gitIn(t, root, "2026-01-01T12:00:00Z", "init", "-q", "-b", "main")
	write(t, root, "p/a.md", spec("A", "2"))
	gitIn(t, root, "2026-01-01T12:00:00Z", "add", "-A")
	gitIn(t, root, "2026-01-01T12:00:00Z", "commit", "-qm", "add")
	gitIn(t, root, "2026-02-01T12:00:00Z", "rm", "-q", "p/a.md")
	gitIn(t, root, "2026-02-01T12:00:00Z", "commit", "-qm", "rm")
	write(t, root, "p/a.md", spec("A again", "2"))
	gitIn(t, root, "2026-03-01T12:00:00Z", "add", "-A")
	gitIn(t, root, "2026-03-01T12:00:00Z", "commit", "-qm", "re-add")
	specs, _ := Load(root)
	if s := WithDates(root, specs)[0]; !s.Created.Equal(day(2026, 1, 1)) || !s.Modified.Equal(day(2026, 3, 1)) {
		t.Errorf("created %v modified %v, want the first add and the last commit", s.Created, s.Modified)
	}
}

func TestWithDatesStoreInsideARepo(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "specs")
	gitIn(t, repo, "2026-01-01T12:00:00Z", "init", "-q", "-b", "main")
	write(t, root, "p/a.md", spec("A", "2"))
	write(t, repo, "other.txt", "x")
	gitIn(t, repo, "2026-01-01T12:00:00Z", "add", "-A")
	gitIn(t, repo, "2026-01-01T12:00:00Z", "commit", "-qm", "add")
	write(t, root, "p/a.md", spec("A2", "2"))
	gitIn(t, repo, "2026-02-01T12:00:00Z", "commit", "-qam", "edit")
	specs, _ := Load(root)
	if s := WithDates(root, specs)[0]; !s.Created.Equal(day(2026, 1, 1)) || !s.Modified.Equal(day(2026, 2, 1)) {
		t.Errorf("created %v modified %v, want Jan 1 and Feb 1", s.Created, s.Modified)
	}
}
