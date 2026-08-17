package downloader

import "testing"

func TestParseSkippedItemLine(t *testing.T) {
	item, ok := ParseSkippedItemLine("ERROR: [youtube] 00000000000: Video unavailable")
	if !ok {
		t.Fatalf("expected line to parse as a skipped item")
	}
	if item.ID != "00000000000" {
		t.Errorf("ID = %q, want 00000000000", item.ID)
	}
	if item.Reason != "Video unavailable" {
		t.Errorf("Reason = %q, want %q", item.Reason, "Video unavailable")
	}
	if item.Category != SkipReasonUnavailable {
		t.Errorf("Category = %q, want %q", item.Category, SkipReasonUnavailable)
	}
	if item.FriendlyReason != "Unavailable or removed" {
		t.Errorf("FriendlyReason = %q", item.FriendlyReason)
	}
}

func TestParseSkippedItemLine_PrivateVideo(t *testing.T) {
	item, ok := ParseSkippedItemLine("ERROR: [youtube] abcDEF12345: Private video. Sign in if you've been granted access to this video. Use --cookies-from-browser or --cookies for the authentication.")
	if !ok {
		t.Fatalf("expected line to parse as a skipped item")
	}
	if item.ID != "abcDEF12345" {
		t.Errorf("ID = %q", item.ID)
	}
	if item.Category != SkipReasonSignIn {
		t.Errorf("Category = %q, want %q", item.Category, SkipReasonSignIn)
	}
	if item.FriendlyReason != "Requires sign-in" {
		t.Errorf("FriendlyReason = %q", item.FriendlyReason)
	}
}

func TestParseSkippedItemLine_NotAMatch(t *testing.T) {
	cases := []string{
		"[download] Destination: video.mp4",
		"ERROR: unable to download webpage",
		"WARNING: [youtube] some warning",
		"",
	}
	for _, line := range cases {
		if _, ok := ParseSkippedItemLine(line); ok {
			t.Errorf("expected %q to not parse as a skipped item", line)
		}
	}
}

func TestSummarizeSkipped_AllSignIn(t *testing.T) {
	skipped := []SkippedItem{
		{ID: "a", Category: SkipReasonSignIn},
		{ID: "b", Category: SkipReasonSignIn},
	}
	got := SummarizeSkipped(skipped)
	want := "These videos require account access and cannot be downloaded with the current app configuration."
	if got != want {
		t.Errorf("SummarizeSkipped() = %q, want %q", got, want)
	}
}

func TestSummarizeSkipped_SingleSignIn(t *testing.T) {
	skipped := []SkippedItem{{ID: "a", Category: SkipReasonSignIn}}
	got := SummarizeSkipped(skipped)
	want := "This video requires account access and cannot be downloaded with the current app configuration."
	if got != want {
		t.Errorf("SummarizeSkipped() = %q, want %q", got, want)
	}
}

func TestSummarizeSkipped_AllUnavailable(t *testing.T) {
	skipped := []SkippedItem{
		{ID: "a", Category: SkipReasonUnavailable},
		{ID: "b", Category: SkipReasonUnavailable},
	}
	got := SummarizeSkipped(skipped)
	want := "These videos are unavailable."
	if got != want {
		t.Errorf("SummarizeSkipped() = %q, want %q", got, want)
	}
}

func TestSummarizeSkipped_Mixed(t *testing.T) {
	skipped := []SkippedItem{
		{ID: "a", Category: SkipReasonSignIn},
		{ID: "b", Category: SkipReasonUnavailable},
	}
	got := SummarizeSkipped(skipped)
	want := "None of the videos in this playlist could be downloaded."
	if got != want {
		t.Errorf("SummarizeSkipped() = %q, want %q", got, want)
	}
}

func TestSummarizeSkipped_Empty(t *testing.T) {
	if got := SummarizeSkipped(nil); got != "" {
		t.Errorf("SummarizeSkipped(nil) = %q, want empty", got)
	}
}
