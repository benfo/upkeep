package tui

import (
	"fmt"
	"slices"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/desktop"
	"upkeep/internal/logs"
	"upkeep/internal/textfmt"
)

// command runs a single-key command on the main screen.
func (m *Model) command(f frame, k key) {
	service := f.selected.Service()
	targets := f.selected.Targets()
	switch {
	case keys.quit.matches(k):
		if len(f.running) == 0 {
			m.stopAndQuit()
			return
		}
		m.ask(fmt.Sprintf("Stop %s and quit?", textfmt.Plural(len(f.running), "running service")), m.stopAndQuit, "q")
		m.confirm.other = &choice{key: keys.leave.keys[0], label: "leave them running", run: func() { m.leave(m.frame()) }}
	case keys.leave.matches(k):
		m.leave(f)
	case keys.startStop.matches(k):
		m.toggleRunning(f)
	case keys.restart.matches(k):
		m.onTargets(f, "Restart", m.restart)
	case keys.open.matches(k):
		// The focused pane decides: the list opens the service in the browser, the logs open in VS Code.
		if f.focus == logsPane {
			m.openLogs(f)
			return
		}
		if service == nil {
			m.showNotice("Select a service to open")
			return
		}
		m.openInBrowser(*service)
	case keys.pin.matches(k):
		m.togglePins(targets)
	case keys.menu.matches(k):
		if f.selected == nil {
			m.showNotice("Select a service or preset first")
			return
		}
		if f.selected.Type == PresetItem && f.selected.ComposeFile {
			m.noticef("%s has no settings here · → lists its services", f.selected.Preset)
			return
		}
		m.overlay = menuOverlay
	case keys.combined.matches(k):
		m.toggleCombined()
	case keys.timestamps.matches(k):
		m.toggleTimestamps()
	case keys.level.matches(k):
		m.cycleLevel()
	case keys.narrow.matches(k), keys.widen.matches(k):
		m.resizeSidebar(f, keys.widen.matches(k))
	case keys.toggleList.matches(k):
		showing := !m.config.View.Sidebar
		m.setView(func(v *config.View) { v.Sidebar = showing })
		m.focus = map[bool]pane{true: listPane, false: logsPane}[showing]
	case keys.visual.matches(k):
		if m.log.visual {
			m.clearSelection()
			return
		}
		m.focus = logsPane
		m.log.part = nil
		m.log.anchor = f.cursorIndex
		m.log.visual = true
	case keys.copy.matches(k), keys.copyScreen.matches(k):
		m.copyLines(f, keys.copy.matches(k) && f.focus == logsPane)
	case keys.clearLogs.matches(k):
		m.clearLogs(f)
	case keys.settings.matches(k):
		m.overlay = settingsOverlay
	case keys.help.matches(k):
		m.overlay = helpOverlay
	case keys.find.matches(k):
		// The focused pane decides: the list filters, the logs search.
		if f.focus == listPane {
			m.list.filtering = true
			m.editor.edit(&m.list.filter)
			return
		}
		m.log.search = ""
		m.log.searchTyping = true
		m.editor.edit(&m.log.search)
	}
}

// ask puts a yes/no question in the footer.
func (m *Model) ask(message string, yes func(), yesKey ...string) {
	m.confirm = &confirm{message: message, yes: yes}
	if len(yesKey) > 0 {
		m.confirm.yesKey = yesKey[0]
	}
}

// onTargets runs action straight away for one service, or after a confirmation when it hits a whole preset.
func (m *Model) onTargets(f frame, verb string, action func([]apps.App)) {
	targets := f.selected.Targets()
	if f.selected == nil || f.selected.Type != PresetItem {
		action(targets)
		return
	}
	m.ask(fmt.Sprintf("%s %s in %s?", verb, textfmt.Plural(len(targets), "service"), f.selected.Preset), func() { action(targets) })
}

// running reports whether the app runs.
func (m *Model) running(app apps.App) bool { return m.runner.Active(app.ID) }

