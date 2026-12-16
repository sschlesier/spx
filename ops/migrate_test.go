package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rawWrite writes a file exactly where it is told, bypassing the old-layout fixture shim.
func rawWrite(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rawRead(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(root, rel string) bool {
	_, err := os.Lstat(filepath.Join(root, rel))
	return err == nil
}

const oldSpec = "---\ntitle: %s   # keep\ntype: feature\napproved: \"T, 2026-10-01: ok\"\n---\n\nBody of %s.\n"

func spec(title string) string { return strings.ReplaceAll(oldSpec, "%s", title) }

// oldStore is a committed git repo in the pre-3.0 layout: two projects, every stage, a done and a
// dropped spec.
func oldStore(t *testing.T) string {
	t.Helper()
	resetPushState()
	root := t.TempDir()
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.name", "Test")
	gitIn(t, root, "config", "user.email", "test@example.com")
	gitIn(t, root, "config", "commit.gpgsign", "false")
	for rel, title := range map[string]string{
		"p/draft/a.md": "A", "p/approved/b.md": "B", "p/started/c.md": "C", "q/draft/d.md": "D",
		"p/done/e.md": "E", "p/dropped/f.md": "F",
	} {
		rawWrite(t, root, rel, spec(title))
	}
	rawWrite(t, root, "p/.spx", "repo: /somewhere\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "seed")
	return root
}

func migrate(t *testing.T, root string) error {
	t.Helper()
	m, err := PlanMigration(root)
	if err != nil {
		return err
	}
	if m == nil {
		t.Fatal("nothing to migrate")
	}
	return Migrate(root, m)
}

func TestPlanMigrationCountsAndIgnoresAFlatStore(t *testing.T) {
	root := oldStore(t)
	m, err := PlanMigration(root)
	if err != nil || m == nil || m.Specs != 4 || m.Projects != 2 {
		t.Fatalf("plan = %+v, err %v", m, err)
	}
	flat := newStore(t)
	if m, err := PlanMigration(flat); m != nil || err != nil {
		t.Fatalf("flat store: plan = %+v, err %v", m, err)
	}
	if _, err := PlanMigration(filepath.Join(root, "nope")); CodeOf(err) != CodeNotFound {
		t.Errorf("missing root: %v", err)
	}
}

func TestMigrateMovesEverySpecInOneCommit(t *testing.T) {
	root := oldStore(t)
	before := head(t, root)
	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	for rel, stage := range map[string]string{"p/a.md": "draft", "p/b.md": "approved", "p/c.md": "started", "q/d.md": "draft"} {
		want, err := SetField([]byte(spec(strings.ToUpper(strings.TrimSuffix(filepath.Base(rel), ".md")))), "stage", stage)
		if err != nil {
			t.Fatal(err)
		}
		if got := rawRead(t, root, rel); got != string(want) {
			t.Errorf("%s:\n%s\nwant:\n%s", rel, got, want)
		}
	}
	for _, rel := range []string{"p/draft", "p/approved", "p/started", "q/draft"} {
		if exists(root, rel) {
			t.Errorf("%s left behind", rel)
		}
	}
	if rawRead(t, root, "p/done/e.md") != spec("E") || rawRead(t, root, "p/dropped/f.md") != spec("F") {
		t.Error("done or dropped spec changed")
	}
	if gitIn(t, root, "rev-parse", "HEAD~1") != before {
		t.Error("not exactly one new commit")
	}
	if got := gitIn(t, root, "log", "-1", "--format=%s"); got != "spx: migrate store to flat layout" {
		t.Errorf("subject = %q", got)
	}
	if status := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Errorf("tree not clean:\n%s", status)
	}
	if m, _ := PlanMigration(root); m != nil {
		t.Error("still plans a migration")
	}
}

func TestMigrateRemovesEmptyOldFoldersInEveryProject(t *testing.T) {
	root := oldStore(t)
	gitIn(t, root, "config", "core.excludesFile", os.DevNull)
	for _, rel := range []string{"empty/draft", "empty/approved", "empty/started", "p/empty-not-old", "linked", "q/approved"} {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// q has a spec to move, so its untracked .DS_Store files are in the status check.
	for _, rel := range []string{"hidden/draft/.DS_Store", "q/draft/.DS_Store", "q/approved/.DS_Store", "kept/draft/.DS_Store", "kept/draft/.other"} {
		rawWrite(t, root, rel, "x")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "linked/draft")); err != nil {
		t.Fatal(err)
	}
	// linked/ is untracked, which is allowed: the migration only checks the projects it moves.
	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"empty/draft", "empty/approved", "empty/started", "hidden/draft", "q/draft", "q/approved"} {
		if exists(root, rel) {
			t.Errorf("%s left behind", rel)
		}
	}
	for _, rel := range []string{"empty", "p/empty-not-old", "kept/draft/.DS_Store", "kept/draft/.other", "linked/draft"} {
		if !exists(root, rel) {
			t.Errorf("%s removed", rel)
		}
	}
}

func TestMigrateRefusalsChangeNothing(t *testing.T) {
	cases := map[string]struct {
		setup func(t *testing.T, root string)
		code  int
	}{
		"dirty": {func(t *testing.T, root string) { rawWrite(t, root, "p/notes.md", "x") }, CodeConflict},
		"edited old spec": {func(t *testing.T, root string) {
			rawWrite(t, root, "p/draft/a.md", spec("A")+"edit\n")
		}, CodeConflict},
		"off main": {func(t *testing.T, root string) { gitIn(t, root, "checkout", "-q", "-b", "other") }, CodeConflict},
		"index lock": {func(t *testing.T, root string) {
			rawWrite(t, root, ".git/index.lock", "")
		}, CodeConflict},
		"slug collision": {func(t *testing.T, root string) {
			rawWrite(t, root, "p/approved/a.md", spec("A2"))
			gitIn(t, root, "add", "-A")
			gitIn(t, root, "commit", "-q", "-m", "clash")
		}, CodeConflict},
		"existing flat file": {func(t *testing.T, root string) {
			rawWrite(t, root, "p/a.md", spec("Other"))
			gitIn(t, root, "add", "-A")
			gitIn(t, root, "commit", "-q", "-m", "clash")
		}, CodeConflict},
		"stray file": {func(t *testing.T, root string) {
			rawWrite(t, root, "p/draft/notes.txt", "x")
			gitIn(t, root, "add", "-A")
			gitIn(t, root, "commit", "-q", "-m", "stray")
		}, CodeConflict},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			root := oldStore(t)
			c.setup(t, root)
			h := head(t, root)
			statusBefore := gitIn(t, root, "status", "--porcelain", "--untracked-files=all")
			err := migrate(t, root)
			wantCode(t, err, c.code)
			if head(t, root) != h {
				t.Error("HEAD moved")
			}
			if got := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); got != statusBefore {
				t.Errorf("tree changed:\n%s\nwas:\n%s", got, statusBefore)
			}
			for _, rel := range []string{"p/draft/a.md", "p/approved/b.md", "p/started/c.md", "q/draft/d.md"} {
				if name == "slug collision" && rel == "p/draft/a.md" {
					continue
				}
				if !exists(root, rel) {
					t.Errorf("%s is gone", rel)
				}
			}
			if exists(root, "p/b.md") || exists(root, "p/c.md") || exists(root, "q/d.md") {
				t.Error("a spec was moved")
			}
		})
	}
}

