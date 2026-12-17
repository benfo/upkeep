package keeper

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/logs"
	"upkeep/internal/proc"
	"upkeep/internal/runner"
)

// Options configure Serve.
type Options struct {
	// Version is upkeep's, so a client from another release can tell.
	Version string
	// IdleFor is how long the keeper waits for a list to open when it has nothing to keep. 0 means defaultIdleFor.
	IdleFor time.Duration
}

const (
	defaultIdleFor = 5 * time.Second
	// lookEvery is how often the keeper looks for changes that came with no event, and at whether it's still needed.
	lookEvery = 250 * time.Millisecond
	// backlog is how many frames a client may fall behind before it's dropped, so a stuck one can't hold up the services.
	backlog = 1 << 14
	// flushWait bounds how long the last frames are given to reach clients when the keeper ends.
	flushWait = 2 * time.Second
)

// server is a keeper: the runner, the logs, and the clients watching them.
type server struct {
	version string
	place   place
	runner  *runner.Runner
	store   *logs.Store
	idleFor time.Duration

	listener net.Listener
	ending   sync.Once
	done     chan struct{}
	writers  sync.WaitGroup

	// mu orders everything clients are sent, so each sees events and state in the order they happened.
	mu      sync.Mutex
	clients map[*client]bool
	closed  bool
	// lastSnap and lastState are the state as last sent and last saved, to send and save only changes.
	lastSnap, lastState []byte
	identities          map[int]string

	knownMu sync.RWMutex
	// known are the apps clients have named, which is where the runner finds dependencies.
	known map[string]apps.App
}

// client is one connection: a service list, or a command.
type client struct {
	conn net.Conn
	out  chan frame
	// greeted, quiet and gone are guarded by the server's mu. gone means out is closed.
	greeted, quiet, gone bool
}

// Serve keeps the project's services until it's told to quit, or until no list is open and nothing is left
// to keep: nothing running, and no crash someone has yet to see. It returns at once when a keeper already serves the project.
func Serve(root string, options Options) error {
	s, err := listen(root, options)
	if s == nil {
		return err
	}
	s.serve()
	return nil
}

// listen makes the project's keeper and starts it listening. It returns nil when another keeper already serves the project.
func listen(root string, options Options) (*server, error) {
	at := placeOf(root)
	if err := os.MkdirAll(dirOf(at), 0o700); err != nil {
		return nil, err
	}
	if conn, err := net.Dial("unix", at.socket); err == nil {
		conn.Close()
		return nil, nil
	}
	// A keeper that died leaves its socket behind.
	_ = os.Remove(at.socket)
	listener, err := net.Listen("unix", at.socket)
	if err != nil {
		return nil, err
	}

	s := &server{
		version:    options.Version,
		place:      at,
		store:      logs.NewStore(),
		idleFor:    options.IdleFor,
		listener:   listener,
		done:       make(chan struct{}),
		clients:    map[*client]bool{},
		identities: map[int]string{},
		known:      map[string]apps.App{},
	}
	if s.idleFor == 0 {
		s.idleFor = defaultIdleFor
	}
	s.runner = runner.New(runner.Options{Lookup: s.find})
	s.runner.Subscribe(s.onEvent)
	return s, nil
}

// serve runs the keeper until it ends.
func (s *server) serve() {
	go s.accept()
	go s.look()
	go s.onSignals()
	<-s.done

	flushed := make(chan struct{})
	go func() {
		s.writers.Wait()
		close(flushed)
	}()
	select {
	case <-flushed:
	case <-time.After(flushWait):
	}
	s.forgetState()
}

func (s *server) find(id string) (apps.App, bool) {
	s.knownMu.RLock()
	defer s.knownMu.RUnlock()
	app, ok := s.known[id]
	return app, ok
}

func (s *server) learn(list []apps.App) {
	s.knownMu.Lock()
	defer s.knownMu.Unlock()
	for _, app := range list {
		s.known[app.ID] = app
	}
}

func (s *server) accept() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		c := &client{conn: conn, out: make(chan frame, backlog)}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			conn.Close()
			continue
		}
		s.clients[c] = true
		s.writers.Add(1)
		s.mu.Unlock()
		go s.write(c)
		go s.read(c)
	}
}