// toggleRunning is s: stop the selection if anything in it runs, stop what runs it outside upkeep, or start it.
func (m *Model) toggleRunning(f frame) {
	targets := f.selected.Targets()
	held := func(app apps.App) bool { _, ok := m.busy[app.ID]; return ok }
	switch StartOrStop(f.selected, m.running, held) {
	case ToggleStop:
		if f.selected.Type != PresetItem {
			m.stop(targets)
			return
		}
		running := slices.DeleteFunc(slices.Clone(targets), func(a apps.App) bool { return !m.running(a) })
		m.ask(fmt.Sprintf("Stop %s in %s?", textfmt.Plural(len(running), "running service"), f.selected.Preset), func() { m.stop(targets) })
	case ToggleFreePort:
		m.freePort(targets[0])
	case ToggleStart:
		m.start(targets)
	}
}

func (m *Model) start(targets []apps.App) {
	if len(targets) > 0 {
		async(func() { m.runner.Start(targets) })
	}
}

func (m *Model) stop(targets []apps.App) {
	for _, app := range targets {
		if m.running(app) {
			async(func() { m.runner.StopApp(app) })
		}
	}
}

func (m *Model) restart(targets []apps.App) {
	for _, app := range targets {
		async(func() {
			m.runner.StopApp(app)
			m.runner.Start([]apps.App{app})
		})
	}
}

// stopAndQuit stops everything upkeep started, remembering it for --last, then quits.
func (m *Model) stopAndQuit() {
	m.confirm = nil
	m.stopping = true
	var ids []string
	for _, app := range m.project.Apps {
		if m.runner.Active(app.ID) {
			ids = append(ids, app.ID)
		}
	}
	if len(ids) > 0 {
		m.updateConfig(func(c *config.Config) { c.LastSession = ids })
	}
	r, saver := m.runner, m.saver
	m.do(func() tea.Msg {
		r.Stop()
		saver.Flush()
		return quitMsg{}
	})
}

// leave closes the list and leaves the services running, to come back to with `up`.
// With nothing running there is nothing to leave, so it quits as q does.
func (m *Model) leave(f frame) {
	if len(f.running) == 0 {
		m.stopAndQuit()
		return
	}
	m.confirm = nil
	m.leaving = len(f.running)
	saver := m.saver
	m.do(func() tea.Msg {
		saver.Flush()
		return quitMsg{}
	})
}

// freePort asks before stopping whatever holds the app's port or runs it in a container, since upkeep didn't start it.
func (m *Model) freePort(app apps.App) {
	owner := m.busy[app.ID]
	name := app.Short()
	switch {
	case owner == nil:
		m.noticef("Couldn't tell which process holds :%d", app.Port)
	case !owner.Stoppable():
		m.noticef(":%d is forwarded by Docker, but docker ps names no container for it · stop it in Docker Desktop", app.Port)
	default:
		holder := owner.Describe()
		stopping := *owner
		question := fmt.Sprintf("Stop %s, which holds :%d for %s?", holder, app.Port, name)
		if app.Port == 0 {
			question = fmt.Sprintf("Stop %s, which runs %s?", holder, name)
		}
		m.ask(question, func() {
			m.noticef("Stopping %s…", holder)
			m.do(func() tea.Msg {
				if err := stopping.Stop(); err != nil {
					return portFreedMsg(fmt.Sprintf("Couldn't stop %s: %v", holder, err))
				}
				return portFreedMsg(fmt.Sprintf("Stopped %s · s starts %s", holder, name))
			})
		})
	}
}

// toggleWatch flips dotnet watch for the app, saves it in .upkeep.json overrides, and restarts the app in the new mode if it's running.
func (m *Model) toggleWatch(app apps.App) {
	name := app.Short()
	if app.WatchCommand == nil {
		m.noticef("%s has no watch mode · only .NET services run under dotnet watch", name)
		return
	}
	on := !m.runner.Watches(app)
	m.runner.SetWatch(app, on)
	m.updateConfig(func(c *config.Config) { c.SetSwitch(app.ID, config.WatchField, on) })
	m.noticef("dotnet watch %s for %s%s · m turns it %s", textfmt.OnOff(on), name, m.restartIfRunning(app), textfmt.OnOff(!on))
}

// nextMode switches the app to its next mode, saves it in .upkeep.json overrides, and restarts the app in it if it's running.
func (m *Model) nextMode(app apps.App) {
	mode := app.NextMode(m.runner.ModeOf(app))
	m.runner.SetMode(app, mode)
	m.updateConfig(func(c *config.Config) { c.SetMode(app.ID, mode) })
	m.noticef("%s runs in %s mode%s", app.Short(), mode, m.restartIfRunning(app))
}

