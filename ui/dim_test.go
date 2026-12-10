package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/styles"
	"github.com/charmbracelet/x/ansi"

	"spx/store"
)

const faintOn = "\x1b[2m"

func bodyLines(out string) []string { return strings.Split(out, "\n")[2:] }

// panes splits a body line at the separator.
func panes(l string) (list, spec string) {
	list, spec, _ = strings.Cut(l, "│")
	return list, spec
}

func TestSplitTintsTheUnfocusedPane(t *testing.T) {
	m := start(t, fixture(3), 120, 20)
	for _, l := range bodyLines(m.render())[:3] {
		list, spec := panes(l)
		if strings.Contains(list, tintOn) {
			t.Fatalf("list focused: list tinted in %q", l)
		}
		if !strings.Contains(spec, tintOn) {
			t.Fatalf("list focused: spec pane not tinted in %q", l)
		}
	}
	for _, l := range bodyLines(press(t, m, "tab").render())[:3] {
		list, spec := panes(l)
		if !strings.HasPrefix(list, tintOn) {
			t.Fatalf("spec focused: list not tinted in %q", l)
		}
		if strings.Contains(spec, tintOn) {
			t.Fatalf("spec focused: spec pane tinted in %q", l)
		}
	}
}

func TestUnfocusedSelectedRowIsLowerContrastThanFocused(t *testing.T) {
	m := start(t, fixture(3), 120, 20)
	focused, _ := panes(bodyLines(m.render())[0])
	unfocused := bodyLines(press(t, m, "tab").render())
	row, _ := panes(unfocused[0])
	next, _ := panes(unfocused[1])
	if !strings.Contains(focused, "\x1b[7") {
		t.Fatalf("focused selected row is not reverse video: %q", focused)
	}
	if !strings.Contains(row, "\x1b[1;4") || strings.Contains(row, "[7") || strings.Contains(row, ";7") {
		t.Fatalf("unfocused selected row is not bold + underline without reverse: %q", row)
	}
	if strings.Contains(next, "\x1b[1;4") {
		t.Fatalf("unselected row is bold + underline: %q", next)
	}
	if strings.Contains(next, ";7") || strings.Contains(next, "[7") {
		t.Fatalf("unselected row looks selected: %q", next)
	}
}

func TestNarrowLayoutIsNotTinted(t *testing.T) {
	m := start(t, fixture(3), 80, 20)
	for name, out := range map[string]string{"list": m.render(), "spec": press(t, m, "tab").render()} {
		if strings.Contains(out, tintOn) {
			t.Fatalf("narrow %s is tinted", name)
		}
	}
	if !strings.Contains(m.render(), "\x1b[7m") {
		t.Fatal("narrow list lost its reverse-video selected row")
	}
}

// contextRowModel lists a non-matching parent ("Umbrella") above its matching child ("Zebra kid").
func contextRowModel(t *testing.T, width int) Model {
	t.Helper()
	specs := []store.Spec{
		{Project: "proj", Status: "draft", Slug: "epic", Title: "Umbrella", Type: "epic", Priority: 2},
		{Project: "proj", Status: "draft", Slug: "kid", Title: "Zebra kid", Type: "feature", Parent: "epic", Priority: 2},
		{Project: "proj", Status: "draft", Slug: "kid2", Title: "Zebra two", Type: "feature", Parent: "epic", Priority: 3},
	}
	m := New("/store", specs, styles.AsciiStyle)
	m.query = "zebra"
	m.specs = m.visible()
	return send(t, m, tea.WindowSizeMsg{Width: width, Height: 20})
}

func TestUnfocusedListKeepsFilterDimmingAndMarks(t *testing.T) {
	m := press(t, contextRowModel(t, 120), "j", "tab")
	var umbrella, kid string
	for _, l := range bodyLines(m.render()) {
		l, _ = panes(l)
		switch plain := ansi.Strip(l); {
		case strings.Contains(plain, "Umbrella"):
			umbrella = l
		case strings.Contains(plain, "Zebra two"): // the selected row is "Zebra kid"
			kid = l
		}
	}
	if umbrella == "" || kid == "" {
		t.Fatalf("rows not found: %q / %q", umbrella, kid)
	}
	if !strings.Contains(umbrella, faintOn) {
		t.Fatalf("non-matching row is not dimmed: %q", umbrella)
	}
	if strings.Contains(kid, faintOn) {
		t.Fatalf("matching row is dimmed: %q", kid)
	}
	if !strings.Contains(kid, "33mZebra") {
		t.Fatalf("filter match mark is lost: %q", kid)
	}
	if !strings.Contains(kid, "\x1b[33m●") {
		t.Fatalf("state glyph color is lost: %q", kid)
	}
}

func TestTintedResumesAfterEveryReset(t *testing.T) {
	if tintOn != "\x1b[100m" {
		t.Fatalf("tint is %q, want ANSI bright black background", tintOn)
	}
	for _, reset := range []string{"\x1b[0m", "\x1b[m", "\x1b[49m", "\x1b[0;31m", "\x1b[39;49m", "\x1b[1;49m"} {
		got := tinted("a" + reset + "b")
		if want := tintOn + "a" + reset + tintOn + "b\x1b[0m"; got != want {
			t.Errorf("after %q: got %q, want %q", reset, got, want)
		}
	}
	for _, keep := range []string{"\x1b[1m", "\x1b[31m", "\x1b[0;41m", "\x1b[0;48;5;22m", "\x1b[0;48;2;1;2;3m", "\x1b[0;102m", "\x1b[38;5;49m"} {
		if got := tinted("a" + keep + "b"); strings.Count(got, tintOn) != 1 {
			t.Errorf("tint re-asserted after %q, which keeps the span's own style: %q", keep, got)
		}
	}
}
