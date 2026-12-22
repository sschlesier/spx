package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// draftFile writes content to a file in a fresh directory and returns the directory and file name.
func draftFile(t *testing.T, content string) (dir, name string) {
	t.Helper()
	dir = t.TempDir()
	if err := writeOld(filepath.Join(dir, "draft.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, "draft.md"
}

func gitOut(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commitFile writes content at rel under root and commits it.
func commitFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeOld(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	flat, _ := oldLayout(rel, nil)
	gitOut(t, root, "add", "--", flat)
	gitOut(t, root, "commit", "-q", "-m", "add "+rel)
}

func TestNewCommandPrintsTheSlugAndCommits(t *testing.T) {
	root := gitStore(t)
	dir, name := draftFile(t, "---\ntitle: Make it so\n---\n\nOutcome.\n"+crit)
	r := runCLI(t, dir, "new", "p", name)
	if r.code != 0 || r.stdout != "make-it-so\n" || r.stderr != "" || r.model != nil {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p", "make-it-so.md")); err != nil {
		t.Fatal(err)
	}
	if msg := gitOut(t, root, "log", "-1", "--format=%s"); msg != "p: draft make-it-so" {
		t.Errorf("commit message = %q", msg)
	}
}

func TestNewCommandTakesAnAbsoluteFilePath(t *testing.T) {
	root := gitStore(t)
	dir, name := draftFile(t, "---\ntitle: Abs\n---\n"+crit)
	if r := runCLI(t, t.TempDir(), "new", "p", filepath.Join(dir, name)); r.code != 0 || r.stdout != "abs\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p", "abs.md")); err != nil {
		t.Fatal(err)
	}
}

func TestNewCommandProjectNames(t *testing.T) {
	root := gitStore(t)
	if err := os.MkdirAll(filepath.Join(root, "Odd_Name"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir, name := draftFile(t, "---\ntitle: T\n---\n"+crit)
	for _, project := range []string{"log", "new", "a/b", "..", ".git", "."} {
		h := gitOut(t, root, "rev-parse", "HEAD")
		if r := runCLI(t, dir, "new", project, name); r.code != 2 || !strings.Contains(r.stderr, "can't be created") {
			t.Errorf("%q: code=%d stderr=%q", project, r.code, r.stderr)
		}
		if gitOut(t, root, "rev-parse", "HEAD") != h {
			t.Errorf("%q: HEAD moved", project)
		}
	}
	if r := runCLI(t, dir, "new", "Odd_Name", name); r.code != 0 {
		t.Errorf("an existing folder: code=%d stderr=%q", r.code, r.stderr)
	}
	if r := runCLI(t, dir, "new", "brand-new", name); r.code != 0 {
		t.Errorf("a new folder: code=%d stderr=%q", r.code, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "brand-new", "t.md")); err != nil {
		t.Error(err)
	}
}

func TestNewCommandExitCodes(t *testing.T) {
	gitStore(t)
	dir, name := draftFile(t, "---\ntitle: T\n---\n"+crit)
	tests := []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"new"}, 2, "usage: spx new"},
		{[]string{"new", "p"}, 2, "usage: spx new"},
		{[]string{"new", "", name}, 2, "usage: spx new"},
		{[]string{"new", "p", ""}, 2, "usage: spx new"},
		{[]string{"new", "p", name, "x"}, 2, "usage: spx new"},
		{[]string{"new", "p", "missing.md"}, 1, "file not found"},
	}
	for _, tt := range tests {
		r := runCLI(t, dir, tt.args...)
		if r.code != tt.code || !strings.Contains(r.stderr, tt.msg) || r.stdout != "" {
			t.Errorf("%q: code=%d stderr=%q", tt.args, r.code, r.stderr)
		}
	}
	notitle, nname := draftFile(t, "---\ntype: bug\n---\n")
	if r := runCLI(t, notitle, "new", "p", nname); r.code != 2 || !strings.Contains(r.stderr, "title") {
		t.Errorf("no title: code=%d stderr=%q", r.code, r.stderr)
	}
}