// pickScript opens the palette on the app's scripts, to run one or stop one that's running.
func (m *Model) pickScript(app apps.App) {
	m.overlay = noOverlay
	m.openScopedPalette("scripts in "+app.Short(), func() []PaletteCommand { return m.scriptCommands(app, "") })
}

// runOrStopScript runs one of the app's scripts, or stops it when it's running. Its output goes to the app's log.
func (m *Model) runOrStopScript(app apps.App, name string) {
	if m.runner.ScriptRunning(app.ID, name) {
		async(func() { m.runner.StopScript(app.ID, name) })
		return
	}
	// Off the screen's goroutine: the runner's events go to the screen, which can't take them while it waits here.
	r := m.runner
	m.do(func() tea.Msg {
		if err := r.RunScript(app, name); err != nil {
			return noticeMsg("Couldn't run " + name + ": " + err.Error())
		}
		return nil
	})
}

// restartIfRunning restarts the app so a changed setting takes effect, saying so for the notice.
func (m *Model) restartIfRunning(app apps.App) string {
	if !m.runner.Active(app.ID) {
		return ""
	}
	m.restart([]apps.App{app})
	return " · restarting it"
}

// toggleHidden hides the app from the list, or brings it back, and saves that in .upkeep.json.
func (m *Model) toggleHidden(app apps.App) {
	unhide := m.config.IsHidden(app.ID)
	m.updateConfig(func(c *config.Config) { c.SetHidden(app.ID, !unhide) })
	if unhide {
		m.noticef("Unhid %s", app.Short())
	} else {
		m.noticef("Hid %s · , then . shows hidden services", app.Short())
	}
}

// togglePins pins the apps for the combined view, or unpins them when they're all pinned already.
func (m *Model) togglePins(targets []apps.App) {
	allPinned := !slices.ContainsFunc(targets, func(a apps.App) bool { return !m.log.pinned[a.ID] })
	for _, app := range targets {
		if allPinned {
			delete(m.log.pinned, app.ID)
		} else {
			m.log.pinned[app.ID] = true
		}
	}
}

func (m *Model) resizeSidebar(f frame, wider bool) {
	if !m.config.View.Sidebar {
		m.showNotice("z shows the list first")
		return
	}
	step := -sidebarStep
	if wider {
		step = sidebarStep
	}
	width := min(max(f.sidebarWidth+step, minSidebarWidth), f.maxSidebarWidth)
	switch {
	case width != f.sidebarWidth:
		m.setView(func(v *config.View) { v.SidebarWidth = width })
	case wider:
		m.showNotice("The list is as wide as it goes")
	default:
		m.showNotice("The list is as narrow as it goes")
	}
}

// urlOf is the URL upkeep saw the app announce, or its known port on localhost.
func (m *Model) urlOf(app apps.App) string {
	if state, ok := m.runner.State(app.ID); ok && state.URL != "" {
		return state.URL
	}
	if app.Port != 0 {
		return fmt.Sprintf("http://localhost:%d", app.Port)
	}
	return ""
}

func (m *Model) openInBrowser(app apps.App) {
	url := m.urlOf(app)
	if url == "" {
		m.noticef("No URL known for %s", app.Short())
		return
	}
	async(func() { _ = desktop.Open(url) })
	m.noticef("Opening %s", url)
}

// openLogs opens every line in view, not just those on screen, in VS Code.
func (m *Model) openLogs(f frame) {
	all := m.logs.All(f.viewIDs, m.log.level)
	if len(all) == 0 {
		m.showNotice("No log lines to open")
		return
	}
	title := "logs"
	switch {
	case m.log.combined:
		title = "combined"
	case f.selected != nil && f.selected.Type == PresetItem:
		title = f.selected.Preset
	case f.selected != nil:
		title = f.selected.App.Short()
	}
	text := logs.PlainText(all, logs.TextOptions{Stamped: m.config.View.Timestamps, Tagged: len(f.viewIDs) > 1, NameOf: apps.ShortName})
	m.do(func() tea.Msg {
		file, err := logs.OpenInEditor(text, title)
		if err != nil {
			return noticeMsg("Couldn't open the logs: " + err.Error())
		}
		return noticeMsg(fmt.Sprintf("Opened %s from %s", textfmt.Plural(len(all), "line"), file))
	})
}

