package runner

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/fixtures"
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

	assertState(t, r, "app", State{Status: StatusBlocked, Reason: "depends on missing, which upkeep can't find"})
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

func TestFindsTheAnnouncedURLThroughColourCodes(t *testing.T) {
	r := New(Options{})
	rec := record(r)
	app := fixtures.Script("vite", "vite", "5173")

	r.Start([]apps.App{app})
	ready := next[Ready](t, rec)

	if ready.URL != "http://localhost:5173" || r.PortOf(app) != 5173 {
		t.Fatalf("ready at %q, port %d", ready.URL, r.PortOf(app))
	}
}

func TestSetsTheAppsEnvironmentWithItsModeOverItsOwn(t *testing.T) {
	for name, app := range map[string]apps.App{
		"a program":       fixtures.Program("web", "env", "API_URL"),
		"a line of shell": fixtures.Script("web", "env", "API_URL"),
	} {
		t.Run(name, func(t *testing.T) {
			app.Env = []string{"API_URL=https://own.example", "OTHER=1"}
			app.Modes = []apps.Mode{
				{Name: "hosted api", Env: []string{"API_URL=https://api.example"}},
				{Name: "local api", Env: []string{"API_URL=http://localhost:5000"}},
			}
			r := New(Options{})
			rec := record(r)

			r.Start([]apps.App{app})
			if line := next[Output](t, rec).Line; line != "https://api.example" {
				t.Fatalf("first mode by default: got %q", line)
			}
			next[Exited](t, rec)

			r.SetMode(app, "local api")
			r.Start([]apps.App{app})
			if line := next[Output](t, rec).Line; line != "http://localhost:5000" {
				t.Fatalf("chosen mode: got %q", line)
			}
		})
	}
}

func TestTellsDevServersNotToOpenTheBrowserUnlessTheAppSaysOtherwise(t *testing.T) {
	app := fixtures.Program("web", "env", "BROWSER")
	r := New(Options{})
	rec := record(r)

	r.Start([]apps.App{app})
	if line := next[Output](t, rec).Line; line != "none" {
		t.Fatalf("by default: got %q", line)
	}
	next[Exited](t, rec)

	app.Env = []string{"BROWSER=firefox"}
	r.Start([]apps.App{app})
	if line := next[Output](t, rec).Line; line != "firefox" {
		t.Fatalf("the app's own env: got %q", line)
	}
}

func TestStartsOnlyTheChosenModesDependencies(t *testing.T) {
	port := fixtures.FreePort()
	api := fixtures.Script("api", "listen", strconv.Itoa(port))
	api.Port = port
	web := fixtures.Script("web", "exit", "0")
	web.Modes = []apps.Mode{{Name: "hosted api"}, {Name: "local api", DependsOn: []string{"api"}}}
	web.Mode = "local api"
	r := New(Options{Lookup: lookup(api, web)})
	rec := record(r)
	defer r.Stop()

	r.SetMode(web, "hosted api")
	r.Start([]apps.App{web})
	next[Exited](t, rec)
	if _, started := r.State("api"); started {
		t.Fatal("hosted api started the local one")
	}
	rec.drain()

	r.SetMode(web, "local api")
	r.Start([]apps.App{web})
	var order []string
	for _, e := range rec.drain() {
		if strings.HasPrefix(e, "Starting") || strings.HasPrefix(e, "Ready") {
			order = append(order, e)
		}
	}
	if want := []string{"Starting api", "Ready api", "Starting web"}; !slices.Equal(order, want) {
		t.Fatalf("got %v", order)
	}
}

func TestModeOfPrefersThisSessionsChoiceThenTheSavedOneThenTheFirst(t *testing.T) {
	app := fixtures.Script("web", "exit", "0")
	r := New(Options{})
	if got := r.ModeOf(app); got != "" {
		t.Fatalf("no modes: got %q", got)
	}
	app.Modes = []apps.Mode{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	if got := r.ModeOf(app); got != "a" {
		t.Fatalf("first: got %q", got)
	}
	app.Mode = "gone"
	if got := r.ModeOf(app); got != "a" {
		t.Fatalf("saved mode that no longer exists: got %q", got)
	}
	app.Mode = "b"
	if got := r.ModeOf(app); got != "b" {
		t.Fatalf("saved: got %q", got)
	}
	r.SetMode(app, "c")
	if got := r.ModeOf(app); got != "c" {
		t.Fatalf("chosen: got %q", got)
	}
}

func TestStartsNothingOnceStopped(t *testing.T) {
	r := New(Options{})
	r.Stop()

	r.Start([]apps.App{fixtures.Script("late", "sleep")})

	if r.Busy() {
		t.Fatal("a start after Stop left a process running")
	}
}

// withScript gives the app a script that runs this test binary as a helper doing `behaviour`.
func withScript(app apps.App, name string, behaviour ...string) apps.App {
	app.Scripts = append(app.Scripts, apps.Script{Name: name, Command: fixtures.Program("", behaviour...).Command})
	return app
}

func TestRunsAScriptWithItsModesEnvIntoTheAppsLogWithoutTouchingItsState(t *testing.T) {
	app := withScript(fixtures.Program("web", "sleep"), "build", "env", "API_URL")
	app.Modes = []apps.Mode{{Name: "local api", Env: []string{"API_URL=http://localhost:5000"}}}
	r := New(Options{})
	rec := record(r)

	if err := r.RunScript(app, "build"); err != nil {
		t.Fatal(err)
	}
	if started := next[ScriptStarted](t, rec); started.Script != "build" {
		t.Fatalf("started: %+v", started)
	}
	if line := next[Output](t, rec).Line; line != "http://localhost:5000" {
		t.Fatalf("output: %q", line)
	}
	finished := next[ScriptFinished](t, rec)
	if finished.Script != "build" || finished.Code != 0 || finished.Stopped {
		t.Fatalf("finished: %+v", finished)
	}
	if _, ok := r.State(app.ID); ok {
		t.Fatal("the app's own state changed")
	}
	if r.ScriptRunning(app.ID, "build") || r.Busy() {
		t.Fatal("still counted as running")
	}
}

func TestRunsAScriptOnceAtATimeAndStopsItOnRequest(t *testing.T) {
	app := withScript(fixtures.Program("web"), "watch", "sleep")
	r := New(Options{})
	rec := record(r)

	if err := r.RunScript(app, "watch"); err != nil {
		t.Fatal(err)
	}
	next[ScriptStarted](t, rec)
	if err := r.RunScript(app, "watch"); err == nil {
		t.Fatal("started twice")
	}
	if !r.ScriptRunning(app.ID, "watch") {
		t.Fatal("not running")
	}
	r.StopScript(app.ID, "watch")
	if finished := next[ScriptFinished](t, rec); !finished.Stopped {
		t.Fatalf("finished: %+v", finished)
	}
	if err := r.RunScript(app, "lint"); err == nil {
		t.Fatal("ran a script the app doesn't have")
	}
}

func TestQuittingStopsRunningScriptsQuietly(t *testing.T) {
	app := withScript(fixtures.Program("web"), "watch", "sleep")
	r := New(Options{})
	rec := record(r)
	if err := r.RunScript(app, "watch"); err != nil {
		t.Fatal(err)
	}
	next[ScriptStarted](t, rec)

	r.Stop()
	if r.ScriptRunning(app.ID, "watch") {
		t.Fatal("still running")
	}
	if events := rec.drain(); len(events) != 0 {
		t.Fatalf("reported: %v", events)
	}
	if err := r.RunScript(app, "watch"); err == nil {
		t.Fatal("started while quitting")
	}
}
