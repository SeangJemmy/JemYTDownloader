// Explicit state machine (spec section 33) and centralized UI strings
// (spec section 47: English only for V1, but kept in one place so Khmer
// can be added later without hunting through markup).

export const State = Object.freeze({
  IDLE: "idle",
  ANALYZING: "analyzing",
  READY: "ready",
  DOWNLOADING: "downloading",
  COMPLETED: "completed",
  CANCELLED: "cancelled",
  ERROR: "error",
});

export const strings = {
  appTitle: "JemDownloader",
  urlLabel: "Paste video or playlist link from YouTube",
  urlPlaceholder: "https://...",
  analyzing: "Analyzing…",
  qualityLabel: "Quality",
  downloadAsLabel: "Download as",
  saveToLabel: "Save to",
  change: "Change",
  download: "Download",
  cancel: "Cancel",
  openFolder: "Open Folder",
  downloadComplete: "Download complete",
  downloadCancelled: "Download cancelled.",
  tryAgain: "Try again",
  showDetails: "Show Details",
  hideDetails: "Hide Details",
  playlistContextQuestion: "This video is part of a playlist",
  playlistContextSingle: "Download this video only",
  playlistContextFull: "Download entire playlist",
  videoLabel: "Video (MP4)",
  audioMp3Label: "MP3",
  audioBestLabel: "M4A / Best Audio",
  missingComponentTitle: "JemDownloader is missing a required component.",
  missingComponentShowDetails: "Show Details",
  settings: "Settings",
  checkForUpdates: "Check for downloader updates",
  updateAvailable: "A downloader engine update is available.",
  update: "Update",
  later: "Later",
  upToDate: "The downloader engine is up to date.",
};

export function progressLabel(progress) {
  if (progress.status === "transcoding") {
    return "Converting for wider compatibility…";
  }
  if (progress.status === "retrying") {
    return "Connection hiccup, retrying…";
  }
  if (progress.totalItems > 0) {
    return `Video ${progress.currentIndex} of ${progress.totalItems}`;
  }
  return "Downloading…";
}

export function formatBytes(bytes) {
  if (!bytes || bytes <= 0) return "";
  const units = ["B", "KB", "MB", "GB"];
  let value = bytes;
  let unitIndex = 0;
  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024;
    unitIndex++;
  }
  return `${value.toFixed(1)} ${units[unitIndex]}`;
}

export function formatSpeed(bytesPerSecond) {
  if (!bytesPerSecond || bytesPerSecond <= 0) return "";
  return `${formatBytes(bytesPerSecond)}/s`;
}

export function formatEta(seconds) {
  if (!seconds || seconds <= 0) return "";
  const m = Math.floor(seconds / 60);
  const s = Math.floor(seconds % 60);
  return `ETA ${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function formatDuration(totalSeconds) {
  if (!totalSeconds || totalSeconds <= 0) return "";
  const total = Math.floor(totalSeconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (h > 0) {
    return `${h}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  }
  return `${m}:${String(s).padStart(2, "0")}`;
}
