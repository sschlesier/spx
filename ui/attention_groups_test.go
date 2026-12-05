package ui

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/styles"

	"spx/store"
)

// groupFixture has every kind of spec the attention view tells apart.
func groupFixture() (all, done []store.Spec) {
	epic := func(status, progress, slug, log string) store.Spec {
		s := attSpec(slug, status, progress, "", log)
		s.Type = "epic"
		return s
	}
	child := func(s store.Spec, parent string) store.Spec {
		s.Parent = parent
		return s
	}
	outside := attSpec("outside", "started", "in-progress", "", "")
	outside.Project = "other"
	away := attSpec("away", "approved", "", "", "")
	away.Project, away.Parent = "other", "proj/e-away"
	all = []store.Spec{
		attSpec("review", "started", "in-review", "", "PR open"),
		attSpec("answer", "draft", "", "", "Needs clarification: which?", "nope"),
		attSpec("accept", "started", "done", "", ""),
		attSpec("working", "started", "in-progress", "", ""),
		attSpec("ready", "approved", "", "", "", "fin"),
		attSpec("blocked", "approved", "", "", "", "working"),
		refined(attSpec("clean", "draft", "", "", "", "fin")),
		attSpec("bare", "draft", "", "", "", "fin"),
		attSpec("bare-waiting", "draft", "", "", "", "working"),
		refined(attSpec("two", "draft", "", "", "", "fin", "working", "other/outside")),
		refined(attSpec("far", "draft", "", "", "", "other/outside")),
		refined(attSpec("missing", "draft", "", "", "", "gone")),
		epic("approved", "", "e-open", ""),
		child(attSpec("kid-open", "approved", "", "", ""), "e-open"),
		child(attSpec("kid-gone", store.Dropped, "", "", ""), "e-open"),
		epic("approved", "", "e-finished", ""),
		child(attSpec("kid-dropped", store.Dropped, "", "", ""), "e-finished"),
		epic("draft", "", "e-hollow", ""),
		child(attSpec("kid-lost", store.Dropped, "", "", ""), "e-hollow"),
		epic("started", "in-progress", "e-empty", ""),
		epic("draft", "", "e-away", ""),
		epic("draft", "", "e-asking", "Needs clarification: scope?"),
		child(attSpec("kid-asking", "approved", "", "", ""), "e-asking"),
		epic("started", "in-review", "e-review", ""),
		child(attSpec("kid-review", "approved", "", "", ""), "e-review"),
		outside,
		away,
	}
	done = []store.Spec{
		attSpec("fin", store.Done, "", "", ""),
		child(attSpec("kid-done", store.Done, "", "", ""), "e-finished"),
	}
	return all, done
}

func groupModel(t *testing.T, w, h int, scope string) Model {
	t.Helper()
	all, done := groupFixture()
	m := New("/store", all, styles.AsciiStyle).WithDone(done).WithScope(scope, []string{"other", "proj"}).
		WithClock(attModel(t, nil, 10, 10).now)
	return press(t, send(t, m, tea.WindowSizeMsg{Width: w, Height: h}), "n")
}

// groupSlugs is the slugs of each group's specs, in order, as "slug:word".
func groupSlugs(m Model) map[attGroup][]string {
	out := map[attGroup][]string{}
	for _, s := range m.specs {
		g, word, _ := attPlace(s, m.all, m.done)
		out[g] = append(out[g], s.Slug+":"+word)
	}
	return out
}

