package desktop

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getConsoleWindow = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")

// TerminalFocused asks Windows whether the terminal upkeep runs in is the foreground window,
// since the Windows console doesn't pass focus reports on. The terminal is the console window itself,
// or a window of a process upkeep runs under, such as Windows Terminal or VS Code.
func TerminalFocused() (focused, known bool) {
	foreground := windows.GetForegroundWindow()
	if foreground == 0 {
		return false, false
	}
	if console, _, _ := getConsoleWindow.Call(); console != 0 && windows.HWND(console) == foreground {
		return true, true
	}
	var owner uint32
	if _, err := windows.GetWindowThreadProcessId(foreground, &owner); err != nil {
		return false, false
	}
	parents, err := parentProcesses()
	if err != nil {
		return false, false
	}
	pid := uint32(os.Getpid())
	for range 64 {
		if pid == owner {
			return true, true
		}
		parent, ok := parents[pid]
		if !ok || parent == pid || parent == 0 {
			break
		}
		pid = parent
	}
	return false, true
}

// parentProcesses maps every process to its parent.
func parentProcesses() (map[uint32]uint32, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snapshot)

	parents := map[uint32]uint32{}
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		parents[entry.ProcessID] = entry.ParentProcessID
	}
	return parents, nil
}
