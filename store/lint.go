package store

import (
	"fmt"
	"regexp"
	"strings"
)

// Finding is one structural problem Lint found in a spec body.
type Finding struct {
	Line    int    // 1-based line in the file
	Code    string // a short stable name for the kind of problem
	Message string // what is wrong and how to fix it, led by "line N: "
}

// KnownSections are the section names spx reads.
var KnownSections = []string{"Acceptance criteria", "Verification", "Design", "Boundaries", "Out of scope", "Context", "Log"}

var (
	skippedBox = regexp.MustCompile(`^\s*(?:[*+]|\d+[.)])\s+\[[ xX]\]|^-\s+\[\](?:\s|$)|^-\s{2,}\[[ xX]\]`)
	emptyBox   = regexp.MustCompile(`^- \[[ xX]\]\s*$`)
)

// Lint checks a spec body for structure the parsers skip silently. text is the body (the
// file after the frontmatter) and firstLine the 1-based file line of its first line. An
// epic needs no acceptance criteria. Every finding is returned, in line order.
func Lint(text string, epic bool, firstLine int) []Finding {
	var out []Finding
	add := func(i int, code, format string, args ...any) {
		n := firstLine + i
		out = append(out, Finding{Line: n, Code: code, Message: fmt.Sprintf("line %d: ", n) + fmt.Sprintf(format, args...)})
	}
	lines := strings.Split(text, "\n")

	for i, l := range lines {
		if strings.HasSuffix(l, "\r") {
			add(i, "crlf", "the body has Windows line endings (CRLF); save it with LF endings")
			break
		}
	}

	// Near-miss headings, outside code fences.
	fence := ""
	for i, line := range lines {
		if m := FenceMarker(line); m != "" {
			switch fence {
			case "":
				fence = m
			case m:
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		t := strings.TrimRight(line, " \t\r")
		if name, ok := nearMiss(t); ok && t != "## "+name {
			if strings.HasPrefix(t, "#") {
				add(i, "bad-heading", "%q is not the section heading; write %q", t, "## "+name)
			} else {
				add(i, "label", "%q is a label, not a section; write %q", t, "## "+name)
			}
		}
	}

	parsed := ParseSections(text)
	if parsed.UnclosedFence >= 0 {
		add(parsed.UnclosedFence, "unclosed-fence", "this code fence is never closed; close it with a matching line")
	}
	seen := map[string]bool{}
	for _, sec := range parsed.List {
		if !isKnown(sec.Name) {
			continue
		}
		if seen[sec.Name] {
			add(sec.Heading, "duplicate-section", "a second %q section; keep one and merge the text", "## "+sec.Name)
		}
		seen[sec.Name] = true
	}

	if sec, ok := parsed.Find("Acceptance criteria"); ok {
		for _, l := range sec.Content {
			if l.Fence {
				continue
			}
			t := strings.TrimSuffix(l.Text, "\r")
			if emptyBox.MatchString(t) {
				add(l.N, "empty-criterion", "the criterion %q has no text; write the criterion after the box", t)
			} else if skippedBox.MatchString(t) {
				add(l.N, "bad-criterion", "%q looks like a criterion but is not one; write it as \"- [ ] text\" (a dash, a space, the box, a space)", t)
			}
		}
	}
	if !epic && len(ParseCriteria([]byte(text))) == 0 {
		if sec, ok := parsed.Find("Acceptance criteria"); ok {
			add(sec.Heading, "no-criteria", "\"## Acceptance criteria\" has no \"- [ ] \" items; add at least one")
		} else {
			add(0, "no-criteria", "the spec has no \"## Acceptance criteria\" section with \"- [ ] \" items; add one")
		}
	}

	if sec, ok := parsed.Find("Log"); ok {
		cont := false
		for _, l := range sec.Content {
			t := strings.TrimSuffix(l.Text, "\r")
			if l.Fence {
				cont = false
				continue
			}
			if strings.TrimSpace(t) == "" {
				cont = false
				continue
			}
			if _, _, ok := entryLine(t); ok {
				cont = true
				continue
			}
			if cont && strings.HasPrefix(t, "  ") {
				continue
			}
			add(l.N, "bad-log", "%q is not a Log line; write \"- YYYY-MM-DD: text\"", t)
			cont = true
		}
	}

	sortFindings(out)
	return out
}

func sortFindings(f []Finding) {
	for i := 1; i < len(f); i++ {
		for j := i; j > 0 && f[j].Line < f[j-1].Line; j-- {
			f[j], f[j-1] = f[j-1], f[j]
		}
	}
}

func isKnown(name string) bool {
	for _, k := range KnownSections {
		if k == name {
			return true
		}
	}
	return false
}

// nearMiss reports the known section a line that is just a name (with optional leading
// "#" marks, bold marks and a colon) spells, in any case.
func nearMiss(line string) (string, bool) {
	s := strings.TrimSpace(line)
	s = strings.TrimSpace(strings.TrimLeft(s, "#"))
	for range 2 {
		for _, b := range []string{"**", "__"} {
			if len(s) > 2*len(b) && strings.HasPrefix(s, b) && strings.HasSuffix(s, b) {
				s = strings.TrimSpace(s[len(b) : len(s)-len(b)])
			}
		}
		s = strings.TrimSpace(strings.TrimSuffix(s, ":"))
	}
	for _, k := range KnownSections {
		if strings.EqualFold(s, k) {
			return k, true
		}
	}
	return "", false
}
