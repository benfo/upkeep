package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"upkeep/internal/update"
)

func updateCommand() *cobra.Command {
	var check bool
	command := &cobra.Command{
		Use:   "update",
		Short: "Replace upkeep with the latest release",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			ctx, cancel := context.WithTimeout(command.Context(), 2*time.Minute)
			defer cancel()
			exe, err := executable()
			if err != nil {
				return err
			}
			message, err := runUpdate(ctx, update.New(), version, exe, check)
			if message != "" {
				fmt.Fprintln(command.OutOrStdout(), message)
			}
			return err
		},
	}
	command.Flags().BoolVar(&check, "check", false, "only say whether a newer release exists")
	return command
}

// runUpdate brings the binary at exe, which is at version current, up to the latest release, or with check only looks.
// It returns what to tell the user.
func runUpdate(ctx context.Context, updater update.Updater, current, exe string, check bool) (string, error) {
	if current == "dev" {
		return "", fmt.Errorf("this is a development build, so it won't replace itself. Install a release to use `up update`: %s", update.Releases)
	}
	latest, err := updater.Latest(ctx)
	if err != nil {
		return "", fmt.Errorf("couldn't find the latest release: %w", err)
	}
	if !update.Newer(latest, current) {
		return fmt.Sprintf("upkeep %s is the latest release.", current), nil
	}
	if check {
		return fmt.Sprintf("upkeep %s is available; you have %s. Run `up update` to install it.", latest, current), nil
	}
	if err := updater.Install(ctx, latest, exe); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return "", fmt.Errorf("couldn't replace %s: %w. Run it again with the rights to write there", exe, err)
		}
		return "", err
	}
	return fmt.Sprintf("Updated upkeep from %s to %s.", current, latest), nil
}

// executable is the file this process runs from, behind any symlink, so an update replaces the binary and not a link to it.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}
