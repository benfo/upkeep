package discovery

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"upkeep/internal/apps"
)

var composeFile = regexp.MustCompile(`(^|/)(docker-)?compose[^/]*\.ya?ml$`)

// Compose finds the services in docker compose files, each started on its own with up -d.
type Compose struct{}

func (Compose) Discover(root string, files []string) []apps.App {
	return eachFile(matching(files, composeFile.MatchString), func(file string) []apps.App {
		data, err := os.ReadFile(inRepo(root, file))
		if err != nil {
			return nil
		}
		var parsed struct {
			Services yaml.Node `yaml:"services"`
		}
		if yaml.Unmarshal(data, &parsed) != nil || parsed.Services.Kind != yaml.MappingNode {
			return nil
		}

		dir := dirOf(file)
		composeArgs := []string{"docker", "compose", "-f", inRepo(root, file)}
		var found []apps.App
		// Mapping nodes alternate key and value; reading them keeps the file's order.
		for i := 0; i+1 < len(parsed.Services.Content); i += 2 {
			service := parsed.Services.Content[i].Value
			var definition struct {
				Ports []any `yaml:"ports"`
			}
			_ = parsed.Services.Content[i+1].Decode(&definition)

			id := "compose:" + service
			if dir != "." {
				id = "compose:" + dir + ":" + service
			}
			found = append(found, apps.App{
				ID:      id,
				Kind:    apps.Compose,
				Name:    service,
				Source:  file,
				Cwd:     inRepo(root, dir),
				Port:    publishedPort(definition.Ports),
				Command: append(append([]string{}, composeArgs...), "up", "-d", service),
			})
		}
		return found
	})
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
