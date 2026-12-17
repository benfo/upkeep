//go:build !windows

package proc

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func shellCommand(line string) *exec.Cmd { return exec.Command("/bin/sh", "-c", line) }

// ownGroup puts the process in a group of its own, which its children join.
func ownGroup(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// KillTree stops the process and every process it started, by signalling its group when it leads one.
func KillTree(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGTERM); err == nil {
		return nil
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}

// detachedAttributes gives the process a session of its own, away from this terminal's hangup and interrupt signals.
func detachedAttributes() []*syscall.SysProcAttr {
	return []*syscall.SysProcAttr{{Setsid: true}}
}

// Identity tells one run of a pid from a later process given the same number: it is when the process started.
// It reports false when no process has the pid.
func Identity(pid int) (string, bool) {
	// Linux says in /proc, which needs no other program; elsewhere ps does.
	if stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
		return startedIn(string(stat))
	}
	if _, err := os.Stat("/proc/self/stat"); err == nil {
		return "", false
	}
	out, err := exec.Command("ps", "-o", "lstart=", "-p", strconv.Itoa(pid)).Output()
	started := strings.TrimSpace(string(out))
	return started, err == nil && started != ""
}

// startedIn reads when a process started from its /proc stat line: the 20th field after the command's name,
// which is in brackets and may itself hold spaces and brackets. A process that has exited but not yet been
// collected by its parent still has a line, and doesn't count as running.
func startedIn(stat string) (string, bool) {
	fields := strings.Fields(stat[strings.LastIndex(stat, ")")+1:])
	if len(fields) < 20 || fields[0] == "Z" {
		return "", false
	}
	return fields[19], true
}
