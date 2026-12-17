// Package cli holds upkeep's commands.
package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"upkeep/internal/config"
	"upkeep/internal/discovery"
	"upkeep/internal/project"
	"upkeep/internal/update"
)

// version is set to the release tag when a release is built.
var version = "dev"

// exitError ends upkeep with a code once the command has said what went wrong itself.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }

// Execute runs the command line and returns the process's exit code.
func Execute() int {
	if exe, err := executable(); err == nil {
		update.RemoveOld(exe)
	}

	err := rootCommand().Execute()
	var exit exitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.code
	default:
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
}

// rootCommand is `up` itself, which opens the service list, with the other commands under it.
func rootCommand() *cobra.Command {
	var options startOptions
	root := &cobra.Command{
		Use:           "up",
		Short:         "Start a project's apps, services and containers from one place",
		Long:          "Start a project's apps, services and containers from one place.\n\nIn a project, `up` opens the service list. To start services straight away, name them with `up start`.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noTargets,
		// cobra only applies its default of 2 when it reports an unknown command itself, which noTargets does instead.
		SuggestionsMinimumDistance: 2,
		RunE: func(*cobra.Command, []string) error {
			return start(options, nil)
		},
	}
	options.addFlags(root)
	root.AddCommand(initCommand(), keeperCommand(), lsCommand(), startCommand(), stopCommand(), updateCommand())
	return root
}

// noTargets rejects anything after `up` that isn't a command. Presets and apps are started with `up start`,
// so that a command added later can never take the name of someone's preset.
func noTargets(command *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	message := fmt.Sprintf("unknown command %q for %q", args[0], command.CommandPath())
	if suggestions := command.SuggestionsFor(args[0]); len(suggestions) > 0 {
		message += "\n\nDid you mean this?\n\t" + strings.Join(suggestions, "\n\t") + "\n"
	}
	return fmt.Errorf("%s\nTo start a service or preset, use `up start %s`.", message, strings.Join(args, " "))
}

func workingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

// loadProject finds the project around the working folder. Outside one it says so and ends upkeep.
func loadProject() (*discovery.Project, error) {
	loaded, err := discovery.Load(workingDir())
	if none, ok := errors.AsType[*project.NoProjectError](err); ok {
		fmt.Fprintln(os.Stderr, noProjectMessage(none))
		return nil, exitError{1}
	}
	return loaded, err
}

// noProjectMessage says why upkeep won't run in the folder and where to go instead.
// A folder of git repos gets no hint about `up init`, which would make all of them one project.
func noProjectMessage(none *project.NoProjectError) string {
	const help = "\nSee `up --help` for the commands."
	switch {
	case none.Repos == 1:
		return "This folder holds a git repo. Run `up` inside it." + help
	case none.Repos > 1:
		return fmt.Sprintf("This folder holds %d git repos. Run `up` inside one of them.", none.Repos) + help
	}
	return fmt.Sprintf("No project here: %s isn't in a git repo and has no %s.\nRun `up` inside a git repo, or run `up init` to make this folder a project.", none.Dir, config.File) + help
}
