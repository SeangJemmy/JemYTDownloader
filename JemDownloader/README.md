# JemDownloader

A small, portable desktop media downloader (Windows + macOS) built for a
non-technical user: paste a link, pick a quality, download, open the folder.
No Python, yt-dlp, FFmpeg, or terminal usage required by the end user —
everything ships bundled.

Built with [Wails](https://wails.io) (Go backend, plain HTML/CSS/JS
frontend), driving [yt-dlp](https://github.com/yt-dlp/yt-dlp) and
[FFmpeg](https://ffmpeg.org) under the hood.

## Project layout

```text
internal/
├── analyzer/    URL analysis (yt-dlp --dump-single-json) + quality normalization
├── downloader/  Download command building, process management, progress parsing
├── binaries/    Locates bundled yt-dlp/ffmpeg/ffprobe (dev + packaged layouts)
├── config/      Local JSON settings
├── updater/     yt-dlp self-update flow
├── platform/    Default folders, "open in Finder/Explorer"
└── logging/     Local app.log

frontend/src/    Plain HTML/CSS/JS UI (state.js, api.js, app.js, styles.css)
scripts/         Per-platform release build scripts
binaries/        Where a developer places bundled yt-dlp/ffmpeg/ffprobe before building
```

## Development requirements

- Go 1.25+
- Node.js (for the Vite-built frontend)
- The [Wails CLI](https://wails.io/docs/gettingstarted/installation): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- `yt-dlp`, `ffmpeg`, `ffprobe` available on your `PATH` (e.g. via Homebrew) —
  only needed for local development; end users never install these

## Running in development

```bash
wails dev
```

This runs a Vite dev server with hot reload for the frontend, and a live Go
backend. In dev, the binary locator (`internal/binaries`) falls back to
whatever `yt-dlp`/`ffmpeg`/`ffprobe` are on your `PATH` if it can't find a
bundled copy next to the executable — that's expected and only applies to
development.

## Testing

```bash
go test ./...
go vet ./...
gofmt -l .
```

## Where helper binaries live

`internal/binaries/locator.go` resolves `yt-dlp`, `ffmpeg`, and `ffprobe` by
checking, in order:

1. **Packaged macOS layout**: `JemDownloader.app/Contents/Resources/bin/<name>`
2. **Windows portable / general layout**: `<app dir>/bin/<name>`
3. **Development fallback**: the system `PATH` (via `exec.LookPath`) — never
   used in a properly packaged release, since 1 or 2 always find the bundled
   copy first.

`internal/binaries.AppBaseDir()` handles the difference between a Windows
portable folder (base dir = folder containing the `.exe`) and a macOS `.app`
bundle (base dir = `Contents/`, resolved by walking up from
`Contents/MacOS/<exe>`).

Settings, logs, and the yt-dlp download archive live under a writable data
directory (`internal/platform.AppDataDir()`):

- **Windows**: `<app dir>/data` (portable-friendly, next to the `.exe`)
- **macOS**: `~/Library/Application Support/JemDownloader` (keeps the signed
  `.app` bundle itself untouched)

## Building a release

Bundled binaries are **not** checked into version control — see
[`binaries/README.md`](binaries/README.md) for where to obtain them, then
place them under `binaries/<platform>/` before running a build script.

### macOS (Apple Silicon)

```bash
./scripts/build-macos-arm64.sh
```

Produces `dist/JemDownloader-macOS-arm64/JemDownloader.app` and
`dist/JemDownloader-macOS-arm64.dmg` (the `.app` plus an `Applications`
shortcut, ready to drag-install). If `binaries/darwin-arm64/lib` exists
(dylibs bundled via `dylibbundler` — see `binaries/README.md`), it's copied
into `Contents/Resources/bin/lib` and the app bundle is re-signed ad-hoc
afterward.

### macOS (Intel)

```bash
./scripts/build-macos-amd64.sh
```

Produces `dist/JemDownloader-macOS-amd64/JemDownloader.app` and
`dist/JemDownloader-macOS-amd64.dmg`.

### Windows (amd64)

Run from PowerShell, on Windows (or adapt for cross-compilation — this has
been verified to cross-compile and package from macOS too, using a
Homebrew-built `makensis`):

```powershell
./scripts/build-windows.ps1
```

Produces two artifacts:

- `dist/JemDownloader-Windows-amd64-Portable.zip` — extract and run, no
  install:

  ```text
  JemDownloader-Windows-amd64/
  ├── JemDownloader.exe
  ├── bin/
  │   ├── yt-dlp.exe
  │   ├── ffmpeg.exe
  │   └── ffprobe.exe
  └── data/
  ```

- `dist/JemDownloader-Windows-amd64-Setup.exe` — an NSIS installer built with
  `-installscope user`, so it installs per-user to
  `%LOCALAPPDATA%\Programs\JemDownloader` and **never requires admin
  rights**. This matters beyond convenience: the default machine-wide scope
  (`%PROGRAMFILES64%`) requires admin rights to write to, and yt-dlp/ffmpeg
  failed in confusing ways without them (e.g. downloads 403ing, or the
  compatibility-conversion step silently failing) — always build with
  `-installscope user` (already the default in `scripts/build-windows.ps1`).
  It creates Start Menu/Desktop shortcuts and **includes a working
  uninstaller** (Add/Remove Programs, or `Uninstall JemDownloader.exe` in the
  install folder) that removes everything under the install directory. Built
  from `build/windows/installer/project.nsi`.

  Known limitation: because the install directory (which currently also
  holds `data/` — settings, logs, the download archive) is wiped by both
  uninstall *and* a reinstall-to-upgrade, settings don't survive an
  installer-based upgrade today. Moving the installed (non-portable)
  build's data directory to a dedicated per-user data folder would fix
  this; it's called out as follow-up work, not yet implemented.

  Known build-environment quirk: `project.nsi` sets `Unicode false`. NSIS's
  own Unicode mode crashes `makensis` when built *on macOS*
  ([upstream bug](https://sourceforge.net/p/nsis/bugs/1165/)) — ANSI mode
  avoids it. This only affects the installer UI's own text rendering, not
  the app (which handles Unicode/Khmer filenames independently via yt-dlp).
  If you build this on a real Windows machine or a Windows CI runner, you
  can switch it back to `Unicode true`.

End-user workflow: extract the ZIP (or run the installer), double-click/launch
`JemDownloader.exe`. No console window appears — Wails builds a
GUI-subsystem executable by default, and yt-dlp/FFmpeg child processes are
launched hidden (`internal/downloader/procattr_windows.go`).

## Release layouts

| Platform | Artifact | Contents |
|---|---|---|
| Windows | `JemDownloader-Windows-amd64-Portable.zip` | `.exe` + `bin/` + `data/`, no install |
| Windows | `JemDownloader-Windows-amd64-Setup.exe` | NSIS installer, includes uninstaller |
| macOS (arm64) | `JemDownloader-macOS-arm64.dmg` | `.app` (in `dist/JemDownloader-macOS-arm64/` too) + `Applications` shortcut |
| macOS (amd64) | `JemDownloader-macOS-amd64.dmg` | Same, Intel build |

## Troubleshooting

- **"JemDownloader is missing a required component"** on launch: one or more
  of yt-dlp/ffmpeg/ffprobe wasn't found. For a packaged build, this means the
  build script wasn't run with binaries in place — see `binaries/README.md`.
- **A download fails with "the downloader engine may need an update"**:
  YouTube's page format changed and the bundled yt-dlp doesn't understand it
  yet. Use Settings → "Check for downloader updates" (only works against a
  standalone yt-dlp binary release, not a pip-installed one).
- **Log file**: `data/logs/app.log` next to a portable Windows build, or
  `~/Library/Application Support/JemDownloader/logs/app.log` on macOS.

## Windows signing notes

The build script produces an **unsigned** executable. For public
distribution, sign `JemDownloader.exe` with an Authenticode code-signing
certificate (EV certificates avoid most SmartScreen warnings; standard OV
certificates will still show a warning until enough reputation accrues).
Signing is not required for local/personal use.

## macOS signing/notarization notes

`wails build` self-signs the app ad-hoc by default, which is sufficient to
run it locally on the machine that built it. For distributing to other Macs
without Gatekeeper blocking the app:

1. Sign with a Developer ID Application certificate:
   `codesign --deep --force --options runtime --sign "Developer ID Application: <Name> (<TeamID>)" JemDownloader.app`
2. Notarize with `xcrun notarytool submit` and staple the ticket with
   `xcrun stapler staple`.

Signing/notarization is not required for local development builds.

## What end users need

Nothing. No Python, yt-dlp, FFmpeg, Go, Node.js, Homebrew, or terminal
access — everything required is bundled inside the release artifact.