func TestAttentionPlacesEverySpec(t *testing.T) {
	m := groupModel(t, 140, 60, "")
	want := map[attGroup][]string{
		groupDecide:  {"review:Review", "answer:Answer", "accept:Accept", "e-finished:Close", "e-asking:Answer", "e-review:Review"},
		groupStart:   {"ready:Start", "kid-open:Start", "kid-asking:Start", "kid-review:Start", "away:Start"},
		groupApprove: {"clean:Approve", "two:Approve", "far:Approve", "missing:Approve"},
		groupWorking: {"working:started", "outside:started"},
		groupNotYet:  {"bare:Refine", "bare-waiting:Refine", "e-hollow:Split", "e-empty:Split"},
		groupBlocked: {"blocked:approved"},
	}
	got := groupSlugs(m)
	for g := range groupCount {
		if !reflect.DeepEqual(got[g], want[g]) {
			t.Errorf("%s: %v, want %v", attGroups[g].name, got[g], want[g])
		}
	}
	if first := screenLines(m)[2]; strings.TrimSpace(first) != "6 to decide · 5 ready · 4 to approve · 2 agent working · 4 not yet · 1 blocked" {
		t.Errorf("summary %q", first)
	}
	out, last := screen(m), -1
	for _, header := range []string{"● DECIDE (6)", "○ START NEXT (5)", "✎ APPROVE (4)", "◐ AGENT WORKING (2)", "… NOT YET (4) · enter to expand", "⊘ BLOCKED (1) · enter to expand"} {
		i := strings.Index(out, header)
		if i <= last {
			t.Fatalf("header %q missing or out of order:\n%s", header, out)
		}
		last = i
	}
	for _, row := range []string{"Close     proj   Title e-finished", "Start     proj   Title ready", "Approve   proj   Title clean", "started   proj   Title working"} {
		if !strings.Contains(out, row) {
			t.Errorf("screen lacks %q:\n%s", row, out)
		}
	}
}

func TestAttentionFindsChildrenBeyondTheScopeAndQuery(t *testing.T) {
	// e-away's only child is in another project.
	if m := groupModel(t, 140, 60, "proj"); strings.Contains(strings.Join(listed(m), " "), "e-away") {
		t.Errorf("scoped: %v", listed(m))
	}
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid := attSpec("kid", "approved", "", "", "")
	kid.Parent = "zq"
	m := typed(t, press(t, attModel(t, []store.Spec{umbrella, kid}, 140, 30), "/"), "zq")
	if len(m.specs) != 0 {
		t.Fatalf("an epic with open children is listed: %v", listed(m))
	}
	out := screen(m)
	if !strings.Contains(out, "0 to decide · 0 ready") || !strings.Contains(out, "Nothing to decide.") || strings.Contains(out, "No specs") {
		t.Errorf("a query matching only a hidden epic:\n%s", out)
	}
	m = press(t, m, "enter", "j", "k", "g", "G", "enter", "v", "y")
	if m.detailOpen || m.notice != "" || !m.noSelection() {
		t.Errorf("keys on the note alone: detail %v notice %q", m.detailOpen, m.notice)
	}
	if none := typed(t, press(t, groupModel(t, 140, 60, ""), "/"), "zzzzzz"); !strings.Contains(screen(none), `No specs match "zzzzzz"`) {
		t.Errorf("no match:\n%s", screen(none))
	}
}

func TestAttentionApproveRowsNameTheUnmetDependency(t *testing.T) {
	m := groupModel(t, 140, 60, "")
	for slug, want := range map[string]string{"two": "Title two  ← working +1", "far": "Title far  ← other/outside", "missing": "Title missing  ← gone"} {
		if line := lineWith(t, m, "Title "+slug); !strings.Contains(line, want) {
			t.Errorf("%s: row %q lacks %q", slug, line, want)
		}
	}
	m.jumpAttention(attSpec("bare-waiting", "draft", "", "", ""))
	m.jumpAttention(attSpec("blocked", "approved", "", "", ""))
	for _, slug := range []string{"clean", "answer", "bare-waiting", "blocked"} {
		if line := lineWith(t, m, "Title "+slug+" "); strings.Contains(line, "←") {
			t.Errorf("%s: row %q has a dependency note", slug, line)
		}
	}
}

func TestAttentionDependencyNoteNarrow(t *testing.T) {
	s := refined(attSpec("x", "draft", "", "2026-11-15", "", "gone"))
	s.Title = strings.Repeat("a", 40)
	row := func(w int) string { return lineWith(t, attModel(t, []store.Spec{s}, w, 30), "aaaa") }
	// The head is 16 cells, "  ← gone" 8 and "  5d" 4.
	if line := row(40); !strings.Contains(line, "aaaaaaaaaaa…  ← gone  5d") || len([]rune(line)) != 40 {
		t.Errorf("12 cells for the title: %q", line)
	}
	for _, w := range []int{39, 36} { // no room for both: the note stays
		if line := row(w); strings.Contains(line, "5d") || !strings.HasSuffix(strings.TrimRight(line, " "), "…  ← gone") {
			t.Errorf("width %d: %q, want the note without the age", w, line)
		}
	}
	if line := row(35); strings.Contains(line, "←") || !strings.HasSuffix(line, "…  5d") {
		t.Errorf("11 cells for the title beside the note: %q, want the age", line)
	}
	s.LastLog = store.LogEntry{}
	if line := row(36); !strings.HasSuffix(strings.TrimRight(line, " "), "…  ← gone") {
		t.Errorf("without an age: %q", line)
	}
	s.Title = "short"
	if line := lineWith(t, attModel(t, []store.Spec{s}, 80, 30), "short"); !strings.Contains(line, "short  ← gone") {
		t.Errorf("a short title: %q", line)
	}
}

