// Package runner starts and stops apps and follows their output and state.
package runner

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/apps"
	"upkeep/internal/ports"
	"upkeep/internal/proc"
)

// Options configure a Runner. The zero value runs apps without watch mode and ignores dependencies.
type Options struct {
	// Watch runs every app that has a watch command under it, as --watch does.
	Watch bool
	// Lookup finds the apps named in DependsOn. Without it, dependencies are ignored.
	Lookup func(id string) (apps.App, bool)
	// ReadyTimeout is how long to wait for a dependency to become ready before giving up on its dependents.
	ReadyTimeout time.Duration
}

const (
	defaultReadyTimeout = 2 * time.Minute
	// exitWait bounds how long output is drained after a process exits, in case a grandchild holds the pipe open.
	exitWait = 2 * time.Second
)

var (
	// urlInOutput is the first local URL a dev server prints, such as Vite's "Local: http://localhost:5173/".
	urlInOutput = regexp.MustCompile(`https?://(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\]):(\d+)`)
	portVar     = regexp.MustCompile(`\$\{?PORT\}?`)
)

// running is one process the runner started.
type running struct {
	app     apps.App
	command *exec.Cmd
	ready   bool
	// ctx ends when the process exits, which stops waiting for its port.
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

// Runner starts apps and reports what happens to them as events.
type Runner struct {
	options Options

	mu          sync.Mutex
	subscribers []func(Event)
	running     map[string]*running
	states      map[string]State
	// changed is closed and replaced whenever a state changes, waking anything waiting on one.
	changed chan struct{}
	// inContainers are the started apps that run in a container, which outlives the process upkeep follows it with.
	inContainers map[string]apps.App
	// stoppingIDs are apps being stopped on purpose, so their exit isn't reported as a crash.
	stoppingIDs map[string]bool
	stopping    bool
	// launching counts launches in progress, which may still start apps.
	launching int
	// watchChoices turn watch mode on or off this session, over --watch and the app's own setting.
	watchChoices map[string]bool
	// modeChoices pick each app's mode this session, over the mode saved in its override.
	modeChoices map[string]string
	// announcedPorts are ports apps printed, kept across restarts so the list can show them while they start.
	announcedPorts map[string]int
	// scripts are apps' one-off scripts running now, by app and script name.
	scripts map[string]*runningScript
}

func New(options Options) *Runner {
	return &Runner{
		options:        options,
		running:        map[string]*running{},
		modeChoices:    map[string]string{},
		states:         map[string]State{},
		changed:        make(chan struct{}),
		inContainers:   map[string]apps.App{},
		stoppingIDs:    map[string]bool{},
		watchChoices:   map[string]bool{},
		announcedPorts: map[string]int{},
		scripts:        map[string]*runningScript{},
	}
}

// Subscribe calls handle with every event, from whichever goroutine the event happens on.
func (r *Runner) Subscribe(handle func(Event)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.subscribers = append(r.subscribers, handle)
}

func (r *Runner) emit(event Event) {
	r.mu.Lock()
	subscribers := r.subscribers
	r.mu.Unlock()
	for _, handle := range subscribers {
		handle(event)
	}
}

// State is the app's state, and false when upkeep hasn't started it this session.
func (r *Runner) State(id string) (State, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	return state, ok
}

// Busy reports whether anything upkeep started still runs or is being started.
func (r *Runner) Busy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.running) > 0 || r.launching > 0 || len(r.scripts) > 0
}

// Active reports whether the app is starting or ready.
func (r *Runner) Active(id string) bool {
	state, ok := r.State(id)
	return ok && state.Active()
}

// PortOf is the app's known port, or the one it last announced in its output, as Node dev servers do. 0 when unknown.
func (r *Runner) PortOf(app apps.App) int {
	if app.Port != 0 {
		return app.Port
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.announcedPorts[app.ID]
}

// Watches reports whether the app runs under its watch command, such as dotnet watch; only apps that have one can.
func (r *Runner) Watches(app apps.App) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return watches(app, r.watchChoices, r.options.Watch)
}

