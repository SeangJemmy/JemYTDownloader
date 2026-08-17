package platform

import (
	"fmt"
	"os/exec"
	"runtime"
)

// OpenFolder reveals path in the native file browser (Finder on macOS,
// Explorer on Windows). It never shells out through a command interpreter:
// the path is passed as a single argument to a fixed executable.
func OpenFolder(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("explorer", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening folder: %w", err)
	}

	// Explorer/Finder/xdg-open are fire-and-forget launchers; don't block on
	// their exit or treat their exit code as failure.
	go func() { _ = cmd.Wait() }()

	return nil
}
