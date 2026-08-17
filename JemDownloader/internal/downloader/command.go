package downloader

import (
	"fmt"
	"path/filepath"
)

// progressPrefix marks machine-readable progress lines emitted by our
// custom --progress-template so they can't be confused with yt-dlp's normal
// log output. fieldSep is a control character that will never legitimately
// appear in a filename, keeping the split unambiguous.
const (
	progressPrefix = "JDLP_PROGRESS"
	fieldSep       = "\x1f"
)

var progressTemplate = "download:" + progressPrefix + fieldSep +
	"%(progress.status)s" + fieldSep +
	"%(progress.downloaded_bytes)s" + fieldSep +
	"%(progress.total_bytes)s" + fieldSep +
	"%(progress.total_bytes_estimate)s" + fieldSep +
	"%(progress.speed)s" + fieldSep +
	"%(progress.eta)s" + fieldSep +
	"%(info.playlist_index)s" + fieldSep +
	"%(info.n_entries)s" + fieldSep +
	"%(info.filename)s"

// qualitySelector builds a yt-dlp format selector for the requested height.
// height == 0 means "Best" (spec section 12).
//
// It prefers H.264 video + AAC audio first: YouTube's actual "best" streams
// are often VP9/AV1 + Opus, which play fine in most apps but not in
// QuickTime Player — the player a non-technical macOS user is most likely
// to double-click into. Falling back to the true best-available format
// keeps very high resolutions (e.g. some 4K streams that are AV1-only)
// downloadable even when an H.264 option doesn't exist.
func qualitySelector(height int) string {
	if height <= 0 {
		return "bv*[vcodec^=avc1]+ba[acodec^=mp4a]/bv*+ba/b"
	}
	return fmt.Sprintf(
		"bv*[height<=%d][vcodec^=avc1]+ba[acodec^=mp4a]/bv*[height<=%d]+ba/b[height<=%d]",
		height, height, height,
	)
}

// outputTemplate builds the yt-dlp -o output template for the given scope
// (spec section 15). Unicode/Khmer titles are left untouched; filesystem
// restriction is left to yt-dlp/the OS rather than forced ASCII-only names.
func outputTemplate(outputDir string, scope Scope) string {
	if scope == ScopePlaylist {
		return filepath.Join(outputDir, "%(playlist_title)s", "%(title)s.%(ext)s")
	}
	return filepath.Join(outputDir, "%(title)s.%(ext)s")
}

func commonArgs(req DownloadRequest, ffmpegLocation, archivePath string) []string {
	args := []string{
		"--newline",
		"--no-warnings",
		"--progress-template", progressTemplate,
		"-o", outputTemplate(req.OutputDirectory, req.Scope),
	}

	if ffmpegLocation != "" {
		args = append(args, "--ffmpeg-location", ffmpegLocation)
	}

	if req.Scope == ScopePlaylist {
		args = append(args, "--yes-playlist")
		// A broken/unavailable/private video in a playlist must not stop
		// the rest of the playlist from downloading.
		args = append(args, "--ignore-errors")
		// Only playlists use the download archive (spec section 16): it lets
		// an interrupted playlist safely resume without re-fetching finished
		// items. Applying it to single videos too would make a video
		// permanently "already downloaded" the moment it succeeds once,
		// silently skipping it on every later retry even after the user
		// deletes the file.
		if archivePath != "" {
			args = append(args, "--download-archive", archivePath)
		}
	} else {
		args = append(args, "--no-playlist")
	}

	return args
}

// BuildVideoDownloadArgs builds the yt-dlp argument list for a video
// download. The URL is always appended as its own final argument.
func BuildVideoDownloadArgs(req DownloadRequest, ffmpegLocation, archivePath string) []string {
	args := commonArgs(req, ffmpegLocation, archivePath)
	args = append(args,
		"-f", qualitySelector(req.Quality),
		"--merge-output-format", "mp4",
	)
	args = append(args, req.URL)
	return args
}

// BuildAudioDownloadArgs builds the yt-dlp argument list for an audio-only
// extraction.
func BuildAudioDownloadArgs(req DownloadRequest, ffmpegLocation, archivePath string) []string {
	args := commonArgs(req, ffmpegLocation, archivePath)

	format := string(req.AudioFormat)
	if format == "" {
		format = string(AudioMP3)
	}

	args = append(args,
		// Prefer an AAC/m4a source (matches the "M4A / Best Audio" label and
		// is broadly compatible); fall back to whatever's best if not offered.
		"-f", "ba[acodec^=mp4a]/ba/b",
		"-x",
		"--audio-format", format,
		"--audio-quality", "0",
	)
	args = append(args, req.URL)
	return args
}
