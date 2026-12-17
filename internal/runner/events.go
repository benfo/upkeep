package runner

import (
	"fmt"
	"time"

	"upkeep/internal/apps"
)

// Event is something that happened to an app the runner manages. Switch on the concrete type.
// The app is left out of an event's JSON: between processes it travels as its id.
type Event interface{ Subject() apps.App }

type (
	// Starting: the app's process is about to start.
	Starting struct {
		App apps.App `json:"-"`
	}
	// Output is one line the app printed.
	Output struct {
		App    apps.App `json:"-"`
		Line   string
		Stderr bool
	}
	// Ready: the app's port answered or it announced its URL. URL is empty when neither is known.
	Ready struct {
		App apps.App `json:"-"`
		URL string
	}
	// AlreadyRunning: the port answered before upkeep started anything, so the app is left alone.
	AlreadyRunning struct {
		App apps.App `json:"-"`
	}
	// Exited: the app stopped on its own. Code is -1 when the platform gives none.
	Exited struct {
		App  apps.App `json:"-"`
		Code int
	}
	// Stopped: upkeep stopped the app on purpose.
	Stopped struct {
		App apps.App `json:"-"`
	}
	// Blocked: not started because a dependency failed, never became ready, or can't be found.
	Blocked struct {
		App    apps.App `json:"-"`
		Reason string
	}
	// ScriptStarted: one of the app's scripts started; its lines come as the app's Output.
	ScriptStarted struct {
		App     apps.App `json:"-"`
		Script  string
		Command []string
	}
	// ScriptFinished: the script ended on its own, or was stopped on purpose. Not sent when upkeep quits.
	ScriptFinished struct {
		App     apps.App `json:"-"`
		Script  string
		Code    int
		Took    time.Duration
		Stopped bool
	}
)

func (e Starting) Subject() apps.App       { return e.App }
func (e Output) Subject() apps.App         { return e.App }
func (e Ready) Subject() apps.App          { return e.App }
func (e AlreadyRunning) Subject() apps.App { return e.App }
func (e Exited) Subject() apps.App         { return e.App }
func (e Stopped) Subject() apps.App        { return e.App }
func (e Blocked) Subject() apps.App        { return e.App }
func (e ScriptStarted) Subject() apps.App  { return e.App }
func (e ScriptFinished) Subject() apps.App { return e.App }

// Failed reports whether the script ended with an error rather than finishing or being stopped.
func (e ScriptFinished) Failed() bool { return !e.Stopped && e.Code != 0 }

// Outcome says how the script ended, such as "build failed with code 1 after 3.2s".
func (e ScriptFinished) Outcome() string {
	took := e.Took.Round(time.Second)
	if e.Took < 10*time.Second {
		took = e.Took.Round(100 * time.Millisecond)
	}
	switch {
	case e.Stopped:
		return e.Script + " stopped"
	case e.Failed():
		return fmt.Sprintf("%s failed with code %s after %s", e.Script, CodeText(e.Code), took)
	default:
		return fmt.Sprintf("%s finished in %s", e.Script, took)
	}
}
