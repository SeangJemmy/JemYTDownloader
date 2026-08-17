# JemDownloader — Claude Code Build Specification

## 1. Objective

Build a small, portable desktop media downloader for **Windows and macOS** intended for a non-technical family member.

Primary experience:

**Open app → Paste link → Analyze automatically → Choose available quality/type → Download → Open folder**

The user must not need to install:

- Python
- yt-dlp
- FFmpeg
- Go
- Node.js
- Homebrew
- any terminal tooling

The application should bundle everything required for runtime.

Use only for media the user owns or is otherwise permitted to download.

---

# 2. Required Tech Stack

Use:

- **Desktop framework:** Wails
- **Backend:** Go
- **Frontend:** HTML/CSS/JavaScript
- **Downloader engine:** yt-dlp
- **Media processing:** FFmpeg + ffprobe
- **Settings storage:** local JSON
- **Database:** none
- **Remote server:** none
- **Authentication:** none
- **Telemetry:** none

Prefer the latest stable Wails version compatible with the project.

Do not reimplement YouTube extraction logic in Go.

The Go application should manage:

- yt-dlp invocation
- FFmpeg path handling
- media metadata extraction
- URL analysis
- available quality normalization
- playlist detection
- progress parsing
- cancellation
- output folder selection
- settings
- opening output folders
- yt-dlp update checks

---

# 3. Product Principles

Prioritize:

1. Simple UX
2. Safe defaults
3. Reliable behavior
4. Minimal configuration
5. No command prompt/terminal usage for end user
6. No administrator/root privileges
7. No accidental whole-playlist downloads
8. Portable distribution
9. Friendly errors
10. Maintainability

Do not expose technical details such as:

- yt-dlp format IDs
- codecs
- DASH/HLS terms
- FFmpeg command lines
- raw extractor IDs
- internal JSON
- internal filesystem paths

unless displayed inside an optional developer/debug details section.

---

# 4. Main UI

Suggested main interface:

```text
┌─────────────────────────────────────────────┐
│ JemDownloader                              │
│                                             │
│ Paste video or playlist link                │
│ ┌─────────────────────────────────────────┐ │
│ │ https://...                             │ │
│ └─────────────────────────────────────────┘ │
│                                             │
│               Analyzing...                  │
│                                             │
│ [thumbnail]  Video title                    │
│              Channel · 12:43                │
│                                             │
│ Quality                                     │
│ [ 1080p ▼ ]                                 │
│                                             │
│ Download as                                 │
│ [ Video (MP4) ▼ ]                           │
│                                             │
│ Save to                                     │
│ Downloads/JemDownloader        [Change]     │
│                                             │
│              [ Download ]                   │
│                                             │
│ ███████████████░░░░░ 72%                   │
│ Video 3 of 12                               │
│ 18.4 MB / 25.1 MB · 4.8 MB/s               │
│                                             │
│ ✓ Download complete                         │
│              [ Open Folder ]                │
└─────────────────────────────────────────────┘
```

Keep the UI compact and utility-focused.

Avoid unnecessary pages or navigation.

---

# 5. Main User Flow

## Startup

When the application starts:

1. Resolve application base directory.
2. Locate bundled `yt-dlp`.
3. Locate bundled `ffmpeg`.
4. Locate bundled `ffprobe`.
5. Load local settings.
6. Resolve default download folder.
7. Create download folder if missing.
8. Show normal main screen.

Default folder:

```text
~/Downloads/JemDownloader
```

Equivalent on Windows should use the user's Downloads directory.

If a required binary is missing, show:

```text
JemDownloader is missing a required component.

[ Show Details ]
```

Do not crash.

---

# 6. URL Input

Do not build a complete custom YouTube URL parser.

Pass the original URL to yt-dlp and allow yt-dlp to determine what it represents.

The app should tolerate forms including:

