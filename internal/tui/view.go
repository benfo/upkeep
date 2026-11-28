package tui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"devx/internal/apps"
	"devx/internal/logs"
	"devx/internal/runner"
	"devx/internal/textfmt"
)

var (
	levelColours = map[logs.Level]color.Color{logs.Warn: yellow, logs.Error: red}
	levelTitles  = map[logs.Level]string{logs.Warn: " · warnings and errors", logs.Error: " · errors only"}
	matchStyle   = plain.Foreground(black).Background(yellow)
)

// View draws the screen and declares how the terminal should behave around it.
func (m *Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	// Without mouse reporting the terminal turns the wheel into arrow keys, which move the service list.
	view.MouseMode = tea.MouseModeCellMotion
	// Focus reports decide whether to send desktop notifications.
	view.ReportFocus = true
	view.WindowTitle = m.tabTitle()
	return view
}

func (m *Model) render() string {
	f := m.frame()
	columns, _ := m.size()

	var left []string
	logsWidth := columns
	if m.config.View.Sidebar && m.overlay != helpOverlay {
		left = box(f.sidebarWidth, f.bodyHeight, m.borderColour(f, listPane), m.sidebarContent(f))
		logsWidth -= f.sidebarWidth
	}
	right := box(logsWidth, f.bodyHeight, m.borderColour(f, logsPane), m.logsContent(f, logsWidth-3))

	rows := besideEachOther(left, right)
	rows = append(rows, footerLine(m.footerState(f)).render(columns, plain))
	return strings.Join(rows, "\n")
}

func (m *Model) borderColour(f frame, p pane) color.Color {
	if f.focus == p {
		return cyan
	}
	return gray
}

func (m *Model) sidebarContent(f frame) []string {
	width := f.sidebarWidth - 3
	var title line
	if m.list.filter != "" || m.list.filtering {
		cursor := map[bool]string{true: "█", false: ""}[m.list.filtering]
		title = line{styled("/ "+m.list.filter+cursor, fg(cyan)), styled(" · "+textfmt.Plural(len(f.selectable), "match", "matches")+" · esc clear", dim)}
	} else {
		view := m.config.View
		heading := map[bool]string{true: "Started by devx", false: "Services"}[view.RunningOnly]
		arrangement := view.Sort.Label()
		if view.Group != "none" {
			arrangement = "by " + string(view.Group) + " · " + arrangement
		}
		title = line{styled(heading, dim), styled(" · "+arrangement, fg(gray))}
	}

	content := []string{title.render(width, plain)}
	bar := scrollbar(f.listHeight, len(f.items), f.windowStart)
	for i := range f.listHeight {
		row := blank(f.listWidth)
		if i < len(f.windowRows) {
			item := &f.windowRows[i]
			active := f.selected != nil && item.Key() == f.selected.Key()
			base := plain
			if active {
				base = inverse
			}
			row = m.sidebarRow(item, active).render(f.listWidth, base)
		}
		content = append(content, row+bar[i])
	}
	return content
}

func (m *Model) sidebarRow(item *Item, active bool) line {
	if item.Type == HeaderItem {
		return line{styled(item.Label, bold.Foreground(gray))}
	}
	pointer := unstyled(" ")
	if active {
		pointer = styled("›", fg(cyan))
	}
	if item.Type == PresetItem {
		up := 0
		for _, app := range item.Apps {
			if m.runner.Active(app.ID) {
				up++
			}
		}
		marker := map[bool]string{true: "▾", false: "★"}[item.Expanded]
		return line{pointer, unstyled(" "), styled(marker, fg(green)), unstyled(" " + item.Preset + " "), styled(fmt.Sprintf("%d/%d", up, len(item.Apps)), dim)}
	}

	app := item.App
	hidden := m.config.IsHidden(app.ID)
	l := line{pointer}
	if item.Type == MemberItem {
		l = append(l, styled("  └", dim))
	} else {
		l = append(l, unstyled(" "))
	}
	l = append(l, m.statusDot(app))
	if m.log.pinned[app.ID] {
		l = append(l, styled("◆", fg(magenta)))
	} else {
		l = append(l, unstyled(" "))
	}
	label := item.Label
	if item.Type == MemberItem {
		label = app.Short()
	}
	l = append(l, styled(label, map[bool]lipgloss.Style{true: dim, false: plain}[hidden]))
	if port := m.runner.PortOf(app); port != 0 {
		l = append(l, styled(fmt.Sprintf(" :%d", port), dim))
	}
	if errors := m.logs.ErrorCount(app.ID); errors > 0 {
		l = append(l, styled(" "+textfmt.Plural(errors, "error"), fg(red)))
	}
	if m.runner.Restarts(app) {
		l = append(l, styled(" ↻", dim))
	}
	if m.runner.Watches(app) {
		l = append(l, styled(" ◉", dim))
	}
	if hidden {
		l = append(l, styled(" hidden", fg(yellow).Faint(true)))
	}
	return l
}

