package proc

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// shellCommand runs the line through cmd.exe exactly as typed. Go would otherwise quote it as one argument,
// which cmd.exe doesn't understand.
func shellCommand(line string) *exec.Cmd {
	command := exec.Command("cmd.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + line + `"`}
	return command
}

func ownGroup(*exec.Cmd) {}

// KillTree stops the process and every process it started: dotnet run and package-manager scripts spawn children of their own.
func KillTree(pid int) error {
	out, err := exec.Command("taskkill", "/pid", strconv.Itoa(pid), "/T", "/F").CombinedOutput()
	if err == nil {
		return nil
	}
	if text := strings.TrimSpace(string(out)); text != "" {
		return fmt.Errorf("%s", text)
	}
	return fmt.Errorf("taskkill: %w", err)
}

// detachedAttributes gives the process a hidden console of its own, which what it starts shares, so nothing
// opens a window and nothing hears this terminal close. Leaving the terminal's job is tried first, since some
// terminals end everything in theirs when they close, and given up on where the job doesn't allow it.
func detachedAttributes() []*syscall.SysProcAttr {
	return []*syscall.SysProcAttr{
		{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_BREAKAWAY_FROM_JOB},
		{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW},
	}
}

// stillActive is the exit code Windows gives for a process that hasn't exited.
const stillActive = 259

// Identity tells one run of a pid from a later process given the same number: it is when the process started.
// It reports false when no process has the pid.
func Identity(pid int) (string, bool) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(process)
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil || code != stillActive {
		return "", false
	}
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &created, &exited, &kernel, &user); err != nil {
		return "", false
	}
	return strconv.FormatInt(created.Nanoseconds(), 10), true
}
