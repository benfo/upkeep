package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"upkeep/internal/config"
	"upkeep/internal/project"
)

func TestInitOutsideARepoWritesTheFileInTheFolderAndLeavesAnExistingOneAlone(t *testing.T) {
	dir := outsideAnyRepo(t)
	var out bytes.Buffer

	if err := initProject(dir, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "Created ") {
		t.Fatalf("said %q", out.String())
	}
	if _, err := config.Load(dir); err != nil {
		t.Fatalf("wrote a file upkeep can't read: %v", err)
	}
	if root, err := project.FindRoot(dir, config.File); err != nil || root != dir {
		t.Fatalf("the folder is still not a project: %s %v", root, err)
	}

	edited := []byte(`{"hidden": ["node:web"]}`)
	if err := os.WriteFile(config.Path(dir), edited, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := initProject(dir, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "already there") {
		t.Fatalf("said %q", out.String())
	}
	if text, _ := os.ReadFile(config.Path(dir)); !bytes.Equal(text, edited) {
		t.Fatalf("wrote over the file:\n%s", text)
	}
}

func TestInitInsideARepoWritesTheFileInItsTopFolder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := outsideAnyRepo(t)
	if out, err := exec.Command("git", "init", "--quiet", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	nested := filepath.Join(dir, "src", "api")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := initProject(nested, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(config.Path(dir)); err != nil {
		t.Fatalf("no file in the top folder: %v", err)
	}
	if _, err := os.Stat(config.Path(nested)); err == nil {
		t.Fatal("wrote a file in the subfolder, where upkeep doesn't read it")
	}
}

func TestTheRefusalPointsAFolderOfReposAtItsReposAndAnyOtherFolderAtInit(t *testing.T) {
	plain := noProjectMessage(&project.NoProjectError{Dir: "/work/scratch"})
	if !strings.Contains(plain, "/work/scratch") || !strings.Contains(plain, "up init") {
		t.Fatalf("plain folder: %q", plain)
	}
	for repos, want := range map[int]string{1: "holds a git repo", 12: "holds 12 git repos"} {
		message := noProjectMessage(&project.NoProjectError{Dir: "/work", Repos: repos})
		if !strings.Contains(message, want) || strings.Contains(message, "init") {
			t.Fatalf("%d repos: %q", repos, message)
		}
	}
}

// outsideAnyRepo is a temp folder git treats as outside any repo, even when the temp folder itself is inside one.
func outsideAnyRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	return dir
}