func (m *Model) statusDot(app apps.App) span {
	state, known := m.runner.State(app.ID)
	_, busy := m.busy[app.ID]
	switch {
	case known && state.Status == runner.StatusReady:
		return styled("●", fg(green))
	case known && state.Status == runner.StatusStarting:
		return styled("◌", fg(green))
	case m.runner.RestartPending(app.ID):
		return styled("↻", fg(yellow))
	case known && state.Status == runner.StatusExited:
		return styled("●", fg(red))
	case known && state.Status == runner.StatusBlocked:
		return styled("⊘", fg(red))
	case busy:
		return styled("●", fg(yellow))
	case known && state.Status == runner.StatusStopped:
		return styled("○", dim)
	default:
		return unstyled(" ")
	}
}

func (m *Model) logsContent(f frame, width int) []string {
	var lines []line
	switch m.overlay {
	case helpOverlay:
		lines = helpLines()
	case viewOverlay:
		lines = menuLines("View", m.viewMenu(), "esc or v closes this")
	case menuOverlay:
		lines = menuLines(m.menuTitle(f), m.selectionMenu(f), "a key runs it · esc or m closes this")
	case paletteOverlay:
		lines = m.paletteLines(f)
	default:
		return m.logLines(f, width)
	}
	rows := make([]string, len(lines))
	for i, l := range lines {
		rows[i] = l.render(width, plain)
	}
	return rows
}

func (m *Model) menuTitle(f frame) string {
	switch {
	case f.selected == nil:
		return ""
	case f.selected.Type == PresetItem:
		return "★ " + f.selected.Preset
	default:
		return f.selected.App.Short()
	}
}

func (m *Model) paletteLines(f frame) []line {
	matches := m.paletteMatches(f)
	lines := []line{{styled(": "+m.palette.query+"█", fg(cyan)), styled("  type to search services and actions · ↑↓ pick · enter run · esc close", dim)}}
	if len(matches) == 0 {
		return append(lines, nil, line{styled("Nothing matches", dim)})
	}
	chosen := min(m.palette.index, len(matches)-1)
	for i, match := range matches {
		l := line{unstyled("  ")}
		if i == chosen {
			l = line{styled("› ", fg(cyan))}
		}
		for _, part := range match.Parts {
			if part.Match {
				l = append(l, styled(part.Text, bold.Foreground(yellow)))
			} else {
				l = append(l, unstyled(part.Text))
			}
		}
		if match.Command.Hint != "" {
			l = append(l, styled("  "+match.Command.Hint, dim))
		}
		lines = append(lines, highlightWhen(l, i == chosen))
	}
	return lines
}

// highlightWhen lays inverse under every span of the line.
func highlightWhen(l line, on bool) line {
	if !on {
		return l
	}
	for i := range l {
		l[i].style = l[i].style.Inherit(inverse)
	}
	return l
}

func (m *Model) logTitle(f frame) line {
	title := line{styled(m.subject(), bold)}
	service := m.selectedService(f)
	if m.listener.pid != 0 && m.listener.port != 0 && m.listener.port == m.servingPort(f) {
		title = append(title, styled(fmt.Sprintf("  pid %d", m.listener.pid), dim))
	}
	if service != nil && m.runner.Restarts(*service) {
		title = append(title, styled("  ↻ auto-restart", dim))
	}
	if service != nil && m.runner.Watches(*service) {
		title = append(title, styled("  ◉ dotnet watch", dim))
	}
	if held := m.heldBy(service); held != "" {
		title = append(title, styled(held, fg(yellow)))
	}
	if m.log.level != logs.Info {
		title = append(title, styled(levelTitles[m.log.level], fg(levelColours[m.log.level])))
	}
	if m.log.offset > 0 {
		title = append(title, styled(fmt.Sprintf("  ↑ %d lines back · G or end to follow", m.log.offset), fg(yellow)))
	}
	if m.log.search != "" && !m.log.searchTyping {
		title = append(title, styled(m.searchStatus(f), fg(cyan)))
	}
	for i := range title {
		title[i].style = title[i].style.Inherit(bold)
	}
	return title
}

