package tui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"devx/internal/apps"
	"devx/internal/config"
	"devx/internal/desktop"
	"devx/internal/logs"
	"devx/internal/textfmt"
)

// command runs a single-key command on the main screen.
func (m *Model) command(f frame, input string) {
	service := f.selected.Service()
	targets := f.selected.Targets()
	switch input {
	case "q":
		if len(f.running) == 0 {
			m.stopAndQuit()
			return
		}
		m.ask(fmt.Sprintf("Stop %s and quit?", textfmt.Plural(len(f.running), "running service")), m.stopAndQuit, "q")
	case "s":
		m.toggleRunning(f)
	case "r":
		m.onTargets(f, "Restart", m.restart)
	case "o":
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
	case "p":
		m.togglePins(targets)
	case "m":
		if f.selected == nil {
			m.showNotice("Select a service or preset first")
			return
		}
		m.overlay = menuOverlay
	case "c":
		m.log.combined = !m.log.combined
		m.resetLogCursor()
		m.log.offset = 0
	case "e":
		m.log.level = m.log.level.Next()
		m.resetLogCursor()
		m.log.offset = 0
	case "[", "]":
		m.resizeSidebar(f, input == "]")
	case "z":
		showing := !m.config.View.Sidebar
		m.setView(func(v *config.View) { v.Sidebar = showing })
		m.focus = map[bool]pane{true: listPane, false: logsPane}[showing]
	case "V":
		if m.log.visual {
			m.clearSelection()
			return
		}
		m.focus = logsPane
		m.log.anchor = f.cursorIndex
		m.log.visual = true
	case "y", "Y":
		m.copyLines(f, input == "y" && f.focus == logsPane)
	case "v":
		m.overlay = viewOverlay
	case "?":
		m.overlay = helpOverlay
	case "/":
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

// running reports whether the app runs, or waits to restart.
func (m *Model) running(app apps.App) bool {
	return m.runner.Active(app.ID) || m.runner.RestartPending(app.ID)
}

// toggleRunning is s: stop the selection if anything in it runs, free a held port, or start it.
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

// stopAndQuit stops everything devx started, remembering it for --last, then quits.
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

// freePort asks before stopping whatever holds the app's port, since it's a process devx didn't start.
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
		m.ask(fmt.Sprintf("Stop %s, which holds :%d for %s?", holder, app.Port, name), func() {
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

// toggleRestart flips auto-restart for the app now and saves it in .devx.json overrides, so it lasts.
func (m *Model) toggleRestart(app apps.App) {
	on := !m.runner.Restarts(app)
	m.runner.SetRestart(app, on)
	m.updateConfig(func(c *config.Config) { c.SetSwitch(app.ID, config.RestartField, on) })
	if on {
		m.noticef("Auto-restart on for %s · after a crash it starts again, waiting longer each time · m turns it off", app.Short())
	} else {
		m.noticef("Auto-restart off for %s", app.Short())
	}
}

// toggleWatch flips dotnet watch for the app, saves it like auto-restart, and restarts the app in the new mode if it's running.
func (m *Model) toggleWatch(app apps.App) {
	name := app.Short()
	if app.WatchCommand == nil {
		m.noticef("%s has no watch mode · only .NET services run under dotnet watch", name)
		return
	}
	on := !m.runner.Watches(app)
	m.runner.SetWatch(app, on)
	m.updateConfig(func(c *config.Config) { c.SetSwitch(app.ID, config.WatchField, on) })
	running := m.runner.Active(app.ID)
	restarting := ""
	if running {
		m.restart([]apps.App{app})
		restarting = " · restarting it"
	}
	m.noticef("dotnet watch %s for %s%s · m turns it %s", textfmt.OnOff(on), name, restarting, textfmt.OnOff(!on))
}

// toggleHidden hides the app from the list, or brings it back, and saves that in .devx.json.
func (m *Model) toggleHidden(app apps.App) {
	unhide := m.config.IsHidden(app.ID)
	m.updateConfig(func(c *config.Config) { c.SetHidden(app.ID, !unhide) })
	if unhide {
		m.noticef("Unhid %s", app.Short())
	} else {
		m.noticef("Hid %s · v . shows hidden services", app.Short())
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

// urlOf is the URL devx saw the app announce, or its known port on localhost.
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
	text := logs.PlainText(all, len(f.viewIDs) > 1, apps.ShortName)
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
	chosen := f.lines
	switch {
	case fromCursor && f.selection != nil:
		all := m.logs.All(f.viewIDs, m.log.level)
		chosen = all[min(max(f.selection.from, 0), len(all)):min(f.selection.to+1, len(all))]
	case fromCursor && f.cursorLine() >= 0:
		chosen = f.lines[f.cursorLine() : f.cursorLine()+1]
	}
	if len(chosen) == 0 {
		m.showNotice("No log lines on screen to copy")
		return
	}
	// Like vim and tmux, copying ends the selection.
	m.clearSelection()
	text := logs.PlainText(chosen, f.multiApp, apps.ShortName)
	count := len(chosen)
	m.do(func() tea.Msg {
		if err := desktop.Copy(text); err != nil {
			return noticeMsg("Couldn't copy: " + err.Error())
		}
		return noticeMsg("Copied " + textfmt.Plural(count, "line"))
	})
}

// viewMenu is v's menu of how the list and logs look.
func (m *Model) viewMenu() []MenuEntry {
	view := m.config.View
	hidden := map[bool]string{true: "shown", false: "hidden"}[m.list.showHidden]
	return []MenuEntry{
		{Key: "b", Label: "group by", Value: string(view.Group), Run: func() { m.setView(func(v *config.View) { v.Group = v.Group.Next() }) }},
		{Key: "t", Label: "sort by", Value: view.Sort.Label(), Run: func() { m.setView(func(v *config.View) { v.Sort = v.Sort.Next() }) }},
		{Key: "u", Label: "running only", Value: textfmt.OnOff(view.RunningOnly), Run: func() { m.setView(func(v *config.View) { v.RunningOnly = !v.RunningOnly }) }},
		{Key: "w", Label: "wrap log lines", Value: textfmt.OnOff(view.Wrap), Run: func() { m.setView(func(v *config.View) { v.Wrap = !v.Wrap }) }},
		{Key: "d", Label: "desktop notifications", Value: textfmt.OnOff(view.Notify), Run: func() { m.setView(func(v *config.View) { v.Notify = !v.Notify }) }},
		{Key: ".", Label: "hidden services", Value: hidden, Run: func() { m.list.showHidden = !m.list.showHidden }},
		{Key: "a", Label: "restore last session", Value: textfmt.OnOff(m.config.RestoreLastSession), Run: func() {
			m.updateConfig(func(c *config.Config) { c.RestoreLastSession = !c.RestoreLastSession })
		}},
	}
}

// selectionMenu is m's menu for the selected row.
func (m *Model) selectionMenu(f frame) []MenuEntry {
	state := MenuState{
		Restarts: m.runner.Restarts,
		Watches:  m.runner.Watches,
		Hidden:   func(a apps.App) bool { return m.config.IsHidden(a.ID) },
		Running:  len(f.running),
	}
	return SelectionMenu(f.selected, state, MenuActions{
		ToggleRestart:    m.toggleRestart,
		ToggleWatch:      m.toggleWatch,
		ToggleHidden:     m.toggleHidden,
		AddToPreset:      m.addToPreset,
		RemoveFromPreset: m.removeFromPreset,
		RenamePreset:     m.renamePreset,
		DeletePreset:     m.deletePreset,
		NewPreset:        m.newPreset,
	})
}
