package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"upkeep/internal/update"
)

// releases serves a release of version for linux and windows on amd64, each archive holding program as the binary.
// It counts the downloads, and corrupt swaps the archives for other bytes after the checksums were taken.
type releases struct {
	*httptest.Server
	downloads int
	corrupt   bool
}

func serveRelease(t *testing.T, version, program string) *releases {
	t.Helper()
	archives := map[string][]byte{
		"upkeep_linux_amd64.tar.gz": tarball(t, "up", program),
		"upkeep_windows_amd64.zip":  zipped(t, "up.exe", program),
	}
	var sums strings.Builder
	for name, data := range archives {
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), name)
	}

	served := &releases{}
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/tag/v"+version, http.StatusFound)
	})
	mux.HandleFunc("/download/v"+version+"/", func(w http.ResponseWriter, r *http.Request) {
		served.downloads++
		name := filepath.Base(r.URL.Path)
		data, ok := archives[name]
		switch {
		case name == "checksums.txt":
			fmt.Fprint(w, sums.String())
		case !ok:
			http.NotFound(w, r)
		case served.corrupt:
			fmt.Fprint(w, "not the archive that was published")
		default:
			_, _ = w.Write(data)
		}
	})
	served.Server = httptest.NewServer(mux)
	t.Cleanup(served.Close)
	return served
}

func (r *releases) updater(os string) update.Updater {
	return update.Updater{Base: r.URL, OS: os, Arch: "amd64", Client: r.Client()}
}

func tarball(t *testing.T, name, content string) []byte {
	t.Helper()
	var out bytes.Buffer
	zipper := gzip.NewWriter(&out)
	files := tar.NewWriter(zipper)
	for _, file := range []struct{ name, content string }{{"README.md", "read me"}, {name, content}} {
		if err := files.WriteHeader(&tar.Header{Name: file.name, Mode: 0o755, Size: int64(len(file.content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := files.Write([]byte(file.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := files.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipper.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func zipped(t *testing.T, name, content string) []byte {
	t.Helper()
	var out bytes.Buffer
	files := zip.NewWriter(&out)
	for _, file := range []struct{ name, content string }{{"README.md", "read me"}, {name, content}} {
		entry, err := files.Create(file.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(file.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := files.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// installed writes a stand-in for the installed binary and returns its path.
func installed(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "up")
	if err := os.WriteFile(exe, []byte("the old program"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func assertInstalled(t *testing.T, exe, want string) {
	t.Helper()
	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("the installed binary is %q, want %q", got, want)
	}
	if entries, _ := os.ReadDir(filepath.Dir(exe)); len(entries) != 1 {
		t.Fatalf("left %d files beside the binary", len(entries)-1)
	}
}

func TestUpdateReplacesTheBinaryWithTheLatestReleaseForThePlatform(t *testing.T) {
	for _, os := range []string{"linux", "windows"} {
		t.Run(os, func(t *testing.T) {
			served := serveRelease(t, "1.3.0", "the new program for "+os)
			exe := installed(t)

			message, err := runUpdate(context.Background(), served.updater(os), "1.2.9", exe, false)

			if err != nil || message != "Updated upkeep from 1.2.9 to 1.3.0." {
				t.Fatalf("said %q, %v", message, err)
			}
			assertInstalled(t, exe, "the new program for "+os)
		})
	}
}

func TestUpdateCheckOnlySaysANewerReleaseExists(t *testing.T) {
	served := serveRelease(t, "1.3.0", "the new program")
	exe := installed(t)

	message, err := runUpdate(context.Background(), served.updater("linux"), "1.2.9", exe, true)

	if err != nil || !strings.Contains(message, "1.3.0 is available; you have 1.2.9") {
		t.Fatalf("said %q, %v", message, err)
	}
	if served.downloads != 0 {
		t.Fatalf("downloaded %d files", served.downloads)
	}
	assertInstalled(t, exe, "the old program")
}

func TestUpdateDownloadsNothingWhenAlreadyOnTheLatestRelease(t *testing.T) {
	served := serveRelease(t, "1.3.0", "the new program")
	for _, current := range []string{"1.3.0", "1.10.0"} {
		exe := installed(t)

		message, err := runUpdate(context.Background(), served.updater("linux"), current, exe, false)

		if err != nil || message != "upkeep "+current+" is the latest release." {
			t.Fatalf("on %s said %q, %v", current, message, err)
		}
		if served.downloads != 0 {
			t.Fatalf("on %s downloaded %d files", current, served.downloads)
		}
		assertInstalled(t, exe, "the old program")
	}
}

func TestADevelopmentBuildRefusesToReplaceItself(t *testing.T) {
	served := serveRelease(t, "1.3.0", "the new program")
	exe := installed(t)

	_, err := runUpdate(context.Background(), served.updater("linux"), "dev", exe, false)

	if err == nil || !strings.Contains(err.Error(), "development build") {
		t.Fatalf("got %v", err)
	}
	assertInstalled(t, exe, "the old program")
}

func TestAFailedUpdateLeavesTheBinaryAsItWas(t *testing.T) {
	t.Run("the archive doesn't match its checksum", func(t *testing.T) {
		served := serveRelease(t, "1.3.0", "the new program")
		served.corrupt = true
		exe := installed(t)

		_, err := runUpdate(context.Background(), served.updater("linux"), "1.2.9", exe, false)

		if err == nil || !strings.Contains(err.Error(), "doesn't match its checksum") {
			t.Fatalf("got %v", err)
		}
		assertInstalled(t, exe, "the old program")
	})
	t.Run("the release has no build for the platform", func(t *testing.T) {
		served := serveRelease(t, "1.3.0", "the new program")
		exe := installed(t)

		_, err := runUpdate(context.Background(), served.updater("plan9"), "1.2.9", exe, false)

		if err == nil || !strings.Contains(err.Error(), "couldn't download") {
			t.Fatalf("got %v", err)
		}
		assertInstalled(t, exe, "the old program")
	})
	t.Run("the releases can't be reached", func(t *testing.T) {
		served := serveRelease(t, "1.3.0", "the new program")
		updater := served.updater("linux")
		served.Close()
		exe := installed(t)

		_, err := runUpdate(context.Background(), updater, "1.2.9", exe, false)

		if err == nil || !strings.Contains(err.Error(), "couldn't find the latest release") {
			t.Fatalf("got %v", err)
		}
		assertInstalled(t, exe, "the old program")
	})
}
