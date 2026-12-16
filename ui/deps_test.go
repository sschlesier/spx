package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/styles"

	"spx/store"
)

func init() {
	keys["]"] = tea.KeyPressMsg{Code: ']', Text: "]"}
	keys["["] = tea.KeyPressMsg{Code: '[', Text: "["}
}

func dspec(project, status, slug string, deps ...string) store.Spec {
	return store.Spec{Project: project, Status: status, Slug: slug, Title: "Title " + slug,
		Priority: 2, DependsOn: deps}
}

// depsFixture is "main" depending on a started, a done, a dropped, an unknown (done only in
// another project) and a duplicated slug, with "after" depending on main.
func depsFixture() (all, done []store.Spec) {
	main := dspec("p", "started", "main", "s1-spec", "finished", "gone", "zz", "dup")
	main.Progress = "in-review" // needs me, so it leads the list as before
	all = []store.Spec{
		main,
		dspec("p", "started", "s1-spec"),
		dspec("p", "approved", "after", "main"),
		dspec("p", "draft", "dup"),
		dspec("p", "approved", "dup"),
		dspec("q", "draft", "other", "main"),
		dspec("p", store.Dropped, "gone"),
	}
	done = []store.Spec{dspec("p", store.Done, "finished"), dspec("q", store.Done, "zz")}
	return all, done
}

func depsModel(t *testing.T, w int) Model {
	t.Helper()
	all, done := depsFixture()
	m := New("/store", all, styles.AsciiStyle).WithDone(done)
	return send(t, m, tea.WindowSizeMsg{Width: w, Height: 40})
}

func TestDependsOnAndBlocksSections(t *testing.T) {
	m := depsModel(t, 140)
	s := screen(m)
	for _, want := range []string{
		"Depends on",
		"s1-spec  Title s1-spec  (started)",
		"finished  Title finished  (done)",
		"gone  Title gone  (dropped)",
		"zz (not in store)",
		"dup  Title dup  (draft)",
		"Blocks",
		"after  Title after  (approved)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("detail lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "depends-on:") {
		t.Errorf("raw depends-on line still shown:\n%s", s)
	}
	if strings.Contains(s, "duplicate") {
		t.Errorf("a duplicate slug is marked:\n%s", s)
	}
	if strings.Contains(m.detail.GetContent(), "Title other") {
		t.Errorf("blocks lists a spec of another project:\n%s", s)
	}
}

func TestSectionsAbsentWhenEmpty(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "alone"), dspec("p", "draft", "leaf")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 40})
	for range 2 {
		if s := screen(m); strings.Contains(s, "Depends on") || strings.Contains(s, "Blocks") {
			t.Errorf("%s shows a section:\n%s", selected(m), s)
		}
		m = press(t, m, "j")
	}
}

func TestBlocksMatchesBySlug(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "base"), dspec("p", "draft", "user", "base")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	if s := screen(m); !strings.Contains(s, "Blocks") || !strings.Contains(s, "user  Title user  (draft)") {
		t.Errorf("a spec without an id gets no Blocks:\n%s", s)
	}
}

func TestDoneReceiptsAreNeverListed(t *testing.T) {
	m := depsModel(t, 140)
	for _, s := range m.specs {
		if s.Status == store.Done {
			t.Errorf("listed %s", s.Slug)
		}
	}
	if strings.Contains(strings.Join(listed(m), "\n"), "finished") {
		t.Errorf("list shows a done receipt: %v", listed(m))
	}
}

func TestHighlightCyclesAndWraps(t *testing.T) {
	m := depsModel(t, 140) // entries: s1-spec finished gone zz dup, then blocks: after
	m = press(t, m, "]")
	if m.hl != "dep:0:s1-spec" {
		t.Fatalf("first ] highlights %q", m.hl)
	}
	m = press(t, m, "]", "]", "]", "]", "]")
	if m.hl != "blk:p/after" {
		t.Errorf("sixth ] should reach the last entry, got %q", m.hl)
	}
	m = press(t, m, "]")
	if m.hl != "dep:0:s1-spec" {
		t.Errorf("] from the last wraps to the first, got %q", m.hl)
	}
	m = press(t, m, "[")
	if m.hl != "blk:p/after" {
		t.Errorf("[ from the first wraps to the last, got %q", m.hl)
	}
	if !strings.Contains(m.detail.GetContent(), "\x1b[7m  after  Title after") {
		t.Errorf("the highlighted entry is not reversed:\n%q", m.detail.GetContent())
	}
}

