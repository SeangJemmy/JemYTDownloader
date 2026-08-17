package downloader

import (
	"strconv"
	"strings"
)

// ParseProgressLine attempts to parse a single line of yt-dlp output as a
// structured progress update (emitted via our custom --progress-template).
// Ordinary log lines return ok == false and should be handled separately
// (e.g. for logging or error detection).
func ParseProgressLine(line string) (DownloadProgress, bool) {
	line = strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(line, progressPrefix+fieldSep) {
		return DownloadProgress{}, false
	}

	fields := strings.Split(line, fieldSep)
	// prefix, status, downloaded, total, totalEstimate, speed, eta, playlistIndex, nEntries, filename
	if len(fields) != 10 {
		return DownloadProgress{}, false
	}

	downloaded := parseInt64(fields[2])
	total := parseInt64(fields[3])
	if total == 0 {
		total = parseInt64(fields[4]) // fall back to total_bytes_estimate
	}

	progress := DownloadProgress{
		Status:       fields[1],
		Downloaded:   downloaded,
		Total:        total,
		Speed:        parseFloat(fields[5]),
		ETA:          int(parseFloat(fields[6])),
		CurrentIndex: parseInt(fields[7]),
		TotalItems:   parseInt(fields[8]),
		Filename:     fields[9],
	}

	if total > 0 {
		progress.Percent = float64(downloaded) / float64(total) * 100
		if progress.Percent > 100 {
			progress.Percent = 100
		}
	}

	return progress, true
}

// yt-dlp emits "NA" in templates for fields that aren't known yet; treat
// that (and any other unparsable value) as zero rather than erroring.

func parseInt64(s string) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}
