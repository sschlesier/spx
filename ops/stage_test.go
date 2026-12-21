package ops

import (
	"path/filepath"
	"strings"
	"testing"
)

func stageOf(t *testing.T, root, rel string) string {
	t.Helper()
	fm, err := frontmatter([]byte(rawRead(t, root, rel)))
	if err != nil {
		t.Fatal(err)
	}
	return fieldText(fm["stage"])
}

func TestNewRefusesAStageInTheFile(t *testing.T) {
	root := newStore(t)
	h := head(t, root)
	_, err := New(root, "p", []byte("---\ntitle: Staged\nstage: approved\n---\n\nBody\n"+crit))
	wantCode(t, err, CodeUsage)
	if !strings.Contains(err.Error(), "stage:") {
		t.Errorf("message: %v", err)
	}
	untouched(t, root, h)
}

func TestStageChangesStayInThePlaceAndTerminalStatesLeaveTheFolder(t *testing.T) {
	root := newStore(t)
	slug, err := New(root, "p", []byte("---\ntitle: Walk\n---\n\nOutcome.\n"+crit+"\n## Log\n\n- 2026-10-01: Drafted.\n"))
	if err != nil {
		t.Fatal(err)
	}
	rel := "p/" + slug + ".md"
	if got := stageOf(t, root, rel); got != "draft" {
		t.Fatalf("new: stage = %q", got)
	}
	load := func(status string) {
		t.Helper()
		s := loaded(t, root, status, slug)
		if filepath.Join(root, rel) != s.Path {
			t.Fatalf("%s: path %s, want %s", status, s.Path, rel)
		}
	}
	load("draft")

	if err := Approve(root, loaded(t, root, "draft", slug), "ok", "pass", now); err != nil {
		t.Fatal(err)
	}
	load("approved")
	if got := stageOf(t, root, rel); got != "approved" {
		t.Errorf("approve: stage = %q", got)
	}
	if err := SendBack(root, loaded(t, root, "approved", slug), "which?", now); err != nil {
		t.Fatal(err)
	}
	load("draft")
	if err := Approve(root, loaded(t, root, "draft", slug), "ok", "pass", now); err != nil {
		t.Fatal(err)
	}
	if err := Start(root, nil, loaded(t, root, "approved", slug), "b", "", now); err != nil {
		t.Fatal(err)
	}
	load("started")
	if got := stageOf(t, root, rel); got != "started" {
		t.Errorf("start: stage = %q", got)
	}
	if err := Drop(root, loaded(t, root, "started", slug), "no", now); err != nil {
		t.Fatal(err)
	}
	if exists(root, rel) || stageOf(t, root, "p/dropped/"+slug+".md") != "" {
		t.Error("drop: the file stayed or kept its stage")
	}
	if err := Reopen(root, loaded(t, root, "dropped", slug), "again", now); err != nil {
		t.Fatal(err)
	}
	load("draft")
	if got := stageOf(t, root, rel); got != "draft" || exists(root, "p/dropped/"+slug+".md") {
		t.Errorf("reopen: stage = %q", got)
	}
}

func TestCloseDropsTheStageField(t *testing.T) {
	root := startedStore(t)
	data := AppendLog([]byte(rawRead(t, root, "p/s.md")), "2026-10-02", "Accepted: ok")
	data, _ = SetField(data, "pr", "https://example.com/pull/1")
	data, _ = SetField(data, "path", "tickets/s.md")
	rawWrite(t, root, "p/s.md", string(data))
	gitIn(t, root, "commit", "-qam", "accepted")
	if err := Close(root, loaded(t, root, "started", "s")); err != nil {
		t.Fatal(err)
	}
	if exists(root, "p/s.md") || strings.Contains(rawRead(t, root, "p/done/s.md"), "stage") {
		t.Errorf("done file:\n%s", rawRead(t, root, "p/done/s.md"))
	}
}

func TestEditAndAmendKeepTheStage(t *testing.T) {
	root := approvedStore(t)
	in := strings.Replace(approvedSpec, "Context: why.", "Context: why not.", 1)
	if _, err := EditBase(root, specAt(root, "approved", "full"), []byte(in), ""); err != nil {
		t.Fatal(err)
	}
	if got := stageOf(t, root, "p/full.md"); got != "approved" {
		t.Errorf("edit: stage = %q", got)
	}
	// A file written without the field leaves the stage as it was.
	bare := strings.Replace(in, "stage: approved\n", "", 1)
	bare = strings.Replace(bare, "Context: why not.", "Context: why again.", 1)
	if _, err := EditBase(root, specAt(root, "approved", "full"), []byte(bare), ""); err != nil {
		t.Fatal(err)
	}
	if got := stageOf(t, root, "p/full.md"); got != "approved" {
		t.Errorf("edit without stage: stage = %q", got)
	}
	root = startedStore(t)
	if _, err := AmendBase(root, specAt(root, "started", "s"), []byte(strings.Replace(startedSpec, "Outcome here.", "Outcome there.", 1)), "r", "", now); err != nil {
		t.Fatal(err)
	}
	if got := stageOf(t, root, "p/s.md"); got != "started" {
		t.Errorf("amend: stage = %q", got)
	}
}
