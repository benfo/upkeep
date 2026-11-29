package tui

import (
	"slices"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/textfmt"
)

// Creating, renaming and changing presets, each saved in .upkeep.json as it happens.

func (m *Model) runningIDs() []string {
	var ids []string
	for _, app := range m.project.Apps {
		if m.runner.Active(app.ID) {
			ids = append(ids, app.ID)
		}
	}
	return ids
}

func (m *Model) savePreset(name string) {
	ids := m.runningIDs()
	m.updateConfig(func(c *config.Config) { c.Presets.Set(name, ids) })
	m.noticef("Saved preset %s with %s", name, textfmt.Plural(len(ids), "service"))
}

// newPreset asks for a name and saves everything running under it.
func (m *Model) newPreset() {
	running := len(m.runningIDs())
	if running == 0 {
		m.showNotice("Nothing is running to save as a preset")
		return
	}
	m.openPrompt(&prompt{
		label: "New preset from " + textfmt.Plural(running, "running service") + ": ",
		hint: func(name string) string {
			if m.config.Presets.Has(name) {
				return "exists; you'll be asked before it's replaced"
			}
			return ""
		},
		submit: func(name string) {
			if !m.config.Presets.Has(name) {
				m.savePreset(name)
				return
			}
			m.ask("Replace preset "+name+"?", func() { m.savePreset(name) })
		},
	})
}

func (m *Model) inPreset(name string, app apps.App) bool {
	ids, _ := m.config.Presets.Get(name)
	return slices.Contains(ids, app.ID)
}

// addToPreset asks which preset to add the app to, offering the ones it isn't in, or a new name.
func (m *Model) addToPreset(app apps.App) {
	name := app.Short()
	var choices []string
	for _, preset := range m.config.Presets.Names() {
		if !m.inPreset(preset, app) {
			choices = append(choices, preset)
		}
	}
	m.openPrompt(&prompt{
		label:   "Add " + name + " to preset: ",
		choices: choices,
		hint: func(preset string) string {
			switch {
			case preset == "":
				return "type a name for a new preset"
			case !m.config.Presets.Has(preset):
				return "creates preset " + preset
			case m.inPreset(preset, app):
				return "already in it"
			default:
				return ""
			}
		},
		submit: func(preset string) {
			if m.inPreset(preset, app) {
				m.noticef("%s is already in %s", name, preset)
				return
			}
			m.updateConfig(func(c *config.Config) {
				ids, _ := c.Presets.Get(preset)
				c.Presets.Set(preset, append(slices.Clone(ids), app.ID))
			})
			m.noticef("Added %s to %s", name, preset)
		},
	})
}

func (m *Model) removeFromPreset(preset string, app apps.App) {
	m.updateConfig(func(c *config.Config) {
		ids, _ := c.Presets.Get(preset)
		c.Presets.Set(preset, slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == app.ID }))
	})
	m.noticef("Removed %s from %s · m adds it back", app.Short(), preset)
}

func (m *Model) renamePreset(from string) {
	m.openPrompt(&prompt{
		label: "Rename " + from + " to: ",
		text:  from,
		hint: func(name string) string {
			if name != from && m.config.Presets.Has(name) {
				return "that name is taken"
			}
			return ""
		},
		submit: func(name string) {
			if name == from {
				return
			}
			if m.config.Presets.Has(name) {
				m.noticef("A preset called %s already exists", name)
				return
			}
			m.updateConfig(func(c *config.Config) { c.Presets.Rename(from, name) })
			if m.list.expanded[from] {
				delete(m.list.expanded, from)
				m.list.expanded[name] = true
			}
			m.list.selectedKey = presetKey(name)
			m.noticef("Renamed %s to %s", from, name)
		},
	})
}

func (m *Model) deletePreset(name string) {
	m.ask("Delete preset "+name+"?", func() {
		m.updateConfig(func(c *config.Config) { c.Presets.Delete(name) })
		m.noticef("Deleted preset %s", name)
	})
}
