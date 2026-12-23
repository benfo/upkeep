package keeper

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/logs"
	"upkeep/internal/proc"
	"upkeep/internal/runner"
)

// ClientOptions configure a Client.
type ClientOptions struct {
	// Lookup finds the project's apps by id: the ones events are about, and the ones apps depend on.
	Lookup func(id string) (apps.App, bool)
	// Quiet asks for the services' state only, without their logs, as a command that prints and exits needs.
	Quiet bool
	// Env is the environment services are started in. Left nil, it is this process's, so that services
	// see what the terminal `up` was run in has set, as they would if `up` ran them itself.
	Env []string
}

const (
	dialWait = time.Second
	// greetWait bounds the wait for a keeper's welcome, which carries every log line it holds.
	greetWait = 10 * time.Second
	// startWait is how long a keeper gets to start listening.
	startWait = 10 * time.Second
	// respawnAfter is how long one keeper is given before another is started in case it never came up.
	respawnAfter = 2 * time.Second
	pollEvery    = 25 * time.Millisecond
)

// Client is a connection to the project's keeper. It is a runner.Service: starting and stopping go to the keeper,
// and questions about state are answered from the copy of it the keeper keeps up to date.
type Client struct {
	conn    net.Conn
	lookup  func(id string) (apps.App, bool)
	env     []string
	store   *logs.Store
	version string
	out     chan request
	// gone is closed when the connection ends.
	gone chan struct{}

	mu          sync.Mutex
	snapshot    runner.Snapshot
	subscribers []func(runner.Event)
	waiting     map[int]chan frame
	lastID      int
	// stopped is set when the keeper said it was ending on purpose.
	stopped bool
}

var _ runner.Service = (*Client)(nil)

// Dial connects to the project's keeper, or returns ErrNotRunning when there is none.
func Dial(root string, options ClientOptions) (*Client, error) {
	conn, err := net.DialTimeout("unix", placeOf(root).socket, dialWait)
	if err != nil {
		return nil, ErrNotRunning
	}
	encoder, decoder := json.NewEncoder(conn), json.NewDecoder(conn)
	var greeting frame
	_ = conn.SetDeadline(time.Now().Add(greetWait))
	if encoder.Encode(request{Op: opHello, Quiet: options.Quiet}) != nil || decoder.Decode(&greeting) != nil || greeting.Welcome == nil {
		// A keeper that was just ending hangs up without a welcome.
		conn.Close()
		return nil, ErrNotRunning
	}
	_ = conn.SetDeadline(time.Time{})

	c := &Client{
		conn:     conn,
		lookup:   options.Lookup,
		env:      options.Env,
		version:  greeting.Welcome.Version,
		snapshot: greeting.Welcome.Snap,
		out:      make(chan request, 256),
		gone:     make(chan struct{}),
		waiting:  map[int]chan frame{},
	}
	if !options.Quiet {
		c.store = logs.NewStoreFrom(greeting.Welcome.Logs)
		// Lines cleared here are cleared in the keeper too, or they would be back the next time a list opens.
		c.store.OnClear(func(ids []string, through time.Time) {
			c.tell(request{Op: opClear, IDs: ids, Through: through})
		})
	}
	if c.env == nil {
		c.env = os.Environ()
	}
	go c.read(decoder)
	go c.write(encoder)
	return c, nil
}

// Open connects to the project's keeper, starting one first when there is none.
func Open(root string, options ClientOptions) (*Client, error) {
	var spawned time.Time
	deadline := time.Now().Add(startWait)
	for {
		c, err := Dial(root, options)
		if err == nil {
			return c, nil
		}
		if time.Now().After(deadline) {
			return nil, errors.New("upkeep's background process didn't start; " + placeOf(root).log + " may say why")
		}
		if time.Since(spawned) > respawnAfter {
			if err := spawn(root); err != nil {
				return nil, err
			}
			spawned = time.Now()
		}
		time.Sleep(pollEvery)
	}
}

