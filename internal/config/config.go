// Package config reads and writes .upkeep.json, the per-repo settings upkeep keeps beside the code.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"upkeep/internal/apps"
	"upkeep/internal/jsonc"
)

// File is the config's name in the repo root.
const File = ".upkeep.json"

// CustomApp is a service written into .upkeep.json by hand.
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
	Watch         *bool    `json:"watch,omitempty"`
	// Env is set on the app's process on every start.
	Env map[string]string `json:"env,omitempty"`
	// Modes are named ways to run the app, in the order the menu cycles through them; Mode is the chosen one.
	Modes []ModeConfig `json:"modes,omitempty"`
	Mode  string       `json:"mode,omitempty"`
}

// ModeConfig is one of an app's modes as written in .upkeep.json.
type ModeConfig struct {
	Name      string            `json:"name"`
	Env       map[string]string `json:"env,omitempty"`
	DependsOn []string          `json:"dependsOn,omitempty"`
}

func (o Override) empty() bool {
	return o.LaunchProfile == "" && o.Port == 0 && o.DependsOn == nil && o.Watch == nil &&
		o.Env == nil && o.Modes == nil && o.Mode == ""
}

// clone copies the override deeply.
func (o Override) clone() Override {
	o.DependsOn = slices.Clone(o.DependsOn)
	o.Env = maps.Clone(o.Env)
	o.Modes = slices.Clone(o.Modes)
	for i, mode := range o.Modes {
		o.Modes[i].Env = maps.Clone(mode.Env)
		o.Modes[i].DependsOn = slices.Clone(mode.DependsOn)
	}
	return o
}

// Usage counts starts per app, for the recently used and most used sort orders.
type Usage struct {
	LastStarted int64 `json:"lastStarted"`
	Starts      int   `json:"starts"`
}

// Config is everything .upkeep.json holds.
type Config struct {
	// Schema points editors at upkeep.schema.json; upkeep sets it when the file is opened from upkeep.
	Schema    string              `json:"$schema,omitempty"`
	Presets   Presets             `json:"presets"`
	Custom    []CustomApp         `json:"custom"`
	Overrides map[string]Override `json:"overrides"`
	// Hidden lists app ids left out of the service list unless hidden apps are shown.
	Hidden []string `json:"hidden"`
	// LastSession lists the app ids that were running the last time upkeep quit with something running.
	LastSession []string `json:"lastSession"`
	// RestoreLastSession makes `up` and `up start` also start LastSession.
	RestoreLastSession bool             `json:"restoreLastSession"`
	View               View             `json:"view"`
	Usage              map[string]Usage `json:"usage"`
}

// Default is the config upkeep uses when a repo has no .upkeep.json.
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

// Path is where the repo's .upkeep.json is.
func Path(root string) string { return filepath.Join(root, File) }

// Load reads the repo's .upkeep.json, keeping defaults for anything it leaves out.
func Load(root string) (Config, error) {
	data, err := readFile(root)
	if err != nil {
		return Default(), err
	}
	return parse(data)
}

// readFile returns the file's content, nil when there is no file.
func readFile(root string) ([]byte, error) {
	data, err := os.ReadFile(Path(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// parse reads a config from the file's content, keeping defaults for anything it leaves out; no content is the defaults.
func parse(data []byte) (Config, error) {
	config := Default()
	if data == nil {
		return config, nil
	}
	if err := jsonc.Unmarshal(data, &config); err != nil {
		return Default(), err
	}
	config.fillNils()
	return config, nil
}

// Save writes the config as indented JSON.
func Save(root string, config Config) error {
	data, err := encode(config)
	if err != nil {
		return err
	}
	return os.WriteFile(Path(root), data, 0o644)
}

func encode(config Config) ([]byte, error) {
	config.fillNils()
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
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
		clone.Overrides[id] = o.clone()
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

// SetSwitch saves an on/off override such as watch as true, or leaves it out when off.
func (c *Config) SetSwitch(id string, field func(*Override) **bool, on bool) {
	c.changeOverride(id, func(o *Override) {
		*field(o) = nil
		if on {
			yes := true
			*field(o) = &yes
		}
	})
}

// SetMode saves the app's chosen mode.
func (c *Config) SetMode(id, mode string) {
	c.changeOverride(id, func(o *Override) { o.Mode = mode })
}

// changeOverride changes the app's override, dropping it when it ends up empty.
func (c *Config) changeOverride(id string, change func(*Override)) {
	override := c.Overrides[id]
	change(&override)
	if override.empty() {
		delete(c.Overrides, id)
	} else {
		c.Overrides[id] = override
	}
}

// WatchField picks the switch SetSwitch changes.
func WatchField(o *Override) **bool { return &o.Watch }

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
		if override.Watch != nil {
			changed.Watch = *override.Watch
		}
		changed.Env = envList(override.Env)
		changed.Modes = nil
		for _, mode := range override.Modes {
			changed.Modes = append(changed.Modes, apps.Mode{Name: mode.Name, Env: envList(mode.Env), DependsOn: slices.Clone(mode.DependsOn)})
		}
		changed.Mode = override.Mode
	}
	return result
}

// envList turns variables into NAME=value pairs, sorted so a process always gets them in the same order.
func envList(env map[string]string) []string {
	var list []string
	for _, name := range slices.Sorted(maps.Keys(env)) {
		list = append(list, name+"="+env[name])
	}
	return list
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
