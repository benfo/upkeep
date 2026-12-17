package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/discovery"
	"upkeep/internal/fixtures"
	"upkeep/internal/keeper"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}

// background runs a project's background process in this test, as `up keeper` would in a process of its own,
// and returns the project and a connection to it. The project has one service, ticker, that prints until stopped.
func background(t *testing.T) (*discovery.Project, *keeper.Client) {
	t.Helper()
	dir := outsideAnyRepo(t)
	settings, _ := json.Marshal(map[string]any{"custom": []map[string]any{{"id": "ticker", "command": fixtures.HelperLine("tick")}}})
	if err := os.WriteFile(config.Path(dir), settings, 0o644); err != nil {
		t.Fatal(err)
	}
	// Short, because a socket's path has little more than 100 characters to fit in.
	state, err := os.MkdirTemp("", "upkeep")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(state) })
	t.Setenv(keeper.DirVariable, state)

	t.Chdir(dir)
	project, err := loadProject()
	if err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() {
		_ = keeper.Serve(project.Root, keeper.Options{Version: version})
		close(ended)
	}()
	var client *keeper.Client
	for deadline := time.Now().Add(10 * time.Second); client == nil; time.Sleep(10 * time.Millisecond) {
		if client, err = keeper.Dial(project.Root, keeper.ClientOptions{Lookup: project.Find}); err != nil && time.Now().After(deadline) {
			t.Fatalf("the background process didn't start: %v", err)
		}
	}
	// Whatever a test leaves running is stopped before its folders are removed.
	t.Cleanup(func() {
		if last, err := keeper.Dial(project.Root, keeper.ClientOptions{Quiet: true}); err == nil {
			last.Stop()
		}
		<-ended
	})
	return project, client
}

func TestStopStopsWhatRunsInTheBackgroundAndLsMarksIt(t *testing.T) {
	project, list := background(t)
	ticker, _ := project.Find("ticker")
	list.Start([]apps.App{ticker})
	// The list closes, leaving the service running.
	list.Close()

	if got := ansi.Strip(backgroundStatus(project)[ticker.ID]); got != "● starting" {
		t.Fatalf("ls marks the running service %q", got)
	}

	out, err := run(t, project.Root, "stop", "nonsense")
	assertExits(t, err, 1)
	if out, err = run(t, project.Root, "stop", "ticker"); err != nil || out != "Stopped ticker\n" {
		t.Fatalf("stopping it by name said %q, %v", out, err)
	}
	if len(backgroundStatus(project)) != 0 {
		t.Fatalf("ls still marks a stopped service: %v", backgroundStatus(project))
	}
	if out, err = run(t, project.Root, "stop", "ticker"); err != nil || out != "ticker isn't running\n" {
		t.Fatalf("stopping it again said %q, %v", out, err)
	}
}

func TestStopWithNoTargetsStopsEverythingAndRemembersItForLast(t *testing.T) {
	project, list := background(t)
	ticker, _ := project.Find("ticker")
	list.Start([]apps.App{ticker})
	list.Close()

	out, err := run(t, project.Root, "stop")
	if err != nil || out != "Stopped 1 service.\n" {
		t.Fatalf("said %q, %v", out, err)
	}
	if saved, err := config.Load(project.Root); err != nil || strings.Join(saved.LastSession, ",") != ticker.ID {
		t.Fatalf("--last would start %v, %v", saved.LastSession, err)
	}
	if out, err = run(t, project.Root, "stop"); err != nil || out != "Nothing is running in the background.\n" {
		t.Fatalf("with nothing in the background it said %q, %v", out, err)
	}
}

func TestStartRefusesABackgroundProcessFromAnotherRelease(t *testing.T) {
	project, list := background(t)
	list.Close()
	was := version
	version = "v9.9.9"
	t.Cleanup(func() { version = was })

	if _, err := openKeeper(project, false); err == nil {
		t.Fatal("connected to a background process of another release")
	} else {
		assertExits(t, err, 1)
	}
}
