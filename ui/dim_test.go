package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/styles"

	"spx/store"
)

// contextRowModel lists a non-matching parent ("Umbrella") above its matching child ("Zebra kid").
func contextRowModel(t *testing.T, width int) Model {
	t.Helper()
	specs := []store.Spec{
		{Project: "proj", Status: "draft", Slug: "epic", Title: "Umbrella", Type: "epic", Priority: 2},
		{Project: "proj", Status: "draft", Slug: "kid", Title: "Zebra kid", Type: "feature", Parent: "epic", Priority: 2},
	}
	m := New("/store", specs, styles.AsciiStyle)
	m.query = "zebra"
	m.specs = m.visible()
	return send(t, m, tea.WindowSizeMsg{Width: width, Height: 20})
}

func TestUnfocusedListMutesNonMatchingRows(t *testing.T) {
	m := press(t, contextRowModel(t, 120), "j", "tab")
	var umbrella, kid string
	for _, l := range bodyLines(m.render()) {
		l, _, _ = strings.Cut(l, "│")
		switch {
		case strings.Contains(l, "Umbrella"):
			umbrella = l
		case strings.Contains(l, "Zebra"):
			kid = l
		}
	}
	if umbrella == "" || kid == "" {
		t.Fatalf("rows not found: %q / %q", umbrella, kid)
	}
	if !strings.Contains(umbrella, ";90m") {
		t.Fatalf("non-matching row is not muted: %q", umbrella)
	}
	if strings.Contains(kid, ";90m") {
		t.Fatalf("matching row is muted: %q", kid)
	}
}

func TestNarrowFilteredListKeepsPlainDimming(t *testing.T) {
	m := contextRowModel(t, 80)
	if out := m.render(); strings.Contains(out, ";90m") || strings.Contains(out, softBg) {
		t.Fatalf("narrow list uses split-only styling: %q", out)
	}
	if out := press(t, m, "tab").render(); strings.Contains(out, ";90m") {
		t.Fatalf("narrow spec pane uses split-only styling: %q", out)
	}
}

func TestFaintedResumesAfterEveryReset(t *testing.T) {
	for _, reset := range []string{"\x1b[0m", "\x1b[m", "\x1b[22m", "\x1b[0;31m"} {
		got := fainted("a" + reset + "b")
		if want := faintOn + "a" + reset + faintOn + "b\x1b[0m"; got != want {
			t.Errorf("after %q: got %q, want %q", reset, got, want)
		}
	}
	if got := fainted("a\x1b[1mb"); strings.Count(got, faintOn) != 1 {
		t.Errorf("faint re-asserted after a sequence that does not end it: %q", got)
	}
}

const (
	faintOn = "\x1b[2m"
	softBg  = ";100m"
)

func bodyLines(out string) []string { return strings.Split(out, "\n")[2:] }

func TestSplitDimsTheUnfocusedPane(t *testing.T) {
	m := start(t, fixture(3), 120, 20)
	listFocused := m.render()
	specFocused := press(t, m, "tab").render()

	// With the list focused, the spec pane (right of the separator) is faint.
	for _, l := range bodyLines(listFocused)[:3] {
		left, right, ok := strings.Cut(l, "│")
		if !ok || !strings.Contains(right, faintOn) {
			t.Fatalf("list focused: spec pane not faint in %q", l)
		}
		if strings.HasPrefix(left, faintOn) {
			t.Fatalf("list focused: list faint in %q", l)
		}
	}
	// With the spec focused, the list is faint and the spec pane is not.
	for _, l := range bodyLines(specFocused)[:3] {
		left, right, _ := strings.Cut(l, "│")
		if !strings.HasPrefix(left, faintOn) {
			t.Fatalf("spec focused: list not faint in %q", l)
		}
		if strings.Contains(right, faintOn) {
			t.Fatalf("spec focused: spec pane faint in %q", l)
		}
	}
}

func TestSplitSoftensTheSelectedRowWhenTheSpecHasFocus(t *testing.T) {
	m := start(t, fixture(3), 120, 20)
	focused := bodyLines(m.render())[0]
	unfocused := bodyLines(press(t, m, "tab").render())
	if !strings.Contains(focused, "\x1b[7m") {
		t.Fatalf("focused selected row is not reverse video: %q", focused)
	}
	if strings.Contains(unfocused[0], "\x1b[7m") || !strings.Contains(unfocused[0], softBg) {
		t.Fatalf("unfocused selected row is not a soft background: %q", unfocused[0])
	}
	if strings.Contains(unfocused[1], softBg) {
		t.Fatalf("unselected row has the selected background: %q", unfocused[1])
	}
}

func TestNarrowLayoutIsNotDimmed(t *testing.T) {
	m := start(t, fixture(3), 80, 20)
	for name, out := range map[string]string{"list": m.render(), "spec": press(t, m, "tab").render()} {
		if strings.Contains(out, softBg) {
			t.Fatalf("narrow %s uses the split layout's soft background", name)
		}
		for _, l := range bodyLines(out)[:3] {
			if strings.HasPrefix(l, faintOn) {
				t.Fatalf("narrow %s body is faint: %q", name, l)
			}
		}
	}
	if !strings.Contains(m.render(), "\x1b[7m") {
		t.Fatal("narrow list lost its reverse-video selected row")
	}
}