```text
https://youtube.com/watch?v=...
https://www.youtube.com/watch?v=...
https://youtu.be/...
https://youtu.be/...?... 
https://youtube.com/shorts/...
https://youtube.com/live/...
https://music.youtube.com/watch?v=...
https://youtube.com/playlist?list=...
https://youtube.com/watch?v=...&list=...
https://youtube.com/embed/...
```

Tracking parameters such as:

```text
?si=...
&t=...
&feature=...
```

must not break the app.

---

# 7. Auto Analysis

When the user pastes a URL:

1. Debounce input by roughly 500 ms.
2. Ensure it resembles a valid HTTP/HTTPS URL.
3. Cancel any previous analysis if the URL changed.
4. Call yt-dlp in metadata-only mode.
5. Parse returned JSON in Go.
6. Return normalized media information to frontend.
7. Update UI automatically.

Suggested command concept:

```text
yt-dlp --dump-single-json --skip-download <URL>
```

For large playlists, flat playlist extraction may be used where appropriate.

Do not download media during analysis.

---

# 8. Internal Models

Use models similar to:

```go
type MediaInfo struct {
    Type        string       `json:"_type"`
    ID          string       `json:"id"`
    Title       string       `json:"title"`
    WebpageURL  string       `json:"webpage_url"`
    Thumbnail   string       `json:"thumbnail"`
    Duration    float64      `json:"duration"`
    Uploader    string       `json:"uploader"`
    PlaylistID  string       `json:"playlist_id"`
    Playlist    string       `json:"playlist"`
    Formats     []FormatInfo `json:"formats"`
    Entries     []MediaInfo  `json:"entries"`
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
```

All fields must be treated as optional.

yt-dlp JSON may contain null or missing fields.

Never assume metadata is complete.

---

# 9. Normalized Media Types

Normalize analyzed results into application-level concepts:

```text
single_video
playlist
video_with_playlist_context
live
unsupported
```

Shorts should behave as normal videos.

Music YouTube links should behave as normal supported media if yt-dlp supports them.

---

# 10. Video Inside Playlist Context

A URL such as:

```text
https://youtube.com/watch?v=VIDEO_ID&list=PLAYLIST_ID
```

must not automatically download the full playlist.

Show:

```text
This video is part of a playlist

● Download this video only
○ Download entire playlist
```

Default:

```text
Download this video only
```

For single-video mode include:

```text
--no-playlist
```

For playlist mode include:

```text
--yes-playlist
```

This is mandatory.

---

# 11. Available Quality Detection

For a single video:

1. Read all returned formats.
2. Keep video-capable formats.
3. Read positive `height`.
4. Deduplicate heights.
5. Sort descending.
6. Show friendly options.

Example raw heights:

```text
2160
2160
1440
1080
1080
720
480
360
```

UI:

```text
Best
2160p · 4K
1440p · 2K
1080p · Full HD
720p · HD
480p
360p
```

Only display qualities actually represented in the analyzed formats.

Do not expose yt-dlp format IDs.

---

# 12. Quality Selection Logic

Do not download using fixed format IDs.

If user selects 1080p, request:

```text
best video up to 1080p + best audio
```

Suggested selector:

```text
bv*[height<=1080]+ba/b[height<=1080]
```

For Best:

```text
bv*+ba/b
```

Equivalent selectors may be used if tested to be more reliable.

FFmpeg should merge separate audio/video streams automatically.

---

# 13. Playlist Quality Behavior

Different videos in one playlist can have different maximum resolutions.

Therefore playlist quality choices should be worded:

```text
Best available
Up to 2160p
Up to 1440p
Up to 1080p
Up to 720p
Up to 480p
```

Do not promise every playlist item has the selected resolution.

Example for "Up to 1080p":

```text
Video A → 1080p
Video B → 1080p
Video C → 720p
```

This is acceptable and expected.

---

# 14. Download Types

Support two primary modes:

## Video

UI label:

```text
Video (MP4)
```

Behavior:

- select best video within chosen quality
- select best audio
- merge with FFmpeg when needed
- prefer MP4 final output where practical
- avoid unnecessary re-encoding

## Audio

UI options:

```text
MP3
M4A / Best Audio
```

