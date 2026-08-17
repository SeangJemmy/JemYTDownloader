package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"JemDownloader/internal/analyzer"
	"JemDownloader/internal/binaries"
	"JemDownloader/internal/config"
	"JemDownloader/internal/downloader"
	"JemDownloader/internal/logging"
	"JemDownloader/internal/platform"
	"JemDownloader/internal/updater"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the Wails-bound backend. Its exported methods are the entire
// frontend-facing API (spec section 38); everything else is private
// implementation detail.
type App struct {
	ctx context.Context

	dataDir      string
	settingsPath string
	logger       *log.Logger
	logClose     func() error

	settingsMu sync.Mutex
	settings   config.Settings

	downloader *downloader.Downloader

	analyzeMu     sync.Mutex
	analyzeCancel context.CancelFunc

	startupMu   sync.Mutex
	startupInfo StartupInfo
}

// StartupInfo tells the frontend whether the app is ready to use, and if
// not, what's missing (spec section 5).
type StartupInfo struct {
	Ready              bool     `json:"ready"`
	MissingBinaries    []string `json:"missingBinaries"`
	MissingBinaryHints []string `json:"missingBinaryHints"`
	OutputDirectory    string   `json:"outputDirectory"`
}

// FriendlyError is a human-readable message plus optional raw detail for an
// expandable "Show Details" panel (spec section 31).
type FriendlyError struct {
	Message string `json:"message"`
	Detail  string `json:"detail"`
}

// AnalyzeResponse carries either a result or a friendly error, never a raw
// Go error, so the frontend has one consistent shape to branch on.
type AnalyzeResponse struct {
	Result *analyzer.AnalysisResult `json:"result,omitempty"`
	Error  *FriendlyError           `json:"error,omitempty"`
}

func NewApp() *App {
	return &App{
		downloader: downloader.New(),
		settings:   config.Defaults(),
	}
}

// startup runs once when Wails starts the app (spec section 5: resolve
// paths, locate binaries, load settings, resolve/create the download
// folder). It must never crash the app even if binaries are missing.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	info := StartupInfo{Ready: true}

	dataDir, err := platform.AppDataDir()
	if err != nil {
		dataDir = "."
	}
	a.dataDir = dataDir
	_ = platform.EnsureDir(a.dataDir)

	logger, closeFn, err := logging.New(a.dataDir)
	if err == nil {
		a.logger = logger
		a.logClose = closeFn
	} else {
		a.logger = log.New(discardWriter{}, "", 0)
	}

	a.logger.Printf("startup: OS=%s ARCH=%s", runtime.GOOS, runtime.GOARCH)

	store := config.NewStore(a.dataDir)
	settings, err := store.Load()
	if err != nil {
		a.logger.Printf("startup: failed to load settings: %v", err)
		settings = config.Defaults()
	}

	outputDir := settings.OutputDirectory
	if outputDir == "" {
		if def, err := platform.DefaultDownloadDir(); err == nil {
			outputDir = def
		}
	}
	if err := platform.EnsureDir(outputDir); err != nil {
		a.logger.Printf("startup: failed to create output directory %q: %v", outputDir, err)
		if def, defErr := platform.DefaultDownloadDir(); defErr == nil {
			outputDir = def
			_ = platform.EnsureDir(outputDir)
		}
	}
	settings.OutputDirectory = outputDir

	a.settingsMu.Lock()
	a.settings = settings
	a.settingsMu.Unlock()
	_ = store.Save(settings)

	missing := binaries.ValidateAll()
	for name, mErr := range missing {
		info.Ready = false
		info.MissingBinaries = append(info.MissingBinaries, name)
		info.MissingBinaryHints = append(info.MissingBinaryHints, fmt.Sprintf("%s: %v", name, mErr))
		a.logger.Printf("startup: missing binary %s: %v", name, mErr)
	}

	info.OutputDirectory = outputDir

	a.startupMu.Lock()
	a.startupInfo = info
	a.startupMu.Unlock()

	a.logger.Printf("startup: complete, ready=%v", info.Ready)
}

