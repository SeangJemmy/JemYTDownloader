# Third-party components

Update this file each time bundled binaries are refreshed for a release.

| Component | Version | Platform | Source |
|-----------|---------|----------|--------|
| yt-dlp | 2026.08.18.122307 (**nightly**) | macOS arm64 (universal2 binary) | https://github.com/yt-dlp/yt-dlp-nightly-builds/releases (`yt-dlp_macos`) |
| yt-dlp | 2026.08.18.122307 (**nightly**) | Windows amd64 | https://github.com/yt-dlp/yt-dlp-nightly-builds/releases (`yt-dlp.exe`) |
| FFmpeg / ffprobe | 8.1.1 | macOS arm64 | Homebrew (`brew install ffmpeg`), re-bundled standalone with `dylibbundler` |
| FFmpeg / ffprobe | n8.1 (**GPL**) | Windows amd64 | https://github.com/BtbN/FFmpeg-Builds (`ffmpeg-n8.1-latest-win64-gpl`) |
| Wails | v2.14.0 | all | https://github.com/wailsapp/wails |
| Go | 1.25.x | all | https://go.dev |
| NSIS (build tool only, not shipped) | 3.12 | build machine | https://nsis.sourceforge.io |

**Important**: yt-dlp is bundled from the **nightly** channel, not stable,
and `internal/updater/ytdlp.go`'s in-app updater also tracks nightly.
Stable (2026.07.04 at time of writing) uses YouTube's `android_vr` player
client, which YouTube started rejecting with a blanket 403 — every video,
every attempt, no exceptions (confirmed via
[yt-dlp#17456](https://github.com/yt-dlp/yt-dlp/issues/17456)). The fix
landed in nightly weeks before it reached a stable release. yt-dlp's own
maintainers recommend nightly for exactly this failure mode. If you're
refreshing these binaries later, prefer nightly again unless you've
confirmed a stable release has caught up — check by trying a real
download, not just comparing version numbers.

Note: the macOS arm64 FFmpeg/ffprobe are Homebrew's dynamically-linked build,
made standalone by copying their dependency dylibs into `Contents/Resources/bin/lib`
and rewriting load paths to `@executable_path/lib/...` via `dylibbundler`
(see `scripts/build-macos-arm64.sh`). The Windows build is natively
static/self-contained already.

**Important**: the Windows FFmpeg build must be the **GPL** variant, not
LGPL. The LGPL variant excludes libx264/libx265 entirely (they're
GPL-licensed) — the app's H.264 compatibility conversion silently fails
without them (`-c:v libx264` calls an encoder that doesn't exist in that
build). Verify with `strings ffmpeg.exe | grep -o -- '--enable-libx264'`
before bundling a replacement build.

## Licenses

- yt-dlp: Unlicense (public domain) — https://github.com/yt-dlp/yt-dlp/blob/master/LICENSE
- FFmpeg: this build uses **GPL** (both the macOS Homebrew build and the
  Windows BtbN build are GPL, for libx264/libx265 support) — if your
  distribution needs to avoid GPL obligations, you'd need to rebuild FFmpeg
  with `--disable-gpl` and accept losing H.264 encoding (the compatibility
  conversion feature) as a result.
- Wails: MIT — https://github.com/wailsapp/wails/blob/master/LICENSE
