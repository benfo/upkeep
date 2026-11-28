package discovery

import (
	"path"
	"path/filepath"
	"strings"

	"devx/internal/apps"
	"devx/internal/jsonc"
)

// scripts are the package.json scripts that run an app, in order of preference.
var scripts = []string{"dev", "start"}

var lockfiles = []struct{ file, manager string }{
	{"pnpm-lock.yaml", "pnpm"},
	{"yarn.lock", "yarn"},
	{"bun.lock", "bun"},
	{"bun.lockb", "bun"},
	{"package-lock.json", "npm"},
}

// Node finds packages with a dev or start script, run with the package manager their lockfile names.
type Node struct{}

func (Node) Discover(root string, files []string) []apps.App {
	present := make(map[string]bool, len(files))
	for _, f := range files {
		present[f] = true
	}
	manifests := matching(files, func(f string) bool { return f == "package.json" || strings.HasSuffix(f, "/package.json") })

	return eachFile(manifests, func(manifest string) []apps.App {
		var pkg struct {
			Name    string            `json:"name"`
			Scripts map[string]string `json:"scripts"`
		}
		if err := jsonc.ReadFile(inRepo(root, manifest), &pkg); err != nil {
			return nil
		}
		script := ""
		for _, s := range scripts {
			if pkg.Scripts[s] != "" {
				script = s
				break
			}
		}
		if script == "" {
			return nil
		}

		dir := dirOf(manifest)
		name := pkg.Name
		if name == "" {
			name = dir
			if dir == "." {
				name = filepath.Base(root)
			}
		}
		return []apps.App{{
			ID:      "node:" + name,
			Kind:    apps.Node,
			Name:    name,
			Source:  manifest,
			Cwd:     inRepo(root, dir),
			Command: []string{packageManager(dir, present), "run", script},
		}}
	})
}

// packageManager is decided by the nearest lockfile at or above the package; npm when there is none.
func packageManager(dir string, present map[string]bool) string {
	for current := dir; ; current = path.Dir(current) {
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
