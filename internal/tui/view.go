package tui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/apps"
	"upkeep/internal/logs"
	"upkeep/internal/runner"
	"upkeep/internal/textfmt"
)

var (
	levelTitles = map[logs.Level]string{logs.Warn: " · warnings and errors", logs.Error: " · errors only"}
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
	view.ProgressBar = m.progressBar()
	return view
}

func (m *Model) render() string {
	f := m.frame()
	columns, _ := m.size()

	var left []string
	logsWidth := columns
	if m.config.View.Sidebar {
		left = box(f.sidebarWidth, f.bodyHeight, m.borderColour(f, listPane), m.sidebarContent(f))
		logsWidth -= f.sidebarWidth
	}
	right := box(logsWidth, f.bodyHeight, m.borderColour(f, logsPane), m.logLines(f, logsWidth-3))

	rows := besideEachOther(left, right)
	screen := strings.Join(rows, "\n")
	return m.withOverlay(f, screen) + "\n" + footerLine(m.theme, m.footerState(f)).render(columns, plain)
}

func (m *Model) borderColour(f frame, p pane) color.Color {
	if f.focus == p {
		return m.theme.focusBorder
	}
	return m.theme.border
}

func (m *Model) sidebarContent(f frame) []string {
	th := m.theme
	width := f.sidebarWidth - 3
	var title line
	if m.list.filter != "" || m.list.filtering {
		filter := styled(m.list.filter, th.accent)
		if m.list.filtering {
			filter = unstyled(m.editor.view(th))
		}
		title = line{styled("/ ", th.accent), filter, styled(" · "+textfmt.Plural(len(f.selectable), "match", "matches")+" · esc clear", th.dim)}
	} else {
		view := m.config.View
		heading := map[bool]string{true: "Started by upkeep", false: "Services"}[view.RunningOnly]
		arrangement := view.Sort.Label()
		if view.Group != "none" {
			arrangement = "by " + string(view.Group) + " · " + arrangement
		}
		title = line{styled(heading, th.dim), styled(" · "+arrangement, th.muted)}
	}

	content := []string{title.render(width, plain)}
	bar := scrollbar(m.theme, f.listHeight, len(f.items), f.windowStart)
	var empty []string
	if len(f.items) == 0 {
		empty = m.listEmpty().rows(th, f.listWidth)
	}
	for i := range f.listHeight {
		row := blank(f.listWidth)
		if i < len(empty) {
			row = empty[i]
		}
		if i < len(f.windowRows) {
			item := &f.windowRows[i]
			active := f.selected != nil && item.Key() == f.selected.Key()
			base := plain
			if active {
				base = th.inverse
			}
			row = m.sidebarRow(item, active).render(f.listWidth, base)
		}
		content = append(content, row+bar[i])
	}
	return content
}

func (m *Model) sidebarRow(item *Item, active bool) line {
	th := m.theme
	if item.Type == HeaderItem {
		return line{styled(item.Label, th.heading)}
	}
	pointer := unstyled(" ")
	if active {
		pointer = styled("›", th.accent)
	}
	if item.Type == PresetItem {
		up := 0
		for _, app := range item.Apps {
			if m.runner.Active(app.ID) {
				up++
			}
		}
		marker := map[bool]string{true: "▾", false: "▸"}[item.Expanded]
		return line{pointer, unstyled(" "), styled(marker, th.ok), unstyled(" " + item.Preset + " "), styled(fmt.Sprintf("%d/%d", up, len(item.Apps)), th.dim)}
	}

	app := item.App
	hidden := m.config.IsHidden(app.ID)
	l := line{pointer}
	if item.Type == MemberItem {
		l = append(l, styled("  └", th.dim))
	} else {
		l = append(l, unstyled(" "))
	}
	l = append(l, m.statusDot(app))
	if m.log.pinned[app.ID] {
		l = append(l, styled("◆", th.pin))
	} else {
		l = append(l, unstyled(" "))
	}
	label := item.Label
	if item.Type == MemberItem {
		label = app.Short()
	}
	l = append(l, styled(label, map[bool]lipgloss.Style{true: th.dim, false: plain}[hidden]))
	if mode := m.runner.ModeOf(app); mode != "" {
		l = append(l, styled(" · "+mode, th.accent))
	}
	if port := m.runner.PortOf(app); port != 0 {
		l = append(l, styled(fmt.Sprintf(" :%d", port), th.dim))
	}
	if errors := m.logs.ErrorCount(app.ID); errors > 0 {
		l = append(l, styled(" "+textfmt.Plural(errors, "error"), th.bad))
	}
	if m.runner.Watches(app) {
		l = append(l, styled(" ◉", th.dim))
	}
	if app.Optional {
		l = append(l, styled(" optional", th.dim))
	}
	if hidden {
		l = append(l, styled(" hidden", th.warn.Faint(true)))
	}
	return l
}

