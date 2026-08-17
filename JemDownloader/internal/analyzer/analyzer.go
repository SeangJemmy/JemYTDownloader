package analyzer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"

	"JemDownloader/internal/platform"
)

// Scope controls whether yt-dlp treats a URL as a single video or as a
// playlist during analysis.
type Scope string

const (
	ScopeSingle   Scope = "single"
	ScopePlaylist Scope = "playlist"
)

// FailureReason classifies why analysis failed, so the caller can show a
// friendly, non-technical message (spec section 31) instead of a raw
// yt-dlp error.
type FailureReason string

const (
	ReasonInvalidURL       FailureReason = "invalid_url"
	ReasonUnsupportedURL   FailureReason = "unsupported_url"
	ReasonUnavailable      FailureReason = "unavailable"
	ReasonNetwork          FailureReason = "network"
	ReasonExtractorFailure FailureReason = "extractor_failure"
	ReasonRequiresSignIn   FailureReason = "requires_sign_in"
	ReasonUnknown          FailureReason = "unknown"
)

// AnalyzeError wraps a failed analysis with a classified reason plus the
// raw underlying detail for an optional "Show Details" panel.
type AnalyzeError struct {
	Reason FailureReason
	Detail string
}

func (e *AnalyzeError) Error() string {
	return fmt.Sprintf("%s: %s", e.Reason, e.Detail)
}

// BuildAnalysisArgs centralizes the yt-dlp argument list used for metadata
// analysis, keeping command assembly out of caller code and easy to test.
func BuildAnalysisArgs(rawURL string, scope Scope, ffmpegLocation string) []string {
	args := []string{"--dump-single-json", "--skip-download", "--no-warnings"}

	if ffmpegLocation != "" {
		args = append(args, "--ffmpeg-location", ffmpegLocation)
	}

	if scope == ScopePlaylist {
		args = append(args, "--yes-playlist", "--flat-playlist")
	} else {
		args = append(args, "--no-playlist")
	}

	// URL last and always its own argument: never interpolated into a
	// shell string.
	args = append(args, rawURL)
	return args
}

type urlShape struct {
	hasListParam   bool
	hasVideoID     bool
	isPlaylistPath bool
}

func parseURLShape(rawURL string) (urlShape, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return urlShape{}, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return urlShape{}, fmt.Errorf("not an http(s) url")
	}

	q := u.Query()
	shape := urlShape{
		hasListParam:   q.Get("list") != "",
		isPlaylistPath: strings.Contains(u.Path, "/playlist"),
	}

	if q.Get("v") != "" {
		shape.hasVideoID = true
	}

	path := strings.Trim(u.Path, "/")
	host := strings.ToLower(u.Host)

	switch {
	case strings.Contains(host, "youtu.be") && path != "":
		shape.hasVideoID = true
	case strings.Contains(path, "shorts/"):
		shape.hasVideoID = true
	case strings.Contains(path, "live/"):
		shape.hasVideoID = true
	case strings.Contains(path, "embed/"):
		shape.hasVideoID = true
	}

	return shape, nil
}

// Analyze runs yt-dlp against rawURL and returns a normalized,
// frontend-ready AnalysisResult. ctx should be canceled by the caller if a
// newer analysis supersedes this one (spec section 7: "cancel any previous
// analysis if the URL changed").
func Analyze(ctx context.Context, ytDlpPath, ffmpegLocation, rawURL string) (*AnalysisResult, error) {
	shape, err := parseURLShape(rawURL)
	if err != nil {
		return nil, &AnalyzeError{Reason: ReasonInvalidURL, Detail: err.Error()}
	}

	scope := ScopeSingle
	if shape.isPlaylistPath || (shape.hasListParam && !shape.hasVideoID) {
		scope = ScopePlaylist
	}

	info, err := runAndParse(ctx, ytDlpPath, BuildAnalysisArgs(rawURL, scope, ffmpegLocation))
	if err != nil {
		return nil, err
	}

	if scope == ScopePlaylist || info.Type == "playlist" {
		return buildPlaylistResult(info), nil
	}

	return buildSingleResult(info, shape.hasListParam && shape.hasVideoID), nil
}

func buildPlaylistResult(info *MediaInfo) *AnalysisResult {
	thumbnail := info.Thumbnail
	if thumbnail == "" && len(info.Entries) > 0 {
		thumbnail = info.Entries[0].Thumbnail
	}

	return &AnalysisResult{
		Kind:          KindPlaylist,
		Title:         info.Title,
		Thumbnail:     thumbnail,
		Uploader:      info.Uploader,
		PlaylistTitle: info.Title,
		PlaylistCount: len(info.Entries),
		Qualities:     PlaylistQualityLadder(),
	}
}

func buildSingleResult(info *MediaInfo, hasPlaylistContext bool) *AnalysisResult {
	kind := KindSingleVideo
	if info.IsLive {
		kind = KindLive
	}

	return &AnalysisResult{
		Kind:               kind,
		Title:              info.Title,
		Thumbnail:          info.Thumbnail,
		Uploader:           info.Uploader,
		DurationSeconds:    info.Duration,
		PlaylistTitle:      info.Playlist,
		HasPlaylistContext: hasPlaylistContext,
		Qualities:          NormalizeQualities(info.Formats),
	}
}

func runAndParse(ctx context.Context, ytDlpPath string, args []string) (*MediaInfo, error) {
	cmd := exec.CommandContext(ctx, ytDlpPath, args...)
	platform.HideConsoleWindow(cmd)
	platform.ForceUTF8Env(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, ctx.Err()
		}
		return nil, classifyRunError(err, stderr.String())
	}

	var info MediaInfo
	if decodeErr := json.Unmarshal(stdout.Bytes(), &info); decodeErr != nil {
		return nil, &AnalyzeError{Reason: ReasonExtractorFailure, Detail: decodeErr.Error()}
	}

	return &info, nil
}

func classifyRunError(runErr error, stderr string) error {
	lower := strings.ToLower(stderr)

	switch {
	case strings.Contains(lower, "unsupported url"):
		return &AnalyzeError{Reason: ReasonUnsupportedURL, Detail: stderr}
	case strings.Contains(lower, "sign in") || strings.Contains(lower, "login") || strings.Contains(lower, "private video"):
		return &AnalyzeError{Reason: ReasonRequiresSignIn, Detail: stderr}
	case strings.Contains(lower, "video unavailable") || strings.Contains(lower, "this video is unavailable") || strings.Contains(lower, "has been removed"):
		return &AnalyzeError{Reason: ReasonUnavailable, Detail: stderr}
	case strings.Contains(lower, "unable to download webpage") || strings.Contains(lower, "temporary failure") || strings.Contains(lower, "network"):
		return &AnalyzeError{Reason: ReasonNetwork, Detail: stderr}
	case strings.Contains(lower, "urlopen error") || strings.Contains(lower, "connection"):
		return &AnalyzeError{Reason: ReasonNetwork, Detail: stderr}
	case stderr == "":
		return &AnalyzeError{Reason: ReasonUnknown, Detail: runErr.Error()}
	default:
		return &AnalyzeError{Reason: ReasonExtractorFailure, Detail: stderr}
	}
}
