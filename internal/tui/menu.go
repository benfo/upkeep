package tui

import (
	"fmt"

	"devx/internal/apps"
	"devx/internal/textfmt"
)

// MenuEntry is a one-key choice in a menu, with its current state beside it where it has one.
type MenuEntry struct {
	Key   string
	Label string
	Value string
	Run   func()
}

// MenuState is how the selected service is set up now, so the menu can show each setting's state.
type MenuState struct {
	Restarts func(apps.App) bool
	Watches  func(apps.App) bool
	Hidden   func(apps.App) bool
	Running  int
}

// MenuActions are what the selection menu's entries do.
type MenuActions struct {
	ToggleRestart    func(apps.App)
	ToggleWatch      func(apps.App)
	ToggleHidden     func(apps.App)
	AddToPreset      func(apps.App)
	RemoveFromPreset func(preset string, app apps.App)
	RenamePreset     func(name string)
	DeletePreset     func(name string)
	NewPreset        func()
}

// SelectionMenu is what m offers for the selected row: its settings, and the preset actions that apply to it.
func SelectionMenu(item *Item, state MenuState, actions MenuActions) []MenuEntry {
	if item == nil {
		return nil
	}
	newPreset := MenuEntry{Key: "n", Label: "new preset from everything running", Value: fmt.Sprintf("%d running", state.Running), Run: actions.NewPreset}
	if item.Type == PresetItem {
		name := item.Preset
		return []MenuEntry{
			{Key: "r", Label: "rename", Run: func() { actions.RenamePreset(name) }},
			{Key: "d", Label: "delete", Value: "asks first", Run: func() { actions.DeletePreset(name) }},
			newPreset,
		}
	}

	app := item.App
	entries := []MenuEntry{
		{Key: "a", Label: "auto-restart after a crash", Value: textfmt.OnOff(state.Restarts(app)), Run: func() { actions.ToggleRestart(app) }},
	}
	if app.WatchCommand != nil {
		entries = append(entries, MenuEntry{Key: "w", Label: "dotnet watch", Value: textfmt.OnOff(state.Watches(app)), Run: func() { actions.ToggleWatch(app) }})
	}
	entries = append(entries,
		MenuEntry{Key: "h", Label: "hidden from the list", Value: textfmt.OnOff(state.Hidden(app)), Run: func() { actions.ToggleHidden(app) }},
		MenuEntry{Key: "p", Label: "add to a preset", Run: func() { actions.AddToPreset(app) }},
	)
	if item.Type == MemberItem {
		preset := item.Preset
		entries = append(entries, MenuEntry{Key: "x", Label: "remove from " + preset, Run: func() { actions.RemoveFromPreset(preset, app) }})
	}
	return append(entries, newPreset)
}
