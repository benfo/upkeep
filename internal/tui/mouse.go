package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"upkeep/internal/config"
	"upkeep/internal/logs"
)

const (
	// firstRow is the screen row (0-based) of the first list item and first log line: border, then the pane's title.
	firstRow       = 2
	wheelLines     = 3
	doubleClickGap = 400 * time.Millisecond
)

type dragKind int

const (
	notDragging dragKind = iota
	// selectingLines grows a selection of log lines from where the press was.
	selectingLines
	// resizingList moves the border between the panes.
	resizingList
)

// drag is a press of the left button that hasn't been let go yet.
type drag struct {
	kind dragKind
	// from is the log line pressed on, as a position among all lines in view.
	from int
	// cell is the cell of that line pressed on, or -1 when the line has nothing drawn.
	cell int
}

// handleWheel scrolls whichever pane is under the pointer.
func (m *Model) handleWheel(msg tea.Mouse) {
	f := m.frame()
	overList := m.config.View.Sidebar && msg.X < f.sidebarWidth
	up := msg.Button == tea.MouseWheelUp
	switch {
	case msg.Button != tea.MouseWheelUp && msg.Button != tea.MouseWheelDown:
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

// onBorder reports whether a cell is on the border between the panes, where a drag resizes the list.
func (m *Model) onBorder(f frame, x, y int) bool {
	return m.config.View.Sidebar && (x == f.sidebarWidth-1 || x == f.sidebarWidth) && y < f.bodyHeight
}

// handleClick picks what's pressed on: an overlay entry, the border, a log line or a list row.
// Pressing on a log line starts a selection that dragging grows; a double click on a row starts it.
func (m *Model) handleClick(msg tea.Mouse) {
	f := m.frame()
	if msg.Button != tea.MouseLeft || m.prompt != nil || m.confirm != nil || m.clickOverlay(f, msg.X, msg.Y) {
		return
	}
	if m.onBorder(f, msg.X, msg.Y) {
		m.drag = drag{kind: resizingList}
		return
	}
	if !m.config.View.Sidebar || msg.X >= f.sidebarWidth {
		m.focus = logsPane
		if clicked, ok := logs.LineAtRow(f.lineRows, msg.Y-firstRow); ok {
			m.log.cursor = len(f.lines) - 1 - clicked
			m.clearSelection()
			m.drag = drag{kind: selectingLines, from: f.firstOnScreen + clicked, cell: f.cellAt(clicked, msg.X, msg.Y)}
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

// handleMotion follows a drag: the selection grows to the line under the pointer, scrolling past the pane's edges,
// or the border follows the pointer. A drag that stays on the line it began on selects part of that line.
func (m *Model) handleMotion(msg tea.Mouse) {
	f := m.frame()
	switch m.drag.kind {
	case resizingList:
		m.config.View.SidebarWidth = min(max(msg.X+1, minSidebarWidth), f.maxSidebarWidth)
	case selectingLines:
		row := msg.Y - firstRow
		switch {
		case row < 0:
			m.moveLogCursor(f, len(f.lines)-1-f.cursorRow+1)
		case row >= f.logHeight:
			m.moveLogCursor(f, -f.cursorRow-1)
		default:
			if over, ok := logs.LineAtRow(f.lineRows, row); ok {
				m.log.cursor = len(f.lines) - 1 - over
				if f.firstOnScreen+over == m.drag.from && m.drag.cell >= 0 {
					cell := f.cellAt(over, msg.X, msg.Y)
					m.log.anchor = -1
					m.log.part = &linePart{
						index: m.drag.from, line: f.lines[over],
						from: min(m.drag.cell, cell), to: max(m.drag.cell, cell),
					}
					return
				}
			}
		}
		m.log.part = nil
		m.log.anchor = m.drag.from
	}
}

// handleRelease ends a drag, saving the list's new width.
func (m *Model) handleRelease() {
	if m.drag.kind == resizingList {
		width := m.config.View.SidebarWidth
		m.setView(func(v *config.View) { v.SidebarWidth = width })
	}
	m.drag = drag{}
}
