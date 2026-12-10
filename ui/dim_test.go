package ui

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/styles"
	"github.com/charmbracelet/x/ansi"

	"spx/store"
)

const faintOn = "\x1b[2m"

// bgSeq matches an SGR sequence that sets a background (40-47, 100-107 or 48).
var bgSeq = regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?(?:4[0-8]|10[0-7])(?:;|m)`)

func bodyLines(out string) []string { return strings.Split(out, "\n")[2:] }

// panes splits a body line at the separator.
func panes(l string) (list, spec string) {
	list, spec, _ = strings.Cut(l, "│")
	return list, spec
}

func TestSplitDimsOnlyTheUnfocusedList(t *testing.T) {
	m := start(t, fixture(3), 120, 20)
	for _, l := range bodyLines(m.render())[:3] {
		list, spec := panes(l)
		if strings.Contains(list, dimOn) {
			t.Fatalf("list focused: list dimmed in %q", l)
		}
		if strings.Contains(spec, dimOn) {
			t.Fatalf("list focused: spec pane dimmed in %q", l)
		}
	}
	for _, l := range bodyLines(press(t, m, "tab").render())[:3] {
		list, spec := panes(l)
		if !strings.HasPrefix(list, dimOn) {
			t.Fatalf("spec focused: list not dimmed in %q", l)
		}
		if strings.Contains(spec, dimOn) {
			t.Fatalf("spec focused: spec pane dimmed in %q", l)
		}
		if bgSeq.MatchString(list) {
			t.Fatalf("spec focused: list background changed in %q", l)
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

func TestNarrowLayoutIsNotDimmed(t *testing.T) {
	m := start(t, fixture(3), 80, 20)
	for name, out := range map[string]string{"list": m.render(), "spec": press(t, m, "tab").render()} {
		if strings.Contains(out, dimOn) {
			t.Fatalf("narrow %s is dimmed", name)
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

func TestUnfocusedListKeepsFilterDimmingButFlattensColors(t *testing.T) {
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
	if strings.Contains(kid, "33m") {
		t.Fatalf("a foreground color survives the dimming: %q", kid)
	}
}

func TestDimmedResumesAfterEveryReset(t *testing.T) {
	if dimOn != "\x1b[38;5;244m" {
		t.Fatalf("dimOn is %q, want flat grey 244 foreground", dimOn)
	}
	for _, reset := range []string{"\x1b[0m", "\x1b[m"} {
		got := dimmed("a" + reset + "b")
		if want := dimOn + "a" + reset + dimOn + "b\x1b[0m"; got != want {
			t.Errorf("after %q: got %q, want %q", reset, got, want)
		}
	}
	// A reset that also sets a foreground keeps the reset and loses the color.
	if got, want := dimmed("a\x1b[0;31mb"), dimOn+"a\x1b[0m"+dimOn+"b\x1b[0m"; got != want {
		t.Errorf("0;31: got %q, want %q", got, want)
	}
}

func TestDimmedDropsForegroundsAndKeepsTheRest(t *testing.T) {
	for in, want := range map[string]string{
		"\x1b[31m":           "",
		"\x1b[90m":           "",
		"\x1b[39m":           "",
		"\x1b[38;5;49m":      "",
		"\x1b[38;2;1;2;3m":   "",
		"\x1b[1;33m":         "\x1b[1m",
		"\x1b[7;33m":         "\x1b[7m",
		"\x1b[1m":            "\x1b[1m",
		"\x1b[2m":            "\x1b[2m",
		"\x1b[41m":           "\x1b[41m",
		"\x1b[48;5;22m":      "\x1b[48;5;22m",
		"\x1b[48;2;1;2;3m":   "\x1b[48;2;1;2;3m",
		"\x1b[1;38;5;9;4m":   "\x1b[1;4m",
		"\x1b[0;48;5;22;31m": "\x1b[0;48;5;22m" + dimOn,
	} {
		got := strings.TrimSuffix(strings.TrimPrefix(dimmed("a"+in+"b"), dimOn+"a"), "b\x1b[0m")
		if got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
