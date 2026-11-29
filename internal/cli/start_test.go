package cli

import (
	"testing"

	"upkeep/internal/apps"
	"upkeep/internal/runner"
)

func TestModeFlagSetsTheModeOnServicesThatHaveIt(t *testing.T) {
	web := apps.App{ID: "node:web", Modes: []apps.Mode{{Name: "hosted api"}, {Name: "local api"}}}
	api := apps.App{ID: "dotnet:Api"}
	r := runner.New(runner.Options{})

	if !chooseMode(r, []apps.App{api, web}, "local api") {
		t.Fatal("reported no service with the mode")
	}
	if got := r.ModeOf(web); got != "local api" {
		t.Fatalf("got %q", got)
	}
	if chooseMode(r, []apps.App{api, web}, "staging") {
		t.Fatal("accepted a mode no service has")
	}
}
