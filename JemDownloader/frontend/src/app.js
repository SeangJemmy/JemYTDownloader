import { api, looksLikeHttpUrl } from "./api.js";
import {
  State,
  strings,
  progressLabel,
  formatBytes,
  formatSpeed,
  formatEta,
  formatDuration,
} from "./state.js";

const el = (id) => document.getElementById(id);

const elements = {
  startupError: el("startup-error"),
  startupErrorTitle: el("startup-error-title"),
  startupDetailsToggle: el("startup-details-toggle"),
  startupDetails: el("startup-details"),

  mainPanel: el("main-panel"),
  urlInput: el("url-input"),
  findBtn: el("find-btn"),

  analyzingIndicator: el("analyzing-indicator"),

  errorPanel: el("error-panel"),
  errorMessage: el("error-message"),
  errorDetailsToggle: el("error-details-toggle"),
  errorDetails: el("error-details"),

  resultCard: el("result-card"),
  thumbnail: el("thumbnail"),
  mediaTitle: el("media-title"),
  mediaMeta: el("media-meta"),

  playlistContext: el("playlist-context"),
  scopeRadios: document.getElementsByName("scope"),

  qualityField: el("quality-field"),
  qualitySelect: el("quality-select"),
  typeSelect: el("type-select"),

  outputDir: el("output-dir"),
  changeFolderBtn: el("change-folder-btn"),

  downloadBtn: el("download-btn"),

  progressPanel: el("progress-panel"),
  progressBarFill: el("progress-bar-fill"),
  progressText: el("progress-text"),
  progressDetail: el("progress-detail"),
  cancelBtn: el("cancel-btn"),

  completedPanel: el("completed-panel"),
  completedMessage: el("completed-message"),
  completedSkipped: el("completed-skipped"),
  openFolderBtn: el("open-folder-btn"),
  newDownloadBtn: el("new-download-btn"),

  convertPrompt: el("convert-prompt"),
  convertPromptMessage: el("convert-prompt-message"),
  convertBtn: el("convert-btn"),
  skipConvertBtn: el("skip-convert-btn"),
  convertProgress: el("convert-progress"),
  convertProgressFill: el("convert-progress-fill"),
  convertProgressText: el("convert-progress-text"),

  cancelledPanel: el("cancelled-panel"),
  retryBtn: el("retry-btn"),

  settingsBtn: el("settings-btn"),
  settingsModal: el("settings-modal"),
  closeSettingsBtn: el("close-settings-btn"),
  currentVersion: el("current-version"),
  checkUpdateBtn: el("check-update-btn"),
  updateStatus: el("update-status"),

  convertFileBtn: el("convert-file-btn"),
  convertFileStatus: el("convert-file-status"),
  convertFileProgress: el("convert-file-progress"),
  convertFileProgressFill: el("convert-file-progress-fill"),
  convertFileProgressText: el("convert-file-progress-text"),

  viewLogBtn: el("view-log-btn"),
  openLogFolderBtn: el("open-log-folder-btn"),
  logViewer: el("log-viewer"),
  logContent: el("log-content"),
  copyLogBtn: el("copy-log-btn"),
  refreshLogBtn: el("refresh-log-btn"),
  logStatus: el("log-status"),
};

let state = State.IDLE;
let settings = null;
let lastResult = null;
let lastRequestedURL = "";
let analyzeToken = 0;
let lastCompletedDir = "";
let searchLocked = false; // true while a download is in progress
let pendingConversion = []; // file paths offered for compatibility conversion
// null when idle; otherwise which progress UI a running conversion's
// "download:progress" (Status: "transcoding") events should update —
// "completed" is the post-download prompt, "settings" is the standalone
// "Convert a video file…" picker.
let conversionTarget = null;

function show(elm) {
  elm.classList.remove("hidden");
}
function hide(elm) {
  elm.classList.add("hidden");
}

// Keeps the thumbnail/title visible while downloading instead of hiding
// the whole card — only the interactive controls (quality, type, folder,
// download button) become non-clickable, so the user can still see what's
// downloading.
function setResultControlsDisabled(disabled) {
  elements.resultCard.classList.toggle("downloading", disabled);
  for (const radio of elements.scopeRadios) radio.disabled = disabled;
  elements.qualitySelect.disabled = disabled;
  elements.typeSelect.disabled = disabled;
  elements.changeFolderBtn.disabled = disabled;
  elements.downloadBtn.disabled = disabled;
}

