package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// paletteWidth is the palette's width when the terminal allows, so it doesn't jump about as matches change.
const paletteWidth = 90

// overlayBox is an overlay laid out on screen: its lines, where its box sits, and what clicking each line does.
type overlayBox struct {
	lines []line
	// actions run when a line is clicked; nil where a line isn't clickable.
	actions []func()
	// keepOpen leaves the overlay open after a click, as the view menu stays open after each change.
	keepOpen            bool
	x, y, width, height int
}

// overlayLayout lays out the open overlay, centred over the panes; the palette sits near the top, as palettes do.
// Drawing and clicking both use it, so a click always lands on the line drawn there.
func (m *Model) overlayLayout(f frame) (overlayBox, bool) {
	th := m.theme
	var box overlayBox
	switch m.overlay {
	case helpOverlay:
		box.lines = helpLines(th)
	case viewOverlay:
		entries := m.viewMenu()
		box.lines = menuLines(th, "View", entries, "esc or v closes this · click to change")
		box.actions = entryActions(entries)
		box.keepOpen = true
	case menuOverlay:
		entries := m.selectionMenu(f)
		box.lines = menuLines(th, m.menuTitle(f), entries, "a key or a click runs it · esc or m closes this")
		box.actions = entryActions(entries)
	case paletteOverlay:
		matches := m.paletteMatches(f)
		box.lines = m.paletteLines(matches)
		box.actions = make([]func(), len(box.lines))
		for i, match := range matches {
			box.actions[i+1] = match.Command.Run
		}
	default:
		return box, false
	}

	columns, _ := m.size()
	content := 0
	for _, l := range box.lines {
		content = max(content, l.width())
	}
	// The border takes two columns and the padding two more.
	box.width = min(content+4, columns)
	if m.overlay == paletteOverlay {
		box.width = min(paletteWidth, columns)
	}
	box.height = min(len(box.lines)+2, f.bodyHeight)
	box.x = (columns - box.width) / 2
	box.y = max((f.bodyHeight-box.height)/2, 0)
	if m.overlay == paletteOverlay {
		box.y = min(1, f.bodyHeight-box.height)
	}
	return box, true
}

// entryActions lines up menu entries with the menu's lines: the title comes first.
func entryActions(entries []MenuEntry) []func() {
	actions := make([]func(), len(entries)+1)
	for i, e := range entries {
		actions[i+1] = e.Run
	}
	return actions
}

// draw renders the box's rows with a border in the accent colour.
func (b overlayBox) draw(th theme) string {
	inner := b.width - 4
	rows := make([]string, len(b.lines))
	for i, l := range b.lines {
		rows[i] = l.render(inner, plain) + " "
	}
	return strings.Join(box(b.width, b.height, th.focusBorder, rows), "\n")
}

// lineAt is the box's line under a screen cell, or -1 when the cell is outside the box or on its border.
func (b overlayBox) lineAt(x, y int) int {
	if x <= b.x || x >= b.x+b.width-1 || y <= b.y || y >= b.y+b.height-1 {
		return -1
	}
	return y - b.y - 1
}

func (b overlayBox) contains(x, y int) bool {
	return x >= b.x && x < b.x+b.width && y >= b.y && y < b.y+b.height
}

// withOverlay draws the open overlay over the screen.
func (m *Model) withOverlay(f frame, screen string) string {
	box, open := m.overlayLayout(f)
	if !open {
		return screen
	}
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(box.draw(m.theme)).X(box.x).Y(box.y).Z(1),
	).Render()
}

// clickOverlay handles a click while an overlay is open, reporting whether the click was on it.
// A click elsewhere closes the overlay and goes on to whatever is under it.
func (m *Model) clickOverlay(f frame, x, y int) bool {
	box, open := m.overlayLayout(f)
	if !open {
		return false
	}
	if !box.contains(x, y) {
		m.overlay = noOverlay
		return false
	}
	if row := box.lineAt(x, y); row >= 0 && row < len(box.actions) && box.actions[row] != nil {
		if !box.keepOpen {
			m.overlay = noOverlay
		}
		box.actions[row]()
	}
	return true
}