func TestBackwardWithoutHighlightStartsAtTheLast(t *testing.T) {
	if m := press(t, depsModel(t, 140), "["); m.hl != "blk:p/after" {
		t.Errorf("[ highlights %q", m.hl)
	}
}

func TestHighlightClearsWhenTheSelectionChanges(t *testing.T) {
	m := press(t, depsModel(t, 140), "]", "esc", "j")
	if m.hl != "" {
		t.Errorf("highlight %q survived j", m.hl)
	}
	m = press(t, m, "k", "enter", "enter")
	if selected(m) != "main" {
		t.Errorf("enter without a highlight moved the selection to %s", selected(m))
	}
}

func TestEnterJumpsToTheHighlightedSpec(t *testing.T) {
	m := press(t, depsModel(t, 140), "]", "enter")
	if selected(m) != "s1-spec" || m.hl != "" {
		t.Errorf("selected %s, highlight %q", selected(m), m.hl)
	}
	m = press(t, depsModel(t, 140), "[", "enter")
	if selected(m) != "after" {
		t.Errorf("blocks entry: selected %s", selected(m))
	}
}

func TestJumpClearsTheQueryThatHidesTheTarget(t *testing.T) {
	m := depsModel(t, 140)
	m.query, m.specs = "main", m.visible()
	m = press(t, m, "]", "enter")
	if selected(m) != "s1-spec" || m.query != "" {
		t.Errorf("selected %s, query %q", selected(m), m.query)
	}
}

func TestJumpClearsTheStatusFilterThatHidesTheTarget(t *testing.T) {
	m := depsModel(t, 140)
	m.filter, m.specs = "started", m.visible()
	m = press(t, m, "[", "enter") // after is approved
	if selected(m) != "after" || m.filter != "" {
		t.Errorf("selected %s, filter %q", selected(m), m.filter)
	}
}

func TestJumpToADroppedSpecSetsTheDroppedFilter(t *testing.T) {
	m := depsModel(t, 140)
	m = press(t, m, "]", "]", "]", "enter")
	if selected(m) != "gone" || m.filter != store.Dropped {
		t.Errorf("selected %s, filter %q", selected(m), m.filter)
	}
}

func TestJumpKeepsAFilterThatShowsTheTarget(t *testing.T) {
	m := depsModel(t, 140)
	m = press(t, m, "s", "]", "enter")
	if selected(m) != "s1-spec" || m.filter != "started" {
		t.Errorf("selected %s, filter %q", selected(m), m.filter)
	}
}

func TestDoneAndMissingEntriesShowANoticeInsteadOfJumping(t *testing.T) {
	for _, tc := range []struct {
		presses int
		notice  string
	}{
		{2, "finished is done"},
		{4, "zz is not in the store"},
	} {
		m := depsModel(t, 140)
		for range tc.presses {
			m = press(t, m, "]")
		}
		m = press(t, m, "enter")
		if selected(m) != "main" || m.notice != tc.notice {
			t.Errorf("%d presses: selected %s, notice %q", tc.presses, selected(m), m.notice)
		}
	}
}

func TestDuplicateSlugUsesTheFirstSpec(t *testing.T) {
	m := depsModel(t, 140)
	m = press(t, m, "]", "]", "]", "]", "]", "enter")
	if s := m.specs[m.cursor]; s.Slug != "dup" || s.Status != "draft" {
		t.Errorf("selected %s/%s", s.Status, s.Slug)
	}
}

func TestDependencyKeysWorkInTheNarrowDetail(t *testing.T) {
	m := depsModel(t, 80)
	if m = press(t, m, "]"); m.hl == "" || !m.specFocus {
		t.Errorf("] with the list focused: highlight %q, specFocus %v, want it to highlight and focus the spec", m.hl, m.specFocus)
	}
	m = press(t, m, "enter") // jumps to the highlighted dependency
	if selected(m) != "s1-spec" || !m.specFocus {
		t.Errorf("selected %s, specFocus %v", selected(m), m.specFocus)
	}
	if m = press(t, m, "esc", "enter"); !strings.Contains(footer(m), "]/[ deps") {
		t.Errorf("narrow detail footer lacks the hint: %q", footer(m))
	}
}