// Recomputes the Find button's disabled state from both the URL field's
// validity and whether a download is currently locking the search UI.
function updateFindBtnDisabled() {
  elements.findBtn.disabled = searchLocked || !looksLikeHttpUrl(elements.urlInput.value.trim());
}

function setState(next) {
  state = next;

  hide(elements.analyzingIndicator);
  hide(elements.errorPanel);
  hide(elements.progressPanel);
  hide(elements.completedPanel);
  hide(elements.cancelledPanel);

  // The result card (thumbnail/title/controls) stays visible through
  // READY, DOWNLOADING, and COMPLETED; only its controls get disabled once
  // a download starts, so the user always sees what they downloaded.
  if (state === State.READY || state === State.DOWNLOADING || state === State.COMPLETED) {
    show(elements.resultCard);
    setResultControlsDisabled(state !== State.READY);
  } else {
    hide(elements.resultCard);
    setResultControlsDisabled(false);
  }

  // Once a download has actually started, pasting a new link and hitting
  // Find would pull the rug out from under it — lock the search UI until
  // it's done.
  searchLocked = state === State.DOWNLOADING;
  elements.urlInput.disabled = searchLocked;
  updateFindBtnDisabled();

  switch (state) {
    case State.ANALYZING:
      show(elements.analyzingIndicator);
      break;
    case State.DOWNLOADING:
      show(elements.progressPanel);
      break;
    case State.COMPLETED:
      show(elements.completedPanel);
      break;
    case State.CANCELLED:
      show(elements.cancelledPanel);
      break;
    case State.ERROR:
      show(elements.errorPanel);
      break;
    case State.READY:
    case State.IDLE:
    default:
      break;
  }
}

async function init() {
  const startupInfo = await api.getStartupInfo();

  if (!startupInfo.ready) {
    elements.startupErrorTitle.textContent = strings.missingComponentTitle;
    elements.startupDetails.textContent = (startupInfo.missingBinaryHints || []).join("\n");
    show(elements.startupError);
    hide(elements.mainPanel);
    return;
  }

  show(elements.mainPanel);
  settings = await api.getSettings();
  elements.outputDir.textContent = settings.outputDirectory || startupInfo.outputDirectory;

  wireEvents();
  wireDownloadEvents();
  setState(State.IDLE);
}

