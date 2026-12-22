package ops

import (
	"path/filepath"
	"strings"
	"testing"
)

const labelSpec = "---\ntitle: L\n---\n\nOutcome.\n\nAcceptance criteria:\n\n- [ ] a\n"

const noCriteriaStarted = "---\ntitle: N\ntype: feature\nstage: started\nstatus: in-progress\n---\n\nOutcome.\n\n## Log\n\n- 2026-10-01: Started on branch b\n"

func TestApproveAndStartRefuseMalformedSpec(t *testing.T) {
	for _, stage := range []string{"draft", "approved"} {
		root := newStore(t)
		write(t, filepath.Join(root, "p", stage, "bad.md"), labelSpec)
		gitIn(t, root, "add", "-A")
		gitIn(t, root, "commit", "-q", "-m", "bad")
		h := head(t, root)
		var err error
		if stage == "draft" {
			err = Approve(root, specAt(root, stage, "bad"), "ok", "not run", now)
		} else {
			err = Start(root, nil, specAt(root, stage, "bad"), "b", "", now)
		}
		wantCode(t, err, CodeUsage)
		for _, want := range []string{"Acceptance criteria:", "directed by the user"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: message lacks %q: %v", stage, want, err)
			}
		}
		untouched(t, root, h)
	}
}

func TestApproveRefusesAStoredLogFinding(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/draft/bad.md"), "---\ntitle: L\n---\n\nOutcome.\n\n## Acceptance criteria\n\n- [ ] a\n\n## Log\n\nnot an entry\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "bad")
	h := head(t, root)
	wantCode(t, Approve(root, specAt(root, "draft", "bad"), "ok", "not run", now), CodeUsage)
	untouched(t, root, h)
}

func TestStatusDoneAndAcceptRefuseNoCriteria(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/started/n.md"), noCriteriaStarted)
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "n")
	h := head(t, root)
	_, err := Status(root, specAt(root, "started", "n"), "done", "", now)
	wantCode(t, err, CodeWrongStatus)
	if !strings.Contains(err.Error(), "no acceptance criteria") {
		t.Errorf("message: %v", err)
	}
	untouched(t, root, h)

	done := strings.Replace(noCriteriaStarted, "status: in-progress", "status: done", 1)
	write(t, filepath.Join(root, "p/started/n.md"), done)
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "n done")
	h = head(t, root)
	err = Accept(root, specAt(root, "started", "n"), "https://x/pr/1", "ok", 1, "", now, func(string) {})
	wantCode(t, err, CodeWrongStatus)
	if !strings.Contains(err.Error(), "no acceptance criteria") {
		t.Errorf("message: %v", err)
	}
	untouched(t, root, h)
}

func TestStatusDoneAllowsAnEpicWithoutCriteria(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/started/e.md"), strings.Replace(noCriteriaStarted, "type: feature", "type: epic", 1))
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "e")
	if _, err := Status(root, specAt(root, "started", "e"), "done", "", now); err != nil {
		t.Fatal(err)
	}
}

func TestStatusDoneWithUntickedCriteriaStillSets(t *testing.T) {
	root := startedStore(t)
	open, err := Status(root, specAt(root, "started", "s"), "done", "", now)
	if err != nil || len(open) != 2 {
		t.Fatalf("open = %v, err = %v", open, err)
	}
}

func TestApproveWithUnreadableFrontmatterKeepsItsOwnRefusal(t *testing.T) {
	root := newStore(t)
	write(t, filepath.Join(root, "p/draft/bad.md"), "no frontmatter here\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "bad")
	h := head(t, root)
	err := Approve(root, specAt(root, "draft", "bad"), "ok", "not run", now)
	if err == nil || strings.Contains(err.Error(), "directed by the user") {
		t.Fatalf("err = %v", err)
	}
	untouched(t, root, h)
}
