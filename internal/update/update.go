// Package update finds upkeep's latest release and replaces the installed binary with it.
package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Releases is where upkeep's releases are published.
const Releases = "https://github.com/benfo/upkeep/releases"

// maxDownload bounds what is read from the network; an archive is a few megabytes.
const maxDownload = 200 << 20

// Updater reads releases from Base for one platform. The zero value is not usable; start from New.
type Updater struct {
	Base     string
	OS, Arch string
	Client   *http.Client
}

// New reads upkeep's own releases for the platform this binary was built for.
func New() Updater {
	return Updater{Base: Releases, OS: runtime.GOOS, Arch: runtime.GOARCH, Client: http.DefaultClient}
}

// Latest is the newest release's version, without the tag's leading v.
// It comes from where releases/latest redirects, which unlike GitHub's API has no hourly limit.
func (u Updater) Latest(ctx context.Context) (string, error) {
	client := *u.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.Base+"/latest", nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	tag := path.Base(response.Header.Get("Location"))
	if response.StatusCode/100 != 3 || !strings.HasPrefix(tag, "v") {
		return "", fmt.Errorf("%s/latest didn't name a release (HTTP %d)", u.Base, response.StatusCode)
	}
	return strings.TrimPrefix(tag, "v"), nil
}

// Newer reports whether version latest comes after current. Versions are dotted numbers, such as 0.5.1;
// anything from a hyphen or plus on is ignored, and a part that isn't a number counts as zero.
func Newer(latest, current string) bool {
	a, b := numbers(latest), numbers(current)
	for i := range max(len(a), len(b)) {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func numbers(version string) []int {
	version, _, _ = strings.Cut(strings.TrimPrefix(version, "v"), "-")
	version, _, _ = strings.Cut(version, "+")
	var parts []int
	for part := range strings.SplitSeq(version, ".") {
		n, _ := strconv.Atoi(part)
		parts = append(parts, n)
	}
	return parts
}

// Install downloads the release's archive for the platform, checks it against the release's checksums,
// and puts the binary inside it in place of exe. Until the last step exe is untouched.
func (u Updater) Install(ctx context.Context, version, exe string) error {
	archive := fmt.Sprintf("upkeep_%s_%s.tar.gz", u.OS, u.Arch)
	binary := "up"
	if u.OS == "windows" {
		archive = fmt.Sprintf("upkeep_%s_%s.zip", u.OS, u.Arch)
		binary = "up.exe"
	}
	from := u.Base + "/download/v" + version + "/"

	sums, err := u.get(ctx, from+"checksums.txt")
	if err != nil {
		return err
	}
	data, err := u.get(ctx, from+archive)
	if err != nil {
		return err
	}
	if err := verify(archive, data, sums); err != nil {
		return err
	}
	program, err := extract(archive, binary, data)
	if err != nil {
		return err
	}
	return replace(exe, program)
}

func (u Updater) get(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := u.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("couldn't download %s (HTTP %d)", url, response.StatusCode)
	}
	return io.ReadAll(io.LimitReader(response.Body, maxDownload))
}

// verify checks data against the line for name in sums, which is sha256sum's output: "<hex>  <name>".
func verify(name string, data, sums []byte) error {
	for line := range strings.Lines(string(sums)) {
		fields := strings.Fields(line)
		if len(fields) != 2 || strings.TrimPrefix(fields[1], "*") != name {
			continue
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); !strings.EqualFold(got, fields[0]) {
			return fmt.Errorf("%s doesn't match its checksum, so it wasn't installed: expected %s, got %s", name, fields[0], got)
		}
		return nil
	}
	return fmt.Errorf("the release's checksums.txt doesn't list %s", name)
}

// extract returns the file called binary from the zip or tar.gz archive in data.
func extract(archive, binary string, data []byte) ([]byte, error) {
	missing := fmt.Errorf("%s has no %s in it", archive, binary)
	if strings.HasSuffix(archive, ".zip") {
		reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, file := range reader.File {
			if path.Base(file.Name) != binary || file.FileInfo().IsDir() {
				continue
			}
			content, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer content.Close()
			return io.ReadAll(io.LimitReader(content, maxDownload))
		}
		return nil, missing
	}

	unzipped, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	for files := tar.NewReader(unzipped); ; {
		header, err := files.Next()
		if errors.Is(err, io.EOF) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag == tar.TypeReg && path.Base(header.Name) == binary {
			return io.ReadAll(io.LimitReader(files, maxDownload))
		}
	}
}

// replace writes program beside exe and then swaps it in, so exe is never half-written.
// Windows won't overwrite or delete a running program but will rename it, so there the old one is moved aside
// to exe.old first, and RemoveOld deletes it once nothing runs it.
func replace(exe string, program []byte) error {
	next, err := os.CreateTemp(filepath.Dir(exe), ".up-new-*")
	if err != nil {
		return err
	}
	defer os.Remove(next.Name())
	_, err = next.Write(program)
	if closeErr := next.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(next.Name(), 0o755)
	}
	if err != nil {
		return err
	}

	if runtime.GOOS != "windows" {
		return os.Rename(next.Name(), exe)
	}
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(next.Name(), exe); err != nil {
		_ = os.Rename(old, exe)
		return err
	}
	_ = os.Remove(old)
	return nil
}

// RemoveOld deletes the binary an earlier update on Windows moved aside while it was still running.
func RemoveOld(exe string) {
	if runtime.GOOS == "windows" {
		_ = os.Remove(exe + ".old")
	}
}
