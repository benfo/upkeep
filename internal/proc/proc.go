// Package proc starts commands the way upkeep needs on each platform and stops whole process trees.
package proc

import (
	"os"
	"os/exec"
)

// Command builds the command for argv, run in dir with extra environment variables.
// With shell set, argv is one line of shell, as written in a Procfile or .upkeep.json.
// The process gets its own group where the platform has them, so KillTree can stop everything it starts.
func Command(argv []string, shell bool, dir string, env ...string) *exec.Cmd {
	var command *exec.Cmd
	if shell {
		command = shellCommand(argv[0])
	} else {
		command = exec.Command(argv[0], argv[1:]...)
	}
	command.Dir = dir
	if len(env) > 0 {
		command.Env = append(os.Environ(), env...)
	}
	ownGroup(command)
	return command
}

// StartDetached starts argv in dir cut loose from this terminal, so it outlives it: closing the window or
// pressing Ctrl+C here doesn't reach it. Its output, and that of anything it starts, goes to output.
func StartDetached(argv []string, dir string, output *os.File) error {
	var err error
	for _, attributes := range detachedAttributes() {
		command := exec.Command(argv[0], argv[1:]...)
		command.Dir = dir
		command.Stdout, command.Stderr = output, output
		command.SysProcAttr = attributes
		if err = command.Start(); err == nil {
			return command.Process.Release()
		}
	}
	return err
}
