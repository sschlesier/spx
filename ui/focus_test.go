package ui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// layouts are a wide (split) and a narrow (single-pane) terminal width.
var layouts = map[string]int{"wide": 120, "narrow": 80}

func init() {
	keys["E"] = tea.KeyPressMsg{Code: 'e', ShiftedCode: 'E', Text: "E", Mod: tea.ModShift}
}

func eachLayout(t *testing.T, f func(t *testing.T, w int)) {
	t.Helper()
	for name, w := range layouts {
		t.Run(name, func(t *testing.T) { f(t, w) })
	}
}

func TestFocusStartsOnTheListAndTabSwitches(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := start(t, fixture(3), w, 20)
		if m.specFocus {
			t.Fatal("spx starts with the spec focused")
		}
		if m = press(t, m, "tab"); !m.specFocus {
			t.Fatal("tab did not focus the spec")
		}
		if m = press(t, m, "tab"); m.specFocus {
			t.Fatal("tab did not return focus to the list")
		}
	})
}

func TestTabWithNoSpecKeepsFocusOnTheList(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := press(t, start(t, nil, w, 20), "tab")
		if m.specFocus {
			t.Fatal("tab focused the spec of an empty list")
		}
		if m = press(t, m, "enter", "l", "]"); m.specFocus {
			t.Fatal("enter, l or ] focused the spec of an empty list")
		}
	})
}

func TestJKFollowTheFocus(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := press(t, start(t, fixture(4), w, 20), "j", "down")
		if m.cursor != 2 || m.detail.YOffset() != 0 {
			t.Fatalf("list focus: cursor %d, scroll %d", m.cursor, m.detail.YOffset())
		}
		m = press(t, m, "k", "up")
		if m.cursor != 0 {
			t.Fatalf("list focus k/up: cursor %d", m.cursor)
		}
		m = press(t, m, "tab", "j", "down")
		if m.cursor != 0 || m.detail.YOffset() != 2 {
			t.Fatalf("spec focus j/down: cursor %d, scroll %d, want 0 and 2", m.cursor, m.detail.YOffset())
		}
		m = press(t, m, "k", "up")
		if m.cursor != 0 || m.detail.YOffset() != 0 {
			t.Fatalf("spec focus k/up: cursor %d, scroll %d", m.cursor, m.detail.YOffset())
		}
	})
}

func TestEnterAndLFocusTheSpecAndHAndEscReturn(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		for _, in := range []string{"enter", "l"} {
			m := press(t, start(t, fixture(3), w, 20), "j", in)
			if !m.specFocus || m.cursor != 1 {
				t.Fatalf("%s: specFocus %v, cursor %d", in, m.specFocus, m.cursor)
			}
			if m = press(t, m, "l"); !m.specFocus {
				t.Fatalf("l with the spec focused changed focus")
			}
			for _, back := range []string{"h", "esc", "tab"} {
				if m = press(t, m, back); m.specFocus {
					t.Fatalf("%s did not return focus to the list", back)
				}
				m = press(t, m, in)
			}
		}
		m := press(t, start(t, fixture(3), w, 20), "h")
		if m.specFocus {
			t.Fatal("h with the list focused focused the spec")
		}
	})
}

func TestBracketsFocusTheSpecOnlyWhenItHasEntries(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := depsModel(t, w)
		for _, k := range []string{"]", "["} {
			got := press(t, m, k)
			if !got.specFocus || got.hl == "" {
				t.Fatalf("%s: specFocus %v, highlight %q", k, got.specFocus, got.hl)
			}
		}
		none := press(t, start(t, fixture(3), w, 20), "]", "[")
		if none.specFocus || none.hl != "" {
			t.Fatalf("] and [ on a spec without dependencies: specFocus %v, highlight %q", none.specFocus, none.hl)
		}
	})
}

func TestScrollKeysActOnTheSpecOnly(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := press(t, start(t, fixture(3), w, 20), "ctrl+d", "ctrl+u", "j", "ctrl+d")
		if m.detail.YOffset() != 0 || m.cursor != 1 {
			t.Fatalf("ctrl+d with the list focused: scroll %d, cursor %d", m.detail.YOffset(), m.cursor)
		}
		m = press(t, m, "tab", "ctrl+d")
		half := m.detail.Height() / 2
		if m.detail.YOffset() != half {
			t.Fatalf("ctrl+d scrolled to %d, want %d", m.detail.YOffset(), half)
		}
		if m = press(t, m, "ctrl+u"); m.detail.YOffset() != 0 {
			t.Fatalf("ctrl+u scrolled to %d, want 0", m.detail.YOffset())
		}
		m = press(t, m, "G")
		if !m.detail.AtBottom() || m.cursor != 1 {
			t.Fatalf("G: at bottom %v, cursor %d", m.detail.AtBottom(), m.cursor)
		}
		if m = press(t, m, "g"); m.detail.YOffset() != 0 || m.cursor != 1 {
			t.Fatalf("g: scroll %d, cursor %d", m.detail.YOffset(), m.cursor)
		}
	})
}

