package tui

// Moving the selection in the list, and the cursor, selection and scroll in the logs.

func (m *Model) moveTo(f frame, pos int) {
	if len(f.selectable) == 0 {
		return
	}
	pos = min(max(pos, 0), len(f.selectable)-1)
	m.list.selectedKey = f.items[f.selectable[pos]].Key()
}

func (m *Model) move(f frame, delta int) { m.moveTo(f, f.selectedPos+delta) }

// scroll moves the logs back towards older lines when positive.
func (m *Model) scroll(f frame, lines int) {
	m.log.offset = min(max(m.log.offset+lines, 0), f.maxOffset)
}

// moveLogCursor moves the highlighted line, positive meaning older, scrolling once it reaches the pane's edge.
func (m *Model) moveLogCursor(f frame, by int) {
	room := f.cursorRow
	if by > 0 {
		room = len(f.lines) - 1 - f.cursorRow
	}
	distance, sign := by, 1
	if by < 0 {
		distance, sign = -by, -1
	}
	within := min(distance, max(room, 0))
	m.log.cursor = f.cursorRow + sign*within
	if distance > within {
		m.scroll(f, sign*(distance-within))
	}
}

func (m *Model) clearSelection() {
	m.log.anchor = -1
	m.log.visual = false
	m.log.part = nil
}

func (m *Model) resetLogCursor() {
	m.log.cursor = 0
	m.clearSelection()
}

func (m *Model) clearFilter() {
	m.list.filter = ""
	m.list.filtering = false
	m.list.selectedKey = ""
}

func (m *Model) focusPane(p pane) {
	m.clearSelection()
	m.focus = p
}

func (m *Model) takeStep(step TreeStep) {
	switch step.Type {
	case StepExpand:
		m.list.expanded[step.Preset] = true
	case StepCollapse:
		delete(m.list.expanded, step.Preset)
	case StepSelect:
		m.list.selectedKey = step.Key
	case StepFocusLogs:
		m.focusPane(logsPane)
	}
}

// jumpTo highlights line index the way less and vim do: no scrolling when it's already on screen,
// otherwise scrolled to the middle of the pane so there's context on both sides.
func (m *Model) jumpTo(f frame, index int) {
	m.clearSelection()
	if index >= f.firstOnScreen && index <= f.lastOnScreen {
		m.log.cursor = f.lastOnScreen - index
		return
	}
	m.log.offset = min(max(f.total-1-index-f.logHeight/2, 0), max(f.total-1, 0))
	m.log.jumpTarget = index
}

// settleJump places the highlight once the jump's scroll is worked out, since where a line lands
// depends on how the lines in between wrap.
func (m *Model) settleJump() {
	for range 3 {
		if m.log.jumpTarget < 0 {
			return
		}
		f := m.frame()
		target := m.log.jumpTarget
		if target >= f.firstOnScreen && target <= f.lastOnScreen {
			m.log.cursor = f.lastOnScreen - target
			m.log.jumpTarget = -1
			return
		}
		// Wrapped newer lines pushed it off the top: put it at the bottom instead, where it always fits.
		m.log.offset = max(f.total-1-target, 0)
	}
	m.log.jumpTarget = -1
}
