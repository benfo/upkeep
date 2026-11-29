package tui

import (
	"net/url"
	"strconv"

	"upkeep/internal/apps"
	"upkeep/internal/logs"
	"upkeep/internal/runner"
)

const (
	minSidebarWidth = 24
	// minLogWidth is the room the logs keep however wide the list is made.
	minLogWidth  = 30
	sidebarStep  = 4
	maxTagLength = 16
)

// listFrame is the service list as it stands: its rows and which is selected.
type listFrame struct {
	items []Item
	// selectable indexes the items that aren't headers.
	selectable []int
	// selectedPos is the selection's place among selectable; selected is nil when the list is empty.
	selectedPos int
	selected    *Item
	// running are the apps upkeep has running now.
	running []apps.App
}

func (f listFrame) selectedKey() string {
	if f.selected == nil {
		return ""
	}
	return f.selected.Key()
}

// frame is everything the screen derives from the model's state, worked out once per update or draw.
type frame struct {
	listFrame
	focus pane

	bodyHeight, listHeight, logHeight int
	sidebarWidth, maxSidebarWidth     int
	listWidth, logWidth               int

	// viewIDs are the apps whose logs are in view.
	viewIDs  map[string]bool
	multiApp bool
	// stamped shows the time each line arrived.
	stamped bool
	lines   []logs.Line
	// lineRows is how many rows each line on screen takes.
	lineRows  []int
	total     int
	maxOffset int
	cursorRow int
	// firstOnScreen, lastOnScreen and cursorIndex are positions among all lines in view,
	// so a selection holds while it scrolls and new lines arrive.
	firstOnScreen, lastOnScreen, cursorIndex int
	selection                                *lineRange

	windowRows  []Item
	windowStart int
}

type lineRange struct{ from, to int }

func (r *lineRange) count() int { return r.to - r.from + 1 }

func (m *Model) listFrame() listFrame {
	view := m.config.View
	options := ListOptions{
		Filter:     m.list.filter,
		ShowHidden: m.list.showHidden,
		Expanded:   m.list.expanded,
		StateOf:    m.runner.State,
	}
	if view.RunningOnly {
		options.Only = func(a apps.App) bool {
			state, ok := m.runner.State(a.ID)
			return ok && state.Status != runner.StatusStopped
		}
	}

	f := listFrame{items: BuildItems(m.project.Apps, &m.config, options)}
	for i := range f.items {
		if f.items[i].Type != HeaderItem {
			f.selectable = append(f.selectable, i)
			if f.items[i].Key() == m.list.selectedKey {
				f.selectedPos = len(f.selectable) - 1
			}
		}
	}
	if len(f.selectable) > 0 {
		f.selected = &f.items[f.selectable[f.selectedPos]]
	}
	for _, app := range m.project.Apps {
		if m.runner.Active(app.ID) {
			f.running = append(f.running, app)
		}
	}
	return f
}

func (m *Model) frame() frame {
	f := frame{listFrame: m.listFrame()}
	view := m.config.View
	columns, rows := m.size()

	f.focus = m.focus
	if !view.Sidebar {
		f.focus = logsPane
	}
	f.bodyHeight = max(rows-1, 5)
	f.listHeight = f.bodyHeight - 3
	f.logHeight = f.bodyHeight - 3
	// Each pane loses 2 columns to its border, 1 to padding and 1 to the scrollbar.
	f.maxSidebarWidth = max(columns-minLogWidth, minSidebarWidth)
	f.sidebarWidth = min(max(view.SidebarWidth, minSidebarWidth), f.maxSidebarWidth)
	f.listWidth = f.sidebarWidth - 4
	sidebar := 0
	if view.Sidebar {
		sidebar = f.sidebarWidth
	}
	f.logWidth = max(columns-sidebar-4, 10)

	f.viewIDs = m.viewIDs(f.selected)
	f.multiApp = len(f.viewIDs) > 1
	f.stamped = view.Timestamps

	// Every line takes at least one row, so a pane's height in lines is always enough to fill it.
	fetched, total := m.logs.Tail(f.viewIDs, m.log.level, f.logHeight, m.log.offset)
	f.total = total
	f.lines, f.lineRows = logs.FitToHeight(fetched, func(l logs.Line) int {
		if !view.Wrap {
			return 1
		}
		return logs.RowsOf(f.prefixOf(l)+l.Text, f.logWidth)
	}, f.logHeight)
	f.maxOffset = max(total-len(f.lines), 0)
	f.cursorRow = min(m.log.cursor, max(len(f.lines)-1, 0))
	f.firstOnScreen = total - m.log.offset - len(f.lines)
	f.lastOnScreen = f.firstOnScreen + len(f.lines) - 1
	f.cursorIndex = f.lastOnScreen - f.cursorRow
	if m.log.anchor >= 0 {
		f.selection = &lineRange{min(m.log.anchor, f.cursorIndex), max(m.log.anchor, f.cursorIndex)}
	}

	selectedRow := 0
	if f.selected != nil {
		selectedRow = f.selectable[f.selectedPos]
	}
	f.windowRows, f.windowStart = VisibleWindow(f.items, selectedRow, f.listHeight)
	return f
}

