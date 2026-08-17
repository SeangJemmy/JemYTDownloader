package downloader

import "testing"

func TestParseProgressLine(t *testing.T) {
	line := "JDLP_PROGRESS\x1fdownloading\x1f18874368\x1f26318848\x1fNA\x1f5033164.8\x1f7\x1f3\x1f12\x1fVideo Title.mp4"

	progress, ok := ParseProgressLine(line)
	if !ok {
		t.Fatalf("expected line to parse as progress")
	}

	if progress.Status != "downloading" {
		t.Errorf("Status = %q, want downloading", progress.Status)
	}
	if progress.Downloaded != 18874368 {
		t.Errorf("Downloaded = %d, want 18874368", progress.Downloaded)
	}
	if progress.Total != 26318848 {
		t.Errorf("Total = %d, want 26318848", progress.Total)
	}
	if progress.CurrentIndex != 3 || progress.TotalItems != 12 {
		t.Errorf("CurrentIndex/TotalItems = %d/%d, want 3/12", progress.CurrentIndex, progress.TotalItems)
	}
	if progress.ETA != 7 {
		t.Errorf("ETA = %d, want 7", progress.ETA)
	}
	if progress.Filename != "Video Title.mp4" {
		t.Errorf("Filename = %q", progress.Filename)
	}

	wantPercent := 18874368.0 / 26318848.0 * 100
	if diff := progress.Percent - wantPercent; diff > 0.001 || diff < -0.001 {
		t.Errorf("Percent = %f, want %f", progress.Percent, wantPercent)
	}
}

func TestParseProgressLine_NAValues(t *testing.T) {
	line := "JDLP_PROGRESS\x1fdownloading\x1f1024\x1fNA\x1fNA\x1fNA\x1fNA\x1fNA\x1fNA\x1fvideo.mp4"

	progress, ok := ParseProgressLine(line)
	if !ok {
		t.Fatalf("expected line to parse as progress")
	}
	if progress.Total != 0 {
		t.Errorf("Total = %d, want 0 when unknown", progress.Total)
	}
	if progress.Percent != 0 {
		t.Errorf("Percent = %f, want 0 when total unknown", progress.Percent)
	}
}

func TestParseProgressLine_NotAProgressLine(t *testing.T) {
	if _, ok := ParseProgressLine("[download] Destination: video.mp4"); ok {
		t.Error("expected ordinary log line to not parse as progress")
	}
}
