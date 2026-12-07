package ui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"spx/store"
)

// attGroup is a group of the attention view, in the order the view shows them.
type attGroup int

const (
	groupDecide attGroup = iota
	groupStart
	groupApprove
	groupWorking
	groupNotYet
	groupBlocked
	groupCount
)

// attGroups is each group's header glyph and name, the summary line's word for it, the state
// whose color the header glyph takes, and whether it starts folded.
var attGroups = [groupCount]struct {
	glyph, name, word string
	color             StateKind
	folded            bool
}{
	groupDecide:  {"●", "DECIDE", "to decide", StateNeedsMe, false},
	groupStart:   {"○", "START NEXT", "ready", StateReady, false},
	groupApprove: {"✎", "APPROVE", "to approve", StateNeedsMe, false},
	groupWorking: {"◐", "AGENT WORKING", "agent working", StateWorking, false},
	groupNotYet:  {"…", "NOT YET", "not yet", StateNone, true},
	groupBlocked: {"⊘", "BLOCKED", "blocked", StateBlocked, true},
}

// The spec field of an attLine that isn't a spec.
const (
	attHeader = -1 // a group header
	attNote   = -2 // the "Nothing to decide." line
)

const (
	peekLines    = 3  // height of the peek strip
	peekMinRows  = 20 // the peek strip is hidden on a shorter terminal
	reasonCells  = 8  // width of the reason or status cell
	minTitleCols = 12 // the age and the dependency note are dropped when the title would get fewer cells
)

// attLine is one line of the attention view: a group header, a spec of an unfolded group
// (spec indexes m.specs), or the note that replaces an empty DECIDE group.
type attLine struct {
	group attGroup
	spec  int
}

// WithClock sets the clock the attention view's ages are counted from.
func (m Model) WithClock(now func() time.Time) Model {
	m.now = now
	return m
}

// attPlace is the group s is listed in and the first cell of its row. It reports false for a
// spec the view leaves out: one in no state, or an epic its open children stand for. all and
// done are as for State, and hold an epic's children.
func attPlace(s store.Spec, all, done []store.Spec) (attGroup, string, bool) {
	kind, reason := State(s, all, done)
	switch {
	case kind == StateNone:
		return 0, "", false
	case reason == "Answer" || reason == "Review" || reason == "Accept":
		return groupDecide, reason, true
	case s.Type == "epic":
		return epicPlace(s, all, done)
	case s.Status == "draft" && len(s.Criteria) == 0:
		return groupNotYet, "Refine", true
	case s.Status == "draft":
		return groupApprove, "Approve", true
	case kind == StateReady:
		return groupStart, "Start", true
	case kind == StateBlocked:
		return groupBlocked, s.Status, true
	}
	return groupWorking, s.Status, true
}

// epicPlace places an epic that doesn't wait on an answer, review or accept by its children.
func epicPlace(s store.Spec, all, done []store.Spec) (attGroup, string, bool) {
	kids, _ := childrenOf(s, all, done)
	switch {
	case slices.ContainsFunc(kids, func(c store.Spec) bool { return c.Status != store.Done }):
		return 0, "", false
	case len(kids) > 0:
		return groupDecide, "Close", true
	}
	return groupNotYet, "Split", true
}

// groupOf is the group of a spec the view lists.
func (m Model) groupOf(s store.Spec) attGroup {
	g, _, _ := attPlace(s, m.all, m.done)
	return g
}

// unmetNote is `← <slug>` of the first depends-on of s that doesn't resolve to a done spec,
// followed by `+<n>` for n more, or "" when there is none.
func unmetNote(s store.Spec, all, done []store.Spec) string {
	pool := slices.Concat(all, done)
	var unmet []string
	for _, ref := range s.DependsOn {
		if d, found := resolveDep(s, pool, ref); found && d.Status == store.Done {
			continue
		}
		project, slug := depTarget(s, ref)
		if project != s.Project {
			slug = project + "/" + slug
		}
		unmet = append(unmet, printable(slug))
	}
	switch len(unmet) {
	case 0:
		return ""
	case 1:
		return "← " + unmet[0]
	}
	return fmt.Sprintf("← %s +%d", unmet[0], len(unmet)-1)
}