// WatchAll turns --watch on or off for the apps started from now on.
func (r *Runner) WatchAll(on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.options.Watch = on
}

// SetWatch turns watch mode on or off; it takes effect the next time the app starts.
func (r *Runner) SetWatch(app apps.App, on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.watchChoices[app.ID] = on
}

// ModeOf is the name of the mode the app starts in: the one chosen this session, else its saved one,
// else its first. It's empty when the app has no modes.
func (r *Runner) ModeOf(app apps.App) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return modeOf(app, r.modeChoices)
}

// SetMode picks the app's mode; it takes effect the next time the app starts.
func (r *Runner) SetMode(app apps.App, mode string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.modeChoices[app.ID] = mode
}

// setState records a state and wakes anything waiting for one. The caller holds mu.
func (r *Runner) setState(id string, state State) {
	r.states[id] = state
	r.wake()
}

func (r *Runner) clearState(id string) {
	delete(r.states, id)
	r.wake()
}

func (r *Runner) wake() {
	close(r.changed)
	r.changed = make(chan struct{})
}

// Start starts the apps and anything they depend on, each app once its dependencies are ready.
// It returns once every app has started or been blocked.
func (r *Runner) Start(list []apps.App) {
	r.mu.Lock()
	r.launching++
	r.mu.Unlock()
	r.launch(list)
}

// launch starts the apps. The caller counts it in launching first, under the lock, and launch counts it out when done.
func (r *Runner) launch(list []apps.App) {
	defer func() {
		r.mu.Lock()
		r.launching--
		r.mu.Unlock()
	}()
	all, problems := r.withDependencies(list)

	// Claimed up front so a second batch can't start an app still queued behind this batch's dependencies.
	var fresh []apps.App
	r.mu.Lock()
	for _, app := range all {
		if state, ok := r.states[app.ID]; ok && state.Active() {
			continue
		}
		r.setState(app.ID, State{Status: StatusStarting})
		fresh = append(fresh, app)
	}
	r.mu.Unlock()

	// Containers usually back the apps (databases, gateways), so apps without declared dependencies
	// still wait for this batch's containers to be up.
	free := func(app apps.App) bool { return problems[app.ID] == "" && len(r.dependenciesOf(app)) == 0 }
	var containers sync.WaitGroup
	var others sync.WaitGroup
	for _, app := range fresh {
		if app.Kind == apps.Compose && free(app) {
			containers.Go(func() { r.startOne(app) })
		}
	}
	for _, app := range fresh {
		if app.Kind == apps.Compose && free(app) {
			continue
		}
		others.Go(func() {
			if problem := problems[app.ID]; problem != "" {
				r.block(app, problem)
				return
			}
			if free(app) {
				containers.Wait()
			}
			for _, dependency := range r.dependenciesOf(app) {
				if err := r.whenReady(dependency); err != nil {
					r.block(app, err.Error())
					return
				}
			}
			r.startOne(app)
		})
	}
	containers.Wait()
	others.Wait()
}

func (r *Runner) block(app apps.App, reason string) {
	r.mu.Lock()
	r.setState(app.ID, State{Status: StatusBlocked, Reason: reason})
	r.mu.Unlock()
	r.emit(Blocked{App: app, Reason: reason})
}

// StopApp stops the app.
func (r *Runner) StopApp(app apps.App) {
	r.mu.Lock()
	r.stoppingIDs[app.ID] = true
	entry := r.running[app.ID]
	_, inContainer := r.inContainers[app.ID]
	delete(r.inContainers, app.ID)
	r.mu.Unlock()

	if entry != nil {
		entry.end()
	}
	if inContainer {
		stopContainer(app)
	}

	r.mu.Lock()
	delete(r.stoppingIDs, app.ID)
	r.setState(app.ID, State{Status: StatusStopped})
	r.mu.Unlock()
	r.emit(Stopped{App: app})
}

