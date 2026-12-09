package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func lastSubject(t *testing.T, root string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "log", "-1", "--format=%s").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func gitCount(t *testing.T, root string) string {
	t.Helper()
	out, _ := exec.Command("git", "-C", root, "rev-list", "--count", "HEAD").Output()
	return strings.TrimSpace(string(out))
}

func realPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRepoPrintsRecordedPathFallbackAndErrors(t *testing.T) {
	root := gitStore(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	cwd := t.TempDir()

	r := runCLI(t, cwd, "repo", "p")
	if r.code != 1 || r.stderr != "spx: repo not found for p\n" || r.stdout != "" {
		t.Errorf("neither: %+v", r)
	}
	os.MkdirAll(filepath.Join(home, "src", "p"), 0o755)
	if r := runCLI(t, cwd, "repo", "p"); r.code != 0 || r.stdout != filepath.Join(home, "src", "p")+"\n" {
		t.Errorf("fallback: %+v", r)
	}
	if r := runCLI(t, cwd, "repo", "nope"); r.code != 1 || !strings.Contains(r.stderr, "repo not found for nope") {
		t.Errorf("unknown project: %+v", r)
	}
	recorded := t.TempDir()
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte(recorded+"\n"), 0o644)
	if r := runCLI(t, cwd, "repo", "p"); r.code != 0 || r.stdout != recorded+"\n" {
		t.Errorf("recorded: %+v", r)
	}
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("~/gone\n"), 0o644)
	if r := runCLI(t, cwd, "repo", "p"); r.code != 1 || r.stderr != "spx: repo path missing: ~/gone\n" {
		t.Errorf("stale: %+v", r)
	}
}

func TestRepoWithoutProjectUsesTheCurrentCheckout(t *testing.T) {
	root := gitStore(t)
	main, worktree := repo(t, "p")
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte(main+"\n"), 0o644)
	for _, dir := range []string{main, worktree} {
		if r := runCLI(t, dir, "repo"); r.code != 0 || r.stdout != main+"\n" {
			t.Errorf("from %s: %+v", dir, r)
		}
	}
	if r := runCLI(t, t.TempDir(), "repo"); r.code != 2 || !strings.HasPrefix(r.stderr, "usage: spx repo") {
		t.Errorf("outside a checkout: %+v", r)
	}
	other, _ := repo(t, "unknown")
	if r := runCLI(t, other, "repo"); r.code != 2 {
		t.Errorf("project not in store: %+v", r)
	}
}