function wireEvents() {
  elements.startupDetailsToggle.addEventListener("click", () => {
    elements.startupDetails.classList.toggle("hidden");
  });

  // Analysis only starts when the user explicitly asks for it (Find button
  // or Enter) — pasting a link alone no longer auto-triggers a lookup.
  elements.urlInput.addEventListener("input", () => {
    const value = elements.urlInput.value.trim();
    updateFindBtnDisabled();
    if (!looksLikeHttpUrl(value) && state !== State.IDLE) {
      setState(State.IDLE);
    }
  });

  elements.urlInput.addEventListener("keydown", (evt) => {
    if (evt.key === "Enter") {
      evt.preventDefault();
      triggerAnalyze();
    }
  });

  elements.findBtn.addEventListener("click", () => triggerAnalyze());

  elements.errorDetailsToggle.addEventListener("click", () => {
    elements.errorDetails.classList.toggle("hidden");
    elements.errorDetailsToggle.textContent = elements.errorDetails.classList.contains("hidden")
      ? strings.showDetails
      : strings.hideDetails;
  });

  elements.typeSelect.addEventListener("change", () => {
    updateQualityVisibility();
    persistDefaults();
  });
  elements.qualitySelect.addEventListener("change", persistDefaults);

  elements.changeFolderBtn.addEventListener("click", async () => {
    const dir = await api.chooseOutputDirectory();
    if (dir) {
      settings.outputDirectory = dir;
      elements.outputDir.textContent = dir;
    }
  });

  elements.downloadBtn.addEventListener("click", startDownload);
  elements.cancelBtn.addEventListener("click", () => api.cancelDownload());

  elements.openFolderBtn.addEventListener("click", () => {
    api.openOutputDirectory(lastCompletedDir || settings.outputDirectory);
  });

  elements.newDownloadBtn.addEventListener("click", () => {
    elements.urlInput.value = "";
    lastResult = null;
    setState(State.IDLE);
    elements.urlInput.focus();
  });

  elements.retryBtn.addEventListener("click", () => {
    if (lastResult) {
      renderResult(lastResult);
      setState(State.READY);
    } else {
      setState(State.IDLE);
    }
  });

  elements.convertBtn.addEventListener("click", async () => {
    if (pendingConversion.length === 0) return;
    hide(elements.convertPrompt);
    show(elements.convertProgress);
    elements.convertProgressFill.style.width = "0%";
    elements.convertProgressText.textContent = "Converting for wider compatibility…";
    conversionTarget = "completed";
    try {
      await api.convertForCompatibility(pendingConversion.map((f) => f.path));
    } catch (err) {
      conversionTarget = null;
      hide(elements.convertProgress);
      elements.completedSkipped.textContent = `Couldn't start conversion: ${err}`;
      show(elements.completedSkipped);
    }
  });

  elements.skipConvertBtn.addEventListener("click", () => {
    hide(elements.convertPrompt);
    pendingConversion = [];
  });

  elements.convertFileBtn.addEventListener("click", async () => {
    elements.convertFileStatus.textContent = "";
    hide(elements.convertFileProgress);

    let path;
    try {
      path = await api.chooseVideoFile();
    } catch (err) {
      elements.convertFileStatus.textContent = String(err);
      return;
    }
    if (!path) return; // user cancelled the picker

    elements.convertFileStatus.textContent = "Checking this file…";
    let info;
    try {
      info = await api.probeFileCompatibility(path);
    } catch (err) {
      elements.convertFileStatus.textContent = String(err);
      return;
    }

    if (!info) {
      elements.convertFileStatus.textContent = "This file is already compatible — no conversion needed.";
      return;
    }

    elements.convertFileStatus.textContent = "";
    show(elements.convertFileProgress);
    elements.convertFileProgressFill.style.width = "0%";
    elements.convertFileProgressText.textContent = "Converting for wider compatibility…";
    conversionTarget = "settings";
    try {
      await api.convertForCompatibility([info.path]);
    } catch (err) {
      conversionTarget = null;
      hide(elements.convertFileProgress);
      elements.convertFileStatus.textContent = `Couldn't start conversion: ${err}`;
    }
  });

  elements.settingsBtn.addEventListener("click", async () => {
    show(elements.settingsModal);
    elements.currentVersion.textContent = "";
    elements.updateStatus.textContent = "";
    hide(elements.logViewer);
    elements.logStatus.textContent = "";
    try {
      const info = await api.checkYtDlpUpdate();
      elements.currentVersion.textContent = `Current version: ${info.currentVersion}`;
    } catch (err) {
      elements.currentVersion.textContent = String(err);
    }
  });

  elements.closeSettingsBtn.addEventListener("click", () => hide(elements.settingsModal));

  elements.checkUpdateBtn.addEventListener("click", async () => {
    elements.checkUpdateBtn.disabled = true;
    elements.updateStatus.textContent = "Checking…";
    try {
      const info = await api.updateYtDlp();
      elements.currentVersion.textContent = `Current version: ${info.currentVersion}`;
      elements.updateStatus.textContent = info.updated
        ? `Updated from ${info.previousVersion} to ${info.currentVersion}.`
        : strings.upToDate;
    } catch (err) {
      elements.updateStatus.textContent = String(err);
    } finally {
      elements.checkUpdateBtn.disabled = false;
    }
  });

  elements.viewLogBtn.addEventListener("click", async () => {
    if (!elements.logViewer.classList.contains("hidden")) {
      hide(elements.logViewer);
      return;
    }
    show(elements.logViewer);
    await loadLogContents();
  });

  elements.refreshLogBtn.addEventListener("click", loadLogContents);

  elements.copyLogBtn.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(elements.logContent.textContent);
      elements.logStatus.textContent = "Copied to clipboard.";
    } catch (err) {
      elements.logStatus.textContent = `Couldn't copy: ${err}`;
    }
  });

  elements.openLogFolderBtn.addEventListener("click", async () => {
    try {
      await api.openLogDirectory();
    } catch (err) {
      elements.logStatus.textContent = String(err);
    }
  });
}

// Fetches and displays the log file's contents in the Settings log viewer,
// scrolled to the most recent (bottom) entries.
async function loadLogContents() {
  elements.logStatus.textContent = "Loading…";
  try {
    const contents = await api.getLogContents();
    elements.logContent.textContent = contents || "No log entries yet.";
    elements.logStatus.textContent = "";
    elements.logContent.scrollTop = elements.logContent.scrollHeight;
  } catch (err) {
    elements.logStatus.textContent = String(err);
  }
}

