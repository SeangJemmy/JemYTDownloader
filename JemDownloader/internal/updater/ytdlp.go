// Package updater manages the bundled yt-dlp binary's self-update flow.
// yt-dlp's extraction support changes frequently, so it's kept independently
// updatable from the app itself (spec section 27). We never reimplement
// extractor logic here — updating is just refreshing yt-dlp.
package updater

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"JemDownloader/internal/platform"
)

type UpdateInfo struct {
	PreviousVersion string `json:"previousVersion"`
	CurrentVersion  string `json:"currentVersion"`
	Updated         bool   `json:"updated"`
	Message         string `json:"message"`
}

// CurrentVersion reports the installed yt-dlp version string.
func CurrentVersion(ytDlpPath string) (string, error) {
	cmd := exec.Command(ytDlpPath, "--version")
	platform.HideConsoleWindow(cmd)
	platform.ForceUTF8Env(cmd)

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("reading yt-dlp version: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Update runs yt-dlp's own self-updater and verifies the result before
// trusting it.
//
// Callers MUST ensure no download is active before calling this (spec:
// "never update during an active download") — Downloader and Updater are
// intentionally decoupled, so that check belongs at the call site (app.go).
//
// Safety: the current binary is backed up first and only removed once the
// updated binary is confirmed runnable; on any failure the backup is
// restored so the app is never left without a working yt-dlp.
func Update(ytDlpPath string) (*UpdateInfo, error) {
	previousVersion, err := CurrentVersion(ytDlpPath)
	if err != nil {
		return nil, fmt.Errorf("checking current version before update: %w", err)
	}

	backupPath := ytDlpPath + ".bak"
	if err := copyFile(ytDlpPath, backupPath); err != nil {
		return nil, fmt.Errorf("backing up yt-dlp before update: %w", err)
	}
	defer os.Remove(backupPath)

	var stdout, stderr bytes.Buffer
	// "nightly", not "stable": yt-dlp's stable channel can lag YouTube's
	// own changes by weeks, and during that gap downloads can fail
	// outright (e.g. the android_vr client 403 fixed only on nightly as of
	// 2026.08 — https://github.com/yt-dlp/yt-dlp/issues/17456). The
	// maintainers' own guidance for exactly this failure mode is to track
	// nightly. Revisit once a stable release reliably keeps pace again.
	cmd := exec.Command(ytDlpPath, "--update-to", "nightly")
	platform.HideConsoleWindow(cmd)
	platform.ForceUTF8Env(cmd)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	combinedOutput := strings.TrimSpace(stdout.String() + "\n" + stderr.String())

	newVersion, verifyErr := CurrentVersion(ytDlpPath)
	if runErr != nil || verifyErr != nil || newVersion == "" {
		// Update failed or left a broken binary: restore the known-good copy.
		if restoreErr := copyFile(backupPath, ytDlpPath); restoreErr != nil {
			return nil, fmt.Errorf("update failed and restoring previous version also failed: %w", restoreErr)
		}
		detail := combinedOutput
		if detail == "" && runErr != nil {
			detail = runErr.Error()
		}
		return nil, fmt.Errorf("downloader engine update failed, previous version restored: %s", detail)
	}

	return &UpdateInfo{
		PreviousVersion: previousVersion,
		CurrentVersion:  newVersion,
		Updated:         newVersion != previousVersion,
		Message:         combinedOutput,
	}, nil
}

func copyFile(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, data, info.Mode())
}
