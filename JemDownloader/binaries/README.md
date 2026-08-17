# Bundled helper binaries

The build scripts in `scripts/` bundle yt-dlp, FFmpeg, and ffprobe into the
release so end users never install anything themselves. These binaries are
**not checked into version control** (they're large, platform-specific, and
change on their own release cadence) — a developer must place them here
before running a build script.

Directory layout expected by the build scripts:

```text
binaries/
├── windows-amd64/
│   ├── yt-dlp.exe
│   ├── ffmpeg.exe
│   └── ffprobe.exe
├── darwin-arm64/
│   ├── yt-dlp
│   ├── ffmpeg
│   └── ffprobe
└── darwin-amd64/
    ├── yt-dlp
    ├── ffmpeg
    └── ffprobe
```

## Where to get them

Only use official/reputable sources. Never use random third-party binary
mirrors.

### yt-dlp

Download the platform-specific standalone binary from the official releases
page:

```text
https://github.com/yt-dlp/yt-dlp/releases/latest
```

- Windows: `yt-dlp.exe`
- macOS (either arch): `yt-dlp_macos` — rename to `yt-dlp` after download.
  (The single `yt-dlp_macos` build is a universal2 binary and works for both
  darwin-arm64 and darwin-amd64.)

### FFmpeg / ffprobe

- Windows: a reputable static Windows build, e.g. from
  `https://www.gyan.dev/ffmpeg/builds/` (the "release essentials" build
  includes `ffmpeg.exe` and `ffprobe.exe`).
- macOS: a static build for the target architecture, e.g. from
  `https://evermeet.cx/ffmpeg/` (separate downloads for `ffmpeg` and
  `ffprobe`), or build/obtain arch-specific binaries via Homebrew on a
  matching machine (`brew install ffmpeg`, then copy the binaries out of
  `$(brew --prefix)/bin`).

After placing binaries, make sure the macOS ones are executable:

```bash
chmod +x binaries/darwin-arm64/* binaries/darwin-amd64/*
```

Record the exact versions used in `../THIRD_PARTY_VERSIONS.md` for each
release.
