// Package desktop reaches outside the terminal: notifications, the clipboard, the browser and the title bar.
package desktop

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	"github.com/atotto/clipboard"
	"github.com/gen2brain/beeep"
	"github.com/pkg/browser"
)

// windowsTerminalAppID makes toasts carry Windows Terminal's name and icon.
const windowsTerminalAppID = "Microsoft.WindowsTerminal_8wekyb3d8bbwe!App"

func init() {
	beeep.AppName = "upkeep"
	if runtime.GOOS == "windows" && os.Getenv("WT_SESSION") != "" {
		beeep.AppName = windowsTerminalAppID
	}
	// The browser package prints the opener's output, which would draw over the screen.
	browser.Stdout, browser.Stderr = io.Discard, io.Discard
}

// Notify shows a desktop notification in the background. Failures are ignored: a missing toast must never disturb the services.
func Notify(title, message string) {
	go func() {
		defer func() { _ = recover() }()
		_ = beeep.Notify(title, message, "")
	}()
}

// Copy puts text on the clipboard.
func Copy(text string) error { return clipboard.WriteAll(text) }

// Open opens a URL in the browser, or a file with its default app.
// Edit opens the file in VS Code at the line, or with the system's default app for it when `code` isn't on the PATH.
func Edit(file string, line int) error {
	if exec.Command("code", "--goto", fmt.Sprintf("%s:%d", file, line)).Run() == nil {
		return nil
	}
	return Open(file)
}

func Open(target string) error {
	if _, err := os.Stat(target); err == nil {
		return browser.OpenFile(target)
	}
	return browser.OpenURL(target)
}

// TitleSequence sets the terminal tab's title with the xterm OSC 0 sequence that Windows Terminal and others follow.
// An empty title hands the tab back to the terminal's own naming.
func TitleSequence(title string) string { return fmt.Sprintf("\x1b]0;%s\x07", title) }
