package ui

import (
	"strings"
	"testing"
)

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
