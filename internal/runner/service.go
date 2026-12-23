package runner

import (
	"maps"

	"upkeep/internal/apps"
)

// Service is what the screen and the commands need from whatever runs the apps:
// a Runner in this process, or the background process that holds one.
type Service interface {
	Subscribe(handle func(Event))
	State(id string) (State, bool)
	Active(id string) bool
	Busy() bool
	PortOf(app apps.App) int
	Watches(app apps.App) bool
	SetWatch(app apps.App, on bool)
	ModeOf(app apps.App) string
	SetMode(app apps.App, mode string)
	Start(list []apps.App)
	StopApp(app apps.App)
	Stop()
	RunScript(app apps.App, name string) error
	StopScript(appID, name string)
	ScriptRunning(appID, name string) bool
}

// Snapshot is a runner's state at one moment, so that another process can show it and answer as the runner would.
type Snapshot struct {
	States map[string]State
	// Watch and Modes are the choices made this session, by app id; Ports are the ports apps announced.
	Watch map[string]bool
	Modes map[string]string
	Ports map[string]int
	// Scripts are the scripts running now, by ScriptKey.
	Scripts map[string]bool
	// PIDs are the processes of the apps running now. Those in containers have none.
	PIDs map[string]int
	// WatchAll is --watch: every app that can runs under its watch command unless chosen otherwise.
	WatchAll bool
	Busy     bool
}

// Snapshot copies the runner's state as it is now.
func (r *Runner) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	snapshot := Snapshot{
		States:   maps.Clone(r.states),
		Watch:    maps.Clone(r.watchChoices),
		Modes:    maps.Clone(r.modeChoices),
		Ports:    maps.Clone(r.announcedPorts),
		Scripts:  map[string]bool{},
		PIDs:     map[string]int{},
		WatchAll: r.options.Watch,
		Busy:     len(r.running) > 0 || r.launching > 0 || len(r.scripts) > 0,
	}
	for key := range r.scripts {
		snapshot.Scripts[key] = true
	}
	for id, entry := range r.running {
		if entry.app.Kind != apps.Compose && entry.app.Kind != apps.Docker {
			snapshot.PIDs[id] = entry.command.Process.Pid
		}
	}
	return snapshot
}

// State is the app's state, and false when upkeep hasn't started it this session.
func (s Snapshot) State(id string) (State, bool) {
	state, ok := s.States[id]
	return state, ok
}

// PortOf is the app's known port, or the one it last announced in its output. 0 when unknown.
func (s Snapshot) PortOf(app apps.App) int {
	if app.Port != 0 {
		return app.Port
	}
	return s.Ports[app.ID]
}

// Watches reports whether the app runs under its watch command the next time it starts.
func (s Snapshot) Watches(app apps.App) bool { return watches(app, s.Watch, s.WatchAll) }

// ModeOf is the name of the mode the app starts in, empty when it has no modes.
func (s Snapshot) ModeOf(app apps.App) string { return modeOf(app, s.Modes) }

// ScriptKey names one of an app's scripts among those running.
func ScriptKey(appID, name string) string { return appID + "\x00" + name }

// watches is whether the app runs under its watch command: only apps that have one can,
// and a choice made this session wins over --watch and the app's own setting.
func watches(app apps.App, choices map[string]bool, all bool) bool {
	if app.WatchCommand == nil {
		return false
	}
	if on, ok := choices[app.ID]; ok {
		return on
	}
	return all || app.Watch
}

// modeOf is the app's mode: the one chosen this session, else its saved one, else its first.
func modeOf(app apps.App, choices map[string]string) string {
	chosen, ok := choices[app.ID]
	if !ok {
		chosen = app.Mode
	}
	mode, _ := app.ModeNamed(chosen)
	return mode.Name
}
