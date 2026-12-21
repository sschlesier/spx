package ui

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"spx/store"
)

var (
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	// restingStyle is the selected row while the list does not have focus.
	restingStyle = lipgloss.NewStyle().Bold(true).Underline(true)
	// accentStyle draws the separator between the panes while the spec has focus.
	accentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	titleStyle  = lipgloss.NewStyle().Bold(true)
	dimStyle    = lipgloss.NewStyle().Faint(true)
)

func header(s store.Spec, width int, state string, deps []string) string {
	lines := []string{
		titleStyle.Render(s.Title),
		s.Project + "/" + s.Status + "/" + s.Slug,
		"type: " + orDash(s.Type) + "   priority: " + priority(s.Priority),
	}
	if dates := dateLine(s); dates != "" {
		lines = append(lines, dates)
	}
	if state != "" {
		lines = append(lines, state)
	}
	if s.LastLog.Date != "" {
		line := "Last log  " + printable(s.LastLog.Date) + "  " + printable(s.LastLog.Text)
		lines = append(lines, ansi.Truncate(line, max(1, width-4), "…"))
	}
	if s.Approved != "" {
		lines = append(lines, "approved: "+s.Approved)
	}
	lines = append(lines, criteriaLines(s, max(1, width-4))...)
	lines = append(lines, deps...)
	style := lipgloss.NewStyle().Width(width).Padding(1, 2, 0)
	return style.Render(strings.Join(lines, "\n"))
}

// dateLine is the created and modified dates of s as YYYY-MM-DD, leaving out an unknown one.
func dateLine(s store.Spec) string {
	var parts []string
	if !s.Created.IsZero() {
		parts = append(parts, "created: "+s.Created.Format(time.DateOnly))
	}
	if !s.Modified.IsZero() {
		parts = append(parts, "modified: "+s.Modified.Format(time.DateOnly))
	}
	return strings.Join(parts, "   ")
}

const (
	barCells         = 18
	maxRemainingRows = 8
)

// criteriaBar draws n ticked of total criteria as barCells cells.
func criteriaBar(n, total int) string {
	filled := n * barCells / total
	if n > 0 {
		filled = max(filled, 1)
	}
	if n < total {
		filled = min(filled, barCells-1)
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", barCells-filled)
}

// criteriaLines is the progress bar and the unticked criteria of a started spec.
func criteriaLines(s store.Spec, width int) []string {
	if s.Status != "started" || len(s.Criteria) == 0 {
		return nil
	}
	var open []store.Criterion
	for _, c := range s.Criteria {
		if !c.Ticked {
			open = append(open, c)
		}
	}
	total := len(s.Criteria)
	line := fmt.Sprintf("%s %d/%d criteria", criteriaBar(total-len(open), total), total-len(open), total)
	if len(open) == 0 {
		return []string{line + " ✓"}
	}
	lines := []string{line, titleStyle.Render("Remaining")}
	for _, c := range open[:min(len(open), maxRemainingRows)] {
		text := fmt.Sprintf("☐ %d  %s", c.Number, strings.TrimSpace(printable(c.Text)))
		lines = append(lines, ansi.Truncate(text, width, "…"))
	}
	if more := len(open) - maxRemainingRows; more > 0 {
		lines = append(lines, dimStyle.Render(fmt.Sprintf("… and %d more", more)))
	}
	return lines
}

func (m Model) markdown(body string) string {
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(m.style),
		glamour.WithWordWrap(max(20, m.detail.Width()-4)),
	)
	if err != nil {
		return body
	}
	out, err := r.Render(body)
	if err != nil {
		return body
	}
	return out
}

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m Model) render() string {
	if m.width == 0 {
		return ""
	}
	var body string
	switch {
	case m.split():
		sep := strings.TrimSuffix(strings.Repeat("│\n", m.bodyHeight()), "\n")
		sepStyle := dimStyle
		if m.specFocus {
			sepStyle = accentStyle
		}
		list := fit(m.listView(), m.listWidth(), m.bodyHeight())
		detail := fit(m.detail.View(), m.detail.Width(), m.bodyHeight())
		if m.specFocus {
			list = dimmed(list)
		}
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, sepStyle.Render(sep), detail)
	case m.specFocus:
		body = fit(m.detail.View(), m.width, m.bodyHeight())
	case m.waves != nil:
		body = fit(m.wavesView(), m.width, m.bodyHeight())
	case m.attention:
		body = fit(m.attentionView(), m.width, m.bodyHeight())
	default:
		body = fit(m.listView(), m.width, m.bodyHeight())
	}
	help := m.footerHints()
	if m.helping {
		help = helpOpenHelp
	}
	if m.picking {
		help = "type to filter · ctrl+j/k move · enter apply · esc clear/cancel"
	}
	top := m.topLine() + "\n" + dimStyle.Render(strings.Repeat("─", m.width)) + "\n"
	if m.typing {
		return top + body + "\n" + ansi.Truncate(m.input.View(), m.width, "")
	}
	footer := footerLine(strings.Split(help, " · "), m.width)
	if m.notice != "" {
		footer = ansi.Truncate(m.notice, m.width, "…")
	}
	if p := m.scratchFooter(); p != "" {
		footer = ansi.Truncate(p, m.width, "…")
	}
	out := top + body + "\n" + dimStyle.Render(footer)
	switch {
	case m.helping:
		return m.overlay(out, m.helpPopup())
	case m.picking:
		return m.overlay(out, m.popup())
	}
	return out
}

