// Package cli holds upkeep's commands.
package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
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
	root.AddCommand(lsCommand(), startCommand())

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
