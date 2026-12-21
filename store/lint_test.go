package store

import (
	"strings"
	"testing"
)

const goodBody = "\nOutcome.\n\n## Acceptance criteria\n\n- [ ] one\n- [x] two\n\n## Verification\n\n- go test\n\n## Log\n\n- 2026-01-01: Drafted\n  continued\n"

func codes(f []Finding) string {
	var c []string
	for _, x := range f {
		c = append(c, x.Code)
	}
	return strings.Join(c, ",")
}

func TestLint(t *testing.T) {
	tests := []struct {
		name string
		body string
		epic bool
		want string // codes, in line order; "" for none
		msg  string // a substring of the first message
	}{
		{"good", goodBody, false, "", ""},
		{"ticked only", "\n## Acceptance criteria\n\n- [x] done\n", false, "", ""},
		{"label", strings.Replace(goodBody, "## Verification", "Verification:", 1), false, "label", `line 9: "Verification:" is a label, not a section; write "## Verification"`},
		{"bold", strings.Replace(goodBody, "## Verification", "**Verification**", 1), false, "label", `write "## Verification"`},
		{"bold colon", strings.Replace(goodBody, "## Verification", "**Verification:**", 1), false, "label", ""},
		{"lowercase heading", strings.Replace(goodBody, "## Verification", "## verification", 1), false, "bad-heading", `write "## Verification"`},
		{"h3", strings.Replace(goodBody, "## Verification", "### Verification", 1), false, "bad-heading", ""},
		{"log colon", strings.Replace(goodBody, "## Log", "## Log:", 1), false, "bad-heading", `write "## Log"`},
		{"text after name", strings.Replace(goodBody, "## Verification", "Verification steps below", 1), false, "", ""},
		{"label in fence", goodBody + "\n```\nDesign:\n```\n", false, "", ""},
		{"no criteria section", "\nOutcome.\n\n## Verification\n\n- x\n", false, "no-criteria", ""},
		{"no items", "\n## Acceptance criteria\n\nprose\n", false, "no-criteria", ""},
		{"epic exempt", "\nOutcome.\n", true, "", ""},
		{"epic label", "\nOutcome.\n\nDesign:\n", true, "label", ""},
		{"star item", "\n## Acceptance criteria\n\n- [ ] ok\n* [ ] no\n", false, "bad-criterion", ""},
		{"plus item", "\n## Acceptance criteria\n\n- [ ] ok\n+ [ ] no\n", false, "bad-criterion", ""},
		{"numbered item", "\n## Acceptance criteria\n\n- [ ] ok\n1. [ ] no\n", false, "bad-criterion", ""},
		{"empty box", "\n## Acceptance criteria\n\n- [ ] ok\n- [] no\n", false, "bad-criterion", ""},
		{"two spaces", "\n## Acceptance criteria\n\n- [ ] ok\n-  [ ] no\n", false, "bad-criterion", ""},
		{"no text", "\n## Acceptance criteria\n\n- [ ] ok\n- [ ] \n- [x]\n", false, "empty-criterion,empty-criterion", ""},
		{"nested item ok", "\n## Acceptance criteria\n\n- [ ] ok\n  - [ ] sub\n", false, "", ""},
		{"skipped item elsewhere ok", goodBody + "\n## Design\n\n* [ ] x\n", false, "", ""},
		{"duplicate", goodBody + "\n## Verification\n\n- again\n", false, "duplicate-section", `a second "## Verification"`},
		{"duplicate unknown ok", goodBody + "\n## Notes\n\na\n\n## Notes\n\nb\n", false, "", ""},
		{"unclosed fence", goodBody + "\n```\ncode\n", false, "unclosed-fence", ""},
		{"crlf", strings.ReplaceAll(goodBody, "\n", "\r\n"), false, "crlf", ""},
		{"log text", strings.Replace(goodBody, "- 2026-01-01: Drafted", "- Drafted", 1), false, "bad-log", `write "- YYYY-MM-DD: text"`},
		{"log date", strings.Replace(goodBody, "- 2026-01-01:", "- 2026-1-1:", 1), false, "bad-log", ""},
		{"log stray unindented line", strings.Replace(goodBody, "  continued\n", "stray\n", 1), false, "bad-log", ""},
		{"single hash heading", strings.Replace(goodBody, "## Verification", "# Verification", 1), false, "bad-heading", ""},
		{"fenced box in criteria", strings.Replace(goodBody, "- [x] two\n", "- [x] two\n\n```\n* [ ] example\n```\n", 1), false, "", ""},
		{"log orphan continuation", strings.Replace(goodBody, "## Log\n", "## Log\n\n  stray\n", 1), false, "bad-log", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Lint(tt.body, tt.epic, 1)
			if codes(got) != tt.want {
				t.Fatalf("codes = %q, want %q: %+v", codes(got), tt.want, got)
			}
			if tt.msg != "" && !strings.Contains(got[0].Message, tt.msg) {
				t.Errorf("message = %q, want it to contain %q", got[0].Message, tt.msg)
			}
		})
	}
}

func TestLintReportsEveryFindingInLineOrderWithFileLines(t *testing.T) {
	body := "\nDesign:\n\n## Acceptance criteria\n\n* [ ] x\n"
	got := Lint(body, false, 10)
	if len(got) != 3 || got[0].Line != 11 || got[1].Line != 13 || got[2].Line != 15 {
		t.Fatalf("%+v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Line < got[i-1].Line {
			t.Errorf("not in line order: %+v", got)
		}
	}
}
