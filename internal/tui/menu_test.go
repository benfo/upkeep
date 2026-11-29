package tui

import (
	"slices"
	"strings"
	"testing"

	"upkeep/internal/apps"
	"upkeep/internal/fixtures"
)

var (
	orders     = withWatch(fixtures.App("dotnet:Acme.Orders", apps.Dotnet, "backend/Acme.Orders/Acme.Orders.csproj"))
	storefront = fixtures.App("node:storefront", apps.Node, "frontend/storefront/package.json")

	storefrontRow = Item{Type: AppItem, App: storefront, Label: "storefront"}
	ordersRow     = Item{Type: AppItem, App: orders, Label: "Acme.Orders"}
	checkout      = Item{Type: PresetItem, Preset: "checkout", Apps: []apps.App{orders, storefront}, Expanded: true}
	checkoutRow   = Item{Type: MemberItem, Preset: "checkout", App: storefront}
)

func withWatch(app apps.App) apps.App {
	app.WatchCommand = []string{"dotnet", "watch"}
	return app
}

func menuState() MenuState {
	off := func(apps.App) bool { return false }
	return MenuState{Watches: off, Hidden: off, Mode: func(a apps.App) string { return a.Mode }}
}

// recorder records each action as "name arg…", so a test can run a menu key and see what it asked for.
func recorder() (*[]string, MenuActions) {
	calls := &[]string{}
	record := func(name string, args ...string) {
		*calls = append(*calls, strings.Join(append([]string{name}, args...), " "))
	}
	return calls, MenuActions{
		ToggleWatch:      func(a apps.App) { record("toggleWatch", a.ID) },
		NextMode:         func(a apps.App) { record("nextMode", a.ID) },
		PickScript:       func(a apps.App) { record("pickScript", a.ID) },
		ToggleHidden:     func(a apps.App) { record("toggleHidden", a.ID) },
		AddToPreset:      func(a apps.App) { record("addToPreset", a.ID) },
		RemoveFromPreset: func(p string, a apps.App) { record("removeFromPreset", p, a.ID) },
		RenamePreset:     func(n string) { record("renamePreset", n) },
		DeletePreset:     func(n string) { record("deletePreset", n) },
	}
}

func menuKeys(item *Item) []string {
	_, actions := recorder()
	var keys []string
	for _, e := range SelectionMenu(item, menuState(), actions) {
		keys = append(keys, e.Key)
	}
	return keys
}

func entry(entries []MenuEntry, key string) MenuEntry {
	for _, e := range entries {
		if e.Key == key {
			return e
		}
	}
	return MenuEntry{}
}

func TestSelectionMenuOffersWhatAppliesToTheRow(t *testing.T) {
	cases := map[string]struct {
		item *Item
		want []string
	}{
		"a service, without dotnet watch": {&storefrontRow, []string{"h", "p"}},
		"a .NET service, with it":         {&ordersRow, []string{"w", "h", "p"}},
		"a preset":                        {&checkout, []string{"r", "d"}},
		"a preset member":                 {&checkoutRow, []string{"h", "p", "x"}},
	}
	for name, c := range cases {
		if got := menuKeys(c.item); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v", name, got)
		}
	}
	_, actions := recorder()
	if label := entry(SelectionMenu(&checkoutRow, menuState(), actions), "x").Label; label != "remove from checkout" {
		t.Fatalf("got %q", label)
	}
}

func TestSelectionMenuShowsEachSettingsState(t *testing.T) {
	state := menuState()
	state.Hidden = func(apps.App) bool { return true }
	_, actions := recorder()
	entries := SelectionMenu(&ordersRow, state, actions)
	got := []string{entry(entries, "w").Value, entry(entries, "h").Value}
	if !slices.Equal(got, []string{"off", "on"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSelectionMenuRunsTheActionWithTheSelection(t *testing.T) {
	calls, actions := recorder()
	run := func(item *Item, key string) { entry(SelectionMenu(item, menuState(), actions), key).Run() }
	run(&ordersRow, "w")
	run(&storefrontRow, "h")
	run(&storefrontRow, "p")
	run(&checkoutRow, "x")
	run(&checkout, "r")
	run(&checkout, "d")

	want := []string{
		"toggleWatch " + orders.ID,
		"toggleHidden " + storefront.ID,
		"addToPreset " + storefront.ID,
		"removeFromPreset checkout " + storefront.ID,
		"renamePreset checkout",
		"deletePreset checkout",
	}
	if !slices.Equal(*calls, want) {
		t.Fatalf("got %v", *calls)
	}
}

func TestSelectionMenuIsEmptyWithNothingSelected(t *testing.T) {
	if len(menuKeys(nil)) != 0 {
		t.Fatal("menu for no selection")
	}
}

func TestSelectionMenuGroupsEntriesUnderHeadings(t *testing.T) {
	_, actions := recorder()
	var sections []string
	for _, e := range SelectionMenu(&checkoutRow, menuState(), actions) {
		if len(sections) == 0 || sections[len(sections)-1] != e.Section {
			sections = append(sections, e.Section)
		}
	}
	if !slices.Equal(sections, []string{"Service", "Presets"}) {
		t.Fatalf("got %v", sections)
	}
}

func TestSelectionMenuOffersModesForAServiceThatHasThem(t *testing.T) {
	web := storefront
	web.Modes = []apps.Mode{{Name: "hosted api"}, {Name: "local api"}}
	web.Mode = "local api"
	row := Item{Type: AppItem, App: web, Label: "storefront"}
	calls, actions := recorder()

	mode := entry(SelectionMenu(&row, menuState(), actions), "v")
	if mode.Label != "mode" || mode.Value != "local api" || mode.Section != "Service" {
		t.Fatalf("got %+v", mode)
	}
	mode.Run()
	if !slices.Equal(*calls, []string{"nextMode " + web.ID}) {
		t.Fatalf("got %v", *calls)
	}
}

func TestSelectionMenuOffersScriptsForAServiceThatHasThem(t *testing.T) {
	web := storefront
	if entry(SelectionMenu(&Item{Type: AppItem, App: web}, menuState(), MenuActions{}), "g").Run != nil {
		t.Fatal("offered without scripts")
	}
	web.Scripts = []apps.Script{{Name: "build"}, {Name: "lint"}}
	calls, actions := recorder()

	scripts := entry(SelectionMenu(&Item{Type: AppItem, App: web}, menuState(), actions), "g")
	if scripts.Label != "run a script" || scripts.Value != "2 scripts" {
		t.Fatalf("got %+v", scripts)
	}
	scripts.Run()
	if !slices.Equal(*calls, []string{"pickScript " + web.ID}) {
		t.Fatalf("got %v", *calls)
	}
}