// keeperCommand is the command that runs a keeper for the project; tests put their own in its place.
var keeperCommand = func(root string) ([]string, error) {
	exe, err := os.Executable()
	return []string{exe, "keeper", root}, err
}

// spawn starts a keeper for the project that outlives this process and its terminal.
func spawn(root string) error {
	command, err := keeperCommand(root)
	if err != nil {
		return err
	}
	at := placeOf(root)
	if err := os.MkdirAll(dirOf(at), 0o700); err != nil {
		return err
	}
	// The keeper has no terminal to complain in, so what it says goes to a file. Without one it runs all the same.
	output, _ := os.Create(at.log)
	defer output.Close()
	return proc.StartDetached(command, root, output)
}

func (c *Client) write(encoder *json.Encoder) {
	for {
		select {
		case req := <-c.out:
			if encoder.Encode(req) != nil {
				c.conn.Close()
				return
			}
		case <-c.gone:
			return
		}
	}
}

// read takes what the keeper sends, in order: the state first, so that whoever hears of an event
// or gets an answer finds the state already saying the same.
func (c *Client) read(decoder *json.Decoder) {
	// Goodbye is the last thing a keeper sends. Waiting for it to hang up as well could be for ever:
	// Windows now and then never says that the other end of a socket closed.
	for !c.Stopped() {
		var f frame
		if decoder.Decode(&f) != nil {
			break
		}
		if f.Snap != nil {
			c.mu.Lock()
			c.snapshot = *f.Snap
			c.mu.Unlock()
		}
		if f.Event != nil {
			c.dispatch(f.Event)
		}
		if f.Bye {
			c.mu.Lock()
			c.stopped = true
			c.mu.Unlock()
		}
		if f.Re != 0 {
			c.mu.Lock()
			answer := c.waiting[f.Re]
			delete(c.waiting, f.Re)
			c.mu.Unlock()
			if answer != nil {
				answer <- f
			}
		}
	}
	c.conn.Close()
	close(c.gone)
}

func (c *Client) dispatch(e *event) {
	app, ok := apps.App{}, false
	if c.lookup != nil {
		app, ok = c.lookup(e.AppID)
	}
	if !ok {
		// An app this upkeep no longer finds, such as one removed from .upkeep.json while it ran.
		app = apps.App{ID: e.AppID, Name: apps.ShortName(e.AppID)}
	}
	decoded, ok := e.decode(app)
	if !ok {
		return
	}
	if c.store != nil {
		c.store.HandleAt(decoded, e.At)
	}
	c.mu.Lock()
	subscribers := c.subscribers
	c.mu.Unlock()
	for _, handle := range subscribers {
		handle(decoded)
	}
}

// tell sends a request that needs no answer, without waiting for the keeper.
func (c *Client) tell(req request) {
	select {
	case c.out <- req:
	case <-c.gone:
	}
}

// ask sends a request and waits until the keeper has done it. It reports false when the keeper went away first.
func (c *Client) ask(req request) (frame, bool) {
	answer := make(chan frame, 1)
	c.mu.Lock()
	c.lastID++
	req.ID = c.lastID
	c.waiting[req.ID] = answer
	c.mu.Unlock()

	c.tell(req)
	select {
	case f := <-answer:
		return f, true
	case <-c.gone:
	}
	// The answer and the hang-up can arrive together.
	select {
	case f := <-answer:
		return f, true
	default:
		return frame{}, false
	}
}

// Logs holds the services' output: what the keeper had when this client connected, and everything since.
// It is nil for a quiet client.
func (c *Client) Logs() *logs.Store { return c.store }

// Version is the keeper's version of upkeep.
func (c *Client) Version() string { return c.version }

// Gone is closed when the connection to the keeper ends.
func (c *Client) Gone() <-chan struct{} { return c.gone }

// Stopped reports whether the keeper ended on purpose, having stopped its services, rather than died.
func (c *Client) Stopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

// Close hangs up. The keeper and its services carry on.
func (c *Client) Close() { c.conn.Close() }

