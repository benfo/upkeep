// Package keeper keeps a project's services running in a background process of their own, so they outlive
// the service list and the terminal it was opened in. The list and the commands reach it through a Client.
package keeper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/logs"
	"upkeep/internal/runner"
)

// ErrNotRunning says no keeper runs for the project.
var ErrNotRunning = errors.New("upkeep isn't running in the background for this project")

// DirVariable names the environment variable that moves the keepers' files, for tests.
const DirVariable = "UPKEEP_STATE_DIR"

// place is where a project's keeper is reached and what it leaves on disk.
type place struct {
	// socket is where the keeper listens; state names what it runs, to find after it died; log has its own errors.
	socket, state, log string
}

// placeOf gives every project its own files, named after its root folder.
func placeOf(root string) place {
	dir := os.Getenv(DirVariable)
	if dir == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			cache = os.TempDir()
		}
		dir = filepath.Join(cache, "upkeep")
	}
	root = filepath.Clean(root)
	if runtime.GOOS == "windows" {
		root = strings.ToLower(root)
	}
	sum := sha256.Sum256([]byte(root))
	// Kept short: a socket's path has little more than 100 characters to fit in.
	base := filepath.Join(dir, hex.EncodeToString(sum[:8]))
	return place{socket: base + ".sock", state: base + ".json", log: base + ".log"}
}

// request is what a client asks of the keeper. One with an ID is answered once it's done.
type request struct {
	ID int `json:",omitempty"`
	Op string
	// Quiet, said with hello, asks for the state only: no log lines, then or later.
	Quiet bool `json:",omitempty"`
	// Apps are the apps to start; Known are the apps they may depend on.
	Apps  []apps.App `json:",omitempty"`
	Known []apps.App `json:",omitempty"`
	App   *apps.App  `json:",omitempty"`
	AppID string     `json:",omitempty"`
	// Env is the environment of whoever asks, which the apps started for them run in.
	Env []string `json:",omitempty"`
	// Name is a mode or a script.
	Name string `json:",omitempty"`
	On   bool   `json:",omitempty"`
	// IDs are the apps whose log lines to drop, up to Through.
	IDs     []string  `json:",omitempty"`
	Through time.Time `json:",omitzero"`
}

const (
	opHello      = "hello"
	opStart      = "start"
	opStopApp    = "stop"
	opQuit       = "quit"
	opWatch      = "watch"
	opWatchAll   = "watchAll"
	opMode       = "mode"
	opRunScript  = "runScript"
	opStopScript = "stopScript"
	opClear      = "clear"
)

// frame is what the keeper sends a client: the answer to a request, or news of the services.
type frame struct {
	// Re is the request answered, with Err when it failed.
	Re      int              `json:",omitempty"`
	Err     string           `json:",omitempty"`
	Welcome *welcome         `json:",omitempty"`
	Event   *event           `json:",omitempty"`
	Snap    *runner.Snapshot `json:",omitempty"`
	// Bye says the keeper is ending on purpose, having stopped everything.
	Bye bool `json:",omitempty"`
}

// welcome answers hello with everything a client needs to show the services as they are.
type welcome struct {
	Version string
	Snap    runner.Snapshot
	Logs    logs.Copy
}

// event is a runner event on its way to a client. The app travels as its id; the client knows the rest.
type event struct {
	Type  string
	AppID string
	At    time.Time
	Data  json.RawMessage
}

var eventTypes = map[string]reflect.Type{}

func init() {
	for _, e := range []runner.Event{
		runner.Starting{}, runner.Output{}, runner.Ready{}, runner.AlreadyRunning{}, runner.Exited{},
		runner.Stopped{}, runner.Blocked{}, runner.ScriptStarted{}, runner.ScriptFinished{},
	} {
		eventTypes[reflect.TypeOf(e).Name()] = reflect.TypeOf(e)
	}
}

func encodeEvent(e runner.Event, at time.Time) *event {
	data, _ := json.Marshal(e)
	return &event{Type: reflect.TypeOf(e).Name(), AppID: e.Subject().ID, At: at, Data: data}
}

// decode rebuilds the event around the app the client knows by that id. It reports false for a kind of
// event this version doesn't know.
func (e *event) decode(app apps.App) (runner.Event, bool) {
	kind, ok := eventTypes[e.Type]
	if !ok {
		return nil, false
	}
	value := reflect.New(kind)
	if err := json.Unmarshal(e.Data, value.Interface()); err != nil {
		return nil, false
	}
	value.Elem().FieldByName("App").Set(reflect.ValueOf(app))
	return value.Elem().Interface().(runner.Event), true
}