// attentionRows groups rows in the view's order, keeping their order within each group. A
// spec the view doesn't list is left out.
func (m Model) attentionRows(rows []store.Spec) []store.Spec {
	var grouped [groupCount][]store.Spec
	for _, s := range rows {
		if g, _, ok := attPlace(s, m.all, m.done); ok {
			grouped[g] = append(grouped[g], s)
		}
	}
	return slices.Concat(grouped[:]...)
}

// folded reports whether group g hides its specs.
func (m Model) folded(g attGroup) bool {
	return attGroups[g].folded != m.flipped[g]
}

// groups is the group of each of m.specs.
func (m Model) groups() []attGroup {
	out := make([]attGroup, len(m.specs))
	for i, s := range m.specs {
		out[i] = m.groupOf(s)
	}
	return out
}

// attLines is the view's lines: the header of each non-empty group followed by its specs
// unless folded, with a note in place of an empty DECIDE group.
func (m Model) attLines() []attLine {
	groups := m.groups()
	var out []attLine
	for g := range groupCount {
		var idx []int
		for i, got := range groups {
			if got == g {
				idx = append(idx, i)
			}
		}
		switch {
		case len(idx) == 0 && g == groupDecide:
			out = append(out, attLine{g, attNote})
		case len(idx) == 0:
		default:
			out = append(out, attLine{g, attHeader})
			if !m.folded(g) {
				for _, i := range idx {
					out = append(out, attLine{g, i})
				}
			}
		}
	}
	return out
}

// snapLine is line i of lines clamped to the lines, moved to the nearest selectable one (the
// next, else the previous).
func snapLine(lines []attLine, i int) int {
	if len(lines) == 0 {
		return 0
	}
	i = max(0, min(i, len(lines)-1))
	for j := i; j < len(lines); j++ {
		if lines[j].spec != attNote {
			return j
		}
	}
	for j := i; j >= 0; j-- {
		if lines[j].spec != attNote {
			return j
		}
	}
	return 0
}

// selectedLine is the selected line, if the view has one.
func (m Model) selectedLine() (attLine, bool) {
	lines := m.attLines()
	if m.sel < 0 || m.sel >= len(lines) {
		return attLine{}, false
	}
	return lines[m.sel], true
}

// noSelection reports that there is no spec for an action to act on: no rows, or a group
// header selected in the attention view.
func (m Model) noSelection() bool {
	if len(m.specs) == 0 {
		return true
	}
	if m.attention {
		l, ok := m.selectedLine()
		return !ok || l.spec < 0
	}
	return false
}

// areaHeight is how many lines the view scrolls: the body less the summary and the peek strip.
func (m Model) areaHeight() int {
	h := m.bodyHeight() - 1
	if m.peekShown() {
		h -= peekLines
	}
	return max(1, h)
}

func (m Model) peekShown() bool { return m.height >= peekMinRows }

// scrollAttention scrolls just enough to keep the selected line visible, and the note above
// it when that is the only line before the selected one.
func (m *Model) scrollAttention() {
	h := m.areaHeight()
	lines := m.attLines()
	if m.sel < m.aoff {
		m.aoff = m.sel
	}
	if m.sel >= m.aoff+h {
		m.aoff = m.sel - h + 1
	}
	if m.sel == 1 && h > 1 && lines[0].spec == attNote {
		m.aoff = 0
	}
	m.aoff = max(0, min(m.aoff, len(lines)-h))
}

// setSel selects line i. A spec line also becomes the selected spec.
func (m *Model) setSel(i int) {
	lines := m.attLines()
	if i < 0 || i >= len(lines) {
		return
	}
	m.sel = i
	if s := lines[i].spec; s >= 0 && s != m.cursor {
		m.cursor, m.hl = s, ""
		m.renderDetail()
		m.detail.GotoTop()
	}
	m.scrollAttention()
}

