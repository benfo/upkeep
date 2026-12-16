// Package cli holds upkeep's commands.
package cli

import (
	"errors"
	"fmt"
	"os"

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
	root := &cobra.Command{
		Use:           "up",
		Short:         "Start a project's apps, services and containers from one place",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(initCommand(), lsCommand(), startCommand(), updateCommand())
	if exe, err := executable(); err == nil {
		update.RemoveOld(exe)
	}

	err := root.Execute()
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
	switch {
	case none.Repos == 1:
		return "This folder holds a git repo. Run `up` inside it."
	case none.Repos > 1:
		return fmt.Sprintf("This folder holds %d git repos. Run `up` inside one of them.", none.Repos)
	}
	return fmt.Sprintf("No project here: %s isn't in a git repo and has no %s.\nRun `up` inside a git repo, or run `up init` to make this folder a project.", none.Dir, config.File)
}
