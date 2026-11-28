package runner

import (
	"time"

	"devx/internal/apps"
)

// RestartPolicy decides when a crashed app set to restart starts again.
type RestartPolicy struct {
	// FirstDelay is the wait before the first restart; each crash in a row doubles it, up to MaxDelay.
	FirstDelay time.Duration
	MaxDelay   time.Duration
	// Attempts is the crashes in a row before giving up.
	Attempts int
	// Stable is how long a run must last to count as not crash-looping, so the count starts over.
	Stable time.Duration
}

var defaultPolicy = RestartPolicy{FirstDelay: time.Second, MaxDelay: 30 * time.Second, Attempts: 5, Stable: time.Minute}

func (p RestartPolicy) withDefaults() RestartPolicy {
	if p.FirstDelay == 0 {
		p.FirstDelay = defaultPolicy.FirstDelay
	}
	if p.MaxDelay == 0 {
		p.MaxDelay = defaultPolicy.MaxDelay
	}
	if p.Attempts == 0 {
		p.Attempts = defaultPolicy.Attempts
	}
	if p.Stable == 0 {
		p.Stable = defaultPolicy.Stable
	}
	return p
}

// delay is the wait before restarting after this many crashes in a row.
func (p RestartPolicy) delay(crashes int) time.Duration {
	delay := p.FirstDelay << (crashes - 1)
	if delay > p.MaxDelay || delay <= 0 {
		return p.MaxDelay
	}
	return delay
}

// restartBook keeps each app's crashes in a row, its waiting restart, and auto-restart turned on or off this session.
// Its methods expect the runner's mu to be held.
type restartBook struct {
	crashes map[string]int
	timers  map[string]*time.Timer
	choices map[string]bool
	// stops counts stops by hand per app; a restart planned before the latest stop is dropped.
	stops map[string]int
}

func newRestartBook() restartBook {
	return restartBook{crashes: map[string]int{}, timers: map[string]*time.Timer{}, choices: map[string]bool{}, stops: map[string]int{}}
}

func (b *restartBook) cancel(id string) {
	if timer, ok := b.timers[id]; ok {
		timer.Stop()
		delete(b.timers, id)
	}
}

func (b *restartBook) cancelAll() {
	for id := range b.timers {
		b.cancel(id)
	}
}

func (b *restartBook) resetCrashes(id string) { delete(b.crashes, id) }

// Restarts reports whether the app starts again after a crash.
func (r *Runner) Restarts(app apps.App) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.restartsLocked(app)
}

func (r *Runner) restartsLocked(app apps.App) bool {
	if on, ok := r.restarts.choices[app.ID]; ok {
		return on
	}
	return app.Restart
}

// SetRestart turns auto-restart on or off; turning it off also cancels a restart that's waiting.
func (r *Runner) SetRestart(app apps.App, on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.restarts.choices[app.ID] = on
	if !on {
		r.restarts.cancel(app.ID)
		r.restarts.resetCrashes(app.ID)
	}
}

// RestartPending reports whether a crashed app is waiting to be started again.
func (r *Runner) RestartPending(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.restarts.timers[id]
	return ok
}

func (r *Runner) scheduleRestart(app apps.App, ran time.Duration, stops int) {
	stillWanted := func() bool { return r.restarts.stops[app.ID] == stops && !r.stopping }
	r.mu.Lock()
	if !stillWanted() {
		r.mu.Unlock()
		return
	}
	crashes := r.restarts.crashes[app.ID] + 1
	if ran >= r.policy.Stable {
		crashes = 1
	}
	if crashes > r.policy.Attempts {
		r.restarts.resetCrashes(app.ID)
		r.mu.Unlock()
		r.emit(GaveUp{App: app, Crashes: crashes - 1})
		return
	}
	r.restarts.crashes[app.ID] = crashes

	delay := r.policy.delay(crashes)
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		r.mu.Lock()
		current := r.restarts.timers[app.ID] == timer
		if current {
			delete(r.restarts.timers, app.ID)
			r.launching++
		}
		r.mu.Unlock()
		if current {
			r.launch([]apps.App{app}, stillWanted)
		}
	})
	r.restarts.timers[app.ID] = timer
	r.mu.Unlock()
	r.emit(Restarting{App: app, Attempt: crashes, Delay: delay})
}
