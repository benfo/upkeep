package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"devx/internal/apps"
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
	config.SetSwitch("node:web", RestartField, true)
	if r := config.Overrides["node:web"].Restart; r == nil || !*r {
		t.Fatalf("restart not saved: %+v", config.Overrides)
	}
	config.SetSwitch("node:web", RestartField, false)
	if _, ok := config.Overrides["node:web"]; ok {
		t.Fatalf("empty override kept: %+v", config.Overrides)
	}
}

func TestApplyOverridesReplacesOrAddsTheLaunchProfile(t *testing.T) {
	yes := true
	config := Default()
	config.Overrides["dotnet:Api"] = Override{LaunchProfile: "https", Port: 7001, Restart: &yes}
	config.Overrides["dotnet:Web"] = Override{LaunchProfile: "dev"}
	list := []apps.App{
		{ID: "dotnet:Api", Port: 5000, Command: []string{"dotnet", "run", "--launch-profile", "http"}, WatchCommand: []string{"dotnet", "watch"}},
		{ID: "dotnet:Web", Command: []string{"dotnet", "run"}},
	}

	got := ApplyOverrides(list, config)

	if !slices.Equal(got[0].Command, []string{"dotnet", "run", "--launch-profile", "https"}) || got[0].Port != 7001 || !got[0].Restart {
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
