package runner

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"devx/internal/apps"
	"devx/internal/fixtures"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}

// recorder keeps every event and lets a test wait for one of a type.
type recorder struct{ events chan Event }

func record(r *Runner) *recorder {
	rec := &recorder{events: make(chan Event, 1000)}
	r.Subscribe(func(e Event) { rec.events <- e })
	return rec
}

func next[T Event](t *testing.T, rec *recorder) T {
	t.Helper()
	timeout := time.After(10 * time.Second)
	for {
		select {
		case e := <-rec.events:
			if typed, ok := e.(T); ok {
				return typed
			}
		case <-timeout:
			var zero T
			t.Fatalf("no %T event", zero)
			return zero
		}
	}
}

// drain returns the events so far, as "Type id" strings.
func (rec *recorder) drain() []string {
	var names []string
	for {
		select {
		case e := <-rec.events:
			names = append(names, fmt.Sprintf("%T %s", e, e.Subject().ID)[len("runner."):])
		default:
			return names
		}
	}
}

func lookup(list ...apps.App) func(string) (apps.App, bool) {
	return func(id string) (apps.App, bool) {
		for _, a := range list {
			if a.ID == id {
				return a, true
			}
		}
		return apps.App{}, false
	}
}

func assertState(t *testing.T, r *Runner, id string, want State) {
	t.Helper()
	if got, ok := r.State(id); !ok || got != want {
		t.Fatalf("state of %s: got %+v (%v), want %+v", id, got, ok, want)
	}
}

func TestRecordsACrashAsExitedWithItsCode(t *testing.T) {
	r := New(Options{})
	rec := record(r)
	crash := fixtures.Script("crash", "exit", "3")

	r.Start([]apps.App{crash})
	next[Exited](t, rec)

	assertState(t, r, crash.ID, State{Status: StatusExited, Code: 3})
}

func TestRecordsADeliberateStopAsStoppedNotAsACrash(t *testing.T) {
	r := New(Options{})
	rec := record(r)
	server := fixtures.Script("server", "sleep")

	r.Start([]apps.App{server})
	assertState(t, r, server.ID, State{Status: StatusStarting})
	r.StopApp(server)

	assertState(t, r, server.ID, State{Status: StatusStopped})
	if slices.Contains(rec.drain(), "Exited server") {
		t.Fatal("a deliberate stop was reported as a crash")
	}
}

func TestStartsADependencyFirstAndTheDependentOnceItsReady(t *testing.T) {
	port := fixtures.FreePort()
	dependency := fixtures.Script("dep", "listen", strconv.Itoa(port))
	dependency.Port = port
	dependent := fixtures.Script("app", "sleep")
	dependent.DependsOn = []string{"dep"}
	r := New(Options{Lookup: lookup(dependency, dependent)})
	rec := record(r)
	defer r.Stop()

	r.Start([]apps.App{dependent})

	var order []string
	for _, e := range rec.drain() {
		if e != "Output dep" {
			order = append(order, e)
		}
	}
	if want := []string{"Starting dep", "Ready dep", "Starting app"}; !slices.Equal(order, want) {
		t.Fatalf("got %v", order)
	}
}

func TestDoesNotStartADependentWhoseDependencyCrashes(t *testing.T) {
	dependent := fixtures.Script("app", "exit", "0")
	dependent.DependsOn = []string{"dep"}
	r := New(Options{Lookup: lookup(fixtures.Script("dep", "exit", "1"), dependent)})

	r.Start([]apps.App{dependent})

	assertState(t, r, "app", State{Status: StatusBlocked, Reason: "dep exited (1)"})
}

func TestDoesNotStartAnAppWhoseDependencyCannotBeFound(t *testing.T) {
	dependent := fixtures.Script("app", "exit", "0")
	dependent.DependsOn = []string{"missing"}
	r := New(Options{Lookup: lookup(dependent)})

	r.Start([]apps.App{dependent})

	assertState(t, r, "app", State{Status: StatusBlocked, Reason: "depends on missing, which devx can't find"})
}

func TestDoesNotStartAppsThatDependOnEachOther(t *testing.T) {
	a := fixtures.Script("a", "exit", "0")
	a.DependsOn = []string{"b"}
	b := fixtures.Script("b", "exit", "0")
	b.DependsOn = []string{"a"}
	r := New(Options{Lookup: lookup(a, b)})

	r.Start([]apps.App{a})

	for _, id := range []string{"a", "b"} {
		if state, _ := r.State(id); state.Status != StatusBlocked {
			t.Fatalf("%s: %+v", id, state)
		}
	}
}

var quick = RestartPolicy{FirstDelay: 10 * time.Millisecond, MaxDelay: 40 * time.Millisecond, Attempts: 3, Stable: time.Minute}

func TestRestartsACrashedAppWaitingLongerEachTimeAndGivesUp(t *testing.T) {
	r := New(Options{Restart: quick})
	rec := record(r)
	crash := fixtures.Script("crash", "exit", "1")
	crash.Restart = true

	r.Start([]apps.App{crash})
	var delays []time.Duration
	for range 3 {
		delays = append(delays, next[Restarting](t, rec).Delay)
	}
	gaveUp := next[GaveUp](t, rec)

	if want := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 40 * time.Millisecond}; !slices.Equal(delays, want) {
		t.Fatalf("delays %v", delays)
	}
	if gaveUp.Crashes != 3 || r.RestartPending(crash.ID) {
		t.Fatalf("gave up after %d, pending %v", gaveUp.Crashes, r.RestartPending(crash.ID))
	}
	assertState(t, r, crash.ID, State{Status: StatusExited, Code: 1})
}