func TestReloadRedrawsSectionsWhenADoneReceiptGoes(t *testing.T) {
	m := depsModel(t, 140)
	if !strings.Contains(screen(m), "finished  Title finished  (done)") {
		t.Fatalf("receipt not resolved before the reload:\n%s", screen(m))
	}
	all, _ := depsFixture()
	m = send(t, m, loadedMsg{seq: 1, specs: all, projects: []string{"p", "q"}})
	if !strings.Contains(screen(m), "finished (not in store)") {
		t.Errorf("receipt removal not shown:\n%s", screen(m))
	}
}

func TestReloadDropsAHighlightWhoseEntryVanished(t *testing.T) {
	m := press(t, depsModel(t, 140), "[")
	all, done := depsFixture()
	all = append(all[:2], all[3:]...) // "after" is gone
	m = send(t, m, loadedMsg{seq: 1, specs: all, done: done, projects: []string{"p", "q"}})
	if had, _ := m.jumpHighlight(); had {
		t.Errorf("a highlight remains for a vanished entry")
	}
	if strings.Contains(screen(m), "Blocks") {
		t.Errorf("Blocks still shown:\n%s", screen(m))
	}
}

func TestSelfDependencyIsNotListedUnderBlocks(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "loop", "loop")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	if s := screen(m); strings.Contains(s, "Blocks") || !strings.Contains(s, "loop  Title loop  (draft)") {
		t.Errorf("self-dependency:\n%s", s)
	}
}

func TestALoadedSpecWinsOverADoneReceiptWithTheSameSlug(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "a", "x"), dspec("p", "started", "x")}
	done := []store.Spec{dspec("p", store.Done, "x")}
	m := send(t, New("/store", all, styles.AsciiStyle).WithDone(done), tea.WindowSizeMsg{Width: 140, Height: 20})
	if c := m.detail.GetContent(); !strings.Contains(c, "x  Title x  (started)") || strings.Contains(c, "(done)") {
		t.Errorf("depends on:\n%s", c)
	}
	if m = press(t, m, "]", "enter"); selected(m) != "x" || m.notice != "" {
		t.Errorf("selected %s, notice %q", selected(m), m.notice)
	}
}

func TestAnEmptyDependsOnEntryMatchesNothing(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "a", ""), dspec("p", "draft", "b")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	if c := m.detail.GetContent(); !strings.Contains(c, "(not in store)") || strings.Contains(c, "Title b") {
		t.Errorf("empty entry resolved:\n%s", c)
	}
}

func TestAnotherProjectsSameSlugDoesNotMatch(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "a", "shared"), dspec("q", "draft", "shared", "a")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	c := m.detail.GetContent()
	if !strings.Contains(c, "shared (not in store)") || strings.Contains(c, "Blocks") {
		t.Errorf("matched across projects:\n%s", c)
	}
}

func TestControlCharactersInASlugNeverReachTheDependencyLabel(t *testing.T) {
	bad := "x\n\x1b[31my"
	all := []store.Spec{dspec("p", "draft", "a", bad), dspec("p", "draft", bad)}
	all[1].Title = "Target"
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	if c := m.detail.GetContent(); !strings.Contains(c, "x[31my  Target  (draft)") {
		t.Errorf("depends on:\n%q", c)
	}
}

func TestJumpEmptiesTheFilterInputWhenItClearsTheQuery(t *testing.T) {
	m := depsModel(t, 140)
	m.query, m.specs = "main", m.visible()
	m.input.SetValue("main")
	m = press(t, m, "]", "enter")
	if m.input.Value() != "" {
		t.Errorf("input still holds %q", m.input.Value())
	}
}

func TestEnterWithAStaleHighlightFocusesTheSpecWithoutJumping(t *testing.T) {
	m := press(t, depsModel(t, 140), "]", "esc")
	m = press(t, m, "enter")
	if selected(m) != "main" || !m.specFocus {
		t.Errorf("selected %s, specFocus %v", selected(m), m.specFocus)
	}
}

