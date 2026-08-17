package downloader

import (
	"regexp"
	"strings"
)

// SkipReason categorizes why a playlist item was skipped, so the UI can
// show a plain-English summary instead of yt-dlp's raw, technical message
// (which for "requires sign-in" includes cookie-export instructions and
// wiki links that are meaningless to a non-technical user).
type SkipReason string

const (
	SkipReasonSignIn      SkipReason = "sign_in"
	SkipReasonUnavailable SkipReason = "unavailable"
	SkipReasonOther       SkipReason = "other"
)

// SkippedItem is one playlist entry that yt-dlp couldn't download (e.g.
// unavailable, removed, private) but skipped over rather than aborting the
// whole playlist (spec-adjacent: playlist downloads should keep going past
// a single broken video).
type SkippedItem struct {
	ID             string     `json:"id"`
	Reason         string     `json:"reason"` // raw yt-dlp text, for a "Show Details" panel
	Category       SkipReason `json:"category"`
	FriendlyReason string     `json:"friendlyReason"` // short, non-technical, safe to show inline
}

// perItemErrorPattern matches yt-dlp's per-video error lines, e.g.:
//
//	ERROR: [youtube] abcdEFGHijk: Video unavailable
//	ERROR: [youtube] abcdEFGHijk: Private video. Sign in if you've been granted access to this video
//
// Lines in this shape are tied to a specific video ID, which is how we tell
// "this one item was skipped" apart from a fatal, playlist-wide failure
// (network down, disk full, etc.) that has no such ID prefix.
var perItemErrorPattern = regexp.MustCompile(`^ERROR:\s+\[[\w:-]+\]\s+([\w-]+):\s+(.+)$`)

// ParseSkippedItemLine attempts to parse a line of yt-dlp output as a
// per-item skip notice. Ordinary log/progress lines return ok == false.
func ParseSkippedItemLine(line string) (SkippedItem, bool) {
	matches := perItemErrorPattern.FindStringSubmatch(line)
	if matches == nil {
		return SkippedItem{}, false
	}

	reason := matches[2]
	category, friendly := classifySkipReason(reason)

	return SkippedItem{
		ID:             matches[1],
		Reason:         reason,
		Category:       category,
		FriendlyReason: friendly,
	}, true
}

func classifySkipReason(reason string) (SkipReason, string) {
	lower := strings.ToLower(reason)

	switch {
	case strings.Contains(lower, "sign in") || strings.Contains(lower, "private video"):
		return SkipReasonSignIn, "Requires sign-in"
	case strings.Contains(lower, "unavailable") || strings.Contains(lower, "removed") || strings.Contains(lower, "deleted"):
		return SkipReasonUnavailable, "Unavailable or removed"
	default:
		return SkipReasonOther, "Couldn't be downloaded"
	}
}

// SummarizeSkipped classifies a batch of skipped items and returns a single
// plain-English summary line: specific when every item shares one cause
// (spec section 30/31's wording for "requires sign-in" and "unavailable"),
// a generic fallback otherwise.
func SummarizeSkipped(skipped []SkippedItem) string {
	if len(skipped) == 0 {
		return ""
	}

	allSignIn, allUnavailable := true, true
	for _, item := range skipped {
		if item.Category != SkipReasonSignIn {
			allSignIn = false
		}
		if item.Category != SkipReasonUnavailable {
			allUnavailable = false
		}
	}

	plural := len(skipped) > 1

	switch {
	case allSignIn && plural:
		return "These videos require account access and cannot be downloaded with the current app configuration."
	case allSignIn:
		return "This video requires account access and cannot be downloaded with the current app configuration."
	case allUnavailable && plural:
		return "These videos are unavailable."
	case allUnavailable:
		return "This video is unavailable."
	default:
		return "None of the videos in this playlist could be downloaded."
	}
}