// Stop stops everything upkeep started, for quitting. Exits after this aren't reported.
func (r *Runner) Stop() {
	r.mu.Lock()
	if r.stopping {
		r.mu.Unlock()
		return
	}
	r.stopping = true
	var entries []*running
	for _, entry := range r.running {
		entries = append(entries, entry)
	}
	var contained []apps.App
	for _, app := range r.inContainers {
		contained = append(contained, app)
	}
	var scripts []*runningScript
	for _, entry := range r.scripts {
		scripts = append(scripts, entry)
	}
	r.mu.Unlock()

	var wg sync.WaitGroup
	for _, entry := range entries {
		wg.Go(entry.end)
	}
	for _, entry := range scripts {
		wg.Go(entry.kill)
	}
	wg.Wait()
	for _, app := range contained {
		wg.Go(func() { stopContainer(app) })
	}
	wg.Wait()
}

func (r *Runner) startOne(app apps.App) {
	if app.Port != 0 && ports.IsOpen(app.Port) {
		r.mu.Lock()
		r.clearState(app.ID)
		r.mu.Unlock()
		r.emit(AlreadyRunning{App: app})
		return
	}

	r.emit(Starting{App: app})

	if app.Kind == apps.Compose {
		out, err := proc.Command(app.Command, false, app.Cwd, app.EnvIn(r.ModeOf(app))...).CombinedOutput()
		if err != nil {
			for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
				r.emit(Output{App: app, Line: strings.TrimRight(line, "\r"), Stderr: true})
			}
			r.exited(app, exitCode(err))
			return
		}
		r.mu.Lock()
		r.inContainers[app.ID] = app
		r.mu.Unlock()
		logs := append(composeBase(app), "logs", "-f", "--no-log-prefix", "--tail", "20", app.Name)
		r.track(app, proc.Command(logs, false, app.Cwd))
		return
	}

	if app.Kind == apps.Docker {
		r.mu.Lock()
		r.inContainers[app.ID] = app
		r.mu.Unlock()
		mode := r.ModeOf(app)
		r.track(app, proc.Command([]string{app.ImageLine(mode)}, true, app.Cwd, app.EnvIn(mode)...))
		return
	}

	command := app.Command
	if r.Watches(app) {
		command = app.WatchCommand
	}
	env := append(slices.Clone(noBrowser), app.EnvIn(r.ModeOf(app))...)
	if !app.Kind.Shell() {
		r.track(app, proc.Command(command, false, app.Cwd, env...))
		return
	}
	if app.Port != 0 {
		env = append(env, "PORT="+strconv.Itoa(app.Port))
	}
	r.track(app, proc.Command([]string{withPort(command[0], app.Port)}, true, app.Cwd, env...))
}

// noBrowser stops dev servers opening the site themselves when they start: BROWSER for Vite and Create React App,
// the other for dotnet watch. It goes before the app's own env, which can set either back.
var noBrowser = []string{"BROWSER=none", "DOTNET_WATCH_SUPPRESS_LAUNCH_BROWSER=1"}

// withPort fills in $PORT and ${PORT} before the shell sees the line, because cmd.exe on Windows only expands %PORT%.
// PORT is set in the environment as well, for programs that read it themselves.
func withPort(line string, port int) string {
	if port == 0 {
		return line
	}
	return portVar.ReplaceAllLiteralString(line, strconv.Itoa(port))
}

