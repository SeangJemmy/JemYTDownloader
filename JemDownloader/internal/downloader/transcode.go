package downloader

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"JemDownloader/internal/platform"
)

// DiscoverRecentVideoFiles walks dir (recursively, to also reach a
// playlist's subfolder) and returns .mp4 files modified at or after since.
//
// This exists instead of parsing the final file path out of yt-dlp's own
// output because, on Windows, yt-dlp's console output silently mangles
// non-ASCII filenames (e.g. Khmer) when piped — even with UTF-8 forced via
// environment variables. The file it *writes* is unaffected by that (file
// I/O doesn't go through console encoding), so finding it directly on disk
// sidesteps the problem entirely rather than trying to correctly decode
// text that never arrived intact.
func DiscoverRecentVideoFiles(dir string, since time.Time) ([]string, error) {
	var found []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries rather than aborting the whole scan
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".mp4") {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.ModTime().Before(since) {
			return nil
		}
		found = append(found, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scanning %q for downloaded files: %w", dir, err)
	}

	return found, nil
}

// h264CodecName is what ffprobe reports for H.264 video streams.
const h264CodecName = "h264"

// ProbeVideoCodec reports the codec name of the first video stream in
// filePath (e.g. "h264", "vp9", "av1").
func ProbeVideoCodec(ctx context.Context, ffprobePath, filePath string) (string, error) {
	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=codec_name",
		"-of", "csv=p=0",
		filePath,
	)
	platform.HideConsoleWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("probing video codec: %s", describeExecError(err))
	}
	return strings.TrimSpace(string(out)), nil
}

// describeExecError extracts a subprocess's stderr (captured automatically
// by cmd.Output() into *exec.ExitError.Stderr when cmd.Stderr was left nil)
// so callers get the actual reason a helper binary failed instead of just
// an opaque "exit status 1".
func describeExecError(err error) string {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		return strings.TrimSpace(string(exitErr.Stderr))
	}
	return err.Error()
}

// IsH264 reports whether codecName is (some variant spelling of) H.264.
func IsH264(codecName string) bool {
	return strings.EqualFold(strings.TrimSpace(codecName), h264CodecName)
}

// ProbeDuration reports filePath's duration in seconds.
func ProbeDuration(ctx context.Context, ffprobePath, filePath string) (float64, error) {
	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		filePath,
	)
	platform.HideConsoleWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("probing duration: %s", describeExecError(err))
	}

	duration, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0, fmt.Errorf("parsing duration: %w", err)
	}
	return duration, nil
}

// BuildTranscodeArgs builds the ffmpeg argument list to re-encode inputPath
// to H.264/AAC at outputPath, for playback on devices that don't support
// VP9/AV1 (e.g. car head units). -progress pipe:1 emits machine-readable
// key=value progress lines to stdout, parsed by ParseTranscodeProgressLine.
func BuildTranscodeArgs(inputPath, outputPath string) []string {
	return []string{
		"-y",
		"-i", inputPath,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "20",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
		"-progress", "pipe:1",
		"-nostats",
		"-loglevel", "error",
		outputPath,
	}
}

// TranscodeAccumulator collects ffmpeg's -progress key=value lines (a
// stream of "key=value" lines terminated by "progress=continue" or
// "progress=end") into a single DownloadProgress per batch.
type TranscodeAccumulator struct {
	outTimeMs int64
	speed     float64
}

func NewTranscodeAccumulator() *TranscodeAccumulator {
	return &TranscodeAccumulator{}
}

// ParseTranscodeProgressLine feeds one line into acc and, if line completes
// a progress batch, returns a DownloadProgress reflecting it. totalSeconds
// is the source file's known duration (from ProbeDuration).
func (acc *TranscodeAccumulator) ParseTranscodeProgressLine(line string, totalSeconds float64) (DownloadProgress, bool) {
	line = strings.TrimSpace(line)
	key, value, ok := strings.Cut(line, "=")
	if !ok {
		return DownloadProgress{}, false
	}

	switch key {
	case "out_time_ms":
		if v, err := strconv.ParseInt(value, 10, 64); err == nil {
			acc.outTimeMs = v
		}
	case "speed":
		v := strings.TrimSuffix(value, "x")
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			acc.speed = f
		}
	case "progress":
		// End of this batch: report what we've accumulated.
		outSeconds := float64(acc.outTimeMs) / 1_000_000
		progress := DownloadProgress{Status: "transcoding"}
		if totalSeconds > 0 {
			progress.Percent = outSeconds / totalSeconds * 100
			if progress.Percent > 100 {
				progress.Percent = 100
			}
			if acc.speed > 0 {
				remaining := (totalSeconds - outSeconds) / acc.speed
				if remaining > 0 {
					progress.ETA = int(remaining)
				}
			}
		}
		if value == "end" {
			progress.Percent = 100
			progress.ETA = 0
		}
		return progress, true
	}

	return DownloadProgress{}, false
}