func TestAttentionNewGroupsFoldDefaultsAndChoices(t *testing.T) {
	m := groupModel(t, 140, 60, "")
	for g, want := range map[attGroup]bool{groupDecide: false, groupStart: false, groupApprove: false, groupWorking: false, groupNotYet: true, groupBlocked: true} {
		if m.folded(g) != want {
			t.Errorf("%s folded %v, want %v", attGroups[g].name, m.folded(g), want)
		}
	}
	m.jumpAttention(attSpec("bare", "draft", "", "", ""))
	if m.folded(groupNotYet) || selSlug(m) != "bare" {
		t.Errorf("a jump did not unfold NOT YET: selected %q", selSlug(m))
	}
	m = press(t, m, "n", "n")
	all, done := groupFixture()
	m.apply(all[1:], done)
	if m.folded(groupNotYet) || !m.folded(groupBlocked) {
		t.Error("fold choices lost")
	}
}

func TestAttentionJumpToAHiddenEpicSelectsItInTheList(t *testing.T) {
	m := groupModel(t, 140, 60, "proj")
	all, done := groupFixture()
	for i := range all {
		if all[i].Slug == "ready" {
			all[i].DependsOn = []string{"e-open"}
		}
	}
	m.apply(all, done)
	m.jumpAttention(attSpec("blocked", "approved", "", "", ""))
	m.jumpAttention(attSpec("ready", "approved", "", "", ""))
	m = press(t, m, "enter", "]", "enter")
	if m.attention || selected(m) != "e-open" || m.scope != "proj" || m.notice != "" {
		t.Errorf("attention %v selected %q scope %q notice %q", m.attention, selected(m), m.scope, m.notice)
	}
}

func TestAttentionJumpToADroppedDependencySelectsItInTheList(t *testing.T) {
	specs := []store.Spec{attSpec("waits", "approved", "", "", "", "gone"), attSpec("gone", store.Dropped, "", "", "")}
	m := attModel(t, specs, 140, 30)
	m.jumpAttention(specs[0])
	if m = press(t, m, "enter", "]", "enter"); m.attention || m.filter != store.Dropped || selected(m) != "gone" {
		t.Errorf("attention %v filter %q selected %q", m.attention, m.filter, selected(m))
	}
}

func TestAttentionClosingWavesSelectsTheFoldedHeaderOnScreen(t *testing.T) {
	var specs []store.Spec
	for _, s := range fixture(20) {
		s.Status, s.LastLog.Text = "draft", "Needs clarification: which?"
		specs = append(specs, s)
	}
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid := attSpec("kid", "approved", "", "", "")
	kid.Parent = "zq"
	specs = append(specs, umbrella, kid)
	m := attModel(t, specs, 140, 14)
	m.jumpAttention(kid)
	if m = press(t, m, "w"); m.waves == nil {
		t.Fatalf("waves not opened: %q", m.notice)
	}
	next := slices.Clone(specs)
	next[len(next)-1].DependsOn = []string{"gone"} // blocked now, a folded group
	m.apply(next, nil)
	m = press(t, m, "w")
	if l, _ := m.selectedLine(); l != (attLine{groupBlocked, attHeader}) || m.specs[m.cursor].Slug != "kid" {
		t.Fatalf("selection %+v cursor on %q, want the BLOCKED header", l, m.specs[m.cursor].Slug)
	}
	if m.sel < m.aoff || m.sel >= m.aoff+m.areaHeight() {
		t.Errorf("header line %d off screen (offset %d)", m.sel, m.aoff)
	}
}