// moveLine selects the selectable line by lines away, stopping at the ends.
func (m *Model) moveLine(by int) {
	lines := m.attLines()
	for i := m.sel + by; i >= 0 && i < len(lines); i += by {
		if lines[i].spec != attNote {
			m.setSel(i)
			return
		}
	}
}

// resetAttention selects the first line of the rows the scope or query now leave.
func (m *Model) resetAttention() {
	m.cursor, m.hl, m.aoff = 0, "", 0
	m.sel = snapLine(m.attLines(), 0)
	if l, ok := m.selectedLine(); ok && l.spec >= 0 {
		m.cursor = l.spec
	}
	m.scrollAttention()
}

// attSnapshot is what showAttention needs of the view before its rows, all or done change.
type attSnapshot struct {
	line           attLine
	hadLine        bool
	sel, cur       store.Spec // the selected spec, and the last selected spec
	hadSel, hadCur bool
	index          int
}

// snapshot reads the selection from the current rows, grouped by the current all and done.
func (m Model) snapshot() attSnapshot {
	l, ok := m.selectedLine()
	a := attSnapshot{line: l, hadLine: ok, index: m.sel}
	if ok && l.spec >= 0 {
		a.sel, a.hadSel = m.specs[l.spec], true
	}
	if len(m.specs) > 0 {
		a.cur, a.hadCur = m.specs[m.cursor], true
	}
	return a
}

// showAttention lists rows, keeping the selected spec (or header) and each group's fold. A
// spec that is gone or sits in a folded group gives way to the line at the same index.
func (m *Model) showAttention(rows []store.Spec, snap attSnapshot) {
	l, hadLine, oldSel, oldCur, hadSpec, hadCur := snap.line, snap.hadLine, snap.sel, snap.cur, snap.hadSel, snap.hadCur
	index := snap.index
	m.specs = rows
	lines := m.attLines()
	sel := -1
	for i, ln := range lines {
		switch {
		case hadSpec && ln.spec >= 0 && find(rows, oldSel) == ln.spec:
			sel = i
		case hadLine && !hadSpec && ln.spec == attHeader && ln.group == l.group:
			sel = i
		}
		if sel >= 0 {
			break
		}
	}
	kept := sel >= 0
	if !kept {
		sel = snapLine(lines, index)
	}
	m.sel = sel
	m.cursor = 0
	if i := find(rows, oldCur); hadCur && i >= 0 {
		m.cursor = i
	}
	if len(lines) > 0 && lines[sel].spec >= 0 {
		m.cursor = lines[sel].spec
	}
	m.cursor = max(0, min(m.cursor, len(rows)-1))
	if !kept || !hadSpec {
		m.hl = ""
	}
	if !kept && hadSpec {
		m.detailOpen = false
	}
	m.scrollAttention()
	m.renderDetail()
	if !kept {
		m.detail.GotoTop()
	}
}

// toggleAttention turns the attention view on, or back to the list.
func (m *Model) toggleAttention() {
	var old store.Spec
	had := len(m.specs) > 0
	if had {
		old = m.specs[m.cursor]
	}
	m.hl, m.offset, m.aoff = "", 0, 0
	if m.attention {
		m.attention = false
		rows := m.visible()
		m.specs, m.cursor = rows, 0
		if i := find(rows, old); had && i >= 0 {
			m.cursor = i
		}
		m.layout()
		m.renderDetail()
		m.detail.GotoTop()
		return
	}
	m.attention = true
	m.specs, m.cursor = m.visible(), 0
	i := -1
	if had {
		i = find(m.specs, old)
	}
	m.cursor = max(0, i)
	lines := m.attLines()
	sel := -1
	if i >= 0 {
		sel = slices.IndexFunc(lines, func(l attLine) bool { return l.spec == i })
	}
	if sel < 0 {
		sel = slices.IndexFunc(lines, func(l attLine) bool { return l.spec >= 0 })
	}
	if sel < 0 {
		sel = snapLine(lines, 0)
	} else {
		m.cursor = lines[sel].spec
	}
	m.sel = sel
	m.layout()
	m.renderDetail()
	m.detail.GotoTop()
}

