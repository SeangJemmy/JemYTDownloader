package downloader

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverRecentVideoFiles(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, "old.mp4"))
	oldPath := filepath.Join(dir, "old.mp4")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(oldPath, old, old); err != nil {
		t.Fatal(err)
	}

	since := time.Now()
	time.Sleep(10 * time.Millisecond)

	// A Khmer title is exactly the case this exists for: no text parsing
	// involved, just a filesystem stat, so Unicode just works.
	writeFile(t, filepath.Join(dir, "សូរិយា (អេតាស៊ីវិល).mp4"))
	writeFile(t, filepath.Join(dir, "not-a-video.txt"))

	playlistDir := filepath.Join(dir, "My Playlist")
	if err := os.MkdirAll(playlistDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(playlistDir, "track 2.mp4"))

	found, err := DiscoverRecentVideoFiles(dir, since)
	if err != nil {
		t.Fatalf("DiscoverRecentVideoFiles: %v", err)
	}

	if len(found) != 2 {
		t.Fatalf("found = %v, want 2 files", found)
	}
	for _, f := range found {
		if f == oldPath {
			t.Errorf("found pre-existing old file %q, should have been excluded by mtime", f)
		}
	}
}

func TestDiscoverRecentVideoFiles_NoneFound(t *testing.T) {
	dir := t.TempDir()
	found, err := DiscoverRecentVideoFiles(dir, time.Now())
	if err != nil {
		t.Fatalf("DiscoverRecentVideoFiles: %v", err)
	}
	if len(found) != 0 {
		t.Errorf("found = %v, want none", found)
	}
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestIsH264(t *testing.T) {
	cases := map[string]bool{
		"h264":   true,
		"H264":   true,
		" h264 ": true,
		"vp9":    false,
		"av1":    false,
		"vp09":   false,
		"":       false,
	}
	for codec, want := range cases {
		if got := IsH264(codec); got != want {
			t.Errorf("IsH264(%q) = %v, want %v", codec, got, want)
		}
	}
}

func TestParseTranscodeProgressLine(t *testing.T) {
	acc := NewTranscodeAccumulator()
	totalSeconds := 100.0

	// Feed a batch of key=value lines as ffmpeg -progress emits them.
	lines := []string{
		"frame=100",
		"out_time_ms=25000000", // 25s of 100s = 25%
		"speed=2.0x",
		"progress=continue",
	}

	var last DownloadProgress
	var gotOK bool
	for _, line := range lines {
		if p, ok := acc.ParseTranscodeProgressLine(line, totalSeconds); ok {
			last, gotOK = p, ok
		}
	}

	if !gotOK {
		t.Fatalf("expected a progress result on the terminating line")
	}
	if last.Status != "transcoding" {
		t.Errorf("Status = %q, want transcoding", last.Status)
	}
	if diff := last.Percent - 25.0; diff > 0.01 || diff < -0.01 {
		t.Errorf("Percent = %f, want 25", last.Percent)
	}
	// Remaining 75s of source at 2x speed = 37.5s wall-clock ETA.
	if last.ETA != 37 {
		t.Errorf("ETA = %d, want 37", last.ETA)
	}
}

func TestParseTranscodeProgressLine_End(t *testing.T) {
	acc := NewTranscodeAccumulator()
	for _, line := range []string{"out_time_ms=99000000", "speed=3.0x"} {
		acc.ParseTranscodeProgressLine(line, 100)
	}
	p, ok := acc.ParseTranscodeProgressLine("progress=end", 100)
	if !ok {
		t.Fatalf("expected a progress result on progress=end")
	}
	if p.Percent != 100 {
		t.Errorf("Percent = %f, want 100 on progress=end", p.Percent)
	}
	if p.ETA != 0 {
		t.Errorf("ETA = %d, want 0 on progress=end", p.ETA)
	}
}

func TestParseTranscodeProgressLine_UnknownDuration(t *testing.T) {
	acc := NewTranscodeAccumulator()
	acc.ParseTranscodeProgressLine("out_time_ms=5000000", 0)
	p, ok := acc.ParseTranscodeProgressLine("progress=continue", 0)
	if !ok {
		t.Fatalf("expected a progress result")
	}
	if p.Percent != 0 {
		t.Errorf("Percent = %f, want 0 when duration is unknown", p.Percent)
	}
}

func TestParseTranscodeProgressLine_NotAProgressLine(t *testing.T) {
	acc := NewTranscodeAccumulator()
	if _, ok := acc.ParseTranscodeProgressLine("not a key=value pair without equals", 100); ok {
		t.Error("expected non key=value line to not produce a progress result")
	}
	if _, ok := acc.ParseTranscodeProgressLine("bitrate=N/A", 100); ok {
		t.Error("expected a non-terminating key to not produce a progress result")
	}
}