When audio mode is selected:

- hide video quality selector
- default to MP3
- use yt-dlp + FFmpeg audio extraction

Example MP3 options:

```text
-x
--audio-format mp3
```

Use a sensible high-quality setting.

Do not imply transcoding can increase source quality.

---

# 15. Output Naming

Single video:

```text
<Title>.<ext>
```

Playlist:

```text
<Playlist Name>/
001 - <Title>.<ext>
002 - <Title>.<ext>
003 - <Title>.<ext>
```

Use yt-dlp output templates.

Let yt-dlp handle filename restrictions where possible.

Support Unicode and Khmer filenames when filesystem allows them.

---

# 16. Resume / Duplicate Handling

Use yt-dlp download archive functionality.

Example state file:

```text
data/downloaded.txt
```

Purpose:

- avoid redownloading completed playlist items
- safely rerun interrupted playlist downloads
- improve resumability

Do not automatically delete partial files.

---

# 17. Progress Reporting

Display:

```text
Downloading...
Video 4 of 12
72%
```

Prefer also:

```text
18.4 MB / 25.1 MB
4.8 MB/s
ETA 00:07
```

Use yt-dlp machine-readable progress templates when available.

Avoid parsing loosely formatted human-readable logs if structured output can be used.

Suggested normalized model:

```go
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
```

Push progress events to the frontend using Wails events.

---

# 18. Cancel Download

During download:

```text
[ Cancel ]
```

must replace or accompany the Download button.

Cancellation requirements:

- cancel active yt-dlp process
- terminate child FFmpeg process where possible
- avoid zombie processes
- preserve partial files for resume where reasonable

After cancellation:

```text
Download cancelled.
```

V1 should support only one active download at a time.

---

# 19. Completion UX

After successful completion:

```text
✓ Download complete

[ Open Folder ]
```

Use native OS behavior.

Windows:

```text
Explorer
```

macOS:

```text
Finder
```

Prefer Wails/runtime native helpers where available.

---

# 20. Folder Selection

The **Change** button must open a native directory picker.

Do not require the user to type paths.

Remember the chosen output folder.

If saved folder becomes unavailable, fall back gracefully to Downloads/JemDownloader.

---

# 21. Settings

Persist simple JSON settings.

Suggested:

```json
{
  "outputDirectory": "",
  "defaultQuality": "1080",
  "defaultDownloadType": "video",
  "audioFormat": "mp3",
  "checkForYtDlpUpdates": true
}
```

Keep settings minimal.

Do not store viewing/browsing history.

The yt-dlp archive may store media identifiers as required for duplicate handling.

---

# 22. Windows Portable Release

Target:

```text
Windows 10/11 64-bit
```

Initial architecture:

```text
amd64
```

Portable package:

```text
JemDownloader-Windows/
├── JemDownloader.exe
├── bin/
│   ├── yt-dlp.exe
│   ├── ffmpeg.exe
│   └── ffprobe.exe
└── data/
```

Release file:

```text
JemDownloader-Windows-amd64.zip
```

End-user workflow:

```text
Extract ZIP
→ Double-click JemDownloader.exe
```

Requirements:

- no admin privileges
- no Python
- no FFmpeg installation
- no yt-dlp installation
- no Go
- no Node.js
- no installer required
- no terminal window
- support paths with spaces
- support Unicode filenames

---

# 23. Windows No-Console Requirement

Production Windows build must not show a Command Prompt window.

Wails/Go release configuration should build GUI mode appropriately.

Child yt-dlp and FFmpeg processes must also remain hidden during normal use.

Capture stdout/stderr programmatically.

---

# 24. macOS Release

Package as:

```text
JemDownloader.app
```

Example structure:

```text
JemDownloader.app/
└── Contents/
    ├── MacOS/
    │   └── JemDownloader
    └── Resources/
        └── bin/
            ├── yt-dlp
            ├── ffmpeg
            └── ffprobe
```

Primary build:

```text
darwin/arm64
```

Secondary build:

```text
darwin/amd64
```

