package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"spx/store"
)

// depEntry is one line of the detail pane's Depends on or Blocks section.
type depEntry struct {
	key    string      // identifies the entry across reloads
	label  string      // `<slug>  <title>  (<status>)`
	target *store.Spec // the spec enter jumps to; nil when there is none
	notice string      // shown on enter when target is nil
}

// depEntries lists what s depends on, one entry per depends-on reference, and what it blocks:
// the loaded specs of any project whose depends-on names s. A reference is a slug of s's
// project or `<project>/<slug>`; it matches exactly, over the loaded specs then the done
// receipts, and the first match wins.
func depEntries(s store.Spec, all, done []store.Spec) (depends, blocks []depEntry) {
	pool := slices.Concat(all, done)
	for i, slug := range s.DependsOn {
		shown := printable(slug)
		e := depEntry{key: fmt.Sprintf("dep:%d:%s", i, slug)}
		first, found := resolveDep(s, pool, slug)
		switch {
		case !found:
			e.label = shown + " (not in store)"
			e.notice = shown + " is not in the store"
		default:
			e.label = entryLabelFrom(s, first)
			if first.Status == store.Done {
				e.notice = shown + " is done"
			} else {
				e.target = &first
			}
		}
		depends = append(depends, e)
	}
	for _, t := range all {
		if (t.Project == s.Project && t.Slug == s.Slug) || t.Status == store.Dropped || !dependsOn(t, s) {
			continue
		}
		t := t
		blocks = append(blocks, depEntry{
			key:    "blk:" + t.Project + "/" + t.Slug,
			label:  entryLabelFrom(s, t),
			target: &t,
		})
	}
	return depends, blocks
}

// depTarget splits a depends-on reference of s into the project and slug it names: a bare
// slug is s's project, `<project>/<slug>` that project. This is how `spx start` reads it.
func depTarget(s store.Spec, ref string) (project, slug string) {
	if p, sl, ok := strings.Cut(ref, "/"); ok {
		return p, sl
	}
	return s.Project, ref
}

// dependsOn reports whether a depends-on reference of t names d.
func dependsOn(t, d store.Spec) bool {
	return slices.ContainsFunc(t.DependsOn, func(ref string) bool {
		p, slug := depTarget(t, ref)
		return p == d.Project && slug == d.Slug
	})
}

// resolveDep finds the spec a depends-on reference of s names in pool.
func resolveDep(s store.Spec, pool []store.Spec, ref string) (store.Spec, bool) {
	project, slug := depTarget(s, ref)
	j := slices.IndexFunc(pool, func(t store.Spec) bool { return t.Project == project && t.Slug == slug })
	if j < 0 {
		return store.Spec{}, false
	}
	return pool[j], true
}

// Ready reports whether s is approved and every depends-on slug resolves, as the detail pane
// resolves it, to a done spec.
func Ready(s store.Spec, all, done []store.Spec) bool {
	if s.Status != "approved" {
		return false
	}
	pool := slices.Concat(all, done)
	for _, slug := range s.DependsOn {
		if d, found := resolveDep(s, pool, slug); !found || d.Status != store.Done {
			return false
		}
	}
	return true
}

// entryLabelFrom labels t as an entry of from's detail pane: `<slug>  <title>  (<status>)`,
// with the project before the slug when t is in another project.
func entryLabelFrom(from, t store.Spec) string {
	if t.Project != from.Project {
		return printable(t.Project) + "/" + entryLabel(t)
	}
	return entryLabel(t)
}

func entryLabel(s store.Spec) string {
	return printable(s.Slug) + "  " + printable(s.Title) + "  (" + s.Status + ")"
}

// depLines renders the Depends on and Blocks sections, one entry per line, with the
// highlighted entry reversed. Empty sections are left out.
func depLines(depends, blocks []depEntry, hl string) []string {
	var lines []string
	section := func(name string, entries []depEntry) {
		if len(entries) == 0 {
			return
		}
		lines = append(lines, name)
		for _, e := range entries {
			line := "  " + e.label
			if e.key == hl {
				line = selectedStyle.Render(line)
			}
			lines = append(lines, line)
		}
	}
	section("Depends on", depends)
	section("Blocks", blocks)
	return lines
}

// entries is the selected spec's Depends on entries, then its Blocks, then its Children.
func (m Model) entries() []depEntry {
	if len(m.specs) == 0 {
		return nil
	}
	s := m.specs[m.cursor]
	depends, blocks := depEntries(s, m.all, m.done)
	return slices.Concat(depends, blocks, childEntries(s, m.all, m.done))
}

// cycleHighlight moves the highlight by dir through the entries, wrapping. Without a
// highlight it starts at the first entry, or the last when going back.
func (m *Model) cycleHighlight(dir int) {
	entries := m.entries()
	if len(entries) == 0 {
		return
	}
	i := slices.IndexFunc(entries, func(e depEntry) bool { return e.key == m.hl })
	switch {
	case i < 0 && dir > 0:
		i = 0
	case i < 0:
		i = len(entries) - 1
	default:
		i = (i + dir + len(entries)) % len(entries)
	}
	m.hl = entries[i].key
	m.renderDetail()
	m.detail.GotoTop() // the sections are in the header, at the top
}

// jumpHighlight selects the highlighted entry's spec. It reports whether there was a
// highlight; an entry without a spec to jump to shows a notice instead.
func (m *Model) jumpHighlight() (bool, tea.Cmd) {
	i := slices.IndexFunc(m.entries(), func(e depEntry) bool { return e.key == m.hl })
	if i < 0 {
		return false, nil
	}
	e := m.entries()[i]
	if e.target == nil {
		return true, m.setNotice(e.notice)
	}
	if m.waves != nil {
		i := find(m.specs, *e.target)
		if i < 0 {
			return true, m.setNotice(printable(ref(*e.target)) + " is not in this epic")
		}
		m.cursor, m.hl = i, ""
		m.scrollWaves()
		m.renderDetail()
		m.detail.GotoTop()
		return true, nil
	}
	if m.attention {
		if _, _, listed := attPlace(*e.target, m.all, m.done); !listed {
			return true, m.setNotice(printable(ref(*e.target)) + " is not in this view")
		}
	}
	m.jump(*e.target)
	return true, nil
}

// jump selects t. A spec outside the scope's project clears the scope. A spec the query or
// the status filter hides clears what hides it; a dropped one sets the dropped filter.
func (m *Model) jump(t store.Spec) {
	if m.board && !m.attention && t.Status == store.Dropped {
		return
	}
	if m.scope != "" && t.Project != m.scope || m.epic != nil && !m.epic.has(t) {
		m.setScope("")
	}
	if m.attention {
		m.jumpAttention(t)
		return
	}
	rows := m.visible()
	if find(rows, t) < 0 {
		m.query = ""
		m.input.Reset()
		switch {
		case t.Status == store.Dropped:
			m.filter = store.Dropped
		case m.filter != "" && m.filter != t.Status:
			m.filter = ""
		}
		rows = m.visible()
	}
	i := find(rows, t)
	if i < 0 {
		return
	}
	m.specs, m.cursor, m.hl = rows, i, ""
	m.scrollList()
	m.renderDetail()
	m.detail.GotoTop()
}