// topLine says what the screen shows: the scope, view, filter and search on the left, joined
// by " › ", and the count, position and next action on the right. When it is wider than the
// terminal, the left part is cut with "…" and the right part stays.
func (m Model) topLine() string {
	var left, right []string
	if m.unreadable {
		left = append(left, "store unreadable: "+m.root)
	}
	left = append(left, m.scopeLabel())
	switch {
	case m.waves != nil:
		left = append(left, "waves")
	case m.attention:
		left = append(left, "attention")
	}
	if m.filter != "" && !m.attention && m.waves == nil {
		left = append(left, m.filter)
	}
	if m.query != "" {
		left = append(left, "/"+m.query)
	}
	if m.waves == nil && !m.attention && m.order != orderDefault {
		left = append(left, m.order.label())
	}
	if m.waves != nil {
		p := m.wavePlan()
		if p.next != "" {
			right = append(right, p.next)
		}
		if len(p.cards) > 0 && m.visibleWaves(p) < len(p.cols) {
			right = append(right, fmt.Sprintf("wave %d/%d", p.colOf(m.cursor)+1, len(p.cols)))
		}
	}
	right = append(right, fmt.Sprintf("%d shown", m.matchCount()))
	r := ansi.Truncate(strings.Join(right, " · "), m.width, "…")
	rw := ansi.StringWidth(r)
	l := strings.Join(left, " › ")
	if ansi.StringWidth(l)+1+rw > m.width {
		l = ansi.Truncate(l, max(0, m.width-rw-1), "…")
	}
	gap := max(0, m.width-ansi.StringWidth(l)-rw)
	return dimStyle.Render(l + strings.Repeat(" ", gap) + r)
}

// scopeLabel is the project listed, or "all projects".
func (m Model) scopeLabel() string {
	if m.epic != nil {
		return "epic: " + m.epic.String()
	}
	if m.scope == "" {
		return "all projects"
	}
	return m.scope
}

// emptyMessage says why no spec is listed.
func (m Model) emptyMessage() string {
	filter := m.filter
	if m.attention {
		filter = ""
	}
	in := ""
	if m.epic != nil {
		in = " in " + m.scopeLabel()
	} else if m.scope != "" {
		in = " in " + m.scope
	}
	switch {
	case m.query != "" && filter != "":
		return fmt.Sprintf("No %s specs match %q%s", filter, m.query, in)
	case m.query != "":
		return fmt.Sprintf("No specs match %q%s", m.query, in)
	case filter != "":
		return "No " + filter + " specs" + in
	case m.scope != "" || m.epic != nil:
		return "No specs" + in
	}
	return "No specs in " + m.root
}

