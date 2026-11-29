//go:build !windows

package desktop

// TerminalFocused can't be asked of the OS here; the terminal's focus reports say instead.
func TerminalFocused() (focused, known bool) { return false, false }
