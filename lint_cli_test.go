package main

import (
	"strings"
	"testing"

	"spx/ops"
	"spx/store"
)

// guideExampleSpec is the guide's example spec without its markdown fence.
func guideExampleSpec() string {
	s := strings.TrimPrefix(guideExample, "```markdown\n")
	return strings.TrimSuffix(s, "```\n")
}

func TestGuideExampleHasNoFindings(t *testing.T) {
	s := guideExampleSpec()
	i := strings.Index(s, "\n---\n") + len("\n---\n")
	if f := store.Lint(s[i:], false, 1); len(f) != 0 {
		t.Errorf("%+v", f)
	}
}

const lintApproved = "---\ntitle: A\napproved: \"T, 2026-10-01: ok. Cold read: pass\"\n---\n\nOutcome.\n\n## Acceptance criteria\n\n- [ ] one\n\n## Design\n\n- d\n\n## Log\n\n- 2026-10-01: first\n"

func TestNewEditAndAmendRefuseAnUnreadableBody(t *testing.T) {
	bodies := map[string]struct{ in, msg string }{
		"plain labels":     {"---\ntitle: T\n---\n\nOutcome.\n\nAcceptance criteria:\n\n- [ ] one\n", `line 7: "Acceptance criteria:" is a label, not a section; write "## Acceptance criteria"`},
		"heading no items": {"---\ntitle: T\n---\n\nOutcome.\n\n## Acceptance criteria\n\nprose\n", "has no \"- [ ] \" items"},
		"two findings":     {"---\ntitle: T\n---\n\nOutcome.\n\n**Design**\n\n## Acceptance criteria\n\n* [ ] one\n", "line 7:"},
	}
	for name, tt := range bodies {
		t.Run(name, func(t *testing.T) {
			root := startedStore(t)
			commitFile(t, root, "p/draft/d.md", "---\ntitle: D\n---\n\nOutcome.\n"+crit)
			dir, file := draftFile(t, tt.in)
			head := gitOut(t, root, "rev-parse", "HEAD")
			for _, args := range [][]string{
				{"new", "p", file},
				{"edit", "p/d", file},
				{"amend", "p/s", file, "why"},
			} {
				r := runCLI(t, dir, args...)
				if r.code != ops.CodeUsage || !strings.Contains(r.stderr, tt.msg) || r.stdout != "" {
					t.Errorf("%v: code=%d stderr=%q", args, r.code, r.stderr)
				}
				if gitOut(t, root, "rev-parse", "HEAD") != head {
					t.Errorf("%v: HEAD moved", args)
				}
			}
		})
	}
}

func TestRefusalPrintsEveryFinding(t *testing.T) {
	gitStore(t)
	dir, file := draftFile(t, "---\ntitle: T\n---\n\nOutcome.\n\nDesign:\n\nBoundaries:\n\n## Acceptance criteria\n\n* [ ] one\n")
	r := runCLI(t, dir, "new", "p", file)
	if r.code != 2 || strings.Count(r.stderr, "\nline ")+strings.Count(r.stderr, "line ") < 3 {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
	for _, want := range []string{"line 7:", "line 9:", "line 13:"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("missing %s in %q", want, r.stderr)
		}
	}
}

func TestEditRefusesALabelledDesignOnAnApprovedSpec(t *testing.T) {
	root := gitStore(t)
	commitFile(t, root, "p/approved/a.md", lintApproved)
	head := gitOut(t, root, "rev-parse", "HEAD")
	in := strings.Replace(lintApproved, "## Design", "Design:", 1)
	dir, file := draftFile(t, in)
	r := runCLI(t, dir, "edit", "p/a", file)
	if r.code != 2 || !strings.Contains(r.stderr, `write "## Design"`) {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head {
		t.Error("HEAD moved")
	}
}

func TestNewEditAndAmendAcceptTheGuideExample(t *testing.T) {
	root := startedStore(t)
	ex := guideExampleSpec()
	dir, file := draftFile(t, ex)
	if r := runCLI(t, dir, "new", "p", file); r.code != 0 || r.stderr != "" {
		t.Errorf("new: code=%d stderr=%q", r.code, r.stderr)
	}
	commitFile(t, root, "p/draft/d.md", "---\ntitle: D\n---\n\nOutcome.\n"+crit+"\n## Log\n\n- 2026-01-01: Drafted\n")
	if r := runCLI(t, dir, "edit", "p/d", file); r.code != 0 || r.stderr != "" {
		t.Errorf("edit: code=%d stderr=%q", r.code, r.stderr)
	}
	stored := strings.Replace(startedFixture, "\n## Log\n\n- 2026-10-01: Started on branch b\n", "\n## Log\n\n- 2026-01-01: Drafted\n", 1)
	stored = strings.Replace(stored, "approved: \"Someone, 2026-10-01: ok\"\n", "", 1)
	stored = strings.Replace(stored, "status: in-progress\n", "", 1)
	commitFile(t, root, "p/started/s.md", stored)
	if r := runCLI(t, dir, "amend", "p/s", file, "why"); r.code != 0 || r.stderr != "" {
		t.Errorf("amend: code=%d stderr=%q", r.code, r.stderr)
	}
}

func TestARepeatedLogProblemIsRefusedOnAmend(t *testing.T) {
	root := startedStore(t)
	stored := strings.Replace(startedFixture, "- 2026-10-01: Started on branch b", "- Started on branch b", 1)
	stored = strings.Replace(stored, "approved: \"Someone, 2026-10-01: ok\"\n", "", 1)
	stored = strings.Replace(stored, "status: in-progress\n", "", 1)
	commitFile(t, root, "p/started/s.md", stored)
	dir, file := draftFile(t, stored)
	r := runCLI(t, dir, "amend", "p/s", file, "why")
	if r.code != 2 || !strings.Contains(r.stderr, "is not a Log line") {
		t.Errorf("code=%d stderr=%q", r.code, r.stderr)
	}
}
