package analyzer

import (
	"encoding/json"
	"testing"
)

func TestBuildAnalysisArgs(t *testing.T) {
	singleArgs := BuildAnalysisArgs("https://youtu.be/abc123", ScopeSingle, "/opt/bin")
	if !containsAll(singleArgs, "--no-playlist", "--ffmpeg-location", "/opt/bin", "https://youtu.be/abc123") {
		t.Fatalf("single scope args missing expected flags: %v", singleArgs)
	}
	if last := singleArgs[len(singleArgs)-1]; last != "https://youtu.be/abc123" {
		t.Fatalf("URL should be the last, standalone argument, got args: %v", singleArgs)
	}

	playlistArgs := BuildAnalysisArgs("https://youtube.com/playlist?list=PL123", ScopePlaylist, "")
	if !containsAll(playlistArgs, "--yes-playlist", "--flat-playlist") {
		t.Fatalf("playlist scope args missing expected flags: %v", playlistArgs)
	}
}

func containsAll(args []string, want ...string) bool {
	set := map[string]bool{}
	for _, a := range args {
		set[a] = true
	}
	for _, w := range want {
		if !set[w] {
			return false
		}
	}
	return true
}

func TestParseURLShape(t *testing.T) {
	cases := []struct {
		name           string
		url            string
		wantList       bool
		wantVideoID    bool
		wantIsPlaylist bool
	}{
		{"plain watch", "https://www.youtube.com/watch?v=abc123", false, true, false},
		{"youtu.be", "https://youtu.be/abc123", false, true, false},
		{"youtu.be with tracking", "https://youtu.be/abc123?si=xyz", false, true, false},
		{"shorts", "https://youtube.com/shorts/abc123", false, true, false},
		{"live", "https://youtube.com/live/abc123", false, true, false},
		{"music", "https://music.youtube.com/watch?v=abc123", false, true, false},
		{"playlist page", "https://youtube.com/playlist?list=PL123", true, false, true},
		{"video with playlist context", "https://youtube.com/watch?v=abc123&list=PL123", true, true, false},
		{"embed", "https://youtube.com/embed/abc123", false, true, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shape, err := parseURLShape(tc.url)
			if err != nil {
				t.Fatalf("parseURLShape(%q) error: %v", tc.url, err)
			}
			if shape.hasListParam != tc.wantList {
				t.Errorf("hasListParam = %v, want %v", shape.hasListParam, tc.wantList)
			}
			if shape.hasVideoID != tc.wantVideoID {
				t.Errorf("hasVideoID = %v, want %v", shape.hasVideoID, tc.wantVideoID)
			}
			if shape.isPlaylistPath != tc.wantIsPlaylist {
				t.Errorf("isPlaylistPath = %v, want %v", shape.isPlaylistPath, tc.wantIsPlaylist)
			}
		})
	}
}

func TestParseURLShapeInvalid(t *testing.T) {
	if _, err := parseURLShape("not a url"); err == nil {
		t.Fatal("expected error for invalid URL")
	}
	if _, err := parseURLShape("ftp://example.com/file"); err == nil {
		t.Fatal("expected error for non-http(s) scheme")
	}
}

// --- Metadata parsing fixtures (spec section 43) ---

func TestBuildSingleResult_NormalVideo(t *testing.T) {
	info := mustParseInfo(t, `{
		"title": "My Video",
		"webpage_url": "https://youtube.com/watch?v=abc",
		"thumbnail": "https://example.com/thumb.jpg",
		"duration": 754.2,
		"uploader": "Some Channel",
		"formats": [{"height": 1080, "vcodec": "avc1"}, {"height": 720, "vcodec": "avc1"}]
	}`)

	result := buildSingleResult(info, false)
	if result.Kind != KindSingleVideo {
		t.Errorf("Kind = %v, want %v", result.Kind, KindSingleVideo)
	}
	if result.Title != "My Video" || result.Uploader != "Some Channel" {
		t.Errorf("unexpected result: %+v", result)
	}
	if len(result.Qualities) != 3 { // Best + 1080 + 720
		t.Errorf("Qualities = %+v, want 3 entries", result.Qualities)
	}
}

func TestBuildResult_MissingDuration(t *testing.T) {
	info := mustParseInfo(t, `{"title": "No Duration", "formats": []}`)
	result := buildSingleResult(info, false)
	if result.DurationSeconds != 0 {
		t.Errorf("DurationSeconds = %v, want 0", result.DurationSeconds)
	}
}

func TestBuildResult_MissingThumbnail(t *testing.T) {
	info := mustParseInfo(t, `{"title": "No Thumb"}`)
	result := buildSingleResult(info, false)
	if result.Thumbnail != "" {
		t.Errorf("Thumbnail = %q, want empty", result.Thumbnail)
	}
}

func TestBuildResult_FormatsWithNullFields(t *testing.T) {
	info := mustParseInfo(t, `{
		"title": "Nulls",
		"formats": [{"height": null, "vcodec": null}, {"height": 1080, "vcodec": "avc1"}]
	}`)
	result := buildSingleResult(info, false)
	if len(result.Qualities) != 2 { // Best + 1080
		t.Errorf("Qualities = %+v, want 2 entries", result.Qualities)
	}
}

func TestBuildPlaylistResult(t *testing.T) {
	info := mustParseInfo(t, `{
		"_type": "playlist",
		"title": "My Playlist",
		"entries": [{"title": "A", "thumbnail": "thumbA.jpg"}, {"title": "B"}]
	}`)
	result := buildPlaylistResult(info)
	if result.Kind != KindPlaylist {
		t.Errorf("Kind = %v, want %v", result.Kind, KindPlaylist)
	}
	if result.PlaylistCount != 2 {
		t.Errorf("PlaylistCount = %v, want 2", result.PlaylistCount)
	}
	if result.Thumbnail != "thumbA.jpg" {
		t.Errorf("Thumbnail = %q, want fallback to first entry", result.Thumbnail)
	}
}

func TestBuildResult_VideoWithPlaylistContext(t *testing.T) {
	info := mustParseInfo(t, `{"title": "Ctx Video", "formats": [{"height": 720, "vcodec": "avc1"}]}`)
	result := buildSingleResult(info, true)
	if !result.HasPlaylistContext {
		t.Error("expected HasPlaylistContext = true")
	}
	if result.Kind != KindSingleVideo {
		t.Errorf("Kind = %v, want %v (default single-video)", result.Kind, KindSingleVideo)
	}
}

func TestBuildResult_Live(t *testing.T) {
	info := mustParseInfo(t, `{"title": "Live Now", "is_live": true}`)
	result := buildSingleResult(info, false)
	if result.Kind != KindLive {
		t.Errorf("Kind = %v, want %v", result.Kind, KindLive)
	}
}

func mustParseInfo(t *testing.T, raw string) *MediaInfo {
	t.Helper()
	var info MediaInfo
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}
	return &info
}
