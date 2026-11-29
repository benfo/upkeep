package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"upkeep/internal/apps"
)

func TestParseProcfileReadsNameCommandLinesAndSkipsCommentsAndBlanks(t *testing.T) {
	text := "# services\nweb: uv run uvicorn app.main:app --port 8000\r\n\nworker:   uv run python -m app.worker  \n"
	want := []ProcfileEntry{
		{"web", "uv run uvicorn app.main:app --port 8000"},
		{"worker", "uv run python -m app.worker"},
	}
	if got := ParseProcfile(text); !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestProcfileNamesServicesByFolderAndVariantAndFindsOrAssignsPorts(t *testing.T) {
	root := repo(t, map[string]string{
		"Procfile":                  "web: uv run uvicorn main:app --port 8000\n",
		"services/api/Procfile.dev": "api: uv run uvicorn main:app --port $PORT\nworker: uv run worker\n",
	})
	found := Procfile{}.Discover(root, []string{"Procfile", "services/api/Procfile.dev", "services/api/main.py"})
	assertIDsAndPorts(t, found, []string{
		"procfile:web 8000",
		"procfile:services/api:Procfile.dev:api 5000",
		"procfile:services/api:Procfile.dev:worker 0",
	})
}

func TestComposeReadsPublishedPortsInEitherSyntax(t *testing.T) {
	root := repo(t, map[string]string{
		"docker-compose.yml": "services:\n  db:\n    ports: [\"127.0.0.1:5433:5432\"]\n  cache:\n    ports:\n      - target: 6379\n        published: 6380\n  worker:\n    ports: [\"80\"]\n",
		"infra/compose.yaml": "services:\n  proxy:\n    ports: [\"8080:80/tcp\"]\n",
	})
	found := Compose{}.Discover(root, []string{"docker-compose.yml", "infra/compose.yaml", "README.md"})
	assertIDsAndPorts(t, found, []string{"compose:db 5433", "compose:cache 6380", "compose:worker 0", "compose:infra:proxy 8080"})
	if want := []string{"docker", "compose", "-f", filepath.Join(root, "docker-compose.yml"), "up", "-d", "db"}; !slices.Equal(found[0].Command, want) {
		t.Fatalf("got %v", found[0].Command)
	}
}

func TestNodePicksTheScriptAndTheNearestLockfilesManager(t *testing.T) {
	root := repo(t, map[string]string{
		"pnpm-lock.yaml":          "",
		"apps/web/package.json":   `{"name": "web", "scripts": {"start": "x", "dev": "y"}}`,
		"tools/lib/package.json":  `{"name": "lib", "scripts": {"build": "x"}}`,
		"other/site/package.json": `{"scripts": {"start": "x"}}`,
		"other/yarn.lock":         "",
	})
	files := []string{"pnpm-lock.yaml", "apps/web/package.json", "tools/lib/package.json", "other/site/package.json", "other/yarn.lock"}
	found := Node{}.Discover(root, files)

	if len(found) != 2 {
		t.Fatalf("got %+v", found)
	}
	if found[0].ID != "node:web" || !slices.Equal(found[0].Command, []string{"pnpm", "run", "dev"}) {
		t.Fatalf("web: %+v", found[0])
	}
	if found[1].ID != "node:other/site" || !slices.Equal(found[1].Command, []string{"yarn", "run", "start"}) {
		t.Fatalf("site: %+v", found[1])
	}
}

func TestNodeOffersEveryOtherScriptToRunOnItsOwn(t *testing.T) {
	root := repo(t, map[string]string{
		"pnpm-lock.yaml":        "",
		"apps/web/package.json": `{"name": "web", "scripts": {"dev": "x", "lint": "x", "build": "x", "test:watch": "x"}}`,
	})
	found := Node{}.Discover(root, []string{"pnpm-lock.yaml", "apps/web/package.json"})

	var names []string
	for _, s := range found[0].Scripts {
		names = append(names, s.Name)
	}
	if !slices.Equal(names, []string{"build", "lint", "test:watch"}) {
		t.Fatalf("scripts: %v", names)
	}
	if build, _ := found[0].ScriptNamed("build"); !slices.Equal(build.Command, []string{"pnpm", "run", "build"}) {
		t.Fatalf("build: %v", build.Command)
	}
}

func TestDotnetFindsWebProjectsAndTheirFirstProjectProfile(t *testing.T) {
	root := repo(t, map[string]string{
		"src/Shop.Api/Shop.Api.csproj": `<Project Sdk="Microsoft.NET.Sdk.Web"></Project>`,
		"src/Shop.Api/Properties/launchSettings.json": "\xef\xbb\xbf{\n  // comment\n  \"profiles\": {\n" +
			"    \"IIS\": {\"commandName\": \"IISExpress\"},\n" +
			"    \"https\": {\"commandName\": \"Project\", \"applicationUrl\": \"https://localhost:7001;http://localhost:5001\"},\n" +
			"    \"http\": {\"commandName\": \"Project\", \"applicationUrl\": \"http://localhost:5002\"},\n  }\n}",
		"src/Shop.Lib/Shop.Lib.csproj": `<Project Sdk="Microsoft.NET.Sdk"></Project>`,
	})
	found := Dotnet{}.Discover(root, []string{"src/Shop.Api/Shop.Api.csproj", "src/Shop.Lib/Shop.Lib.csproj"})

	assertIDsAndPorts(t, found, []string{"dotnet:Shop.Api 5001"})
	project := filepath.Join(root, "src/Shop.Api/Shop.Api.csproj")
	if want := []string{"dotnet", "watch", "--project", project, "run", "--launch-profile", "https"}; !slices.Equal(found[0].WatchCommand, want) {
		t.Fatalf("got %v", found[0].WatchCommand)
	}
}

func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func assertIDsAndPorts(t *testing.T, found []apps.App, want []string) {
	t.Helper()
	var got []string
	for _, a := range found {
		got = append(got, fmt.Sprintf("%s %d", a.ID, a.Port))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
