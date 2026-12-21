package store

import (
	"reflect"
	"testing"
)

func names(s Sections) []string {
	var out []string
	for _, sec := range s.List {
		out = append(out, sec.Name)
	}
	return out
}

func TestParseSections(t *testing.T) {
	cases := []struct {
		name, text string
		names      []string
		dups       []string
		unclosed   int
	}{
		{"plain", "Out.\n\n## A\nx\n## B\ny\n", []string{"A", "B"}, nil, -1},
		{"heading in fence", "## A\n```\n## B\n```\n", []string{"A"}, nil, -1},
		{"tilde fence", "## A\n~~~\n## B\n~~~\n## C\n", []string{"A", "C"}, nil, -1},
		{"other marker does not close", "## A\n```\n~~~\n## B\n```\n## C\n", []string{"A", "C"}, nil, -1},
		{"crlf headings", "## A\r\nx\r\n## B \t\r\n", []string{"A", "B"}, nil, -1},
		{"repeated heading", "## A\n## B\n## A\n## A\n", []string{"A", "B", "A", "A"}, []string{"A"}, -1},
		{"two repeated", "## A\n## B\n## B\n## A\n", []string{"A", "B", "B", "A"}, []string{"B", "A"}, -1},
		{"unclosed fence", "## A\n```\n## B\n", []string{"A"}, nil, 1},
		{"near miss", "##A\n###  B\n## \n", []string{""}, nil, -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParseSections(c.text)
			if !reflect.DeepEqual(names(got), c.names) && !(len(got.List) == 0 && len(c.names) == 0) {
				t.Errorf("names = %q, want %q", names(got), c.names)
			}
			if !reflect.DeepEqual(got.Duplicates, c.dups) {
				t.Errorf("Duplicates = %q, want %q", got.Duplicates, c.dups)
			}
			if got.UnclosedFence != c.unclosed {
				t.Errorf("UnclosedFence = %d, want %d", got.UnclosedFence, c.unclosed)
			}
		})
	}
}

func TestParseSectionsContent(t *testing.T) {
	got := ParseSections("Out.\n## A\nx\n```\n## B\n```\ny\n")
	if !reflect.DeepEqual(got.Preamble, []string{"Out."}) {
		t.Errorf("Preamble = %q", got.Preamble)
	}
	a, ok := got.Find("A")
	if !ok || a.Heading != 1 {
		t.Fatalf("Find(A) = %+v, %v", a, ok)
	}
	want := []Line{{2, "x", false}, {3, "```", true}, {4, "## B", true}, {5, "```", true}, {6, "y", false}, {7, "", false}}
	if !reflect.DeepEqual(a.Content, want) {
		t.Errorf("Content = %+v, want %+v", a.Content, want)
	}
	if _, ok := got.Find("B"); ok {
		t.Error("a heading in a fence was found")
	}
}

func TestFindTakesFirst(t *testing.T) {
	sec, _ := ParseSections("## A\none\n## A\ntwo\n").Find("A")
	if sec.Heading != 0 || sec.Content[0].Text != "one" {
		t.Errorf("Find = %+v", sec)
	}
}

func TestLastLogCRLFAndRepeated(t *testing.T) {
	if got := lastLog("## Log\r\n\r\n- 2026-01-02: a\r\n  b\r\n"); got != (LogEntry{"2026-01-02", "a b"}) {
		t.Errorf("crlf = %+v", got)
	}
	if got := lastLog("## Log\n- 2026-01-02: a\n## Log\n- 2026-01-03: b\n"); got != (LogEntry{"2026-01-02", "a"}) {
		t.Errorf("repeated = %+v", got)
	}
	if got := lastLog("```\n## Log\n- 2026-01-02: a\n"); got != (LogEntry{}) {
		t.Errorf("unclosed fence = %+v", got)
	}
}

func TestParseCriteriaUnclosedFence(t *testing.T) {
	if got := ParseCriteria([]byte("## Acceptance criteria\n- [ ] a\n```\n- [ ] b\n## Design\n")); len(got) != 1 {
		t.Errorf("got %+v", got)
	}
	if got := ParseCriteria([]byte("```\n## Acceptance criteria\n- [ ] a\n")); got != nil {
		t.Errorf("got %+v", got)
	}
}