// shutdown cancels any in-flight work and closes the log file cleanly.
func (a *App) shutdown(ctx context.Context) {
	if a.downloader.IsActive() {
		_ = a.downloader.Cancel()
	}
	a.analyzeMu.Lock()
	if a.analyzeCancel != nil {
		a.analyzeCancel()
	}
	a.analyzeMu.Unlock()

	if a.logClose != nil {
		_ = a.logClose()
	}
}

// GetStartupInfo reports whether the app is ready to use.
func (a *App) GetStartupInfo() StartupInfo {
	a.startupMu.Lock()
	defer a.startupMu.Unlock()
	return a.startupInfo
}

// AnalyzeURL runs yt-dlp against rawURL and returns normalized metadata, or
// a friendly error. Any prior in-flight analysis is cancelled first (spec
// section 7).
func (a *App) AnalyzeURL(rawURL string) *AnalyzeResponse {
	a.analyzeMu.Lock()
	if a.analyzeCancel != nil {
		a.analyzeCancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.analyzeCancel = cancel
	a.analyzeMu.Unlock()

	ytdlp, err := binaries.YtDlpPath()
	if err != nil {
		return &AnalyzeResponse{Error: &FriendlyError{
			Message: "JemDownloader is missing a required component.",
			Detail:  err.Error(),
		}}
	}

	ffmpegLocation := ""
	if ffmpegPath, err := binaries.FFmpegPath(); err == nil {
		ffmpegLocation = filepath.Dir(ffmpegPath)
	}

	result, err := analyzer.Analyze(ctx, ytdlp, ffmpegLocation, rawURL)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			// Superseded by a newer analysis; the frontend already moved on.
			return &AnalyzeResponse{Error: &FriendlyError{Message: "", Detail: "superseded"}}
		}
		a.logger.Printf("analyze: %q failed: %v", rawURL, err)
		fe := friendlyAnalyzeError(err)
		return &AnalyzeResponse{Error: &fe}
	}

	return &AnalyzeResponse{Result: result}
}

// StartDownload launches a download in the background. Progress and
// completion are reported via "download:progress", "download:completed",
// "download:cancelled", and "download:error" events, not the return value.
func (a *App) StartDownload(req downloader.DownloadRequest) error {
	if a.downloader.IsActive() {
		return errors.New("a download is already in progress")
	}

	ytdlp, err := binaries.YtDlpPath()
	if err != nil {
		return fmt.Errorf("JemDownloader is missing a required component: %w", err)
	}

	ffmpegLocation := ""
	if ffmpegPath, err := binaries.FFmpegPath(); err == nil {
		ffmpegLocation = filepath.Dir(ffmpegPath)
	}

	if req.OutputDirectory == "" {
		a.settingsMu.Lock()
		req.OutputDirectory = a.settings.OutputDirectory
		a.settingsMu.Unlock()
	}
	if err := platform.EnsureDir(req.OutputDirectory); err != nil {
		return fmt.Errorf("JemDownloader can't write to this folder. Choose another folder: %w", err)
	}

	archivePath := filepath.Join(a.dataDir, "downloaded.txt")

	var args []string
	if req.MediaType == downloader.MediaAudio {
		args = downloader.BuildAudioDownloadArgs(req, ffmpegLocation, archivePath)
	} else {
		args = downloader.BuildVideoDownloadArgs(req, ffmpegLocation, archivePath)
	}

	a.logger.Printf("download: starting scope=%s type=%s quality=%d url=%s", req.Scope, req.MediaType, req.Quality, req.URL)

	go a.runDownload(req, ytdlp, args)
	return nil
}

// CompletedPayload is the "download:completed" event body. Skipped is
// non-empty when one or more playlist items were unavailable/removed/private
// but the rest of the playlist still downloaded (spec-adjacent: a single
// broken video must not sink the whole playlist). DownloadedAny is false
// when every attempted item was skipped, so the UI can say so plainly
// instead of showing a checkmark for zero files.
type CompletedPayload struct {
	OutputDirectory string                   `json:"outputDirectory"`
	Skipped         []downloader.SkippedItem `json:"skipped,omitempty"`
	DownloadedAny   bool                     `json:"downloadedAny"`
	Summary         string                   `json:"summary,omitempty"`
}

