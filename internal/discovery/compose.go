package discovery

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"upkeep/internal/apps"
)

var composeFile = regexp.MustCompile(`(^|/)(docker-)?compose[^/]*\.ya?ml$`)

// The names compose looks for by itself, in the order it prefers them. It adds an override only to a default file.
var (
	composeDefaults  = []string{"compose.yaml", "compose.yml", "docker-compose.yml", "docker-compose.yaml"}
	composeOverrides = []string{"compose.override.yml", "compose.override.yaml", "docker-compose.override.yml", "docker-compose.override.yaml"}
)

// Compose finds the services in docker compose files, each started on its own with up -d.
type Compose struct{}

func (Compose) Discover(root string, files []string) []apps.App {
	var found []apps.App
	taken := map[string]bool{}
	for _, file := range composeBases(files) {
		dir := dirOf(file)
		prefix := "compose:"
		if dir != "." {
			prefix += dir + ":"
		}
		composeArgs := []string{"docker", "compose"}
		used, services := composeProject(root, file)
		profiles, _ := environment(inRepo(root, path.Join(dir, ".env")))("COMPOSE_PROFILES")
		active := strings.Split(profiles, ",")
		for _, f := range used {
			composeArgs = append(composeArgs, "-f", inRepo(root, f))
		}

		ids := map[string]string{}
		first := len(found)
		for _, service := range services {
			id := prefix + service.name
			if taken[id] {
				// Another file in the folder has the service too. One that only adjusts it can't run on its own.
				if !service.runnable {
					continue
				}
				id = prefix + path.Base(file) + ":" + service.name
			}
			taken[id] = true
			ids[service.name] = id
			found = append(found, apps.App{
				ID:     id,
				Kind:   apps.Compose,
				Name:   service.name,
				Source: file,
				Cwd:    inRepo(root, dir),
				Port:   publishedPort(service.ports),
				Optional: len(service.profiles) > 0 && !slices.Contains(active, "*") &&
					!slices.ContainsFunc(service.profiles, func(p string) bool { return slices.Contains(active, p) }),
				Command: append(slices.Clone(composeArgs), "up", "-d", service.name),
			})
		}
		for i := range found[first:] {
			app := &found[first+i]
			at := slices.IndexFunc(services, func(s composeService) bool { return s.name == app.Name })
			for _, name := range services[at].needs {
				if id, ok := ids[name]; ok {
					app.Brings = append(app.Brings, id)
				}
			}
		}
	}
	return found
}

// composeBases are the compose files that stand on their own, those with a default name first. Beside a default file,
// its overrides are left out, and so are the default files compose passes over for it.
func composeBases(files []string) []string {
	// chosen is the default file compose uses in each folder, by its place in composeDefaults.
	chosen := map[string]int{}
	for _, file := range files {
		rank := slices.Index(composeDefaults, path.Base(file))
		if best, ok := chosen[dirOf(file)]; rank >= 0 && (!ok || rank < best) {
			chosen[dirOf(file)] = rank
		}
	}
	var defaults, others []string
	for _, file := range matching(files, composeFile.MatchString) {
		best, hasDefault := chosen[dirOf(file)]
		switch rank := slices.Index(composeDefaults, path.Base(file)); {
		case rank >= 0 && rank == best:
			defaults = append(defaults, file)
		case rank < 0 && !(hasDefault && slices.Contains(composeOverrides, path.Base(file))):
			others = append(others, file)
		}
	}
	return append(defaults, others...)
}

// composeService is what upkeep reads of a service in a compose file.
type composeService struct {
	name  string
	ports []any
	// dockerfile is the repo-relative path of the Dockerfile it builds, empty when it builds none.
	dockerfile string
	// runnable is whether it says what to run: an image, a build, or another service it extends.
	runnable bool
	// needs are the services its depends_on names, without those it can do without.
	needs []string
	// profiles are the profiles it belongs to; one with none always starts.
	profiles []string
}

// composeProject reads a compose file with the override compose would add to it, and says which files those are.
// The override is looked for on disk, since it is often kept out of git.
func composeProject(root, file string) ([]string, []composeService) {
	files := []string{file}
	if slices.Contains(composeDefaults, path.Base(file)) {
		for _, name := range composeOverrides {
			override := path.Join(dirOf(file), name)
			if _, err := os.Stat(inRepo(root, override)); err == nil {
				files = append(files, override)
				break
			}
		}
	}

	lookup := environment(inRepo(root, path.Join(dirOf(file), ".env")))
	var services []composeService
	for _, f := range files {
		services = readCompose(root, f, lookup, services)
	}
	return files, services
}