func TestAttentionNoteStaysAboveTheFirstHeader(t *testing.T) {
	// Height 6 leaves two lines under the summary.
	m := press(t, attModel(t, manySpecs(40), 120, 6), "G", "g")
	if m.areaHeight() != 2 || m.sel != 1 || m.aoff != 0 {
		t.Errorf("area %d: line %d offset %d, want the note on screen", m.areaHeight(), m.sel, m.aoff)
	}
	// Without a note, moving up to line 1 scrolls no further than that line.
	var asking []store.Spec
	for _, s := range manySpecs(40) {
		s.LastLog.Text = "Needs clarification: which?"
		asking = append(asking, s)
	}
	m = press(t, attModel(t, asking, 120, 14), "G")
	for m.sel > 1 {
		m = press(t, m, "k")
	}
	if m.aoff != 1 {
		t.Errorf("offset %d, want 1", m.aoff)
	}
}

func TestAttentionOneLineAreaShowsTheSelectedHeader(t *testing.T) {
	m := attModel(t, manySpecs(3), 120, 5)
	if m.areaHeight() != 1 || m.sel != 1 || m.aoff != 1 {
		t.Errorf("area %d: line %d offset %d, want the selected header shown", m.areaHeight(), m.sel, m.aoff)
	}
}

func TestAttentionRoundTripWithEveryGroupFoldedKeepsTheListSelection(t *testing.T) {
	specs := []store.Spec{attSpec("one", "approved", "", "", "", "gone"), attSpec("other", "approved", "", "", "", "gone")}
	m := start(t, specs, 120, 30)
	m.selectRow(1)
	want := selected(m)
	if m = press(t, m, "n", "n"); selected(m) != want {
		t.Errorf("list selects %q, want %q", selected(m), want)
	}
}

func TestBoardJumpsToAnEpicTheAttentionViewHides(t *testing.T) {
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid := attSpec("kid", "approved", "", "", "", "zq")
	kid.Parent = "zq"
	m := board(t, []store.Spec{umbrella, kid}, 120, 30)
	m.jump(kid)
	m.cycleHighlight(1)
	m.jumpHighlight()
	if selected(m) != "zq" || m.notice != "" {
		t.Errorf("selected %q notice %q", selected(m), m.notice)
	}
}

func TestAttentionEnterOnTheNoteFoldsNothing(t *testing.T) {
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid := attSpec("kid", "approved", "", "", "")
	kid.Parent = "zq"
	m := typed(t, press(t, attModel(t, []store.Spec{umbrella, kid}, 140, 30), "/"), "zq")
	if m = press(t, m, "enter", "enter"); m.folded(groupDecide) || m.detailOpen {
		t.Errorf("DECIDE folded %v detail %v", m.folded(groupDecide), m.detailOpen)
	}
}

func TestAttentionNoteAloneIsNotHighlighted(t *testing.T) {
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid := attSpec("kid", "approved", "", "", "")
	kid.Parent = "zq"
	m := typed(t, press(t, attModel(t, []store.Spec{umbrella, kid}, 140, 30), "/"), "zq")
	if out := m.attentionView(); strings.Contains(out, selectedStyle.Render(padCells("Nothing to decide.", 140))) {
		t.Errorf("the note is highlighted:\n%q", out)
	}
}

func TestAttentionClosingWavesWhenNeitherEpicNorOriginIsListed(t *testing.T) {
	umbrella := attSpec("zq", "approved", "", "", "")
	umbrella.Type = "epic"
	kid, sibling := attSpec("kid", "approved", "", "", ""), attSpec("sibling", "approved", "", "", "")
	kid.Parent, sibling.Parent = "zq", "zq"
	m := attModel(t, []store.Spec{umbrella, kid, sibling}, 140, 30)
	m.jumpAttention(kid)
	if m = press(t, m, "w"); m.waves == nil {
		t.Fatalf("waves not opened: %q", m.notice)
	}
	finished := kid
	finished.Status = store.Done
	m.apply([]store.Spec{umbrella, sibling}, []store.Spec{finished})
	if m = press(t, m, "w"); !m.attention || selSlug(m) != "sibling" {
		t.Errorf("attention %v selected %q, want sibling", m.attention, selSlug(m))
	}
}

func TestAttentionReloadHidesAnEpicThatGainsAnOpenChild(t *testing.T) {
	m := groupModel(t, 140, 60, "")
	m.jumpAttention(attSpec("e-finished", "approved", "", "", ""))
	m = press(t, m, "enter")
	all, done := groupFixture()
	late := attSpec("late", "draft", "", "", "")
	late.Parent = "e-finished"
	m.apply(append(all, late), done)
	if strings.Contains(strings.Join(listed(m), " "), "e-finished") || m.detailOpen {
		t.Errorf("listed %v detailOpen %v", listed(m), m.detailOpen)
	}
}
