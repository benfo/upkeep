package tui

import (
	"slices"
	"strings"
	"testing"

	"devx/internal/apps"
	"devx/internal/fixtures"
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
	return MenuState{Restarts: off, Watches: off, Hidden: off, Running: 2}
}

// recorder records each action as "name arg…", so a test can run a menu key and see what it asked for.
func recorder() (*[]string, MenuActions) {
	calls := &[]string{}
	record := func(name string, args ...string) {
		*calls = append(*calls, strings.Join(append([]string{name}, args...), " "))
	}
	return calls, MenuActions{
		ToggleRestart:    func(a apps.App) { record("toggleRestart", a.ID) },
		ToggleWatch:      func(a apps.App) { record("toggleWatch", a.ID) },
		ToggleHidden:     func(a apps.App) { record("toggleHidden", a.ID) },
		AddToPreset:      func(a apps.App) { record("addToPreset", a.ID) },
		RemoveFromPreset: func(p string, a apps.App) { record("removeFromPreset", p, a.ID) },
		RenamePreset:     func(n string) { record("renamePreset", n) },
		DeletePreset:     func(n string) { record("deletePreset", n) },
		NewPreset:        func() { record("newPreset") },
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
		"a service, without dotnet watch": {&storefrontRow, []string{"a", "h", "p", "n"}},
		"a .NET service, with it":         {&ordersRow, []string{"a", "w", "h", "p", "n"}},
		"a preset":                        {&checkout, []string{"r", "d", "n"}},
		"a preset member":                 {&checkoutRow, []string{"a", "h", "p", "x", "n"}},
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
	state.Restarts = func(apps.App) bool { return true }
	state.Hidden = func(apps.App) bool { return true }
	_, actions := recorder()
	entries := SelectionMenu(&ordersRow, state, actions)
	got := []string{entry(entries, "a").Value, entry(entries, "w").Value, entry(entries, "h").Value}
	if !slices.Equal(got, []string{"on", "off", "on"}) {
		t.Fatalf("got %v", got)
	}
}

func TestSelectionMenuRunsTheActionWithTheSelection(t *testing.T) {
	calls, actions := recorder()
	run := func(item *Item, key string) { entry(SelectionMenu(item, menuState(), actions), key).Run() }
	run(&ordersRow, "a")
	run(&ordersRow, "w")
	run(&storefrontRow, "h")
	run(&storefrontRow, "p")
	run(&checkoutRow, "x")
	run(&checkout, "r")
	run(&checkout, "d")
	run(&checkout, "n")

	want := []string{
		"toggleRestart " + orders.ID,
		"toggleWatch " + orders.ID,
		"toggleHidden " + storefront.ID,
		"addToPreset " + storefront.ID,
		"removeFromPreset checkout " + storefront.ID,
		"renamePreset checkout",
		"deletePreset checkout",
		"newPreset",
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