func TestLeavesAppsNotSetToRestartAndCleanExitsAlone(t *testing.T) {
	r := New(Options{Restart: quick})
	rec := record(r)
	done := fixtures.Script("done", "exit", "0")
	done.Restart = true

	r.Start([]apps.App{fixtures.Script("crash", "exit", "1")})
	next[Exited](t, rec)
	r.Start([]apps.App{done})
	next[Exited](t, rec)
	time.Sleep(50 * time.Millisecond)

	for _, e := range rec.drain() {
		if e == "Restarting crash" || e == "Restarting done" {
			t.Fatalf("restarted: %v", e)
		}
	}
}

func TestAutoRestartCanBeTurnedOnAndOffForAnApp(t *testing.T) {
	r := New(Options{Restart: RestartPolicy{FirstDelay: time.Minute}})
	rec := record(r)
	crash := fixtures.Script("crash", "exit", "1")
	r.SetRestart(crash, true)

	r.Start([]apps.App{crash})
	next[Restarting](t, rec)
	if !r.RestartPending(crash.ID) {
		t.Fatal("no restart waiting")
	}

	r.SetRestart(crash, false)
	if r.Restarts(crash) || r.RestartPending(crash.ID) {
		t.Fatal("restart still on")
	}
}

func TestStoppingCancelsAWaitingRestart(t *testing.T) {
	r := New(Options{Restart: RestartPolicy{FirstDelay: time.Minute}})
	rec := record(r)
	crash := fixtures.Script("crash", "exit", "1")
	crash.Restart = true

	r.Start([]apps.App{crash})
	next[Restarting](t, rec)
	r.StopApp(crash)

	if r.RestartPending(crash.ID) {
		t.Fatal("restart still waiting")
	}
	assertState(t, r, crash.ID, State{Status: StatusStopped})
}

func watchable() apps.App {
	app := fixtures.Script("api", "print", "run")
	app.WatchCommand = []string{fixtures.HelperLine("print", "watch")}
	return app
}

func firstLine(t *testing.T, r *Runner, app apps.App) string {
	t.Helper()
	rec := record(r)
	r.Start([]apps.App{app})
	line := next[Output](t, rec).Line
	next[Exited](t, rec)
	return line
}

func TestWatchRunsAppsWithAWatchCommandUnderItAndNoOthers(t *testing.T) {
	if got := firstLine(t, New(Options{Watch: true}), watchable()); got != "watch" {
		t.Fatalf("with --watch: %q", got)
	}
	if got := firstLine(t, New(Options{}), watchable()); got != "run" {
		t.Fatalf("without --watch: %q", got)
	}
	if New(Options{Watch: true}).Watches(fixtures.Script("plain", "exit", "0")) {
		t.Fatal("an app without a watch command watches")
	}
}

func TestAnAppSetToWatchRunsUnderItWithoutTheFlag(t *testing.T) {
	app := watchable()
	app.Watch = true
	if got := firstLine(t, New(Options{}), app); got != "watch" {
		t.Fatalf("got %q", got)
	}
}

func TestWatchCanBeTurnedOnAndOffPerAppOverTheFlag(t *testing.T) {
	r := New(Options{Watch: true})
	app := watchable()
	r.SetWatch(app, false)
	if got := firstLine(t, r, app); got != "run" {
		t.Fatalf("off: %q", got)
	}
	r.SetWatch(app, true)
	if got := firstLine(t, r, app); got != "watch" {
		t.Fatalf("on: %q", got)
	}
}

func TestRemembersTheAnnouncedPortButNotURLsPrintedLater(t *testing.T) {
	r := New(Options{})
	rec := record(r)
	app := fixtures.Script("vite", "print", "Local:http://localhost:5173/", "calling-http://localhost:5000/api")
	if r.PortOf(app) != 0 {
		t.Fatal("port known before start")
	}

	r.Start([]apps.App{app})
	next[Exited](t, rec)

	if got := r.PortOf(app); got != 5173 {
		t.Fatalf("got %d", got)
	}
}

func TestFillsInPortInShellCommandsAndSetsItInTheEnvironment(t *testing.T) {
	port := fixtures.FreePort()
	r := New(Options{})
	rec := record(r)
	app := fixtures.Script("echo", "echo", "$PORT")
	app.Port = port

	r.Start([]apps.App{app})
	line := next[Output](t, rec).Line

	if want := fmt.Sprintf("%d %d", port, port); line != want {
		t.Fatalf("got %q, want %q", line, want)
	}
}

func TestLeavesAnAppAloneWhenItsPortIsTaken(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	r := New(Options{})
	rec := record(r)
	app := fixtures.Script("taken", "exit", "1")
	app.Port = busy.Addr().(*net.TCPAddr).Port

	r.Start([]apps.App{app})

	if events := rec.drain(); !slices.Equal(events, []string{"AlreadyRunning taken"}) {
		t.Fatalf("got %v", events)
	}
	if _, ok := r.State(app.ID); ok {
		t.Fatal("an app left alone has a state")
	}
}

func TestKeepsStdinOpenSoToolsThatQuitOnItsEndKeepRunning(t *testing.T) {
	r := New(Options{})
	app := fixtures.Script("watcher", "stdin")
	r.Start([]apps.App{app})
	defer r.Stop()

	time.Sleep(500 * time.Millisecond)
	assertState(t, r, app.ID, State{Status: StatusStarting})
}

func TestIsBusyUntilEverythingItStartedHasEnded(t *testing.T) {
	r := New(Options{})
	rec := record(r)
	r.Start([]apps.App{fixtures.Script("done", "exit", "0")})
	next[Exited](t, rec)

	deadline := time.Now().Add(5 * time.Second)
	for r.Busy() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if r.Busy() {
		t.Fatal("still busy after the only app exited")
	}
}
