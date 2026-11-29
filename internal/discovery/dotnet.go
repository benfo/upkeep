package discovery

import (
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"upkeep/internal/apps"
	"upkeep/internal/jsonc"
)

var webSdk = regexp.MustCompile(`Sdk="Microsoft\.NET\.Sdk\.Web"`)

// Dotnet finds ASP.NET projects, run with the first launch profile that starts the project itself.
type Dotnet struct{}

func (Dotnet) Discover(root string, files []string) []apps.App {
	projects := matching(files, func(f string) bool { return strings.HasSuffix(f, ".csproj") })
	return eachFile(projects, func(csproj string) []apps.App {
		xml, err := os.ReadFile(inRepo(root, csproj))
		if err != nil || !webSdk.Match(xml) {
			return nil
		}

		dir := dirOf(csproj)
		name := strings.TrimSuffix(path.Base(csproj), ".csproj")
		project := inRepo(root, csproj)
		var profileArgs []string
		port := 0
		if profile, ok := firstHTTPProfile(inRepo(root, path.Join(dir, "Properties", "launchSettings.json"))); ok {
			profileArgs = []string{"--launch-profile", profile.name}
			port = profile.port
		}

		return []apps.App{{
			ID:           "dotnet:" + name,
			Kind:         apps.Dotnet,
			Name:         name,
			Source:       csproj,
			Cwd:          inRepo(root, dir),
			Port:         port,
			Command:      append([]string{"dotnet", "run", "--project", project}, profileArgs...),
			WatchCommand: append([]string{"dotnet", "watch", "--project", project, "run"}, profileArgs...),
		}}
	})
}

type launchProfile struct {
	name string
	port int
}

// firstHTTPProfile is the first profile that runs the project, preferring its http:// URL for the port.
func firstHTTPProfile(file string) (launchProfile, bool) {
	var settings struct {
		Profiles orderedProfiles `json:"profiles"`
	}
	if err := jsonc.ReadFile(file, &settings); err != nil {
		return launchProfile{}, false
	}
	for _, p := range settings.Profiles {
		if p.CommandName != "Project" {
			continue
		}
		urls := strings.Split(p.ApplicationURL, ";")
		chosen := urls[0]
		for _, u := range urls {
			if strings.HasPrefix(u, "http://") {
				chosen = u
				break
			}
		}
		return launchProfile{name: p.name, port: portOf(chosen)}, true
	}
	return launchProfile{}, false
}

func portOf(raw string) int {
	parsed, err := url.Parse(raw)
	if err != nil {
		return 0
	}
	port, _ := strconv.Atoi(parsed.Port())
	return port
}
