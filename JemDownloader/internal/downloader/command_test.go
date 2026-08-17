package downloader

import (
	"strings"
	"testing"
)

func TestQualitySelector(t *testing.T) {
	// The selector expresses only a resolution ceiling; codec preference is
	// handled separately by videoFormatSort (-S), never as a hard [vcodec=]
	// filter here — a hard filter would silently cap every request at
	// whatever height H.264 tops out at on the source site (e.g. YouTube
	// only offers H.264 up to ~1080p, so 4K/8K requests would silently
	// downgrade to 1080p instead of actually reaching 4K/8K).
	if got, want := qualitySelector(0), "bv*+ba/b"; got != want {
		t.Errorf("qualitySelector(0) = %q, want %q", got, want)
	}
	if got, want := qualitySelector(2160), "bv*[height<=2160]+ba/b[height<=2160]"; got != want {
		t.Errorf("qualitySelector(2160) = %q, want %q", got, want)
	}
	if got, want := qualitySelector(1080), "bv*[height<=1080]+ba/b[height<=1080]"; got != want {
		t.Errorf("qualitySelector(1080) = %q, want %q", got, want)
	}
	if got, want := qualitySelector(720), "bv*[height<=720]+ba/b[height<=720]"; got != want {
		t.Errorf("qualitySelector(720) = %q, want %q", got, want)
	}
}

func TestBuildVideoDownloadArgs_UsesFormatSortNotHardCodecFilter(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, Quality: 2160, OutputDirectory: "/tmp/out"}
	args := BuildVideoDownloadArgs(req, "", "")

	if !containsPair(args, "-S", videoFormatSort) {
		t.Errorf("expected -S %q in args: %v", videoFormatSort, args)
	}
	for _, a := range args {
		if strings.Contains(a, "vcodec") && strings.Contains(a, "[") {
			t.Errorf("did not expect a hard [vcodec=] filter in -f, got arg: %q (full args: %v)", a, args)
		}
	}
}

func TestBuildVideoDownloadArgs_SingleIncludesNoPlaylist(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, Quality: 1080, OutputDirectory: "/tmp/out"}
	args := BuildVideoDownloadArgs(req, "/opt/ffmpeg", "/tmp/out/data/downloaded.txt")

	if !contains(args, "--no-playlist") {
		t.Errorf("expected --no-playlist in args: %v", args)
	}
	if contains(args, "--yes-playlist") {
		t.Errorf("did not expect --yes-playlist in args: %v", args)
	}
	if last := args[len(args)-1]; last != req.URL {
		t.Errorf("URL should be the final, standalone argument, got: %v", args)
	}
}

func TestBuildVideoDownloadArgs_SingleNeverUsesArchive(t *testing.T) {
	// A single video must always be re-downloadable, even after a prior
	// successful download: it must never be silently skipped as "already in
	// the archive" (that's what happened when this was untested).
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, OutputDirectory: "/tmp/out"}
	args := BuildVideoDownloadArgs(req, "", "/tmp/out/data/downloaded.txt")

	if contains(args, "--download-archive") {
		t.Errorf("single video download must not use --download-archive: %v", args)
	}
}

func TestBuildVideoDownloadArgs_PlaylistIncludesYesPlaylist(t *testing.T) {
	req := DownloadRequest{URL: "https://youtube.com/playlist?list=PL1", Scope: ScopePlaylist, OutputDirectory: "/tmp/out"}
	args := BuildVideoDownloadArgs(req, "", "/tmp/out/data/downloaded.txt")

	if !contains(args, "--yes-playlist") {
		t.Errorf("expected --yes-playlist in args: %v", args)
	}
	if contains(args, "--no-playlist") {
		t.Errorf("did not expect --no-playlist in args: %v", args)
	}
	if !containsPair(args, "--download-archive", "/tmp/out/data/downloaded.txt") {
		t.Errorf("expected --download-archive for playlist scope: %v", args)
	}
}

func TestBuildAudioDownloadArgs_MP3(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, AudioFormat: AudioMP3, OutputDirectory: "/tmp/out"}
	args := BuildAudioDownloadArgs(req, "", "")

	if !contains(args, "-x") {
		t.Errorf("expected -x in args: %v", args)
	}
	if !containsPair(args, "--audio-format", "mp3") {
		t.Errorf("expected --audio-format mp3 in args: %v", args)
	}
	if !containsPair(args, "-S", "acodec:m4a") {
		t.Errorf("expected -S acodec:m4a (tiebreak, not a hard filter) in args: %v", args)
	}
}

