// Package apps defines the services upkeep can start, whatever they were discovered from.
package apps

import (
	"slices"
	"strings"
)

// Kind is where an app was found, which decides how it is started and grouped.
type Kind string

const (
	Dotnet   Kind = "dotnet"
	Node     Kind = "node"
	Compose  Kind = "compose"
	Docker   Kind = "docker"
	Procfile Kind = "procfile"
	Custom   Kind = "custom"
)

// Kinds lists every kind in the order they are shown.
var Kinds = []Kind{Dotnet, Node, Compose, Docker, Procfile, Custom}

var labels = map[Kind]string{
	Dotnet:   ".NET",
	Node:     "Node",
	Compose:  "Compose",
	Docker:   "Dockerfile",
	Procfile: "Procfile",
	Custom:   "Custom",
}

// Label is the kind's display name.
func (k Kind) Label() string { return labels[k] }

// Shell reports whether the kind's command is one line of shell, as written in a Procfile or .upkeep.json.
func (k Kind) Shell() bool { return k == Procfile || k == Custom }

// App is one service upkeep can start.
type App struct {
	ID   string
	Kind Kind
	Name string
	// Source is the repo-relative path of the file the app was found in.
	Source string
	Cwd    string
	// Port is known up front for .NET, compose and Dockerfile apps, 0 when unknown; Node apps announce theirs in their output.
	Port         int
	Command      []string
	WatchCommand []string
	// DependsOn names apps that must be ready before this one starts; they're started too if they aren't running.
	DependsOn []string
	// Brings names the compose services docker compose starts along with this one, by its depends_on.
	// Compose sees to their order itself, so they count as started with the app rather than as waited for.
	Brings []string
	// Optional marks a compose service behind a profile that isn't active, which docker compose up leaves out.
	Optional bool
	// Watch runs the watch command, such as dotnet watch, even without --watch.
	Watch bool
	// Env holds NAME=value pairs set on the app's process, over any .env files the app reads itself.
	Env []string
	// Terminal is the environment of the terminal the app was started from, under its own Env,
	// when that isn't the environment of the process running it.
	Terminal []string
	// Modes are named ways to run the app; Mode is the one chosen, and the first is used when it names none.
	Modes []Mode
	Mode  string
	// Scripts are one-off commands run in the app's folder, such as a package's build or lint script.
	Scripts []Script
	// Image is set for Dockerfile apps, which are run from it rather than from Command.
	Image *Image
}

// Script is a one-off command an app offers beside the one that runs it.
type Script struct {
	Name    string
	Command []string
}

// ScriptNamed finds the app's script by name.
func (a *App) ScriptNamed(name string) (Script, bool) {
	for _, s := range a.Scripts {
		if s.Name == name {
			return s, true
		}
	}
	return Script{}, false
}

// ComposeBase is the app's docker compose command up to its files, to run other compose subcommands on the same project.
// It is nil for apps that aren't compose services.
func (a *App) ComposeBase() []string {
	up := slices.Index(a.Command, "up")
	if a.Kind != Compose || up < 0 {
		return nil
	}
	return slices.Clone(a.Command[:up])
}

// ShortName drops the "dotnet:"-style kind prefix from an id; list headers already say it.
func ShortName(id string) string {
	return id[strings.Index(id, ":")+1:]
}

// Short is the app's id without its kind prefix.
func (a *App) Short() string { return ShortName(a.ID) }

// CompareText orders text the way people read lists: case-insensitively, then by case for a stable order.
func CompareText(a, b string) int {
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