// write sends the client its frames in order, and hangs up once there are no more to come.
func (s *server) write(c *client) {
	defer s.writers.Done()
	defer c.conn.Close()
	encoder := json.NewEncoder(c.conn)
	for f := range c.out {
		if encoder.Encode(f) != nil {
			// The reader drops the client; until then its frames are thrown away.
			for range c.out {
			}
			return
		}
	}
}

func (s *server) read(c *client) {
	decoder := json.NewDecoder(c.conn)
	for {
		var req request
		if decoder.Decode(&req) != nil {
			break
		}
		s.handle(c, req)
	}
	s.mu.Lock()
	s.drop(c)
	s.mu.Unlock()
}

// send queues a frame for the client. The caller holds mu.
func (s *server) send(c *client, f frame) {
	if c.gone {
		return
	}
	select {
	case c.out <- f:
	default:
		s.drop(c)
	}
}

// drop forgets the client and lets its writer finish. The caller holds mu.
func (s *server) drop(c *client) {
	if c.gone {
		return
	}
	c.gone = true
	delete(s.clients, c)
	close(c.out)
}

// handle does what the client asks. Changes of setting are made before the next request is read, so that
// a restart asked for right after one starts in the new setting; anything that takes time runs beside the reading.
func (s *server) handle(c *client, req request) {
	switch req.Op {
	case opHello:
		s.mu.Lock()
		c.greeted, c.quiet = true, req.Quiet
		greeting := &welcome{Version: s.version, Snap: s.runner.Snapshot()}
		if !c.quiet {
			greeting.Logs = s.store.Copy()
		}
		s.send(c, frame{Welcome: greeting})
		s.mu.Unlock()
	case opWatch:
		s.runner.SetWatch(*req.App, req.On)
		s.push()
	case opMode:
		s.runner.SetMode(*req.App, req.Name)
		s.push()
	case opWatchAll:
		s.runner.WatchAll(req.On)
		s.push()
	case opClear:
		ids := map[string]bool{}
		for _, id := range req.IDs {
			ids[id] = true
		}
		s.store.ClearUntil(ids, req.Through)
	case opQuit:
		go s.end(c, req.ID)
	default:
		go func() {
			err := s.run(req)
			// The state goes out before the answer, so whoever asked sees what their request did.
			s.push()
			answer := frame{Re: req.ID}
			if err != nil {
				answer.Err = err.Error()
			}
			s.mu.Lock()
			s.send(c, answer)
			s.mu.Unlock()
		}()
	}
}

func (s *server) run(req request) error {
	switch req.Op {
	case opStart:
		list := inEnvironment(req.Apps, req.Env)
		s.learn(inEnvironment(req.Known, req.Env))
		s.learn(list)
		s.runner.Start(list)
	case opStopApp:
		s.runner.StopApp(*req.App)
	case opRunScript:
		return s.runner.RunScript(inEnvironment([]apps.App{*req.App}, req.Env)[0], req.Name)
	case opStopScript:
		s.runner.StopScript(req.AppID, req.Name)
	default:
		return errors.New("this upkeep in the background doesn't know how to " + req.Op)
	}
	return nil
}

// inEnvironment gives the apps the environment of the terminal they were started from, under their own settings.
// The keeper's own is that of whichever terminal happened to start it, perhaps days ago and for another purpose.
func inEnvironment(list []apps.App, environment []string) []apps.App {
	placed := make([]apps.App, len(list))
	for i, app := range list {
		app.Env = append(slices.Clone(environment), app.Env...)
		placed[i] = app
	}
	return placed
}

// onEvent keeps the line and passes the event on, with the state as it is after it.
func (s *server) onEvent(e runner.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := time.Now()
	s.store.HandleAt(e, at)

	news := frame{Event: encodeEvent(e, at)}
	state := frame{}
	if _, isOutput := e.(runner.Output); !isOutput {
		snapshot, _ := s.snapshot()
		news.Snap, state.Snap = &snapshot, &snapshot
	}
	for c := range s.clients {
		switch {
		case !c.greeted:
		case !c.quiet:
			s.send(c, news)
		case state.Snap != nil:
			s.send(c, state)
		}
	}
}

// push sends every client the state as it is now.
func (s *server) push() {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, _ := s.snapshot()
	s.broadcast(frame{Snap: &snapshot})
}

