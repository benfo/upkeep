package keeper

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/fixtures"
	"upkeep/internal/logs"
	"upkeep/internal/proc"
	"upkeep/internal/runner"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}

// keeperFor runs a keeper for a made-up project in this process, as `up keeper` would in its own.
type keeperFor struct {
	t      *testing.T
	root   string
	server *server
	ended  chan struct{}
}

// stateDir points the keepers' files at a folder of the test's own. Its path is kept short: a socket's path
// has little more than 100 characters to fit in, which t.TempDir's, holding the test's name, can use up.
func stateDir(t *testing.T) {
	t.Helper()
	dir, err := os.MkdirTemp("", "upkeep")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv(DirVariable, dir)
}

func startKeeper(t *testing.T, idleFor time.Duration) *keeperFor {
	t.Helper()
	stateDir(t)
	k := &keeperFor{t: t, root: t.TempDir(), ended: make(chan struct{})}
	s, err := listen(k.root, Options{Version: "test", IdleFor: idleFor})
	if err != nil || s == nil {
		t.Fatalf("keeper didn't start: %v", err)
	}
	k.server = s
	go func() {
		s.serve()
		close(k.ended)
	}()
	// Whatever a test leaves running is stopped with the keeper.
	t.Cleanup(func() {
		s.end(nil, 0)
		<-k.ended
	})
	return k
}

func (k *keeperFor) dial(known ...apps.App) *Client {
	k.t.Helper()
	lookup := func(id string) (apps.App, bool) {
		for _, app := range known {
			if app.ID == id {
				return app, true
			}
		}
		return apps.App{}, false
	}
	c, err := Dial(k.root, ClientOptions{Lookup: lookup})
	if err != nil {
		k.t.Fatalf("couldn't reach the keeper: %v", err)
	}
	k.t.Cleanup(c.Close)
	return c
}

func (k *keeperFor) waitEnded(why string) {
	k.t.Helper()
	select {
	case <-k.ended:
	case <-time.After(10 * time.Second):
		k.t.Fatalf("keeper still runs: %s", why)
	}
}

func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if check() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

// lastTick is the highest number the tick helper has printed into the app's log, -1 before the first.
func lastTick(store *logs.Store, id string) int {
	last := -1
	for _, line := range store.All(map[string]bool{id: true}, logs.Info) {
		if number, ok := strings.CutPrefix(line.Text, "tick "); ok {
			last, _ = strconv.Atoi(number)
		}
	}
	return last
}

func countLines(store *logs.Store, id, text string) int {
	count := 0
	for _, line := range store.All(map[string]bool{id: true}, logs.Info) {
		if line.Text == text {
			count++
		}
	}
	return count
}

func TestServicesOutliveTheListAndAreThereWithTheirLogsWhenItReopens(t *testing.T) {
	// Idle for less than the time no list is open, so only the running service keeps the keeper.
	k := startKeeper(t, 100*time.Millisecond)
	ticker := fixtures.Program("node:ticker", "tick")

	first := k.dial(ticker)
	first.Start([]apps.App{ticker})
	if !first.Active(ticker.ID) {
		t.Fatal("the service isn't running after starting it")
	}
	eventually(t, "the first list sees output", func() bool { return lastTick(first.Logs(), ticker.ID) >= 0 })
	first.Close()
	<-first.Gone()
	seen := lastTick(first.Logs(), ticker.ID)

	time.Sleep(400 * time.Millisecond)
	second := k.dial(ticker)
	if !second.Active(ticker.ID) {
		t.Fatal("the service isn't running when the list reopens")
	}
	if got := lastTick(second.Logs(), ticker.ID); got <= seen+5 {
		t.Fatalf("lines written while no list was open are missing: the first list saw up to tick %d, the second has up to %d", seen, got)
	}
	if got := countLines(second.Logs(), ticker.ID, "tick 0"); got != 1 {
		t.Fatalf("the reopened list has the first line %d times", got)
	}
	before := lastTick(second.Logs(), ticker.ID)
	eventually(t, "the reopened list follows new output", func() bool { return lastTick(second.Logs(), ticker.ID) > before })

	pid := second.Snapshot().PIDs[ticker.ID]
	second.Stop()
	k.waitEnded("it was told to stop everything")
	if !second.Stopped() {
		t.Fatal("the keeper didn't say it ended on purpose")
	}
	eventually(t, "the service's process ends", func() bool { _, running := proc.Identity(pid); return !running })
	if _, err := Dial(k.root, ClientOptions{}); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("after stopping, dialling gave %v", err)
	}
	if left := Leftovers(k.root); len(left) != 0 {
		t.Fatalf("a keeper that stopped everything left %v", left)
	}
}