func TestBuildAudioDownloadArgs_DefaultsToMP3WhenEmpty(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, OutputDirectory: "/tmp/out"}
	args := BuildAudioDownloadArgs(req, "", "")

	if !containsPair(args, "--audio-format", "mp3") {
		t.Errorf("expected default --audio-format mp3 in args: %v", args)
	}
}

func TestArgsKeepPathsWithSpacesAsSingleArgument(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, OutputDirectory: "/tmp/My Downloads/Jem Downloader"}
	args := BuildVideoDownloadArgs(req, "", "")

	// -o's value must be one argv element containing the space, never split.
	idx := indexOf(args, "-o")
	if idx == -1 || idx+1 >= len(args) {
		t.Fatalf("-o flag not found with a following value: %v", args)
	}
	if want := "/tmp/My Downloads/Jem Downloader/%(title)s [%(height)sp].%(ext)s"; args[idx+1] != want {
		t.Errorf("-o value = %q, want %q", args[idx+1], want)
	}
}

func TestBuildVideoDownloadArgs_OutputTemplateHasResolutionSuffix(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, OutputDirectory: "/tmp/out"}
	args := BuildVideoDownloadArgs(req, "", "")
	idx := indexOf(args, "-o")
	if idx == -1 || idx+1 >= len(args) {
		t.Fatalf("-o flag not found: %v", args)
	}
	if want := "/tmp/out/%(title)s [%(height)sp].%(ext)s"; args[idx+1] != want {
		t.Errorf("-o value = %q, want %q", args[idx+1], want)
	}
}

func TestQualityLabel(t *testing.T) {
	cases := map[int]string{
		2160: "4K",
		1440: "2K",
		1080: "Full HD",
		720:  "HD",
		480:  "480p",
		360:  "360p",
	}
	for height, want := range cases {
		if got := qualityLabel(height); got != want {
			t.Errorf("qualityLabel(%d) = %q, want %q", height, got, want)
		}
	}
}

func TestBuildVideoDownloadArgs_OutputTemplateUsesFriendlyLabelForExplicitQuality(t *testing.T) {
	cases := map[int]string{
		2160: "/tmp/out/%(title)s [4K].%(ext)s",
		1080: "/tmp/out/%(title)s [Full HD].%(ext)s",
		720:  "/tmp/out/%(title)s [HD].%(ext)s",
		480:  "/tmp/out/%(title)s [480p].%(ext)s",
	}
	for quality, want := range cases {
		req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, Quality: quality, OutputDirectory: "/tmp/out"}
		args := BuildVideoDownloadArgs(req, "", "")
		idx := indexOf(args, "-o")
		if idx == -1 || idx+1 >= len(args) {
			t.Fatalf("-o flag not found: %v", args)
		}
		if args[idx+1] != want {
			t.Errorf("quality=%d: -o value = %q, want %q", quality, args[idx+1], want)
		}
	}
}

func TestBuildAudioDownloadArgs_OutputTemplateHasNoResolutionSuffix(t *testing.T) {
	req := DownloadRequest{URL: "https://youtu.be/abc123", Scope: ScopeSingle, OutputDirectory: "/tmp/out"}
	args := BuildAudioDownloadArgs(req, "", "")
	idx := indexOf(args, "-o")
	if idx == -1 || idx+1 >= len(args) {
		t.Fatalf("-o flag not found: %v", args)
	}
	if want := "/tmp/out/%(title)s.%(ext)s"; args[idx+1] != want {
		t.Errorf("-o value = %q, want %q", args[idx+1], want)
	}
}

func contains(args []string, want string) bool {
	return indexOf(args, want) != -1
}

func containsPair(args []string, flag, value string) bool {
	idx := indexOf(args, flag)
	return idx != -1 && idx+1 < len(args) && args[idx+1] == value
}

func indexOf(args []string, want string) int {
	for i, a := range args {
		if a == want {
			return i
		}
	}
	return -1
}