End user must not need:

- Homebrew
- Python
- Go
- Node.js
- FFmpeg installation
- yt-dlp installation

Document code signing and notarization separately.

Signing is not required for local development builds.

---

# 25. Binary Path Resolution

Never assume working directory equals application directory.

Create helpers:

```go
func AppBaseDir() (string, error)
func YtDlpPath() (string, error)
func FFmpegPath() (string, error)
func FFprobePath() (string, error)
```

Handle:

- Windows portable folder layout
- macOS `.app` resource layout

Validate helper binaries at startup.

---

# 26. FFmpeg Location

Always tell yt-dlp where bundled FFmpeg lives.

Do not rely on system PATH.

The application must work on a clean machine.

---

# 27. yt-dlp Update Strategy

yt-dlp should be independently updateable because extraction support can change.

V1 minimum:

```text
Settings → Check for downloader updates
```

Optional later:

```text
A downloader engine update is available.

[ Update ] [ Later ]
```

Requirements:

- never update during an active download
- do not silently replace binaries
- verify new binary exists before replacing old one
- retain old binary until replacement succeeds
- provide friendly error on update failure

Do not build a custom YouTube extractor.

---

# 28. FFmpeg Update Strategy

Do not auto-update FFmpeg in V1.

Bundle a tested version with each application release.

---

# 29. Security Requirements

Mandatory:

- never require admin/root
- never concatenate user input into shell command strings
- use `exec.Command` with argument arrays
- treat metadata as untrusted
- never execute filenames
- never execute titles
- never execute playlist names
- never automatically open downloaded media
- never disable antivirus/security tools
- never modify system security settings
- never install browser extensions
- never inject into browsers
- no hidden persistence
- no autostart entries
- no background service
- no executable packers
- no code obfuscation

Safe pattern:

```go
exec.Command(ytDlpPath, args...)
```

Forbidden:

```go
exec.Command("sh", "-c", userInput)
```

or:

```go
exec.Command("cmd", "/C", userInput)
```

---

# 30. Authentication / Cookies

Do not implement automatic browser-cookie extraction in V1.

If media requires sign-in, show:

```text
This video requires account access and cannot be downloaded with the current app configuration.
```

Do not bypass DRM.

---

# 31. Friendly Error Handling

Translate common failures.

## Invalid URL

```text
We couldn't recognize this link.
Check the URL and try again.
```

## Unsupported URL

```text
This link isn't supported by the downloader.
```

## Unavailable Media

```text
This video is unavailable.
```

## Network Failure

```text
Connection failed.
Check your internet connection and try again.
```

## yt-dlp Extractor Failure

```text
The downloader engine may need an update.

[ Check for Update ]
```

## Disk Full

```text
There isn't enough free storage in the selected folder.
```

## Permission Failure

```text
JemDownloader can't write to this folder.
Choose another folder.
```

Provide expandable:

```text
Show Details
```

for technical information.

---

# 32. Logging

Create lightweight local logs:

```text
data/logs/app.log
```

Log:

- startup
- OS/architecture
- binary discovery
- analysis start/end
- command exit codes
- download start/end
- update attempts
- errors

Do not log secrets.

Avoid logging full URLs with sensitive query parameters where practical.

Limit log growth through truncation or rotation.

---

# 33. Frontend State Machine

Use explicit states:

```text
idle
analyzing
ready
downloading
completed
cancelled
error
```

Avoid many conflicting booleans.

---

# 34. Frontend State Behavior

## Idle

Show URL field.

## Analyzing

Show spinner/skeleton.

Disable Download.

## Ready

Show:

- thumbnail
- title
- uploader
- duration if available
- playlist information if applicable
- available quality
- video/audio mode
- output folder
- Download button

## Downloading

Lock relevant selectors.

Show progress and Cancel.

## Completed

Show success and Open Folder.

## Cancelled

Show cancellation state and allow retry.

## Error

Keep the URL in the field.

Show friendly error and optional details.

---

# 35. Thumbnail Handling

Thumbnail loading failure must not block downloading.