// Snapshot is the keeper's state as last heard.
func (c *Client) Snapshot() runner.Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshot
}

// Subscribe calls handle with every event from now on, from the goroutine that reads them.
func (c *Client) Subscribe(handle func(runner.Event)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subscribers = append(slices.Clone(c.subscribers), handle)
}

func (c *Client) State(id string) (runner.State, bool) { return c.Snapshot().State(id) }

func (c *Client) Active(id string) bool {
	state, ok := c.State(id)
	return ok && state.Active()
}

func (c *Client) Busy() bool                 { return c.Snapshot().Busy }
func (c *Client) PortOf(app apps.App) int    { return c.Snapshot().PortOf(app) }
func (c *Client) Watches(app apps.App) bool  { return c.Snapshot().Watches(app) }
func (c *Client) ModeOf(app apps.App) string { return c.Snapshot().ModeOf(app) }

func (c *Client) ScriptRunning(appID, name string) bool {
	return c.Snapshot().Scripts[runner.ScriptKey(appID, name)]
}

// SetWatch turns watch mode on or off. It shows here at once, before the keeper has heard.
func (c *Client) SetWatch(app apps.App, on bool) {
	c.change(func(s *runner.Snapshot) { s.Watch = with(s.Watch, app.ID, on) })
	c.tell(request{Op: opWatch, App: &app, On: on})
}

// SetMode picks the app's mode. It shows here at once, before the keeper has heard.
func (c *Client) SetMode(app apps.App, mode string) {
	c.change(func(s *runner.Snapshot) { s.Modes = with(s.Modes, app.ID, mode) })
	c.tell(request{Op: opMode, App: &app, Name: mode})
}

// WatchAll turns --watch on or off for the apps started from now on.
func (c *Client) WatchAll(on bool) {
	c.change(func(s *runner.Snapshot) { s.WatchAll = on })
	c.tell(request{Op: opWatchAll, On: on})
}

func (c *Client) change(apply func(*runner.Snapshot)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	apply(&c.snapshot)
}

// with is the map with one more entry, copied because a snapshot handed out earlier may still be read.
func with[V any](entries map[string]V, key string, value V) map[string]V {
	changed := map[string]V{key: value}
	for k, v := range entries {
		if k != key {
			changed[k] = v
		}
	}
	return changed
}

// Start starts the apps and what they depend on, and returns once each has started or been blocked.
func (c *Client) Start(list []apps.App) {
	c.ask(request{Op: opStart, Apps: list, Known: c.related(list), Env: c.env})
}

// related are the apps the given ones may depend on, in any mode, which the keeper needs to know to start them.
func (c *Client) related(list []apps.App) []apps.App {
	if c.lookup == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, app := range list {
		seen[app.ID] = true
	}
	var found []apps.App
	var visit func(app apps.App)
	visit = func(app apps.App) {
		ids := append(slices.Clone(app.DependsOn), app.Brings...)
		for _, mode := range app.Modes {
			ids = append(ids, mode.DependsOn...)
		}
		for _, id := range ids {
			if dependency, ok := c.lookup(id); ok && !seen[id] {
				seen[id] = true
				found = append(found, dependency)
				visit(dependency)
			}
		}
	}
	for _, app := range list {
		visit(app)
	}
	return found
}

func (c *Client) StopApp(app apps.App) { c.ask(request{Op: opStopApp, App: &app}) }

// Stop stops everything the keeper runs and ends it.
func (c *Client) Stop() { c.ask(request{Op: opQuit}) }

func (c *Client) RunScript(app apps.App, name string) error {
	answer, ok := c.ask(request{Op: opRunScript, App: &app, Name: name, Env: c.env})
	switch {
	case !ok:
		return errors.New("upkeep's background process has gone")
	case answer.Err != "":
		return errors.New(answer.Err)
	}
	return nil
}

func (c *Client) StopScript(appID, name string) {
	c.ask(request{Op: opStopScript, AppID: appID, Name: name})
}
