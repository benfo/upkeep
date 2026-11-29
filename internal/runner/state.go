package runner

import "fmt"

// Status is where an app upkeep started this session stands.
type Status int

const (
	StatusStarting Status = iota
	StatusReady
	StatusExited
	StatusStopped
	StatusBlocked
)

// State is an app's status with what goes with it. Only apps upkeep has started this session have one.
type State struct {
	Status Status
	// URL is set when ready, if known.
	URL string
	// Code is the exit code when exited, -1 when unknown.
	Code int
	// Reason says why the app is blocked.
	Reason string
}

// Active reports whether the app is starting or ready.
func (s State) Active() bool { return s.Status == StatusStarting || s.Status == StatusReady }

// Ready reports whether the app is up and answering.
func (s State) Ready() bool { return s.Status == StatusReady }

// Failed reports whether the app crashed or couldn't start.
func (s State) Failed() bool {
	return s.Status == StatusBlocked || (s.Status == StatusExited && s.Code != 0)
}

// CodeText is the exit code as people read it.
func CodeText(code int) string {
	if code < 0 {
		return "null"
	}
	return fmt.Sprint(code)
}
