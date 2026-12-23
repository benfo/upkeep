package tui

import (
	"slices"
	"testing"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/fixtures"
	"upkeep/internal/runner"
)

var (
	rs        = fixtures.App("dotnet:Platform.Api.RS", apps.Dotnet, "backend/Platform.Api/Platform.Api.RS/Platform.Api.RS.csproj")
	dashboard = fixtures.App("dotnet:Platform.Dashboard", apps.Dotnet, "backend/Platform.Api/Platform.Dashboard/Platform.Dashboard.csproj")
	web       = fixtures.App("node:web", apps.Node, "frontend/apps/web/package.json")
	gateway   = fixtures.App("compose:infra/proxy:proxy", apps.Compose, "infra/proxy/docker-compose.yaml")
	pg        = fixtures.App("compose:pg", apps.Compose, "docker-compose.yml")
	allApps   = []apps.App{rs, dashboard, web, gateway, pg}
)

func noState(string) (runner.State, bool) { return runner.State{}, false }

func options(change func(*ListOptions)) ListOptions {
	o := ListOptions{Expanded: map[string]bool{}, StateOf: noState}
	if change != nil {
		change(&o)
	}
	return o
}

func settings(change func(*config.Config)) *config.Config {
	c := config.Default()
	if change != nil {
		change(&c)
	}
	return &c
}

// outline shows headers as "# label", presets as "* name" and rows as their id, so a whole list compares in one assertion.
func outline(items []Item) []string {
	var out []string
	for _, i := range items {
		switch i.Type {
		case HeaderItem:
			out = append(out, "# "+i.Label)
		case PresetItem:
			out = append(out, "* "+i.Preset)
		default:
			out = append(out, i.App.ID)
		}
	}
	return out
}

func assertOutline(t *testing.T, got []Item, want ...string) {
	t.Helper()
	if !slices.Equal(outline(got), want) {
		t.Fatalf("got %q\nwant %q", outline(got), want)
	}
}

func TestGroupsProjectsByTheFolderAboveThemAndComposeByTheirFilesFolder(t *testing.T) {
	items := BuildItems(allApps, settings(func(c *config.Config) { c.View.Sort = config.SortName }), options(nil))
	assertOutline(t, items,
		"# backend/Platform.Api", rs.ID, dashboard.ID,
		"# frontend/apps", web.ID,
		"# infra/proxy", gateway.ID,
		"# repo root", pg.ID,
	)
}

func TestPutsTheMostRecentlyStartedFirstThenTheMostStarted(t *testing.T) {
	usage := map[string]config.Usage{web.ID: {LastStarted: 300, Starts: 1}, pg.ID: {LastStarted: 100, Starts: 9}}
	for sort, want := range map[config.Sorting][]string{config.SortRecent: {web.ID, pg.ID}, config.SortUsed: {pg.ID, web.ID}} {
		items := BuildItems(allApps, settings(func(c *config.Config) {
			c.Usage = usage
			c.View.Group = config.GroupNone
			c.View.Sort = sort
		}), options(nil))
		if got := outline(items)[:2]; !slices.Equal(got, want) {
			t.Errorf("%s: got %v", sort, got)
		}
	}
}

func TestLeavesHiddenServicesOutUnlessTheyAreShown(t *testing.T) {
	hidden := settings(func(c *config.Config) { c.Hidden = []string{web.ID} })
	if slices.Contains(outline(BuildItems(allApps, hidden, options(nil))), web.ID) {
		t.Fatal("hidden service listed")
	}
	if !slices.Contains(outline(BuildItems(allApps, hidden, options(func(o *ListOptions) { o.ShowHidden = true }))), web.ID) {
		t.Fatal("shown hidden service missing")
	}
}

func TestListsOnlyTheAppsTheRunningOnlyCheckAllowsWithoutPresets(t *testing.T) {
	items := BuildItems(allApps, settings(func(c *config.Config) {
		c.Presets.Set("standup", []string{rs.ID})
		c.View.Group = config.GroupNone
	}), options(func(o *ListOptions) { o.Only = func(a apps.App) bool { return a.ID == rs.ID } }))
	assertOutline(t, items, rs.ID)
}

func TestListsAnExpandedPresetsServicesUnderIt(t *testing.T) {
	items := BuildItems(allApps, settings(func(c *config.Config) { c.Presets.Set("standup", []string{rs.ID, gateway.ID}) }),
		options(func(o *ListOptions) { o.Expanded["standup"] = true }))
	var members []string
	for _, i := range items {
		if i.Type == MemberItem {
			members = append(members, i.App.ID)
		}
	}
	if !slices.Equal(members, []string{rs.ID, gateway.ID}) {
		t.Fatalf("got %v", members)
	}
}

