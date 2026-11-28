package runner

import (
	"time"

	"devx/internal/apps"
)

// Event is something that happened to an app the runner manages. Switch on the concrete type.
type Event interface{ Subject() apps.App }

type (
	// Starting: the app's process is about to start.
	Starting struct{ App apps.App }
	// Output is one line the app printed.
	Output struct {
		App    apps.App
		Line   string
		Stderr bool
	}
	// Ready: the app's port answered or it announced its URL. URL is empty when neither is known.
	Ready struct {
		App apps.App
		URL string
	}
	// AlreadyRunning: the port answered before devx started anything, so the app is left alone.
	AlreadyRunning struct{ App apps.App }
	// Exited: the app stopped on its own. Code is -1 when the platform gives none.
	Exited struct {
		App  apps.App
		Code int
	}
	// Stopped: devx stopped the app on purpose.
	Stopped struct{ App apps.App }
	// Blocked: not started because a dependency failed, never became ready, or can't be found.
	Blocked struct {
		App    apps.App
		Reason string
	}
	// Restarting: a crashed app set to restart starts again after Delay; Attempt counts crashes in a row.
	Restarting struct {
		App     apps.App
		Attempt int
		Delay   time.Duration
	}
	// GaveUp: a crashed app set to restart crashed too often in a row, so it's left exited.
	GaveUp struct {
		App     apps.App
		Crashes int
	}
)

func (e Starting) Subject() apps.App       { return e.App }
func (e Output) Subject() apps.App         { return e.App }
func (e Ready) Subject() apps.App          { return e.App }
func (e AlreadyRunning) Subject() apps.App { return e.App }
func (e Exited) Subject() apps.App         { return e.App }
func (e Stopped) Subject() apps.App        { return e.App }
func (e Blocked) Subject() apps.App        { return e.App }
func (e Restarting) Subject() apps.App     { return e.App }
func (e GaveUp) Subject() apps.App         { return e.App }
