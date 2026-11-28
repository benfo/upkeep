package tui

import (
	"fmt"

	"devx/internal/apps"
	"devx/internal/desktop"
	"devx/internal/ports"
	"devx/internal/textfmt"
)

// paletteCommands is everything the palette offers: the screen's actions by name, then actions on each preset and service.
func (m *Model) paletteCommands(f frame) []PaletteCommand {
	commands := m.screenCommands(f)
	for _, name := range m.config.Presets.Names() {
		commands = append(commands, m.presetCommands(name)...)
	}
	for _, app := range m.project.Apps {
		commands = append(commands, m.serviceCommands(app)...)
	}
	return commands
}

func (m *Model) screenCommands(f frame) []PaletteCommand {
	byKey := func(label, key string) PaletteCommand {
		return PaletteCommand{Label: label, Hint: key, Run: func() { m.command(m.frame(), key) }}
	}
	combined := map[bool]string{true: "Show the selection's logs", false: "Show combined logs"}[m.log.combined]
	sidebar := map[bool]string{true: "Hide the service list", false: "Show the service list"}[m.config.View.Sidebar]
	commands := []PaletteCommand{
		byKey(combined, "c"),
		byKey("Cycle the log level", "e"),
		byKey("Copy the log lines on screen", "Y"),
		{Label: "Open the logs in VS Code", Hint: "o in the logs", Run: func() { m.openLogs(m.frame()) }},
		byKey(sidebar, "z"),
		byKey("Widen the service list", "]"),
		byKey("Narrow the service list", "["),
		{Label: "New preset from everything running", Hint: "m", Run: m.newPreset},
	}
	for _, entry := range m.viewMenu() {
		commands = append(commands, PaletteCommand{Label: "View: " + entry.Label, Hint: "now " + entry.Value, Run: entry.Run})
	}
	return append(commands, byKey("Show all keys", "?"), byKey("Quit", "q"))
}

func (m *Model) presetCommands(name string) []PaletteCommand {
	ids, _ := m.config.Presets.Get(name)
	var members []apps.App
	for _, id := range ids {
		if app := m.project.Find(id); app != nil {
			members = append(members, *app)
		}
	}
	count := textfmt.Plural(len(members), "service")
	return []PaletteCommand{
		{Label: "Start preset " + name, Hint: count, Run: func() { m.start(members) }},
		{Label: "Stop preset " + name, Hint: count, Run: func() {
			m.ask(fmt.Sprintf("Stop %s in %s?", count, name), func() { m.stop(members) })
		}},
		{Label: "Rename preset " + name, Hint: "m", Run: func() { m.renamePreset(name) }},
		{Label: "Delete preset " + name, Hint: "m · asks first", Run: func() { m.deletePreset(name) }},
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
		{Label: turn(m.runner.Restarts(app)) + " auto-restart for " + name, Hint: "m", Run: func() { m.toggleRestart(app) }},
	}
	if app.WatchCommand != nil {
		settings = append(settings, PaletteCommand{Label: turn(m.runner.Watches(app)) + " dotnet watch for " + name, Hint: "m", Run: func() { m.toggleWatch(app) }})
	}
	hide := map[bool]string{true: "Unhide ", false: "Hide "}[m.config.IsHidden(app.ID)]
	settings = append(settings, PaletteCommand{Label: hide + name, Hint: "m", Run: func() { m.toggleHidden(app) }})

	if !m.runner.Active(app.ID) {
		commands := []PaletteCommand{{Label: "Start " + name, Hint: "s", Run: func() { m.start([]apps.App{app}) }}}
		if owner := m.busy[app.ID]; owner != nil && owner.Stoppable() {
			commands = append(commands, PaletteCommand{
				Label: fmt.Sprintf("Stop %s, holding :%d for %s", ports.Label(owner), app.Port, name),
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

// turn is how a switch's palette command starts: what running it would do.
func turn(on bool) string {
	if on {
		return "Turn off"
	}
	return "Turn on"
}

// paletteMatches are the commands matching the palette's query that fit on screen.
func (m *Model) paletteMatches(f frame) []PaletteMatch {
	return SearchCommands(m.paletteCommands(f), m.palette.query, max(f.logHeight-1, 3))
}