func (r *Runner) track(app apps.App, command *exec.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	entry := &running{app: app, command: command, ctx: ctx, cancel: cancel, done: make(chan struct{})}
	stdout := &lineWriter{emit: func(line string) { r.onLine(entry, line, false) }}
	stderr := &lineWriter{emit: func(line string) { r.onLine(entry, line, true) }}
	command.Stdout, command.Stderr = stdout, stderr
	command.WaitDelay = exitWait
	// Dev tools such as esbuild --watch quit when stdin ends, so it stays open until the process exits.
	stdin, _ := command.StdinPipe()

	// Registered under the lock it starts in, so output printed straight away already counts as this run's,
	// and so it can't start after Stop has gathered what to kill.
	r.mu.Lock()
	if r.stopping {
		r.mu.Unlock()
		cancel()
		return
	}
	err := command.Start()
	if err == nil {
		r.running[app.ID] = entry
	}
	r.mu.Unlock()
	if err != nil {
		cancel()
		r.emit(Output{App: app, Line: err.Error(), Stderr: true})
		r.exited(app, -1)
		return
	}

	if app.Port != 0 {
		go func() {
			if ports.WaitFor(ctx, app.Port) {
				r.markReady(entry, fmt.Sprintf("http://localhost:%d", app.Port))
			}
		}()
	}

	go func() {
		err := command.Wait()
		if stdin != nil {
			stdin.Close()
		}
		stdout.flush()
		stderr.flush()
		cancel()

		code := exitCode(err)
		// Wait reports ErrWaitDelay when a grandchild kept the output open, but the process did exit.
		if command.ProcessState != nil {
			code = command.ProcessState.ExitCode()
		}
		r.mu.Lock()
		if r.running[app.ID] == entry {
			delete(r.running, app.ID)
		}
		r.mu.Unlock()
		r.exited(app, code)
		close(entry.done)
	}()
}

func (r *Runner) onLine(entry *running, line string, stderr bool) {
	r.emit(Output{App: entry.app, Line: line, Stderr: stderr})
	if entry.app.Port != 0 {
		return
	}
	// Dev servers colour their output, and Vite even colours the port apart from the rest of the URL.
	match := urlInOutput.FindStringSubmatch(ansi.Strip(line))
	if match == nil {
		return
	}
	// Only the first URL a run prints: later lines may name other services, such as an API it calls.
	r.mu.Lock()
	first := !entry.ready && !r.gone(entry)
	if first {
		r.announcedPorts[entry.app.ID], _ = strconv.Atoi(match[1])
	}
	r.mu.Unlock()
	if first {
		r.markReady(entry, "http://localhost:"+match[1])
	}
}

// gone reports whether the entry has been replaced or upkeep is quitting. The caller holds mu.
func (r *Runner) gone(entry *running) bool {
	return r.stopping || r.running[entry.app.ID] != entry
}

func (r *Runner) markReady(entry *running, url string) {
	r.mu.Lock()
	if entry.ready || r.gone(entry) {
		r.mu.Unlock()
		return
	}
	entry.ready = true
	r.setState(entry.app.ID, State{Status: StatusReady, URL: url})
	r.mu.Unlock()
	r.emit(Ready{App: entry.app, URL: url})
}

// exited records a crash or a clean exit. An exit caused by stopping the app or quitting isn't reported;
// that check and the state change share one lock, so a stop can't slip in between and be overwritten.
func (r *Runner) exited(app apps.App, code int) {
	r.mu.Lock()
	if r.stopping || r.stoppingIDs[app.ID] {
		r.mu.Unlock()
		return
	}
	r.setState(app.ID, State{Status: StatusExited, Code: code})
	r.mu.Unlock()
	r.emit(Exited{App: app, Code: code})
}

// kill stops the process tree and waits for its exit to be handled.
func (e *running) kill() {
	select {
	case <-e.done:
		return
	default:
	}
	_ = proc.KillTree(e.command.Process.Pid)
	<-e.done
}

// end stops the app the way its kind needs. A Dockerfile's container is stopped first, which ends the docker run
// following it: killing that would leave the container running on Windows, and elsewhere wait on one that ignores the signal.
// Before the container exists, while the image builds, there is only the process to kill.
func (e *running) end() {
	if e.app.Kind == apps.Docker {
		stopContainer(e.app)
	}
	e.kill()
}

// composeBase is the "compose -f <file>" part of a compose app's command: ["docker", "compose", "-f", <file>, "up", "-d", <service>],
// with a second -f when the file has an override.
func composeBase(app apps.App) []string {
	return app.ComposeBase()
}

// stopContainer stops the container the app runs in. Stopping one that is gone already does nothing.
func stopContainer(app apps.App) {
	if app.Kind == apps.Docker {
		_ = proc.Command([]string{"docker", "stop", app.Image.Name}, false, app.Cwd).Run()
		return
	}
	_ = proc.Command(append(composeBase(app), "stop", app.Name), false, app.Cwd).Run()
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return -1
}