// statusDot is the symbol beside a service. Symbols must be in Cascadia Mono, Windows Terminal's font:
// ones it lacks are drawn from a wider fallback font and spill out of their cell.
func (m *Model) statusDot(app apps.App) span {
	th := m.theme
	state, known := m.runner.State(app.ID)
	_, busy := m.busy[app.ID]
	switch {
	case known && state.Status == runner.StatusReady:
		return styled("●", th.ok)
	case known && state.Status == runner.StatusStarting:
		return styled(m.spinner.View(), th.ok)
	case known && state.Status == runner.StatusExited:
		return styled("●", th.bad)
	case known && state.Status == runner.StatusBlocked:
		return styled("×", th.bad)
	case busy:
		return styled("●", th.warn)
	case known && state.Status == runner.StatusStopped:
		return styled("○", th.dim)
	default:
		return unstyled(" ")
	}
}

func (m *Model) menuTitle(f frame) string {
	switch {
	case f.selected == nil:
		return ""
	case f.selected.Type == PresetItem:
		return "▸ " + f.selected.Preset
	default:
		return f.selected.App.Short()
	}
}

// paletteLines are the query, then each match, the chosen one highlighted.
func (m *Model) paletteLines(matches []PaletteMatch) []line {
	th := m.theme
	about := "search services and actions"
	if m.palette.scope != nil {
		about = m.palette.title
	}
	lines := []line{{styled(": ", th.accent), unstyled(m.editor.view(th)), styled("  "+about+" · ↑↓ pick · enter or click runs · esc closes", th.dim)}}
	if len(matches) == 0 {
		return append(lines, nil, line{styled("Nothing matches", th.dim)})
	}
	chosen := min(m.palette.index, len(matches)-1)
	for i, match := range matches {
		l := line{unstyled("  ")}
		if i == chosen {
			l = line{styled("› ", th.accent)}
		}
		for _, part := range match.Parts {
			if part.Match {
				l = append(l, styled(part.Text, th.warn.Bold(true)))
			} else {
				l = append(l, unstyled(part.Text))
			}
		}
		if match.Command.Hint != "" {
			l = append(l, styled("  "+match.Command.Hint, th.dim))
		}
		lines = append(lines, highlightWhen(l, i == chosen))
	}
	return lines
}

// highlightWhen draws the line in reverse video.
func highlightWhen(l line, on bool) line {
	if !on {
		return l
	}
	for i := range l {
		l[i].style = l[i].style.Reverse(true)
	}
	return l
}

func (m *Model) logTitle(f frame) line {
	th := m.theme
	title := line{styled(m.subject(), th.bold)}
	service := m.selectedService(f)
	if m.listener.pid != 0 && m.listener.port != 0 && m.listener.port == m.servingPort(f) {
		title = append(title, styled(fmt.Sprintf("  pid %d", m.listener.pid), th.dim))
	}
	if service != nil && m.runner.Watches(*service) {
		title = append(title, styled("  ◉ dotnet watch", th.dim))
	}
	if held := m.heldBy(service); held != "" {
		title = append(title, styled(held, th.warn))
	}
	if m.log.level != logs.Info {
		title = append(title, styled(levelTitles[m.log.level], th.level(m.log.level)))
	}
	if m.log.offset > 0 {
		title = append(title, styled(fmt.Sprintf("  ↑ %d lines back · G or end to follow", m.log.offset), th.warn))
	}
	if m.log.search != "" && !m.log.searchTyping {
		title = append(title, styled(m.searchStatus(f), th.accent))
	}
	for i := range title {
		title[i].style = title[i].style.Inherit(th.bold)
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
		return "▸ " + f.selected.Preset
	default:
		return f.selected.App.ID
	}
}