function wireDownloadEvents() {
  api.onDownloadProgress((progress) => {
    // A user-initiated conversion (from the completed-panel prompt, or the
    // standalone Settings picker) reuses this same event (Status:
    // "transcoding") but must update its own progress bar, not pull the UI
    // back into the main downloading view.
    if (conversionTarget === "completed") {
      elements.convertProgressFill.style.width = `${Math.max(0, Math.min(100, progress.percent || 0))}%`;
      elements.convertProgressText.textContent = progressLabel(progress);
      return;
    }
    if (conversionTarget === "settings") {
      elements.convertFileProgressFill.style.width = `${Math.max(0, Math.min(100, progress.percent || 0))}%`;
      elements.convertFileProgressText.textContent = progressLabel(progress);
      return;
    }

    if (state !== State.DOWNLOADING) setState(State.DOWNLOADING);

    elements.progressBarFill.style.width = `${Math.max(0, Math.min(100, progress.percent || 0))}%`;
    elements.progressText.textContent = progressLabel(progress);

    const parts = [];
    if (progress.downloaded && progress.total) {
      parts.push(`${formatBytes(progress.downloaded)} / ${formatBytes(progress.total)}`);
    }
    const speed = formatSpeed(progress.speed);
    if (speed) parts.push(speed);
    const eta = formatEta(progress.eta);
    if (eta) parts.push(eta);
    elements.progressDetail.textContent = parts.join(" · ");
  });

  api.onDownloadCompleted((payload) => {
    lastCompletedDir = payload?.outputDirectory || settings.outputDirectory;

    const skipped = payload?.skipped || [];
    const downloadedAny = payload?.downloadedAny !== false;

    elements.completedMessage.textContent = downloadedAny
      ? "✓ Download complete"
      : payload?.summary || "No videos in this playlist could be downloaded.";

    if (skipped.length > 0) {
      const label = skipped.length === 1 ? "1 video was skipped" : `${skipped.length} videos were skipped`;
      const reasons = skipped.map((s) => `• ${s.friendlyReason || s.reason}`).join("\n");
      elements.completedSkipped.textContent = downloadedAny ? `${label}:\n${reasons}` : reasons;
      show(elements.completedSkipped);
    } else {
      hide(elements.completedSkipped);
    }

    conversionTarget = null;
    hide(elements.convertProgress);
    pendingConversion = payload?.needsConversion || [];
    if (downloadedAny && pendingConversion.length > 0) {
      const label =
        pendingConversion.length === 1
          ? "This video might not play on some devices (car systems, TVs, etc.)."
          : `${pendingConversion.length} of these videos might not play on some devices (car systems, TVs, etc.).`;
      elements.convertPromptMessage.textContent = `${label} Convert for wider compatibility?`;
      show(elements.convertPrompt);
    } else {
      hide(elements.convertPrompt);
    }

    // With nothing downloaded there's no folder worth opening yet.
    elements.openFolderBtn.classList.toggle("hidden", !downloadedAny);

    setState(State.COMPLETED);
  });

  api.onDownloadCancelled(() => {
    if (conversionTarget === "settings") {
      conversionTarget = null;
      hide(elements.convertFileProgress);
      elements.convertFileStatus.textContent = "Cancelled.";
      return;
    }
    conversionTarget = null;
    setState(State.CANCELLED);
  });

  api.onDownloadError((friendlyError) => {
    if (conversionTarget === "settings") {
      conversionTarget = null;
      hide(elements.convertFileProgress);
      elements.convertFileStatus.textContent = friendlyError?.message || "Something went wrong.";
      return;
    }
    conversionTarget = null;
    showError(friendlyError);
  });

  api.onConversionCompleted((payload) => {
    const target = conversionTarget;
    conversionTarget = null;

    const converted = payload?.converted || [];
    const failed = payload?.failed || [];
    const notes = [];
    if (converted.length > 0) {
      notes.push(converted.length === 1 ? "Converted 1 video for wider compatibility." : `Converted ${converted.length} videos for wider compatibility.`);
    }
    if (failed.length > 0) {
      notes.push(`Couldn't convert: ${failed.join(", ")}`);
    }

    if (target === "settings") {
      hide(elements.convertFileProgress);
      elements.convertFileStatus.textContent = notes.join(" ") || "Done.";
      return;
    }

    hide(elements.convertProgress);
    if (notes.length > 0) {
      elements.completedSkipped.textContent = notes.join("\n");
      show(elements.completedSkipped);
    }
  });
}

