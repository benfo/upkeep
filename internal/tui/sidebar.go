package tui

import (
	"cmp"
	"slices"
	"strings"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/runner"
)

// ItemType is what a row of the service list shows.
type ItemType int

const (
	HeaderItem ItemType = iota
	PresetItem
	// MemberItem is one of an expanded preset's apps, listed under it.
	MemberItem
	AppItem
)

// Item is a row of the service list.
type Item struct {
	Type ItemType
	// Label is a header's text, or an app row's name without what its header already says.
	Label string
	// Preset names the preset of a preset or member row.
	Preset string
	// ComposeFile marks a preset row, and its members', as a compose file's: named after it and not the user's to change.
	ComposeFile bool
	Expanded    bool
	// Apps are a preset's apps; App is a member's or app row's.
	Apps []apps.App
	App  apps.App
}

// Key identifies the row across rebuilds, so the selection stays put when rows move.
func (i *Item) Key() string {
	switch i.Type {
	case HeaderItem:
		return "h:" + i.Label
	case PresetItem:
		return "p:" + i.Preset
	case MemberItem:
		return "m:" + i.Preset + ":" + i.App.ID
	default:
		return i.App.ID
	}
}

func presetKey(name string) string              { return "p:" + name }
func memberKey(preset string, id string) string { return "m:" + preset + ":" + id }

// Targets are the apps an action on the row affects: a preset's apps, or the row's app.
func (i *Item) Targets() []apps.App {
	switch {
	case i == nil:
		return nil
	case i.Type == PresetItem:
		return i.Apps
	default:
		return []apps.App{i.App}
	}
}

// Service is the row's single app, or nil for a preset.
func (i *Item) Service() *apps.App {
	if i == nil || i.Type == PresetItem || i.Type == HeaderItem {
		return nil
	}
	return &i.App
}

// ListOptions are the list's settings that aren't saved in .upkeep.json.
type ListOptions struct {
	Filter     string
	ShowHidden bool
	Expanded   map[string]bool
	// Only, when set, lists just the apps it allows and leaves presets out.
	Only    func(apps.App) bool
	StateOf func(id string) (runner.State, bool)
}

var statusGroups = []string{"Exited", "Blocked", "Running", "Stopped", "Not started"}

func statusGroup(state runner.State, known bool) string {
	switch {
	case !known:
		return "Not started"
	case state.Status == runner.StatusExited:
		return "Exited"
	case state.Status == runner.StatusBlocked:
		return "Blocked"
	case state.Active():
		return "Running"
	default:
		return "Stopped"
	}
}

// folderOf is where projects sit, one folder below their group (backend/Platform.Api/<project>);
// compose and Procfile services sit in their file's folder.
func folderOf(app apps.App) string {
	if app.Kind == apps.Custom {
		return "custom"
	}
	levels := 2
	if app.Kind == apps.Compose || app.Kind == apps.Procfile {
		levels = 1
	}
	parts := strings.Split(app.Source, "/")
	if folder := strings.Join(parts[:max(len(parts)-levels, 0)], "/"); folder != "" {
		return folder
	}
	return "repo root"
}

func groupOf(app apps.App, group config.Grouping, options ListOptions) string {
	switch group {
	case config.GroupFolder:
		return folderOf(app)
	case config.GroupKind:
		return app.Kind.Label()
	case config.GroupStatus:
		return statusGroup(options.StateOf(app.ID))
	default:
		return ""
	}
}

func groupOrder(group config.Grouping, labels []string) []string {
	present := func(order []string) []string {
		return slices.DeleteFunc(slices.Clone(order), func(l string) bool { return !slices.Contains(labels, l) })
	}
	switch group {
	case config.GroupKind:
		var order []string
		for _, kind := range apps.Kinds {
			order = append(order, kind.Label())
		}
		return present(order)
	case config.GroupStatus:
		return present(statusGroups)
	default:
		sorted := slices.Clone(labels)
		slices.SortFunc(sorted, apps.CompareText)
		return sorted
	}
}

func compareApps(sort config.Sorting, usage map[string]config.Usage, options ListOptions) func(a, b apps.App) int {
	byName := func(a, b apps.App) int { return apps.CompareText(a.Short(), b.Short()) }
	statusRank := func(app apps.App) int { return slices.Index(statusGroups, statusGroup(options.StateOf(app.ID))) }
	return func(a, b apps.App) int {
		switch sort {
		case config.SortRecent:
			return cmp.Or(cmp.Compare(usage[b.ID].LastStarted, usage[a.ID].LastStarted), byName(a, b))
		case config.SortUsed:
			return cmp.Or(cmp.Compare(usage[b.ID].Starts, usage[a.ID].Starts), byName(a, b))
		case config.SortStatus:
			return cmp.Or(cmp.Compare(statusRank(a), statusRank(b)), byName(a, b))
		default:
			return byName(a, b)
		}
	}
}

// composeFiles are the compose files to list; a preset with a file's name takes its place, as it does for up start.
func composeFiles(all []apps.App, settings *config.Config) []apps.ComposeFile {
	return slices.DeleteFunc(apps.ComposeFiles(all), func(f apps.ComposeFile) bool { return settings.Presets.Has(f.Name) })
}

