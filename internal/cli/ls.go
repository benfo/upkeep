package cli

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"upkeep/internal/apps"
	"upkeep/internal/discovery"
)

var (
	dim    = lipgloss.NewStyle().Faint(true)
	bold   = lipgloss.NewStyle().Bold(true)
	cyan   = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
)

func lsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "List the apps upkeep found and the project's presets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			project, err := discovery.Load(workingDir())
			if err != nil {
				return err
			}
			printProject(project)
			return nil
		},
	}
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

func printProject(project *discovery.Project) {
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
			hidden := ""
			if project.Config.IsHidden(app.ID) {
				hidden = yellow.Render(" (hidden)")
			}
			lipgloss.Printf("  %-*s  %s %s%s%s\n", idWidth, app.ID, port, dim.Render(app.Source), modes(app), hidden)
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
