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

// videoFormatSort is a yt-dlp -S (format sort) spec: maximize resolution
// first (yt-dlp's own default priority), then, only among formats that tie
// on resolution, prefer H.264 video + AAC/m4a audio for QuickTime
// compatibility. Putting the codec preference in -S rather than as a hard
// [vcodec^=avc1] filter on -f matters: YouTube only offers H.264 up to
// ~1080p, so a hard filter would silently cap every request at 1080p —
// even "Best" or an explicit 4K pick — because yt-dlp accepts the first
// selector alternative that resolves to *any* matching format, not the one
// that best satisfies the request. Sorting still finds true 4K/8K
// (VP9/AV1-only on YouTube) when that's what was actually asked for.
const videoFormatSort = "res,vcodec:h264,acodec:m4a"

// qualitySelector builds a yt-dlp -f format selector expressing only the
// resolution ceiling. height == 0 means "Best" (spec section 12); codec
// preference is handled separately by videoFormatSort.
func qualitySelector(height int) string {
	if height <= 0 {
		return "bv*+ba/b"
	}
	return fmt.Sprintf("bv*[height<=%d]+ba/b[height<=%d]", height, height)
}

// qualityLabel returns a short, friendly resolution tag for a filename
// suffix, matching the same names shown in the app's own quality picker
// (analyzer.labelForHeight) — "4K" reads better in a filename than "2160p".
// Falls back to the raw height for resolutions with no common name.
func qualityLabel(height int) string {
	switch height {
	case 2160:
		return "4K"
	case 1440:
		return "2K"
	case 1080:
		return "Full HD"
	case 720:
		return "HD"
	default:
		return fmt.Sprintf("%dp", height)
	}
}

// outputTemplate builds the yt-dlp -o output template for the given scope
// (spec section 15). Unicode/Khmer titles are left untouched; filesystem
// restriction is left to yt-dlp/the OS rather than forced ASCII-only names.
// Video downloads get a friendly resolution suffix like "[4K]" or "[HD]".
// "Best" (quality 0) is the exception: the actual resolution isn't known
// until yt-dlp picks a format at download time, so it falls back to
// yt-dlp's own dynamic height field instead of a name we can't know yet.
// Audio-only extractions don't have a video height, so they get neither.
func outputTemplate(outputDir string, scope Scope, includeResolution bool, quality int) string {
	filename := "%(title)s.%(ext)s"
	if includeResolution {
		if quality > 0 {
			filename = "%(title)s [" + qualityLabel(quality) + "].%(ext)s"
		} else {
			filename = "%(title)s [%(height)sp].%(ext)s"
		}
	}
	if scope == ScopePlaylist {
		return filepath.Join(outputDir, "%(playlist_title)s", filename)
	}
	return filepath.Join(outputDir, filename)
}

func commonArgs(req DownloadRequest, ffmpegLocation, archivePath string, includeResolution bool) []string {
	args := []string{
		"--newline",
		"--no-warnings",
		"--progress-template", progressTemplate,
		"-o", outputTemplate(req.OutputDirectory, req.Scope, includeResolution, req.Quality),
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
	args := commonArgs(req, ffmpegLocation, archivePath, true)
	args = append(args,
		"-f", qualitySelector(req.Quality),
		"-S", videoFormatSort,
		"--merge-output-format", "mp4",
	)
	args = append(args, req.URL)
	return args
}

// BuildAudioDownloadArgs builds the yt-dlp argument list for an audio-only
// extraction.
func BuildAudioDownloadArgs(req DownloadRequest, ffmpegLocation, archivePath string) []string {
	args := commonArgs(req, ffmpegLocation, archivePath, false)

	format := string(req.AudioFormat)
	if format == "" {
		format = string(AudioMP3)
	}

	args = append(args,
		"-f", "ba/b",
		// Prefer an AAC/m4a source as a tiebreak only (matches the "M4A /
		// Best Audio" label) — same reasoning as videoFormatSort: a hard
		// [acodec^=mp4a] filter could skip a genuinely higher-quality
		// audio-only stream just to force mp4a.
		"-S", "acodec:m4a",
		"-x",
		"--audio-format", format,
		"--audio-quality", "0",
	)
	args = append(args, req.URL)
	return args
}
