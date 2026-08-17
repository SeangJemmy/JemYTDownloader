// Package platform provides OS-specific filesystem and shell-integration
// helpers (default folders, opening folders in the native file browser).
package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"JemDownloader/internal/binaries"
)

// DefaultDownloadDir returns ~/Downloads/JemDownloader (or the platform
// equivalent of the user's Downloads directory).
func DefaultDownloadDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home directory: %w", err)
	}
	return filepath.Join(home, "Downloads", "JemDownloader"), nil
}

// AppDataDir returns the directory JemDownloader should use for settings,
// logs, and the download archive.
//
// Windows uses the portable-friendly "data" folder next to the executable.
// macOS writes to ~/Library/Application Support so the .app bundle itself
// stays untouched (required for a valid code signature) and content
// survives app updates.
func AppDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base, err := binaries.AppBaseDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "data"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolving home directory: %w", err)
		}
		return filepath.Join(home, "Library", "Application Support", "JemDownloader"), nil
	default:
		base, err := binaries.AppBaseDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "data"), nil
	}
}

// EnsureDir creates dir (and parents) if it does not already exist.
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}