func (m Model) listView() string {
	if len(m.specs) == 0 {
		return m.emptyMessage()
	}
	_, nodes := treeLayout(m.specs)
	prefixes := make([]string, len(nodes))
	for i, n := range nodes {
		prefixes[i] = treePrefix(n)
	}
	matching := m.matchingKeys()
	kinds := make([]StateKind, len(m.specs))
	glyphCells := make([]string, len(m.specs))
	for i, sp := range m.specs {
		kinds[i], _ = State(sp, m.all, m.done)
		glyphCells[i] = kinds[i].Glyph()
	}
	layout := layoutRows(m.specs, glyphCells, prefixes, m.scope == "")
	w := m.listWidth()
	end := min(len(m.specs), m.offset+m.bodyHeight())
	rows := make([]string, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		count, zero := criteriaCount(m.specs[i])
		cw := ansi.StringWidth(count)
		showCount := w-cw-1-utf8.RuneCountInString(layout[i].text[:layout[i].titleAt]) >= minTitleCells
		cut := w
		if showCount {
			cut = w - cw - 1
		}
		row := ansi.Truncate(layout[i].text, cut, "…")
		base := lipgloss.NewStyle()
		if !matching[specKey{m.specs[i].Project, m.specs[i].Slug}] {
			base = dimStyle
		}
		if i == m.cursor {
			base = selectedStyle
			if m.split() && m.specFocus {
				base = restingStyle
			}
		}
		var marked map[int]bool
		if m.query != "" {
			marked = layout[i].matched(m.query, m.specs[i], row)
		}
		pad := ""
		if showCount {
			pad = strings.Repeat(" ", max(0, cut-ansi.StringWidth(row)))
		} else if i == m.cursor {
			pad = strings.Repeat(" ", max(0, w-ansi.StringWidth(row)))
		}
		// The glyph is the row's first rune and is never marked.
		g, rest := splitFirstRune(row)
		shifted := make(map[int]bool, len(marked))
		for pos := range marked {
			shifted[pos-1] = true
		}
		gstyle := base
		if c, ok := glyphColors[kinds[i]]; ok {
			gstyle = base.Foreground(c)
		}
		line := gstyle.Render(g) + highlight(rest, shifted, base) + base.Render(pad)
		if showCount {
			cstyle := base
			if zero {
				cstyle = base.Faint(true)
			}
			line += base.Render(" ") + cstyle.Render(count)
		}
		rows = append(rows, line)
	}
	return strings.Join(rows, "\n")
}

// minTitleCells is the fewest cells the title must get for the list to show the criteria count.
const minTitleCells = 12

// criteriaCount is the list's `n/m` for spec's acceptance criteria, or "—" when it has none;
// zero is true when it has criteria and none is ticked.
func criteriaCount(spec store.Spec) (text string, zero bool) {
	if len(spec.Criteria) == 0 {
		return "—", false
	}
	ticked := 0
	for _, c := range spec.Criteria {
		if c.Ticked {
			ticked++
		}
	}
	return fmt.Sprintf("%d/%d", ticked, len(spec.Criteria)), ticked == 0
}

// matchColor is ANSI yellow, for the characters of a field that matched the filter query.
var matchColor = lipgloss.Color("3")

// highlight renders row in base, with the runes at the positions in marked also in matchColor.
// Each run is styled on its own, so base (the selected row's reverse) holds across a highlight.
func highlight(row string, marked map[int]bool, base lipgloss.Style) string {
	if len(marked) == 0 {
		return base.Render(row)
	}
	var out, run strings.Builder
	runMarked := false
	flush := func() {
		if run.Len() == 0 {
			return
		}
		style := base
		if runMarked {
			style = base.Foreground(matchColor)
		}
		out.WriteString(style.Render(run.String()))
		run.Reset()
	}
	for pos, r := range []rune(row) {
		if marked[pos] != runMarked {
			flush()
			runMarked = marked[pos]
		}
		run.WriteRune(r)
	}
	flush()
	return out.String()
}

// glyphColors is the ANSI colour (of the terminal's 16) of each state's glyph in the list and attention views.
var glyphColors = map[StateKind]color.Color{
	StateNeedsMe: lipgloss.Color("3"),
	StateWorking: lipgloss.Color("4"),
	StateBlocked: lipgloss.Color("1"),
	StateReady:   lipgloss.Color("2"),
}

func splitFirstRune(s string) (string, string) {
	_, n := utf8.DecodeRuneInString(s)
	return s[:n], s[n:]
}

