package store

import "strings"

// Line is one line of a section's content.
type Line struct {
	N     int    // 0-based index in the text that was parsed
	Text  string // the line as written, a trailing carriage return included
	Fence bool   // the line is a fence marker or inside a fenced code block
}

// Section is one "## " section of a spec body.
type Section struct {
	Name    string // the heading text after "## ", trailing spaces, tabs and carriage return removed
	Heading int    // 0-based index of the heading line
	Content []Line // the lines after the heading up to the next heading, fenced ones flagged
}

// Lines is the section's content as text, fenced lines included.
func (s Section) Lines() []string {
	out := make([]string, len(s.Content))
	for i, l := range s.Content {
		out[i] = l.Text
	}
	return out
}

// Sections is a spec body split into its "## " sections. Headings inside fenced code don't
// count. It reports what it finds; it never refuses a text.
type Sections struct {
	Preamble []string  // the lines before the first heading
	List     []Section // every heading in order, repeated ones included
	// Duplicates are the names that head more than one section, each once, in order of
	// their second appearance.
	Duplicates []string
	// UnclosedFence is the 0-based line of a fence that is never closed, or -1. The text
	// after it is fenced code, so it holds no section.
	UnclosedFence int
}

// ParseSections splits text into its sections. A heading is "## " and a name, with trailing
// spaces, tabs and a carriage return allowed; near misses are not recognized.
func ParseSections(text string) Sections {
	res := Sections{UnclosedFence: -1}
	fence, opened := "", -1
	seen := map[string]bool{}
	dup := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		fenced := false
		if marker := FenceMarker(line); marker != "" {
			fenced = true
			switch fence {
			case "":
				fence, opened = marker, i
			case marker:
				fence = ""
			}
		} else if fence != "" {
			fenced = true
		} else if strings.HasPrefix(line, "## ") {
			name := strings.TrimRight(line[3:], " \t\r")
			if seen[name] && !dup[name] {
				dup[name] = true
				res.Duplicates = append(res.Duplicates, name)
			}
			seen[name] = true
			res.List = append(res.List, Section{Name: name, Heading: i})
			continue
		}
		if len(res.List) == 0 {
			res.Preamble = append(res.Preamble, line)
			continue
		}
		cur := &res.List[len(res.List)-1]
		cur.Content = append(cur.Content, Line{N: i, Text: line, Fence: fenced})
	}
	if fence != "" {
		res.UnclosedFence = opened
	}
	return res
}

// Find is the first section called name.
func (s Sections) Find(name string) (Section, bool) {
	for _, sec := range s.List {
		if sec.Name == name {
			return sec, true
		}
	}
	return Section{}, false
}
