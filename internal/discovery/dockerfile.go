package discovery

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"upkeep/internal/apps"
)

var (
	// dockerfileName matches Dockerfile and its variants, such as Dockerfile.dev and web.Dockerfile.
	dockerfileName = regexp.MustCompile(`(?i)(^|/)(Dockerfile(\.[^/]+)?|[^/]+\.Dockerfile)$`)
	notInNames     = regexp.MustCompile(`[^a-z0-9]+`)
)

// Dockerfile finds Dockerfiles, each built from its own folder and run. Those a compose service builds are left out.
type Dockerfile struct{}

func (Dockerfile) Discover(root string, files []string) []apps.App {
	built := map[string]bool{}
	for _, file := range composeBases(files) {
		_, services := composeProject(root, file)
		for _, service := range services {
			built[service.dockerfile] = true
		}
	}

	dockerfiles := matching(files, func(file string) bool {
		// Folders such as .devcontainer and .github hold images for tools rather than services.
		hidden := strings.HasPrefix(file, ".") || strings.Contains(file, "/.")
		return dockerfileName.MatchString(file) && !strings.HasSuffix(file, ".dockerignore") && !hidden && !built[file]
	})
	return eachFile(dockerfiles, func(file string) []apps.App {
		text, err := os.ReadFile(inRepo(root, file))
		if err != nil {
			return nil
		}
		exposed, ok := exposedPorts(string(text))
		if !ok {
			return nil
		}
		// The folder names the service, unless the file is a variant or sits at the root.
		short := strings.TrimSuffix(file, "/Dockerfile")
		port := 0
		if len(exposed) > 0 {
			port = exposed[0]
		}
		return []apps.App{{
			ID:     "docker:" + short,
			Kind:   apps.Docker,
			Name:   path.Base(short),
			Source: file,
			Cwd:    inRepo(root, dirOf(file)),
			Port:   port,
			Image:  &apps.Image{Name: imageName(root, file), File: path.Base(file), Ports: exposed},
		}}
	})
}

// imageName is a name Docker accepts that no other Dockerfile has, not even the same one in another clone.
func imageName(root, file string) string {
	readable := notInNames.ReplaceAllString(strings.ToLower(filepath.Base(root)+"-"+strings.TrimSuffix(file, "/Dockerfile")), "-")
	hash := sha256.Sum256([]byte(inRepo(root, file)))
	return fmt.Sprintf("upkeep-%s-%x", strings.Trim(readable, "-"), hash[:4])
}

// stage is what a build stage passes on to one built from it.
type stage struct {
	vars  map[string]string
	ports []int
}

// exposedPorts are the TCP ports the Dockerfile's final stage exposes. It reports false for a file with no FROM.
func exposedPorts(text string) ([]int, bool) {
	stages := map[string]*stage{}
	globals := map[string]string{}
	current := &stage{vars: globals}
	started := false
	lookup := func(name string) (string, bool) {
		value, ok := current.vars[name]
		return value, ok
	}

	for _, fields := range instructions(text) {
		args := fields[1:]
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			args = slices.DeleteFunc(args, func(a string) bool { return strings.HasPrefix(a, "--") })
			if len(args) == 0 {
				continue
			}
			started = true
			current = &stage{vars: map[string]string{}}
			if parent := stages[strings.ToLower(args[0])]; parent != nil {
				current = &stage{vars: maps.Clone(parent.vars), ports: slices.Clone(parent.ports)}
			}
			if len(args) == 3 && strings.EqualFold(args[1], "AS") {
				stages[strings.ToLower(args[2])] = current
			}
		case "ARG", "ENV":
			if len(args) == 2 && !strings.Contains(args[0], "=") {
				args = []string{args[0] + "=" + args[1]}
			}
			for _, arg := range args {
				name, value, given := strings.Cut(arg, "=")
				if !given {
					// ARG NAME alone brings in the one declared before the first FROM.
					value, given = globals[name]
				}
				if given {
					current.vars[name] = interpolate(strings.Trim(value, `"'`), lookup)
				}
			}
		case "EXPOSE":
			for _, arg := range args {
				number, protocol, _ := strings.Cut(interpolate(arg, lookup), "/")
				port, err := strconv.Atoi(number)
				if err == nil && !strings.EqualFold(protocol, "udp") && !slices.Contains(current.ports, port) {
					current.ports = append(current.ports, port)
				}
			}
		}
	}
	return current.ports, started
}

// instructions splits a Dockerfile into its instructions' words, joining lines that end in a backslash.
func instructions(text string) [][]string {
	var list [][]string
	joined := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if before, more := strings.CutSuffix(line, `\`); more {
			joined += before + " "
			continue
		}
		if fields := strings.Fields(joined + line); len(fields) > 0 {
			list = append(list, fields)
		}
		joined = ""
	}
	return list
}

// withoutTwins drops the Dockerfiles in a folder that already has a .NET or Node service, which run the same code.
func withoutTwins(found []apps.App) []apps.App {
	taken := map[string]bool{}
	for _, app := range found {
		if app.Kind == apps.Dotnet || app.Kind == apps.Node {
			taken[app.Cwd] = true
		}
	}
	return slices.DeleteFunc(found, func(app apps.App) bool { return app.Kind == apps.Docker && taken[app.Cwd] })
}
