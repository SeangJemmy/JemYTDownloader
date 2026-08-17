//go:build windows

package downloader

import (
	"os/exec"
	"strconv"
	"syscall"
)

// setProcAttrs hides the console window (spec section 23: no console for
// the Windows release) and puts the child in its own process group so the
// whole tree (yt-dlp + its ffmpeg subprocess) can be terminated together.
func setProcAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

// Windows has no POSIX signals, so there is no graceful-interrupt
// equivalent available here; go straight to a forceful tree kill.
func interruptProcessTree(cmd *exec.Cmd) {
	killProcessTree(cmd)
}

// killProcessTree uses taskkill to terminate the whole process tree,
// avoiding orphaned ffmpeg processes. Arguments are passed as an array, not
// through a shell, so this is not vulnerable to injection.
func killProcessTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	_ = kill.Run()
}
