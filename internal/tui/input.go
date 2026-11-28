package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"devx/internal/logs"
)

const (
	// firstRow is the screen row (0-based) of the first list item and first log line: border, then the pane's title.
	firstRow       = 2
	wheelLines     = 3
	doubleClickGap = 400 * time.Millisecond
)

// key is a key press or a paste: its name, such as "up", "shift+up", "ctrl+u" or "a", the text it types, if any,
// and the message itself, for the text field when one is being typed in.
type key struct {
	name, text string
	msg        tea.Msg
}

// Text is kept whatever the modifiers: on Windows AltGr reports as Alt, and it types characters such as [ ] @ { }.
func keyOf(msg tea.KeyPressMsg) key { return key{name: msg.String(), text: msg.Text, msg: msg} }

func (k key) up() bool            { return k.name == "up" || k.name == "shift+up" }
func (k key) down() bool          { return k.name == "down" || k.name == "shift+down" }
func (k key) is(text string) bool { return k.text == text }

// handleKey sends the key to whatever has it: an overlay, a question in the footer, typing, or the main screen.
func (m *Model) handleKey(k key) {
	if k.name == "ctrl+c" {
		if m.stopping {
			m.forced = true
			return
		}
		m.stopAndQuit()
		return
	}

	f := m.frame()
	switch {
	case m.overlay == paletteOverlay:
		m.paletteKey(f, k)
	case !m.typing() && m.confirm == nil && (k.name == "ctrl+p" || k.is(":")):
		m.openPalette()
	case m.overlay == helpOverlay:
		m.overlay = noOverlay
	case m.overlay == menuOverlay:
		m.menuKey(f, k)
	case m.overlay == viewOverlay:
		m.viewMenuKey(k)
	case m.confirm != nil:
		m.confirmKey(k)
	case m.prompt != nil:
		m.promptKey(k)
	case m.log.searchTyping:
		m.searchKey(f, k)
	case m.log.search != "" && f.focus == logsPane && (k.is("n") || k.is("N")):
		// While a search is showing, n and N step through matches as in less and vim; otherwise n is a new preset.
		if next, ok := logs.NextMatch(m.searchMatches(f), f.cursorIndex, k.is("N")); ok {
			m.jumpTo(f, next)
		} else {
			m.noticef("No log lines match %q", m.log.search)
		}
	case m.list.filtering:
		m.filterKey(f, k)
	default:
		m.mainKey(f, k)
	}
}

// typing reports whether a text field has the keys.
func (m *Model) typing() bool {
	return m.overlay == paletteOverlay || m.prompt != nil || m.list.filtering || m.log.searchTyping
}

// typeInto passes the key to the text field, reporting whether its text changed.
func (m *Model) typeInto(k key) bool {
	changed, cmd := m.editor.update(k.msg)
	m.do(cmd)
	return changed
}

func (m *Model) openPalette() {
	m.palette.query, m.palette.index = "", 0
	m.overlay = paletteOverlay
	m.editor.edit(&m.palette.query)
}

// openPrompt asks for text in the footer.
func (m *Model) openPrompt(p *prompt) {
	m.prompt = p
	m.editor.edit(&p.text)
}

func (m *Model) paletteKey(f frame, k key) {
	matches := m.paletteMatches(f)
	switch {
	case k.name == "esc":
		m.overlay = noOverlay
	case k.up():
		m.palette.index = max(m.palette.index-1, 0)
	case k.down():
		m.palette.index = max(min(m.palette.index+1, len(matches)-1), 0)
	case k.name == "enter":
		m.overlay = noOverlay
		if len(matches) > 0 {
			matches[min(m.palette.index, len(matches)-1)].Command.Run()
		}
	default:
		if m.typeInto(k) {
			m.palette.index = 0
		}
	}
}

func (m *Model) menuKey(f frame, k key) {
	for _, entry := range m.selectionMenu(f) {
		if k.is(entry.Key) {
			m.overlay = noOverlay
			entry.Run()
			return
		}
	}
	if k.name == "esc" || k.is("m") || k.is("q") {
		m.overlay = noOverlay
	}
}

// viewMenuKey keeps the view menu open after a change, so several can be made in a row.
func (m *Model) viewMenuKey(k key) {
	for _, entry := range m.viewMenu() {
		if k.is(entry.Key) {
			entry.Run()
			return
		}
	}
	if k.name == "esc" || k.is("v") || k.is("q") {
		m.overlay = noOverlay
	}
}

func (m *Model) confirmKey(k key) {
	asked := m.confirm
	m.confirm = nil
	if k.is("y") || k.name == "enter" || (asked.yesKey != "" && k.is(asked.yesKey)) {
		asked.yes()
	}
}

func (m *Model) promptKey(k key) {
	p := m.prompt
	switch {
	case k.name == "esc":
		m.prompt = nil
	case k.name == "enter":
		text := strings.TrimSpace(p.text)
		if p.picking() {
			text = p.choices[p.choice]
		}
		if text == "" {
			return
		}
		m.prompt = nil
		p.submit(text)
	case p.picking() && (k.up() || k.down() || k.name == "left" || k.name == "right"):
		step := 1
		if k.up() || k.name == "left" {
			step = -1
		}
		p.choice = (p.choice + step + len(p.choices)) % len(p.choices)
	default:
		m.typeInto(k)
	}
}