func TestListsAComposeFileAsAWholeAfterThePresets(t *testing.T) {
	db, backup := fixtures.App("compose:db", apps.Compose, "docker-compose.yml"), fixtures.App("compose:backup", apps.Compose, "docker-compose.yml")
	backup.Optional = true
	all := []apps.App{web, pg, db, backup}
	expand := options(func(o *ListOptions) { o.Expanded["docker-compose.yml"] = true })
	standup := settings(func(c *config.Config) { c.Presets.Set("standup", []string{web.ID}) })
	items := BuildItems(all, standup, expand)
	if got, want := outline(items)[:6], []string{"# Presets", "* standup", "# Compose files", "* docker-compose.yml", pg.ID, db.ID}; !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if keys := menuKeys(&items[3]); len(keys) != 0 {
		t.Fatalf("a compose file's row offers %v", keys)
	}
	if keys := menuKeys(&items[4]); slices.Contains(keys, "x") {
		t.Fatal("offers to remove a service from a compose file")
	}

	named := settings(func(c *config.Config) { c.Presets.Set("docker-compose.yml", []string{web.ID}) })
	if slices.Contains(outline(BuildItems(all, named, options(nil))), "# Compose files") {
		t.Fatal("a preset with the file's name should take its place")
	}
}

func TestFiltersPresetsAndServicesByNameCaseInsensitively(t *testing.T) {
	items := BuildItems(allApps, settings(func(c *config.Config) {
		c.Presets.Set("standup", []string{rs.ID})
		c.Presets.Set("other", nil)
	}), options(func(o *ListOptions) { o.Filter = "STAND" }))
	assertOutline(t, items, "# Presets", "* standup")
}

var (
	collapsed = Item{Type: PresetItem, Preset: "standup", Apps: []apps.App{rs, gateway}}
	expanded  = Item{Type: PresetItem, Preset: "standup", Apps: []apps.App{rs, gateway}, Expanded: true}
	member    = Item{Type: MemberItem, Preset: "standup", App: gateway}
	service   = Item{Type: AppItem, App: web, Label: "web"}
)

func TestStepRightExpandsThenEntersAPresetAndGoesFromAServiceIntoItsLogs(t *testing.T) {
	cases := []struct {
		item *Item
		want TreeStep
	}{
		{&collapsed, TreeStep{Type: StepExpand, Preset: "standup"}},
		{&expanded, TreeStep{Type: StepSelect, Key: "m:standup:" + rs.ID}},
		{&service, TreeStep{Type: StepFocusLogs}},
		{&member, TreeStep{Type: StepFocusLogs}},
		{&Item{Type: PresetItem, Preset: "empty", Expanded: true}, TreeStep{}},
	}
	for _, c := range cases {
		if got := StepRight(c.item); got != c.want {
			t.Errorf("%s: got %+v", c.item.Key(), got)
		}
	}
}

func TestStepLeftCollapsesAPresetAndClimbsFromAMember(t *testing.T) {
	cases := []struct {
		item *Item
		want TreeStep
	}{
		{&expanded, TreeStep{Type: StepCollapse, Preset: "standup"}},
		{&member, TreeStep{Type: StepSelect, Key: "p:standup"}},
		{&collapsed, TreeStep{}},
		{&service, TreeStep{}},
	}
	for _, c := range cases {
		if got := StepLeft(c.item); got != c.want {
			t.Errorf("%s: got %+v", c.item.Key(), got)
		}
	}
}

func TestStartOrStop(t *testing.T) {
	checkout := Item{Type: PresetItem, Preset: "checkout", Apps: []apps.App{rs, web}}
	webMember := Item{Type: MemberItem, Preset: "checkout", App: web}
	is := func(ids ...string) func(apps.App) bool {
		return func(a apps.App) bool { return slices.Contains(ids, a.ID) }
	}
	none := is()

	cases := []struct {
		name          string
		item          *Item
		running, held func(apps.App) bool
		want          Toggle
	}{
		{"starts a stopped service", &service, none, none, ToggleStart},
		{"starts a stopped member", &webMember, none, none, ToggleStart},
		{"starts a stopped preset", &checkout, none, none, ToggleStart},
		{"stops a running service", &service, is(web.ID), none, ToggleStop},
		{"stops a preset when any of it runs", &checkout, is(rs.ID), none, ToggleStop},
		{"frees a held port", &service, none, is(web.ID), ToggleFreePort},
		{"frees a member's held port", &webMember, none, is(web.ID), ToggleFreePort},
		{"stops rather than frees when it runs itself", &service, is(web.ID), is(web.ID), ToggleStop},
		{"starts a preset even with a member's port held", &checkout, none, is(web.ID), ToggleStart},
		{"does nothing with no selection", nil, none, none, ToggleNothing},
	}
	for _, c := range cases {
		if got := StartOrStop(c.item, c.running, c.held); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