// size is the terminal's size, or a usual one before the terminal has said.
func (m *Model) size() (columns, rows int) {
	if m.width == 0 || m.height == 0 {
		return 80, 24
	}
	return m.width, m.height
}

// viewIDs are the apps whose logs show: the selection's, or in combined view the pinned ones, or all.
func (m *Model) viewIDs(selected *Item) map[string]bool {
	ids := map[string]bool{}
	switch {
	case m.log.combined && len(m.log.pinned) > 0:
		for id := range m.log.pinned {
			ids[id] = true
		}
	case m.log.combined:
		for _, app := range m.project.Apps {
			ids[app.ID] = true
		}
	default:
		for _, app := range selected.Targets() {
			ids[app.ID] = true
		}
	}
	return ids
}

// prefixOf is what goes before a line's text: its time when shown, then its app's tag.
func (f *frame) prefixOf(l logs.Line) string {
	if f.stamped {
		return l.Stamp() + f.tagOf(l.AppID)
	}
	return f.tagOf(l.AppID)
}

// tagOf is the "[name] " prefix a line gets when several apps' logs are in view.
func (f *frame) tagOf(appID string) string {
	if !f.multiApp {
		return ""
	}
	name := []rune(apps.ShortName(appID))
	return "[" + string(name[:min(len(name), maxTagLength)]) + "] "
}

// cursorLine is the highlighted line's place among the lines on screen, or -1 with none.
func (f *frame) cursorLine() int {
	if len(f.lines) == 0 {
		return -1
	}
	return len(f.lines) - 1 - f.cursorRow
}

// highlighted reports whether the i-th line on screen is selected, or is the cursor's line without a selection.
func (f *frame) highlighted(i int) bool {
	if f.selection != nil {
		at := f.firstOnScreen + i
		return at >= f.selection.from && at <= f.selection.to
	}
	return i == f.cursorLine()
}

// selectedService is the selected row's app when it's a single service, not a preset, outside combined view.
func (m *Model) selectedService(f frame) *apps.App {
	if m.log.combined {
		return nil
	}
	return f.selected.Service()
}

// servingPort is the port the selected service is ready on, for finding its server's pid.
func (m *Model) servingPort(f frame) int {
	app := m.selectedService(f)
	if app == nil {
		return 0
	}
	state, ok := m.runner.State(app.ID)
	if !ok || state.Status != runner.StatusReady || state.URL == "" {
		return 0
	}
	parsed, err := url.Parse(state.URL)
	if err != nil {
		return 0
	}
	port, _ := strconv.Atoi(parsed.Port())
	return port
}

// matchCache keeps the search's matches until the search, the view or the logs change.
type matchCache struct {
	key     string
	matches []int
}

// searchMatches are the positions of the lines in view that match the search.
func (m *Model) searchMatches(f frame) []int {
	if m.log.search == "" {
		return nil
	}
	key := m.log.search + "\x00" + strconv.Itoa(int(m.log.level)) + "\x00" + strconv.FormatUint(m.logs.Version(), 10)
	for id := range f.viewIDs {
		key += "\x00" + id
	}
	if key != m.matches.key {
		m.matches = matchCache{key: key, matches: logs.FindMatches(m.logs.All(f.viewIDs, m.log.level), m.log.search)}
	}
	return m.matches.matches
}
