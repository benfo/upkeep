package discovery

import (
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"upkeep/internal/apps"
)

var (
	// procfileName matches Procfile plus variants such as Procfile.dev that foreman and overmind accept with -f.
	procfileName = regexp.MustCompile(`(^|/)Procfile(\.[^/]+)?$`)
	// procfileLine is `name: command`, the only line format a Procfile has.
	procfileLine = regexp.MustCompile(`^([A-Za-z0-9_-]+):\s*(.+)$`)
	explicitPort = regexp.MustCompile(`(?:--port[= ]|-p |\bPORT=)(\d+)`)
	usesPort     = regexp.MustCompile(`\$\{?PORT\}?`)
)

// foreman gives each line a port from 5000 in steps of 100 when it reads $PORT.
const (
	firstPort = 5000
	portStep  = 100
)

// Procfile finds the processes in Procfiles, each run as one line of shell.
type Procfile struct{}

// ProcfileEntry is one `name: command` line.
type ProcfileEntry struct{ Name, Command string }

// ParseProcfile reads name: command lines, skipping comments and blanks.
func ParseProcfile(text string) []ProcfileEntry {
	var entries []ProcfileEntry
	for _, line := range strings.Split(text, "\n") {
		if match := procfileLine.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
			entries = append(entries, ProcfileEntry{Name: match[1], Command: strings.TrimSpace(match[2])})
		}
	}
	return entries
}

func (Procfile) Discover(root string, files []string) []apps.App {
	return eachFile(matching(files, procfileName.MatchString), func(file string) []apps.App {
		text, err := os.ReadFile(inRepo(root, file))
		if err != nil {
			return nil
		}

		dir := dirOf(file)
		var scope []string
		if dir != "." {
			scope = append(scope, dir)
		}
		if variant := strings.TrimPrefix(path.Base(file), "Procfile"); variant != "" {
			scope = append(scope, "Procfile"+variant)
		}
		prefix := "procfile:"
		if len(scope) > 0 {
			prefix += strings.Join(scope, ":") + ":"
		}

		var found []apps.App
		for index, entry := range ParseProcfile(string(text)) {
			found = append(found, apps.App{
				ID:      prefix + entry.Name,
				Kind:    apps.Procfile,
				Name:    entry.Name,
				Source:  file,
				Cwd:     inRepo(root, dir),
				Port:    procfilePort(entry.Command, index),
				Command: []string{entry.Command},
			})
		}
		return found
	})
}

func procfilePort(command string, index int) int {
	if match := explicitPort.FindStringSubmatch(command); match != nil {
		port, _ := strconv.Atoi(match[1])
		return port
	}
	if usesPort.MatchString(command) {
		return firstPort + index*portStep
	}
	return 0
}
