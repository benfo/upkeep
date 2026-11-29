package logs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/desktop"
)

// TextOptions say what goes before each line in plain text.
type TextOptions struct {
	// Stamped puts the time each line arrived first.
	Stamped bool
	// Tagged names each line's app, as when more than one app is in view; NameOf gives the name.
	Tagged bool
	NameOf func(appID string) string
}

// PlainText joins lines without colour codes, each prefixed as the options say.
func PlainText(lines []Line, options TextOptions) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		if options.Stamped {
			b.WriteString(line.Stamp())
		}
		if options.Tagged {
			fmt.Fprintf(&b, "[%s] ", options.NameOf(line.AppID))
		}
		b.WriteString(ansi.Strip(line.Text))
	}
	return b.String()
}

var unsafeName = regexp.MustCompile(`[^\w.-]+`)

// OpenInEditor writes the text to a .log file in the temp folder and opens it in VS Code at the last line,
// or with the system's default app for .log files when `code` isn't on the PATH. It returns the file's path.
func OpenInEditor(text, title string) (string, error) {
	folder := filepath.Join(os.TempDir(), "upkeep-logs")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	stamp := strings.NewReplacer(":", "-", ".", "-").Replace(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	file := filepath.Join(folder, unsafeName.ReplaceAllString(title, "_")+"-"+stamp+".log")
	if err := os.WriteFile(file, []byte(text+"\n"), 0o644); err != nil {
		return "", err
	}

	if err := desktop.Edit(file, strings.Count(text, "\n")+1); err != nil {
		return "", err
	}
	return file, nil
}
