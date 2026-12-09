package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExpandHome(t *testing.T) {
	for in, want := range map[string]string{"~": "/h", "~/x/y": "/h/x/y", "~u/x": "~u/x", "/a": "/a", "a": "a"} {
		if got := ExpandHome(in, "/h"); got != want {
			t.Errorf("ExpandHome(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRepoReadsRecordedPathFallbackAndErrors(t *testing.T) {
	root, home := newStore(t), t.TempDir()
	checkout := filepath.Join(t.TempDir(), "elsewhere")
	os.Mkdir(checkout, 0o755)

	if _, err := Repo(root, "p", home); err == nil || err.Error() != "repo not found for p" {
		t.Errorf("neither: %v", err)
	} else {
		wantCode(t, err, CodeNotFound)
	}

	os.MkdirAll(filepath.Join(home, "src", "p"), 0o755)
	if got, err := Repo(root, "p", home); err != nil || got != filepath.Join(home, "src", "p") {
		t.Errorf("fallback: %q, %v", got, err)
	}
	if _, err := Repo(root, "nope", home); err == nil || err.Error() != "repo not found for nope" {
		t.Errorf("project not in store: %v", err)
	}

	write(t, filepath.Join(root, "p/.repo"), checkout+"\nignored second line\n")
	if got, err := Repo(root, "p", home); err != nil || got != checkout {
		t.Errorf("recorded: %q, %v", got, err)
	}
	write(t, filepath.Join(root, "p/.repo"), "~/chez\n")
	os.Mkdir(filepath.Join(home, "chez"), 0o755)
	if got, err := Repo(root, "p", home); err != nil || got != filepath.Join(home, "chez") {
		t.Errorf("tilde: %q, %v", got, err)
	}

	for _, line := range []string{"/no/such/dir", "relative/path", ""} {
		write(t, filepath.Join(root, "p/.repo"), line+"\n")
		_, err := Repo(root, "p", home)
		if err == nil || err.Error() != "repo path missing: "+line {
			t.Errorf("line %q: %v", line, err)
		} else {
			wantCode(t, err, CodeNotFound)
		}
	}
}

func TestSetRepoWritesCommitsReplacesAndSkipsUnchanged(t *testing.T) {
	root := newStore(t)
	h := head(t, root)
	if err := SetRepo(root, "p", "/one"); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "p: map repo", "p/.spx")
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /one\n" {
		t.Errorf("content %q", got)
	}
	h = head(t, root)
	if err := SetRepo(root, "p", "/one"); err != nil || head(t, root) != h {
		t.Errorf("unchanged: %v, head moved=%v", err, head(t, root) != h)
	}
	if err := SetRepo(root, "p", "/two"); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "p: map repo", "p/.spx")
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /two\n" {
		t.Errorf("content %q", got)
	}
}

func TestSetRepoRefusesAnUncommittedRepoFile(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.spx"), "/x\n")
	h := head(t, root)
	wantCode(t, SetRepo(root, "p", "/y"), CodeConflict)
	if head(t, root) != h {
		t.Error("HEAD moved")
	}
}

func TestNewRegisteringWritesRepoOnceInTheSameCommit(t *testing.T) {
	root := newStore(t)
	h := head(t, root)
	if _, err := NewRegistering(root, "p", []byte("---\ntitle: A\n---\n"), "/checkout"); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "p: draft a", "p/.spx\np/draft/a.md")
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /checkout\n" {
		t.Errorf("content %q", got)
	}

	h = head(t, root)
	if _, err := NewRegistering(root, "p", []byte("---\ntitle: B\n---\n"), "/other"); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "p: draft b", "p/draft/b.md")
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /checkout\n" {
		t.Errorf("overwritten: %q", got)
	}
}

func TestRepoGuessIsTheRecordedLineElseTheHomeConvention(t *testing.T) {
	root := newStore(t)
	if got := RepoGuess(root, "p"); got != "~/src/p" {
		t.Errorf("unrecorded: %q", got)
	}
	write(t, filepath.Join(root, "p/.repo"), "/gone/away\nsecond\n")
	if got := RepoGuess(root, "p"); got != "/gone/away" {
		t.Errorf("recorded: %q", got)
	}
}

func TestNewRegisteringInANewProjectAndWithoutARepo(t *testing.T) {
	root := newStore(t)
	h := head(t, root)
	if _, err := NewRegistering(root, "fresh", []byte("---\ntitle: A\n---\n"), "/c"); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "fresh: draft a", "fresh/.spx\nfresh/draft/a.md")
	h = head(t, root)
	if _, err := New(root, "q", []byte("---\ntitle: A\n---\n")); err != nil {
		t.Fatal(err)
	}
	committedOnly(t, root, h, "q: draft a", "q/draft/a.md")
}

