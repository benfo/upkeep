package discovery

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"upkeep/internal/apps"
	"upkeep/internal/jsonc"
)

// scripts are the package.json scripts that run an app, in order of preference.
var scripts = []string{"dev", "start", "serve", "develop"}

var lockfiles = []struct{ file, manager string }{
	{"pnpm-lock.yaml", "pnpm"},
	{"yarn.lock", "yarn"},
	{"bun.lock", "bun"},
	{"bun.lockb", "bun"},
	{"package-lock.json", "npm"},
}

// managers are the package managers a packageManager field can name.
var managers = []string{"npm", "pnpm", "yarn", "bun"}

// manifest is what upkeep reads from a package.json.
type manifest struct {
	Name    string            `json:"name"`
	Scripts map[string]string `json:"scripts"`
	// PackageManager is the manager the package asks for, such as "pnpm@9.1.0".
	PackageManager string `json:"packageManager"`
}

// Node finds packages with a script that runs them, run with the package manager the project uses.
// Their other scripts are offered to run on their own.
type Node struct{}

func (Node) Discover(root string, files []string) []apps.App {
	present := make(map[string]bool, len(files))
	for _, f := range files {
		present[f] = true
	}
	paths := matching(files, func(f string) bool { return f == "package.json" || strings.HasSuffix(f, "/package.json") })

	// Every manifest is read before any app is made: a package's manager can be named by a manifest above it.
	manifests := make([]*manifest, len(paths))
	var wg sync.WaitGroup
	for i, file := range paths {
		wg.Go(func() {
			var pkg manifest
			if err := jsonc.ReadFile(inRepo(root, file), &pkg); err == nil {
				manifests[i] = &pkg
			}
		})
	}
	wg.Wait()

	declared := map[string]string{}
	for i, pkg := range manifests {
		if pkg == nil {
			continue
		}
		if name, _, _ := strings.Cut(pkg.PackageManager, "@"); slices.Contains(managers, name) {
			declared[dirOf(paths[i])] = name
		}
	}

	var found []apps.App
	for i, pkg := range manifests {
		if pkg == nil {
			continue
		}
		script := ""
		for _, s := range scripts {
			if pkg.Scripts[s] != "" {
				script = s
				break
			}
		}
		if script == "" {
			continue
		}

		dir := dirOf(paths[i])
		manager := packageManager(dir, declared, present)
		var others []apps.Script
		for s := range pkg.Scripts {
			if s != script {
				others = append(others, apps.Script{Name: s, Command: []string{manager, "run", s}})
			}
		}
		slices.SortFunc(others, func(a, b apps.Script) int { return apps.CompareText(a.Name, b.Name) })
		name := pkg.Name
		if name == "" {
			name = dir
			if dir == "." {
				name = filepath.Base(root)
			}
		}
		found = append(found, apps.App{
			ID:      "node:" + name,
			Kind:    apps.Node,
			Name:    name,
			Source:  paths[i],
			Cwd:     inRepo(root, dir),
			Command: []string{manager, "run", script},
			Scripts: others,
		})
	}
	return found
}

// packageManager is decided by the nearest folder at or above the package that names one: in its package.json's
// packageManager field, or else by its lockfile. It's npm when none does.
func packageManager(dir string, declared map[string]string, present map[string]bool) string {
	for current := dir; ; current = path.Dir(current) {
		if manager, ok := declared[current]; ok {
			return manager
		}
		for _, lock := range lockfiles {
			if present[path.Join(current, lock.file)] {
				return lock.manager
			}
		}
		if current == "." {
			return "npm"
		}
	}
}