If thumbnail cannot load, show a placeholder.

---

# 36. Optional Clipboard UX

Optional after core flow works:

If app becomes active and clipboard contains an HTTP/HTTPS URL:

```text
Video link found in clipboard

[ Paste & Analyze ]
```

Do not automatically analyze clipboard contents without user action.

Never auto-download clipboard contents.

---

# 37. Suggested Project Layout

```text
JemDownloader/
├── main.go
├── app.go
├── go.mod
├── wails.json
│
├── internal/
│   ├── analyzer/
│   │   ├── analyzer.go
│   │   ├── models.go
│   │   └── quality.go
│   │
│   ├── downloader/
│   │   ├── downloader.go
│   │   ├── command.go
│   │   └── progress.go
│   │
│   ├── binaries/
│   │   └── locator.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── updater/
│   │   └── ytdlp.go
│   │
│   └── platform/
│       ├── folders.go
│       └── open.go
│
├── frontend/
│   ├── index.html
│   └── src/
│       ├── app.js
│       ├── api.js
│       ├── state.js
│       └── styles.css
│
├── binaries/
│   ├── windows-amd64/
│   ├── darwin-arm64/
│   └── darwin-amd64/
│
├── scripts/
│   ├── build-windows.ps1
│   ├── build-macos-arm64.sh
│   └── build-macos-amd64.sh
│
├── README.md
└── THIRD_PARTY_VERSIONS.md
```

Follow Wails conventions if generated project structure differs slightly.

Do not introduce unnecessary abstractions.

---

# 38. Backend API

Expose minimal Wails methods:

```go
AnalyzeURL(url string) (*AnalysisResult, error)

StartDownload(req DownloadRequest) error

CancelDownload() error

ChooseOutputDirectory() (string, error)

OpenOutputDirectory(path string) error

GetSettings() (Settings, error)

SaveSettings(settings Settings) error

CheckYtDlpUpdate() (*UpdateInfo, error)

UpdateYtDlp() error
```

Suggested models:

```go
type AnalysisResult struct {
    Kind               string    `json:"kind"`
    Title              string    `json:"title"`
    Thumbnail          string    `json:"thumbnail"`
    Uploader           string    `json:"uploader"`
    DurationSeconds    float64   `json:"durationSeconds"`
    PlaylistTitle      string    `json:"playlistTitle"`
    PlaylistCount      int       `json:"playlistCount"`
    HasPlaylistContext bool      `json:"hasPlaylistContext"`
    Qualities          []Quality `json:"qualities"`
}

type Quality struct {
    Height int    `json:"height"`
    Label  string `json:"label"`
}

type DownloadRequest struct {
    URL             string `json:"url"`
    Scope           string `json:"scope"`
    MediaType       string `json:"mediaType"`
    Quality         int    `json:"quality"`
    AudioFormat     string `json:"audioFormat"`
    OutputDirectory string `json:"outputDirectory"`
}
```

Use:

```text
Quality = 0
```

to mean Best.

---

# 39. Process Management

Use controlled process state.

Example:

```go
type Downloader struct {
    mu     sync.Mutex
    cmd    *exec.Cmd
    cancel context.CancelFunc
}
```

Requirements:

- one download at a time in V1
- reject second concurrent download cleanly
- cancellation is thread-safe
- closing app cancels active processes
- avoid orphan FFmpeg processes

---

# 40. Command Builders

Centralize argument creation.

Example:

```go
func BuildAnalysisArgs(url string, scope Scope) []string
func BuildVideoDownloadArgs(req DownloadRequest) []string
func BuildAudioDownloadArgs(req DownloadRequest) []string
```

Do not assemble commands inside frontend-facing methods.

Make command generation testable.

---

# 41. Build Scripts

Create:

```text
scripts/build-windows.ps1
scripts/build-macos-arm64.sh
scripts/build-macos-amd64.sh
```

## Windows Build Script

Responsibilities:

1. verify helper binaries
2. run Wails production build
3. create release folder
4. copy `yt-dlp.exe`
5. copy `ffmpeg.exe`
6. copy `ffprobe.exe`
7. create `data/`
8. optionally zip release

Output:

```text
dist/JemDownloader-Windows-amd64/
```

## macOS ARM64 Build Script

Responsibilities:

1. verify ARM64 helper binaries
2. run Wails production build
3. ensure binaries are placed inside `.app`
4. ensure helper binaries are executable
5. create release artifact

Output:

```text
dist/JemDownloader-macOS-arm64/
```

## macOS Intel Build Script

Same pattern for amd64.

---

# 42. Third-Party Binary Handling

Do not use random/unverified download sources.

Provide a documented developer process for obtaining:

- yt-dlp official release binary
- reputable FFmpeg Windows build
- FFmpeg macOS ARM64 build
- FFmpeg macOS Intel build

Track versions in:

```text
THIRD_PARTY_VERSIONS.md
```

Example:

```text
yt-dlp:
FFmpeg:
Wails:
Go:
```

Include third-party license notices as required.

---

# 43. Testing Requirements

Add unit tests for pure Go logic.

## Quality Normalization

Input:

```text
2160, 1080, 1080, 720, 0, 480
```

Expected:

```text
2160, 1080, 720, 480
```

## Command Generation

Verify:

- Best video selector
- 1080p selector
- 720p selector
- MP3 arguments
- single video includes `--no-playlist`
- playlist includes `--yes-playlist`
- URL remains a separate argument
- paths containing spaces remain safe

## Metadata Parsing

Fixture cases:

- normal video
- playlist
- video with playlist context
- missing duration
- missing thumbnail
- formats with missing/null fields

---

# 44. Manual Test Matrix

Test all of these before V1 completion.

## URL Types

- regular YouTube video
- youtu.be link
- Short
- live/video URL
- music.youtube.com URL
- playlist URL
- video with playlist context
- URL with `si=`
- timestamp URL
- invalid URL
- unavailable media

## Download Modes

- Best
- 1080p
- 720p
- MP3
- playlist
- cancel
- resume

## Filesystem

- output path containing spaces
- Unicode filename
- Khmer filename
- unwritable folder
- low disk space if practical

## Failure Cases

- network disconnected
- yt-dlp missing
- FFmpeg missing
- ffprobe missing
- malformed settings
- app closed during analysis
- app closed during download

---

# 45. UI Styling

Keep styling simple:

- approximately 520–650px wide
- system font
- subtle borders
- modest rounded corners
- minimal shadows
- one accent color
- clear hierarchy
- responsive enough for small desktop windows
- light mode initially
- system dark mode optional later

Do not add heavy animation.

---

# 46. Accessibility

Implement:

- keyboard focus states
- associated labels
- reasonable minimum font sizes
- sufficient contrast
- disabled button states
- progress text in addition to progress bar
- Enter key support where appropriate

---

# 47. Localization Preparation

English is enough for V1.

However, centralize UI strings in one module/object so Khmer can be added later.

Do not build a heavy i18n framework yet.

---

# 48. V1 Non-Goals

Do not add:

- accounts
- database
- cloud sync
- remote backend
- browser extension
- embedded web browser
- torrent support
- video editor
- media player
- scheduler
- concurrent queue
- automatic cookie extraction
- DRM bypass
- proxy manager
- social media login
- telemetry
- ads
- auto-start at boot

Keep the product small.

---

# 49. Future Nice-to-Haves

Only after V1 is stable:

- clipboard detection
- dark mode
- subtitle download
- thumbnail embedding
- metadata embedding
- auto yt-dlp update check
- drag-and-drop URL
- recent folders
- download queue
- Khmer localization
- signing/notarization automation

---

# 50. README Requirements

README must document:

- project overview
- development requirements
- how to run in development
- where helper binaries live
- how binary path resolution works
- how to build Windows release
- how to build macOS ARM64 release
- how to build macOS Intel release
- release folder layouts
- troubleshooting
- Windows signing notes
- macOS signing/notarization notes
- end users do not need dev dependencies

