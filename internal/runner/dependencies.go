package runner

import (
	"errors"
	"fmt"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/ports"
)

func (r *Runner) dependenciesOf(app apps.App) []apps.App {
	if r.options.Lookup == nil {
		return nil
	}
	var found []apps.App
	for _, id := range app.DependsOnIn(r.ModeOf(app)) {
		if dependency, ok := r.options.Lookup(id); ok {
			found = append(found, dependency)
		}
	}
	return found
}

// withDependencies returns the apps plus everything they depend on or bring along, dependencies first,
// and why any of them can't be started.
func (r *Runner) withDependencies(list []apps.App) ([]apps.App, map[string]string) {
	var all []apps.App
	added := map[string]bool{}
	visiting := map[string]bool{}
	problems := map[string]string{}

	var visit func(app apps.App)
	visit = func(app apps.App) {
		if added[app.ID] {
			return
		}
		if visiting[app.ID] {
			problems[app.ID] = app.Name + " is part of a dependency cycle"
			return
		}
		visiting[app.ID] = true
		if r.options.Lookup != nil {
			for _, id := range app.Brings {
				if brought, ok := r.options.Lookup(id); ok && !visiting[id] {
					visit(brought)
				}
			}
			for _, id := range app.DependsOnIn(r.ModeOf(app)) {
				if dependency, ok := r.options.Lookup(id); ok {
					visit(dependency)
				} else {
					problems[app.ID] = fmt.Sprintf("depends on %s, which upkeep can't find", id)
				}
			}
		}
		delete(visiting, app.ID)
		added[app.ID] = true
		all = append(all, app)
	}
	for _, app := range list {
		visit(app)
	}
	return all, problems
}

// whenReady waits until the app is ready, returning why it won't be otherwise.
func (r *Runner) whenReady(app apps.App) error {
	if _, managed := r.State(app.ID); !managed {
		// Not managed by upkeep, or left alone because its port was already taken.
		if app.Port != 0 && ports.IsOpen(app.Port) {
			return nil
		}
		return fmt.Errorf("%s isn't running", app.Name)
	}

	timeout := r.options.ReadyTimeout
	if timeout == 0 {
		timeout = defaultReadyTimeout
	}
	deadline := time.After(timeout)
	for {
		r.mu.Lock()
		state, managed := r.states[app.ID]
		changed := r.changed
		r.mu.Unlock()

		// AlreadyRunning clears the state: its port answered, which is all a dependent needs.
		if !managed {
			return nil
		}
		if err, settled := readiness(app, state); settled {
			return err
		}
		select {
		case <-changed:
		case <-deadline:
			return fmt.Errorf("%s wasn't ready after %ds", app.Name, int(timeout.Round(time.Second).Seconds()))
		}
	}
}

// readiness says whether a state settles the wait for a dependency, and how.
func readiness(app apps.App, state State) (error, bool) {
	switch state.Status {
	case StatusReady:
		return nil, true
	case StatusExited:
		return fmt.Errorf("%s exited (%s)", app.Name, CodeText(state.Code)), true
	case StatusStopped:
		return errors.New(app.Name + " was stopped"), true
	case StatusBlocked:
		return errors.New(app.Name + " couldn't start"), true
	default:
		return nil, false
	}
}