// selectFoldedHeader selects the header of the group hiding t, when a folded one does.
func (m *Model) selectFoldedHeader(t store.Spec) {
	i := find(m.specs, t)
	if i < 0 {
		return
	}
	g := m.groupOf(m.specs[i])
	if !m.folded(g) {
		return
	}
	m.sel, m.cursor = slices.Index(m.attLines(), attLine{g, attHeader}), i
	m.scrollAttention()
	m.renderDetail()
	m.detail.GotoTop()
}

// jumpAttention selects t, unfolding its group, when the view lists it.
func (m *Model) jumpAttention(t store.Spec) {
	i := find(m.specs, t)
	if i < 0 {
		return
	}
	if g := m.groupOf(m.specs[i]); m.folded(g) {
		m.flipped[g] = !m.flipped[g]
	}
	for j, ln := range m.attLines() {
		if ln.spec == i {
			m.sel = j
		}
	}
	m.cursor, m.hl = i, ""
	m.scrollAttention()
	m.renderDetail()
	m.detail.GotoTop()
}

// attentionKey handles a key while the attention view has the keys. It reports whether it
// did; keys it doesn't name (project, query, view, edit, copy, advance, help, quit) behave as
// in the list.
func (m *Model) attentionKey(k string) bool {
	switch k {
	case "n", "esc":
		m.toggleAttention()
	case "j", "down":
		m.moveLine(1)
	case "k", "up":
		m.moveLine(-1)
	case "g":
		m.setSel(snapLine(m.attLines(), 0))
	case "G":
		m.setSel(snapLine(m.attLines(), len(m.attLines())-1))
	case "enter":
		l, ok := m.selectedLine()
		switch {
		case !ok:
		case l.spec == attHeader:
			m.flipped[l.group] = !m.flipped[l.group]
			m.scrollAttention()
		case l.spec >= 0:
			m.detailOpen = true
			m.layout()
		}
	case "b", "d", "a", "s", "x", "r":
	default:
		return false
	}
	return true
}

// today is the current date, from the model's clock when it has one.
func (m Model) today() time.Time {
	now := time.Now()
	if m.now != nil {
		now = m.now()
	}
	y, mo, d := now.In(time.Local).Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, time.Local)
}

// age is the whole calendar days since the spec's last Log entry as `today`, `1d`, `40d`; empty
// without an entry or when its date isn't exactly YYYY-MM-DD.
func (m Model) age(s store.Spec) string {
	d, err := time.ParseInLocation("2006-01-02", s.LastLog.Date, time.Local)
	if err != nil {
		return ""
	}
	days := int(math.Round(m.today().Sub(d).Hours() / 24))
	if days <= 0 {
		return "today"
	}
	return fmt.Sprintf("%dd", days)
}

// summary counts every group of the view, zeros included.
func (m Model) summary() string {
	var counts [groupCount]int
	for _, g := range m.groups() {
		counts[g]++
	}
	parts := make([]string, groupCount)
	for g, n := range counts {
		parts[g] = fmt.Sprintf("%d %s", n, attGroups[g].word)
	}
	return strings.Join(parts, " · ")
}

