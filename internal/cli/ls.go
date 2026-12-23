package cli

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"upkeep/internal/apps"
	"upkeep/internal/discovery"
	"upkeep/internal/keeper"
	"upkeep/internal/runner"
)

var (
	dim    = lipgloss.NewStyle().Faint(true)
	bold   = lipgloss.NewStyle().Bold(true)
	cyan   = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	red    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

func lsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "List the apps upkeep found, marking those that run, and the project's presets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := loadProject()
			if err != nil {
				return err
			}
			printProject(project, backgroundStatus(project))
			return nil
		},
	}
}

// backgroundStatus says, by app id, where each service upkeep runs in the background stands.
// Services not started, or stopped on purpose, have no entry.
func backgroundStatus(project *discovery.Project) map[string]string {
	status := map[string]string{}
	client, err := keeper.Dial(project.Root, keeper.ClientOptions{Quiet: true})
	if err != nil {
		// What a background process that died left running.
		for _, service := range keeper.Leftovers(project.Root) {
			status[service.ID] = yellow.Render("● left running")
		}
		return status
	}
	defer client.Close()
	for id, state := range client.Snapshot().States {
		switch state.Status {
		case runner.StatusReady:
			status[id] = green.Render("● running")
		case runner.StatusStarting:
			status[id] = yellow.Render("● starting")
		case runner.StatusBlocked:
			status[id] = red.Render("× not started")
		case runner.StatusExited:
			if state.Failed() {
				status[id] = red.Render("× exited (" + runner.CodeText(state.Code) + ")")
			}
		}
	}
	return status
}

// modes lists the app's modes with the one it starts in marked, or nothing when it has none.
func modes(app apps.App) string {
	if len(app.Modes) == 0 {
		return ""
	}
	current, _ := app.ModeNamed(app.Mode)
	var names []string
	for _, mode := range app.Modes {
		if mode.Name == current.Name {
			names = append(names, cyan.Render("["+mode.Name+"]"))
		} else {
			names = append(names, dim.Render(mode.Name))
		}
	}
	return "  " + strings.Join(names, dim.Render(" · "))
}

// printProject lists the project's apps and presets. status marks the apps that run in the background.
func printProject(project *discovery.Project, status map[string]string) {
	lipgloss.Println(dim.Render(project.Root))

	idWidth := 0
	for _, app := range project.Apps {
		idWidth = max(idWidth, len(app.ID))
	}
	for _, kind := range apps.Kinds {
		group := slices.DeleteFunc(slices.Clone(project.Apps), func(a apps.App) bool { return a.Kind != kind })
		if len(group) == 0 {
			continue
		}
		lipgloss.Printf("\n%s\n", bold.Render(kind.Label()))
		for _, app := range group {
			port := strings.Repeat(" ", 7)
			if app.Port != 0 {
				port = cyan.Render(fmt.Sprintf("%-7s", fmt.Sprintf(":%d", app.Port)))
			}
			optional := ""
			if app.Optional {
				optional = dim.Render(" (optional)")
			}
			hidden := ""
			if project.Config.IsHidden(app.ID) {
				hidden = yellow.Render(" (hidden)")
			}
			running := ""
			if mark, ok := status[app.ID]; ok {
				running = "  " + mark
			}
			lipgloss.Printf("  %-*s  %s %s%s%s%s%s\n", idWidth, app.ID, port, dim.Render(app.Source), modes(app), optional, hidden, running)
		}
	}
	if len(status) > 0 {
		defer lipgloss.Printf("\n%s\n", dim.Render("`up` opens the service list · `up stop` stops what runs"))
	}

	if files := apps.ComposeFiles(project.Apps); len(files) > 0 {
		lipgloss.Printf("\n%s\n", bold.Render("Compose files"))
		for _, file := range files {
			var names []string
			for _, app := range file.Apps {
				names = append(names, app.Name)
			}
			lipgloss.Printf("  %s  %s\n", green.Render(file.Name), dim.Render("starts "+strings.Join(names, ", ")))
		}
	}

	if project.Config.Presets.Len() == 0 {
		return
	}
	lipgloss.Printf("\n%s\n", bold.Render("Presets"))
	for _, name := range project.Config.Presets.Names() {
		ids, _ := project.Config.Presets.Get(name)
		lipgloss.Printf("  %s  %s\n", green.Render(name), dim.Render(strings.Join(ids, ", ")))
	}
}
