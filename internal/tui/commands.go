package tui

import (
	"fmt"
	"strings"

	"upkeep/internal/apps"
	"upkeep/internal/desktop"
	"upkeep/internal/ports"
	"upkeep/internal/textfmt"
)

// paletteCommands is everything the palette offers: the screen's actions by name, then actions on each preset and service.
func (m *Model) paletteCommands(f frame) []PaletteCommand {
	commands := m.screenCommands(f)
	for _, name := range m.config.Presets.Names() {
		commands = append(commands, m.presetCommands(name)...)
	}
	for _, file := range composeFiles(m.project.Apps, &m.config) {
		commands = append(commands, m.groupCommands(file.Name, file.Name, file.Apps)...)
	}
	for _, app := range m.project.Apps {
		commands = append(commands, m.serviceCommands(app)...)
	}
	return commands
}

func (m *Model) screenCommands(f frame) []PaletteCommand {
	byKey := func(label string, b binding) PaletteCommand {
		return PaletteCommand{Label: label, Hint: b.keys[0], Run: func() { m.command(m.frame(), key{name: b.keys[0]}) }}
	}
	sidebar := map[bool]string{true: "Hide the service list", false: "Show the service list"}[m.config.View.Sidebar]
	commands := []PaletteCommand{
		byKey("Copy the log lines on screen", keys.copyScreen),
		{Label: "Open the logs in VS Code", Hint: "o in the logs", Run: func() { m.openLogs(m.frame()) }},
		byKey("Clear the logs", keys.clearLogs),
		byKey(sidebar, keys.toggleList),
		byKey("Widen the service list", keys.widen),
		byKey("Narrow the service list", keys.narrow),
	}
	for _, entry := range m.settingsMenu(f) {
		hint := ""
		if entry.Value != "" {
			hint = "now " + entry.Value
		}
		commands = append(commands, PaletteCommand{Label: "Settings: " + entry.Label, Hint: hint, Run: entry.Run})
	}
	return append(commands, byKey("Show all keys", keys.help), byKey("Close the list and leave services running", keys.leave), byKey("Stop everything and quit", keys.quit))
}

func (m *Model) presetCommands(name string) []PaletteCommand {
	ids, _ := m.config.Presets.Get(name)
	var members []apps.App
	for _, id := range ids {
		if app, ok := m.project.Find(id); ok {
			members = append(members, app)
		}
	}
	return append(m.groupCommands(name, "preset "+name, members),
		PaletteCommand{Label: "Rename preset " + name, Hint: "m", Run: func() { m.renamePreset(name) }},
		PaletteCommand{Label: "Delete preset " + name, Hint: "m · asks first", Run: func() { m.deletePreset(name) }},
	)
}

// groupCommands start and stop services as a group; title is what the commands call it.
func (m *Model) groupCommands(name, title string, members []apps.App) []PaletteCommand {
	count := textfmt.Plural(len(members), "service")
	return []PaletteCommand{
		{Label: "Start " + title, Hint: count, Run: func() { m.start(members) }},
		{Label: "Stop " + title, Hint: count, Run: func() {
			m.ask(fmt.Sprintf("Stop %s in %s?", count, name), func() { m.stop(members) })
		}},
	}
}

func (m *Model) serviceCommands(app apps.App) []PaletteCommand {
	name := app.Short()
	show := PaletteCommand{Label: "Show " + name, Hint: "select it and focus its logs", Run: func() {
		m.list.filter = ""
		if m.config.IsHidden(app.ID) {
			m.list.showHidden = true
		}
		m.list.selectedKey = app.ID
		m.focus = logsPane
	}}
	settings := []PaletteCommand{
		show,
	}
	if app.WatchCommand != nil {
		settings = append(settings, PaletteCommand{Label: turn(m.runner.Watches(app)) + " dotnet watch for " + name, Hint: "m", Run: func() { m.toggleWatch(app) }})
	}
	settings = append(settings, m.scriptCommands(app, " in "+name)...)
	hide := map[bool]string{true: "Unhide ", false: "Hide "}[m.config.IsHidden(app.ID)]
	settings = append(settings, PaletteCommand{Label: hide + name, Hint: "m", Run: func() { m.toggleHidden(app) }})

	if !m.runner.Active(app.ID) {
		commands := []PaletteCommand{{Label: "Start " + name, Hint: "s", Run: func() { m.start([]apps.App{app}) }}}
		if owner := m.busy[app.ID]; owner != nil && owner.Stoppable() {
			label := fmt.Sprintf("Stop %s, holding :%d for %s", ports.Label(owner), app.Port, name)
			if app.Port == 0 {
				label = fmt.Sprintf("Stop %s, running %s", ports.Label(owner), name)
			}
			commands = append(commands, PaletteCommand{
				Label: label,
				Hint:  "asks first",
				Run:   func() { m.freePort(app) },
			})
		}
		return append(commands, settings...)
	}

	commands := []PaletteCommand{
		{Label: "Restart " + name, Run: func() { m.restart([]apps.App{app}) }},
		{Label: "Stop " + name, Hint: "s", Run: func() { m.stop([]apps.App{app}) }},
	}
	if url := m.urlOf(app); url != "" {
		commands = append(commands, PaletteCommand{Label: "Open " + name + " in the browser", Hint: url, Run: func() { async(func() { _ = desktop.Open(url) }) }})
	}
	return append(commands, settings...)
}

// scriptCommands run or stop each of the app's scripts, with suffix after the script's name.
func (m *Model) scriptCommands(app apps.App, suffix string) []PaletteCommand {
	var commands []PaletteCommand
	for _, script := range app.Scripts {
		verb := "Run "
		if m.runner.ScriptRunning(app.ID, script.Name) {
			verb = "Stop "
		}
		commands = append(commands, PaletteCommand{
			Label: verb + script.Name + suffix,
			Hint:  strings.Join(script.Command, " "),
			Run:   func() { m.runOrStopScript(app, script.Name) },
		})
	}
	return commands
}

// turn is how a switch's palette command starts: what running it would do.
func turn(on bool) string {
	if on {
		return "Turn off"
	}
	return "Turn on"
}

// paletteMatches are the commands matching the palette's query that fit on screen.
func (m *Model) paletteMatches(f frame) []PaletteMatch {
	commands := m.paletteCommands
	if m.palette.scope != nil {
		commands = func(frame) []PaletteCommand { return m.palette.scope() }
	}
	return SearchCommands(commands(f), m.palette.query, max(f.logHeight-1, 3))
}
