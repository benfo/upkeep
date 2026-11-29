package runner

import (
	"fmt"
	"os/exec"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/proc"
)

// runningScript is one of an app's scripts the runner started.
type runningScript struct {
	command *exec.Cmd
	// stopped is set under mu when it's stopped on purpose, so its end reads as stopped rather than failed.
	stopped bool
	done    chan struct{}
}

func scriptKey(appID, name string) string { return appID + "\x00" + name }

// ScriptRunning reports whether the app's script runs.
func (r *Runner) ScriptRunning(appID, name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.scripts[scriptKey(appID, name)] != nil
}

// RunScript starts one of the app's scripts in its folder, with the env of the app's mode.
// Its output goes to the app's log; the app's own state is left alone. It returns once the script has started.
func (r *Runner) RunScript(app apps.App, name string) error {
	script, ok := app.ScriptNamed(name)
	if !ok {
		return fmt.Errorf("%s has no script called %s", app.Short(), name)
	}
	command := proc.Command(script.Command, false, app.Cwd, app.EnvIn(r.ModeOf(app))...)
	// Output waits until the started line is in the log, so it never comes before it.
	announced := make(chan struct{})
	lineTo := func(stderr bool) *lineWriter {
		return &lineWriter{emit: func(line string) {
			<-announced
			r.emit(Output{App: app, Line: line, Stderr: stderr})
		}}
	}
	stdout, stderr := lineTo(false), lineTo(true)
	command.Stdout, command.Stderr = stdout, stderr
	command.WaitDelay = exitWait

	key := scriptKey(app.ID, name)
	entry := &runningScript{command: command, done: make(chan struct{})}
	r.mu.Lock()
	switch {
	case r.stopping:
		r.mu.Unlock()
		return fmt.Errorf("upkeep is quitting")
	case r.scripts[key] != nil:
		r.mu.Unlock()
		return fmt.Errorf("%s is already running in %s", name, app.Short())
	}
	if err := command.Start(); err != nil {
		r.mu.Unlock()
		return err
	}
	r.scripts[key] = entry
	r.mu.Unlock()

	started := time.Now()
	r.emit(ScriptStarted{App: app, Script: name, Command: script.Command})
	close(announced)

	go func() {
		err := command.Wait()
		stdout.flush()
		stderr.flush()
		code := exitCode(err)
		if command.ProcessState != nil {
			code = command.ProcessState.ExitCode()
		}
		r.mu.Lock()
		delete(r.scripts, key)
		quitting, stopped := r.stopping, entry.stopped
		r.mu.Unlock()
		close(entry.done)
		if !quitting {
			r.emit(ScriptFinished{App: app, Script: name, Code: code, Took: time.Since(started), Stopped: stopped})
		}
	}()
	return nil
}

// StopScript stops the app's script if it runs, and waits for it to end.
func (r *Runner) StopScript(appID, name string) {
	r.mu.Lock()
	entry := r.scripts[scriptKey(appID, name)]
	if entry != nil {
		entry.stopped = true
	}
	r.mu.Unlock()
	if entry != nil {
		entry.kill()
	}
}

// kill stops the script's process tree and waits for its end to be handled.
func (e *runningScript) kill() {
	select {
	case <-e.done:
		return
	default:
	}
	_ = proc.KillTree(e.command.Process.Pid)
	<-e.done
}
