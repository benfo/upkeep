// Package project finds the repo upkeep works in and the files in it.
package project

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

var skipDirs = map[string]bool{"node_modules": true, "bin": true, "obj": true, "dist": true, ".git": true}

// FindRoot is the git repo's top folder, or cwd outside a repo.
func FindRoot(cwd string) string {
	command := exec.Command("git", "rev-parse", "--show-toplevel")
	command.Dir = cwd
	out, err := command.Output()
	if err != nil {
		return cwd
	}
	return filepath.Clean(strings.TrimSpace(string(out)))
}

// ListFiles returns repo-relative paths with forward slashes. Untracked files count, so new projects show up.
func ListFiles(root string) ([]string, error) {
	command := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard")
	command.Dir = root
	if out, err := command.Output(); err == nil {
		return strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' || r == '\r' }), nil
	}
	return walk(root, "")
}

func walk(root, dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		relative := path.Join(dir, entry.Name())
		if !entry.IsDir() {
			files = append(files, relative)
			continue
		}
		if skipDirs[entry.Name()] {
			continue
		}
		nested, err := walk(root, relative)
		if err != nil {
			return nil, err
		}
		files = append(files, nested...)
	}
	return files, nil
}
