package downloader

// Scope selects whether a download request targets a single video or an
// entire playlist. Mirrors the choice shown for "video inside playlist
// context" URLs (spec section 10).
type Scope string

const (
	ScopeSingle   Scope = "single"
	ScopePlaylist Scope = "playlist"
)

// MediaType selects the download mode (spec section 14).
type MediaType string

const (
	MediaVideo MediaType = "video"
	MediaAudio MediaType = "audio"
)

// AudioFormat selects the audio extraction format (spec section 14).
type AudioFormat string

const (
	AudioMP3  AudioFormat = "mp3"
	AudioBest AudioFormat = "best" // "M4A / Best Audio": keep native audio, no lossy transcode.
)

// DownloadRequest is the frontend-facing request to start a download.
// Quality == 0 means "Best" (spec section 38).
type DownloadRequest struct {
	URL             string      `json:"url"`
	Scope           Scope       `json:"scope"`
	MediaType       MediaType   `json:"mediaType"`
	Quality         int         `json:"quality"`
	AudioFormat     AudioFormat `json:"audioFormat"`
	OutputDirectory string      `json:"outputDirectory"`
}

// DownloadProgress is a normalized, machine-parsed progress update pushed
// to the frontend via Wails events (spec section 17).
type DownloadProgress struct {
	Status       string  `json:"status"`
	Percent      float64 `json:"percent"`
	Downloaded   int64   `json:"downloaded"`
	Total        int64   `json:"total"`
	Speed        float64 `json:"speed"`
	ETA          int     `json:"eta"`
	CurrentIndex int     `json:"currentIndex"`
	TotalItems   int     `json:"totalItems"`
	Filename     string  `json:"filename"`
}
