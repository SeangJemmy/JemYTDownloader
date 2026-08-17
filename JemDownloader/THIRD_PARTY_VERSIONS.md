# Third-party components

Update this file each time bundled binaries are refreshed for a release.

| Component | Version | Platform | Source |
|-----------|---------|----------|--------|
| yt-dlp | 2026.07.04 | macOS (universal2, arm64+amd64) | https://github.com/yt-dlp/yt-dlp/releases (`yt-dlp_macos`) |
| yt-dlp | 2026.07.04 | Windows amd64 | https://github.com/yt-dlp/yt-dlp/releases (`yt-dlp.exe`) |
| FFmpeg / ffprobe | 8.1.1 | macOS arm64 | Homebrew (`brew install ffmpeg`), re-bundled standalone with `dylibbundler` |
| FFmpeg / ffprobe | 9.0.1 | macOS amd64 (Intel) | https://evermeet.cx/ffmpeg/ (static build) |
| FFmpeg / ffprobe | n8.1 (LGPL) | Windows amd64 | https://github.com/BtbN/FFmpeg-Builds (`ffmpeg-n8.1-latest-win64-lgpl`) |
| Wails | v2.14.0 | all | https://github.com/wailsapp/wails |
| Go | 1.25.x | all | https://go.dev |
| NSIS (build tool only, not shipped) | 3.12 | build machine | https://nsis.sourceforge.io |

Note: the macOS arm64 FFmpeg/ffprobe are Homebrew's dynamically-linked build,
made standalone by copying their dependency dylibs into `Contents/Resources/bin/lib`
and rewriting load paths to `@executable_path/lib/...` via `dylibbundler`
(see `scripts/build-macos-arm64.sh`). The Intel and Windows builds are
natively static/self-contained already.

## Licenses

- yt-dlp: Unlicense (public domain) — https://github.com/yt-dlp/yt-dlp/blob/master/LICENSE
- FFmpeg: LGPL/GPL depending on build configuration — verify the license of
  whichever static build is bundled and include its license text alongside
  the release if required. The Windows build above uses the LGPL variant;
  the macOS Homebrew build is GPL (built with `--enable-gpl`) — if that
  matters for your distribution, rebuild FFmpeg with `--disable-gpl` and
  only LGPL-compatible options.
- Wails: MIT — https://github.com/wailsapp/wails/blob/master/LICENSE