func TestNarrowShowsOnlyTheFocusedPaneWideShowsBoth(t *testing.T) {
	m := start(t, fixture(2), 80, 20)
	if s := screen(m); !strings.Contains(s, "Spec number 01") || strings.Contains(s, "Outcome of spec 0.") {
		t.Fatalf("narrow list focus shows the detail:\n%s", s)
	}
	for _, k := range []string{"tab", "enter", "l"} {
		got := press(t, m, k)
		if s := screen(got); strings.Contains(s, "Spec number 01") || !strings.Contains(s, "Outcome of spec 0.") {
			t.Fatalf("%s: narrow spec focus does not fill the width:\n%s", k, s)
		}
		if s := screen(press(t, got, "esc")); strings.Contains(s, "Outcome of spec 0.") {
			t.Fatalf("esc left the detail showing:\n%s", s)
		}
	}
	wide := start(t, fixture(2), 120, 20)
	for _, focused := range []bool{false, true} {
		if focused {
			wide = press(t, wide, "tab")
		}
		if s := screen(wide); !strings.Contains(s, "Spec number 01") || !strings.Contains(s, "Outcome of spec 0.") {
			t.Fatalf("wide (spec focus %v) lacks a pane:\n%s", focused, s)
		}
	}
}

func TestEscReturnsFocusBeforeClearingTheSearchFilterOrEpic(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := press(t, start(t, findable(), w, 20), "d")
		m = press(t, typed(t, press(t, m, "/"), "zebra"), "enter")
		m = press(t, m, "tab", "esc")
		if m.specFocus || m.query != "zebra" || m.filter != "draft" {
			t.Fatalf("first esc: specFocus %v, query %q, filter %q", m.specFocus, m.query, m.filter)
		}
		if m = press(t, m, "esc"); m.query != "" {
			t.Fatalf("second esc left the query %q", m.query)
		}
	})
}

func TestEnterOnASpecWithAHighlightJumpsAndKeepsFocus(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		m := press(t, depsModel(t, w), "]", "enter")
		if selected(m) != "s1-spec" || !m.specFocus {
			t.Fatalf("selected %s, specFocus %v", selected(m), m.specFocus)
		}
	})
}

func TestListOnlyKeysAreInertWhileTheSpecIsFocused(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		base := press(t, start(t, findable(), w, 20), "j", "tab")
		for _, k := range []string{"/", "p", "E", "n", "w", "d", "a", "s", "x", "r"} {
			m := press(t, base, k)
			if !m.specFocus || m.typing || m.picking || m.attention || m.waves != nil || m.filter != "" || m.epic != nil || m.cursor != base.cursor {
				t.Errorf("%s acted while the spec was focused", k)
			}
		}
	})
}

func TestSpecActionKeysWorkWhicheverPaneIsFocused(t *testing.T) {
	eachLayout(t, func(t *testing.T, w int) {
		for _, focused := range []bool{false, true} {
			m := start(t, fixture(2), w, 20)
			if focused {
				m = press(t, m, "tab")
			}
			if got := press(t, m, "?"); !got.helping {
				t.Errorf("? did not open help (spec focus %v)", focused)
			}
			if _, cmd := m.Update(keys["q"]); cmd == nil {
				t.Errorf("q did not quit (spec focus %v)", focused)
			}
		}
	})
}

func TestResizeKeepsFocusAndAReloadThatRemovesTheSpecReturnsToTheList(t *testing.T) {
	specs := fixture(3)
	m := press(t, start(t, specs, 120, 20), "j", "tab")
	m = send(t, m, tea.WindowSizeMsg{Width: 80, Height: 20})
	if !m.specFocus || m.cursor != 1 {
		t.Fatalf("resize to narrow: specFocus %v, cursor %d", m.specFocus, m.cursor)
	}
	m = send(t, m, tea.WindowSizeMsg{Width: 120, Height: 20})
	if !m.specFocus {
		t.Fatal("resize to wide lost the spec focus")
	}
	m = reload(t, m, slices.Delete(slices.Clone(specs), 1, 2))
	if m.specFocus {
		t.Fatal("a reload that removed the selected spec left the spec focused")
	}
}

func attFocusModel(t *testing.T, w int) Model {
	t.Helper()
	m := attModel(t, attSpecs(), w, 30)
	for selSlug(m) == "" {
		m = press(t, m, "j")
	}
	return m
}