// StatusRows formats shown as the lines `spx -d/-a/-s/-r` print: full words, project first,
// columns widened to the longest value shown. The list uses compact rows instead.
func StatusRows(shown []store.Spec) []string {
	projectW, statusW, typeW, countW := 0, len("approved"), len("feature"), 0
	projects, statuses, types, counts := make([]string, len(shown)), make([]string, len(shown)), make([]string, len(shown)), make([]string, len(shown))
	for i, s := range shown {
		projects[i], types[i], statuses[i] = printable(s.Project), printable(s.Type), s.Status
		if s.Status == "started" {
			if s.Progress != "" {
				statuses[i] = printable(s.Progress)
			}
			counts[i], _ = criteriaCount(s)
			countW = max(countW, len([]rune(counts[i])))
		}
		projectW = max(projectW, len(projects[i]))
		statusW = max(statusW, len(statuses[i]))
		typeW = max(typeW, len(types[i]))
	}
	out := make([]string, len(shown))
	for i, s := range shown {
		count := ""
		if countW > 0 {
			count = padRunes(counts[i], countW) + "  "
		}
		out[i] = fmt.Sprintf("%-*s  %-*s %-2s  %-*s  %s%s", projectW, projects[i], statusW, statuses[i],
			priority(s.Priority), typeW, orDash(types[i]), count, printable(s.Title))
	}
	return out
}

