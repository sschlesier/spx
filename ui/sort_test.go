package ui

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"spx/store"
)

func d(day int) time.Time { return time.Date(2026, 5, day, 12, 0, 0, 0, time.UTC) }

// dated has two drafts and two approved specs with distinct modified and created dates, one undated
// draft and a draft tied with another.
func dated() []store.Spec {
	mk := func(slug, status string, created, modified time.Time) store.Spec {
		return store.Spec{Project: "p", Status: status, Slug: slug, Title: "T " + slug, Type: "feature", Priority: 2, Created: created, Modified: modified}
	}
	return []store.Spec{
		mk("a-appr", "approved", d(1), d(9)),
		mk("b-appr", "approved", d(5), d(2)),
		mk("c-draft", "draft", d(3), d(4)),
		mk("d-draft", "draft", d(2), d(8)),
		mk("e-draft", "draft", d(4), d(8)), // ties d-draft on modified
		mk("f-draft", "draft", time.Time{}, time.Time{}),
	}
}

func TestOCyclesTheOrderAndShowsItsLabel(t *testing.T) {
	m := start(t, dated(), 120, 20)
	if strings.Contains(top(m), "sort:") {
		t.Fatalf("default order shows a label: %q", top(m))
	}
	for _, c := range []struct {
		label string
		want  []string
	}{
		{"sort: modified", []string{"a-appr", "b-appr", "d-draft", "e-draft", "c-draft", "f-draft"}},
		{"sort: created", []string{"b-appr", "a-appr", "e-draft", "c-draft", "d-draft", "f-draft"}},
		{"", []string{"a-appr", "b-appr", "c-draft", "d-draft", "e-draft", "f-draft"}},
	} {
		m = press(t, m, "o")
		if got := listed(m); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: listed %v, want %v", c.label, got, c.want)
		}
		if c.label == "" && strings.Contains(top(m), "sort:") {
			t.Errorf("default order shows a label: %q", top(m))
		}
		if c.label != "" && !strings.Contains(top(m), c.label) {
			t.Errorf("top line %q lacks %q", top(m), c.label)
		}
	}
}

func TestDateOrderKeepsTheSelectedSpec(t *testing.T) {
	m := press(t, start(t, dated(), 120, 20), "j", "j", "j")
	was := selected(m)
	if m = press(t, m, "o"); selected(m) != was {
		t.Errorf("selected %s after o, want %s", selected(m), was)
	}
}

func TestDateOrderKeepsChildrenUnderTheirParent(t *testing.T) {
	specs := []store.Spec{
		{Project: "p", Status: "draft", Slug: "epic", Type: "epic", Priority: 2, Created: d(1), Modified: d(1)},
		{Project: "p", Status: "draft", Slug: "old-kid", Parent: "epic", Priority: 2, Created: d(2), Modified: d(2)},
		{Project: "p", Status: "draft", Slug: "new-kid", Parent: "epic", Priority: 2, Created: d(3), Modified: d(9)},
		{Project: "p", Status: "draft", Slug: "loner", Priority: 2, Created: d(4), Modified: d(5)},
	}
	m := press(t, start(t, specs, 120, 20), "o")
	want := []string{"loner", "epic", "new-kid", "old-kid"}
	if got := listed(m); !reflect.DeepEqual(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}

func TestDateOrderSurvivesAReloadAndAChangedSpecMovesUp(t *testing.T) {
	specs := dated()
	m := press(t, start(t, specs, 120, 20), "o")
	changed := append([]store.Spec(nil), specs...)
	changed[1].Modified = d(20) // b-appr
	m = reload(t, m, changed)
	if m.order != orderModified {
		t.Fatalf("order %v after reload, want modified", m.order)
	}
	if got := listed(m)[0]; got != "b-appr" {
		t.Errorf("first row %s after b-appr changed, want b-appr", got)
	}
}

func TestOIsIgnoredOutsideTheList(t *testing.T) {
	typing := press(t, start(t, dated(), 120, 20), "/")
	typing = press(t, typing, "o")
	if typing.order != orderDefault || typing.query != "o" {
		t.Errorf("typing: order %v query %q, want the o typed into the query", typing.order, typing.query)
	}
	for name, m := range map[string]Model{
		"popup":     press(t, start(t, dated(), 120, 20), "p"),
		"help":      press(t, start(t, dated(), 120, 20), "?"),
		"attention": press(t, start(t, dated(), 120, 20), "n"),
		"detail":    press(t, start(t, dated(), 120, 20), "enter"),
	} {
		if got := press(t, m, "o"); got.order != orderDefault {
			t.Errorf("%s: o changed the order to %v", name, got.order)
		}
	}
	epics := start(t, scopeFixture(), 120, 20)
	for i, s := range epics.specs {
		if s.Slug == "ep" {
			epics.cursor = i
		}
	}
	waves := press(t, epics, "w")
	if waves.waves == nil {
		t.Fatal("w did not open the waves view")
	}
	if got := press(t, waves, "o"); got.order != orderDefault {
		t.Errorf("waves: o changed the order to %v", got.order)
	}
}

func TestHeaderShowsCreatedAndModified(t *testing.T) {
	m := start(t, dated(), 120, 20)
	if s := screen(m); !strings.Contains(s, "created: 2026-05-01   modified: 2026-05-09") {
		t.Errorf("detail lacks both dates:\n%s", s)
	}
	h := header(store.Spec{Title: "T", Modified: d(7)}, 60, "", nil)
	if strings.Contains(h, "created:") || !strings.Contains(h, "modified: 2026-05-07") {
		t.Errorf("header with only modified: %q", h)
	}
	if h := header(store.Spec{Title: "T"}, 60, "", nil); strings.Contains(h, "created:") || strings.Contains(h, "modified:") {
		t.Errorf("header with no dates: %q", h)
	}
}

func TestFooterAndHelpListO(t *testing.T) {
	if f := footer(start(t, dated(), 200, 20)); !strings.Contains(f, "o sort") {
		t.Errorf("footer %q lacks o sort", f)
	}
	if h := screen(press(t, start(t, dated(), 120, 40), "?")); !strings.Contains(h, "order by date") {
		t.Errorf("help lacks the o row:\n%s", h)
	}
}