func (m *Model) subject() string {
	f := m.listFrame()
	switch {
	case m.log.combined && len(m.log.pinned) > 0:
		return fmt.Sprintf("Combined · %d pinned", len(m.log.pinned))
	case m.log.combined:
		return "Combined · all"
	case f.selected == nil:
		return ""
	case f.selected.Type == PresetItem:
		return "★ " + f.selected.Preset
	default:
		return f.selected.App.ID
	}
}

// heldBy says who holds the selected service's port, since the list row has no room to say.
func (m *Model) heldBy(service *apps.App) string {
	if service == nil || m.runner.Active(service.ID) {
		return ""
	}
	owner, busy := m.busy[service.ID]
	if !busy {
		return ""
	}
	holder, hint := "another process", ""
	if owner != nil {
		holder = owner.Describe()
		if owner.Stoppable() {
			hint = " · s stops it"
		}
	}
	return fmt.Sprintf("  :%d held by %s%s", service.Port, holder, hint)
}

func (m *Model) searchStatus(f frame) string {
	matches := m.searchMatches(f)
	if len(matches) == 0 {
		return fmt.Sprintf("  /%s · no matches · n N · esc", m.log.search)
	}
	position := ""
	if i := slices.Index(matches, f.cursorIndex); i >= 0 {
		position = fmt.Sprintf("%d of ", i+1)
	}
	return fmt.Sprintf("  /%s · %s%s · n N · esc", m.log.search, position, textfmt.Plural(len(matches), "match", "matches"))
}

func (m *Model) logLines(f frame, width int) []string {
	rows := []string{m.logTitle(f).render(width, plain)}
	var body []string
	for i, l := range f.lines {
		body = append(body, m.logRows(f, l, f.focus == logsPane && f.highlighted(i))...)
	}
	bar := scrollbar(f.logHeight, f.total, max(f.total-m.log.offset-len(f.lines), 0))
	for i := range f.logHeight {
		row := blank(f.logWidth)
		if i < len(body) {
			row = body[i]
		}
		rows = append(rows, row+bar[i])
	}
	return rows
}

// logRows draws one log line: one row cut to fit, or several when wrapping.
func (m *Model) logRows(f frame, l logs.Line, highlighted bool) []string {
	base := plain
	if colour, ok := levelColours[l.Level]; ok {
		base = fg(colour)
	}
	if l.Event && l.Level == logs.Info {
		base = base.Faint(true)
	}
	if highlighted {
		base = base.Reverse(true)
	}

	var spans line
	if f.multiApp {
		spans = append(spans, styled(f.tagOf(l.AppID), fg(m.colourOf(l.AppID))))
	}
	switch {
	case m.log.search != "":
		for _, part := range logs.SplitOnMatches(l.Text, m.log.search) {
			if part.Match {
				spans = append(spans, styled(part.Text, matchStyle))
			} else {
				spans = append(spans, unstyled(part.Text))
			}
		}
	case highlighted:
		// The line's own colour codes would end the highlight part way along.
		spans = append(spans, unstyled(ansi.Strip(l.Text)))
	default:
		spans = append(spans, unstyled(l.Text))
	}

	if !m.config.View.Wrap {
		return []string{spans.render(f.logWidth, base)}
	}
	var styled strings.Builder
	for _, sp := range spans {
		styled.WriteString(sp.style.Inherit(base).Render(sp.text))
	}
	wrapped := strings.Split(ansi.Hardwrap(styled.String(), f.logWidth, true), "\n")
	for i, row := range wrapped {
		if i > 0 {
			row = base.Render(row)
		}
		wrapped[i] = pad(row, f.logWidth)
	}
	return wrapped
}

func (m *Model) colourOf(appID string) color.Color {
	if colour, ok := m.colours[appID]; ok {
		return colour
	}
	return lipgloss.Color("7")
}

func (m *Model) footerState(f frame) footerState {
	selecting := -1
	if m.log.visual {
		selecting = 1
		if f.selection != nil {
			selecting = f.selection.count()
		}
	}
	state := footerState{
		stopping:     m.stopping,
		confirm:      m.confirm,
		prompt:       m.prompt,
		notice:       m.notice,
		filtering:    m.list.filtering,
		selecting:    selecting,
		searching:    m.log.search,
		searchTyping: m.log.searchTyping,
	}
	if m.log.searchTyping {
		state.searchMatches = len(m.searchMatches(f))
	}
	return state
}