func TestAClientEndsOnGoodbyeWithoutWaitingForTheHangUp(t *testing.T) {
	stateDir(t)
	root := t.TempDir()
	at := placeOf(root)
	if err := os.MkdirAll(dirOf(at), 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", at.socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		encoder := json.NewEncoder(conn)
		_ = encoder.Encode(frame{Welcome: &welcome{}})
		_ = encoder.Encode(frame{Bye: true})
		<-finished
	}()

	c, err := Dial(root, ClientOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	select {
	case <-c.Gone():
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting for the keeper to hang up")
	}
	if !c.Stopped() {
		t.Fatal("a goodbye was taken for a keeper that died")
	}
}

func TestTwoListsShareOneCopyOfAService(t *testing.T) {
	k := startKeeper(t, time.Minute)
	ticker := fixtures.Program("node:ticker", "tick")
	first, second := k.dial(ticker), k.dial(ticker)

	var both sync.WaitGroup
	both.Go(func() { first.Start([]apps.App{ticker}) })
	both.Go(func() { second.Start([]apps.App{ticker}) })
	both.Wait()

	for name, list := range map[string]*Client{"first": first, "second": second} {
		eventually(t, "the "+name+" list shows the service running", func() bool { return list.Active(ticker.ID) })
		eventually(t, "the "+name+" list has its output", func() bool { return lastTick(list.Logs(), ticker.ID) >= 0 })
		if got := countLines(list.Logs(), ticker.ID, "starting "+ticker.ID); got != 1 {
			t.Fatalf("the %s list saw the service start %d times", name, got)
		}
	}

	// Stopping it in one list shows in the other.
	first.StopApp(ticker)
	eventually(t, "the second list sees it stopped", func() bool {
		state, _ := second.State(ticker.ID)
		return state.Status == runner.StatusStopped
	})
}

func TestTheKeeperEndsOnceNoListIsOpenAndNothingRuns(t *testing.T) {
	k := startKeeper(t, 100*time.Millisecond)
	once := fixtures.Program("node:once", "print", "done")
	c := k.dial(once)
	c.Start([]apps.App{once})
	eventually(t, "the service finishes", func() bool {
		state, _ := c.State(once.ID)
		return state.Status == runner.StatusExited
	})

	time.Sleep(300 * time.Millisecond)
	select {
	case <-k.ended:
		t.Fatal("the keeper ended while a list was open")
	default:
	}
	c.Close()
	k.waitEnded("no list is open and its only service finished")
}

func TestTheKeeperStaysForACrashNobodyHasSeen(t *testing.T) {
	k := startKeeper(t, 100*time.Millisecond)
	crasher := fixtures.Program("node:crasher", "exit", "3")
	c := k.dial(crasher)
	c.Start([]apps.App{crasher})
	eventually(t, "the service crashes", func() bool {
		state, _ := c.State(crasher.ID)
		return state.Failed()
	})
	c.Close()

	time.Sleep(400 * time.Millisecond)
	again := k.dial(crasher)
	if state, _ := again.State(crasher.ID); !state.Failed() || state.Code != 3 {
		t.Fatalf("the crash is gone when the list reopens: %+v", state)
	}
	if got := countLines(again.Logs(), crasher.ID, "exited with code 3"); got != 1 {
		t.Fatalf("the crash is in the log %d times", got)
	}
}

func TestLinesClearedInTheListStayClearedWhenItReopens(t *testing.T) {
	k := startKeeper(t, time.Minute)
	once := fixtures.Program("node:once", "print", "first", "second")
	c := k.dial(once)
	c.Start([]apps.App{once})
	// Its last line is that it exited; waiting for it means nothing more arrives after the clearing.
	eventually(t, "the output arrives", func() bool {
		return countLines(c.Logs(), once.ID, "second") == 1 && countLines(c.Logs(), once.ID, "exited with code 0") == 1
	})

	c.Logs().Clear(map[string]bool{once.ID: true})
	// A request the keeper answers, sent after the clearing, says the clearing has been done.
	c.ask(request{Op: "wait"})

	again := k.dial(once)
	if lines := again.Logs().All(map[string]bool{once.ID: true}, logs.Info); len(lines) != 0 {
		t.Fatalf("cleared lines came back: %v", lines)
	}
}

func TestDependenciesAreStartedByTheKeeper(t *testing.T) {
	k := startKeeper(t, time.Minute)
	port := fixtures.FreePort()
	database := fixtures.Program("node:database", "listen", strconv.Itoa(port))
	database.Port = port
	web := fixtures.Program("node:web", "tick")
	web.DependsOn = []string{database.ID}

	c := k.dial(web, database)
	c.Start([]apps.App{web})
	if state, _ := c.State(database.ID); !state.Ready() {
		t.Fatalf("the dependency isn't ready once its dependent has started: %+v", state)
	}
	if !c.Active(web.ID) {
		t.Fatal("the dependent didn't start")
	}
}

func TestServicesRunInTheEnvironmentOfTheTerminalThatStartedThem(t *testing.T) {
	k := startKeeper(t, time.Minute)
	shown := fixtures.Program("node:shown", "env", "UPKEEP_TEST_WHERE")
	// Its own setting wins over the terminal's.
	own := fixtures.Program("node:own", "env", "UPKEEP_TEST_WHERE")
	own.Env = []string{"UPKEEP_TEST_WHERE=the app's settings"}

	c, err := Dial(k.root, ClientOptions{Env: append(os.Environ(), "UPKEEP_TEST_WHERE=the second terminal")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	c.Start([]apps.App{shown, own})
	eventually(t, "the service sees the terminal's environment", func() bool {
		return countLines(c.Logs(), shown.ID, "the second terminal") == 1
	})
	eventually(t, "the app's own setting wins", func() bool {
		return countLines(c.Logs(), own.ID, "the app's settings") == 1
	})
}

func TestChoicesMadeInOneListShowInTheNext(t *testing.T) {
	k := startKeeper(t, time.Minute)
	api := fixtures.App("dotnet:Api", apps.Dotnet, "Api/Api.csproj")
	api.WatchCommand = []string{"dotnet", "watch"}
	api.Modes = []apps.Mode{{Name: "local"}, {Name: "hosted"}}

	c := k.dial(api)
	c.SetWatch(api, true)
	c.SetMode(api, "hosted")
	if !c.Watches(api) || c.ModeOf(api) != "hosted" {
		t.Fatal("the choices don't show in the list that made them")
	}
	c.ask(request{Op: "wait"})

	again := k.dial(api)
	if !again.Watches(api) || again.ModeOf(api) != "hosted" {
		t.Fatalf("the next list has watch %v and mode %q", again.Watches(api), again.ModeOf(api))
	}
}

func TestServicesLeftByAKeeperThatDiedAreFoundAndStopped(t *testing.T) {
	k := startKeeper(t, time.Minute)
	ticker := fixtures.Program("node:ticker", "tick")
	c := k.dial(ticker)
	c.Start([]apps.App{ticker})
	pid := c.Snapshot().PIDs[ticker.ID]
	if pid == 0 {
		t.Fatal("the keeper doesn't say which process the service runs as")
	}
	eventually(t, "the keeper writes down what it runs", func() bool {
		state, ok := readState(k.server.place)
		return ok && len(state.Services) == 1
	})

	// The keeper dies: nobody listens any more, and nothing stops the service.
	k.server.listener.Close()
	if _, err := Dial(k.root, ClientOptions{}); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("dialling a dead keeper gave %v", err)
	}

	left := Leftovers(k.root)
	if len(left) != 1 || left[0].ID != ticker.ID || left[0].PID != pid {
		t.Fatalf("got leftovers %v, want %s as pid %d", left, ticker.ID, pid)
	}
	if failed := StopLeftovers(k.root, left); len(failed) != 0 {
		t.Fatalf("couldn't stop %v", failed)
	}
	eventually(t, "the leftover service ends", func() bool { _, running := proc.Identity(pid); return !running })
	if left := Leftovers(k.root); len(left) != 0 {
		t.Fatalf("stopped services are still listed: %v", left)
	}
}

func TestALeftoverThatEndedOnItsOwnCountsAsStopped(t *testing.T) {
	stateDir(t)
	root := t.TempDir()
	// A service already gone by the time it's stopped, as one that died when it next printed after its keeper went.
	gone := Leftover{ID: "node:web", PID: 1 << 30}
	if failed := StopLeftovers(root, []Leftover{gone}); len(failed) != 0 {
		t.Fatalf("a service that is no longer running is reported as not stopped: %v", failed)
	}
}

func TestAPidReusedByAnotherProcessIsNotALeftover(t *testing.T) {
	stateDir(t)
	root := t.TempDir()
	at := placeOf(root)
	// This test's own process, written down as if it had started at another time.
	state, _ := json.Marshal(savedState{PID: 1, Services: []savedService{{ID: "node:web", PID: os.Getpid(), Identity: "another time"}}})
	if err := os.WriteFile(at.state, state, 0o600); err != nil {
		t.Fatal(err)
	}
	if left := Leftovers(root); len(left) != 0 {
		t.Fatalf("a process that only shares the pid is listed: %v", left)
	}
	if _, err := os.Stat(at.state); !os.IsNotExist(err) {
		t.Fatal("the state file with nothing left in it wasn't removed")
	}
}

func TestEveryEventReachesAClientAsItWasSent(t *testing.T) {
	app := fixtures.App("node:web", apps.Node, "web/package.json")
	events := []runner.Event{
		runner.Starting{App: app},
		runner.Output{App: app, Line: "listening", Stderr: true},
		runner.Ready{App: app, URL: "http://localhost:5173"},
		runner.AlreadyRunning{App: app},
		runner.Exited{App: app, Code: 3},
		runner.Stopped{App: app},
		runner.Blocked{App: app, Reason: "database wasn't ready"},
		runner.ScriptStarted{App: app, Script: "build", Command: []string{"npm", "run", "build"}},
		runner.ScriptFinished{App: app, Script: "build", Code: 1, Took: 3 * time.Second, Stopped: true},
	}
	if len(events) != len(eventTypes) {
		t.Fatalf("%d kinds of event are sent, %d are tried here", len(eventTypes), len(events))
	}
	for _, sent := range events {
		// Through JSON, as on the way to a client.
		encoded, _ := json.Marshal(encodeEvent(sent, time.Now()))
		var arrived event
		if err := json.Unmarshal(encoded, &arrived); err != nil {
			t.Fatal(err)
		}
		got, ok := arrived.decode(app)
		if !ok || !reflect.DeepEqual(got, sent) {
			t.Errorf("sent %#v, got %#v", sent, got)
		}
	}
}