func TestRepoReadsSpxFileAndItWinsOverRepo(t *testing.T) {
	root, home := newStore(t), t.TempDir()
	a, b := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, "p/.repo"), a+"\n")
	write(t, filepath.Join(root, "p/.spx"), "other: x\nrepo: "+b+"\n")
	if got, err := Repo(root, "p", home); err != nil || got != b {
		t.Errorf("both: %q, %v", got, err)
	}
	if got := RepoGuess(root, "p"); got != b {
		t.Errorf("guess: %q", got)
	}
	write(t, filepath.Join(root, "p/.spx"), "other: x\n repo : "+a+"\n")
	if got, err := Repo(root, "p", home); err != nil || got != a {
		t.Errorf("spaces around the key: %q, %v", got, err)
	}
	write(t, filepath.Join(root, "p/.spx"), "other: x\n")
	if _, err := Repo(root, "p", home); err == nil {
		t.Error(".spx without a repo: line fell back to .repo")
	}
}

func TestSetRepoKeepsOtherLinesOfSpx(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.spx"), "a: 1\nrepo: /old\nb: 2\n")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-q", "-m", "pin")
	if err := SetRepo(root, "p", "/new"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "a: 1\nrepo: /new\nb: 2\n" {
		t.Errorf("content %q", got)
	}
}

func TestValidProjectNameKeepsOnlySafetyChecks(t *testing.T) {
	for name, want := range map[string]bool{
		"Ready.API": true, "a b": true, "A_b": true, "-x": true, "x": true,
		"": false, ".": false, "..": false, ".hidden": false, "a/b": false, "/": false,
	} {
		if got := ValidProjectName(name); got != want {
			t.Errorf("ValidProjectName(%q) = %v", name, got)
		}
	}
}

func mkdirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCurrentProjectByFolderNameAndPin(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	src := filepath.Join(home, "src")
	mkdirs(t, filepath.Join(src, "Ready.API"), filepath.Join(src, "Foo"), filepath.Join(home, "elsewhere", "Foo"),
		filepath.Join(root, "Ready.API"), filepath.Join(root, "ready-api"), filepath.Join(root, "Foo"), filepath.Join(root, "foo-elsewhere"))
	cur := func(projects []string, main string) string {
		var warn strings.Builder
		got := CurrentProject(root, projects, main, home, &warn)
		if warn.Len() != 0 {
			t.Errorf("warned: %s", warn.String())
		}
		return got
	}
	if got := cur([]string{"Ready.API"}, filepath.Join(src, "Ready.API")); got != "Ready.API" {
		t.Errorf("unpinned mixed case: %q", got)
	}
	if got := cur([]string{"ready.api"}, filepath.Join(src, "Ready.API")); got != "" {
		t.Errorf("name is exact: %q", got)
	}
	write(t, filepath.Join(root, "ready-api/.spx"), "repo: ~/src/Ready.API\n")
	all := []string{"Ready.API", "ready-api", "Foo", "foo-elsewhere"}
	if got := cur(all, filepath.Join(src, "Ready.API")); got != "ready-api" {
		t.Errorf("pinned: %q", got)
	}
	link := filepath.Join(home, "link")
	if err := os.Symlink(filepath.Join(src, "Ready.API"), link); err != nil {
		t.Fatal(err)
	}
	if got := cur(all, link); got != "ready-api" {
		t.Errorf("through a symlink: %q", got)
	}
	write(t, filepath.Join(root, "Foo/.spx"), "repo: "+filepath.Join(src, "Foo")+"\n")
	write(t, filepath.Join(root, "foo-elsewhere/.repo"), filepath.Join(home, "elsewhere", "Foo")+"\n")
	if got := cur(all, filepath.Join(src, "Foo")); got != "Foo" {
		t.Errorf("first Foo: %q", got)
	}
	if got := cur(all, filepath.Join(home, "elsewhere", "Foo")); got != "foo-elsewhere" {
		t.Errorf("second Foo: %q", got)
	}
	if got := cur([]string{"Foo"}, filepath.Join(home, "elsewhere", "Foo")); got != "" {
		t.Errorf("pin to another directory matched by name: %q", got)
	}
	write(t, filepath.Join(root, "Foo/.spx"), "repo: "+filepath.Join(home, "gone")+"\n")
	if got := cur([]string{"Foo"}, filepath.Join(src, "Foo")); got != "Foo" {
		t.Errorf("stale pin falls back to the folder name: %q", got)
	}
}