// broadcast sends the frame to every client that has said hello. The caller holds mu.
func (s *server) broadcast(f frame) {
	for c := range s.clients {
		if c.greeted {
			s.send(c, f)
		}
	}
}

// snapshot takes the runner's state, saves what a later upkeep needs to find the services should this keeper die,
// and reports whether the state changed since it was last taken. The caller holds mu.
func (s *server) snapshot() (runner.Snapshot, bool) {
	snapshot := s.runner.Snapshot()
	encoded, _ := json.Marshal(snapshot)
	changed := !bytes.Equal(encoded, s.lastSnap)
	s.lastSnap = encoded
	if changed {
		s.saveState(snapshot)
	}
	return snapshot, changed
}

// look sends on the changes that came with no event, such as an app queued behind its dependencies,
// and ends the keeper once nobody is connected and nothing is left to keep.
func (s *server) look() {
	ticker := time.NewTicker(lookEvery)
	defer ticker.Stop()
	needed := time.Now()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
		}
		s.mu.Lock()
		snapshot, changed := s.snapshot()
		if changed {
			s.broadcast(frame{Snap: &snapshot})
		}
		if len(s.clients) > 0 || worthKeeping(snapshot) {
			needed = time.Now()
		}
		// Closed under the same lock that counted the clients, so none can connect in between.
		idle := time.Since(needed) >= s.idleFor
		if idle {
			s.closed = true
		}
		s.mu.Unlock()
		if idle {
			s.end(nil, 0)
			return
		}
	}
}

// worthKeeping reports whether the state holds anything to come back to: something running, or a crash to be seen.
func worthKeeping(snapshot runner.Snapshot) bool {
	if snapshot.Busy {
		return true
	}
	for _, state := range snapshot.States {
		if state.Active() || state.Failed() {
			return true
		}
	}
	return false
}

// onSignals stops everything when the keeper is told to end, as at logoff or shutdown.
func (s *server) onSignals() {
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	for {
		select {
		case <-s.done:
			return
		case received := <-signals:
			// On Windows the services share the keeper's hidden console, and one of them sending Ctrl+C to its
			// own children sends it to the keeper too.
			if received == os.Interrupt && runtime.GOOS == "windows" {
				continue
			}
			s.end(nil, 0)
			return
		}
	}
}

// end stops everything the keeper runs and ends it, answering the client that asked, if one did.
func (s *server) end(from *client, id int) {
	s.ending.Do(func() {
		// First, so that an upkeep started from now on finds no keeper and starts its own.
		s.listener.Close()
		s.runner.Stop()

		s.mu.Lock()
		s.closed = true
		for c := range s.clients {
			if c == from {
				s.send(c, frame{Re: id})
			}
			s.send(c, frame{Bye: true})
			s.drop(c)
		}
		s.mu.Unlock()
		close(s.done)
	})
}

// savedState is what a keeper leaves on disk about what it runs.
type savedState struct {
	// PID is the keeper's own.
	PID      int
	Services []savedService
}

// savedService is one service's process. Identity tells it from a later process given the same pid.
type savedService struct {
	ID       string
	PID      int
	Identity string
}

// saveState writes down which processes the services run as. The caller holds mu.
func (s *server) saveState(snapshot runner.Snapshot) {
	state := savedState{PID: os.Getpid()}
	identities := map[int]string{}
	for id, pid := range snapshot.PIDs {
		identity, known := s.identities[pid]
		if !known {
			identity, _ = proc.Identity(pid)
		}
		identities[pid] = identity
		if identity != "" {
			state.Services = append(state.Services, savedService{ID: id, PID: pid, Identity: identity})
		}
	}
	s.identities = identities
	sortServices(state.Services)

	encoded, _ := json.Marshal(state)
	if bytes.Equal(encoded, s.lastState) {
		return
	}
	// Written beside the file and moved over it, so a reader never finds half of it.
	temporary := s.place.state + ".new"
	if os.WriteFile(temporary, encoded, 0o600) == nil && os.Rename(temporary, s.place.state) == nil {
		s.lastState = encoded
	}
}

// forgetState removes the state file, unless a keeper started since has made it its own.
func (s *server) forgetState() {
	if state, ok := readState(s.place); ok && state.PID == os.Getpid() {
		_ = os.Remove(s.place.state)
	}
}
