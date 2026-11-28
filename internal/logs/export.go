package logs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"devx/internal/desktop"
)

// PlainText joins lines without colour codes, each prefixed with its app when more than one app is in view.
func PlainText(lines []Line, tagged bool, nameOf func(appID string) string) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		if tagged {
			fmt.Fprintf(&b, "[%s] ", nameOf(line.AppID))
		}
		b.WriteString(ansi.Strip(line.Text))
	}
	return b.String()
}

var unsafeName = regexp.MustCompile(`[^\w.-]+`)

// OpenInEditor writes the text to a .log file in the temp folder and opens it in VS Code at the last line,
// or with the system's default app for .log files when `code` isn't on the PATH. It returns the file's path.
func OpenInEditor(text, title string) (string, error) {
	folder := filepath.Join(os.TempDir(), "devx-logs")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	stamp := strings.NewReplacer(":", "-", ".", "-").Replace(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	file := filepath.Join(folder, unsafeName.ReplaceAllString(title, "_")+"-"+stamp+".log")
	if err := os.WriteFile(file, []byte(text+"\n"), 0o644); err != nil {
		return "", err
	}

	lastLine := strings.Count(text, "\n") + 1
	if exec.Command("code", "--goto", fmt.Sprintf("%s:%d", file, lastLine)).Run() != nil {
		if err := desktop.Open(file); err != nil {
			return "", err
		}
	}
	return file, nil
}