func padCells(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

// attRow is the plain text of spec line s in a view w cells wide: the state glyph, the reason
// or status, the title, in APPROVE followed by the unmet dependency, and the age at the right
// edge. When the title can't have both, the dependency is fitted first.
func (m Model) attRow(s store.Spec, projW, w int) string {
	group, first, _ := attPlace(s, m.all, m.done)
	kind, _ := State(s, m.all, m.done)
	head := kind.Glyph() + " " + padCells(printable(first), reasonCells) + "  "
	if m.scope == "" {
		head += padCells(projectCell(printable(s.Project)), projW) + "  "
	}
	room := w - ansi.StringWidth(head) // cells left for the title and the note
	note := ""
	if group == groupApprove {
		if n := unmetNote(s, m.all, m.done); n != "" && room-2-ansi.StringWidth(n) >= minTitleCols {
			note = "  " + n
			room -= ansi.StringWidth(note)
		}
	}
	age := m.age(s)
	if age != "" && room-2-len(age) >= minTitleCols {
		room -= 2 + len(age)
	} else {
		age = ""
	}
	if age == "" && note == "" {
		return ansi.Truncate(head+printable(s.Title), w, "…")
	}
	text := head + ansi.Truncate(printable(s.Title), room, "…") + note
	if age == "" {
		return text
	}
	return padCells(text, w-len(age)) + age
}

// attHeaderText is the plain text of group g's header.
func (m Model) attHeaderText(g attGroup, count int) string {
	text := fmt.Sprintf("%s %s (%d)", attGroups[g].glyph, attGroups[g].name, count)
	if m.folded(g) {
		text += " · enter to expand"
	}
	return text
}

// peek is the three lines under the rows: the selected spec's title, state and last Log entry.
func (m Model) peek() []string {
	out := make([]string, peekLines)
	l, ok := m.selectedLine()
	if !ok || l.spec < 0 {
		return out
	}
	s := m.specs[l.spec]
	out[0] = titleStyle.Render(ansi.Truncate(printable(s.Title), m.width, "…"))
	out[1] = ansi.Truncate(stateLine(s, m.all, m.done), m.width, "…")
	if s.LastLog.Date != "" || s.LastLog.Text != "" {
		out[2] = ansi.Truncate(printable(s.LastLog.Date)+"  "+printable(s.LastLog.Text), m.width, "…")
	}
	return out
}

// attentionView draws the summary, the scrolled lines and the peek strip. When every spec the
// scope and query leave is one the view doesn't list, it draws the view with zero counts.
func (m Model) attentionView() string {
	if len(m.specs) == 0 && len(m.flat()) == 0 {
		return m.emptyMessage()
	}
	w := m.width
	lines := m.attLines()
	var counts [groupCount]int
	projW := 0
	for _, g := range m.groups() {
		counts[g]++
	}
	for _, ln := range lines {
		if ln.spec >= 0 {
			projW = max(projW, ansi.StringWidth(projectCell(printable(m.specs[ln.spec].Project))))
		}
	}
	h := m.areaHeight()
	out := []string{dimStyle.Render(ansi.Truncate(m.summary(), w, "…"))}
	for i := m.aoff; i < min(len(lines), m.aoff+h); i++ {
		ln := lines[i]
		var text string
		var kind StateKind // whose color the line's first rune, its glyph, takes
		base := lipgloss.NewStyle()
		switch {
		case ln.spec == attNote:
			text, base = "Nothing to decide.", dimStyle
		case ln.spec == attHeader:
			text, base = m.attHeaderText(ln.group, counts[ln.group]), titleStyle
			kind = attGroups[ln.group].color
		default:
			text = m.attRow(m.specs[ln.spec], projW, w)
			kind, _ = State(m.specs[ln.spec], m.all, m.done)
		}
		text = ansi.Truncate(text, w, "…")
		if i == m.sel && ln.spec != attNote {
			text, base = padCells(text, w), selectedStyle
		}
		if c, ok := glyphColors[kind]; ok {
			glyph, rest := splitFirstRune(text)
			text = base.Foreground(c).Render(glyph) + base.Render(rest)
		} else {
			text = base.Render(text)
		}
		out = append(out, text)
	}
	for len(out) < 1+h {
		out = append(out, "")
	}
	if m.peekShown() {
		out = append(out, m.peek()...)
	}
	return strings.Join(out, "\n")
}
