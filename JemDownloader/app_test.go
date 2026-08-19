package main

import (
	"testing"
	"time"
)

func TestRetryBackoffFor(t *testing.T) {
	cases := map[int]time.Duration{
		1: 5 * time.Second,
		2: 10 * time.Second,
		3: 20 * time.Second,
		4: 30 * time.Second, // would be 40s uncapped
		5: 30 * time.Second,
	}
	for attempt, want := range cases {
		if got := retryBackoffFor(attempt); got != want {
			t.Errorf("retryBackoffFor(%d) = %v, want %v", attempt, got, want)
		}
	}
}

func TestLooksLikeTransientDownloadError(t *testing.T) {
	cases := map[string]bool{
		"ERROR: unable to download video data: HTTP Error 403: Forbidden":                                                 true,
		"[youtube] Extracting URL: https://youtu.be/abc\nERROR: unable to download video data: HTTP Error 403: Forbidden": true,
		"ERROR: [youtube] 020g-0hhCAU: This video is not available":                                                       true,
		"ERROR: [youtube] abc123: Private video. Sign in if you've been granted access":                                   false,
		"ERROR: This video is unavailable":                                                                                false,
		"ERROR: [youtube] abc123: Video unavailable. This video has been removed by the uploader":                         false,
		"No space left on device": false,
		"":                        false,
	}
	for output, want := range cases {
		if got := looksLikeTransientDownloadError(output); got != want {
			t.Errorf("looksLikeTransientDownloadError(%q) = %v, want %v", output, got, want)
		}
	}
}
