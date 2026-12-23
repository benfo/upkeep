package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/fixtures"
)

// asked are the docker compose commands recorded so far, without those following logs.
func asked(record string) []string {
	data, _ := os.ReadFile(record)
	return slices.DeleteFunc(strings.Split(strings.TrimSpace(string(data)), "\n"), func(line string) bool {
		return line == "" || strings.HasPrefix(line, "logs")
	})
}

func TestStartsAComposeFilesServicesWithOneCommandAndWhatTheyBring(t *testing.T) {
	record := filepath.Join(t.TempDir(), "asked")
	web, worker, db := fixtures.ComposeService("web", record), fixtures.ComposeService("worker", record), fixtures.ComposeService("db", record)
	web.Brings, worker.Brings = []string{db.ID}, []string{db.ID}
	r := New(Options{Lookup: lookup(web, worker, db)})

	r.Start([]apps.App{web, worker})

	if got := asked(record); !slices.Equal(got, []string{"up -d db web worker"}) {
		t.Fatalf("asked %q", got)
	}
	for _, app := range []apps.App{web, worker, db} {
		assertState(t, r, app.ID, State{Status: StatusReady})
	}

	r.Stop()
	stops := asked(record)[1:]
	slices.Sort(stops)
	if want := []string{"stop db", "stop web", "stop worker"}; !slices.Equal(stops, want) {
		t.Fatalf("quitting asked %q", stops)
	}
}

func TestAComposeServiceThatCannotStartDoesNotTakeTheOthersWithIt(t *testing.T) {
	record := filepath.Join(t.TempDir(), "asked")
	web, bad := fixtures.ComposeService("web", record), fixtures.ComposeService("bad", record)
	r := New(Options{})
	defer r.Stop()

	r.Start([]apps.App{web, bad})

	assertState(t, r, web.ID, State{Status: StatusReady})
	assertState(t, r, bad.ID, State{Status: StatusExited, Code: 1})
	if want := []string{"up -d web bad", "up -d web", "up -d bad"}; !slices.Equal(asked(record), want) {
		t.Fatalf("asked %q", asked(record))
	}
}

func TestComposeServicesWithTheirOwnVariablesAreStartedApart(t *testing.T) {
	record := filepath.Join(t.TempDir(), "asked")
	web, worker := fixtures.ComposeService("web", record), fixtures.ComposeService("worker", record)
	worker.Env = []string{"TAG=beta"}
	r := New(Options{})
	defer r.Stop()

	r.Start([]apps.App{web, worker})

	got := asked(record)
	slices.Sort(got)
	if want := []string{"up -d web", "up -d worker"}; !slices.Equal(got, want) {
		t.Fatalf("asked %q", got)
	}
}

func TestQuittingWhileComposeStartsServicesStopsThem(t *testing.T) {
	record := filepath.Join(t.TempDir(), "asked")
	slow := fixtures.ComposeService("slow", record)
	r := New(Options{})
	started := make(chan struct{})
	go func() {
		r.Start([]apps.App{slow})
		close(started)
	}()
	for deadline := time.Now().Add(10 * time.Second); len(asked(record)) == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("compose was never asked to start it")
		}
	}

	r.Stop()

	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("still starting after quitting")
	}
	if want := []string{"up -d slow", "stop slow"}; !slices.Equal(asked(record), want) {
		t.Fatalf("asked %q", asked(record))
	}
}