// heldBy says who holds the selected service's port, or which container runs it, since the list row has no room to say.
func (m *Model) heldBy(service *apps.App) string {
	where, stoppable := m.runningElsewhere(service)
	if where == "" {
		return ""
	}
	if stoppable {
		where += " · s stops it"
	}
	return "  " + where
}

// runningElsewhere says what runs a service upkeep didn't start, as ":5000 held by dotnet.exe pid 1234" or
// "running in container db-1", and whether s can stop it. It is empty when nothing does.
func (m *Model) runningElsewhere(service *apps.App) (where string, stoppable bool) {
	if service == nil || m.runner.Active(service.ID) {
		return "", false
	}
	owner, busy := m.busy[service.ID]
	if !busy {
		return "", false
	}
	holder := "another process"
	if owner != nil {
		holder, stoppable = owner.Describe(), owner.Stoppable()
	}
	if service.Port == 0 {
		return "running in " + holder, stoppable
	}
	return fmt.Sprintf(":%d held by %s", service.Port, holder), stoppable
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
		if part := f.partOf(i); part != nil {
			body = append(body, m.partRows(f, l, part)...)
			continue
		}
		body = append(body, m.logRows(f, l, f.focus == logsPane && f.highlighted(i))...)
	}
	if len(f.lines) == 0 {
		body = m.logsEmpty(f).rows(m.theme, f.logWidth)
	}
	bar := scrollbar(m.theme, f.logHeight, f.total, max(f.total-m.log.offset-len(f.lines), 0))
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
	th := m.theme
	base := th.level(l.Level)
	if l.Event && l.Level == logs.Info {
		base = base.Faint(true)
	}
	if highlighted {
		base = base.Reverse(true)
	}

	var spans line
	if f.stamped {
		spans = append(spans, styled(l.Stamp(), th.dim))
	}
	if f.multiApp {
		spans = append(spans, styled(f.tagOf(l.AppID), plain.Foreground(m.colourOf(l.AppID))))
	}
	switch {
	case m.log.search != "":
		for _, part := range logs.SplitOnMatches(l.Text, m.log.search) {
			if part.Match {
				spans = append(spans, styled(part.Text, th.match))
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

// partRows draws a log line with part of it selected: the part in reverse, the rest in the line's colour.
// The line's own colours are left out, as they are on a selected line.
func (m *Model) partRows(f frame, l logs.Line, part *linePart) []string {
	base := m.theme.level(l.Level)
	selected := plain.Reverse(true)
	var rows []string
	before := 0
	for _, row := range f.drawnRows(l) {
		width := ansi.StringWidth(row)
		from := min(max(part.from-before, 0), width)
		to := min(max(part.to+1-before, 0), width)
		drawn := line{unstyled(ansi.Cut(row, 0, from)), styled(ansi.Cut(row, from, to), selected), unstyled(ansi.Cut(row, to, width))}
		rows = append(rows, drawn.render(f.logWidth, base))
		before += width
	}
	return rows
}

func (m *Model) colourOf(appID string) color.Color {
	if i, ok := m.tagIndex[appID]; ok {
		return m.theme.tags[i%len(m.theme.tags)]
	}
	return m.theme.border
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
		field:        m.editor.view(m.theme),
		searchTyping: m.log.searchTyping,
	}
	if m.log.searchTyping {
		state.searchMatches = len(m.searchMatches(f))
	}
	return state
}
