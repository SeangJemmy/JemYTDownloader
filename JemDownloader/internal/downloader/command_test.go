package downloader

import "testing"

func TestQualitySelector(t *testing.T) {
	if got, want := qualitySelector(0), "bv*[vcodec^=avc1]+ba[acodec^=mp4a]/bv*+ba/b"; got != want {
		t.Errorf("qualitySelector(0) = %q, want %q", got, want)
	}
	if got, want := qualitySelector(1080), "bv*[height<=1080][vcodec^=avc1]+ba[acodec^=mp4a]/bv*[height<=1080]+ba/b[height<=1080]"; got != want {
		t.Errorf("qualitySelector(1080) = %q, want %q", got, want)
	}
	if got, want := qualitySelector(720), "bv*[height<=720][vcodec^=avc1]+ba[acodec^=mp4a]/bv*[height<=720]+ba/b[height<=720]"; got != want {
		t.Errorf("qualitySelector(720) = %q, want %q", got, want)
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
	if want := "/tmp/My Downloads/Jem Downloader/%(title)s.%(ext)s"; args[idx+1] != want {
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