func TestNewCommandWarnsOnUnresolvedReferences(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "q/done/x.md", "---\ntitle: X\n---\n")
	commitFile(t, root, "r/approved/x.md", "---\ntitle: X\n---\n")
	dir, name := draftFile(t, "---\ntitle: Deps\ndepends-on: [one, q/x, typo, q/nope]\nparent: x\n---\n"+crit)
	r := runCLI(t, dir, "new", "p", name)
	want := "spx: warning: typo matches no spec in the store\n" +
		"spx: warning: q/nope matches no spec in the store\n" +
		"spx: warning: x matches no spec in the store; did you mean q/x, r/x?\n"
	if r.code != 0 || r.stdout != "deps\n" || r.stderr != want {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
}

const approvedOne = "---\ntitle: A\napproved: \"T, 2026-10-01: ok. Cold read: pass\"\n---\n\nOutcome.\n\n## Acceptance criteria\n\n- [ ] x\n\n## Log\n\n- 2026-10-01: first\n"

func TestEditCommandDemotesAndSaysSo(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/approved/a.md", approvedOne)
	dir, name := draftFile(t, strings.Replace(approvedOne, "Outcome.", "New outcome.", 1))
	r := runCLI(t, dir, "edit", "p/a", name)
	if r.code != 0 || r.stdout != "approval cleared; moved to draft\n" || r.stderr != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p", "a.md")); err != nil {
		t.Fatal(err)
	}
	if msg := gitOut(t, root, "log", "-1", "--format=%s"); msg != "p: refine a" {
		t.Errorf("commit message = %q", msg)
	}
}

func TestEditCommandKeepsApprovalQuietly(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/approved/a.md", approvedOne)
	dir, name := draftFile(t, approvedOne+"- 2026-10-02: more\n")
	if r := runCLI(t, dir, "edit", "p/a", name); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p", "a.md")); err != nil {
		t.Fatal(err)
	}
	if r := runCLI(t, dir, "edit", "p/a", name); r.code != 0 || !strings.Contains(r.stderr, "no change") {
		t.Fatalf("unchanged: code=%d stderr=%q", r.code, r.stderr)
	}
}

func TestEditCommandExitCodes(t *testing.T) {
	root := gitStore(t)
	h := gitOut(t, root, "rev-parse", "HEAD")
	dir, name := draftFile(t, "---\ntitle: One\n---\n\nBody\n"+crit)
	tests := []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"edit"}, 2, "usage: spx edit"},
		{[]string{"edit", "p/one"}, 2, "usage: spx edit"},
		{[]string{"edit", "", name}, 2, "usage: spx edit"},
		{[]string{"edit", "p/one", ""}, 2, "usage: spx edit"},
		{[]string{"edit", "p/one", name, "x"}, 2, "usage: spx edit"},
		{[]string{"edit", "p/one", "missing.md"}, 1, "file not found"},
		{[]string{"edit", "p/nope", name}, 1, "unknown spec"},
		{[]string{"edit", "p/one", name}, 3, "append-only"},
	}
	for _, tt := range tests {
		r := runCLI(t, dir, tt.args...)
		if r.code != tt.code || !strings.Contains(r.stderr, tt.msg) || r.stdout != "" {
			t.Errorf("%q: code=%d stderr=%q", tt.args, r.code, r.stderr)
		}
	}
	if gitOut(t, root, "rev-parse", "HEAD") != h {
		t.Error("HEAD moved")
	}
}

func TestEditCommandWarnsOnUnresolvedReferences(t *testing.T) {
	gitStore(t)
	dir, name := draftFile(t, "---\ntitle: One\nparent: nowhere\n---\n\nBody\n\n## Acceptance criteria\n\n- [ ] x\n\n## Log\n\n- 2026-10-01: first\n")
	r := runCLI(t, dir, "edit", "p/one", name)
	if r.code != 0 || r.stderr != "spx: warning: nowhere matches no spec in the store\n" {
		t.Fatalf("code=%d stderr=%q", r.code, r.stderr)
	}
	r = runCLI(t, dir, "edit", "p/one", name)
	if r.code != 0 || r.stderr != "spx: no change to p/one; nothing committed\n" {
		t.Fatalf("unchanged: code=%d stderr=%q", r.code, r.stderr)
	}
}

