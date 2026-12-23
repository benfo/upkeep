package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/logs"
)

// emptyState is what an empty pane says instead of nothing: why it's empty, and what fills it.
type emptyState struct{ why, fix string }

// rows draws the state below a blank row, wrapped to the pane's width.
func (e emptyState) rows(th theme, width int) []string {
	rows := []string{blank(width)}
	for _, part := range []struct {
		text  string
		style func(string) string
	}{{e.why, func(s string) string { return s }}, {e.fix, func(s string) string { return th.dim.Render(s) }}} {
		if part.text == "" {
			continue
		}
		for _, row := range strings.Split(ansi.Wordwrap(part.text, width, ""), "\n") {
			rows = append(rows, pad(part.style(row), width))
		}
	}
	return rows
}

// listEmpty says why the service list shows nothing.
func (m *Model) listEmpty() emptyState {
	switch {
	case len(m.project.Apps) == 0 && m.config.Presets.Len() == 0:
		return emptyState{
			"upkeep found no services here.",
			"It looks for .csproj web projects, package.json dev, start, serve or develop scripts, compose files, Dockerfiles and Procfiles. Add others under \"custom\" in .upkeep.json.",
		}
	case m.list.filter != "":
		return emptyState{fmt.Sprintf("No services match %q.", m.list.filter), "esc clears the filter."}
	case m.config.View.RunningOnly:
		return emptyState{"Nothing upkeep started is running.", ", then u lists every service, or : finds one to start."}
	default:
		return emptyState{"Every service is hidden.", ", then . shows hidden services."}
	}
}

// logsEmpty says why the log pane shows no lines.
func (m *Model) logsEmpty(f frame) emptyState {
	levels := map[logs.Level]string{logs.Warn: "warnings or errors", logs.Error: "errors"}
	switch {
	case m.log.combined && len(m.log.pinned) > 0:
		return emptyState{"No output from the pinned services yet.", "c goes back to the selection's logs."}
	case m.log.combined:
		return emptyState{"No output from any service yet.", "c goes back to the selection's logs."}
	case f.selected == nil && !m.config.View.Sidebar:
		return emptyState{"Nothing is selected.", "z shows the service list."}
	case f.selected == nil:
		return emptyState{"Nothing is selected.", "Pick a service in the list to see its logs."}
	case m.log.level != logs.Info:
		return emptyState{"No " + levels[m.log.level] + " so far.", "e shows every line."}
	case f.selected.Type == PresetItem:
		return emptyState{"No output from " + f.selected.Preset + " yet.", "s starts its services."}
	case m.runner.Active(f.selected.App.ID):
		return emptyState{"Waiting for " + f.selected.App.Short() + " to print something…", ""}
	default:
		name := f.selected.App.Short()
		where, stoppable := m.runningElsewhere(m.selectedService(f))
		switch {
		case where == "":
			return emptyState{name + " hasn't been started.", "s or enter starts it."}
		case stoppable:
			return emptyState{fmt.Sprintf("upkeep didn't start %s: %s.", name, where), "s stops it, after asking."}
		default:
			return emptyState{fmt.Sprintf("upkeep didn't start %s: %s.", name, where), ""}
		}
	}
}
