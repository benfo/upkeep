package discovery

import (
	"fmt"
	"maps"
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

func TestComposeMergesTheOverrideIntoTheFileItBelongsTo(t *testing.T) {
	root := repo(t, map[string]string{
		"docker-compose.yml": "services:\n  db:\n    image: x\n  api:\n    ports: [\"5000:80\"]\n  web:\n    ports: [\"3000:80\"]\n",
		"docker-compose.override.yml": "services:\n  db:\n    ports: [\"5433:5432\"]\n  api:\n    ports: !override [\"5001:80\"]\n" +
			"  web:\n    ports: !reset []\n  mail:\n    ports: [\"8025:8025\"]\n",
		"tools/compose.override.yml": "services:\n  lone:\n    image: x\n",
	})
	want := []string{"compose:db 5433", "compose:api 5001", "compose:web 0", "compose:mail 8025", "compose:tools:lone 0"}
	// The override applies whether or not it's among the files, as one kept out of git isn't.
	for _, files := range [][]string{
		{"docker-compose.override.yml", "docker-compose.yml", "tools/compose.override.yml"},
		{"docker-compose.yml", "tools/compose.override.yml"},
	} {
		found := Compose{}.Discover(root, files)
		assertIDsAndPorts(t, found, want)
		base := []string{"docker", "compose", "-f", filepath.Join(root, "docker-compose.yml"), "-f", filepath.Join(root, "docker-compose.override.yml")}
		if got := found[0].ComposeBase(); !slices.Equal(got, base) {
			t.Fatalf("got %v", got)
		}
	}
}

func TestComposeServicesInSeveralFilesOfAFolderHaveTheirOwnIDs(t *testing.T) {
	contents := map[string]string{
		"compose.dev.yml":          "services:\n  db:\n    image: x\n    ports: [\"5434:5432\"]\n  api:\n    ports: [\"5001:80\"]\n  mail:\n    image: x\n",
		"compose.yml":              "services:\n  db:\n    image: x\n    ports: [\"5433:5432\"]\n  api:\n    build: .\n",
		"docker-compose.yml":       "services:\n  db:\n    image: x\n  old:\n    image: x\n",
		"infra/compose.a.yml":      "services:\n  db:\n    image: x\n",
		"infra/compose.b.yml":      "services:\n  db:\n    extends: {file: compose.a.yml, service: db}\n",
		"tools/docker-compose.yml": "services:\n  db:\n    image: x\n",
	}
	assertIDsAndPorts(t, Compose{}.Discover(repo(t, contents), slices.Sorted(maps.Keys(contents))), []string{
		// docker-compose.yml is passed over for compose.yml, and compose.dev.yml only adjusts api.
		"compose:db 5433", "compose:api 0", "compose:tools:db 0",
		"compose:compose.dev.yml:db 5434", "compose:mail 0",
		"compose:infra:db 0", "compose:infra:compose.b.yml:db 0",
	})
}

func TestComposeServicesBehindAnInactiveProfileAreOptional(t *testing.T) {
	compose := "services:\n  web:\n    image: x\n  backup:\n    image: x\n    profiles: [backup]\n  tools:\n    image: x\n    profiles: [dev, tools]\n"
	for env, want := range map[string][]string{"": {"backup", "tools"}, "COMPOSE_PROFILES=other,dev": {"backup"}, "COMPOSE_PROFILES=*": nil} {
		root := repo(t, map[string]string{"compose.yml": compose, ".env": env})
		var got []string
		for _, app := range (Compose{}).Discover(root, []string{"compose.yml"}) {
			if app.Optional {
				got = append(got, app.Name)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", env, got, want)
		}
	}
}

func TestComposeServicesBringWhatTheyDependOn(t *testing.T) {
	root := repo(t, map[string]string{"infra/compose.yml": "services:\n" +
		"  web:\n    image: x\n    depends_on:\n      db: {condition: service_healthy}\n      cache: {condition: service_started, required: false}\n" +
		"  worker:\n    image: x\n    depends_on: [db, web]\n" +
		"  db:\n    image: x\n  cache:\n    image: x\n"})
	got := map[string][]string{}
	for _, app := range (Compose{}).Discover(root, []string{"infra/compose.yml"}) {
		got[app.Name] = app.Brings
	}
	want := map[string][]string{"web": {"compose:infra:db"}, "worker": {"compose:infra:db", "compose:infra:web"}, "db": nil, "cache": nil}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("got %v", got)
	}
}

func TestComposeReadsPortsSetThroughVariables(t *testing.T) {
	t.Setenv("UPKEEP_TEST_SHELL", "6001")
	root := repo(t, map[string]string{
		".env": "# ports\nUPKEEP_TEST_SHELL=1\nexport UPKEEP_TEST_FILE=\"6002\"\nUPKEEP_TEST_BARE=6003 # note\nUPKEEP_TEST_EMPTY=\n",
		"compose.yaml": "services:\n" +
			"  shell:\n    ports: [\"${UPKEEP_TEST_SHELL:-5}:80\"]\n" +
			"  file:\n    ports: [\"127.0.0.1:$UPKEEP_TEST_FILE:80\"]\n" +
			"  long:\n    ports:\n      - target: 80\n        published: \"${UPKEEP_TEST_BARE}\"\n" +
			"  default:\n    ports: [\"${UPKEEP_TEST_EMPTY:-6004}:80\"]\n" +
			"  nested:\n    ports: [\"${UPKEEP_TEST_NONE:-${UPKEEP_TEST_NONE2-6005}}:80\"]\n" +
			"  unset:\n    ports: [\"${UPKEEP_TEST_NONE}:80\"]\n",
	})
	assertIDsAndPorts(t, Compose{}.Discover(root, []string{"compose.yaml"}), []string{
		"compose:shell 6001", "compose:file 6002", "compose:long 6003", "compose:default 6004", "compose:nested 6005", "compose:unset 0",
	})
}

func TestDockerfilesAreServicesUnlessSomethingElseRunsThem(t *testing.T) {
	from := "FROM alpine\n"
	contents := map[string]string{
		"Dockerfile":                     from + "EXPOSE 8080/tcp 53/udp 9090\n",
		"services/api/Dockerfile":        from,
		"services/api/Dockerfile.dev":    from + "EXPOSE 81\n",
		"docker/web.Dockerfile":          from,
		"docker/Dockerfile.dockerignore": "x",
		"docker/Dockerfile.txt":          "notes, not a build",
		".devcontainer/Dockerfile":       from,
		"built/short/Dockerfile":         from,
		"built/long/ci/Dockerfile.x":     from,
		"built/compose.yml":              "services:\n  a:\n    build: ./short\n  b:\n    build:\n      context: long\n      dockerfile: ci/Dockerfile.x\n",
		"node/Dockerfile":                from,
		"node/package.json":              `{"name": "node", "scripts": {"dev": "x"}}`,
		"dotnet/Dockerfile":              from,
		"dotnet/Api.csproj":              `<Project Sdk="Microsoft.NET.Sdk.Web"></Project>`,
	}
	root := repo(t, contents)
	found := discoverAll(root, slices.Sorted(maps.Keys(contents)))
	found = slices.DeleteFunc(found, func(a apps.App) bool { return a.Kind != apps.Docker })

	assertIDsAndPorts(t, found, []string{
		"docker:Dockerfile 8080", "docker:docker/web.Dockerfile 0", "docker:services/api 0", "docker:services/api/Dockerfile.dev 81",
	})
	names := map[string]bool{}
	for _, app := range found {
		names[app.Image.Name] = true
	}
	if len(names) != len(found) {
		t.Fatalf("image names clash: %v", names)
	}
}

func TestExposedPortsAreTheFinalStages(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want []int
	}{
		"only the final stage":   {"FROM node AS build\nEXPOSE 1\nFROM nginx\nexpose 2 \\\n  3\n", []int{2, 3}},
		"inherited from a stage": {"FROM --platform=linux/amd64 node AS Base\nENV PORT 4\nEXPOSE 5\nFROM base\nEXPOSE $PORT\n", []int{5, 4}},
		"set through variables":  {"ARG PORT=6\nFROM node\nARG PORT\nENV OTHER=\"7\"\nEXPOSE ${PORT} ${OTHER}/tcp ${NONE:-8}\n", []int{6, 7, 8}},
		"none":                   {"# EXPOSE 9\nFROM node\n", nil},
	} {
		if got, ok := exposedPorts(c.text); !ok || !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v (%v), want %v", name, got, ok, c.want)
		}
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

func TestNodeRunsWithTheManagerThePackageManagerFieldNames(t *testing.T) {
	root := repo(t, map[string]string{
		// The field wins over a lockfile in the same folder, and its version and hash are dropped.
		"package.json":      `{"name": "root", "packageManager": "pnpm@9.1.0+sha512.abc", "scripts": {"dev": "x"}}`,
		"package-lock.json": "",
		// With nothing of its own, a package takes the nearest manager above it.
		"apps/web/package.json": `{"name": "web", "scripts": {"dev": "x", "build": "x"}}`,
		// A nearer lockfile beats a field further up.
		"apps/docs/package.json": `{"name": "docs", "scripts": {"dev": "x"}}`,
		"apps/docs/yarn.lock":    "",
		// A nearer field beats one further up.
		"apps/admin/package.json": `{"name": "admin", "packageManager": "bun@1.2.0", "scripts": {"dev": "x"}}`,
		// A manager upkeep doesn't know is passed over for the next one up.
		"apps/odd/package.json": `{"name": "odd", "packageManager": "deno@2.0.0", "scripts": {"dev": "x"}}`,
	})
	files := []string{
		"package.json", "package-lock.json", "apps/web/package.json", "apps/docs/package.json", "apps/docs/yarn.lock",
		"apps/admin/package.json", "apps/odd/package.json",
	}
	got := map[string]string{}
	for _, app := range (Node{}).Discover(root, files) {
		got[app.Name] = app.Command[0]
	}
	want := map[string]string{"root": "pnpm", "web": "pnpm", "docs": "yarn", "admin": "bun", "odd": "pnpm"}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	found := Node{}.Discover(root, []string{"package.json", "apps/web/package.json"})
	if build, _ := found[1].ScriptNamed("build"); !slices.Equal(build.Command, []string{"pnpm", "run", "build"}) {
		t.Fatalf("build: %v", build.Command)
	}
}

func TestNodeFallsBackToServeThenDevelop(t *testing.T) {
	root := repo(t, map[string]string{
		"a/package.json": `{"name": "a", "scripts": {"develop": "x", "serve": "y", "build": "z"}}`,
		"b/package.json": `{"name": "b", "scripts": {"develop": "x"}}`,
		"c/package.json": `{"name": "c", "scripts": {"serve": "x", "start": "y"}}`,
		"d/package.json": `{"name": "d", "scripts": {"watch": "x"}}`,
	})
	found := Node{}.Discover(root, []string{"a/package.json", "b/package.json", "c/package.json", "d/package.json"})

	var got []string
	for _, app := range found {
		got = append(got, app.Name+" "+app.Command[2])
	}
	if want := []string{"a serve", "b develop", "c start"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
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
