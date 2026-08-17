//go:build !windows

package platform

import "os/exec"

// HideConsoleWindow is a no-op outside Windows — there's no console window
// concept to hide when launching a subprocess on macOS/Linux.
func HideConsoleWindow(cmd *exec.Cmd) {}
