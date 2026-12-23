// Package discovery finds the apps in a repo from the files that describe them.
package discovery

import (
	"cmp"
	"path"
	"path/filepath"
	"slices"
	"sync"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/project"
)

// Source finds one kind of app among the repo's files. Adding a kind of app means adding a Source to Sources.
type Source interface {
	// Discover reads whichever of the repo-relative files it understands. A file it can't read is skipped, not an error.
	Discover(root string, files []string) []apps.App
}

// Sources are every kind of app upkeep looks for.
var Sources = []Source{Dotnet{}, Node{}, Compose{}, Dockerfile{}, Procfile{}}

// Project is a repo with the apps found in it and its settings.
type Project struct {
	Root string
	// Apps are the apps found and the custom ones, changed as the config says.
	// Apply replaces it, so code running outside the UI's own goroutine reads it through Find.
	Apps   []apps.App
	Config config.Config

	// found are the apps discovered from the repo's files, before the config changes them.
	found []apps.App
	mu    sync.RWMutex
}

// NewProject is a project of the apps found in its files, set up as the config says.
func NewProject(root string, found []apps.App, settings config.Config) *Project {
	p := &Project{Root: root, found: found}
	p.Apply(settings)
	return p
}

// Apply sets the project up as the config says: its custom apps, and its overrides on every app.
func (p *Project) Apply(settings config.Config) {
	list := append(slices.Clone(p.found), config.CustomApps(p.Root, settings)...)
	list = config.ApplyOverrides(list, settings)
	slices.SortFunc(list, func(a, b apps.App) int {
		return cmp.Or(apps.CompareText(string(a.Kind), string(b.Kind)), apps.CompareText(a.ID, b.ID))
	})
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Apps, p.Config = list, settings
}

// Find returns a copy of the app with the id. It's safe to call while the project is being set up again.
func (p *Project) Find(id string) (apps.App, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, app := range p.Apps {
		if app.ID == id {
			return app, true
		}
	}
	return apps.App{}, false
}

// Load finds the project around cwd, its apps and its .upkeep.json.
// Outside a project it returns a *project.NoProjectError without looking through the folder.
func Load(cwd string) (*Project, error) {
	root, err := project.FindRoot(cwd, config.File)
	if err != nil {
		return nil, err
	}
	files, err := project.ListFiles(root)
	if err != nil {
		return nil, err
	}
	settings, err := config.Load(root)
	if err != nil {
		return nil, err
	}

	return NewProject(root, discoverAll(root, files), settings), nil
}

func discoverAll(root string, files []string) []apps.App {
	results := make([][]apps.App, len(Sources))
	var wg sync.WaitGroup
	for i, source := range Sources {
		wg.Go(func() { results[i] = source.Discover(root, files) })
	}
	wg.Wait()
	return withoutTwins(slices.Concat(results...))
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
