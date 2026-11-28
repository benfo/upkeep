// Package config reads and writes .devx.json, the per-repo settings devx keeps beside the code.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"devx/internal/apps"
	"devx/internal/jsonc"
)

// File is the config's name in the repo root.
const File = ".devx.json"

// CustomApp is a service written into .devx.json by hand.
type CustomApp struct {
	ID      string `json:"id"`
	Command string `json:"command"`
	Cwd     string `json:"cwd,omitempty"`
	Port    int    `json:"port,omitempty"`
}

// Override changes a discovered app. Unset fields leave the app as discovered.
type Override struct {
	LaunchProfile string   `json:"launchProfile,omitempty"`
	Port          int      `json:"port,omitempty"`
	DependsOn     []string `json:"dependsOn,omitempty"`
	Restart       *bool    `json:"restart,omitempty"`
	Watch         *bool    `json:"watch,omitempty"`
}

func (o Override) empty() bool {
	return o.LaunchProfile == "" && o.Port == 0 && o.DependsOn == nil && o.Restart == nil && o.Watch == nil
}

// Usage counts starts per app, for the recently used and most used sort orders.
type Usage struct {
	LastStarted int64 `json:"lastStarted"`
	Starts      int   `json:"starts"`
}

// Config is everything .devx.json holds.
type Config struct {
	Presets   Presets             `json:"presets"`
	Custom    []CustomApp         `json:"custom"`
	Overrides map[string]Override `json:"overrides"`
	// Hidden lists app ids left out of the service list unless hidden apps are shown.
	Hidden []string `json:"hidden"`
	// LastSession lists the app ids that were running the last time devx quit with something running.
	LastSession []string `json:"lastSession"`
	// RestoreLastSession makes a plain `devx start` also start LastSession.
	RestoreLastSession bool             `json:"restoreLastSession"`
	View               View             `json:"view"`
	Usage              map[string]Usage `json:"usage"`
}

// Default is the config devx uses when a repo has no .devx.json.
func Default() Config {
	return Config{
		Custom:      []CustomApp{},
		Overrides:   map[string]Override{},
		Hidden:      []string{},
		LastSession: []string{},
		View:        DefaultView(),
		Usage:       map[string]Usage{},
	}
}

// Load reads the repo's .devx.json, keeping defaults for anything it leaves out.
func Load(root string) (Config, error) {
	config := Default()
	data, err := os.ReadFile(filepath.Join(root, File))
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, err
	}
	if err := jsonc.Unmarshal(data, &config); err != nil {
		return Default(), err
	}
	config.fillNils()
	return config, nil
}

// Save writes the config as indented JSON.
func Save(root string, config Config) error {
	config.fillNils()
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, File), buf.Bytes(), 0o644)
}

// fillNils turns missing lists and maps into empty ones, so they are written as [] and {} rather than null.
func (c *Config) fillNils() {
	if c.Custom == nil {
		c.Custom = []CustomApp{}
	}
	if c.Overrides == nil {
		c.Overrides = map[string]Override{}
	}
	if c.Hidden == nil {
		c.Hidden = []string{}
	}
	if c.LastSession == nil {
		c.LastSession = []string{}
	}
	if c.Usage == nil {
		c.Usage = map[string]Usage{}
	}
}

// Clone copies the config deeply, so a copy can be saved while the original keeps changing.
func (c Config) Clone() Config {
	clone := c
	clone.Presets = c.Presets.Clone()
	clone.Custom = slices.Clone(c.Custom)
	clone.Hidden = slices.Clone(c.Hidden)
	clone.LastSession = slices.Clone(c.LastSession)
	clone.Overrides = make(map[string]Override, len(c.Overrides))
	for id, o := range c.Overrides {
		o.DependsOn = slices.Clone(o.DependsOn)
		clone.Overrides[id] = o
	}
	clone.Usage = make(map[string]Usage, len(c.Usage))
	for id, u := range c.Usage {
		clone.Usage[id] = u
	}
	return clone
}

// IsHidden reports whether the app is left out of the list.
func (c *Config) IsHidden(id string) bool { return slices.Contains(c.Hidden, id) }

// SetHidden hides the app or brings it back.
func (c *Config) SetHidden(id string, hidden bool) {
	c.Hidden = slices.DeleteFunc(c.Hidden, func(h string) bool { return h == id })
	if hidden {
		c.Hidden = append(c.Hidden, id)
	}
}

// SetSwitch saves an on/off override such as restart or watch as true, or leaves it out when off,
// dropping an override that ends up empty.
func (c *Config) SetSwitch(id string, field func(*Override) **bool, on bool) {
	override := c.Overrides[id]
	if on {
		yes := true
		*field(&override) = &yes
	} else {
		*field(&override) = nil
	}
	if override.empty() {
		delete(c.Overrides, id)
	} else {
		c.Overrides[id] = override
	}
}

// RestartField and WatchField pick the switch SetSwitch changes.
func RestartField(o *Override) **bool { return &o.Restart }
func WatchField(o *Override) **bool   { return &o.Watch }

// RecordStart counts a start for the recently used and most used sort orders.
func (c *Config) RecordStart(id string, now int64) {
	usage := c.Usage[id]
	c.Usage[id] = Usage{LastStarted: now, Starts: usage.Starts + 1}
}

// CustomApps turns the hand-written entries into apps.
func CustomApps(root string, config Config) []apps.App {
	result := make([]apps.App, 0, len(config.Custom))
	for _, c := range config.Custom {
		cwd := c.Cwd
		if cwd == "" {
			cwd = "."
		}
		result = append(result, apps.App{
			ID:      c.ID,
			Kind:    apps.Custom,
			Name:    c.ID,
			Source:  File,
			Cwd:     filepath.Join(root, cwd),
			Port:    c.Port,
			Command: []string{c.Command},
		})
	}
	return result
}

// ApplyOverrides changes each app as its override says.
func ApplyOverrides(list []apps.App, config Config) []apps.App {
	result := make([]apps.App, len(list))
	for i, app := range list {
		result[i] = app
		override, ok := config.Overrides[app.ID]
		if !ok {
			continue
		}
		changed := &result[i]
		if override.Port != 0 {
			changed.Port = override.Port
		}
		changed.Command = withLaunchProfile(app.Command, override.LaunchProfile)
		changed.WatchCommand = withLaunchProfile(app.WatchCommand, override.LaunchProfile)
		if override.DependsOn != nil {
			changed.DependsOn = override.DependsOn
		}
		if override.Restart != nil {
			changed.Restart = *override.Restart
		}
		if override.Watch != nil {
			changed.Watch = *override.Watch
		}
	}
	return result
}

func withLaunchProfile(command []string, profile string) []string {
	if command == nil || profile == "" {
		return command
	}
	index := slices.Index(command, "--launch-profile")
	if index == -1 || index+1 >= len(command) {
		return append(slices.Clone(command), "--launch-profile", profile)
	}
	changed := slices.Clone(command)
	changed[index+1] = profile
	return changed
}