func TestCurrentProjectTwoPinsToOneDirectoryMatchNothing(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	dir := filepath.Join(home, "Foo")
	mkdirs(t, dir, filepath.Join(root, "Foo"), filepath.Join(root, "bar"))
	write(t, filepath.Join(root, "Foo/.spx"), "repo: "+dir+"\n")
	write(t, filepath.Join(root, "bar/.spx"), "repo: "+dir+"\n")
	var warn strings.Builder
	if got := CurrentProject(root, []string{"Foo", "bar"}, dir, home, &warn); got != "" {
		t.Errorf("got %q", got)
	}
	if w := warn.String(); !strings.Contains(w, "Foo") || !strings.Contains(w, "bar") {
		t.Errorf("warning %q", w)
	}
}

func TestIsCurrentProjectCoversAProjectNotInTheStoreYet(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	dir := filepath.Join(home, "Fresh")
	mkdirs(t, dir, filepath.Join(root, "other"))
	if !IsCurrentProject(root, []string{"other"}, "Fresh", dir, home) {
		t.Error("a new project named for the folder")
	}
	if IsCurrentProject(root, []string{"other"}, "different", dir, home) {
		t.Error("a new project with another name")
	}
	write(t, filepath.Join(root, "other/.spx"), "repo: "+dir+"\n")
	if IsCurrentProject(root, []string{"other"}, "Fresh", dir, home) {
		t.Error("the directory is pinned to another project")
	}
}

func TestApplyMovesRepoToSpxInTheSameCommit(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.repo"), "/somewhere\nignored\n")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-q", "-m", "legacy pin")
	if err := Log(root, specAt(root, "draft", "one"), "note", time.Now()); err != nil {
		t.Fatal(err)
	}
	files := gitIn(t, root, "show", "--name-only", "--format=", "HEAD")
	if !strings.Contains(files, "p/.repo") || !strings.Contains(files, "p/.spx") || !strings.Contains(files, "p/draft/one.md") {
		t.Errorf("commit files %q", files)
	}
	if _, err := os.Stat(filepath.Join(root, "p/.repo")); err == nil {
		t.Error(".repo remains")
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /somewhere\n" {
		t.Errorf(".spx %q", got)
	}
}

func TestApplyLeavesAnUncommittedRepoFileAlone(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.repo"), "/somewhere\n")
	if err := Log(root, specAt(root, "draft", "one"), "note", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "p/.repo")); err != nil {
		t.Error(".repo moved despite uncommitted changes")
	}
	if _, err := os.Stat(filepath.Join(root, "p/.spx")); err == nil {
		t.Error(".spx written")
	}
}

func TestSetRepoOnALegacyProjectMovesTheFile(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.repo"), "/old\n")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-q", "-m", "legacy pin")
	if err := SetRepo(root, "p", "/new"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "p/.repo")); err == nil {
		t.Error(".repo remains")
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /new\n" {
		t.Errorf(".spx %q", got)
	}
}

func TestApplyDeletesAnEmptyLegacyRepoWithoutWritingSpx(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.repo"), "\n")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-q", "-m", "empty pin")
	if err := Log(root, specAt(root, "draft", "one"), "note", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "p/.repo")); err == nil {
		t.Error(".repo remains")
	}
	if _, err := os.Stat(filepath.Join(root, "p/.spx")); err == nil {
		t.Error(".spx written for an empty pin")
	}
	if files := gitIn(t, root, "show", "--name-only", "--format=", "HEAD"); !strings.Contains(files, "p/.repo") {
		t.Errorf("commit files %q", files)
	}
}

func TestApplyRefusesABrokenLegacyRepoAndSetRepoFixesIt(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/.repo"), "not/absolute\n")
	gitIn(t, root, "add", ".")
	gitIn(t, root, "commit", "-q", "-m", "broken pin")
	h := head(t, root)
	err := Log(root, specAt(root, "draft", "one"), "note", time.Now())
	wantCode(t, err, CodeConflict)
	if !strings.Contains(err.Error(), "p/.repo is not a path") || !strings.Contains(err.Error(), "spx repo --set p") {
		t.Errorf("message %q", err)
	}
	untouched(t, root, h)
	if err := SetRepo(root, "p", "/fixed"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "p/.repo")); err == nil {
		t.Error(".repo remains")
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p/.spx")); string(got) != "repo: /fixed\n" {
		t.Errorf(".spx %q", got)
	}
}