func TestMigrateFinishesAnInterruptedRun(t *testing.T) {
	root := oldStore(t)
	before := head(t, root)
	// One spec fully moved, one written but not yet removed from its old folder.
	moved, err := SetField([]byte(spec("A")), "stage", "draft")
	if err != nil {
		t.Fatal(err)
	}
	rawWrite(t, root, "p/a.md", string(moved))
	if err := os.Remove(filepath.Join(root, "p/draft/a.md")); err != nil {
		t.Fatal(err)
	}
	half, err := SetField([]byte(spec("B")), "stage", "approved")
	if err != nil {
		t.Fatal(err)
	}
	rawWrite(t, root, "p/b.md", string(half))

	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"p/a.md", "p/b.md", "p/c.md", "q/d.md"} {
		if !exists(root, rel) {
			t.Errorf("%s missing", rel)
		}
	}
	for _, rel := range []string{"p/draft", "p/approved", "p/started", "q/draft"} {
		if exists(root, rel) {
			t.Errorf("%s left behind", rel)
		}
	}
	if gitIn(t, root, "rev-parse", "HEAD~1") != before {
		t.Error("not exactly one new commit")
	}
	if status := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Errorf("tree not clean:\n%s", status)
	}
	if got := gitIn(t, root, "show", "--name-only", "--no-renames", "--format=", "HEAD"); !strings.Contains(got, "p/draft/a.md") || !strings.Contains(got, "p/a.md") {
		t.Errorf("committed %q", got)
	}
}

