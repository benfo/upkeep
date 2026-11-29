package proc

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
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
