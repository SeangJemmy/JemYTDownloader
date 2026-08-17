//go:build windows

package platform

import (
	"os/exec"
	"syscall"
)

// HideConsoleWindow prevents a console window from flashing on screen when
// a GUI app launches a console subprocess (e.g. yt-dlp) on Windows.
func HideConsoleWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