func TestHighlightClearsOnQueryAndScopeChanges(t *testing.T) {
	m := press(t, depsModel(t, 140), "]")
	m.setQuery("main")
	if m.hl != "" {
		t.Errorf("highlight %q survived a query", m.hl)
	}
	m = press(t, depsModel(t, 140), "]")
	m.setScope("q")
	if m.hl != "" {
		t.Errorf("highlight %q survived a scope change", m.hl)
	}
}

func TestLoadReadsDoneReceipts(t *testing.T) {
	root := t.TempDir()
	for rel, body := range map[string]string{
		"p/a.md":      "---\ntitle: A\ndepends-on: [d]\nstage: started\n---\n",
		"p/done/d.md":    "---\ntitle: Receipt\n---\n",
	} {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := New(root, nil, styles.AsciiStyle)
	msg := m.load()().(loadedMsg)
	if len(msg.done) != 1 || msg.done[0].Slug != "d" {
		t.Fatalf("load returned done = %v", msg.done)
	}
	m = send(t, m, tea.WindowSizeMsg{Width: 140, Height: 20}, msg)
	if s := screen(m); !strings.Contains(s, "d  Receipt  (done)") {
		t.Errorf("receipt not shown after load:\n%s", s)
	}
}

// longModel is depsModel with a body tall enough to scroll the detail.
func longModel(t *testing.T) Model {
	t.Helper()
	all, done := depsFixture()
	all[0].Body = strings.Repeat("line\n\n", 60)
	m := New("/store", all, styles.AsciiStyle).WithDone(done)
	return send(t, m, tea.WindowSizeMsg{Width: 140, Height: 12})
}

func TestARepeatedDependsOnEntryHasOneEntryPerOccurrence(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "a", "b", "b"), dspec("p", "draft", "b")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	m = press(t, m, "]", "]")
	if m.hl != "dep:1:b" {
		t.Errorf("second ] highlights %q", m.hl)
	}
	if m = press(t, m, "["); m.hl != "dep:0:b" {
		t.Errorf("[ highlights %q", m.hl)
	}
}

func TestCyclingScrollsTheDetailToTheTop(t *testing.T) {
	m := longModel(t)
	m.detail.SetYOffset(10)
	if m = press(t, m, "]"); m.detail.YOffset() != 0 {
		t.Errorf("YOffset = %d after ]", m.detail.YOffset())
	}
}

func TestJumpShowsTheTargetFromTheTop(t *testing.T) {
	m := press(t, longModel(t), "]")
	m.detail.SetYOffset(10)
	m = press(t, m, "enter")
	if selected(m) != "s1-spec" || m.detail.YOffset() != 0 {
		t.Errorf("selected %s, YOffset %d", selected(m), m.detail.YOffset())
	}
}

func TestJumpKeepsAStatusFilterThatShowsTheTargetWhenOnlyTheQueryHidesIt(t *testing.T) {
	m := depsModel(t, 140)
	m.filter, m.query = "started", "main"
	m.specs = m.visible()
	m = press(t, m, "]", "enter")
	if selected(m) != "s1-spec" || m.filter != "started" || m.query != "" {
		t.Errorf("selected %s, filter %q, query %q", selected(m), m.filter, m.query)
	}
}

func TestBlocksLeavesOutDroppedDependents(t *testing.T) {
	all := []store.Spec{dspec("p", "draft", "base"), dspec("p", "draft", "live", "base"),
		dspec("p", store.Dropped, "dead", "base")}
	m := send(t, New("/store", all, styles.AsciiStyle), tea.WindowSizeMsg{Width: 140, Height: 20})
	c := m.detail.GetContent()
	if !strings.Contains(c, "Title live") || strings.Contains(c, "Title dead") {
		t.Errorf("blocks:\n%s", c)
	}
}

func TestSplitFooterHintsTheDependencyKeys(t *testing.T) {
	if f := footer(depsModel(t, 190)); !strings.Contains(f, "]/[ deps") {
		t.Errorf("split footer %q", f)
	}
}

func TestReloadThatMovesTheSelectionClearsTheHighlight(t *testing.T) {
	m := press(t, depsModel(t, 140), "]")
	all, done := depsFixture()
	m = send(t, m, loadedMsg{seq: 1, specs: all[1:], done: done, projects: []string{"p", "q"}})
	if selected(m) == "main" || m.hl != "" {
		t.Errorf("selected %s, highlight %q", selected(m), m.hl)
	}
}
