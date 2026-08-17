// Package logging sets up JemDownloader's small local log file
// (spec section 32). It never logs secrets, and truncates the file at
// startup once it grows past a modest size instead of growing unbounded.
package logging

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const maxLogBytes = 5 * 1024 * 1024 // 5MB

// New opens (creating and rotating as needed) data/logs/app.log under
// dataDir and returns a logger writing to it. The returned func closes the
// underlying file.
func New(dataDir string) (*log.Logger, func() error, error) {
	logDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("creating log directory: %w", err)
	}

	logPath := filepath.Join(logDir, "app.log")

	if info, err := os.Stat(logPath); err == nil && info.Size() > maxLogBytes {
		_ = os.Remove(logPath)
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("opening log file: %w", err)
	}

	logger := log.New(f, "", log.LstdFlags)
	return logger, f.Close, nil
}
