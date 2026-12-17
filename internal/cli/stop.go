package cli

import (
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/discovery"
	"upkeep/internal/keeper"
	"upkeep/internal/textfmt"
)

// keeperCommand runs the project's background process. upkeep starts it itself; it isn't for typing.
func keeperCommand() *cobra.Command {
	return &cobra.Command{
		Use:    "keeper <project root>",
		Short:  "Keep a project's services running in the background (upkeep starts this itself)",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return keeper.Serve(args[0], keeper.Options{Version: version})
		},
	}
}

func stopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop [targets...]",
		Short: "Stop services left running in the background",
		Long:  "Stop services left running in the background, without opening the service list.\nTargets are preset names or app ids (see `up ls`). With none, it stops everything.",
		RunE: func(command *cobra.Command, requested []string) error {
			return stop(requested, command.OutOrStdout())
		},
	}
}

// stop stops the named presets and apps, or everything when none are named, and says on out what it did.
func stop(requested []string, out io.Writer) error {
	project, err := loadProject()
	if err != nil {
		return err
	}
	chosen, ok := resolveTargets(project, requested)
	if !ok {
		return exitError{1}
	}

	client, err := keeper.Dial(project.Root, keeper.ClientOptions{Lookup: project.Find, Quiet: true})
	if errors.Is(err, keeper.ErrNotRunning) {
		stopLeft(project, chosen, len(requested) == 0, out)
		return nil
	}
	if err != nil {
		return err
	}
	defer client.Close()

	if len(requested) > 0 {
		for _, app := range chosen {
			if !client.Active(app.ID) {
				fmt.Fprintf(out, "%s isn't running\n", app.ID)
				continue
			}
			client.StopApp(app)
			fmt.Fprintf(out, "Stopped %s\n", app.ID)
		}
		return nil
	}

	running := 0
	for _, state := range client.Snapshot().States {
		if state.Active() {
			running++
		}
	}
	rememberSession(project, client.Active)
	client.Stop()
	if running == 0 {
		fmt.Fprintln(out, "Nothing was running.")
	} else {
		fmt.Fprintf(out, "Stopped %s.\n", textfmt.Plural(running, "service"))
	}
	return nil
}

// rememberSession saves what runs for --last, as quitting the service list does.
func rememberSession(project *discovery.Project, active func(id string) bool) {
	var ids []string
	for _, app := range project.Apps {
		if active(app.ID) {
			ids = append(ids, app.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	saver := config.NewSaver(project.Root)
	settings := project.Config.Clone()
	settings.LastSession = ids
	saver.Save(settings)
	saver.Flush()
}

// stopLeft stops what a background process that died left running: all of it, or the chosen apps.
func stopLeft(project *discovery.Project, chosen []apps.App, all bool, out io.Writer) {
	left := keeper.Leftovers(project.Root)
	if !all {
		left = slices.DeleteFunc(left, func(service keeper.Leftover) bool {
			return !slices.ContainsFunc(chosen, func(app apps.App) bool { return app.ID == service.ID })
		})
	}
	if len(left) == 0 {
		fmt.Fprintln(out, "Nothing is running in the background.")
		return
	}
	fmt.Fprintf(out, "upkeep's background process had ended, leaving %s running.\n", leftoverNames(left))
	stopLeftovers(project.Root, left, out)
}