// padRunes pads s on the right with spaces to w runes.
func padRunes(s string, w int) string {
	if n := len([]rune(s)); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

// rowLayout is a plain list row and the byte offsets where its project, type and title cells start.
type rowLayout struct {
	text                       string
	hasProject                 bool
	projectAt, typeAt, titleAt int
}

// matched is the rune positions in row, which is l.text, cut to the list width or not, of the
// characters of spec's best-matching field that matched query. The slug is not a column, so it
// marks nothing.
func (l rowLayout) matched(query string, spec store.Spec, row string) map[int]bool {
	f, indexes, _, ok := bestMatch(query, spec)
	if !ok {
		return nil
	}
	var text string
	var at int
	visible := -1 // runes of text shown, or all when negative
	switch f {
	case fieldTitle:
		text, at = spec.Title, l.titleAt
	case fieldProject:
		if !l.hasProject {
			return nil
		}
		text, at = spec.Project, l.projectAt
		if len([]rune(printable(text))) > maxProjectW {
			visible = maxProjectW - 1
		}
	case fieldType:
		text, at, visible = spec.Type, l.typeAt, 1
	default:
		return nil
	}
	hit := make(map[int]bool, len(indexes))
	for _, i := range indexes {
		hit[i] = true
	}
	// A cut row ends in the ellipsis, which is never a match.
	limit := utf8.RuneCountInString(row)
	if row != l.text {
		limit--
	}
	marked := map[int]bool{}
	pos := utf8.RuneCountInString(l.text[:at])
	shown := 0
	for b, r := range text {
		if unicode.IsControl(r) {
			continue
		}
		if visible >= 0 && shown >= visible {
			break
		}
		if hit[b] && pos < limit {
			marked[pos] = true
		}
		pos++
		shown++
	}
	return marked
}

// maxProjectW is the widest the project column gets; a longer name is cut to fit.
const maxProjectW = 6

// projectCell is name cut to maxProjectW cells: a longer name keeps its first five runes and a ….
func projectCell(name string) string {
	r := []rune(name)
	if len(r) <= maxProjectW {
		return name
	}
	return string(r[:maxProjectW-1]) + "…"
}

// statusLetters and typeLetters are the one-letter cells; any other value shows its first letter.
var (
	statusLetters = map[string]string{"draft": "d", "approved": "a", "started": "s", "dropped": "x"}
	typeLetters   = map[string]string{"bug": "b", "chore": "c", "epic": "e", "feature": "f", "task": "t"}
)

func letter(letters map[string]string, v string) string {
	if l, ok := letters[v]; ok {
		return l
	}
	if r := []rune(v); len(r) > 0 {
		return string(r[0])
	}
	return "-"
}

// layoutRows lays out shown as `G project S T P# title` rows, G being glyphs[i] (a space when
// missing); without showProject the project cell and its separator are left out.
func layoutRows(shown []store.Spec, glyphs, prefixes []string, showProject bool) []rowLayout {
	projectW := 0
	projects := make([]string, len(shown))
	for i, s := range shown {
		projects[i] = projectCell(printable(s.Project))
		projectW = max(projectW, utf8.RuneCountInString(projects[i]))
	}
	rows := make([]rowLayout, len(shown))
	for i, s := range shown {
		head := " "
		if i < len(glyphs) {
			head = glyphs[i]
		}
		head += " "
		projectAt := len(head)
		if showProject {
			head += projects[i] + strings.Repeat(" ", projectW-utf8.RuneCountInString(projects[i])) + " "
		}
		head += letter(statusLetters, printable(s.Status)) + " "
		typeAt := len(head)
		head += letter(typeLetters, printable(s.Type)) + " " + fmt.Sprintf("%-2s", priority(s.Priority)) + " "
		prefix := prefixAt(prefixes, i)
		rows[i] = rowLayout{
			text:       head + prefix + printable(s.Title),
			hasProject: showProject,
			projectAt:  projectAt,
			typeAt:     typeAt,
			titleAt:    len(head) + len(prefix),
		}
	}
	return rows
}

func prefixAt(prefixes []string, i int) string {
	if i < len(prefixes) {
		return prefixes[i]
	}
	return ""
}

// sgrSeq matches an SGR sequence and captures its parameters.
var sgrSeq = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// stripForeground returns an SGR parameter list without its foreground colors (backgrounds and
// attributes stay), and whether the list resets (empty or 0), which also drops the grey.
func stripForeground(params string) (kept string, reset bool) {
	f := strings.Split(params, ";")
	var out []string
	for i := 0; i < len(f); i++ {
		n, _ := strconv.Atoi(f[i])
		switch {
		case f[i] == "" || n == 0:
			reset = true
			out = append(out, f[i])
		case n == 38 || n == 48:
			j := i + 1
			if j < len(f) && f[j] == "5" {
				j += 2 // 5;n
			} else if j < len(f) && f[j] == "2" {
				j += 4 // 2;r;g;b
			}
			j = min(j, len(f))
			if n == 48 {
				out = append(out, f[i:j]...)
			}
			i = j - 1
		case n >= 30 && n <= 39 || n >= 90 && n <= 97:
		default:
			out = append(out, f[i])
		}
	}
	return strings.Join(out, ";"), reset
}

// dimOn sets the unfocused list's text to a flat grey; its background is left alone.
const dimOn = "\x1b[38;5;244m"

// dimmed paints every foreground in s the same grey, so the unfocused list recedes without
// touching its background. Attributes (bold, underline, faint) and backgrounds are kept; the
// grey is re-asserted after each sequence that resets.
func dimmed(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = sgrSeq.ReplaceAllStringFunc(l, func(seq string) string {
			params := sgrSeq.FindStringSubmatch(seq)[1]
			kept, reset := stripForeground(params)
			out := seq
			if kept != params {
				out = ""
				if kept != "" {
					out = "\x1b[" + kept + "m"
				}
			}
			if reset {
				out += dimOn
			}
			return out
		})
		lines[i] = dimOn + l + "\x1b[0m"
	}
	return strings.Join(lines, "\n")
}

// fit pads or cuts s to exactly width x height cells, so panes line up when joined.
func fit(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, l := range lines {
		l = ansi.Truncate(l, width, "")
		lines[i] = l + strings.Repeat(" ", max(0, width-ansi.StringWidth(l)))
	}
	return strings.Join(lines, "\n")
}

// printable drops control characters, so a field can't split a row or send terminal escapes.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

func priority(p int) string {
	if p == store.NoPriority {
		return "-"
	}
	return fmt.Sprintf("P%d", p)
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// footerLine joins the hints. When they are wider than width, it drops hints from the one
// before the last two, so the last hint (? help) stays visible, and cuts what's left at
// width.
func footerLine(hints []string, width int) string {
	join := func() string { return strings.Join(hints, " · ") }
	for len(hints) > 1 && ansi.StringWidth(join()) > width {
		i := max(0, len(hints)-3)
		hints = append(hints[:i], hints[i+1:]...)
	}
	return ansi.Truncate(join(), width, "…")
}
