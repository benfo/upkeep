package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"upkeep/internal/apps"
)

func TestLoadKeepsDefaultViewSettingsTheFileDoesNotMention(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"view": {"sort": "name"}}`)

	config, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultView()
	want.Sort = SortName
	if config.View != want {
		t.Fatalf("got %+v", config.View)
	}
}

func TestLoadWithoutAFileGivesTheDefaults(t *testing.T) {
	config, err := Load(t.TempDir())
	if err != nil || config.View != DefaultView() || config.Presets.Len() != 0 {
		t.Fatalf("got %+v, %v", config, err)
	}
}

func TestSaveKeepsPresetOrderAndWritesEmptyListsAsEmpty(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"presets": {"zeta": ["a"], "alpha": ["b"], "mid": []}}`)
	config, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	config.Presets.Rename("alpha", "beta")
	if err := Save(root, config); err != nil {
		t.Fatal(err)
	}

	text := read(t, root)
	if !(strings.Index(text, "zeta") < strings.Index(text, "beta") && strings.Index(text, "beta") < strings.Index(text, "mid")) {
		t.Fatalf("preset order lost:\n%s", text)
	}
	if !strings.Contains(text, `"hidden": []`) || strings.Contains(text, "null") {
		t.Fatalf("empty lists not written as []:\n%s", text)
	}
	reloaded, _ := Load(root)
	if got := reloaded.Presets.Names(); !slices.Equal(got, []string{"zeta", "beta", "mid"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSetSwitchDropsAnOverrideThatEndsUpEmpty(t *testing.T) {
	config := Default()
	config.SetSwitch("node:web", WatchField, true)
	if w := config.Overrides["node:web"].Watch; w == nil || !*w {
		t.Fatalf("watch not saved: %+v", config.Overrides)
	}
	config.SetSwitch("node:web", WatchField, false)
	if _, ok := config.Overrides["node:web"]; ok {
		t.Fatalf("empty override kept: %+v", config.Overrides)
	}
}

func TestApplyOverridesReplacesOrAddsTheLaunchProfile(t *testing.T) {
	yes := true
	config := Default()
	config.Overrides["dotnet:Api"] = Override{LaunchProfile: "https", Port: 7001, Watch: &yes}
	config.Overrides["dotnet:Web"] = Override{LaunchProfile: "dev"}
	list := []apps.App{
		{ID: "dotnet:Api", Port: 5000, Command: []string{"dotnet", "run", "--launch-profile", "http"}, WatchCommand: []string{"dotnet", "watch"}},
		{ID: "dotnet:Web", Command: []string{"dotnet", "run"}},
	}

	got := ApplyOverrides(list, config)

	if !slices.Equal(got[0].Command, []string{"dotnet", "run", "--launch-profile", "https"}) || got[0].Port != 7001 || !got[0].Watch {
		t.Fatalf("api: %+v", got[0])
	}
	if !slices.Equal(got[0].WatchCommand, []string{"dotnet", "watch", "--launch-profile", "https"}) {
		t.Fatalf("api watch: %v", got[0].WatchCommand)
	}
	if !slices.Equal(got[1].Command, []string{"dotnet", "run", "--launch-profile", "dev"}) || got[1].WatchCommand != nil {
		t.Fatalf("web: %+v", got[1])
	}
	if !slices.Equal(list[0].Command, []string{"dotnet", "run", "--launch-profile", "http"}) {
		t.Fatal("the original app was changed")
	}
}

func write(t *testing.T, root, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, File), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, File))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestAnOldRestartSettingStillLoadsAndIsDroppedOnSave(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"overrides": {"node:web": {"restart": true, "port": 3001}}}`)
	config, err := Load(root)
	if err != nil || config.Overrides["node:web"].Port != 3001 {
		t.Fatalf("got %+v, %v", config.Overrides, err)
	}
	if err := Save(root, config); err != nil {
		t.Fatal(err)
	}
	if text := read(t, root); strings.Contains(text, "restart") {
		t.Fatalf("restart kept:\n%s", text)
	}
}

func TestModesLoadInOrderAndBecomeTheAppsModes(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"overrides": {"node:web": {
		"env": {"B": "2", "A": "1"},
		"mode": "local api",
		"modes": [
			{"name": "hosted api", "env": {"API_URL": "https://api.example"}},
			{"name": "local api", "env": {"API_URL": "http://localhost:5000"}, "dependsOn": ["dotnet:Api"]}
		]
	}}}`)
	config, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}

	web := ApplyOverrides([]apps.App{{ID: "node:web"}}, config)[0]

	if !slices.Equal(web.Env, []string{"A=1", "B=2"}) || web.Mode != "local api" {
		t.Fatalf("got %+v", web)
	}
	want := []apps.Mode{
		{Name: "hosted api", Env: []string{"API_URL=https://api.example"}},
		{Name: "local api", Env: []string{"API_URL=http://localhost:5000"}, DependsOn: []string{"dotnet:Api"}},
	}
	if len(web.Modes) != len(want) {
		t.Fatalf("got %+v", web.Modes)
	}
	for i := range want {
		got := web.Modes[i]
		if got.Name != want[i].Name || !slices.Equal(got.Env, want[i].Env) || !slices.Equal(got.DependsOn, want[i].DependsOn) {
			t.Fatalf("mode %d: got %+v, want %+v", i, got, want[i])
		}
	}
}

func TestSetModeSavesTheChoiceAndKeepsTheModes(t *testing.T) {
	root := t.TempDir()
	write(t, root, `{"overrides": {"node:web": {"modes": [{"name": "a"}, {"name": "b"}]}}}`)
	config, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	saved := config.Clone()
	config.SetMode("node:web", "b")
	if saved.Overrides["node:web"].Mode != "" {
		t.Fatal("changing the config changed its clone")
	}
	if err := Save(root, config); err != nil {
		t.Fatal(err)
	}
	reloaded, _ := Load(root)
	if o := reloaded.Overrides["node:web"]; o.Mode != "b" || len(o.Modes) != 2 || o.Modes[1].Name != "b" {
		t.Fatalf("got %+v", o)
	}

	config.SetMode("node:other", "x")
	config.SetMode("node:other", "")
	if _, ok := config.Overrides["node:other"]; ok {
		t.Fatal("empty override kept")
	}
}
