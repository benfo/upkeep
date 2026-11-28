// Package discovery finds the apps in a repo from the files that describe them.
package discovery

import (
	"cmp"
	"path"
	"path/filepath"
	"slices"
	"sync"

	"devx/internal/apps"
	"devx/internal/config"
	"devx/internal/project"
)

// Source finds one kind of app among the repo's files. Adding a kind of app means adding a Source to Sources.
type Source interface {
	// Discover reads whichever of the repo-relative files it understands. A file it can't read is skipped, not an error.
	Discover(root string, files []string) []apps.App
}

// Sources are every kind of app devx looks for.
var Sources = []Source{Dotnet{}, Node{}, Compose{}, Procfile{}}

// Project is a repo with the apps found in it and its settings.
type Project struct {
	Root   string
	Apps   []apps.App
	Config config.Config
}

// Find returns the app with the id, or nil.
func (p *Project) Find(id string) *apps.App {
	for i := range p.Apps {
		if p.Apps[i].ID == id {
			return &p.Apps[i]
		}
	}
	return nil
}

// Load finds the repo around cwd, its apps and its .devx.json.
func Load(cwd string) (*Project, error) {
	root := project.FindRoot(cwd)
	files, err := project.ListFiles(root)
	if err != nil {
		return nil, err
	}
	settings, err := config.Load(root)
	if err != nil {
		return nil, err
	}

	found := discoverAll(root, files)
	found = append(found, config.CustomApps(root, settings)...)
	found = config.ApplyOverrides(found, settings)
	slices.SortFunc(found, func(a, b apps.App) int {
		return cmp.Or(apps.CompareText(string(a.Kind), string(b.Kind)), apps.CompareText(a.ID, b.ID))
	})
	return &Project{Root: root, Apps: found, Config: settings}, nil
}

func discoverAll(root string, files []string) []apps.App {
	results := make([][]apps.App, len(Sources))
	var wg sync.WaitGroup
	for i, source := range Sources {
		wg.Go(func() { results[i] = source.Discover(root, files) })
	}
	wg.Wait()
	return slices.Concat(results...)
}

// matching keeps the files whose path passes the test.
func matching(files []string, test func(string) bool) []string {
	var kept []string
	for _, f := range files {
		if test(f) {
			kept = append(kept, f)
		}
	}
	return kept
}

// eachFile runs toApps on every file in parallel, keeping the files' order in the result.
func eachFile(files []string, toApps func(file string) []apps.App) []apps.App {
	results := make([][]apps.App, len(files))
	var wg sync.WaitGroup
	for i, file := range files {
		wg.Go(func() { results[i] = toApps(file) })
	}
	wg.Wait()
	return slices.Concat(results...)
}

// inRepo turns a repo-relative path into one on disk.
func inRepo(root, relative string) string {
	return filepath.Join(root, filepath.FromSlash(relative))
}

// dirOf is the file's folder, "." at the repo root.
func dirOf(file string) string { return path.Dir(file) }
