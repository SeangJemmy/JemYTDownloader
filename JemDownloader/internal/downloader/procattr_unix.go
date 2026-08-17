//go:build !windows

package downloader

import (
	"os/exec"
	"syscall"
)

// setProcAttrs puts the child in its own process group so cancellation can
// reach yt-dlp's ffmpeg subprocess too, not just the direct child.
func setProcAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// interruptProcessTree sends SIGINT to the whole process group, giving
// yt-dlp/ffmpeg a chance to shut down cleanly (e.g. finish muxing what it
// has) rather than leaving a corrupt partial file.
func interruptProcessTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
}

// killProcessTree forcibly terminates the whole process group.
func killProcessTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
