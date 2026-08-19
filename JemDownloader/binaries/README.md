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
│   ├── ffprobe
│   └── lib/            # only if ffmpeg/ffprobe aren't already static — see below
└── darwin-amd64/
    ├── yt-dlp
    ├── ffmpeg
    └── ffprobe
```

## Where to get them

Only use official/reputable sources. Never use random third-party binary
mirrors.

### yt-dlp

**Use the nightly channel, not the stable releases page.** yt-dlp's stable
channel can lag YouTube's own changes by weeks; during that gap, downloads
can fail entirely (not intermittently — every video, every attempt). See
`../THIRD_PARTY_VERSIONS.md` for the specific incident that drove this
(YouTube blocking the `android_vr` client with a blanket 403, fixed on
nightly weeks before it reached stable). Get it from:

```text
https://github.com/yt-dlp/yt-dlp-nightly-builds/releases/latest
```

- Windows: `yt-dlp.exe`
- macOS (either arch): `yt-dlp_macos` — rename to `yt-dlp` after download.
  (The single `yt-dlp_macos` build is a universal2 binary and works for both
  darwin-arm64 and darwin-amd64.)

Before trusting a refreshed binary, actually download a real video with it
— don't just compare version numbers. If a stable release has since caught
up and you'd rather track that instead, update
`internal/updater/ytdlp.go`'s `--update-to nightly` back to `stable`.

### FFmpeg / ffprobe

Windows: a **GPL** static build — use
`https://github.com/BtbN/FFmpeg-Builds/releases` and grab a
`*-win64-gpl*.zip` asset (ships statically-linked `ffmpeg.exe`/`ffprobe.exe`
under `bin/`). **Do not use the `*-win64-lgpl*.zip` variant**: it's built
with `--disable-libx264 --disable-libx265`, so `-c:v libx264` (used for the
app's H.264 compatibility conversion) calls an encoder that doesn't exist
in that build — it'll fail/crash on every conversion. Verify with
`strings ffmpeg.exe | grep -o -- '--enable-libx264'` before bundling.
`https://www.gyan.dev/ffmpeg/builds/` (the "release essentials" build) is
also GPL and works, but downloads much slower than GitHub in some
environments.

macOS Intel (amd64): a static build from `https://evermeet.cx/ffmpeg/` —
use the direct `evermeet.cx`-hosted zip URLs from
`https://evermeet.cx/ffmpeg/info/ffmpeg/release` and
`https://evermeet.cx/ffmpeg/info/ffprobe/release` (avoid the `/getrelease/`
shorthand endpoint, which redirects through third-party mirrors). These
builds only depend on macOS system frameworks — no extra steps needed.

macOS Apple Silicon (arm64): Homebrew's `ffmpeg`/`ffprobe`
(`brew install ffmpeg`) are native arm64 but **dynamically linked** against
other Homebrew dylibs (`/opt/homebrew/...`), so they won't run standalone on
a machine without the same Homebrew packages installed. Make them
standalone with `dylibbundler` (`brew install dylibbundler`), which copies
the dependency dylibs alongside the binaries and rewrites their load paths:

```bash
cp "$(brew --prefix ffmpeg)/bin/ffmpeg" "$(brew --prefix ffmpeg)/bin/ffprobe" binaries/darwin-arm64/
chmod +w binaries/darwin-arm64/ffmpeg binaries/darwin-arm64/ffprobe
dylibbundler -od -b \
  -x binaries/darwin-arm64/ffmpeg \
  -x binaries/darwin-arm64/ffprobe \
  -d binaries/darwin-arm64/lib \
  -p '@executable_path/lib/'
```

Verify it worked (should print nothing, and run standalone):

```bash
otool -L binaries/darwin-arm64/ffmpeg | grep homebrew   # expect no output
```

`scripts/build-macos-arm64.sh` automatically copies `binaries/darwin-arm64/lib`
into the app bundle and re-signs it if that directory exists.

After placing binaries, make sure the macOS ones are executable:

```bash
chmod +x binaries/darwin-arm64/* binaries/darwin-amd64/*
```

Record the exact versions used in `../THIRD_PARTY_VERSIONS.md` for each
release.