// readCompose adds the file's services to those of the files before it, in the file's order.
func readCompose(root, file string, lookup func(string) (string, bool), services []composeService) []composeService {
	data, err := os.ReadFile(inRepo(root, file))
	if err != nil {
		return services
	}
	var parsed struct {
		Services yaml.Node `yaml:"services"`
	}
	if yaml.Unmarshal(data, &parsed) != nil || parsed.Services.Kind != yaml.MappingNode {
		return services
	}

	// Mapping nodes alternate key and value; reading them keeps the file's order.
	for i := 0; i+1 < len(parsed.Services.Content); i += 2 {
		name := parsed.Services.Content[i].Value
		var definition struct {
			Ports    yaml.Node `yaml:"ports"`
			Build    yaml.Node `yaml:"build"`
			Image    string    `yaml:"image"`
			Extends  yaml.Node `yaml:"extends"`
			Needs    yaml.Node `yaml:"depends_on"`
			Profiles []string  `yaml:"profiles"`
		}
		_ = parsed.Services.Content[i+1].Decode(&definition)

		at := slices.IndexFunc(services, func(s composeService) bool { return s.name == name })
		if at < 0 {
			at = len(services)
			services = append(services, composeService{name: name})
		}
		service := &services[at]
		// A later file adds to the ports before it, unless its tag says to replace or drop them.
		if tag := definition.Ports.Tag; tag == "!override" || tag == "!reset" {
			service.ports = nil
		}
		if definition.Ports.Tag != "!reset" {
			service.ports = append(service.ports, readPorts(definition.Ports, lookup)...)
		}
		if definition.Image != "" || definition.Build.Kind != 0 || definition.Extends.Kind != 0 {
			service.runnable = true
		}
		service.profiles = append(service.profiles, definition.Profiles...)
		for _, need := range neededServices(definition.Needs) {
			if !slices.Contains(service.needs, need) {
				service.needs = append(service.needs, need)
			}
		}
		if dockerfile := builtDockerfile(definition.Build, dirOf(file), lookup); dockerfile != "" {
			service.dockerfile = dockerfile
		}
	}
	return services
}

// neededServices reads depends_on, which is a list of names or a mapping of names to conditions.
func neededServices(node yaml.Node) []string {
	var names []string
	if node.Decode(&names) == nil {
		return names
	}
	if node.Kind == yaml.AliasNode {
		node = *node.Alias
	}
	names = nil
	for i := 0; i+1 < len(node.Content); i += 2 {
		var condition struct {
			Required *bool `yaml:"required"`
		}
		_ = node.Content[i+1].Decode(&condition)
		if condition.Required == nil || *condition.Required {
			names = append(names, node.Content[i].Value)
		}
	}
	return names
}

// builtDockerfile is the repo-relative path of the Dockerfile a service's build names, or empty when it has none.
func builtDockerfile(node yaml.Node, dir string, lookup func(string) (string, bool)) string {
	if node.Kind == 0 {
		return ""
	}
	var build struct {
		Context    string `yaml:"context"`
		Dockerfile string `yaml:"dockerfile"`
		Inline     string `yaml:"dockerfile_inline"`
	}
	// The short form is just the context.
	if node.Decode(&build.Context) != nil && node.Decode(&build) != nil || build.Inline != "" {
		return ""
	}
	if build.Dockerfile == "" {
		build.Dockerfile = "Dockerfile"
	}
	return path.Join(dir, interpolate(build.Context, lookup), interpolate(build.Dockerfile, lookup))
}

// readPorts reads a ports list with its variables filled in.
func readPorts(node yaml.Node, lookup func(string) (string, bool)) []any {
	if node.Kind == yaml.AliasNode {
		node = *node.Alias
	}
	var ports []any
	for _, item := range node.Content {
		var port any
		if item.Decode(&port) != nil {
			continue
		}
		switch p := port.(type) {
		case string:
			port = interpolate(p, lookup)
		case map[string]any:
			p["published"] = interpolate(fmt.Sprint(p["published"]), lookup)
		}
		ports = append(ports, port)
	}
	return ports
}

// publishedPort is the first fixed host port a service publishes, or 0.
func publishedPort(ports []any) int {
	for _, port := range ports {
		if long, ok := port.(map[string]any); ok {
			if published, err := strconv.Atoi(fmt.Sprint(long["published"])); err == nil {
				return published
			}
			continue
		}
		// Short syntax: [ip:]host:container[/protocol]; a bare container port publishes nothing fixed.
		parts := strings.Split(strings.Split(fmt.Sprint(port), "/")[0], ":")
		if len(parts) < 2 {
			continue
		}
		if host, err := strconv.Atoi(parts[len(parts)-2]); err == nil {
			return host
		}
	}
	return 0
}