func TestRepoSetRoundTripReplaceAndUnchanged(t *testing.T) {
	root := gitStore(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.Mkdir(filepath.Join(home, "chez"), 0o755)
	cwd := t.TempDir()
	os.Mkdir(filepath.Join(cwd, "rel"), 0o755)

	if r := runCLI(t, cwd, "repo", "--set", "p", "~/chez"); r.code != 0 || r.stderr != "" {
		t.Fatalf("set: %+v", r)
	}
	if got := lastSubject(t, root); got != "p: map repo" {
		t.Errorf("commit = %q", got)
	}
	if r := runCLI(t, t.TempDir(), "repo", "p"); r.stdout != filepath.Join(home, "chez")+"\n" {
		t.Errorf("round trip: %+v", r)
	}
	n := gitCount(t, root)
	if r := runCLI(t, cwd, "repo", "--set", "p", "~/chez"); r.code != 0 || gitCount(t, root) != n {
		t.Errorf("unchanged: %+v", r)
	}
	if r := runCLI(t, cwd, "repo", "--set", "p", "rel"); r.code != 0 {
		t.Fatalf("relative: %+v", r)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p", ".spx")); string(got) != "repo: "+filepath.Join(cwd, "rel")+"\n" {
		t.Errorf(".spx = %q", got)
	}
	if gitCount(t, root) != "3" {
		t.Errorf("count = %s", gitCount(t, root))
	}
}

func TestRepoSetRefusals(t *testing.T) {
	root := gitStore(t)
	n := gitCount(t, root)
	file := filepath.Join(t.TempDir(), "f")
	os.WriteFile(file, nil, 0o644)
	for _, args := range [][]string{
		{"nope", t.TempDir()},
		{"p", filepath.Join(t.TempDir(), "missing")},
		{"p", file},
	} {
		if r := runCLI(t, t.TempDir(), append([]string{"repo", "--set"}, args...)...); r.code != 1 {
			t.Errorf("%v: %+v", args, r)
		}
	}
	for _, args := range [][]string{{"--set"}, {"--set", "p"}, {"--set", "p", "a", "b"}, {"a", "b"}, {"-x"}} {
		if r := runCLI(t, t.TempDir(), append([]string{"repo"}, args...)...); r.code != 2 {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if gitCount(t, root) != n {
		t.Error("a refusal committed")
	}
}

func writeDraft(t *testing.T, title string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "draft.md")
	os.WriteFile(f, []byte("---\ntitle: "+title+"\n---\n\nOutcome.\n"), 0o644)
	return f
}

func TestNewRegistersTheMainCheckoutOnceFromACheckoutAndAWorktree(t *testing.T) {
	root := gitStore(t)
	main, worktree := repo(t, "p")

	if r := runCLI(t, worktree, "new", "p", writeDraft(t, "From worktree")); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	got, _ := os.ReadFile(filepath.Join(root, "p", ".spx"))
	if string(got) != "repo: "+realPath(t, main)+"\n" {
		t.Errorf(".spx = %q, want main %q", got, main)
	}
	files, _ := exec.Command("git", "-C", root, "show", "--name-only", "--format=", "HEAD").Output()
	if string(files) != "p/.spx\np/draft/from-worktree.md\n" {
		t.Errorf("commit files: %q", files)
	}

	n := gitCount(t, root)
	if r := runCLI(t, t.TempDir(), "new", "p", writeDraft(t, "Elsewhere")); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	if r := runCLI(t, main, "new", "p", writeDraft(t, "Again")); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	if got2, _ := os.ReadFile(filepath.Join(root, "p", ".spx")); string(got2) != string(got) {
		t.Errorf("overwritten: %q", got2)
	}
	files, _ = exec.Command("git", "-C", root, "show", "--name-only", "--format=", "HEAD").Output()
	if string(files) != "p/draft/again.md\n" || gitCount(t, root) != "4" || n != "2" {
		t.Errorf("files %q, count %s (was %s)", files, gitCount(t, root), n)
	}
}

func TestNewDoesNotRegisterOutsideTheProjectsCheckout(t *testing.T) {
	root := gitStore(t)
	other, _ := repo(t, "other")
	if r := runCLI(t, other, "new", "p", writeDraft(t, "A")); r.code != 0 {
		t.Fatalf("new: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(root, "p", ".spx")); err == nil {
		t.Error(".spx written from another project's checkout")
	}
}

func TestNewSkipsRegisteringWhenTheCommonDirIsNotDotGit(t *testing.T) {
	root := gitStore(t)
	parent := t.TempDir()
	bare := filepath.Join(parent, "p")
	if out, err := exec.Command("git", "init", "-q", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	t.Setenv("GIT_CEILING_DIRECTORIES", parent)
	if r := runCLI(t, bare, "new", "p", writeDraft(t, "A")); r.code != 0 || r.stderr != "" {
		t.Fatalf("new: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(root, "p", ".spx")); err == nil {
		t.Error(".spx written from a bare repo")
	}
}

func TestListingIsTheSameWithAndWithoutRepoFiles(t *testing.T) {
	root := gitStore(t)
	before := runCLI(t, t.TempDir(), "-d")
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/x\n"), 0o644)
	after := runCLI(t, t.TempDir(), "-d")
	if before.code != 0 || before.stdout == "" || before != after {
		t.Errorf("before %+v, after %+v", before, after)
	}
	if r := runCLI(t, t.TempDir(), "-d", ".repo"); r.code == 0 {
		t.Error(".repo listed as a project")
	}
}

func TestGuideDocumentsRepo(t *testing.T) {
	got := guideOutput(t, "--skill")
	for _, want := range []string{"spx repo [project]", "spx repo --set <project> <path>", "<project>/.spx"} {
		if !strings.Contains(got, want) {
			t.Errorf("guide lacks %q", want)
		}
	}
}

func TestRepoIsNotUsableAsAProjectName(t *testing.T) {
	gitStore(t)
	if r := runCLI(t, t.TempDir(), "new", "repo", writeDraft(t, "A")); r.code != 2 {
		t.Errorf("%+v", r)
	}
}

func TestRepoIgnoresNonProjectDirectoriesEvenWithAHomeSrcMatch(t *testing.T) {
	root := gitStore(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.MkdirAll(filepath.Join(home, "src", "nope"), 0o755)
	os.MkdirAll(filepath.Join(root, "empty"), 0o755)
	for _, name := range []string{"nope", "empty", ".."} {
		if r := runCLI(t, t.TempDir(), "repo", name); r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "repo not found for "+name) {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestRepoRelativeRecordedLineIsMissing(t *testing.T) {
	root := gitStore(t)
	t.Setenv("HOME", t.TempDir())
	cwd := t.TempDir()
	os.MkdirAll(filepath.Join(cwd, "rel"), 0o755)
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("rel\n"), 0o644)
	if r := runCLI(t, cwd, "repo", "p"); r.code != 1 || r.stderr != "spx: repo path missing: rel\n" {
		t.Errorf("relative: %+v", r)
	}
}

func TestRepoSetEmptyPathIsUsage(t *testing.T) {
	root := gitStore(t)
	before := gitCount(t, root)
	if r := runCLI(t, t.TempDir(), "repo", "--set", "p", ""); r.code != 2 {
		t.Errorf("empty path: %+v", r)
	}
	if gitCount(t, root) != before {
		t.Error("committed")
	}
}

// storeWith makes a git store holding the empty projects names.
func storeWith(t *testing.T, names ...string) string {
	t.Helper()
	root := gitStore(t)
	for _, n := range names {
		if err := os.MkdirAll(filepath.Join(root, n, "draft"), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(root, n, "draft", "x.md"), []byte("---\ntitle: X "+n+"\n---\n\nBody\n"), 0o644)
	}
	if out, err := exec.Command("git", "-C", root, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command("git", "-C", root, "commit", "-qm", "more").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return root
}

func TestRepoFindsAMixedCaseFolderProjectFromACheckoutAndAWorktree(t *testing.T) {
	storeWith(t, "Ready.API")
	t.Setenv("HOME", t.TempDir())
	main, worktree := repo(t, "Ready.API")
	for _, dir := range []string{main, worktree} {
		// the project is found (not a usage error); with no pin and no ~/src/Ready.API the path is not
		if r := runCLI(t, dir, "repo"); r.code != 1 || !strings.Contains(r.stderr, "repo not found for Ready.API") {
			t.Errorf("repo from %s: %+v", dir, r)
		}
		if r := runCLI(t, dir, "-d"); r.code != 0 || r.stdout != "Ready.API/x  X Ready.API\n" && !strings.Contains(r.stdout, "Ready.API") || strings.Contains(r.stdout, "One") {
			t.Errorf("scope from %s: %+v", dir, r)
		}
		if r := runCLI(t, dir, "log", "x", "hi"); r.code != 0 {
			t.Errorf("bare slug from %s: %+v", dir, r)
		}
	}
}

func TestPinnedProjectIsCurrentWhateverItIsCalled(t *testing.T) {
	root := storeWith(t, "ready-api")
	main, worktree := repo(t, "Ready.API")
	os.WriteFile(filepath.Join(root, "ready-api", ".spx"), []byte("repo: "+main+"\n"), 0o644)
	for _, dir := range []string{main, worktree} {
		if r := runCLI(t, dir, "repo"); r.code != 0 || r.stdout != main+"\n" {
			t.Errorf("from %s: %+v", dir, r)
		}
	}
}

func TestSameNamedReposKeepTheirOwnProjects(t *testing.T) {
	root := storeWith(t, "Foo", "foo-elsewhere")
	first, _ := repo(t, "Foo")
	second, _ := repo(t, "Foo")
	os.WriteFile(filepath.Join(root, "Foo", ".spx"), []byte("repo: "+first+"\n"), 0o644)
	os.WriteFile(filepath.Join(root, "foo-elsewhere", ".spx"), []byte("repo: "+second+"\n"), 0o644)
	if r := runCLI(t, first, "repo"); r.stdout != first+"\n" {
		t.Errorf("first: %+v", r)
	}
	if r := runCLI(t, second, "repo"); r.stdout != second+"\n" {
		t.Errorf("second: %+v", r)
	}
	// a project pinned elsewhere is not matched by folder name
	os.WriteFile(filepath.Join(root, "foo-elsewhere", ".spx"), []byte("repo: /no/such\n"), 0o644)
	os.WriteFile(filepath.Join(root, "Foo", ".spx"), []byte("repo: "+first+"\n"), 0o644)
	if r := runCLI(t, second, "repo"); r.code != 2 {
		t.Errorf("second after repin: %+v", r)
	}
}

func TestTwoProjectsPinnedToOneDirectoryAreNeitherCurrent(t *testing.T) {
	root := storeWith(t, "a", "b")
	main, _ := repo(t, "Foo")
	for _, p := range []string{"a", "b"} {
		os.WriteFile(filepath.Join(root, p, ".spx"), []byte("repo: "+main+"\n"), 0o644)
	}
	r := runCLI(t, main, "repo")
	if r.code != 2 || !strings.Contains(r.stderr, "a and b") {
		t.Errorf("%+v", r)
	}
}

func TestNewCreatesAnyProjectNameThatIsSafe(t *testing.T) {
	root := gitStore(t)
	for _, name := range []string{"Ready.API", "My Proj", "-dash"} {
		if r := runCLI(t, t.TempDir(), "new", name, writeDraft(t, "A "+name)); r.code != 0 {
			t.Errorf("%q: %+v", name, r)
		} else if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("%q: folder missing", name)
		}
	}
	for _, name := range []string{".", "..", ".hidden", "a/b", "start"} {
		if r := runCLI(t, t.TempDir(), "new", name, writeDraft(t, "B")); r.code != 2 {
			t.Errorf("%q: %+v", name, r)
		}
	}
}

func TestNewPinsOnlyTheCurrentProject(t *testing.T) {
	root := gitStore(t)
	main, _ := repo(t, "Ready.API")
	if r := runCLI(t, main, "new", "other-project", writeDraft(t, "A")); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(root, "other-project", ".spx")); err == nil {
		t.Error("other-project was pinned")
	}
	if r := runCLI(t, main, "new", "Ready.API", writeDraft(t, "B")); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "Ready.API", ".spx")); string(got) != "repo: "+main+"\n" {
		t.Errorf(".spx = %q", got)
	}
}

func TestACommandThatWritesMovesALegacyPinToSpx(t *testing.T) {
	root := gitStore(t)
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/somewhere\n"), 0o644)
	if out, err := exec.Command("git", "-C", root, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := exec.Command("git", "-C", root, "commit", "-qm", "legacy").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if r := runCLI(t, t.TempDir(), "rev", "p/one"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(root, "p", ".repo")); err != nil {
		t.Error("a read-only command moved .repo")
	}
	if r := runCLI(t, t.TempDir(), "log", "p/one", "note"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	files, _ := exec.Command("git", "-C", root, "show", "--no-renames", "--name-only", "--format=", "HEAD").Output()
	if !strings.Contains(string(files), "p/.repo") || !strings.Contains(string(files), "p/.spx") {
		t.Errorf("commit files %q", files)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p", ".spx")); string(got) != "repo: /somewhere\n" {
		t.Errorf(".spx = %q", got)
	}
}

func commitAll(t *testing.T, root, msg string) {
	t.Helper()
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", msg}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
}

func TestNewLeavesALegacyPinAlone(t *testing.T) {
	root := gitStore(t)
	main, _ := repo(t, "p")
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/elsewhere\n"), 0o644)
	commitAll(t, root, "legacy")
	if r := runCLI(t, main, "new", "p", writeDraft(t, "Legacy")); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p", ".spx")); string(got) != "repo: /elsewhere\n" {
		t.Errorf(".spx = %q: the legacy pin was replaced or pinned again", got)
	}
}

func TestBothPinFilesLeaveRepoAloneOnWrites(t *testing.T) {
	root := gitStore(t)
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/old\n"), 0o644)
	os.WriteFile(filepath.Join(root, "p", ".spx"), []byte("repo: /new\n"), 0o644)
	commitAll(t, root, "both")
	if r := runCLI(t, t.TempDir(), "log", "p/one", "note"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if got, err := os.ReadFile(filepath.Join(root, "p", ".repo")); err != nil || string(got) != "/old\n" {
		t.Errorf(".repo = %q, %v", got, err)
	}
	files, _ := exec.Command("git", "-C", root, "show", "--no-renames", "--name-only", "--format=", "HEAD").Output()
	if strings.Contains(string(files), ".repo") || strings.Contains(string(files), ".spx") {
		t.Errorf("commit files %q", files)
	}
}

func TestDropAlsoMovesALegacyPin(t *testing.T) {
	root := gitStore(t)
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/somewhere\n"), 0o644)
	commitAll(t, root, "legacy")
	if r := runCLI(t, t.TempDir(), "drop", "p/one", "no"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(root, "p", ".repo")); err == nil {
		t.Error(".repo remains")
	}
	if got, _ := os.ReadFile(filepath.Join(root, "p", ".spx")); string(got) != "repo: /somewhere\n" {
		t.Errorf(".spx = %q", got)
	}
}

func TestAdoptMovesBothProjectsLegacyPins(t *testing.T) {
	root := gitStore(t)
	os.MkdirAll(filepath.Join(root, "q", "draft"), 0o755)
	os.WriteFile(filepath.Join(root, "q", "draft", "epic.md"), []byte("---\ntitle: Epic\ntype: epic\n---\n\nBody\n\n## Log\n\n- 2026-10-01: first\n"), 0o644)
	os.WriteFile(filepath.Join(root, "p", ".repo"), []byte("/p-repo\n"), 0o644)
	os.WriteFile(filepath.Join(root, "q", ".repo"), []byte("/q-repo\n"), 0o644)
	commitAll(t, root, "legacy pins")
	if r := runCLI(t, t.TempDir(), "adopt", "p/one", "q/epic"); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	for project, want := range map[string]string{"p": "repo: /p-repo\n", "q": "repo: /q-repo\n"} {
		if _, err := os.Stat(filepath.Join(root, project, ".repo")); err == nil {
			t.Errorf("%s/.repo remains", project)
		}
		if got, _ := os.ReadFile(filepath.Join(root, project, ".spx")); string(got) != want {
			t.Errorf("%s/.spx = %q", project, got)
		}
	}
	files, _ := exec.Command("git", "-C", root, "show", "--no-renames", "--name-only", "--format=", "HEAD").Output()
	for _, f := range []string{"p/.repo", "p/.spx", "q/.repo", "q/.spx"} {
		if !strings.Contains(string(files), f) {
			t.Errorf("commit lacks %s: %q", f, files)
		}
	}
}
