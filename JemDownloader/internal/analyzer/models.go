package analyzer

// MediaInfo mirrors the subset of yt-dlp's --dump-single-json output that
// the app cares about. All fields must be treated as optional: yt-dlp JSON
// frequently contains null or missing values depending on the extractor.
type MediaInfo struct {
	Type       string       `json:"_type"`
	ID         string       `json:"id"`
	Title      string       `json:"title"`
	WebpageURL string       `json:"webpage_url"`
	Thumbnail  string       `json:"thumbnail"`
	Duration   float64      `json:"duration"`
	Uploader   string       `json:"uploader"`
	IsLive     bool         `json:"is_live"`
	PlaylistID string       `json:"playlist_id"`
	Playlist   string       `json:"playlist"`
	Formats    []FormatInfo `json:"formats"`
	Entries    []MediaInfo  `json:"entries"`
}

type FormatInfo struct {
	FormatID string  `json:"format_id"`
	Ext      string  `json:"ext"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	FPS      float64 `json:"fps"`
	VCodec   string  `json:"vcodec"`
	ACodec   string  `json:"acodec"`
	TBR      float64 `json:"tbr"`
}

// Kind is the application-level classification of an analyzed URL. It
// intentionally hides yt-dlp/extractor-specific vocabulary from the UI.
type Kind string

const (
	KindSingleVideo              Kind = "single_video"
	KindPlaylist                 Kind = "playlist"
	KindVideoWithPlaylistContext Kind = "video_with_playlist_context"
	KindLive                     Kind = "live"
	KindUnsupported              Kind = "unsupported"
)

// Quality is a single friendly, deduplicated quality option derived from a
// video's available formats (or, for playlists, the fixed "up to" ladder).
type Quality struct {
	Height int    `json:"height"`
	Label  string `json:"label"`
}

// AnalysisResult is the normalized, UI-ready result of analyzing a URL.
type AnalysisResult struct {
	Kind               Kind      `json:"kind"`
	Title              string    `json:"title"`
	Thumbnail          string    `json:"thumbnail"`
	Uploader           string    `json:"uploader"`
	DurationSeconds    float64   `json:"durationSeconds"`
	PlaylistTitle      string    `json:"playlistTitle"`
	PlaylistCount      int       `json:"playlistCount"`
	HasPlaylistContext bool      `json:"hasPlaylistContext"`
	Qualities          []Quality `json:"qualities"`
}
