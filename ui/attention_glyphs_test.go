package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"spx/store"
)

// attLineWith is the first styled line of the attention view whose text contains want.
func attLineWith(t *testing.T, m Model, want string) string {
	t.Helper()
	for _, l := range strings.Split(m.attentionView(), "\n") {
		if strings.Contains(ansi.Strip(l), want) {
			return l
		}
	}
	t.Fatalf("no line contains %q:\n%s", want, ansi.Strip(m.attentionView()))
	return ""
}

// unfolded is the group fixture's view with every group open and the first header selected.
func unfolded(t *testing.T) Model {
	t.Helper()
	m := groupModel(t, 100, 60, "")
	m.flipped[groupNotYet], m.flipped[groupBlocked] = true, true
	return press(t, m, "g")
}

func TestAttentionRowsStartWithTheStateGlyph(t *testing.T) {
	m := unfolded(t)
	for _, c := range []struct{ row, start string }{
		{"Title review", "\x1b[33m●\x1b[m Review    proj"},   // DECIDE
		{"Title e-finished", "\x1b[32m○\x1b[m Close     "},   // a Close epic shows its own state
		{"Title ready", "\x1b[32m○\x1b[m Start     "},        // START NEXT
		{"Title clean", "\x1b[33m●\x1b[m Approve   "},        // APPROVE
		{"Title working", "\x1b[34m◐\x1b[m started   "},      // AGENT WORKING
		{"Title bare-waiting", "\x1b[33m●\x1b[m Refine    "}, // NOT YET
		{"Title e-empty", "\x1b[34m◐\x1b[m Split     "},      // NOT YET, a started epic
		{"Title blocked", "\x1b[31m⊘\x1b[m approved  "},      // BLOCKED
	} {
		if got := attLineWith(t, m, c.row); !strings.HasPrefix(got, c.start) {
			t.Errorf("%s: row %q, want it to start %q", c.row, got, c.start)
		}
	}
}

func TestAttentionHeaderGlyphColors(t *testing.T) {
	// The last line is a row, so every header is unselected.
	m := press(t, unfolded(t), "G")
	for _, want := range []string{
		"\x1b[1;33m●\x1b[m\x1b[1m DECIDE (6)\x1b[m",
		"\x1b[1;32m○\x1b[m\x1b[1m START NEXT (5)\x1b[m",
		"\x1b[1;33m✎\x1b[m\x1b[1m APPROVE (4)\x1b[m",
		"\x1b[1;34m◐\x1b[m\x1b[1m AGENT WORKING (2)\x1b[m",
		"\x1b[1m… NOT YET (4)\x1b[m",
		"\x1b[1;31m⊘\x1b[m\x1b[1m BLOCKED (1)\x1b[m",
	} {
		if !strings.Contains(m.attentionView(), want) {
			t.Errorf("view lacks %q:\n%q", want, m.attentionView())
		}
	}
}

func TestAttentionSelectionKeepsTheGlyphColor(t *testing.T) {
	m := unfolded(t)
	check := func(text, start string) {
		t.Helper()
		got := attLineWith(t, m, text)
		if !strings.HasPrefix(got, start) || !strings.HasSuffix(got, " \x1b[m") || ansi.StringWidth(got) != 100 {
			t.Errorf("selected line %q, want it to start %q and be reversed over 100 cells", got, start)
		}
	}
	check("DECIDE", "\x1b[7;33m●\x1b[m\x1b[7m DECIDE (6)")
	m = press(t, m, "j")
	check("Title review", "\x1b[7;33m●\x1b[m\x1b[7m Review")
}

func TestAttentionNothingToDecideStaysFaint(t *testing.T) {
	m := attModel(t, attSpecs()[:1], 80, 30) // only the ready spec
	if got := attLineWith(t, m, "Nothing to decide."); got != "\x1b[2mNothing to decide.\x1b[m" {
		t.Errorf("note %q, want it faint", got)
	}
}

func TestAttentionNarrowRowsWithGlyphAgeAndNote(t *testing.T) {
	s := refined(attSpec("x", "draft", "", "2026-11-15", "", "gone"))
	s.Title = strings.Repeat("a", 40)
	for w := 1; w <= 60; w++ {
		m := attModel(t, []store.Spec{s}, w, 30)
		for _, selected := range []bool{false, true} {
			if selected {
				m = press(t, m, "j")
			}
			for _, l := range strings.Split(m.attentionView(), "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("width %d, selected %v: %q is wider", w, selected, ansi.Strip(l))
				}
			}
		}
	}
}
