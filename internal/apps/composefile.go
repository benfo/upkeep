package apps

import "slices"

// ComposeFile is a compose file with the services that docker compose up would start from it.
type ComposeFile struct {
	// Name is the file's repo-relative path.
	Name string
	Apps []App
}

// ComposeFiles are the compose files among the apps that have several services, so that starting them together means something.
func ComposeFiles(list []App) []ComposeFile {
	var files []ComposeFile
	services := map[string]int{}
	for _, app := range list {
		if app.Kind != Compose {
			continue
		}
		services[app.Source]++
		i := slices.IndexFunc(files, func(f ComposeFile) bool { return f.Name == app.Source })
		if i < 0 {
			i = len(files)
			files = append(files, ComposeFile{Name: app.Source})
		}
		if !app.Optional {
			files[i].Apps = append(files[i].Apps, app)
		}
	}
	files = slices.DeleteFunc(files, func(f ComposeFile) bool { return services[f.Name] < 2 || len(f.Apps) == 0 })
	slices.SortFunc(files, func(a, b ComposeFile) int { return CompareText(a.Name, b.Name) })
	return files
}
