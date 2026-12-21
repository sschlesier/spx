package store

import "strings"

// Criterion is one top-level item of the "## Acceptance criteria" list.
type Criterion struct {
	Number int    // 1-based position among the top-level items
	Ticked bool   // the checkbox is [x] or [X]
	Text   string // the item's first line after the checkbox, as written
	Line   int    // 0-based line index in the text that was parsed
}

// ParseCriteria returns the top-level "- [ ]", "- [x]" and "- [X]" items directly under
// "## Acceptance criteria" in text. Indented items, fenced code and other sections don't
// count. It returns nil when there are none.
func ParseCriteria(text []byte) []Criterion {
	sec, ok := ParseSections(string(text)).Find("Acceptance criteria")
	if !ok {
		return nil
	}
	var out []Criterion
	for _, l := range sec.Content {
		if l.Fence {
			continue
		}
		for _, box := range []string{"- [ ] ", "- [x] ", "- [X] "} {
			if strings.HasPrefix(l.Text, box) {
				out = append(out, Criterion{Number: len(out) + 1, Ticked: box != "- [ ] ", Text: strings.TrimSuffix(l.Text[len(box):], "\r"), Line: l.N})
				break
			}
		}
	}
	return out
}
