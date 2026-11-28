// Package apps defines the services devx can start, whatever they were discovered from.
package apps

import "strings"

// Kind is where an app was found, which decides how it is started and grouped.
type Kind string

const (
	Dotnet   Kind = "dotnet"
	Node     Kind = "node"
	Compose  Kind = "compose"
	Procfile Kind = "procfile"
	Custom   Kind = "custom"
)

// Kinds lists every kind in the order they are shown.
var Kinds = []Kind{Dotnet, Node, Compose, Procfile, Custom}

var labels = map[Kind]string{
	Dotnet:   ".NET",
	Node:     "Node",
	Compose:  "Compose",
	Procfile: "Procfile",
	Custom:   "Custom",
}

// Label is the kind's display name.
func (k Kind) Label() string { return labels[k] }

// Shell reports whether the kind's command is one line of shell, as written in a Procfile or .devx.json.
func (k Kind) Shell() bool { return k == Procfile || k == Custom }

// App is one service devx can start.
type App struct {
	ID   string
	Kind Kind
	Name string
	// Source is the repo-relative path of the file the app was found in.
	Source string
	Cwd    string
	// Port is known up front for .NET and compose apps, 0 when unknown; Node apps announce theirs in their output.
	Port         int
	Command      []string
	WatchCommand []string
	// DependsOn names apps that must be ready before this one starts; they're started too if they aren't running.
	DependsOn []string
	// Restart starts the app again after a crash, waiting longer each time.
	Restart bool
	// Watch runs the watch command, such as dotnet watch, even without --watch.
	Watch bool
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