// copyLines copies the selection or highlighted line with fromCursor, otherwise the whole screen.
func (m *Model) copyLines(f frame, fromCursor bool) {
	text, what := m.textToCopy(f, fromCursor)
	if what == "" {
		m.showNotice("No log lines on screen to copy")
		return
	}
	// Like vim and tmux, copying ends the selection.
	m.clearSelection()
	m.do(func() tea.Msg {
		if err := desktop.Copy(text); err != nil {
			return noticeMsg("Couldn't copy: " + err.Error())
		}
		return noticeMsg("Copied " + what)
	})
}

// clearLogs empties the logs in view, or with lines selected drops those and everything older.
func (m *Model) clearLogs(f frame) {
	removed, left := 0, 0
	if f.selection != nil {
		removed = m.logs.ClearThrough(f.viewIDs, m.log.level, f.selection.to)
		left = max(f.total-f.selection.to-1, 0)
	} else {
		removed = m.logs.Clear(f.viewIDs)
	}
	if removed == 0 {
		m.showNotice("No log lines to clear")
		return
	}
	m.resetLogCursor()
	// The newer lines stay where they were on screen, unless the scroll was past what's left.
	m.log.offset = min(m.log.offset, max(left-f.logHeight, 0))
	m.noticef("Cleared %s", textfmt.Plural(removed, "line"))
}

// textToCopy is what copying takes and how to say how much it was: with fromCursor the selected part of a line,
// the selected lines or the highlighted line, otherwise the whole screen. what is empty with nothing to copy.
func (m *Model) textToCopy(f frame, fromCursor bool) (text, what string) {
	chosen := f.lines
	switch {
	case fromCursor && f.part != nil:
		text = ansi.Cut(f.drawnText(f.part.line), f.part.from, f.part.to+1)
		return text, textfmt.Plural(utf8.RuneCountInString(text), "character")
	case fromCursor && f.selection != nil:
		all := m.logs.All(f.viewIDs, m.log.level)
		chosen = all[min(max(f.selection.from, 0), len(all)):min(f.selection.to+1, len(all))]
	case fromCursor && f.cursorLine() >= 0:
		chosen = f.lines[f.cursorLine() : f.cursorLine()+1]
	}
	if len(chosen) == 0 {
		return "", ""
	}
	text = logs.PlainText(chosen, logs.TextOptions{Stamped: m.config.View.Timestamps, Tagged: f.multiApp, NameOf: apps.ShortName})
	return text, textfmt.Plural(len(chosen), "line")
}

// settingsMenu is comma's menu: how the list and logs look, and how upkeep behaves.
// Its letters match the main-screen keys where both exist, as e, t and c do.
func (m *Model) settingsMenu(f frame) []MenuEntry {
	view := m.config.View
	set := func(change func(*config.View)) func() { return func() { m.setView(change) } }
	levels := map[logs.Level]string{logs.Info: "all", logs.Warn: "warnings and errors", logs.Error: "errors only"}
	return []MenuEntry{
		{Section: "List", Key: "b", Label: "group by", Value: string(view.Group), Run: set(func(v *config.View) { v.Group = v.Group.Next() })},
		{Section: "List", Key: "s", Label: "sort by", Value: view.Sort.Label(), Run: set(func(v *config.View) { v.Sort = v.Sort.Next() })},
		{Section: "List", Key: "u", Label: "running only", Value: textfmt.OnOff(view.RunningOnly), Run: set(func(v *config.View) { v.RunningOnly = !v.RunningOnly })},
		{Section: "List", Key: ".", Label: "hidden services", Value: map[bool]string{true: "shown", false: "hidden"}[m.list.showHidden], Run: func() { m.list.showHidden = !m.list.showHidden }},
		{Section: "Logs", Key: "e", Label: "level", Value: levels[m.log.level], Run: m.cycleLevel},
		{Section: "Logs", Key: "l", Label: "wrap log lines", Value: textfmt.OnOff(view.Wrap), Run: set(func(v *config.View) { v.Wrap = !v.Wrap })},
		{Section: "Logs", Key: "t", Label: "line times", Value: textfmt.OnOff(view.Timestamps), Run: m.toggleTimestamps},
		{Section: "Logs", Key: "c", Label: "combined logs", Value: textfmt.OnOff(m.log.combined), Run: m.toggleCombined},
		{Section: "upkeep", Key: "o", Label: "desktop notifications", Value: textfmt.OnOff(view.Notify), Run: set(func(v *config.View) { v.Notify = !v.Notify })},
		{Section: "upkeep", Key: "a", Label: "restore last session", Value: textfmt.OnOff(m.config.RestoreLastSession), Run: func() {
			m.updateConfig(func(c *config.Config) { c.RestoreLastSession = !c.RestoreLastSession })
		}},
		{Section: "upkeep", Key: "n", Label: "new preset from everything running", Value: fmt.Sprintf("%d running", len(f.running)), Run: m.newPreset},
		{Section: "upkeep", Key: "f", Label: "edit " + config.File, Run: m.editConfig},
	}
}