func TestAttentionViewTabEnterAndEscFocusTheSpec(t *testing.T) {
	for _, k := range []string{"tab", "enter", "l"} {
		m := attFocusModel(t, 120)
		slug := selSlug(m)
		m = press(t, m, k)
		if !m.specFocus || selSlug(m) != slug || !strings.Contains(footer(m), "tab list") {
			t.Fatalf("%s: specFocus %v, selected %q (was %q)", k, m.specFocus, selSlug(m), slug)
		}
		if m = press(t, m, "esc"); m.specFocus || !m.attention {
			t.Fatalf("esc: specFocus %v, attention %v", m.specFocus, m.attention)
		}
	}
	if m := press(t, attFocusModel(t, 120), "l"); !m.specFocus {
		t.Fatal("l on a spec line did not focus the spec")
	}
	m := press(t, attFocusModel(t, 120), "tab", "tab")
	if m.specFocus || !m.attention {
		t.Fatalf("tab back: specFocus %v, attention %v", m.specFocus, m.attention)
	}
	m = attModel(t, attSpecs(), 120, 30)
	if selSlug(m) != "" {
		t.Fatalf("setup: the first line is not a header (%q)", selSlug(m))
	}
	line, _ := m.selectedLine()
	folded := m.folded(line.group)
	if m = press(t, m, "tab"); m.specFocus {
		t.Fatal("tab on a group header focused the spec")
	}
	if got := press(t, m, "l"); got.specFocus || got.folded(line.group) == folded {
		t.Fatalf("l on a header: specFocus %v, want it to fold like enter", got.specFocus)
	}
	if m = press(t, m, "enter"); m.specFocus || m.folded(line.group) == folded {
		t.Fatalf("enter on a header: specFocus %v, folded %v (was %v)", m.specFocus, m.folded(line.group), folded)
	}
}

func TestWavesViewTabAndEnterFocusTheSpecAndHLKeepMovingColumns(t *testing.T) {
	for _, k := range []string{"tab", "enter"} {
		m := wavesModel(t, 120, 30)
		slug := selRef(m)
		m = press(t, m, k)
		if !m.specFocus || selRef(m) != slug {
			t.Fatalf("%s: specFocus %v, selected %s (was %s)", k, m.specFocus, selRef(m), slug)
		}
		if m = press(t, m, "esc"); m.specFocus || m.waves == nil {
			t.Fatalf("esc: specFocus %v, waves open %v", m.specFocus, m.waves != nil)
		}
	}
	m := wavesModel(t, 120, 30)
	col := m.selWave()
	if m = press(t, m, "l"); m.specFocus || m.selWave() != col+1 {
		t.Fatalf("l in waves: specFocus %v, column %d, want %d", m.specFocus, m.selWave(), col+1)
	}
	if m = press(t, m, "h"); m.selWave() != col {
		t.Fatalf("h in waves: column %d, want %d", m.selWave(), col)
	}
}

func TestFocusedFooterAndHelpListTheKeysThatWork(t *testing.T) {
	for name, w := range layouts {
		list := start(t, fixture(3), w+100, 24)
		spec := press(t, list, "tab")
		if !strings.Contains(footer(list), "tab") || !strings.Contains(footer(spec), "tab") {
			t.Errorf("%s: footers lack tab: %q, %q", name, footer(list), footer(spec))
		}
		if strings.Contains(footer(spec), "status") || !strings.Contains(footer(list), "status") {
			t.Errorf("%s: footers do not follow the focus: %q, %q", name, footer(list), footer(spec))
		}
		listHelp, specHelp := strings.Join(press(t, list, "?").helpLines(), "\n"), strings.Join(press(t, spec, "?").helpLines(), "\n")
		for _, want := range []string{"tab"} {
			if !strings.Contains(listHelp, want) || !strings.Contains(specHelp, want) {
				t.Errorf("%s: help lacks %q", name, want)
			}
		}
		if strings.Contains(listHelp, "ctrl+d/u") || !strings.Contains(specHelp, "ctrl+d/u") || !strings.Contains(specHelp, "g/G") {
			t.Errorf("%s: ctrl+d/u and g/G belong to the spec help only", name)
		}
	}
}

func TestWideSeparatorAndCursorShowTheFocus(t *testing.T) {
	render := func(m Model) string { return m.View().Content }
	list := start(t, fixture(3), 120, 20)
	spec := press(t, list, "tab")
	if render(list) == render(spec) {
		t.Fatal("the wide screen looks the same whichever pane has focus")
	}
	if !strings.Contains(render(spec), accentStyle.Render("│")) || strings.Contains(render(list), accentStyle.Render("│")) {
		t.Error("the separator is accented only while the spec has focus")
	}
	dim, _, _ := strings.Cut(restingStyle.Render("x"), "x")
	if !strings.Contains(render(spec), dim) || strings.Contains(render(list), dim) {
		t.Error("the selected row is dimmed only while the list lacks focus")
	}
}