func (a *App) runDownload(req downloader.DownloadRequest, ytdlp string, args []string) {
	recent := newRingBuffer(20)
	var skipped []downloader.SkippedItem
	sawFinishedItem := false

	err := a.downloader.Run(a.ctx, ytdlp, args, func(line string) {
		if progress, ok := downloader.ParseProgressLine(line); ok {
			if progress.Status == "finished" {
				sawFinishedItem = true
			}
			wailsRuntime.EventsEmit(a.ctx, "download:progress", progress)
			return
		}
		if item, ok := downloader.ParseSkippedItemLine(line); ok {
			skipped = append(skipped, item)
			a.logger.Printf("download: skipped item %s: %s", item.ID, item.Reason)
		}
		recent.add(line)
		a.logger.Println(line)
	})

	// A playlist that hits one or more unavailable/removed/private videos
	// exits with a non-zero status even though yt-dlp kept going
	// (--ignore-errors). A per-item skip is never treated as a failure that
	// needs the user's attention — not even when every attempted item in
	// this playlist turned out to be unavailable — only a genuinely
	// unexpected error (network down, disk full, permission denied, ...)
	// falls through to the error path below.
	if err != nil && req.Scope == downloader.ScopePlaylist && len(skipped) > 0 {
		a.logger.Printf("download: complete-with-skips url=%s skipped=%d downloadedAny=%v", req.URL, len(skipped), sawFinishedItem)
		wailsRuntime.EventsEmit(a.ctx, "download:completed", CompletedPayload{
			OutputDirectory: req.OutputDirectory,
			Skipped:         skipped,
			DownloadedAny:   sawFinishedItem,
			Summary:         downloader.SummarizeSkipped(skipped),
		})
		return
	}

	switch {
	case err == nil:
		a.logger.Printf("download: complete url=%s", req.URL)
		wailsRuntime.EventsEmit(a.ctx, "download:completed", CompletedPayload{
			OutputDirectory: req.OutputDirectory,
			DownloadedAny:   true,
		})
	case errors.Is(err, downloader.ErrCancelled):
		a.logger.Printf("download: cancelled url=%s", req.URL)
		wailsRuntime.EventsEmit(a.ctx, "download:cancelled", nil)
	default:
		a.logger.Printf("download: failed url=%s err=%v detail=%s", req.URL, err, recent.String())
		fe := friendlyDownloadError(err, recent.String())
		wailsRuntime.EventsEmit(a.ctx, "download:error", fe)
	}
}

// CancelDownload stops the currently running download, if any.
func (a *App) CancelDownload() error {
	return a.downloader.Cancel()
}

// ChooseOutputDirectory opens a native folder picker and, if the user picks
// a folder, remembers it in settings (spec section 20).
func (a *App) ChooseOutputDirectory() (string, error) {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Choose output folder",
	})
	if err != nil {
		return "", fmt.Errorf("opening folder picker: %w", err)
	}
	if dir == "" {
		return "", nil // user cancelled
	}

	a.settingsMu.Lock()
	a.settings.OutputDirectory = dir
	settingsCopy := a.settings
	a.settingsMu.Unlock()

	if err := config.NewStore(a.dataDir).Save(settingsCopy); err != nil {
		a.logger.Printf("settings: failed to save after folder change: %v", err)
	}

	return dir, nil
}

// OpenOutputDirectory reveals path (or the current output directory if
// path is empty) in Finder/Explorer.
func (a *App) OpenOutputDirectory(path string) error {
	if path == "" {
		a.settingsMu.Lock()
		path = a.settings.OutputDirectory
		a.settingsMu.Unlock()
	}
	return platform.OpenFolder(path)
}

func (a *App) GetSettings() (config.Settings, error) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.settings, nil
}

func (a *App) SaveSettings(settings config.Settings) error {
	a.settingsMu.Lock()
	a.settings = settings
	a.settingsMu.Unlock()
	return config.NewStore(a.dataDir).Save(settings)
}

// CheckYtDlpUpdate reports the currently installed yt-dlp version. It does
// not contact the network; use UpdateYtDlp to actually check-and-apply an
// update.
func (a *App) CheckYtDlpUpdate() (*updater.UpdateInfo, error) {
	ytdlp, err := binaries.YtDlpPath()
	if err != nil {
		return nil, fmt.Errorf("JemDownloader is missing a required component: %w", err)
	}
	version, err := updater.CurrentVersion(ytdlp)
	if err != nil {
		return nil, fmt.Errorf("the downloader engine may need an update: %w", err)
	}
	return &updater.UpdateInfo{CurrentVersion: version, Message: "Current yt-dlp version: " + version}, nil
}