// editConfig opens .upkeep.json in an editor, pointed at upkeep's schema so the editor completes keys and flags typos.
// The file is created first when the repo has none; upkeep reloads it when it's saved.
func (m *Model) editConfig() {
	m.syncConfig()
	schema, err := config.WriteSchema()
	if err == nil && m.config.Schema != schema {
		m.config.Schema = schema
	}
	m.saver.Save(m.config)
	m.saver.Flush()
	file := config.Path(m.project.Root)
	m.do(func() tea.Msg {
		if err := desktop.Edit(file, 1); err != nil {
			return noticeMsg("Couldn't open " + config.File + ": " + err.Error())
		}
		return noticeMsg("Opened " + config.File + " · upkeep reloads it when you save")
	})
}

// syncConfig picks up changes made to .upkeep.json outside upkeep, such as in an editor, so they take effect
// and so upkeep's own next change lands on top of them rather than over them.
func (m *Model) syncConfig() {
	loaded, changed, err := m.saver.Check()
	if err != nil {
		m.noticef("%s has a mistake, so upkeep keeps its last settings · %v", config.File, err)
		return
	}
	if !changed {
		return
	}
	before := m.config
	m.config = loaded
	m.project.Apply(loaded.Clone())
	// Modes and watch chosen in upkeep this session give way to ones changed in the file.
	for _, app := range m.project.Apps {
		was, now := before.Overrides[app.ID], loaded.Overrides[app.ID]
		if was.Mode != now.Mode {
			m.runner.SetMode(app, now.Mode)
		}
		if (was.Watch == nil) != (now.Watch == nil) || (now.Watch != nil && *was.Watch != *now.Watch) {
			m.runner.SetWatch(app, app.Watch)
		}
	}
	m.noticef("Reloaded %s", config.File)
}

// cycleLevel shows all lines, then warnings and errors, then errors only.
func (m *Model) cycleLevel() {
	m.log.level = m.log.level.Next()
	m.resetLogCursor()
	m.log.offset = 0
}

// toggleCombined switches between the selection's logs and every service's (or the pinned ones').
func (m *Model) toggleCombined() {
	m.log.combined = !m.log.combined
	m.resetLogCursor()
	m.log.offset = 0
}

func (m *Model) toggleTimestamps() {
	m.setView(func(v *config.View) { v.Timestamps = !v.Timestamps })
}

// selectionMenu is m's menu for the selected row.
func (m *Model) selectionMenu(f frame) []MenuEntry {
	state := MenuState{
		Watches: m.runner.Watches,
		Hidden:  func(a apps.App) bool { return m.config.IsHidden(a.ID) },
		Mode:    m.runner.ModeOf,
	}
	return SelectionMenu(f.selected, state, MenuActions{
		ToggleWatch:      m.toggleWatch,
		NextMode:         m.nextMode,
		PickScript:       m.pickScript,
		ToggleHidden:     m.toggleHidden,
		AddToPreset:      m.addToPreset,
		RemoveFromPreset: m.removeFromPreset,
		RenamePreset:     m.renamePreset,
		DeletePreset:     m.deletePreset,
	})
}