func TestSendBackAndDropCommandExitCodes(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/done/old.md", "---\ntitle: Old\n---\n")
	commitFile(t, root, "p/started/s.md", "---\ntitle: S\n---\n")
	h := gitOut(t, root, "rev-parse", "HEAD")
	for _, name := range []string{"send-back", "drop"} {
		tests := []struct {
			args []string
			code int
			msg  string
		}{
			{[]string{name}, 2, "usage: spx " + name},
			{[]string{name, "p/one"}, 2, "usage: spx " + name},
			{[]string{name, "", "x"}, 2, "usage: spx " + name},
			{[]string{name, "p/one", ""}, 2, "usage: spx " + name},
			{[]string{name, "p/one", "a\nb"}, 2, "one line"},
			{[]string{name, "p/one", "x", "y"}, 2, "usage: spx " + name},
			{[]string{name, "p/nope", "x"}, 1, "unknown spec"},
			{[]string{name, "p/old", "x"}, 3, "is done"},
		}
		for _, tt := range tests {
			r := runCLI(t, t.TempDir(), tt.args...)
			if r.code != tt.code || !strings.Contains(r.stderr, tt.msg) || r.stdout != "" {
				t.Errorf("%q: code=%d stderr=%q", tt.args, r.code, r.stderr)
			}
		}
	}
	if r := runCLI(t, t.TempDir(), "send-back", "p/s", "x"); r.code != 3 || !strings.Contains(r.stderr, "is started") {
		t.Errorf("send-back started: code=%d stderr=%q", r.code, r.stderr)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != h {
		t.Error("HEAD moved")
	}
}

func TestDraftSideWalk(t *testing.T) {
	root := gitStore(t)
	start := gitOut(t, root, "rev-parse", "HEAD")
	date := time.Now().Format("2006-01-02")
	draft := "---\ntitle: Walk the line\n---\n\nIt walks.\n\n## Acceptance criteria\n\n- [ ] x\n\n## Log\n\n- " + date + ": Drafted.\n"
	dir, name := draftFile(t, draft)
	steps := [][]string{{"new", "p", name}}
	refined := strings.Replace(draft, "It walks.", "It walks the line.", 1) + "- " + date + ": Refined.\n"
	if err := writeOld(filepath.Join(dir, "refined.md"), []byte(refined), 0o644); err != nil {
		t.Fatal(err)
	}
	steps = append(steps,
		[]string{"edit", "p/walk-the-line", "refined.md"},
		[]string{"approve", "p/walk-the-line", "walks", "--cold-read", "pass"},
		[]string{"send-back", "p/walk-the-line", "which line?"},
		[]string{"approve", "p/walk-the-line", "walks the right line"},
		[]string{"drop", "p/walk-the-line", "no longer needed"},
	)
	for _, args := range steps {
		if r := runCLI(t, dir, args...); r.code != 0 {
			t.Fatalf("%q: code=%d stderr=%q", args, r.code, r.stderr)
		}
	}
	got := gitOut(t, root, "log", "--format=%s", start+"..HEAD")
	want := "p: drop walk-the-line\np: approve walk-the-line\np: send back walk-the-line\n" +
		"p: approve walk-the-line\np: refine walk-the-line\np: draft walk-the-line"
	if got != want {
		t.Errorf("commits:\n%s", got)
	}
	if status := gitOut(t, root, "status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Errorf("tree not clean:\n%s", status)
	}
	data, err := os.ReadFile(filepath.Join(root, "p", "dropped", "walk-the-line.md"))
	if err != nil {
		t.Fatal(err)
	}
	logWant := "## Log\n\n" +
		"- " + date + ": Drafted.\n" +
		"- " + date + ": Refined.\n" +
		"- " + date + ": Approved: Test, " + date + ": walks. Cold read: pass\n" +
		"- " + date + ": Needs clarification: which line?\n" +
		"- " + date + ": Approved: Test, " + date + ": walks the right line. Cold read: not run\n" +
		"- " + date + ": Dropped: no longer needed\n"
	if !strings.HasSuffix(string(data), logWant) {
		t.Errorf("file:\n%s", data)
	}
}

// approvedField is the approved: line of the spec at rel under root.
func approvedField(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "approved:") {
			return line
		}
	}
	return ""
}

