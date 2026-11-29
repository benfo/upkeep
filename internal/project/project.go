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

// NoProjectError says a folder isn't part of a project: it's not in a git repo, and neither it nor a folder above it has the marker file.
type NoProjectError struct {
	Dir string
	// Repos is how many of the folder's own subfolders are git repos, which makes it a folder of projects.
	Repos int
}

func (e *NoProjectError) Error() string { return "no project in " + e.Dir }

// FindRoot is the top folder of the project around cwd: the git repo's, or outside a repo the nearest
// folder at or above cwd that holds the marker file. Anywhere else is a NoProjectError, so that a folder
// of projects is never taken for one project.
func FindRoot(cwd, marker string) (string, error) {
	if root, ok := GitRoot(cwd); ok {
		return root, nil
	}
	start, err := filepath.Abs(cwd)
	if err != nil {
		return "", err
	}
	for dir := start; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(filepath.Join(dir, marker)); err == nil && !info.IsDir() {
			return dir, nil
		}
		if filepath.Dir(dir) == dir {
			return "", &NoProjectError{Dir: start, Repos: reposIn(start)}
		}
	}
}

// GitRoot is the top folder of the git repo around cwd, if it is in one.
func GitRoot(cwd string) (string, bool) {
	command := exec.Command("git", "rev-parse", "--show-toplevel")
	command.Dir = cwd
	out, err := command.Output()
	if err != nil {
		return "", false
	}
	return filepath.Clean(strings.TrimSpace(string(out))), true
}

// reposIn counts the folder's own subfolders that are git repos. It looks no deeper, so it stays quick.
func reposIn(dir string) int {
	entries, _ := os.ReadDir(dir)
	count := 0
	for _, entry := range entries {
		if _, err := os.Stat(filepath.Join(dir, entry.Name(), ".git")); err == nil {
			count++
		}
	}
	return count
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
