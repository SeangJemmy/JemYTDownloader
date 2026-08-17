// Package config persists JemDownloader's small local settings file.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Settings is the persisted user configuration. Kept intentionally small.
type Settings struct {
	OutputDirectory      string `json:"outputDirectory"`
	DefaultQuality       string `json:"defaultQuality"`
	DefaultDownloadType  string `json:"defaultDownloadType"`
	AudioFormat          string `json:"audioFormat"`
	CheckForYtDlpUpdates bool   `json:"checkForYtDlpUpdates"`
}

func Defaults() Settings {
	return Settings{
		OutputDirectory:      "",
		DefaultQuality:       "1080",
		DefaultDownloadType:  "video",
		AudioFormat:          "mp3",
		CheckForYtDlpUpdates: true,
	}
}

// Store loads and saves Settings to a JSON file on disk, tolerating a
// missing or malformed file by falling back to defaults.
type Store struct {
	path string
}

func NewStore(dataDir string) *Store {
	return &Store{path: filepath.Join(dataDir, "settings.json")}
}

func (s *Store) Load() (Settings, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return Defaults(), nil
		}
		return Defaults(), fmt.Errorf("reading settings: %w", err)
	}

	settings := Defaults()
	if err := json.Unmarshal(data, &settings); err != nil {
		// Malformed settings file: don't crash the app, just fall back.
		return Defaults(), nil
	}

	return settings, nil
}

func (s *Store) Save(settings Settings) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("creating settings directory: %w", err)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding settings: %w", err)
	}

	if err := os.WriteFile(s.path, data, 0o644); err != nil {
		return fmt.Errorf("writing settings: %w", err)
	}

	return nil
}
