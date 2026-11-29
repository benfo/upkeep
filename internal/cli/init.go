package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"upkeep/internal/config"
	"upkeep/internal/project"
)

func initCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Make this folder a project by giving it a " + config.File,
		Long:  "Make this folder a project by giving it a " + config.File + ".\nA git repo is a project already; there the file goes in the repo's top folder.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return initProject(workingDir(), cmd.OutOrStdout())
		},
	}
}

// initProject writes a default .upkeep.json where upkeep would look for one from cwd:
// the git repo's top folder, or cwd outside a repo. A file already there is left as it is.
func initProject(cwd string, out io.Writer) error {
	root, ok := project.GitRoot(cwd)
	if !ok {
		root = cwd
	}
	file := config.Path(root)
	if _, err := os.Stat(file); err == nil {
		fmt.Fprintf(out, "%s is already there, left as it is.\n", file)
		return nil
	}

	settings := config.Default()
	if schema, err := config.WriteSchema(); err == nil {
		settings.Schema = schema
	}
	if err := config.Save(root, settings); err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s\n", file)
	return nil
}