func (m *Model) searchKey(f frame, k key) {
	switch {
	case k.name == "esc":
		m.log.searchTyping = false
		m.log.search = ""
	case k.name == "enter":
		m.log.searchTyping = false
		if first, ok := logs.MatchAtOrBefore(m.searchMatches(f), f.cursorIndex); ok {
			m.jumpTo(f, first)
		} else {
			m.noticef("No log lines match %q", m.log.search)
		}
	default:
		m.typeInto(k)
	}
}

func (m *Model) filterKey(f frame, k key) {
	switch {
	case k.name == "esc":
		m.clearFilter()
	case k.up():
		m.move(f, -1)
	case k.down():
		m.move(f, 1)
	case k.name == "enter":
		m.list.filtering = false
		m.start(f.selected.Targets())
	case k.name == "backspace" && m.list.filter == "":
		m.list.filtering = false
	default:
		if m.typeInto(k) {
			m.list.selectedKey = ""
		}
	}
}

func (m *Model) mainKey(f frame, k key) {
	switch {
	case k.name == "esc":
		switch {
		case m.log.anchor >= 0:
			m.clearSelection()
		case m.log.search != "":
			m.log.search = ""
		case m.list.filter != "":
			m.clearFilter()
		}
	case k.name == "enter":
		m.start(f.selected.Targets())
	case m.navigate(f, k):
	default:
		m.command(f, k.text)
	}
}

// navigate handles keys that move within the focused pane, reporting whether it did.
func (m *Model) navigate(f frame, k key) bool {
	inList := f.focus == listPane
	page := f.logHeight - 1
	if inList {
		page = f.listHeight - 1
	}
	half := page / 2
	// Positive steps go up: the previous service in the list, an older line in the logs.
	step := func(n int) {
		if inList {
			m.move(f, -n)
		} else {
			m.moveLogCursor(f, n)
		}
	}
	pageBy := func(n int) {
		if inList {
			m.move(f, -n)
		} else {
			m.scroll(f, n)
		}
	}

	extend := !inList && (k.name == "shift+up" || k.name == "shift+down")
	// Outside visual mode a plain move in the logs drops the selection; Shift+↑/↓ starts or grows it.
	if !inList && !m.log.visual && (k.up() || k.down() || k.is("k") || k.is("j")) {
		switch {
		case !extend:
			m.log.anchor = -1
		case m.log.anchor < 0:
			m.log.anchor = f.cursorIndex
		}
	}

	switch {
	case extend && k.up():
		m.moveLogCursor(f, 1)
	case extend:
		m.moveLogCursor(f, -1)
	case k.up() || k.is("k"):
		step(1)
	case k.down() || k.is("j"):
		step(-1)
	case k.name == "pgup":
		pageBy(page)
	case k.name == "pgdown":
		pageBy(-page)
	case k.name == "ctrl+u":
		pageBy(half)
	case k.name == "ctrl+d":
		pageBy(-half)
	case k.name == "home" || k.is("g"):
		if inList {
			m.moveTo(f, 0)
		} else {
			m.log.offset = f.maxOffset
			m.log.cursor = f.logHeight
		}
	case k.name == "end" || k.is("G"):
		if inList {
			m.moveTo(f, len(f.selectable)-1)
		} else {
			m.log.offset = 0
			m.log.cursor = 0
		}
	case k.name == "tab":
		if m.config.View.Sidebar {
			m.focusPane(map[pane]pane{listPane: logsPane, logsPane: listPane}[f.focus])
		}
	case k.name == "right" || k.is("l"):
		if inList {
			m.takeStep(StepRight(f.selected))
		}
	case k.name == "left" || k.is("h"):
		switch {
		case inList:
			m.takeStep(StepLeft(f.selected))
		case m.config.View.Sidebar:
			m.focusPane(listPane)
		}
	default:
		return false
	}
	return true
}

// handleWheel scrolls whichever pane is under the pointer.
func (m *Model) handleWheel(msg tea.Mouse) {
	f := m.frame()
	overList := m.config.View.Sidebar && msg.X < f.sidebarWidth
	if msg.Button == tea.MouseWheelUp || msg.Button == tea.MouseWheelDown {
		up := msg.Button == tea.MouseWheelUp
		switch {
		case overList && up:
			m.move(f, -1)
		case overList:
			m.move(f, 1)
		case up:
			m.scroll(f, wheelLines)
		default:
			m.scroll(f, -wheelLines)
		}
	}
}

// handleClick picks what's clicked; a double click starts a service.
func (m *Model) handleClick(msg tea.Mouse) {
	f := m.frame()
	overList := m.config.View.Sidebar && msg.X < f.sidebarWidth
	if msg.Button != tea.MouseLeft || m.prompt != nil || m.confirm != nil || m.clickOverlay(f, msg.X, msg.Y) {
		return
	}
	if !overList {
		m.focus = logsPane
		if clicked, ok := logs.LineAtRow(f.lineRows, msg.Y-firstRow); ok {
			m.log.cursor = len(f.lines) - 1 - clicked
			m.clearSelection()
		}
		return
	}

	m.focus = listPane
	row := msg.Y - firstRow
	if row < 0 || row >= len(f.windowRows) || f.windowRows[row].Type == HeaderItem {
		return
	}
	item := f.windowRows[row]
	now := time.Now()
	double := m.lastClick.key == item.Key() && now.Sub(m.lastClick.at) < doubleClickGap
	m.lastClick.key, m.lastClick.at = item.Key(), now
	if double {
		m.lastClick.at = time.Time{}
	}
	m.list.selectedKey = item.Key()
	if double {
		m.start(item.Targets())
	}
}