func TestMigrateTreatsAFileWithoutFrontmatterAsAStagedOne(t *testing.T) {
	root := oldStore(t)
	rawWrite(t, root, "p/draft/bare.md", "No frontmatter.\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "bare")
	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	if got := rawRead(t, root, "p/bare.md"); got != "---\nstage: draft\n---\nNo frontmatter.\n" {
		t.Errorf("file:\n%s", got)
	}
}

func TestMigrateFinishesARunInterruptedAfterAStagedMove(t *testing.T) {
	root := oldStore(t)
	moved, _ := SetField([]byte(spec("A")), "stage", "draft")
	rawWrite(t, root, "p/a.md", string(moved))
	gitIn(t, root, "rm", "-q", "p/draft/a.md")
	gitIn(t, root, "add", "p/a.md")
	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	if status := gitIn(t, root, "status", "--porcelain", "--untracked-files=all"); status != "" || !exists(root, "p/a.md") {
		t.Errorf("tree:\n%s", status)
	}
}

func TestPlanMigrationCountsOnlyProjectsWithOldSpecs(t *testing.T) {
	root := oldStore(t)
	rawWrite(t, root, "empty/draft/.keep-not-md", "")
	os.Remove(filepath.Join(root, "empty/draft/.keep-not-md"))
	rawWrite(t, root, "r/notes.md", "x")
	m, err := PlanMigration(root)
	if err != nil || m.Projects != 2 || m.Specs != 4 {
		t.Fatalf("plan = %+v, err %v", m, err)
	}
}

func TestPlanMigrationRefusesEntriesThatAreNotSpecFiles(t *testing.T) {
	for name, setup := range map[string]func(root string){
		"directory named .md": func(root string) { os.MkdirAll(filepath.Join(root, "p/draft/dir.md"), 0o755) },
		"text file":           func(root string) { rawWrite(t, root, "p/draft/notes.txt", "x") },
		"symlink": func(root string) {
			os.Symlink(filepath.Join(root, "p/draft/a.md"), filepath.Join(root, "p/draft/link.md"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := oldStore(t)
			setup(root)
			_, err := PlanMigration(root)
			wantCode(t, err, CodeConflict)
		})
	}
}

func TestMigrateRefusesAnEditedOldSpecEvenWhenAFlatCopyExists(t *testing.T) {
	root := oldStore(t)
	rawWrite(t, root, "p/draft/a.md", spec("A")+"edited\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "edit")
	rawWrite(t, root, "p/draft/a.md", spec("A")+"edited again\n")
	wantCode(t, migrate(t, root), CodeConflict)
	if !exists(root, "p/draft/a.md") {
		t.Error("spec moved")
	}
}

func TestMigrateIgnoresHiddenEntriesInOldFolders(t *testing.T) {
	root := oldStore(t)
	rawWrite(t, root, "p/draft/.DS_Store", "junk")
	gitIn(t, root, "add", "-f", "-A")
	gitIn(t, root, "commit", "-q", "-m", "junk")
	if err := migrate(t, root); err != nil {
		t.Fatal(err)
	}
	if !exists(root, "p/a.md") || !exists(root, "p/draft/.DS_Store") || exists(root, "p/draft/a.md") {
		t.Error("layout wrong after migrating with a hidden entry")
	}
}