async function triggerAnalyze() {
  const url = elements.urlInput.value.trim();
  if (!looksLikeHttpUrl(url)) return;

  lastRequestedURL = url;
  const token = ++analyzeToken;

  setState(State.ANALYZING);
  elements.findBtn.disabled = true;

  const response = await api.analyzeURL(url);

  if (token !== analyzeToken || elements.urlInput.value.trim() !== lastRequestedURL) {
    return; // superseded by a newer analysis
  }

  updateFindBtnDisabled();

  if (response.error) {
    if (!response.error.message) return; // silently-superseded backend analysis
    showError(response.error);
    return;
  }

  lastResult = response.result;
  renderResult(response.result);
  setState(State.READY);
}

function showError(friendlyError) {
  elements.errorMessage.textContent = friendlyError.message;
  if (friendlyError.detail) {
    show(elements.errorDetailsToggle);
    elements.errorDetails.textContent = friendlyError.detail;
  } else {
    hide(elements.errorDetailsToggle);
  }
  hide(elements.errorDetails);
  elements.errorDetailsToggle.textContent = strings.showDetails;
  setState(State.ERROR);
}

function renderResult(result) {
  elements.thumbnail.src = result.thumbnail || "";
  elements.thumbnail.classList.toggle("hidden", !result.thumbnail);
  elements.mediaTitle.textContent = result.title || "Untitled";

  if (result.kind === "playlist") {
    const count = result.playlistCount ? `${result.playlistCount} videos` : "Playlist";
    elements.mediaMeta.textContent = [result.uploader, count].filter(Boolean).join(" · ");
  } else {
    const duration = formatDuration(result.durationSeconds);
    elements.mediaMeta.textContent = [result.uploader, duration].filter(Boolean).join(" · ");
  }

  elements.playlistContext.classList.toggle("hidden", !result.hasPlaylistContext);
  if (result.hasPlaylistContext) {
    elements.scopeRadios[0].checked = true; // default: this video only
  }

  populateQualitySelect(result.qualities || []);
  updateQualityVisibility();
}

function populateQualitySelect(qualities) {
  elements.qualitySelect.innerHTML = "";
  for (const q of qualities) {
    const opt = document.createElement("option");
    opt.value = String(q.height);
    opt.textContent = q.label;
    elements.qualitySelect.appendChild(opt);
  }

  const preferred = settings?.defaultQuality;
  if (preferred && [...elements.qualitySelect.options].some((o) => o.value === preferred)) {
    elements.qualitySelect.value = preferred;
  }
}

function updateQualityVisibility() {
  const isVideo = elements.typeSelect.value === "video";
  elements.qualityField.classList.toggle("hidden", !isVideo);
}

function currentScope() {
  if (lastResult?.kind === "playlist") return "playlist";
  if (lastResult?.hasPlaylistContext) {
    for (const radio of elements.scopeRadios) {
      if (radio.checked) return radio.value;
    }
  }
  return "single";
}

function persistDefaults() {
  if (!settings) return;
  settings.defaultQuality = elements.qualitySelect.value || "0";
  const type = elements.typeSelect.value;
  settings.defaultDownloadType = type === "video" ? "video" : "audio";
  if (type === "mp3") settings.audioFormat = "mp3";
  if (type === "m4a") settings.audioFormat = "best";
  api.saveSettings(settings).catch(() => {});
}

async function startDownload() {
  const typeValue = elements.typeSelect.value;
  const mediaType = typeValue === "video" ? "video" : "audio";
  const audioFormat = typeValue === "mp3" ? "mp3" : typeValue === "m4a" ? "best" : "";

  const req = {
    url: elements.urlInput.value.trim(),
    scope: currentScope(),
    mediaType,
    quality: Number(elements.qualitySelect.value || "0"),
    audioFormat,
    outputDirectory: settings.outputDirectory || "",
  };

  try {
    await api.startDownload(req);
    setState(State.DOWNLOADING);
    elements.progressBarFill.style.width = "0%";
    elements.progressText.textContent = "Downloading…";
    elements.progressDetail.textContent = "";
  } catch (err) {
    showError({ message: "Something went wrong starting the download.", detail: String(err) });
  }
}

init();
