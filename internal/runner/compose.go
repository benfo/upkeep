package runner

import (
	"bytes"
	"slices"
	"strings"
	"sync"

	"upkeep/internal/apps"
	"upkeep/internal/ports"
	"upkeep/internal/proc"
)

// composeFiles names the compose files a service comes from, the same for every service of the same files.
func composeFiles(app apps.App) string { return strings.Join(app.ComposeBase(), "\x00") }

// composeLock is the lock that keeps docker compose commands on the app's files apart.
func (r *Runner) composeLock(app apps.App) *sync.RWMutex {
	r.mu.Lock()
	defer r.mu.Unlock()
	files := composeFiles(app)
	if r.composeLocks[files] == nil {
		r.composeLocks[files] = &sync.RWMutex{}
	}
	return r.composeLocks[files]
}

// composeBatches groups the compose apps that are free to start by what one docker compose up can start:
// services of the same files, with the same variables set for them.
func (r *Runner) composeBatches(list []apps.App, free func(apps.App) bool) [][]apps.App {
	var batches [][]apps.App
	at := map[string]int{}
	for _, app := range list {
		if app.Kind != apps.Compose || !free(app) {
			continue
		}
		key := composeFiles(app) + "\x00\x00" + strings.Join(app.OwnEnvIn(r.ModeOf(app)), "\x00")
		i, ok := at[key]
		if !ok {
			i = len(batches)
			at[key] = i
			batches = append(batches, nil)
		}
		batches[i] = append(batches[i], app)
	}
	return batches
}

// startCompose starts services of one compose file with a single docker compose up, so that two commands
// never both create a service they share. When that fails it tries each on its own, to tell which can't start and why.
func (r *Runner) startCompose(list []apps.App) {
	list = r.leaveTaken(list)
	if len(list) == 0 {
		return
	}
	r.mu.Lock()
	for _, app := range list {
		// Known before they run, so that quitting in the meantime stops them.
		r.inContainers[app.ID] = app
	}
	r.mu.Unlock()
	for _, app := range list {
		r.emit(Starting{App: app})
	}

	lock := r.composeLock(list[0])
	lock.Lock()
	defer lock.Unlock()
	if out, err := r.composeUp(list); err == nil {
		for _, app := range list {
			r.followCompose(app)
		}
		return
	} else if len(list) == 1 {
		r.composeFailed(list[0], out, err)
		return
	}
	for _, app := range list {
		if out, err := r.composeUp([]apps.App{app}); err != nil {
			r.composeFailed(app, out, err)
		} else {
			r.followCompose(app)
		}
	}
}

// leaveTaken drops the apps whose port is taken, unless it's their own container that has it: that one is taken over,
// as compose does with one that publishes no port.
func (r *Runner) leaveTaken(list []apps.App) []apps.App {
	var running map[string]ports.Container
	return slices.DeleteFunc(slices.Clone(list), func(app apps.App) bool {
		if app.Port == 0 || !ports.IsOpen(app.Port) {
			return false
		}
		if running == nil {
			running = ports.ComposeContainers(app.ComposeBase(), app.Cwd)
		}
		if _, own := running[app.Name]; own {
			return false
		}
		r.leaveAlone(app)
		return true
	})
}

// composeUp runs docker compose up for the services and returns what it printed. It does nothing once upkeep is quitting.
func (r *Runner) composeUp(list []apps.App) (string, error) {
	first := list[0]
	argv := append(first.ComposeBase(), "up", "-d")
	for _, app := range list {
		argv = append(argv, app.Name)
	}
	var out bytes.Buffer
	command := proc.Command(argv, false, first.Cwd, first.EnvIn(r.ModeOf(first))...)
	command.Stdout, command.Stderr = &out, &out
	command.WaitDelay = exitWait

	// Started under the lock, so that quitting either finds it to kill or keeps it from starting.
	r.mu.Lock()
	if r.stopping {
		r.mu.Unlock()
		return "", nil
	}
	err := command.Start()
	if err == nil {
		r.composing[command] = true
	}
	r.mu.Unlock()
	if err != nil {
		return err.Error(), err
	}
	err = command.Wait()
	r.mu.Lock()
	delete(r.composing, command)
	r.mu.Unlock()
	return out.String(), err
}

func (r *Runner) composeFailed(app apps.App, out string, err error) {
	r.mu.Lock()
	delete(r.inContainers, app.ID)
	r.mu.Unlock()
	for _, line := range strings.Split(strings.TrimRight(out, "\r\n"), "\n") {
		r.emit(Output{App: app, Line: strings.TrimRight(line, "\r"), Stderr: true})
	}
	r.exited(app, exitCode(err))
}

// followCompose follows the logs of a service compose has up, unless it was stopped in the meantime.
// One that publishes no port has nothing more to wait for.
func (r *Runner) followCompose(app apps.App) {
	r.mu.Lock()
	_, wanted := r.inContainers[app.ID]
	r.mu.Unlock()
	if !wanted {
		return
	}
	logs := append(app.ComposeBase(), "logs", "-f", "--no-log-prefix", "--tail", "20", app.Name)
	r.track(app, proc.Command(logs, false, app.Cwd))
	if app.Port != 0 {
		return
	}
	r.mu.Lock()
	entry := r.running[app.ID]
	r.mu.Unlock()
	if entry != nil {
		r.markReady(entry, "")
	}
}

// composeStop stops the service, once no docker compose up on its files is still at work.
func (r *Runner) composeStop(app apps.App) {
	lock := r.composeLock(app)
	lock.RLock()
	defer lock.RUnlock()
	_ = proc.Command(append(app.ComposeBase(), "stop", app.Name), false, app.Cwd).Run()
}
