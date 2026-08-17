// Package binaries locates the yt-dlp and FFmpeg helper executables bundled
// with the application, handling the different layouts used by the Windows
// portable release and the macOS .app bundle.
package binaries

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

var ErrBinaryNotFound = errors.New("required binary not found")

// AppBaseDir returns the directory the application should treat as its base
// for locating bundled resources.
//
// On Windows this is the directory containing the executable (portable
// layout: JemDownloader.exe next to bin/). On macOS this is the Contents/
// directory of the .app bundle when running from one, otherwise the
// directory containing the executable (development layout).
func AppBaseDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolving executable path: %w", err)
	}

	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", fmt.Errorf("resolving executable symlinks: %w", err)
	}

	exeDir := filepath.Dir(exePath)

	if runtime.GOOS == "darwin" {
		// Packaged layout: .../JemDownloader.app/Contents/MacOS/JemDownloader
		if filepath.Base(exeDir) == "MacOS" {
			contentsDir := filepath.Dir(exeDir)
			if filepath.Base(contentsDir) == "Contents" {
				return contentsDir, nil
			}
		}
	}

	return exeDir, nil
}

// binaryCandidates returns, in priority order, the paths that should be
// checked for a given helper binary name (without platform extension).
func binaryCandidates(baseDir, name string) []string {
	exeName := name
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}

	var candidates []string

	if runtime.GOOS == "darwin" {
		// Packaged macOS layout: Contents/Resources/bin/<name>
		candidates = append(candidates, filepath.Join(baseDir, "Resources", "bin", exeName))
	}

	// Windows portable layout and general dev layout: <base>/bin/<name>
	candidates = append(candidates, filepath.Join(baseDir, "bin", exeName))

	return candidates
}

// locate resolves a helper binary by name, falling back to the system PATH
// for development convenience when it is not bundled next to the app.
func locate(name string) (string, error) {
	baseDir, err := AppBaseDir()
	if err != nil {
		return "", err
	}

	for _, candidate := range binaryCandidates(baseDir, name) {
		if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
			return candidate, nil
		}
	}

	// Development fallback: allow a system-installed binary so `wails dev`
	// works without a full packaging pass. Production releases always find
	// the bundled binary above first.
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}

	return "", fmt.Errorf("%w: %s", ErrBinaryNotFound, name)
}

func YtDlpPath() (string, error) {
	return locate("yt-dlp")
}

func FFmpegPath() (string, error) {
	return locate("ffmpeg")
}

func FFprobePath() (string, error) {
	return locate("ffprobe")
}

// ValidateAll checks that all required helper binaries can be located,
// returning a map of binary name to the error encountered (if any).
func ValidateAll() map[string]error {
	results := map[string]error{}

	if _, err := YtDlpPath(); err != nil {
		results["yt-dlp"] = err
	}
	if _, err := FFmpegPath(); err != nil {
		results["ffmpeg"] = err
	}
	if _, err := FFprobePath(); err != nil {
		results["ffprobe"] = err
	}

	return results
}
