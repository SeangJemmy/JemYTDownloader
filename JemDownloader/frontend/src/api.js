// Thin wrapper around the generated Wails bindings and runtime events.
// Keeping this as the only module that imports from wailsjs/ makes the rest
// of the frontend easy to reason about and easy to re-target later.

import {
  GetStartupInfo,
  AnalyzeURL,
  StartDownload,
  CancelDownload,
  ChooseOutputDirectory,
  OpenOutputDirectory,
  GetSettings,
  SaveSettings,
  CheckYtDlpUpdate,
  UpdateYtDlp,
  ConvertForCompatibility,
  ChooseVideoFile,
  ProbeFileCompatibility,
  GetLogContents,
  OpenLogDirectory,
} from "../wailsjs/go/main/App";

import { EventsOn } from "../wailsjs/runtime/runtime";

export const api = {
  getStartupInfo: () => GetStartupInfo(),
  analyzeURL: (url) => AnalyzeURL(url),
  startDownload: (req) => StartDownload(req),
  cancelDownload: () => CancelDownload(),
  chooseOutputDirectory: () => ChooseOutputDirectory(),
  openOutputDirectory: (path) => OpenOutputDirectory(path),
  getSettings: () => GetSettings(),
  saveSettings: (settings) => SaveSettings(settings),
  checkYtDlpUpdate: () => CheckYtDlpUpdate(),
  updateYtDlp: () => UpdateYtDlp(),
  convertForCompatibility: (paths) => ConvertForCompatibility(paths),
  chooseVideoFile: () => ChooseVideoFile(),
  probeFileCompatibility: (path) => ProbeFileCompatibility(path),
  getLogContents: () => GetLogContents(),
  openLogDirectory: () => OpenLogDirectory(),

  onDownloadProgress: (handler) => EventsOn("download:progress", handler),
  onDownloadCompleted: (handler) => EventsOn("download:completed", handler),
  onDownloadCancelled: (handler) => EventsOn("download:cancelled", handler),
  onDownloadError: (handler) => EventsOn("download:error", handler),
  onConversionCompleted: (handler) => EventsOn("conversion:completed", handler),
};

export function looksLikeHttpUrl(value) {
  if (!value) return false;
  try {
    const u = new URL(value.trim());
    return u.protocol === "http:" || u.protocol === "https:";
  } catch {
    return false;
  }
}

export function debounce(fn, delayMs) {
  let timer = null;
  return (...args) => {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => fn(...args), delayMs);
  };
}
