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

# ffmpeg/ffprobe built via Homebrew are dynamically linked against Homebrew's
# own dylibs; if binaries/darwin-arm64/lib exists (see binaries/README.md),
# it holds those dylibs already rewritten to load via @executable_path/lib
# (e.g. with dylibbundler), making the pair self-contained.
if [ -d "$BIN_SRC/lib" ]; then
  echo "==> Bundling dylibs into $RESOURCES_BIN/lib"
  cp -R "$BIN_SRC/lib" "$RESOURCES_BIN/lib"
fi

echo "==> Re-signing app bundle (ad-hoc) after adding binaries"
codesign --force --deep --sign - "$APP_PATH"

DIST_DIR="$ROOT_DIR/dist/JemDownloader-macOS-arm64"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"
cp -R "$APP_PATH" "$DIST_DIR/"

DMG_PATH="$ROOT_DIR/dist/JemDownloader-macOS-arm64.dmg"
echo "==> Creating $DMG_PATH"
rm -f "$DMG_PATH"
STAGING_DIR=$(mktemp -d)
cp -R "$APP_PATH" "$STAGING_DIR/"
ln -s /Applications "$STAGING_DIR/Applications"
hdiutil create -volname "$APP_NAME" -srcfolder "$STAGING_DIR" -ov -format UDZO "$DMG_PATH" >/dev/null
rm -rf "$STAGING_DIR"

echo "==> Done: $DIST_DIR/$APP_NAME.app"
echo "==> Done: $DMG_PATH"
echo "Note: this build is only ad-hoc/self-signed. See README.md for code signing and notarization notes before distributing it."
