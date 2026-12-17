package keeper

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"upkeep/internal/proc"
)

func dirOf(at place) string { return filepath.Dir(at.socket) }

func sortServices(services []savedService) {
	slices.SortFunc(services, func(a, b savedService) int { return cmp.Compare(a.ID, b.ID) })
}

func readState(at place) (savedState, bool) {
	var state savedState
	data, err := os.ReadFile(at.state)
	if err != nil || json.Unmarshal(data, &state) != nil {
		return savedState{}, false
	}
	return state, true
}

// Leftover is a service whose keeper died without stopping it.
type Leftover struct {
	ID  string
	PID int
}

// Leftovers are the services the project's last keeper was running that still run. It is only worth asking
// when no keeper runs: a keeper ends by stopping its services, so these are what one that was killed left behind.
func Leftovers(root string) []Leftover {
	at := placeOf(root)
	state, ok := readState(at)
	if !ok {
		return nil
	}
	var left []Leftover
	for _, service := range state.Services {
		// The same pid started at another time is some other process by now.
		if identity, running := proc.Identity(service.PID); running && identity == service.Identity {
			left = append(left, Leftover{ID: service.ID, PID: service.PID})
		}
	}
	if len(left) == 0 {
		_ = os.Remove(at.state)
	}
	return left
}

// StopLeftovers stops the services and everything they started, and returns those it couldn't stop.
func StopLeftovers(root string, list []Leftover) []Leftover {
	for _, service := range list {
		// Whether it worked is read off the processes below: a service that was already ending, as one is once
		// its keeper is gone and it next prints, makes the stopping fail though the service is gone.
		_ = proc.KillTree(service.PID)
	}
	// A stopped process takes a moment to go.
	var failed []Leftover
	for deadline := time.Now().Add(stopWait); ; time.Sleep(pollEvery) {
		// Asking also clears the file of what has gone.
		remaining := Leftovers(root)
		failed = slices.DeleteFunc(slices.Clone(list), func(service Leftover) bool { return !slices.Contains(remaining, service) })
		if len(failed) == 0 || time.Now().After(deadline) {
			return failed
		}
	}
}

// stopWait is how long a stopped service gets to be gone before it counts as not stopped.
const stopWait = 3 * time.Second
