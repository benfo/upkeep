package cli

import (
	"slices"
	"testing"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/discovery"
	"upkeep/internal/fixtures"
	"upkeep/internal/runner"
)

func TestAComposeFileIsATargetUnlessAPresetHasItsName(t *testing.T) {
	web, db, backup := fixtures.App("compose:web", apps.Compose, "compose.yml"), fixtures.App("compose:db", apps.Compose, "compose.yml"), fixtures.App("compose:backup", apps.Compose, "compose.yml")
	backup.Optional = true
	settings := config.Default()
	ids := func() []string {
		chosen, ok := resolveTargets(discovery.NewProject(t.TempDir(), []apps.App{web, db, backup}, settings), []string{"compose.yml"})
		if !ok {
			t.Fatal("not a target")
		}
		var ids []string
		for _, app := range chosen {
			ids = append(ids, app.ID)
		}
		return ids
	}
	if got := ids(); !slices.Equal(got, []string{db.ID, web.ID}) {
		t.Fatalf("got %v", got)
	}
	settings.Presets.Set("compose.yml", []string{web.ID})
	if got := ids(); !slices.Equal(got, []string{web.ID}) {
		t.Fatalf("with a preset of that name: got %v", got)
	}
}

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
