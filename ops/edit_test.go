package ops

import (
	"fmt"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const sample = `---
title: A spec   # keep this
type: feature
priority: 2
depends-on:
  - other
unknown-field: "x: y"
approved:
---

Body.

## Acceptance criteria

- [ ] it works

## Log

- 2026-10-01: first
`

func TestSetFieldChangesOnlyTheTargetLine(t *testing.T) {
	got, err := SetField([]byte(sample), "type", "bug")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "type: feature", "type: bug", 1)
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetFieldKeepsTheInlineComment(t *testing.T) {
	got, err := SetField([]byte(sample), "title", "New title")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "title: A spec   # keep this", "title: New title   # keep this", 1)
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetFieldClearsAndFills(t *testing.T) {
	filled, err := SetField([]byte(sample), "approved", "2026-10-12")
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(sample, "approved:\n", "approved: 2026-10-12\n", 1); string(filled) != want {
		t.Fatalf("filled:\n%s", filled)
	}
	cleared, err := SetField(filled, "approved", "")
	if err != nil {
		t.Fatal(err)
	}
	if string(cleared) != sample {
		t.Fatalf("cleared:\n%s", cleared)
	}
}

func TestSetFieldInsertsInTemplateOrder(t *testing.T) {
	in := "---\ntitle: T\ndepends-on:\n  - a\napproved:\n---\nBody\n"
	got, err := SetField([]byte(in), "parent", "p")
	if err != nil {
		t.Fatal(err)
	}
	if want := "---\ntitle: T\ndepends-on:\n  - a\nparent: p\napproved:\n---\nBody\n"; string(got) != want {
		t.Fatalf("got:\n%s", got)
	}
	got, err = SetField([]byte("---\n---\nBody\n"), "title", "T")
	if err != nil || string(got) != "---\ntitle: T\n---\nBody\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestSetFieldRefusesNonScalarAndMissingFrontmatter(t *testing.T) {
	if _, err := SetField([]byte(sample), "depends-on", "x"); err == nil {
		t.Error("overwrote a list field")
	}
	if _, err := SetField([]byte("no frontmatter\n"), "title", "x"); err == nil {
		t.Error("edited a file without frontmatter")
	}
}

func TestSetFieldValuesRoundTripThroughYAML(t *testing.T) {
	for _, value := range []string{
		"plain", "has: colon", "has # hash", `say "hi"`, "it's", " leading", "trailing ", "a\\b",
		"true", "123", "null", "- dash", "2026-10-12", "ünïcode: ok",
	} {
		out, err := SetField([]byte(sample), "title", value)
		if err != nil {
			t.Fatal(err)
		}
		front := strings.SplitN(string(out), "---\n", 3)[1]
		var fm map[string]yaml.Node
		if err := yaml.Unmarshal([]byte(front), &fm); err != nil {
			t.Fatalf("%q: %v\n%s", value, err, front)
		}
		if got := fm["title"].Value; got != value {
			t.Errorf("title %q read back as %q", value, got)
		}
		if rest := strings.Replace(string(out), "title: "+yamlScalar(value)+"   # keep this", "title: A spec   # keep this", 1); rest != sample {
			t.Errorf("%q changed more than the title line:\n%s", value, out)
		}
	}
}

func TestAppendLog(t *testing.T) {
	const entry = "- 2026-10-12: new\n"
	tests := []struct{ name, in, want string }{
		{"section present", sample, sample + entry},
		{"section followed by a heading", "# T\n\n## Log\n\n- a\n\n## Notes\n\nx\n", "# T\n\n## Log\n\n- a\n" + entry + "\n## Notes\n\nx\n"},
		{"empty section", "# T\n\n## Log\n", "# T\n\n## Log\n\n" + entry},
		{"missing section", "# T\n\nBody\n", "# T\n\nBody\n\n## Log\n\n" + entry},
		{"missing section, no final newline", "# T\n\nBody", "# T\n\nBody\n\n## Log\n\n" + entry},
		{
			"fenced code with headings",
			"## Log\n\n- a\n\n```md\n## Log\n## Other\n```\n\n- b\n",
			"## Log\n\n- a\n\n```md\n## Log\n## Other\n```\n\n- b\n" + entry,
		},
		{
			"fenced Log heading is not the section",
			"```\n## Log\n```\n",
			"```\n## Log\n```\n\n## Log\n\n" + entry,
		},
	}
	for _, tt := range tests {
		if got := string(AppendLog([]byte(tt.in), "2026-10-12", "new")); got != tt.want {
			t.Errorf("%s:\ngot:\n%s\nwant:\n%s", tt.name, got, tt.want)
		}
	}
}

func TestSetFieldKeepsCommentsAfterQuotedValues(t *testing.T) {
	tests := []struct{ old, want string }{
		{`title: "A: b"   # c`, `title: New   # c`},
		{`title: "a # b"  # note`, `title: New  # note`},
		{`title: "say \"hi\""  # note`, `title: New  # note`},
		{`title: 'it''s'  # note`, `title: New  # note`},
		{`title: 'x' # note`, `title: New # note`},
		{`title: "no comment"`, `title: New`},
		{`title:   # only a comment`, `title: New # only a comment`},
	}
	for _, tt := range tests {
		got, err := SetField([]byte("---\n"+tt.old+"\n---\nBody\n"), "title", "New")
		if err != nil {
			t.Fatal(err)
		}
		if want := "---\n" + tt.want + "\n---\nBody\n"; string(got) != want {
			t.Errorf("%s:\ngot  %q\nwant %q", tt.old, got, want)
		}
	}
}

func TestSetFieldWritesNullWordsAsStrings(t *testing.T) {
	for _, value := range []string{"null", "Null", "NULL"} {
		out, err := SetField([]byte(sample), "title", value)
		if err != nil {
			t.Fatal(err)
		}
		front := strings.SplitN(string(out), "---\n", 3)[1]
		var fm map[string]yaml.Node
		if err := yaml.Unmarshal([]byte(front), &fm); err != nil {
			t.Fatal(err)
		}
		if n := fm["title"]; n.Tag != "!!str" || n.Value != value {
			t.Errorf("%q read back as tag %s, value %q", value, n.Tag, n.Value)
		}
	}
}

func TestSetFieldInsertsAfterAnUnindentedList(t *testing.T) {
	in := "---\ntitle: T\ndepends-on:\n- a\n- b\napproved:\n---\nBody\n"
	got, err := SetField([]byte(in), "parent", "p")
	if err != nil {
		t.Fatal(err)
	}
	if want := "---\ntitle: T\ndepends-on:\n- a\n- b\nparent: p\napproved:\n---\nBody\n"; string(got) != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestSetFieldMatchesTheWholeKey(t *testing.T) {
	got, err := SetField([]byte("---\ntitle-extra: x\n---\nBody\n"), "title", "T")
	if err != nil {
		t.Fatal(err)
	}
	if want := "---\ntitle: T\ntitle-extra: x\n---\nBody\n"; string(got) != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestAppendLogMatchesAHeadingWithTrailingSpaces(t *testing.T) {
	got := string(AppendLog([]byte("# T\n\n## Log  \n\n- a\n"), "2026-10-12", "new"))
	if want := "# T\n\n## Log  \n\n- a\n- 2026-10-12: new\n"; got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestCodeOfMapsThroughTheExitCodeList(t *testing.T) {
	if CodeOf(nil) != CodeOK || CodeOf(fail(CodeConflict, "x")) != CodeConflict {
		t.Error("known codes not kept")
	}
	if CodeOf(fmt.Errorf("plain")) != CodeTool || CodeOf(&Error{Code: 42, Msg: "x"}) != CodeTool {
		t.Error("unknown errors and codes should map to tool failure")
	}
}

func TestExitCodesAreComplete(t *testing.T) {
	for i, c := range ExitCodes {
		if c.Code != i || c.Name == "" || c.Meaning == "" {
			t.Errorf("exit code %d: %+v", i, c)
		}
	}
	if len(ExitCodes) != CodeMigration+1 {
		t.Errorf("%d codes listed", len(ExitCodes))
	}
}

func TestAppendLogCRLF(t *testing.T) {
	in := "Out.\r\n\r\n## Log\r\n\r\n- 2026-01-01: a\r\n\r\n## Design\r\n"
	want := "Out.\r\n\r\n## Log\r\n\r\n- 2026-01-01: a\r\n- 2026-01-02: b\r\n\r\n## Design\r\n"
	if got := string(AppendLog([]byte(in), "2026-01-02", "b")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := string(AppendLog([]byte("Out.\r\n"), "2026-01-02", "b")); got != "Out.\r\n\r\n## Log\r\n\r\n- 2026-01-02: b\r\n" {
		t.Errorf("created: %q", got)
	}
}

func TestAppendLogRepeatedLog(t *testing.T) {
	in := "## Log\n- 2026-01-01: a\n## Design\nx\n## Log\n- 2026-01-02: z\n"
	want := "## Log\n- 2026-01-01: a\n- 2026-01-03: b\n## Design\nx\n## Log\n- 2026-01-02: z\n"
	if got := string(AppendLog([]byte(in), "2026-01-03", "b")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAppendLogCRLFEdges(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"heading only", "Out.\r\n\r\n## Log\r\n", "Out.\r\n\r\n## Log\r\n\r\n- 2026-01-02: b\r\n"},
		{"create after a blank line", "Out.\r\n\r\n", "Out.\r\n\r\n## Log\r\n\r\n- 2026-01-02: b\r\n"},
		{"one pasted CRLF line in an LF file", "Out.\r\n\n## Log\n\n- 2026-01-01: a\n", "Out.\r\n\n## Log\n\n- 2026-01-01: a\n- 2026-01-02: b\n"},
	}
	for _, c := range cases {
		if got := string(AppendLog([]byte(c.in), "2026-01-02", "b")); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