// UpdateYtDlp checks for and applies a yt-dlp update, refusing to run while
// a download is active (spec section 27).
func (a *App) UpdateYtDlp() (*updater.UpdateInfo, error) {
	if a.downloader.IsActive() {
		return nil, errors.New("can't update the downloader engine while a download is in progress")
	}
	ytdlp, err := binaries.YtDlpPath()
	if err != nil {
		return nil, fmt.Errorf("JemDownloader is missing a required component: %w", err)
	}
	info, err := updater.Update(ytdlp)
	if err != nil {
		a.logger.Printf("update: failed: %v", err)
		return nil, err
	}
	a.logger.Printf("update: %s -> %s (updated=%v)", info.PreviousVersion, info.CurrentVersion, info.Updated)
	return info, nil
}

func friendlyAnalyzeError(err error) FriendlyError {
	var ae *analyzer.AnalyzeError
	if errors.As(err, &ae) {
		switch ae.Reason {
		case analyzer.ReasonInvalidURL:
			return FriendlyError{Message: "We couldn't recognize this link. Check the URL and try again.", Detail: ae.Detail}
		case analyzer.ReasonUnsupportedURL:
			return FriendlyError{Message: "This link isn't supported by the downloader.", Detail: ae.Detail}
		case analyzer.ReasonUnavailable:
			return FriendlyError{Message: "This video is unavailable.", Detail: ae.Detail}
		case analyzer.ReasonNetwork:
			return FriendlyError{Message: "Connection failed. Check your internet connection and try again.", Detail: ae.Detail}
		case analyzer.ReasonRequiresSignIn:
			return FriendlyError{Message: "This video requires account access and cannot be downloaded with the current app configuration.", Detail: ae.Detail}
		case analyzer.ReasonExtractorFailure:
			return FriendlyError{Message: "The downloader engine may need an update.", Detail: ae.Detail}
		default:
			return FriendlyError{Message: "Something went wrong analyzing this link.", Detail: ae.Detail}
		}
	}
	return FriendlyError{Message: "Something went wrong analyzing this link.", Detail: err.Error()}
}

func friendlyDownloadError(err error, recentOutput string) FriendlyError {
	lower := strings.ToLower(recentOutput)

	switch {
	case strings.Contains(lower, "no space left") || strings.Contains(lower, "errno 28"):
		return FriendlyError{Message: "There isn't enough free storage in the selected folder.", Detail: recentOutput}
	case strings.Contains(lower, "permission denied") || strings.Contains(lower, "errno 13"):
		return FriendlyError{Message: "JemDownloader can't write to this folder. Choose another folder.", Detail: recentOutput}
	case strings.Contains(lower, "unable to download webpage") || strings.Contains(lower, "urlopen error") || strings.Contains(lower, "network"):
		return FriendlyError{Message: "Connection failed. Check your internet connection and try again.", Detail: recentOutput}
	case strings.Contains(lower, "sign in") || strings.Contains(lower, "private video"):
		return FriendlyError{Message: "This video requires account access and cannot be downloaded with the current app configuration.", Detail: recentOutput}
	case strings.Contains(lower, "video unavailable") || strings.Contains(lower, "has been removed"):
		return FriendlyError{Message: "This video is unavailable.", Detail: recentOutput}
	case recentOutput != "":
		return FriendlyError{Message: "The downloader engine may need an update.", Detail: recentOutput}
	default:
		return FriendlyError{Message: "Something went wrong during the download.", Detail: err.Error()}
	}
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }

// ringBuffer keeps the last N lines of process output for error detail
// panels, without holding an unbounded amount of log data in memory.
type ringBuffer struct {
	lines []string
	size  int
}

func newRingBuffer(size int) *ringBuffer {
	return &ringBuffer{size: size}
}

func (r *ringBuffer) add(line string) {
	r.lines = append(r.lines, line)
	if len(r.lines) > r.size {
		r.lines = r.lines[len(r.lines)-r.size:]
	}
}

func (r *ringBuffer) String() string {
	return strings.Join(r.lines, "\n")
}