---

# 51. Acceptance Criteria

V1 is complete only when all items below pass.

- [ ] Windows app launches by double-click.
- [ ] macOS app launches as `.app`.
- [ ] No Python required by end user.
- [ ] No FFmpeg install required.
- [ ] No yt-dlp install required.
- [ ] No Go required.
- [ ] No Node.js required.
- [ ] No admin/root required.
- [ ] No terminal required.
- [ ] Regular video URL analyzes.
- [ ] youtu.be URL analyzes.
- [ ] Shorts analyze.
- [ ] Playlist URL analyzes.
- [ ] Video with playlist context defaults to single video.
- [ ] Available single-video qualities are dynamically detected.
- [ ] Duplicate qualities are removed.
- [ ] Qualities are sorted descending.
- [ ] Best video download works.
- [ ] Resolution-limited download works.
- [ ] MP3 download works.
- [ ] Playlist download works.
- [ ] Bundled FFmpeg merging works.
- [ ] Progress appears in UI.
- [ ] Playlist index/count appears where available.
- [ ] Cancel works.
- [ ] Native output folder picker works.
- [ ] Output folder is remembered.
- [ ] Open Folder works.
- [ ] Download archive prevents duplicate playlist items.
- [ ] URLs with spaces/query params are passed safely.
- [ ] Output paths with spaces work.
- [ ] Unicode filenames work.
- [ ] Missing helper binaries produce friendly errors.
- [ ] Network failures produce friendly errors.
- [ ] App closes without orphan child processes.
- [ ] Windows release does not show a console window.
- [ ] macOS helper binaries are correctly bundled and executable.
- [ ] README contains complete build instructions.

---

# 52. Claude Code Execution Instructions

Claude Code should execute the work incrementally.

## Phase 1 — Repository Inspection

Before modifying files:

1. inspect repository
2. identify whether Wails is already initialized
3. inspect existing frontend/backend structure
4. preserve useful existing work
5. avoid unnecessary rewrites

Then summarize intended changes in a concise implementation checklist.

Do not stop for confirmation unless a destructive decision is unavoidable.

---

## Phase 2 — Core Backend

Implement first:

1. binary path resolution
2. metadata models
3. yt-dlp analyzer
4. quality normalization
5. safe command builders
6. downloader process management
7. cancellation
8. progress parsing
9. settings
10. folder handling

Add unit tests while implementing.

---

## Phase 3 — Frontend

Implement:

1. idle state
2. URL field
3. automatic analysis
4. loading state
5. metadata card
6. quality dropdown
7. video/audio selector
8. playlist scope selector
9. output folder control
10. progress state
11. cancel
12. completion
13. errors

Keep frontend dependencies minimal.

---

## Phase 4 — Platform Packaging

Implement:

1. Windows binary layout
2. macOS `.app` binary layout
3. build scripts
4. helper binary validation
5. release folders
6. Windows no-console behavior
7. macOS executable permissions

---

## Phase 5 — Validation

Run:

- Go formatting
- Go tests
- frontend build
- Wails build where environment supports it
- static checks
- manual command-generation validation

If platform-specific builds cannot be run from the current development OS, still create the scripts/configuration and clearly document what remains to be tested on that OS.

---

# 53. Coding Standards

Use idiomatic Go.

Prefer:

- small focused packages
- explicit errors
- context-aware process execution
- `filepath`
- `os.UserHomeDir`
- `os.Executable`
- mutex protection for active process state
- structured frontend event payloads

Avoid:

- global mutable state where unnecessary
- shell command construction
- hidden magic
- unnecessary frameworks
- premature abstraction

Frontend code should remain simple enough for another developer to understand quickly.

---

# 54. Definition of Done

Do not consider the project finished merely because it compiles.

The final result must be usable by a non-technical person:

```text
1. Open JemDownloader
2. Paste URL
3. Wait for analysis
4. Pick quality/type
5. Click Download
6. Click Open Folder
```

Everything else should be handled automatically by the application.
