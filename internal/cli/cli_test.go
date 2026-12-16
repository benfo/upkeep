package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"upkeep/internal/config"
	"upkeep/internal/project"
)

// run runs `up` with args in dir and returns what it printed and its error. Tests have no terminal.
func run(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	var out bytes.Buffer
	root := rootCommand()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// emptyProject is a folder that is a project and has nothing in it to run.
func emptyProject(t *testing.T) string {
	t.Helper()
	dir := outsideAnyRepo(t)
	if err := os.WriteFile(config.Path(dir), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func assertExits(t *testing.T, err error, code int) {
	t.Helper()
	if exit, ok := errors.AsType[exitError](err); !ok || exit.code != code {
		t.Fatalf("want exit %d, got %v", code, err)
	}
}

func TestUpAloneDoesWhatStartWithoutTargetsDoes(t *testing.T) {
	t.Run("outside a project both refuse", func(t *testing.T) {
		dir := outsideAnyRepo(t)
		for _, args := range [][]string{{}, {"start"}} {
			_, err := run(t, dir, args...)
			assertExits(t, err, 1)
		}
	})
	t.Run("without a terminal and with nothing to start both refuse", func(t *testing.T) {
		dir := emptyProject(t)
		for _, args := range [][]string{{}, {"start"}, {"--last"}, {"--watch", "--mode", "local"}} {
			_, err := run(t, dir, args...)
			assertExits(t, err, 1)
		}
	})
}

func TestUpTakesNoTargetsAndPointsAtStart(t *testing.T) {
	dir := emptyProject(t)

	_, err := run(t, dir, "web", "api")
	if err == nil || !strings.Contains(err.Error(), `unknown command "web" for "up"`) || !strings.HasSuffix(err.Error(), "use `up start web api`.") {
		t.Fatalf("a preset or app: %v", err)
	}

	_, err = run(t, dir, "strat")
	if err == nil || !strings.Contains(err.Error(), "Did you mean this?\n\tstart") {
		t.Fatalf("a mistyped command: %v", err)
	}
}

func TestHelpIsStillThereAndSaysWhatUpAloneDoes(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"help"}} {
		out, err := run(t, outsideAnyRepo(t), args...)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"`up` opens the service list", "up [flags]", "up [command]", "--last", "update"} {
			if !strings.Contains(out, want) {
				t.Fatalf("up %s doesn't mention %q:\n%s", args[0], want, out)
			}
		}
	}
}

func TestEveryRefusalToRunOutsideAProjectPointsAtHelp(t *testing.T) {
	for _, repos := range []int{0, 1, 12} {
		message := noProjectMessage(&project.NoProjectError{Dir: "/work", Repos: repos})
		if !strings.HasSuffix(message, "\nSee `up --help` for the commands.") {
			t.Fatalf("%d repos: %q", repos, message)
		}
	}
}
