package ui

import (
	tea "charm.land/bubbletea/v2"

	"spx/store"
)

// filterKeys maps each status filter key to the status it lists.
var filterKeys = map[string]string{"d": "draft", "a": "approved", "s": "started", "x": store.Dropped, "r": readyFilter}

func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.notice = ""
	m.noticeGen++
	if m.sc != nil {
		return m.scratchKey(msg)
	}
	if m.helping {
		return m.helpKey(msg.String())
	}
	if m.typing {
		return m.typingKey(msg)
	}
	if m.picking {
		return m.pickerKey(msg)
	}
	k := msg.String()
	switch k {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.helping, m.helpOff = true, 0
		return m, nil
	case "v":
		return m.viewSelected()
	case "e":
		return m.openEditor()
	case "c":
		return m.advance()
	case "C":
		return m.advanceEdit()
	case "y", "Y":
		return m.copySelected(k == "Y")
	case "tab":
		m.toggleFocus()
		return m, nil
	case "]", "[":
		if m.canFocusSpec() && m.cycleHighlight(map[string]int{"]": 1, "[": -1}[k]) {
			m.specFocus = true
			m.layout()
		}
		return m, nil
	}
	if m.specFocus {
		switch k {
		case "esc", "h":
			m.specFocus = false
			m.layout()
		case "enter":
			if m.hl != "" {
				_, cmd := m.jumpHighlight()
				return m, cmd
			}
		case "j", "down":
			m.detail.ScrollDown(1)
		case "k", "up":
			m.detail.ScrollUp(1)
		case "ctrl+d":
			m.detail.HalfPageDown()
		case "ctrl+u":
			m.detail.HalfPageUp()
		case "g":
			m.detail.GotoTop()
		case "G":
			m.detail.GotoBottom()
		}
		return m, nil
	}
	if m.waves != nil {
		m.wavesKey(k)
		return m, nil
	}
	if m.attention && m.attentionKey(k) {
		return m, nil
	}
	switch k {
	case "o":
		if !m.attention {
			m.cycleOrder()
		}
	case "w":
		return m.openWaves()
	case "n":
		m.toggleAttention()
	case "j", "down":
		m.selectRow(m.cursor + 1)
	case "k", "up":
		m.selectRow(m.cursor - 1)
	case "g":
		m.selectRow(0)
	case "G":
		m.selectRow(len(m.specs) - 1)
	case "enter", "l":
		m.focusSpec()
	case "p":
		m.picking = true
		m.pickName = m.scope
		m.pickIn.Reset()
		m.pick, m.pickOff = m.entryIndex(m.scope), 0
		m.pickOff = m.pickScroll(len(m.pickerEntries()))
		cmd := m.pickIn.Focus()
		return m, cmd
	case "E":
		return m, m.toggleEpic()
	case "/":
		m.typing = true
		m.input.SetValue(m.query)
		cmd := m.input.Focus()
		return m, cmd
	case "esc":
		if m.query != "" {
			m.setQuery("")
		} else if m.filter != "" {
			m.setFilter("")
		} else if m.epic != nil {
			m.toggleEpic()
		}
	case "d", "a", "s", "x", "r":
		if status := filterKeys[k]; status != m.filter {
			m.setFilter(status)
		} else {
			m.setFilter("")
		}
	}
	return m, nil
}

// typingKey handles a key while the query input is open: everything printable goes into
// the input.
func (m Model) typingKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.closeInput()
	case "esc", "ctrl+c":
		m.closeInput()
		m.input.Reset()
		if m.query != "" {
			m.setQuery("")
		}
	case "up", "ctrl+p":
		m.stepSelection(-1)
	case "down", "ctrl+n":
		m.stepSelection(1)
	case "backspace":
		if m.input.Value() == "" {
			m.closeInput()
			return m, nil
		}
		return m.edit(msg)
	default:
		return m.edit(msg)
	}
	return m, nil
}

func (m *Model) closeInput() {
	m.typing = false
	m.input.Blur()
}

// edit passes msg to the input and lists the specs matching what it now holds.
func (m Model) edit(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if q := m.input.Value(); q != m.query {
		m.setQuery(q)
	}
	return m, cmd
}

// stepSelection selects the row, or in the attention view the line, by away from the selected one.
func (m *Model) stepSelection(by int) {
	if m.attention {
		m.moveLine(by)
		return
	}
	m.selectRow(m.cursor + by)
}

// canFocusSpec reports that a spec is selected for the spec pane to show.
func (m Model) canFocusSpec() bool { return !m.noSelection() }

// focusSpec gives the spec the keys when one is selected.
func (m *Model) focusSpec() {
	if m.canFocusSpec() {
		m.specFocus = true
		m.layout()
	}
}

// toggleFocus moves the keys between the list and the spec; with no spec selected they stay on the list.
func (m *Model) toggleFocus() {
	if m.specFocus {
		m.specFocus = false
		m.layout()
		return
	}
	m.focusSpec()
}
