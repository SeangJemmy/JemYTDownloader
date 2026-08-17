#!/usr/bin/env bash
# Builds the macOS ARM64 (.app) release. Requires yt-dlp/ffmpeg/ffprobe for
# darwin-arm64 to already be present in binaries/darwin-arm64 — see
# binaries/README.md for where to get them. This script never downloads
# binaries itself.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="JemDownloader"
BIN_SRC="$ROOT_DIR/binaries/darwin-arm64"

for name in yt-dlp ffmpeg ffprobe; do
  if [ ! -f "$BIN_SRC/$name" ]; then
    echo "error: missing $BIN_SRC/$name" >&2
    echo "See binaries/README.md for how to obtain the darwin-arm64 helper binaries." >&2
    exit 1
  fi
done

echo "==> Building $APP_NAME for darwin/arm64"
cd "$ROOT_DIR"
wails build -platform darwin/arm64 -clean

APP_PATH="$ROOT_DIR/build/bin/$APP_NAME.app"
RESOURCES_BIN="$APP_PATH/Contents/Resources/bin"

echo "==> Bundling helper binaries into $RESOURCES_BIN"
mkdir -p "$RESOURCES_BIN"
cp "$BIN_SRC/yt-dlp" "$RESOURCES_BIN/yt-dlp"
cp "$BIN_SRC/ffmpeg" "$RESOURCES_BIN/ffmpeg"
cp "$BIN_SRC/ffprobe" "$RESOURCES_BIN/ffprobe"
chmod +x "$RESOURCES_BIN"/yt-dlp "$RESOURCES_BIN"/ffmpeg "$RESOURCES_BIN"/ffprobe

DIST_DIR="$ROOT_DIR/dist/JemDownloader-macOS-arm64"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"
cp -R "$APP_PATH" "$DIST_DIR/"

echo "==> Done: $DIST_DIR/$APP_NAME.app"
echo "Note: this build is only ad-hoc/self-signed. See README.md for code signing and notarization notes before distributing it."
