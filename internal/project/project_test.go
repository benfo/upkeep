package project

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const marker = ".marker.json"

func TestFindRootIsTheGitReposTopFolderFromAnywhereInside(t *testing.T) {
	base := outsideAnyRepo(t)
	gitInit(t, filepath.Join(base, "shop"))
	nested := folder(t, base, "shop", "src", "api")

	root, err := FindRoot(nested, marker)
	if err != nil {
		t.Fatal(err)
	}
	assertSameFolder(t, root, filepath.Join(base, "shop"))
}

func TestFindRootOutsideARepoIsTheNearestFolderUpwardWithTheMarker(t *testing.T) {
	base := outsideAnyRepo(t)
	nested := folder(t, base, "shop", "tools", "docs", "pages")
	touch(t, filepath.Join(base, "shop", marker))
	touch(t, filepath.Join(base, "shop", "tools", "docs", marker))

	root, err := FindRoot(nested, marker)
	if err != nil {
		t.Fatal(err)
	}
	assertSameFolder(t, root, filepath.Join(base, "shop", "tools", "docs"))
}

func TestFindRootRefusesAFolderOfProjectsAndCountsItsRepos(t *testing.T) {
	base := outsideAnyRepo(t)
	gitInit(t, filepath.Join(base, "shop"))
	gitInit(t, filepath.Join(base, "blog"))
	folder(t, base, "notes")

	_, err := FindRoot(base, marker)
	var none *NoProjectError
	if !errors.As(err, &none) {
		t.Fatalf("got %v", err)
	}
	if none.Repos != 2 {
		t.Fatalf("counted %d repos", none.Repos)
	}
	assertSameFolder(t, none.Dir, base)
}

func TestFindRootRefusesAPlainFolder(t *testing.T) {
	base := outsideAnyRepo(t)
	nested := folder(t, base, "scratch")

	_, err := FindRoot(nested, marker)
	var none *NoProjectError
	if !errors.As(err, &none) || none.Repos != 0 {
		t.Fatalf("got %v", err)
	}
}

// outsideAnyRepo is a temp folder git treats as outside any repo, even when the temp folder itself is inside one.
func outsideAnyRepo(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(base))
	return base
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "--quiet", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func folder(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func touch(t *testing.T, file string) {
	t.Helper()
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

// assertSameFolder compares folders rather than paths, since git and the OS can spell one folder two ways.
func assertSameFolder(t *testing.T, got, want string) {
	t.Helper()
	a, errA := os.Stat(got)
	b, errB := os.Stat(want)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		t.Fatalf("got %s, want %s", got, want)
	}
}