// BuildItems lays out the list: presets first, then compose files as a whole, then the apps grouped and sorted as the view says.
func BuildItems(all []apps.App, settings *config.Config, options ListOptions) []Item {
	matches := func(text string) bool {
		return strings.Contains(strings.ToLower(text), strings.ToLower(options.Filter))
	}
	byID := map[string]apps.App{}
	for _, app := range all {
		byID[app.ID] = app
	}
	var items []Item

	if options.Only == nil {
		var presets []string
		for _, name := range settings.Presets.Names() {
			if matches(name) {
				presets = append(presets, name)
			}
		}
		if len(presets) > 0 {
			items = append(items, Item{Type: HeaderItem, Label: "Presets"})
		}
		addPreset := func(name string, members []apps.App, composeFile bool) {
			expanded := options.Expanded[name]
			items = append(items, Item{Type: PresetItem, Preset: name, Apps: members, Expanded: expanded, ComposeFile: composeFile})
			if expanded {
				for _, app := range members {
					items = append(items, Item{Type: MemberItem, Preset: name, App: app, ComposeFile: composeFile})
				}
			}
		}
		for _, name := range presets {
			ids, _ := settings.Presets.Get(name)
			var members []apps.App
			for _, id := range ids {
				if app, ok := byID[id]; ok {
					members = append(members, app)
				}
			}
			addPreset(name, members, false)
		}

		files := composeFiles(all, settings)
		files = slices.DeleteFunc(files, func(f apps.ComposeFile) bool { return !matches(f.Name) })
		if len(files) > 0 {
			items = append(items, Item{Type: HeaderItem, Label: "Compose files"})
		}
		for _, file := range files {
			addPreset(file.Name, file.Apps, true)
		}
	}

	view := settings.View
	listed := slices.DeleteFunc(slices.Clone(all), func(a apps.App) bool {
		return !matches(a.ID) || (!options.ShowHidden && settings.IsHidden(a.ID)) || (options.Only != nil && !options.Only(a))
	})
	slices.SortStableFunc(listed, compareApps(view.Sort, settings.Usage, options))

	groups := map[string][]apps.App{}
	var labels []string
	for _, app := range listed {
		label := groupOf(app, view.Group, options)
		if _, seen := groups[label]; !seen {
			labels = append(labels, label)
		}
		groups[label] = append(groups[label], app)
	}
	for _, label := range groupOrder(view.Group, labels) {
		if label != "" {
			items = append(items, Item{Type: HeaderItem, Label: label})
		}
		for _, app := range groups[label] {
			name := app.Short()
			if view.Group == config.GroupFolder {
				name = app.Name
			}
			items = append(items, Item{Type: AppItem, App: app, Label: name})
		}
	}
	return items
}

// VisibleWindow is the slice of the list that fits, scrolled so the selected row stays in view.
func VisibleWindow(items []Item, selected int, height int) (rows []Item, start int) {
	start = min(max(selected-height/2, 0), max(len(items)-height, 0))
	return items[start:min(start+height, len(items))], start
}

// StepType is what → or ← does to the list.
type StepType int

const (
	StepNone StepType = iota
	StepExpand
	StepCollapse
	StepSelect
	StepFocusLogs
)

// TreeStep is → or ← acting on the list the way a file tree works: right goes deeper, left backs out.
type TreeStep struct {
	Type StepType
	// Preset to expand or collapse; Key of the row to select.
	Preset, Key string
}

// StepRight expands a collapsed preset, enters an expanded one, and goes on from a service into its logs.
func StepRight(item *Item) TreeStep {
	switch {
	case item == nil:
		return TreeStep{}
	case item.Type != PresetItem:
		return TreeStep{Type: StepFocusLogs}
	case !item.Expanded:
		return TreeStep{Type: StepExpand, Preset: item.Preset}
	case len(item.Apps) > 0:
		return TreeStep{Type: StepSelect, Key: memberKey(item.Preset, item.Apps[0].ID)}
	default:
		return TreeStep{}
	}
}

// StepLeft collapses an expanded preset and climbs from a member to its preset.
func StepLeft(item *Item) TreeStep {
	switch {
	case item == nil:
		return TreeStep{}
	case item.Type == PresetItem && item.Expanded:
		return TreeStep{Type: StepCollapse, Preset: item.Preset}
	case item.Type == MemberItem:
		return TreeStep{Type: StepSelect, Key: presetKey(item.Preset)}
	default:
		return TreeStep{}
	}
}

// Toggle is what s does to the selection.
type Toggle int

const (
	ToggleNothing Toggle = iota
	ToggleStart
	ToggleStop
	ToggleFreePort
)

// StartOrStop stops the selection if anything in it runs, otherwise starts it.
// A stopped service whose port another process holds offers to free the port instead, since starting would fail.
func StartOrStop(item *Item, running func(apps.App) bool, portHeld func(apps.App) bool) Toggle {
	targets := item.Targets()
	switch {
	case len(targets) == 0:
		return ToggleNothing
	case slices.ContainsFunc(targets, running):
		return ToggleStop
	case item.Type != PresetItem && portHeld(targets[0]):
		return ToggleFreePort
	default:
		return ToggleStart
	}
}
