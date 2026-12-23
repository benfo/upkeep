package tui

import (
	"upkeep/internal/apps"
	"upkeep/internal/textfmt"
)

// MenuEntry is a one-key choice in a menu, with its current state beside it where it has one.
// Section is the heading it sits under; entries of a section are kept together.
type MenuEntry struct {
	Section string
	Key     string
	Label   string
	Value   string
	Run     func()
}

// MenuState is how the selected service is set up now, so the menu can show each setting's state.
type MenuState struct {
	Watches func(apps.App) bool
	Hidden  func(apps.App) bool
	// Mode is the name of the mode the app starts in, empty when it has none.
	Mode func(apps.App) string
}

// MenuActions are what the selection menu's entries do.
type MenuActions struct {
	ToggleWatch      func(apps.App)
	NextMode         func(apps.App)
	PickScript       func(apps.App)
	ToggleHidden     func(apps.App)
	AddToPreset      func(apps.App)
	RemoveFromPreset func(preset string, app apps.App)
	RenamePreset     func(name string)
	DeletePreset     func(name string)
}

// SelectionMenu is what m offers: only things about the selected row.
// A service gets its settings and its presets; a preset gets renamed or deleted. A compose file has nothing to change.
func SelectionMenu(item *Item, state MenuState, actions MenuActions) []MenuEntry {
	if item == nil {
		return nil
	}
	if item.Type == PresetItem && item.ComposeFile {
		return nil
	}
	if item.Type == PresetItem {
		name := item.Preset
		return []MenuEntry{
			{Section: "Preset", Key: "r", Label: "rename", Run: func() { actions.RenamePreset(name) }},
			{Section: "Preset", Key: "d", Label: "delete", Value: "asks first", Run: func() { actions.DeletePreset(name) }},
		}
	}

	app := item.App
	var entries []MenuEntry
	if len(app.Modes) > 0 {
		entries = append(entries, MenuEntry{Section: "Service", Key: "v", Label: "mode", Value: state.Mode(app), Run: func() { actions.NextMode(app) }})
	}
	if len(app.Scripts) > 0 {
		entries = append(entries, MenuEntry{Section: "Service", Key: "g", Label: "run a script", Value: textfmt.Plural(len(app.Scripts), "script"), Run: func() { actions.PickScript(app) }})
	}
	if app.WatchCommand != nil {
		entries = append(entries, MenuEntry{Section: "Service", Key: "w", Label: "dotnet watch", Value: textfmt.OnOff(state.Watches(app)), Run: func() { actions.ToggleWatch(app) }})
	}
	entries = append(entries,
		MenuEntry{Section: "Service", Key: "h", Label: "hidden from the list", Value: textfmt.OnOff(state.Hidden(app)), Run: func() { actions.ToggleHidden(app) }},
		MenuEntry{Section: "Presets", Key: "p", Label: "add to a preset", Run: func() { actions.AddToPreset(app) }},
	)
	if item.Type == MemberItem && !item.ComposeFile {
		preset := item.Preset
		entries = append(entries, MenuEntry{Section: "Presets", Key: "x", Label: "remove from " + preset, Run: func() { actions.RemoveFromPreset(preset, app) }})
	}
	return entries
}