func TestApproveCommandColdRead(t *testing.T) {
	date := time.Now().Format("2006-01-02")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"p/one", "ok"}, "not run"},
		{[]string{"p/one", "ok", "--cold-read", "pass"}, "pass"},
		{[]string{"--cold-read", "two questions", "p/one", "ok"}, "two questions"},
		{[]string{"p/one", "--cold-read=pass: none blocking", "ok"}, "pass: none blocking"},
	} {
		root := gitStore(t)
		r := runCLI(t, t.TempDir(), append([]string{"approve"}, tt.args...)...)
		if r.code != 0 || r.stdout != "" || r.stderr != "" {
			t.Fatalf("%q: code=%d stdout=%q stderr=%q", tt.args, r.code, r.stdout, r.stderr)
		}
		want := `approved: "Test, ` + date + `: ok. Cold read: ` + tt.want + `"`
		if got := approvedField(t, root, "p/one.md"); got != want {
			t.Errorf("%q: %s, want %s", tt.args, got, want)
		}
		if msg := gitOut(t, root, "log", "-1", "--format=%s"); msg != "p: approve one" {
			t.Errorf("commit message = %q", msg)
		}
	}
}

func TestApproveCommandExitCodes(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/approved/a.md", approvedOne)
	h := gitOut(t, root, "rev-parse", "HEAD")
	tests := []struct {
		args []string
		code int
		msg  string
	}{
		{[]string{"approve"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one"}, 2, "usage: spx approve"},
		{[]string{"approve", "", "ok"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one", ""}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one", "a\nb"}, 2, "one line"},
		{[]string{"approve", "p/one", "ok", "extra"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one", "ok", "--cold-read"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one", "ok", "--cold-read", ""}, 2, "cold read"},
		{[]string{"approve", "p/one", "ok", "--cold-read=a\nb"}, 2, "cold read"},
		{[]string{"approve", "p/one", "ok", "--cold-read", "a", "--cold-read", "b"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/one", "ok", "--cold-read=a", "--cold-read=b"}, 2, "usage: spx approve"},
		{[]string{"approve", "p/nope", "ok"}, 1, "unknown spec"},
		{[]string{"approve", "p/a", "ok"}, 3, "already approved"},
	}
	for _, tt := range tests {
		r := runCLI(t, t.TempDir(), tt.args...)
		if r.code != tt.code || !strings.Contains(r.stderr, tt.msg) || r.stdout != "" {
			t.Errorf("%q: code=%d stderr=%q", tt.args, r.code, r.stderr)
		}
	}
	if gitOut(t, root, "rev-parse", "HEAD") != h {
		t.Error("HEAD moved")
	}
}

func TestReopenCommand(t *testing.T) {
	root := gitStore(t)
	dir := t.TempDir()
	if r := runCLI(t, dir, "reopen", "p/one", "again"); r.code != 3 || !strings.Contains(r.stderr, "needs a spec that is dropped") {
		t.Errorf("reopen draft: code=%d stderr=%q", r.code, r.stderr)
	}
	if r := runCLI(t, dir, "drop", "p/one", "no"); r.code != 0 {
		t.Fatalf("drop: %d %q", r.code, r.stderr)
	}
	h := gitOut(t, root, "rev-parse", "HEAD")
	for _, args := range [][]string{{"reopen", "p/one"}, {"reopen", "p/one", ""}, {"reopen", "p/one", "a\nb"}} {
		if r := runCLI(t, dir, args...); r.code != 2 {
			t.Errorf("%q: code=%d", args, r.code)
		}
	}
	if r := runCLI(t, dir, "reopen", "p/nope", "x"); r.code != 1 {
		t.Errorf("unknown slug: code=%d", r.code)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != h {
		t.Error("HEAD moved")
	}
	if r := runCLI(t, dir, "reopen", "p/one", "again"); r.code != 0 || r.stdout != "" || r.stderr != "" {
		t.Fatalf("reopen: code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
	if msg := gitOut(t, root, "log", "-1", "--format=%s"); msg != "p: reopen one" {
		t.Errorf("commit: %q", msg)
	}
	if r := runCLI(t, dir, "-d"); !strings.Contains(r.stdout, "One") {
		t.Errorf("-d: %q", r.stdout)
	}
}

func TestUnresolvedHintNamesTheOneOtherProjectMatch(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "q/done/y.md", "---\ntitle: Y\n---\n")
	dir, name := draftFile(t, "---\ntitle: One\ndepends-on: [y]\n---\n\nBody\n\n## Acceptance criteria\n\n- [ ] x\n\n## Log\n\n- 2026-10-01: first\n")
	if r := runCLI(t, dir, "new", "p", name); r.code != 0 || r.stderr != "spx: warning: y matches no spec in the store; did you mean q/y?\n" {
		t.Errorf("new: code=%d stderr=%q", r.code, r.stderr)
	}
	dir, name = draftFile(t, "---\ntitle: One\nparent: y\n---\n\nBody\n\n## Acceptance criteria\n\n- [ ] x\n\n## Log\n\n- 2026-10-01: first\n")
	if r := runCLI(t, dir, "edit", "p/one", name); r.code != 0 || r.stderr != "spx: warning: y matches no spec in the store; did you mean q/y?\n" {
		t.Errorf("edit: code=%d stderr=%q", r.code, r.stderr)
	}
}

// crit is the smallest valid body for a spec that is not an epic.
const crit = "\n## Acceptance criteria\n\n- [ ] x\n"

func TestNewWarnsOnUnknownFrontmatterKeys(t *testing.T) {
	root := gitStore(t)
	dir, name := draftFile(t, "---\ntitle: Keys\ndepends_on: []\nflavor: mint\n---\n\nOutcome.\n"+crit)
	r := runCLI(t, dir, "new", "p", name)
	if r.code != 0 {
		t.Fatalf("code=%d stderr=%q", r.code, r.stderr)
	}
	if !strings.Contains(r.stderr, "key depends_on is not one spx knows; did you mean depends-on?") {
		t.Errorf("no hint for the misspelled key: %q", r.stderr)
	}
	if !strings.Contains(r.stderr, "key flavor is not one spx knows\n") {
		t.Errorf("unknown key with no close match: %q", r.stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "p", "keys.md")); err != nil {
		t.Error(err)
	}
	if r := runCLI(t, dir, "rev", "p/keys"); strings.Contains(r.stderr, "not one spx knows") {
		t.Errorf("reading warned: %q", r.stderr)
	}
}

func TestNewWarnsNothingForKnownKeys(t *testing.T) {
	gitStore(t)
	dir, name := draftFile(t, "---\ntitle: Fine\ntype: bug\npriority: 1\n---\n\nOutcome.\n"+crit)
	if r := runCLI(t, dir, "new", "p", name); r.code != 0 || r.stderr != "" {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
}

func TestEditWarnsOnUnknownFrontmatterKeys(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/approved/a.md", approvedOne)
	dir, name := draftFile(t, strings.Replace(approvedOne, "title:", "depends_on: []\ntitle:", 1))
	r := runCLI(t, dir, "edit", "p/a", name)
	if r.code != 0 || !strings.Contains(r.stderr, "key depends_on is not one spx knows; did you mean depends-on?") {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
}
