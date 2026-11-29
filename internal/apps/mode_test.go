package apps

import (
	"slices"
	"testing"
)

func TestAModeAddsItsEnvironmentAfterTheAppsAndItsDependencies(t *testing.T) {
	app := App{
		Env:       []string{"API_URL=own", "OTHER=1"},
		DependsOn: []string{"compose:pg"},
		Modes: []Mode{
			{Name: "hosted"},
			{Name: "local", Env: []string{"API_URL=local"}, DependsOn: []string{"dotnet:Api", "compose:pg"}},
		},
	}
	if got := app.EnvIn("local"); !slices.Equal(got, []string{"API_URL=own", "OTHER=1", "API_URL=local"}) {
		t.Fatalf("env: %v", got)
	}
	if got := app.DependsOnIn("local"); !slices.Equal(got, []string{"compose:pg", "dotnet:Api"}) {
		t.Fatalf("dependsOn: %v", got)
	}
	if got := app.DependsOnIn("hosted"); !slices.Equal(got, []string{"compose:pg"}) {
		t.Fatalf("hosted dependsOn: %v", got)
	}
}

func TestNextModeWrapsAround(t *testing.T) {
	app := App{Modes: []Mode{{Name: "a"}, {Name: "b"}}}
	for from, want := range map[string]string{"a": "b", "b": "a", "": "b"} {
		if got := app.NextMode(from); got != want {
			t.Errorf("after %q: got %q, want %q", from, got, want)
		}
	}
	if got := (&App{}).NextMode("a"); got != "" {
		t.Errorf("no modes: got %q", got)
	}
}
