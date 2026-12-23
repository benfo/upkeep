package apps

import (
	"fmt"
	"strings"
)

// Image is how a Dockerfile's image is built and run.
type Image struct {
	// Name names both the image and the container, so the container can be found and stopped by it.
	Name string
	// File is the Dockerfile's name in the app's folder, which is what the image is built from.
	File string
	// Ports are the TCP ports the image exposes; the app's port on the host goes to the first.
	Ports []int
}

// ImageLine is the shell line that builds the app's image and then runs it, for an app with a Dockerfile.
// The container gets the app's own env in the mode by name only: the values are read from the environment
// the line runs in, which keeps them out of the process list.
func (a *App) ImageLine(mode string) string {
	run := []string{"docker run --rm --init --name", a.Image.Name}
	for i, container := range a.publishedPorts() {
		host := container
		if i == 0 {
			host = a.Port
		}
		// Only this machine can reach it, as with most dev servers.
		run = append(run, fmt.Sprintf("-p 127.0.0.1:%d:%d", host, container))
	}
	seen := map[string]bool{}
	for _, pair := range a.OwnEnvIn(mode) {
		if name, _, _ := strings.Cut(pair, "="); !seen[name] {
			seen[name] = true
			run = append(run, "-e", name)
		}
	}
	return fmt.Sprintf(`docker build -t %s -f "%s" . && %s %s`, a.Image.Name, a.Image.File, strings.Join(run, " "), a.Image.Name)
}

// publishedPorts are the container's ports to publish: those the image exposes, or the app's own port when a
// Dockerfile exposes none and the port was set in .upkeep.json.
func (a *App) publishedPorts() []int {
	if len(a.Image.Ports) == 0 && a.Port != 0 {
		return []int{a.Port}
	}
	return a.Image.Ports
}
