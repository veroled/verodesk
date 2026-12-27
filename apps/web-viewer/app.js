import { initCinemaAdPlayer } from "./ad-player.js";
import { initAssistHost } from "./assist-host.js?v=20261215b";
import { initI18n } from "./i18n.js";

initI18n();

const viewHome = document.getElementById("viewHome");
const viewSession = document.getElementById("viewSession");
const viewSummary = document.getElementById("viewSummary");

const connectForm = document.getElementById("connectForm");
const codeInput = document.getElementById("codeInput");
const pinInput = document.getElementById("pinInput");
const signalingInput = document.getElementById("signalingInput");
const connectBtn = document.getElementById("connectBtn");
const statusBox = document.getElementById("statusBox");
const serverModeBadge = document.getElementById("serverModeBadge");
const accountLoggedOut = document.getElementById("accountLoggedOut");
const accountLoggedIn = document.getElementById("accountLoggedIn");
const userBadge = document.getElementById("userBadge");
const btnLogout = document.getElementById("btnLogout");
const authNotice = document.getElementById("authNotice");
const devicesSection = document.getElementById("devicesSection");
const devicesEyebrow = document.getElementById("devicesEyebrow");
const devicesTitle = document.getElementById("devicesTitle");
const devicesList = document.getElementById("devicesList");
const btnRefreshDevices = document.getElementById("btnRefreshDevices");
const addDeviceDetails = document.getElementById("addDeviceDetails");
const addDeviceForm = document.getElementById("addDeviceForm");
const devNameInput = document.getElementById("devNameInput");
const devCodeInput = document.getElementById("devCodeInput");
const devPinInput = document.getElementById("devPinInput");
const devOsInput = document.getElementById("devOsInput");
const rememberCheck = document.getElementById("rememberCheck");

const remoteVideo = document.getElementById("remoteVideo");
const stage = document.getElementById("stage");
const videoOverlay = document.getElementById("videoOverlay");
const videoOverlayText = document.getElementById("videoOverlayText");
const overlayRetryRow = document.getElementById("overlayRetryRow");
const btnOverlayRetry = document.getElementById("btnOverlayRetry");
const btnOverlayCancel = document.getElementById("btnOverlayCancel");
const hudHostName = document.getElementById("hudHostName");
const hudCode = document.getElementById("hudCode");
const hudRes = document.getElementById("hudRes");
const hudFps = document.getElementById("hudFps");
const hudRtt = document.getElementById("hudRtt");

const btnHealth = document.getElementById("btnHealth");
const hudHealthDot = document.getElementById("hudHealthDot");
const hudCpuMini = document.getElementById("hudCpuMini");
const healthDrawer = document.getElementById("healthDrawer");
const btnCloseHealth = document.getElementById("btnCloseHealth");
const hHostTitle = document.getElementById("hHostTitle");
const hOverallBadge = document.getElementById("hOverallBadge");
const hCpuPct = document.getElementById("hCpuPct");
const hCpuBar = document.getElementById("hCpuBar");
const hCpuSub = document.getElementById("hCpuSub");
const hRamText = document.getElementById("hRamText");
const hRamBar = document.getElementById("hRamBar");
const hRamSub = document.getElementById("hRamSub");
const hDiskCount = document.getElementById("hDiskCount");
const hDiskList = document.getElementById("hDiskList");
const hGpu = document.getElementById("hGpu");
const hOs = document.getElementById("hOs");
const hHostVersion = document.getElementById("hHostVersion");
const hUptime = document.getElementById("hUptime");
const hIps = document.getElementById("hIps");
const btnOpenChangelog = document.getElementById("btnOpenChangelog");
const btnOpenChangelogFooter = document.getElementById("btnOpenChangelogFooter");
const changelogModal = document.getElementById("changelogModal");
const btnCloseChangelog = document.getElementById("btnCloseChangelog");
const qaDisplayOffExit = document.getElementById("qaDisplayOffExit");
const LATEST_HOST_VERSION = "0.5.1";
function isVersionOlder(current, latest) {
  const cur = String(current || "").trim().replace(/^v/i, "");
  if (!cur) return true;
  const a = cur.split(".").map((n) => parseInt(n, 10) || 0);
  const b = String(latest || "").trim().replace(/^v/i, "").split(".").map((n) => parseInt(n, 10) || 0);
  const len = Math.max(a.length, b.length);
  for (let i = 0; i < len; i++) {
    const da = a[i] || 0;
    const db = b[i] || 0;
    if (da !== db) return da < db;
  }
  return false;
}
const hWolBadge = document.getElementById("hWolBadge");
const hWolSummary = document.getElementById("hWolSummary");
const hWolList = document.getElementById("hWolList");
const btnOpenWolGuideHealth = document.getElementById("btnOpenWolGuideHealth");
const btnOpenWolGuideHome = document.getElementById("btnOpenWolGuideHome");
const wolGuideModal = document.getElementById("wolGuideModal");
const btnCloseWolGuide = document.getElementById("btnCloseWolGuide");
const wolGuideContext = document.getElementById("wolGuideContext");
const btnCopyWolPs = document.getElementById("btnCopyWolPs");
const wolPsCmd = document.getElementById("wolPsCmd");
const devMacInput = document.getElementById("devMacInput");
const devWolRelayInput = document.getElementById("devWolRelayInput");

const qualitySelect = document.getElementById("qualitySelect");
const monitorSelect = document.getElementById("monitorSelect");
const btnPrivacyScreen = document.getElementById("btnPrivacyScreen");
const btnScreenshot = document.getElementById("btnScreenshot");
const btnSnip = document.getElementById("btnSnip");
const btnClipboard = document.getElementById("btnClipboard");
const btnFullscreen = document.getElementById("btnFullscreen");
const btnDisconnect = document.getElementById("btnDisconnect");
const btnReconnect = document.getElementById("btnReconnect");
const btnBackHome = document.getElementById("btnBackHome");

const hActionsCard = document.getElementById("hActionsCard");
const qaTaskMgr = document.getElementById("qaTaskMgr");
const qaRestartShell = document.getElementById("qaRestartShell");
const hActionStatus = document.getElementById("hActionStatus");
const hEventsCard = document.getElementById("hEventsCard");
const hEventsBadge = document.getElementById("hEventsBadge");
const hEventsSummary = document.getElementById("hEventsSummary");
const hEventsList = document.getElementById("hEventsList");
const btnRefreshEvents = document.getElementById("btnRefreshEvents");
const btnCopyEventsReport = document.getElementById("btnCopyEventsReport");
const btnCopyFullDiag = document.getElementById("btnCopyFullDiag");
const snipOverlay = document.getElementById("snipOverlay");
const snipRect = document.getElementById("snipRect");
const pasteTrap = document.getElementById("pasteTrap");
const sessionToast = document.getElementById("sessionToast");
const sessionToastText = document.getElementById("sessionToastText");
const sessionToastAction = document.getElementById("sessionToastAction");

const sumCode = document.getElementById("sumCode");
const sumDuration = document.getElementById("sumDuration");
const sumRtt = document.getElementById("sumRtt");

let ws = null;
let pc = null;
let dc = null;
let dcMouse = null;
let hasRemoteDescription = false;
let pendingRemoteIce = [];
let statsTimer = null;
let sessionStart = 0;
let rttSamples = [];
// Qualità adattiva: se il ritardo di rete cresce (coda sul collegamento in uscita del PC remoto),
// il video arriva in ritardo di secondi e il cursore sembra "bloccato". Si scende di un gradino.
let rttMinSession = 0;
let rttRecent = [];
let lastAutoQualityAt = 0;
const QUALITY_STEPS = ["ultra", "balanced", "light"];
let lastCode = "";
let lastPin = "";
let cinemaAd = null;
let assistHost = null;
let currentUserName = "";
let viewOnlySession = false;
let waitingForVideoFrame = false;
let baselineDecodedFrames = 0;
let lastDecodedFrames = 0;
let lastPacketsReceived = 0;
let remoteHostHasNewProtocol = false;
let lastCaptureDetail = "";
let stallTimer = null;
let autoKickTimer = null;
let autoFallbackTimer = null;

// Appunti bidirezionali e traduzione scorciatoie cross-OS (Mac <-> Windows)
const isLocalMac = /Mac|iPhone|iPad|iPod/i.test(navigator.platform || navigator.userAgent);
let remoteOS = ""; // "darwin" | "windows" | "linux" | ""
let pendingRemoteClip = "";
let pendingRemoteClipNeedsGesture = false;
let clipFlashTimer = null;
let privacyScreenActive = false;
let lastTouchClickPt = { x: 0.5, y: 0.5 };
let mobileAutoZoomed = false;
let lastWolInfo = null;
let lastWolSyncedKey = "";
let wolPollTimer = null;
let renderedDevices = [];
let devicesPollTimer = null;
let devicesRefreshInFlight = false;
let lastDevicesStatusRefreshAt = 0;
const DEVICES_STATUS_POLL_MS = 15_000;
const DEVICES_FOCUS_THROTTLE_MS = 3_000;
let lastHealthSnapshot = null;
let lastEventsReport = null;
let currentEventsFilter = "crash";
let eventsRequestedInSession = false;
let eventsTimeoutTimer = null;
let toastTimer = null;
let lastShotBlob = null;
let lastShotFilename = "";
let snipActive = false;
let snipStartClient = null;

function isCoarseTouchDevice() {
  return Boolean(window.matchMedia && window.matchMedia("(pointer: coarse)").matches);
}

function applyMobileTypingZoom(active) {
  if (!remoteVideo || !isCoarseTouchDevice()) return;
  if (active) {
    const ox = Math.round(Math.min(1, Math.max(0, lastTouchClickPt.x)) * 100);
    const oy = Math.round(Math.min(1, Math.max(0, lastTouchClickPt.y)) * 100);
    remoteVideo.style.transition = "transform 0.28s cubic-bezier(0.22, 1, 0.36, 1)";
    remoteVideo.style.transformOrigin = `${ox}% ${oy}%`;
    remoteVideo.style.transform = "scale(2.2)";
    mobileAutoZoomed = true;
  } else if (mobileAutoZoomed) {
    remoteVideo.style.transition = "transform 0.30s cubic-bezier(0.22, 1, 0.36, 1)";
    remoteVideo.style.transform = "";
    mobileAutoZoomed = false;
  }
}

let memoryViewerId = "";

function getOrCreateViewerId() {
  const key = "verodesk_viewer_id_v1";
  const valid = (v) => Boolean(v && /^vw_[a-zA-Z0-9_-]{12,48}$/.test(v));
  try {
    const existing = localStorage.getItem(key);
    if (valid(existing)) {
      memoryViewerId = existing;
      return existing;
    }
  } catch {
    // localStorage non disponibile (es. navigazione privata)
  }
  try {
    const sessExisting = sessionStorage.getItem(key);
    if (valid(sessExisting)) {
      memoryViewerId = sessExisting;
      return sessExisting;
    }
  } catch {
    // ignore
  }
  if (valid(memoryViewerId)) return memoryViewerId;
  const bytes = new Uint8Array(12);
  crypto.getRandomValues(bytes);
  const id = "vw_" + Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  memoryViewerId = id;
  try {
    localStorage.setItem(key, id);
  } catch {
    try {
      sessionStorage.setItem(key, id);
    } catch {
      // keep in memoryViewerId
    }
  }
  return id;
}

function inferLocalViewerLabel() {
  const ua = navigator.userAgent || "";
  if (/iPhone|iPad/i.test(ua)) return "iPhone / iPad";
  if (/Android/i.test(ua)) return "Android";
  if (/Macintosh|Mac OS X/i.test(ua)) return "Browser su Mac";
  if (/Windows/i.test(ua)) return "Browser su Windows";
  return "Operatore remoto";
}
let macMetaHeld = false;
let macMetaUsedForShortcut = false;

const CROSS_OS_SHORTCUT_KEYS = new Set([
  "KeyC", "KeyX", "KeyA", "KeyZ", "KeyY", "KeyF", "KeyS", "KeyP", "KeyR", "KeyT", "KeyW", "KeyL",
]);

function inferRemoteOS(rawOs, encoder, hostName) {
  const s = `${rawOs || ""} ${encoder || ""} ${hostName || ""}`.toLowerCase();
  if (s.includes("darwin") || s.includes("mac") || s.includes("videotoolbox")) return "darwin";
  if (s.includes("windows") || s.includes("amf") || s.includes("nvenc") || s.includes("qsv")) return "windows";
  if (s.includes("linux")) return "linux";
  return "";
}

function flashClipboardButton(label, keepActive = false) {
  if (!btnClipboard) return;
  if (clipFlashTimer) {
    clearTimeout(clipFlashTimer);
    clipFlashTimer = null;
  }
  btnClipboard.textContent = label;
  btnClipboard.classList.toggle("has-clip", keepActive);
  if (!keepActive) {
    clipFlashTimer = setTimeout(() => {
      if (pendingRemoteClipNeedsGesture) {
        btnClipboard.textContent = "Copia da PC";
        btnClipboard.classList.add("has-clip");
      } else {
        btnClipboard.textContent = "Appunti";
        btnClipboard.classList.remove("has-clip");
      }
    }, 1800);
  }
}

async function flushRemoteClipboardToLocal(showFlash = true) {
  if (!pendingRemoteClip) return false;
  try {
    await navigator.clipboard.writeText(pendingRemoteClip);
    pendingRemoteClipNeedsGesture = false;
    if (showFlash) flashClipboardButton("Appunti ✓", false);
    return true;
  } catch {
    pendingRemoteClipNeedsGesture = true;
    flashClipboardButton("Copia da PC", true);
    return false;
  }
}

let lastLocalClipSent = "";
let lastInPageClipText = "";
let lastInPageClipTs = 0;
let pasteTrapFallbackTimer = null;
const isSafariBrowser = /^((?!chrome|android|crios|fxios|edg).)*safari/i.test(navigator.userAgent || "");

function getFreshInPageClip() {
  if (!lastInPageClipText) return "";
  if (Date.now() - lastInPageClipTs > 10 * 60 * 1000) return "";
  return lastInPageClipText;
}

function rememberInPageClipboard(text) {
  if (!text) return;
  lastInPageClipText = text;
  lastInPageClipTs = Date.now();
  if (!viewSession.classList.contains("hidden") && !viewOnlySession && dc && dc.readyState === "open") {
    lastLocalClipSent = text;
    sendControl({ type: "clipboard_set", text });
  }
}

async function canReadClipboardSilently() {
  if (isSafariBrowser) return false;
  if (!navigator.clipboard || typeof navigator.clipboard.readText !== "function") return false;
  if (!navigator.permissions || typeof navigator.permissions.query !== "function") return false;
  try {
    const status = await navigator.permissions.query({ name: "clipboard-read" });
    return status?.state === "granted";
  } catch {
    return false;
  }
}

async function syncLocalClipboardToRemote(force = false) {
  if (viewSession.classList.contains("hidden") || viewOnlySession || !dc || dc.readyState !== "open") return false;
  if (!force && !(await canReadClipboardSilently())) return false;
  if (!navigator.clipboard || typeof navigator.clipboard.readText !== "function") return false;
  try {
    const text = await navigator.clipboard.readText();
    if (!text) return false;
    if (!force && (text === lastLocalClipSent || text === pendingRemoteClip)) return false;
    lastLocalClipSent = text;
    sendControl({ type: "clipboard_set", text });
    return true;
  } catch {
    return false;
  }
}

function sendRemotePasteCombo(text) {
  if (text) {
    lastLocalClipSent = text;
    sendControl({ type: "clipboard_set", text });
  }
  const pasteMod = remoteOS === "darwin" ? "MetaLeft" : "ControlLeft";
  setTimeout(() => {
    sendControl({ type: "key_down", code: pasteMod });
    sendControl({ type: "key_down", code: "KeyV" });
    sendControl({ type: "key_up", code: "KeyV" });
    sendControl({ type: "key_up", code: pasteMod });
  }, text ? 90 : 0);
}

function focusRemoteCanvas() {
  if (viewSession.classList.contains("hidden")) return;
  if (pasteTrap && !viewOnlySession && !isCoarseTouchDevice()) {
    pasteTrap.value = "";
    pasteTrap.focus({ preventScroll: true });
  } else {
    stage.focus({ preventScroll: true });
  }
}

function armPasteTrapForNativePaste() {
  if (!pasteTrap) return;
  if (pasteTrapFallbackTimer) {
    clearTimeout(pasteTrapFallbackTimer);
    pasteTrapFallbackTimer = null;
  }
  pasteTrap.value = "";
  if (document.activeElement !== pasteTrap) {
    pasteTrap.focus({ preventScroll: true });
  }
  pasteTrapFallbackTimer = setTimeout(() => {
    pasteTrapFallbackTimer = null;
    focusRemoteCanvas();
    const fallbackText = getFreshInPageClip();
    sendRemotePasteCombo(fallbackText);
    if (fallbackText) {
      flashClipboardButton("Incollato ✓", false);
      showSessionToast("Incollato sul PC remoto ✓", "ok");
    }
  }, 150);
}

function setIgnitionStatus(text) {
  if (videoOverlayText && text) videoOverlayText.textContent = text;
  videoOverlay.classList.remove("hidden", "is-fading");
}

function clearStallTimer() {
  if (stallTimer) {
    clearTimeout(stallTimer);
    stallTimer = null;
  }
  if (autoKickTimer) {
    clearTimeout(autoKickTimer);
    autoKickTimer = null;
  }
  if (autoFallbackTimer) {
    clearTimeout(autoFallbackTimer);
    autoFallbackTimer = null;
  }
}

let versioneHost = "";
function armStallTimer(label, cambioVoluto = false) {
  clearStallTimer();
  if (overlayRetryRow) overlayRetryRow.classList.add("hidden");

  // Auto-recovery 1 (t+3.5s): riavvia l'encoder sull'host automaticamente (funziona anche su host gia installati)
  // Gli host recenti cambiano da soli metodo di cattura: riavviarli mentre non arriva ancora nulla
  // li farebbe ripartire dal primo metodo, senza mai provare quelli di riserva. Lo stesso dopo un
  // cambio di qualità: un secondo riavvio a 3,5 s apriva due catture insieme sul PC.
  const hostSiRiprendeDaSolo = () => remoteHostHasNewProtocol && (cambioVoluto || lastPacketsReceived === 0);
  autoKickTimer = setTimeout(() => {
    if (!waitingForVideoFrame || viewOnlySession || hostSiRiprendeDaSolo()) return;
    if (dc && dc.readyState === "open") {
      setIgnitionStatus("Riavvio flusso video sull'host…");
      sendControl({ type: "quality", preset: qualitySelect?.value || "balanced" });
    }
  }, 3500);

  // Auto-recovery 2 (t+7s): prova profilo leggero 30 fps / 3M per sbloccare GPU/encoder
  autoFallbackTimer = setTimeout(() => {
    if (!waitingForVideoFrame || viewOnlySession || hostSiRiprendeDaSolo()) return;
    if (dc && dc.readyState === "open") {
      setIgnitionStatus("Passaggio a profilo leggero 30 fps…");
      sendControl({ type: "quality", preset: "light" });
    }
  }, 7000);

  // Diagnosi onesta + pulsanti: 11 s, oppure 22 s se l'host sta provando i metodi di riserva
  stallTimer = setTimeout(() => {
    if (!waitingForVideoFrame) return;
    segnalaErrore("errore", "video-assente", lastCaptureDetail, {
      pacchetti: lastPacketsReceived,
      fotogrammi: lastDecodedFrames,
      stato: pc?.connectionState || "",
      stato_ice: pc?.iceConnectionState || "",
      os_remoto: remoteOS || "",
      versione_remota: versioneHost,
    });
    if (label) {
      setIgnitionStatus(label);
    } else if (lastCaptureDetail) {
      setIgnitionStatus(`Errore cattura sull'host: ${lastCaptureDetail}`);
    } else if (lastPacketsReceived === 0 && viewOnlySession) {
      setIgnitionStatus(
        "Condivisione browser connessa, ma 0 pacchetti video ricevuti. Verifica che la finestra/schermo condiviso sia attivo e premi Riprova."
      );
    } else if (lastPacketsReceived === 0 && !remoteHostHasNewProtocol) {
      setIgnitionStatus(
        "Il PC remoto usa un vecchio VeroDesk Host (0 pacchetti video). Aggiornalo in PowerShell con: irm https://desk.verotek.io/update-win.ps1 | iex"
      );
    } else if (lastPacketsReceived === 0) {
      setIgnitionStatus(
        "Host online, ma 0 pacchetti video ricevuti. Verifica che lo schermo remoto non sia bloccato o spento."
      );
    } else {
      setIgnitionStatus("Flusso ricevuto, in attesa di keyframe H.264 dall'host. Premi Riprova.");
    }
    if (overlayRetryRow) overlayRetryRow.classList.remove("hidden");
  }, remoteHostHasNewProtocol && !viewOnlySession ? 22000 : 11000);
}

function revealRemoteVideo() {
  if (!waitingForVideoFrame) return;
  waitingForVideoFrame = false;
  clearStallTimer();
  if (overlayRetryRow) overlayRetryRow.classList.add("hidden");
  videoOverlay.classList.add("is-fading");
  setTimeout(() => {
    if (!waitingForVideoFrame) {
      videoOverlay.classList.add("hidden");
      videoOverlay.classList.remove("is-fading");
    }
  }, 200);
  focusRemoteCanvas();
}

function beginWaitingForFrame(statusText, cambioVoluto = false) {
  waitingForVideoFrame = true;
  baselineDecodedFrames = lastDecodedFrames;
  setIgnitionStatus(statusText || "Connessione sicura in corso…");
  armStallTimer(undefined, cambioVoluto);
  if (typeof remoteVideo.requestVideoFrameCallback === "function") {
    remoteVideo.requestVideoFrameCallback(() => {
      if (remoteVideo.videoWidth > 0) revealRemoteVideo();
    });
  }
}

// Registro errori tecnici (log.verotek.io): identificativo valido solo per questa pagina, nessun ID, PIN o contenuto.
const diagSessione = crypto.randomUUID();
let diagInviati = 0;
function segnalaErrore(livello, codice, messaggio = "", dettagli = {}) {
  if (!/^https:$/.test(location.protocol) || diagInviati >= 40) return;
  diagInviati += 1;
  try {
    fetch("https://log.verotek.io/v1/eventi", {
      method: "POST",
      keepalive: true,
      credentials: "omit",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        app: "verodesk-web",
        versione: "20261219b",
        piattaforma: `${/Firefox/.test(navigator.userAgent) ? "Firefox" : /Edg\//.test(navigator.userAgent) ? "Edge" : /Chrome/.test(navigator.userAgent) ? "Chrome" : "Safari"}`,
        sessione: diagSessione,
        eventi: [{ id: crypto.randomUUID(), ts: Date.now(), livello, codice, messaggio: String(messaggio).slice(0, 300), dettagli }],
      }),
    }).catch(() => {});
  } catch {
    // la diagnostica non deve mai disturbare la sessione
  }
}
window.addEventListener("error", (e) => {
  if (e.message) segnalaErrore("errore", "errore-pagina", e.message, { file: String(e.filename || "").split("/").pop().split("?")[0], riga: e.lineno || 0, colonna: e.colno || 0 });
});
window.addEventListener("unhandledrejection", (e) => segnalaErrore("errore", "promessa-rifiutata", e.reason?.message || e.reason || ""));

function trackVero(event, meta = {}) {
  try {
    if (typeof window.veroTrack === "function") {
      window.veroTrack(event, meta);
    }
  } catch {
    // ignore telemetry errors
  }
}

function defaultSignalingUrl() {
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  return `${proto}//${location.host}/ws`;
}

function normalizeCode(raw) {
  const digits = String(raw || "").replace(/\D/g, "");
  return digits.length === 9 ? digits : null;
}

function formatCode(digits) {
  const clean = String(digits || "").replace(/\D/g, "").slice(0, 9);
  if (clean.length <= 3) return clean;
  if (clean.length <= 6) return `${clean.slice(0, 3)}-${clean.slice(3)}`;
  return `${clean.slice(0, 3)}-${clean.slice(3, 6)}-${clean.slice(6)}`;
}

function setStatus(text, kind = "") {
  statusBox.textContent = text;
  statusBox.className = `status-box ${kind}`.trim();
}

function showView(name) {
  viewHome.classList.toggle("hidden", name !== "home");
  viewSession.classList.toggle("hidden", name !== "session");
  viewSummary.classList.toggle("hidden", name !== "summary");
  if (cinemaAd) {
    if (name === "home") cinemaAd.resume();
    else cinemaAd.pause();
  }
}

function sendControl(payload) {
  if (dc && dc.readyState === "open") {
    dc.send(JSON.stringify(payload));
  }
}

function sendMouseFast(payload) {
  if (dcMouse && dcMouse.readyState === "open") {
    dcMouse.send(JSON.stringify(payload));
  } else {
    sendControl(payload);
  }
}

// Calcola coordinate (0..1, 0..1) esatte rispetto all'area effettiva del video (object-fit: contain).
function mapPointerToVideo(ev) {
  const rect = remoteVideo.getBoundingClientRect();
  const vw = remoteVideo.videoWidth || rect.width;
  const vh = remoteVideo.videoHeight || rect.height;
  if (!rect.width || !rect.height || !vw || !vh) return null;

  const videoAspect = vw / vh;
  const boxAspect = rect.width / rect.height;
  let renderW = rect.width;
  let renderH = rect.height;
  let offsetX = 0;
  let offsetY = 0;

  if (videoAspect > boxAspect) {
    renderH = rect.width / videoAspect;
    offsetY = (rect.height - renderH) / 2;
  } else {
    renderW = rect.height * videoAspect;
    offsetX = (rect.width - renderW) / 2;
  }

  const x = (ev.clientX - rect.left - offsetX) / renderW;
  const y = (ev.clientY - rect.top - offsetY) / renderH;
  if (x < 0 || x > 1 || y < 0 || y > 1) return null;
  return { x, y };
}

function formatDuration(ms) {
  const totalSec = Math.max(0, Math.floor(ms / 1000));
  const m = String(Math.floor(totalSec / 60)).padStart(2, "0");
  const s = String(totalSec % 60).padStart(2, "0");
  return `${m}:${s}`;
}

function formatUptime(sec) {
  const s = Math.max(0, Math.floor(sec || 0));
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}g ${h}h ${m}m`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m`;
}

function statusLabel(st) {
  if (st === "critical") return "Critico";
  if (st === "warn") return "Attenzione";
  return "Ottimo";
}

function metricLevel(pct) {
  if (pct >= 92) return "critical";
  if (pct >= 80) return "warn";
  return "ok";
}

function renderHealth(h) {
  lastHealthSnapshot = h;
  const st = h.status || "ok";
  hudHealthDot.className = `health-dot ${st}`;
  hudCpuMini.textContent = `${Math.round(h.cpuPercent || 0)}%`;

  hHostTitle.textContent = h.hostName || "PC Remoto";
  hOverallBadge.textContent = statusLabel(st);
  hOverallBadge.className = `health-badge ${st}`;

  const cpuPct = Math.min(100, Math.max(0, Number(h.cpuPercent || 0)));
  hCpuPct.textContent = `${cpuPct.toFixed(1)}%`;
  hCpuBar.style.width = `${cpuPct}%`;
  hCpuBar.className = `meter-fill ${metricLevel(cpuPct)}`;
  hCpuSub.textContent = `${h.cpuModel || "CPU"} · ${h.cpuCores || "--"} thread`;

  const ramPct = Math.min(100, Math.max(0, Number(h.ramPercent || 0)));
  if (h.ramTotalGB > 0 && h.ramUsedGB > 0) {
    hRamText.textContent = `${h.ramUsedGB.toFixed(1)} / ${h.ramTotalGB.toFixed(1)} GB`;
    hRamSub.textContent = `${ramPct.toFixed(1)}% in uso`;
  } else if (h.ramTotalGB > 0) {
    hRamText.textContent = `${h.ramTotalGB.toFixed(1)} GB totali`;
    hRamSub.textContent = "Utilizzo dettagliato non esposto";
  } else {
    hRamText.textContent = "n/d";
    hRamSub.textContent = "";
  }
  hRamBar.style.width = `${ramPct}%`;
  hRamBar.className = `meter-fill ${metricLevel(ramPct)}`;

  const disks = Array.isArray(h.disks) ? h.disks : [];
  hDiskCount.textContent = `${disks.length} volumi`;
  hDiskList.innerHTML = "";
  disks.forEach((d) => {
    const row = document.createElement("div");
    const top = document.createElement("div");
    top.className = "disk-row-top";
    const left = document.createElement("strong");
    left.textContent = d.mount;
    const right = document.createElement("span");
    right.className = "mono";
    right.textContent = `${Number(d.freeGB).toFixed(1)} GB liberi / ${Number(d.totalGB).toFixed(0)} GB`;
    top.append(left, right);

    const meter = document.createElement("div");
    meter.className = "meter";
    const fill = document.createElement("div");
    fill.className = `meter-fill ${d.status || "ok"}`;
    fill.style.width = `${Math.min(100, Math.max(0, Number(d.usedPercent || 0)))}%`;
    meter.appendChild(fill);

    row.append(top, meter);
    hDiskList.appendChild(row);
  });

  hGpu.textContent = h.gpuName || "--";
  hOs.textContent = h.os || "--";
  if (hHostVersion) {
    const v = String(h.version || "").trim();
    hHostVersion.textContent = v ? `v${v}` : "v0.3.x";
    if (isVersionOlder(v, LATEST_HOST_VERSION)) {
      const upd = document.createElement("button");
      upd.type = "button";
      upd.className = "host-ver-outdated";
      upd.textContent = `Aggiorna → v${LATEST_HOST_VERSION}`;
      upd.title = "Copia comando aggiornamento rapido o apri note";
      upd.addEventListener("click", async () => {
        if (remoteOS === "windows" || String(h.os || "").toLowerCase().includes("windows")) {
          const cmd = "irm https://desk.verotek.io/update-win.ps1 | iex";
          rememberInPageClipboard(cmd);
          await copyPlainText(cmd);
          showSessionToast("Comando aggiornamento Windows copiato e inviato al PC ✓", "ok");
        } else {
          changelogModal?.classList.remove("hidden");
        }
      });
      hHostVersion.appendChild(upd);
    }
  }
  hUptime.textContent = formatUptime(h.uptimeSec);
  hIps.textContent = Array.isArray(h.lanIPs) && h.lanIPs.length ? h.lanIPs.join(", ") : "--";
  renderHealthWol(h.wol || null);
}

function renderHealthWol(wol) {
  lastWolInfo = wol;
  if (!hWolBadge || !hWolSummary || !hWolList) return;
  hWolList.innerHTML = "";
  if (!wol) {
    hWolBadge.textContent = "Aggiorna Host";
    hWolBadge.className = "health-badge warn";
    hWolSummary.textContent = "Aggiorna VeroDesk Host sul PC per il check automatico di scheda di rete, MAC e Avvio Rapido.";
    return;
  }

  const ready = Boolean(wol.ready);
  hWolBadge.textContent = ready ? "OS Pronto" : "Da sistemare";
  hWolBadge.className = `health-badge ${ready ? "ok" : "warn"}`;

  const board = [wol.boardVendor, wol.boardModel].filter(Boolean).join(" ").trim();
  hWolSummary.textContent = ready
    ? `Windows/rete pronti (${wol.mac || "MAC n/d"}). Verifica solo che il BIOS (${board || "scheda madre"}) abbia Wake on LAN attivo.`
    : `Trovati ${(wol.issues || []).length || 1} punti da sistemare prima di usare Wake-on-LAN.`;

  const checks = [
    {
      ok: Boolean(wol.isEthernet && wol.mac),
      label: wol.isEthernet
        ? `Cavo Ethernet OK · MAC ${wol.mac || "--"}`
        : `Collegato in Wi-Fi (${wol.mac || "MAC n/d"}): per WoL usa cavo Ethernet`,
    },
    {
      ok: wol.nicWolEnabled !== false,
      label:
        wol.nicWolEnabled === true
          ? "Scheda di rete: Wake on Magic Packet ATTIVO"
          : wol.nicWolEnabled === false
            ? "Scheda di rete: Wake on Magic Packet DISATTIVATO"
            : "Scheda di rete: stato Magic Packet da verificare",
    },
  ];
  if (typeof wol.ulpDisabled === "boolean") {
    checks.push({
      ok: wol.ulpDisabled,
      label: wol.ulpDisabled
        ? "Scheda Ethernet: Ultra Low Power (ULP) disattivato (OK)"
        : "Scheda Ethernet: Ultra Low Power (ULP) ATTIVO (blocca WoL da spento!)",
    });
  }
  if (typeof wol.eeeDisabled === "boolean") {
    checks.push({
      ok: wol.eeeDisabled,
      label: wol.eeeDisabled
        ? "Scheda Ethernet: risparmio energetico EEE disattivato (OK)"
        : "Scheda Ethernet: Energy-Efficient Ethernet (EEE) attivo (consigliato disattivarlo)",
    });
  }
  if (typeof wol.fastStartupDisabled === "boolean") {
    checks.push({
      ok: wol.fastStartupDisabled,
      label: wol.fastStartupDisabled
        ? "Avvio Rapido Windows: DISATTIVATO (OK)"
        : "Avvio Rapido Windows: ATTIVO (blocca WoL da spento!)",
    });
  }
  checks.push({
    ok: null,
    label: `BIOS (${board || "scheda madre"}): ${wol.biosHint || "verifica Wake on LAN = Abilitato ed ErP = Disabilitato"}`,
  });

  checks.forEach((item) => {
    const li = document.createElement("li");
    li.className = item.ok === true ? "is-ok" : item.ok === false ? "is-fail" : "is-info";
    li.textContent = `${item.ok === true ? "✓" : item.ok === false ? "✕" : "i"} ${item.label}`;
    hWolList.appendChild(li);
  });

  // Salva automaticamente MAC e stato WoL sul dispositivo nel profilo (una volta per sessione)
  if (isAccountLoggedIn && lastCode && wol.mac) {
    const syncKey = `${lastCode}:${wol.mac}:${wol.ready}:${wol.boardVendor || ""}:${(wol.issues || []).length}`;
    if (syncKey !== lastWolSyncedKey) {
      lastWolSyncedKey = syncKey;
      fetch("/api/devices/wol-meta", {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          code: lastCode,
          mac: wol.mac,
          wolStatus: {
            ready: Boolean(wol.ready),
            isEthernet: Boolean(wol.isEthernet),
            nicWolEnabled: wol.nicWolEnabled,
            ulpDisabled: wol.ulpDisabled,
            eeeDisabled: wol.eeeDisabled,
            fastStartupDisabled: wol.fastStartupDisabled,
            boardVendor: wol.boardVendor || "",
            boardModel: wol.boardModel || "",
            biosHint: wol.biosHint || "",
            issues: Array.isArray(wol.issues) ? wol.issues.slice(0, 4) : [],
          },
        }),
      }).catch(() => {});
    }
  }
}

function openWolGuideModal(contextWol, deviceName = "") {
  if (!wolGuideModal) return;
  const wol = contextWol || lastWolInfo;
  if (wolGuideContext) {
    if (wol) {
      wolGuideContext.classList.remove("hidden");
      const board = [wol.boardVendor, wol.boardModel].filter(Boolean).join(" ").trim();
      const issues = Array.isArray(wol.issues) ? wol.issues : [];
      const head = deviceName ? `Stato rilevato su ${deviceName}` : "Stato rilevato dal PC";
      const lines = [];
      if (wol.mac) lines.push(`MAC rilevato: ${wol.mac}`);
      if (board) lines.push(`Scheda madre: ${board}`);
      if (issues.length) {
        lines.push(`Da correggere: ${issues.join(" · ")}`);
      } else {
        lines.push("Lato Windows/rete sembra tutto OK: segui solo il Passo 3 (BIOS) se il PC non si accende da spento.");
      }
      if (wol.biosHint) lines.push(wol.biosHint);
      wolGuideContext.innerHTML = "";
      const strong = document.createElement("strong");
      strong.textContent = head;
      wolGuideContext.appendChild(strong);
      lines.forEach((line) => {
        const p = document.createElement("p");
        p.textContent = line;
        wolGuideContext.appendChild(p);
      });
    } else {
      wolGuideContext.classList.add("hidden");
    }
  }

  // Evidenzia nella tabella BIOS la riga della scheda madre rilevata
  const vendorLow = String(wol?.boardVendor || "").toLowerCase();
  wolGuideModal.querySelectorAll("tr[data-vendor]").forEach((tr) => {
    const key = tr.getAttribute("data-vendor") || "";
    const match = Boolean(vendorLow && key && (vendorLow.includes(key) || (key === "msi" && vendorLow.includes("micro-star")) || (key === "hp" && vendorLow.includes("hewlett"))));
    tr.classList.toggle("is-highlighted", match);
  });

  wolGuideModal.classList.remove("hidden");
}

function closeWolGuideModal() {
  wolGuideModal?.classList.add("hidden");
}

function teardown(showSummaryScreen = false, reason = "") {
  healthDrawer.classList.add("hidden");
  if (monitorSelect) {
    monitorSelect.innerHTML = "";
    monitorSelect.classList.add("hidden");
  }
  exitSnipMode();
  lastHealthSnapshot = null;
  lastEventsReport = null;
  eventsRequestedInSession = false;
  if (eventsTimeoutTimer) {
    clearTimeout(eventsTimeoutTimer);
    eventsTimeoutTimer = null;
  }
  if (hActionStatus) {
    hActionStatus.classList.add("hidden");
    hActionStatus.textContent = "";
  }
  waitingForVideoFrame = false;
  viewOnlySession = false;
  remoteOS = "";
  pendingRemoteClip = "";
  pendingRemoteClipNeedsGesture = false;
  lastLocalClipSent = "";
  macMetaHeld = false;
  macMetaUsedForShortcut = false;
  if (btnClipboard) {
    btnClipboard.textContent = "Appunti";
    btnClipboard.classList.remove("has-clip");
  }
  privacyScreenActive = false;
  if (btnPrivacyScreen) {
    btnPrivacyScreen.textContent = "Schermo privacy";
    btnPrivacyScreen.classList.remove("privacy-on");
  }
  lastDecodedFrames = 0;
  baselineDecodedFrames = 0;
  lastPacketsReceived = 0;
  remoteHostHasNewProtocol = false;
  lastCaptureDetail = "";
  clearStallTimer();
  if (overlayRetryRow) overlayRetryRow.classList.add("hidden");
  if (statsTimer) {
    clearInterval(statsTimer);
    statsTimer = null;
  }
  if (ws) {
    try {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: "bye" }));
      }
      ws.close();
    } catch {
      // ignore
    }
    ws = null;
  }
  if (dcMouse) {
    try { dcMouse.close(); } catch { /* ignore */ }
    dcMouse = null;
  }
  if (dc) {
    try { dc.close(); } catch { /* ignore */ }
    dc = null;
  }
  if (pc) {
    try { pc.close(); } catch { /* ignore */ }
    pc = null;
  }
  hasRemoteDescription = false;
  pendingRemoteIce = [];
  remoteVideo.srcObject = null;
  applyMobileTypingZoom(false);
  connectBtn.disabled = false;

  if (showSummaryScreen) {
    const durSec = sessionStart ? Math.max(0, Math.floor((Date.now() - sessionStart) / 1000)) : 0;
    sumCode.textContent = formatCode(lastCode);
    sumDuration.textContent = sessionStart ? formatDuration(Date.now() - sessionStart) : "00:00";
    if (rttSamples.length) {
      const avg = Math.round(rttSamples.reduce((a, b) => a + b, 0) / rttSamples.length);
      sumRtt.textContent = `${avg} ms`;
    } else {
      sumRtt.textContent = "-- ms";
    }
    showView("summary");
    trackVero("session_end", { durationSec: durSec });
    trackVero("sponsor_impression", { campaign: "vc7-core", slot: "summary" });
  } else {
    showView("home");
    if (reason) setStatus(reason, "error");
  }
}

const DEFAULT_ICE_SERVERS = [
  { urls: ["stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"] },
];

async function resolveIceServers() {
  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 2000);
    const res = await fetch("/api/ice-servers", { cache: "no-store", signal: controller.signal });
    clearTimeout(timer);
    if (res.ok) {
      const data = await res.json();
      if (Array.isArray(data?.iceServers) && data.iceServers.length > 0) {
        return data.iceServers;
      }
    }
  } catch {
    // Fallback immediato STUN pubblico (anche in modalita' LAN locale)
  }
  return DEFAULT_ICE_SERVERS;
}

async function startPeerConnection() {
  hasRemoteDescription = false;
  pendingRemoteIce = [];
  const iceServers = await resolveIceServers();
  pc = new RTCPeerConnection({ iceServers });

  pc.addTransceiver("video", { direction: "recvonly" });

  dc = pc.createDataChannel("control", { ordered: true });
  dcMouse = pc.createDataChannel("mouse", { ordered: false, maxRetransmits: 0 });
  dc.onopen = () => {
    if (waitingForVideoFrame) {
      setIgnitionStatus("Canale cifrato pronto · Avvio video…");
    }
    const pendingInPage = getFreshInPageClip();
    if (pendingInPage && !viewOnlySession) {
      lastLocalClipSent = pendingInPage;
      sendControl({ type: "clipboard_set", text: pendingInPage });
    }
    focusRemoteCanvas();
  };
  dc.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data);
      if (!msg) return;
      if (msg.type === "health") {
        if (!remoteOS && msg.os) {
          remoteOS = inferRemoteOS(msg.os, "", msg.hostName);
        }
        renderHealth(msg);
      } else if (msg.type === "clipboard_update" && typeof msg.text === "string" && msg.text.length > 0) {
        pendingRemoteClip = msg.text;
        flushRemoteClipboardToLocal(true);
      } else if (msg.type === "privacy_status") {
        privacyScreenActive = Boolean(msg.enabled);
        if (btnPrivacyScreen) {
          btnPrivacyScreen.classList.toggle("privacy-on", privacyScreenActive);
          if (msg.supported === false && !privacyScreenActive) {
            btnPrivacyScreen.textContent = "Privacy n/d";
            setTimeout(() => {
              if (btnPrivacyScreen && !privacyScreenActive) btnPrivacyScreen.textContent = "Schermo privacy";
            }, 2200);
          } else {
            btnPrivacyScreen.textContent = privacyScreenActive ? "Privacy ON" : "Schermo privacy";
          }
        }
      } else if (msg.type === "monitors" && Array.isArray(msg.monitors)) {
        renderMonitorList(msg.monitors, Number(msg.active) || 0);
      } else if (msg.type === "cursor_state" && typeof msg.textInput === "boolean") {
        applyMobileTypingZoom(msg.textInput);
      } else if (msg.type === "events_list") {
        renderEventsReport(msg);
      } else if (msg.type === "action_result") {
        handleActionResult(msg);
      } else if (msg.type === "input_blocked") {
        showSessionToast(
          msg.reason === "finestra-amministratore"
            ? "Windows blocca i clic: la finestra in primo piano è aperta come amministratore. Avvia VeroDesk come amministratore sul PC remoto."
            : msg.reason === "accessibilita-macos"
              ? "Il Mac blocca mouse e tastiera: attiva VeroDesk Host in Impostazioni, Privacy e sicurezza, Accessibilità."
              : "Il PC remoto ha rifiutato il clic. Sblocca lo schermo del PC e riprova.",
          "warn"
        );
      } else if (msg.type === "capture_status") {
        if (msg.state === "streaming") {
          lastCaptureDetail = "";
        } else if (msg.detail) {
          lastCaptureDetail = `${msg.encoder || ""}/${msg.input || ""}: ${msg.detail}`.replace(/^\/:\s*/, "");
          if (waitingForVideoFrame) {
            setIgnitionStatus(`Cambio modalità cattura (${msg.encoder || "auto"})…`);
          }
        }
      }
    } catch {
      // ignore
    }
  };

  pc.ontrack = (ev) => {
    if (ev.receiver) {
      if ("playoutDelayHint" in ev.receiver) {
        ev.receiver.playoutDelayHint = 0;
      }
      if ("jitterBufferTarget" in ev.receiver) {
        ev.receiver.jitterBufferTarget = 0;
      }
    }
    remoteVideo.muted = true;
    remoteVideo.playsInline = true;
    remoteVideo.autoplay = true;
    if (ev.streams && ev.streams[0]) {
      remoteVideo.srcObject = ev.streams[0];
    } else {
      const stream = new MediaStream([ev.track]);
      remoteVideo.srcObject = stream;
    }
    remoteVideo.play().catch(() => {});
    if (waitingForVideoFrame) {
      setIgnitionStatus("Avvio flusso video…");
      if (typeof remoteVideo.requestVideoFrameCallback === "function") {
        remoteVideo.requestVideoFrameCallback(() => {
          if (remoteVideo.videoWidth > 0) revealRemoteVideo();
        });
      }
    }
    sessionStart = Date.now();
    trackVero("session_start", { role: "viewer" });
    trackVero("sponsor_impression", { campaign: "vc7-core", slot: "session-bar" });
    rttSamples = [];
    rttMinSession = 0;
    rttRecent = [];
    lastAutoQualityAt = Date.now();
  };

  pc.onicecandidate = (ev) => {
    if (ev.candidate && ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: "ice", candidate: ev.candidate.toJSON() }));
    }
  };

  pc.onconnectionstatechange = () => {
    const st = pc?.connectionState;
    if (st === "connecting" && waitingForVideoFrame) {
      setIgnitionStatus("Connessione cifrata P2P…");
    } else if (st === "connected" && waitingForVideoFrame) {
      setIgnitionStatus("Canale sicuro stabilito · Avvio video…");
    } else if (st === "failed" || st === "disconnected" || st === "closed") {
      if (st !== "closed") segnalaErrore("errore", `p2p-${st}`, "", { stato_ice: pc?.iceConnectionState || "", versione_remota: versioneHost });
      teardown(sessionStart > 0, "Connessione P2P interrotta.");
    }
  };

  const offer = await pc.createOffer();
  await pc.setLocalDescription(offer);
  ws.send(JSON.stringify({ type: "offer", sdp: offer.sdp }));

  statsTimer = setInterval(async () => {
    if (!pc) return;
    try {
      const stats = await pc.getStats();
      stats.forEach((rep) => {
        if (rep.type === "inbound-rtp" && rep.kind === "video") {
          if (typeof rep.packetsReceived === "number") {
            lastPacketsReceived = rep.packetsReceived;
          }
          if (rep.frameWidth && rep.frameHeight) {
            hudRes.textContent = `${rep.frameWidth}×${rep.frameHeight}`;
          }
          if (typeof rep.framesPerSecond === "number") {
            hudFps.textContent = `${Math.round(rep.framesPerSecond)} fps`;
          }
          if (typeof rep.framesDecoded === "number") {
            lastDecodedFrames = rep.framesDecoded;
            if (waitingForVideoFrame && rep.framesDecoded > baselineDecodedFrames && remoteVideo.videoWidth > 0) {
              revealRemoteVideo();
            }
          }
        }
        if (rep.type === "candidate-pair" && rep.state === "succeeded" && typeof rep.currentRoundTripTime === "number") {
          const ms = Math.round(rep.currentRoundTripTime * 1000);
          hudRtt.textContent = `${ms} ms`;
          rttSamples.push(ms);
          adaptQualityToRtt(ms);
        }
      });
    } catch {
      // ignore
    }
  }, 500);
}

function connect(codeDigits, pin) {
  teardown(false);
  lastCode = codeDigits;
  lastPin = pin;
  sessionStart = 0;

  const baseWs = (signalingInput.value || "").trim() || defaultSignalingUrl();
  const wsUrl = `${baseWs}?code=${codeDigits}&role=viewer`;

  connectBtn.disabled = true;
  setStatus("Connessione al signaling in corso...");

  ws = new WebSocket(wsUrl);

  ws.onopen = () => {
    setStatus("In attesa dell'host...");
  };

  ws.onmessage = async (ev) => {
    let msg;
    try {
      msg = JSON.parse(ev.data);
    } catch {
      return;
    }

    switch (msg.type) {
      case "host_offline":
        teardown(false, "Nessun PC online con questo ID VeroDesk.");
        void refreshDevicesStatus({ force: true });
        break;
      case "peer_ready":
      case "peer_joined": {
        const displayViewer = currentUserName || inferLocalViewerLabel();
        ws.send(
          JSON.stringify({
            type: "auth",
            pin,
            viewerId: getOrCreateViewerId(),
            viewerName: displayViewer,
            requesterName: displayViewer,
            requesterAuthenticated: isAccountLoggedIn,
          })
        );
        break;
      }
      case "auth_pending":
        hudHostName.textContent = "In attesa consenso";
        hudCode.textContent = formatCode(codeDigits);
        waitingForVideoFrame = true;
        setIgnitionStatus(msg.reason || "In attesa che l'utente autorizzi la connessione…");
        clearStallTimer();
        if (overlayRetryRow) overlayRetryRow.classList.add("hidden");
        showView("session");
        break;
      case "auth_fail":
        teardown(false, msg.reason || "PIN non corretto.");
        break;
      case "auth_ok":
        viewOnlySession = msg.mode === "view_only";
        remoteHostHasNewProtocol = Boolean(msg.os);
        versioneHost = String(msg.version || "");
        lastCaptureDetail = "";
        remoteOS = inferRemoteOS(msg.os, msg.encoder, msg.hostName);
        updateQuickActionsForOS();
        hudHostName.textContent = viewOnlySession
          ? `${msg.hostName || "Schermo condiviso"} (Sola visione)`
          : msg.accessibilityMissing
            ? `${msg.hostName || "Mac"} · ⚠ Accessibilità macOS spenta`
            : msg.hostName || "Windows PC";
        hudCode.textContent = formatCode(codeDigits);
        if (msg.width && msg.height) {
          hudRes.textContent = `${msg.width}×${msg.height}`;
        }
        const shouldSaveDesktop = rememberCheck && rememberCheck.checked && !viewOnlySession;
        const shouldSaveClientAuthorized = viewOnlySession && msg.allowSave === true;
        if (shouldSaveDesktop || shouldSaveClientAuthorized) {
          saveQuickAccessDevice({
            code: codeDigits,
            name: msg.hostName || `${viewOnlySession ? "Cliente" : "PC"} ${formatCode(codeDigits)}`,
            pin,
            os: viewOnlySession ? "Assistenza" : "",
          });
          if (shouldSaveClientAuthorized) {
            hudHostName.textContent = `${msg.hostName || "Cliente"} · Salvato nel tuo account`;
          }
        }
        waitingForVideoFrame = true;
        baselineDecodedFrames = 0;
        lastDecodedFrames = 0;
        lastPacketsReceived = 0;
        setIgnitionStatus(`${msg.hostName || "PC Remoto"} · Connessione cifrata P2P…`);
        armStallTimer();
        showView("session");
        await startPeerConnection();
        break;
      case "answer":
        if (pc && msg.sdp) {
          await pc.setRemoteDescription({ type: "answer", sdp: msg.sdp });
          hasRemoteDescription = true;
          const queued = pendingRemoteIce;
          pendingRemoteIce = [];
          for (const cand of queued) {
            try {
              await pc.addIceCandidate(cand);
            } catch {
              // ignore
            }
          }
        }
        break;
      case "ice":
        if (pc && msg.candidate) {
          if (hasRemoteDescription) {
            try {
              await pc.addIceCandidate(msg.candidate);
            } catch {
              // ignore
            }
          } else {
            pendingRemoteIce.push(msg.candidate);
          }
        }
        break;
      case "peer_left":
      case "bye":
        teardown(sessionStart > 0, msg.reason || "L'host ha chiuso la sessione.");
        break;
    }
  };

  ws.onerror = () => {
    segnalaErrore("errore", "signaling-errore");
    teardown(false, "Impossibile raggiungere il server di signaling.");
  };
}

// Eventi UI
codeInput.addEventListener("input", () => {
  codeInput.value = formatCode(codeInput.value);
});

connectForm.addEventListener("submit", (e) => {
  e.preventDefault();
  const norm = normalizeCode(codeInput.value);
  if (!norm) {
    setStatus("Inserisci un codice VeroDesk valido a 9 cifre.", "error");
    return;
  }
  connect(norm, pinInput.value);
});

if (btnPrivacyScreen) {
  btnPrivacyScreen.addEventListener("click", () => {
    if (!dc || dc.readyState !== "open" || viewOnlySession) return;
    const next = !privacyScreenActive;
    sendControl({ type: "privacy_screen", enabled: next });
    btnPrivacyScreen.textContent = next ? "Attivazione…" : "Disattivazione…";
  });
}

btnDisconnect.addEventListener("click", () => teardown(true));
btnReconnect.addEventListener("click", () => {
  if (lastCode) connect(lastCode, lastPin);
});
btnBackHome.addEventListener("click", () => showView("home"));

btnFullscreen.addEventListener("click", () => {
  if (!document.fullscreenElement) {
    viewSession.requestFullscreen?.().catch(() => {});
  } else {
    document.exitFullscreen?.().catch(() => {});
  }
});

btnClipboard.addEventListener("click", async () => {
  if (pendingRemoteClipNeedsGesture && pendingRemoteClip) {
    const ok = await flushRemoteClipboardToLocal(true);
    if (ok) {
      focusRemoteCanvas();
      return;
    }
  }
  if (!isSafariBrowser && navigator.clipboard && typeof navigator.clipboard.readText === "function") {
    try {
      const text = await navigator.clipboard.readText();
      if (text) {
        sendControl({ type: "clipboard_set", text });
        flashClipboardButton("Inviato ✓", false);
        showSessionToast("Appunti inviati al PC remoto ✓", "ok");
        focusRemoteCanvas();
        return;
      }
    } catch {
      // fallback manuale pulito
    }
  }
  const manual = prompt("Incolla qui (Cmd+V) il testo da inviare e incollare subito sul PC remoto:");
  if (manual) {
    rememberInPageClipboard(manual);
    sendRemotePasteCombo(manual);
    flashClipboardButton("Incollato ✓", false);
    showSessionToast("Testo incollato sul PC remoto ✓", "ok");
  }
  focusRemoteCanvas();
});

function showSessionToast(message, variant = "ok", actionLabel = "", actionFn = null) {
  if (!sessionToast || !sessionToastText) return;
  if (toastTimer) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }
  sessionToastText.textContent = message;
  sessionToast.classList.remove("hidden", "is-ok", "is-warn");
  sessionToast.classList.add(variant === "warn" ? "is-warn" : "is-ok");
  if (sessionToastAction) {
    if (actionLabel && typeof actionFn === "function") {
      sessionToastAction.textContent = actionLabel;
      sessionToastAction.classList.remove("hidden");
      sessionToastAction.onclick = () => {
        actionFn();
        sessionToast.classList.add("hidden");
      };
    } else {
      sessionToastAction.classList.add("hidden");
      sessionToastAction.onclick = null;
    }
  }
  toastTimer = setTimeout(() => {
    sessionToast.classList.add("hidden");
  }, actionLabel ? 5200 : 2800);
}

function triggerBlobDownload(blob, filename) {
  if (!blob) return;
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename || "verodesk-screenshot.png";
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 4000);
}

async function copyPlainText(text) {
  if (!text) return false;
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    try {
      const ta = document.createElement("textarea");
      ta.value = text;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.left = "-9999px";
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand("copy");
      ta.remove();
      return ok;
    } catch {
      return false;
    }
  }
}

function getRenderedVideoBox() {
  const rect = remoteVideo.getBoundingClientRect();
  const vw = remoteVideo.videoWidth;
  const vh = remoteVideo.videoHeight;
  if (!rect.width || !rect.height || !vw || !vh) return null;
  const videoAspect = vw / vh;
  const elemAspect = rect.width / rect.height;
  let renderW = rect.width;
  let renderH = rect.height;
  let offsetX = 0;
  let offsetY = 0;
  if (elemAspect > videoAspect) {
    renderW = rect.height * videoAspect;
    offsetX = (rect.width - renderW) / 2;
  } else {
    renderH = rect.width / videoAspect;
    offsetY = (rect.height - renderH) / 2;
  }
  return { left: rect.left + offsetX, top: rect.top + offsetY, width: renderW, height: renderH, vw, vh };
}

function flashHudButton(btn, label) {
  if (!btn) return;
  const orig = btn.dataset.origLabel || btn.textContent;
  btn.dataset.origLabel = orig;
  btn.textContent = label;
  btn.classList.add("is-flash");
  setTimeout(() => {
    btn.textContent = btn.dataset.origLabel || orig;
    btn.classList.remove("is-flash");
  }, 1600);
}

function captureRemoteScreenshot(cropNorm = null) {
  if (viewSession.classList.contains("hidden")) return;
  const vw = remoteVideo?.videoWidth || 0;
  const vh = remoteVideo?.videoHeight || 0;
  if (!vw || !vh) {
    showSessionToast("Attendi il primo fotogramma video prima di fare uno screenshot.", "warn");
    return;
  }

  let sx = 0;
  let sy = 0;
  let sw = vw;
  let sh = vh;
  if (cropNorm) {
    sx = Math.max(0, Math.min(vw - 1, Math.round(cropNorm.x0 * vw)));
    sy = Math.max(0, Math.min(vh - 1, Math.round(cropNorm.y0 * vh)));
    sw = Math.max(8, Math.min(vw - sx, Math.round((cropNorm.x1 - cropNorm.x0) * vw)));
    sh = Math.max(8, Math.min(vh - sy, Math.round((cropNorm.y1 - cropNorm.y0) * vh)));
  }

  const canvas = document.createElement("canvas");
  canvas.width = sw;
  canvas.height = sh;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.drawImage(remoteVideo, sx, sy, sw, sh, 0, 0, sw, sh);

  // Effetto flash fotografico sul canvas remoto
  stage.classList.remove("is-screenshot-flash");
  void stage.offsetWidth;
  stage.classList.add("is-screenshot-flash");
  setTimeout(() => stage.classList.remove("is-screenshot-flash"), 300);

  const now = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  const stamp = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
  const hostSlug = String(hudHostName?.textContent || "pc").toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 24) || "pc";
  const filename = `verodesk-${hostSlug}-${stamp}.png`;

  const blobPromise = new Promise((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (blob) {
        lastShotBlob = blob;
        lastShotFilename = filename;
        resolve(blob);
      } else {
        reject(new Error("Impossibile codificare PNG"));
      }
    }, "image/png");
  });

  const isCrop = Boolean(cropNorm);
  const labelDims = `${sw}×${sh}`;

  // Passa direttamente la Promise a ClipboardItem nella gesture sincrona: funziona anche su Safari macOS/iOS!
  if (navigator.clipboard && typeof navigator.clipboard.write === "function" && typeof ClipboardItem === "function") {
    const item = new ClipboardItem({ "image/png": blobPromise });
    navigator.clipboard.write([item]).then(
      () => {
        flashHudButton(isCrop ? btnSnip : btnScreenshot, "Copiato ✓");
        showSessionToast(
          `${isCrop ? "Ritaglio" : "Screenshot"} copiato negli appunti (${labelDims})`,
          "ok",
          "Scarica PNG",
          () => triggerBlobDownload(lastShotBlob, lastShotFilename)
        );
      },
      async () => {
        try {
          const blob = await blobPromise;
          triggerBlobDownload(blob, filename);
          flashHudButton(isCrop ? btnSnip : btnScreenshot, "Salvato ✓");
          showSessionToast(`Appunti immagini bloccati dal browser · Salvato ${filename} (${labelDims})`, "warn");
        } catch {
          showSessionToast("Errore durante la cattura dello screenshot.", "warn");
        }
      }
    );
  } else {
    blobPromise.then(
      (blob) => {
        triggerBlobDownload(blob, filename);
        flashHudButton(isCrop ? btnSnip : btnScreenshot, "Salvato ✓");
        showSessionToast(`Screenshot salvato: ${filename} (${labelDims})`, "ok");
      },
      () => showSessionToast("Errore durante la cattura dello screenshot.", "warn")
    );
  }
}

function enterSnipMode() {
  if (!snipOverlay || viewSession.classList.contains("hidden")) return;
  if (!remoteVideo?.videoWidth) {
    showSessionToast("Attendi il video remoto prima di ritagliare.", "warn");
    return;
  }
  snipActive = true;
  snipStartClient = null;
  snipOverlay.classList.remove("hidden");
  snipRect?.classList.add("hidden");
  btnSnip?.classList.add("is-active");
}

function exitSnipMode() {
  snipActive = false;
  snipStartClient = null;
  snipOverlay?.classList.add("hidden");
  snipRect?.classList.add("hidden");
  btnSnip?.classList.remove("is-active");
}

function updateQuickActionsForOS() {
  if (hActionsCard) {
    hActionsCard.classList.toggle("hidden", viewOnlySession);
  }
  const isMacHost = remoteOS === "darwin";
  if (qaTaskMgr) qaTaskMgr.textContent = isMacHost ? "Monitoraggio Attività" : "Gestione Attività";
  if (qaRestartShell) qaRestartShell.textContent = isMacHost ? "Riavvia Finder" : "Riavvia Esplora";
}

function handleActionResult(msg) {
  const ok = Boolean(msg.ok);
  const text = msg.message || (ok ? "Azione eseguita." : "Azione non riuscita.");
  if (hActionStatus) {
    hActionStatus.textContent = text;
    hActionStatus.classList.remove("hidden", "is-err");
    if (!ok) hActionStatus.classList.add("is-err");
  }
  showSessionToast(text, ok ? "ok" : "warn");
}

function requestRemoteEvents(filter = currentEventsFilter) {
  currentEventsFilter = filter || "crash";
  eventsRequestedInSession = true;
  document.querySelectorAll(".ev-filter-btn").forEach((b) => {
    b.classList.toggle("is-active", b.dataset.evFilter === currentEventsFilter);
  });
  if (!dc || dc.readyState !== "open") {
    if (hEventsSummary) hEventsSummary.textContent = "Connessione P2P non attiva.";
    return;
  }
  if (hEventsBadge) {
    hEventsBadge.textContent = "Caricamento…";
    hEventsBadge.className = "health-badge";
  }
  if (hEventsSummary) {
    hEventsSummary.className = "events-summary";
    hEventsSummary.textContent = "Lettura del Registro Eventi dal PC remoto in corso…";
  }
  if (eventsTimeoutTimer) clearTimeout(eventsTimeoutTimer);
  eventsTimeoutTimer = setTimeout(() => {
    eventsTimeoutTimer = null;
    if (hEventsBadge && hEventsBadge.textContent === "Caricamento…") {
      hEventsBadge.textContent = "Aggiorna Host";
      hEventsBadge.className = "health-badge warn";
      if (hEventsSummary) {
        hEventsSummary.className = "events-summary is-warn";
        hEventsSummary.textContent = "Il PC remoto non ha risposto alla richiesta eventi: aggiorna VeroDesk Host per abilitare il Registro Eventi live.";
      }
    }
  }, 8500);

  const hours = currentEventsFilter === "crash" ? 72 : 24;
  sendControl({ type: "events_get", filter: currentEventsFilter, hours });
}

function renderEventsReport(rep) {
  if (eventsTimeoutTimer) {
    clearTimeout(eventsTimeoutTimer);
    eventsTimeoutTimer = null;
  }
  lastEventsReport = rep;
  const sev = rep.severity || "ok";
  if (hEventsBadge) {
    const labelMap = { ok: "Tutto OK", warn: "Attenzione", critical: "Critico" };
    hEventsBadge.textContent = `${labelMap[sev] || "OK"} · ${(rep.entries || []).length}`;
    hEventsBadge.className = `health-badge ${sev}`;
  }
  if (hEventsSummary) {
    hEventsSummary.className = `events-summary is-${sev}`;
    hEventsSummary.textContent = rep.summary || "Registro eventi aggiornato.";
  }
  if (!hEventsList) return;
  hEventsList.innerHTML = "";
  const entries = Array.isArray(rep.entries) ? rep.entries : [];
  if (!entries.length) {
    const empty = document.createElement("div");
    empty.className = "metric-sub";
    empty.textContent = `Nessun evento trovato nelle ultime ${rep.hours || 24}h per questo filtro.`;
    hEventsList.appendChild(empty);
    return;
  }

  const lvlLabels = { critical: "Critico", error: "Errore", warn: "Avviso", power: "Power", info: "Info" };
  entries.forEach((ev) => {
    const row = document.createElement("div");
    const lvl = ev.level || "info";
    row.className = `event-row lvl-${lvl}`;

    const top = document.createElement("div");
    top.className = "event-row-top";

    const tag = document.createElement("span");
    tag.className = `event-tag lvl-${lvl}`;
    tag.textContent = ev.id ? `${lvlLabels[lvl] || lvl} · ID ${ev.id}` : (lvlLabels[lvl] || lvl);
    top.appendChild(tag);

    const src = document.createElement("span");
    src.className = "event-src";
    src.textContent = ev.source || ev.logName || "Sistema";
    top.appendChild(src);

    if (ev.count && ev.count > 1) {
      const cnt = document.createElement("span");
      cnt.className = "event-count mono";
      cnt.textContent = `×${ev.count}`;
      top.appendChild(cnt);
    }

    const tm = document.createElement("span");
    tm.className = "event-time mono";
    tm.textContent = ev.time || "";
    top.appendChild(tm);

    const msg = document.createElement("div");
    msg.className = "event-msg";
    msg.textContent = ev.message || "";

    row.append(top, msg);
    hEventsList.appendChild(row);
  });
}

function formatEventsPlainText(rep) {
  if (!rep) return "Nessun registro eventi ancora caricato.";
  const lines = [
    `=== REGISTRO EVENTI VERODESK (${rep.hostName || hudHostName?.textContent || "PC"} · ${rep.os || remoteOS || ""}) ===`,
    `Filtro: ${rep.filter} | Ultime ${rep.hours}h | Generato: ${rep.generatedAt || new Date().toLocaleString()}`,
    `Diagnosi: ${rep.summary || "--"}`,
    "",
  ];
  const entries = Array.isArray(rep.entries) ? rep.entries : [];
  if (!entries.length) {
    lines.push("Nessun evento rilevato in questa finestra.");
  } else {
    entries.forEach((e) => {
      const idPart = e.id ? ` [ID ${e.id}]` : "";
      const cntPart = e.count > 1 ? ` (×${e.count})` : "";
      lines.push(`[${e.time || "--"}] ${(e.level || "info").toUpperCase()}${idPart}${cntPart} ${e.source || "Sistema"}: ${e.message || ""}`);
    });
  }
  return lines.join("\n");
}

function formatFullDiagnosticReport() {
  const h = lastHealthSnapshot;
  const lines = [
    `=== DIAGNOSTICA COMPLETA VERODESK ===`,
    `Host: ${h?.hostName || hudHostName?.textContent || "--"} (ID ${hudCode?.textContent || "--"})`,
    `OS: ${h?.os || remoteOS || "--"} | GPU: ${h?.gpuName || "--"} | Uptime: ${h ? formatUptime(h.uptimeSec) : "--"}`,
  ];
  if (h) {
    lines.push(`CPU: ${Number(h.cpuPercent || 0).toFixed(1)}% (${h.cpuModel || "--"}, ${h.cpuCores || "--"} thread)`);
    lines.push(`RAM: ${Number(h.ramUsedGB || 0).toFixed(1)} / ${Number(h.ramTotalGB || 0).toFixed(1)} GB (${Number(h.ramPercent || 0).toFixed(0)}%)`);
    if (Array.isArray(h.lanIPs) && h.lanIPs.length) lines.push(`IP LAN: ${h.lanIPs.join(", ")}`);
    if (Array.isArray(h.disks) && h.disks.length) {
      lines.push("Dischi: " + h.disks.map((d) => `${d.mount} ${Number(d.freeGB).toFixed(1)}GB liberi/${Number(d.totalGB).toFixed(0)}GB (${d.status})`).join(" · "));
    }
    if (h.wol) {
      lines.push(`WoL: ready=${Boolean(h.wol.ready)} | MAC=${h.wol.mac || "--"} | Ethernet=${Boolean(h.wol.isEthernet)} | Board=${[h.wol.boardVendor, h.wol.boardModel].filter(Boolean).join(" ") || "--"}`);
      if (Array.isArray(h.wol.issues) && h.wol.issues.length) {
        lines.push(`WoL avvisi: ${h.wol.issues.join(" ; ")}`);
      }
    }
  }
  if (lastEventsReport) {
    lines.push("", formatEventsPlainText(lastEventsReport));
  }
  return lines.join("\n");
}

function handleVeroLocalShortcut(ev) {
  if (viewSession.classList.contains("hidden") || ev.__veroLocalHandled) return false;
  const activeEl = document.activeElement;
  const tag = (activeEl?.tagName || "").toLowerCase();
  if (activeEl !== pasteTrap && (tag === "input" || tag === "textarea" || tag === "select")) return false;

  if (snipActive && ev.code === "Escape") {
    ev.preventDefault();
    ev.__veroLocalHandled = true;
    exitSnipMode();
    focusRemoteCanvas();
    return true;
  }

  // Scorciatoie sicure Screenshot (NON toccano Ctrl+A / Cmd+A Seleziona tutto!)
  const isFullShot =
    (ev.ctrlKey && ev.shiftKey && !ev.altKey && !ev.metaKey && ev.code === "KeyS") ||
    (ev.altKey && !ev.ctrlKey && !ev.metaKey && !ev.shiftKey && ev.code === "KeyS") ||
    (ev.ctrlKey && ev.altKey && !ev.metaKey && !ev.shiftKey && ev.code === "KeyA");

  if (isFullShot) {
    ev.preventDefault();
    ev.__veroLocalHandled = true;
    // Rilascia eventuali modificatori gia inviati all'host prima dello scatto
    if (!viewOnlySession) {
      sendControl({ type: "key_up", code: "ControlLeft" });
      sendControl({ type: "key_up", code: "AltLeft" });
      sendControl({ type: "key_up", code: "ShiftLeft" });
    }
    captureRemoteScreenshot(null);
    return true;
  }

  // Alt+Shift+S -> Ritaglia area screenshot
  if (ev.altKey && ev.shiftKey && !ev.ctrlKey && !ev.metaKey && ev.code === "KeyS") {
    ev.preventDefault();
    ev.__veroLocalHandled = true;
    if (!viewOnlySession) {
      sendControl({ type: "key_up", code: "AltLeft" });
      sendControl({ type: "key_up", code: "ShiftLeft" });
    }
    if (snipActive) exitSnipMode();
    else enterSnipMode();
    return true;
  }

  // Alt+Shift+E -> Apri Registro Eventi live nel pannello Salute PC
  if (ev.altKey && ev.shiftKey && !ev.ctrlKey && !ev.metaKey && ev.code === "KeyE") {
    ev.preventDefault();
    ev.__veroLocalHandled = true;
    if (!viewOnlySession) {
      sendControl({ type: "key_up", code: "AltLeft" });
      sendControl({ type: "key_up", code: "ShiftLeft" });
    }
    healthDrawer.classList.remove("hidden");
    requestRemoteEvents(currentEventsFilter);
    hEventsCard?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    return true;
  }

  return false;
}

btnScreenshot?.addEventListener("click", () => {
  captureRemoteScreenshot(null);
  focusRemoteCanvas();
});

btnSnip?.addEventListener("click", () => {
  if (snipActive) {
    exitSnipMode();
    focusRemoteCanvas();
  } else {
    enterSnipMode();
  }
});

snipOverlay?.addEventListener("pointerdown", (ev) => {
  if (!snipActive || ev.button !== 0) return;
  ev.preventDefault();
  snipOverlay.setPointerCapture?.(ev.pointerId);
  const ovRect = snipOverlay.getBoundingClientRect();
  snipStartClient = { x: ev.clientX, y: ev.clientY, ovLeft: ovRect.left, ovTop: ovRect.top };
  if (snipRect) {
    snipRect.style.left = `${ev.clientX - ovRect.left}px`;
    snipRect.style.top = `${ev.clientY - ovRect.top}px`;
    snipRect.style.width = "0px";
    snipRect.style.height = "0px";
    snipRect.classList.remove("hidden");
  }
});

snipOverlay?.addEventListener("pointermove", (ev) => {
  if (!snipActive || !snipStartClient || !snipRect) return;
  ev.preventDefault();
  const x0 = Math.min(snipStartClient.x, ev.clientX) - snipStartClient.ovLeft;
  const y0 = Math.min(snipStartClient.y, ev.clientY) - snipStartClient.ovTop;
  const w = Math.abs(ev.clientX - snipStartClient.x);
  const h = Math.abs(ev.clientY - snipStartClient.y);
  snipRect.style.left = `${x0}px`;
  snipRect.style.top = `${y0}px`;
  snipRect.style.width = `${w}px`;
  snipRect.style.height = `${h}px`;
});

snipOverlay?.addEventListener("pointerup", (ev) => {
  if (!snipActive || !snipStartClient) return;
  ev.preventDefault();
  const cX0 = Math.min(snipStartClient.x, ev.clientX);
  const cY0 = Math.min(snipStartClient.y, ev.clientY);
  const cX1 = Math.max(snipStartClient.x, ev.clientX);
  const cY1 = Math.max(snipStartClient.y, ev.clientY);
  exitSnipMode();
  if (cX1 - cX0 < 12 || cY1 - cY0 < 12) {
    focusRemoteCanvas();
    return;
  }
  const box = getRenderedVideoBox();
  if (!box) {
    focusRemoteCanvas();
    return;
  }
  const x0 = Math.min(1, Math.max(0, (cX0 - box.left) / box.width));
  const y0 = Math.min(1, Math.max(0, (cY0 - box.top) / box.height));
  const x1 = Math.min(1, Math.max(0, (cX1 - box.left) / box.width));
  const y1 = Math.min(1, Math.max(0, (cY1 - box.top) / box.height));
  if (x1 - x0 < 0.01 || y1 - y0 < 0.01) {
    focusRemoteCanvas();
    return;
  }
  captureRemoteScreenshot({ x0, y0, x1, y1 });
  focusRemoteCanvas();
});

btnHealth.addEventListener("click", () => {
  const willOpen = healthDrawer.classList.contains("hidden");
  healthDrawer.classList.toggle("hidden");
  if (willOpen) {
    updateQuickActionsForOS();
    if (!eventsRequestedInSession) {
      requestRemoteEvents(currentEventsFilter);
    }
  }
});

btnCloseHealth.addEventListener("click", () => {
  healthDrawer.classList.add("hidden");
  focusRemoteCanvas();
});

document.querySelectorAll(".ev-filter-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    requestRemoteEvents(btn.dataset.evFilter || "crash");
  });
});

btnRefreshEvents?.addEventListener("click", () => {
  requestRemoteEvents(currentEventsFilter);
});

btnCopyEventsReport?.addEventListener("click", async () => {
  const ok = await copyPlainText(formatEventsPlainText(lastEventsReport));
  if (ok) {
    flashHudButton(btnCopyEventsReport, "Report copiato ✓");
    showSessionToast("Report Registro Eventi copiato negli appunti ✓", "ok");
  } else {
    showSessionToast("Impossibile copiare negli appunti.", "warn");
  }
});

btnCopyFullDiag?.addEventListener("click", async () => {
  const ok = await copyPlainText(formatFullDiagnosticReport());
  if (ok) {
    flashHudButton(btnCopyFullDiag, "Diagnostica copiata ✓");
    showSessionToast("Diagnostica completa copiata negli appunti ✓", "ok");
  } else {
    showSessionToast("Impossibile copiare negli appunti.", "warn");
  }
});

document.querySelectorAll(".qa-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    if (viewOnlySession || !dc || dc.readyState !== "open") return;
    const action = btn.dataset.sysAction;
    if (!action) return;
    if (action === "lock_screen" && !confirm("Vuoi davvero bloccare lo schermo del PC remoto?")) return;
    if (action === "restart_shell" && !confirm(`Vuoi riavviare ${remoteOS === "darwin" ? "il Finder" : "Esplora Risorse"} sul PC remoto?`)) return;
    sendControl({ type: "system_action", action });
    if (hActionStatus) {
      hActionStatus.textContent = "Invio comando al PC remoto…";
      hActionStatus.classList.remove("hidden", "is-err");
    }
  });
});

qaDisplayOffExit?.addEventListener("click", () => {
  if (viewOnlySession || !dc || dc.readyState !== "open") return;
  if (!confirm("Mettere il monitor remoto in standby e disconnettere subito la sessione? (Il PC resterà acceso.)")) return;
  sendControl({ type: "system_action", action: "display_off" });
  showSessionToast("Monitor remoto in standby · Chiusura sessione…", "ok");
  setTimeout(() => teardown(true), 420);
});

btnOpenChangelog?.addEventListener("click", () => {
  changelogModal?.classList.remove("hidden");
});
btnOpenChangelogFooter?.addEventListener("click", () => {
  changelogModal?.classList.remove("hidden");
});
btnCloseChangelog?.addEventListener("click", () => {
  changelogModal?.classList.add("hidden");
});
changelogModal?.addEventListener("click", (ev) => {
  if (ev.target === changelogModal) changelogModal.classList.add("hidden");
});

window.addEventListener("keydown", (ev) => {
  if (ev.code === "Escape" && changelogModal && !changelogModal.classList.contains("hidden")) {
    changelogModal.classList.add("hidden");
    return;
  }
  handleVeroLocalShortcut(ev);
});

// Elenco monitor del PC remoto: il selettore compare solo se ce n'è più di uno.
function renderMonitorList(list, active) {
  if (!monitorSelect) return;
  monitorSelect.innerHTML = "";
  for (const m of list) {
    const opt = document.createElement("option");
    opt.value = String(m.index);
    const size = m.width && m.height ? ` · ${m.width}×${m.height}` : "";
    opt.textContent = `${m.name || `Schermo ${Number(m.index) + 1}`}${size}`;
    if (Number(m.index) === active) opt.selected = true;
    monitorSelect.appendChild(opt);
  }
  monitorSelect.classList.toggle("hidden", list.length < 2);
}

monitorSelect?.addEventListener("change", () => {
  const idx = Number(monitorSelect.value);
  if (!Number.isFinite(idx)) return;
  const label = monitorSelect.options[monitorSelect.selectedIndex]?.text || `Schermo ${idx + 1}`;
  sendControl({ type: "select_monitor", monitor: idx });
  beginWaitingForFrame(`Passaggio a ${label}…`);
  focusRemoteCanvas();
});

let ultimoRitardoSegnalato = 0;
function adaptQualityToRtt(ms) {
  if (viewOnlySession || !qualitySelect || waitingForVideoFrame) return;
  if (!rttMinSession || ms < rttMinSession) rttMinSession = ms;
  rttRecent.push(ms);
  if (rttRecent.length > 4) rttRecent.shift();
  if (rttRecent.length < 4) return;
  const soglia = Math.max(rttMinSession + 250, 350);
  if (!rttRecent.every((v) => v > soglia)) return;
  if (Date.now() - ultimoRitardoSegnalato > 60000) {
    ultimoRitardoSegnalato = Date.now();
    segnalaErrore("avviso", "ritardo-alto", "", { rtt_ms: ms, versione_remota: versioneHost });
  }
  if (Date.now() - lastAutoQualityAt < 15000) return;
  const cur = QUALITY_STEPS.indexOf(qualitySelect.value);
  if (cur < 0 || cur >= QUALITY_STEPS.length - 1) return;
  const next = QUALITY_STEPS[cur + 1];
  lastAutoQualityAt = Date.now();
  rttRecent = [];
  qualitySelect.value = next;
  const label = qualitySelect.options[qualitySelect.selectedIndex]?.text || next;
  sendControl({ type: "quality", preset: next });
  qualitySelect.title = `Connessione lenta: qualità ridotta automaticamente a ${label} per mantenere il mouse reattivo`;
  qualitySelect.classList.add("is-flash");
  setTimeout(() => qualitySelect.classList.remove("is-flash"), 2400);
  trackVero("auto_quality", { to: next, rtt: ms });
}

qualitySelect.addEventListener("change", () => {
  const label = qualitySelect.options[qualitySelect.selectedIndex]?.text || qualitySelect.value;
  sendControl({ type: "quality", preset: qualitySelect.value });
  beginWaitingForFrame(`Ottimizzazione flusso · ${label}…`, true);
  focusRemoteCanvas();
});

remoteVideo.addEventListener("loadeddata", () => {
  if (waitingForVideoFrame && remoteVideo.videoWidth > 0) {
    revealRemoteVideo();
  }
});

remoteVideo.addEventListener("playing", () => {
  if (waitingForVideoFrame && remoteVideo.videoWidth > 0) {
    revealRemoteVideo();
  }
});

btnOverlayRetry?.addEventListener("click", () => {
  if (lastCode) connect(lastCode, lastPin);
});

btnOverlayCancel?.addEventListener("click", () => {
  teardown(false);
});

// Eventi Mouse & Tastiera sull'area video remota
let lastMoveTs = 0;
remoteVideo.addEventListener("pointermove", (ev) => {
  if (viewOnlySession) return;
  const now = performance.now();
  if (now - lastMoveTs < 8) return; // ~125 Hz ultra-reattivo
  lastMoveTs = now;
  const pt = mapPointerToVideo(ev);
  if (pt) sendMouseFast({ type: "mouse_move", x: pt.x, y: pt.y });
});

// Traccia il clic destro asincrono (sincronizzazione appunti) per impedire che mouse_up parta prima di mouse_down
// e lasci VK_RBUTTON bloccato DOWN nel kernel di Windows.
let pendingRightClick = null;

remoteVideo.addEventListener("pointerdown", (ev) => {
  if (viewOnlySession) return;
  if (pendingRemoteClipNeedsGesture && pendingRemoteClip) {
    flushRemoteClipboardToLocal(false);
  }
  ev.preventDefault();
  focusRemoteCanvas();
  const pt = mapPointerToVideo(ev);
  if (!pt) return;
  lastTouchClickPt = pt;
  // Su tasto destro (es. incolla in PowerShell Windows), sincronizza prima gli appunti locali verso il PC remoto
  // garantendo sempre l'ordine stretto mouse_down -> mouse_up anche su clic rapidi.
  if (ev.button === 2) {
    const req = { downSent: false, upPt: null, cancelled: false };
    pendingRightClick = req;
    const emitRightDown = () => {
      if (req.cancelled) return;
      req.downSent = true;
      sendControl({ type: "mouse_down", x: pt.x, y: pt.y, button: 2 });
      if (req.upPt) {
        sendControl({ type: "mouse_up", x: req.upPt.x, y: req.upPt.y, button: 2 });
        if (pendingRightClick === req) pendingRightClick = null;
      }
    };
    syncLocalClipboardToRemote(false).then((synced) => {
      if (req.cancelled) return;
      if (!synced) {
        const pendingInPage = getFreshInPageClip();
        if (pendingInPage && pendingInPage !== lastLocalClipSent) {
          lastLocalClipSent = pendingInPage;
          sendControl({ type: "clipboard_set", text: pendingInPage });
          setTimeout(emitRightDown, 70);
          return;
        }
      }
      emitRightDown();
    });
    return;
  }
  sendControl({ type: "mouse_down", x: pt.x, y: pt.y, button: ev.button });
});

remoteVideo.addEventListener("pointerup", (ev) => {
  if (viewOnlySession) return;
  ev.preventDefault();
  const pt = mapPointerToVideo(ev);
  if (!pt) return;
  if (ev.button === 2 && pendingRightClick) {
    const req = pendingRightClick;
    if (!req.downSent) {
      req.upPt = pt;
      return;
    }
    pendingRightClick = null;
  }
  sendControl({ type: "mouse_up", x: pt.x, y: pt.y, button: ev.button });
});

remoteVideo.addEventListener("pointercancel", () => {
  if (pendingRightClick) {
    if (pendingRightClick.downSent) {
      sendControl({ type: "mouse_up", x: lastTouchClickPt.x, y: lastTouchClickPt.y, button: 2 });
    } else {
      pendingRightClick.cancelled = true;
    }
    pendingRightClick = null;
  }
});

remoteVideo.addEventListener("contextmenu", (ev) => ev.preventDefault());

remoteVideo.addEventListener("wheel", (ev) => {
  ev.preventDefault();
  sendControl({ type: "mouse_wheel", deltaX: ev.deltaX, deltaY: ev.deltaY });
}, { passive: false });

// Al ritorno del focus sulla finestra VeroDesk, riprendi subito il focus su pasteTrap cosi' Cmd+V funziona immediatamente anche senza cliccare lo schermo!
window.addEventListener("focus", () => {
  syncLocalClipboardToRemote(false);
  if (viewSession.classList.contains("hidden")) return;
  if (wolGuideModal && !wolGuideModal.classList.contains("hidden")) return;
  const activeEl = document.activeElement;
  const tag = (activeEl?.tagName || "").toLowerCase();
  if (activeEl !== pasteTrap && (tag === "input" || tag === "textarea" || tag === "select")) return;
  focusRemoteCanvas();
});

// Mantieni sempre vuoto pasteTrap (sicurezza anti-accumulo IME)
pasteTrap?.addEventListener("input", () => {
  pasteTrap.value = "";
});

// Trappola editabile invisibile: con focus persistente su pasteTrap, Safari e Chrome abilitano sempre nativamente Edit->Incolla e Cmd+V (zero bollone "Incolla")
pasteTrap?.addEventListener("paste", (ev) => {
  if (pasteTrapFallbackTimer) {
    clearTimeout(pasteTrapFallbackTimer);
    pasteTrapFallbackTimer = null;
  }
  ev.preventDefault();
  ev.stopPropagation();
  const text = ev.clipboardData?.getData("text/plain") || "";
  pasteTrap.value = "";
  focusRemoteCanvas();
  if (viewSession.classList.contains("hidden") || viewOnlySession) return;
  if (text) {
    sendRemotePasteCombo(text);
    flashClipboardButton("Incollato ✓", false);
    showSessionToast("Incollato sul PC remoto ✓", "ok");
  } else {
    sendRemotePasteCombo(getFreshInPageClip());
  }
});

// Intercetta l'evento nativo browser "paste" anche se il focus fosse su document/body durante una sessione attiva
window.addEventListener("paste", (ev) => {
  if (viewSession.classList.contains("hidden") || viewOnlySession) return;
  if (ev.target === pasteTrap) return;
  const activeEl = document.activeElement;
  const tag = (activeEl?.tagName || "").toLowerCase();
  if (activeEl !== pasteTrap && (tag === "input" || tag === "textarea")) return;

  ev.preventDefault();
  const text = ev.clipboardData?.getData("text/plain") || "";
  if (text) {
    sendRemotePasteCombo(text);
    flashClipboardButton("Incollato ✓", false);
    showSessionToast("Incollato sul PC remoto ✓", "ok");
  } else {
    // Se negli appunti locali non c'e' testo (es. immagine o appunti gia remoti), invia comunque il tasto incolla remoto
    sendRemotePasteCombo(getFreshInPageClip());
  }
  focusRemoteCanvas();
});

stage.addEventListener("keydown", (ev) => {
  if (handleVeroLocalShortcut(ev)) return;
  if (viewSession.classList.contains("hidden") || viewOnlySession) return;

  if (pendingRemoteClipNeedsGesture && pendingRemoteClip) {
    flushRemoteClipboardToLocal(false);
  }

  const macToWin = isLocalMac && remoteOS !== "darwin";
  const winToMac = !isLocalMac && remoteOS === "darwin";

  // 1. Incolla nativo (Cmd+V su Mac, Ctrl+V su Windows): sposta il focus sul pasteTrap editabile cosi' Safari & Chrome scatenano sempre "paste" nativamente!
  const isLocalPaste =
    ev.code === "KeyV" &&
    !ev.altKey &&
    (isLocalMac ? ev.metaKey && !ev.ctrlKey : ev.ctrlKey && !ev.metaKey);
  if (isLocalPaste) {
    if (macToWin) macMetaUsedForShortcut = true;
    // Rilascia eventuale ControlLeft inviato prima di KeyV
    if (!isLocalMac) sendControl({ type: "key_up", code: "ControlLeft" });
    armPasteTrapForNativePaste();
    return;
  }

  // 1b. Su Mac: anche se l'utente preme Ctrl+V (es. in PowerShell Windows), evita il bollone WebKit "Incolla" su Safari
  if (isLocalMac && ev.ctrlKey && !ev.metaKey && !ev.altKey && ev.code === "KeyV") {
    ev.preventDefault();
    sendControl({ type: "key_up", code: "ControlLeft" });
    (async () => {
      let text = "";
      if (await canReadClipboardSilently()) {
        try {
          text = (await navigator.clipboard.readText()) || "";
        } catch {
          // ignore
        }
      }
      if (!text) text = getFreshInPageClip();
      sendRemotePasteCombo(text);
      if (text) {
        flashClipboardButton("Incollato ✓", false);
        showSessionToast("Incollato sul PC remoto ✓", "ok");
      } else {
        showSessionToast("Su Mac premi Cmd+V per incollare dal Mac sul PC remoto", "warn");
      }
    })();
    return;
  }

  // 2. Su Mac che controlla Windows: intercetta Meta (Cmd) per tradurre Cmd+C/X/A/Z/Y/F/S -> Ctrl+... senza aprire Start/Copilot
  if (macToWin && (ev.code === "MetaLeft" || ev.code === "MetaRight")) {
    ev.preventDefault();
    macMetaHeld = true;
    macMetaUsedForShortcut = false;
    return;
  }

  if (macToWin && ev.metaKey && !ev.ctrlKey && !ev.altKey && CROSS_OS_SHORTCUT_KEYS.has(ev.code)) {
    ev.preventDefault();
    macMetaUsedForShortcut = true;
    sendControl({ type: "key_down", code: "ControlLeft" });
    sendControl({ type: "key_down", code: ev.code });
    sendControl({ type: "key_up", code: ev.code });
    sendControl({ type: "key_up", code: "ControlLeft" });
    if (ev.code === "KeyC" || ev.code === "KeyX") {
      setTimeout(() => sendControl({ type: "clipboard_get" }), 140);
    }
    return;
  }

  // 3. Su Windows che controlla Mac: traduce Ctrl+C/X/A/Z/Y/F/S -> Cmd+...
  if (winToMac && ev.ctrlKey && !ev.metaKey && !ev.altKey && CROSS_OS_SHORTCUT_KEYS.has(ev.code)) {
    ev.preventDefault();
    sendControl({ type: "key_up", code: "ControlLeft" });
    sendControl({ type: "key_down", code: "MetaLeft" });
    sendControl({ type: "key_down", code: ev.code });
    sendControl({ type: "key_up", code: ev.code });
    sendControl({ type: "key_up", code: "MetaLeft" });
    if (ev.code === "KeyC" || ev.code === "KeyX") {
      setTimeout(() => sendControl({ type: "clipboard_get" }), 140);
    }
    return;
  }

  ev.preventDefault();
  sendControl({ type: "key_down", code: ev.code });
  if (ev.code === "Enter" || ev.code === "NumpadEnter") {
    applyMobileTypingZoom(false);
  }

  // Anche con Ctrl+C/X diretto (o Cmd+C/X su Mac->Mac), richiede subito gli appunti remoti aggiornati
  if ((ev.code === "KeyC" || ev.code === "KeyX") && (ev.ctrlKey || ev.metaKey)) {
    setTimeout(() => sendControl({ type: "clipboard_get" }), 140);
  }
});

stage.addEventListener("keyup", (ev) => {
  if (viewSession.classList.contains("hidden") || viewOnlySession) return;
  const macToWin = isLocalMac && remoteOS !== "darwin";
  if (macToWin && (ev.code === "MetaLeft" || ev.code === "MetaRight")) {
    ev.preventDefault();
    macMetaHeld = false;
    macMetaUsedForShortcut = false;
    return;
  }
  ev.preventDefault();
  sendControl({ type: "key_up", code: ev.code });
});

// Inizializzazione automatica info locali + Account Google/Apple & Rubrica Dispositivi
const AUTH_ERROR_MESSAGES = {
  google_not_configured: "Accesso con Google pronto lato codice: mancano solo GOOGLE_CLIENT_ID e GOOGLE_CLIENT_SECRET sui secret Cloudflare del Worker.",
  apple_not_configured: "Sign in with Apple pronto lato codice: manca solo APPLE_CLIENT_ID (Services ID Apple Developer) sui secret Cloudflare del Worker.",
  invalid_state: "Sessione di accesso scaduta o non valida. Riprova ad accedere.",
  google_token_failed: "Errore nello scambio token con Google. Riprova.",
  apple_token_invalid: "Token Apple non valido o scaduto. Riprova.",
};

function showAuthNotice(msg) {
  if (!msg) {
    authNotice.classList.add("hidden");
    authNotice.textContent = "";
    return;
  }
  authNotice.textContent = msg;
  authNotice.classList.remove("hidden");
}

const LOCAL_DEVICES_KEY = "verodesk_quick_devices_v1";
let isAccountLoggedIn = false;

function readLocalDevices() {
  try {
    const raw = localStorage.getItem(LOCAL_DEVICES_KEY);
    const parsed = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function writeLocalDevices(list) {
  try {
    localStorage.setItem(LOCAL_DEVICES_KEY, JSON.stringify(list));
  } catch {
    // ignore storage quota
  }
}

async function saveQuickAccessDevice({ code, name, pin, os }) {
  const norm = normalizeCode(code);
  if (!norm) return;
  const cleanName = String(name || `PC ${formatCode(norm)}`).trim().slice(0, 60);
  const cleanPin = typeof pin === "string" ? pin.slice(0, 64) : "";
  const cleanOs = String(os || "").trim().slice(0, 30);

  if (isAccountLoggedIn) {
    try {
      await fetch("/api/devices", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          code: norm,
          name: cleanName,
          pin: cleanPin,
          os: cleanOs,
          keepExistingPin: !cleanPin,
        }),
      });
    } catch {
      // ignore
    }
    return;
  }

  const list = readLocalDevices();
  const idx = list.findIndex((d) => d.code === norm);
  if (idx >= 0) {
    const prev = list[idx];
    list[idx] = {
      ...prev,
      name: prev.customName ? prev.name : cleanName,
      pin: cleanPin || prev.pin || "",
      os: cleanOs || prev.os || "",
      updatedAt: Date.now(),
    };
  } else {
    list.unshift({
      id: `loc_${norm}`,
      code: norm,
      name: cleanName,
      customName: false,
      pin: cleanPin,
      os: cleanOs,
      updatedAt: Date.now(),
    });
  }
  writeLocalDevices(list.slice(0, 20));
}

function renderDeviceCards(list) {
  renderedDevices = Array.isArray(list) ? list.map((d) => ({ ...d })) : [];
  devicesList.innerHTML = "";
  if (!list.length) {
    const empty = document.createElement("p");
    empty.className = "download-notice";
    empty.textContent = "Nessun dispositivo salvato. Collegati una volta con la spunta \"Memorizza\" oppure aggiungi un PC qui sotto.";
    devicesList.appendChild(empty);
    return;
  }
  list.forEach((d) => {
    const card = document.createElement("div");
    card.className = "device-card";

    const top = document.createElement("div");
    top.className = "device-card-top";
    const title = document.createElement("strong");
    title.textContent = d.name;
    const st = document.createElement("span");
    st.className = "device-status";
    const dot = document.createElement("span");
    dot.className = `device-dot ${d.online ? "online" : ""}`;
    st.append(dot, document.createTextNode(d.online ? "Online" : "Offline"));
    top.append(title, st);

    const isRelay = String(d.os || "").trim().toLowerCase() === "relay";

    const meta = document.createElement("div");
    meta.className = "device-meta mono";
    meta.textContent = isRelay
      ? `${formatCode(d.code)} · Relay WoL LAN`
      : `${formatCode(d.code)}${d.os ? ` · ${d.os}` : ""}`;
    if (!isRelay && (d.pin || d.hasPin)) {
      const badge = document.createElement("span");
      badge.className = "pin-saved-badge";
      badge.textContent = "Password salvata";
      meta.appendChild(badge);
    }
    if (!isRelay && d.mac) {
      const macBadge = document.createElement("span");
      macBadge.className = "wol-badge";
      macBadge.textContent = d.wolStatus?.ready === false ? "WoL da configurare" : `WoL · ${d.mac}`;
      if (d.wolStatus?.ready === false) {
        macBadge.classList.add("is-warn");
        macBadge.style.cursor = "pointer";
        macBadge.title = "Clicca per aprire la guida facile BIOS e Windows";
        macBadge.addEventListener("click", () => openWolGuideModal({ ...d.wolStatus, mac: d.mac }, d.name));
      }
      meta.appendChild(macBadge);
    }

    const acts = document.createElement("div");
    acts.className = "device-actions";

    if (!isRelay) {
      const btnConn = document.createElement("button");
      btnConn.type = "button";
      btnConn.className = "btn-primary";
      btnConn.textContent = "Connetti";
      btnConn.addEventListener("click", () => {
        codeInput.value = formatCode(d.code);
        pinInput.value = d.pin || "";
        connect(d.code, d.pin || pinInput.value);
      });

      acts.appendChild(btnConn);
    }

    if (!isRelay && !d.online && isAccountLoggedIn) {
      const btnWol = document.createElement("button");
      btnWol.type = "button";
      btnWol.className = "btn-wol";
      btnWol.textContent = d.mac ? "Accendi PC (WoL)" : "Configura WoL";
      btnWol.addEventListener("click", async () => {
        if (!d.mac) {
          openWolGuideModal(d.wolStatus || null, d.name);
          return;
        }
        const orig = btnWol.textContent;
        btnWol.disabled = true;
        btnWol.textContent = "Invio Magic Packet…";
        try {
          const res = await fetch(`/api/devices/${encodeURIComponent(d.id)}/wol`, { method: "POST" });
          const data = await res.json().catch(() => ({}));
          if (res.ok && data.ok) {
            if (data.alreadyOnline) {
              showAuthNotice(`${d.name} è già acceso e online!`);
              await loadDevices();
              return;
            }
            const via = Array.isArray(data.sentVia) && data.sentVia.length ? ` tramite ${data.sentVia.join(", ")}` : "";
            const warnSuffix = data.warning ? ` Nota: ${data.warning}` : "";
            showAuthNotice(`Magic Packet inviato a ${d.name} (${data.mac})${via}. Attesa accensione (15–30s)…${warnSuffix}`);
            btnWol.textContent = "Accensione in corso…";
            if (wolPollTimer) clearInterval(wolPollTimer);
            let ticks = 0;
            wolPollTimer = setInterval(async () => {
              ticks++;
              try {
                const stRes = await fetch(`/api/online?codes=${encodeURIComponent(d.code)}`, { cache: "no-store" });
                const stJson = await stRes.json().catch(() => ({}));
                if (stJson?.status?.[d.code]) {
                  clearInterval(wolPollTimer);
                  wolPollTimer = null;
                  showAuthNotice(`${d.name} si è acceso ed è ora ONLINE!`);
                  await loadDevices();
                  return;
                }
              } catch {}
              if (ticks >= 15) {
                clearInterval(wolPollTimer);
                wolPollTimer = null;
                btnWol.disabled = false;
                btnWol.textContent = orig;
                showAuthNotice(
                  `${d.name} non si è ancora acceso dopo 45s. Controlla la guida BIOS / Wake-on-LAN qui sopra.`
                );
              }
            }, 3000);
          } else {
            btnWol.disabled = false;
            btnWol.textContent = orig;
            showAuthNotice(data.error || "Impossibile inviare il pacchetto Wake-on-LAN.");
            openWolGuideModal({ ...(d.wolStatus || {}), mac: d.mac }, d.name);
          }
        } catch {
          btnWol.disabled = false;
          btnWol.textContent = orig;
          showAuthNotice("Errore di rete durante l'invio Wake-on-LAN.");
        }
      });
      acts.appendChild(btnWol);
    }

    const btnEdit = document.createElement("button");
    btnEdit.type = "button";
    btnEdit.className = "btn-auth";
    btnEdit.textContent = "Modifica";
    btnEdit.addEventListener("click", () => {
      devNameInput.value = d.name || "";
      devCodeInput.value = formatCode(d.code);
      devPinInput.value = d.pin || "";
      if (devMacInput) devMacInput.value = d.mac || "";
      if (devWolRelayInput) devWolRelayInput.value = d.wolRelayUrl || "";
      if (d.os && (d.os === "Windows" || d.os === "macOS")) {
        devOsInput.value = d.os;
      }
      addDeviceDetails.open = true;
      devNameInput.focus();
    });

    const btnDel = document.createElement("button");
    btnDel.type = "button";
    btnDel.className = "btn-ghost-danger";
    btnDel.textContent = "Rimuovi";
    btnDel.addEventListener("click", async () => {
      if (isAccountLoggedIn) {
        await fetch(`/api/devices/${encodeURIComponent(d.id)}`, { method: "DELETE" });
      } else {
        writeLocalDevices(readLocalDevices().filter((x) => x.code !== d.code));
      }
      await loadDevices();
    });

    acts.append(btnEdit, btnDel);
    card.append(top, meta, acts);
    devicesList.appendChild(card);
  });
}

async function refreshDevicesStatus({ force = false } = {}) {
  if (devicesRefreshInFlight || !renderedDevices.length || wolPollTimer) return;
  if (!force && (document.visibilityState !== "visible" || viewHome.classList.contains("hidden"))) {
    return;
  }
  const now = Date.now();
  if (!force && now - lastDevicesStatusRefreshAt < DEVICES_FOCUS_THROTTLE_MS) {
    return;
  }
  devicesRefreshInFlight = true;
  try {
    const codesParam = renderedDevices.map((d) => d.code).join(",");
    const stRes = await fetch(`/api/online?codes=${encodeURIComponent(codesParam)}`, { cache: "no-store" });
    if (!stRes.ok) return;
    const stJson = await stRes.json();
    const statusMap = stJson?.status || {};
    lastDevicesStatusRefreshAt = Date.now();
    let changed = false;
    const updated = renderedDevices.map((d) => {
      const nextOnline = Boolean(statusMap[d.code]);
      if (Boolean(d.online) !== nextOnline) changed = true;
      return { ...d, online: nextOnline };
    });
    if (changed) {
      renderDeviceCards(updated);
    }
  } catch {
    // ignore
  } finally {
    devicesRefreshInFlight = false;
  }
}

function ensureDevicesStatusPolling() {
  if (devicesPollTimer) return;
  devicesPollTimer = setInterval(() => {
    void refreshDevicesStatus();
  }, DEVICES_STATUS_POLL_MS);
}

async function loadDevices() {
  try {
    if (isAccountLoggedIn) {
      const res = await fetch("/api/devices", { cache: "no-store" });
      if (!res.ok) return;
      const data = await res.json();
      devicesEyebrow.textContent = "Account personale · Sincronizzato cifrato AES-256-GCM";
      devicesTitle.textContent = "I miei dispositivi";
      devicesSection.classList.remove("hidden");
      lastDevicesStatusRefreshAt = Date.now();
      renderDeviceCards(Array.isArray(data.devices) ? data.devices : []);
      ensureDevicesStatusPolling();
      return;
    }

    const localList = readLocalDevices();
    if (!localList.length) {
      renderedDevices = [];
      devicesSection.classList.add("hidden");
      return;
    }
    let statusMap = {};
    try {
      const codesParam = localList.map((d) => d.code).join(",");
      const stRes = await fetch(`/api/online?codes=${encodeURIComponent(codesParam)}`, { cache: "no-store" });
      if (stRes.ok) {
        const stJson = await stRes.json();
        statusMap = stJson.status || {};
      }
    } catch {
      // ignore
    }
    const enriched = localList.map((d) => ({
      ...d,
      hasPin: Boolean(d.pin),
      online: Boolean(statusMap[d.code]),
    }));
    devicesEyebrow.textContent = "Accesso rapido 1-clic · Salvato su questo browser";
    devicesTitle.textContent = "Accesso rapido";
    devicesSection.classList.remove("hidden");
    lastDevicesStatusRefreshAt = Date.now();
    renderDeviceCards(enriched);
    ensureDevicesStatusPolling();
  } catch {
    // ignore
  }
}

async function initAccount() {
  const params = new URLSearchParams(location.search);
  const authErr = params.get("auth_error");
  if (authErr) {
    showAuthNotice(AUTH_ERROR_MESSAGES[authErr] || "Accesso non riuscito. Riprova.");
    history.replaceState({}, "", location.pathname);
  }

  try {
    const res = await fetch("/api/me", { cache: "no-store" });
    if (!res.ok) {
      await loadDevices();
      return;
    }
    const me = await res.json();
    if (me.authenticated && me.user) {
      isAccountLoggedIn = true;
      currentUserName = me.user.name || me.user.email || "";
      accountLoggedOut.classList.add("hidden");
      accountLoggedIn.classList.remove("hidden");
      userBadge.textContent = `${me.user.name || me.user.email} (${me.user.provider === "apple" ? "Apple" : "Google"})`;
      await loadDevices();
    } else {
      isAccountLoggedIn = false;
      accountLoggedOut.classList.remove("hidden");
      accountLoggedIn.classList.add("hidden");
      await loadDevices();
    }
  } catch {
    accountLoggedOut.classList.add("hidden");
    await loadDevices();
  }
}

devCodeInput?.addEventListener("input", () => {
  devCodeInput.value = formatCode(devCodeInput.value);
});

addDeviceForm?.addEventListener("submit", async (e) => {
  e.preventDefault();
  const norm = normalizeCode(devCodeInput.value);
  if (!norm) {
    showAuthNotice("Inserisci un ID VeroDesk valido a 9 cifre per salvare il dispositivo.");
    return;
  }
  const cleanName = devNameInput.value.trim();
  const cleanPin = devPinInput.value;
  const cleanOs = devOsInput.value;

  if (isAccountLoggedIn) {
    const res = await fetch("/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: cleanName,
        code: norm,
        pin: cleanPin,
        os: cleanOs,
        mac: devMacInput ? devMacInput.value.trim() : "",
        wolRelayUrl: devWolRelayInput ? devWolRelayInput.value.trim() : "",
      }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      showAuthNotice(err.error || "Impossibile salvare il dispositivo.");
      return;
    }
  } else {
    const list = readLocalDevices();
    const idx = list.findIndex((d) => d.code === norm);
    const entry = {
      id: `loc_${norm}`,
      code: norm,
      name: cleanName,
      customName: true,
      pin: cleanPin,
      os: cleanOs,
      mac: devMacInput ? devMacInput.value.trim() : "",
      updatedAt: Date.now(),
    };
    if (idx >= 0) list[idx] = entry;
    else list.unshift(entry);
    writeLocalDevices(list.slice(0, 20));
  }

  devNameInput.value = "";
  devCodeInput.value = "";
  devPinInput.value = "";
  if (devMacInput) devMacInput.value = "";
  if (devWolRelayInput) devWolRelayInput.value = "";
  addDeviceDetails.open = false;
  showAuthNotice("");
  await loadDevices();
});

btnBackHome.addEventListener("click", () => {
  showView("home");
  loadDevices();
});

btnRefreshDevices?.addEventListener("click", async () => {
  if (btnRefreshDevices.disabled) return;
  const orig = btnRefreshDevices.textContent;
  btnRefreshDevices.disabled = true;
  btnRefreshDevices.textContent = "Aggiornamento…";
  try {
    await loadDevices();
  } finally {
    btnRefreshDevices.disabled = false;
    btnRefreshDevices.textContent = orig;
  }
});

document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") {
    void refreshDevicesStatus();
  }
});

window.addEventListener("focus", () => {
  void refreshDevicesStatus();
});
btnOpenWolGuideHome?.addEventListener("click", () => openWolGuideModal(null, ""));
btnOpenWolGuideHealth?.addEventListener("click", () => openWolGuideModal(lastWolInfo, hHostTitle?.textContent || ""));
btnCloseWolGuide?.addEventListener("click", closeWolGuideModal);
wolGuideModal?.addEventListener("click", (ev) => {
  if (ev.target === wolGuideModal) closeWolGuideModal();
});
window.addEventListener("keydown", (ev) => {
  if (ev.key === "Escape" && wolGuideModal && !wolGuideModal.classList.contains("hidden")) {
    closeWolGuideModal();
  }
});
btnCopyWolPs?.addEventListener("click", async () => {
  const txt = wolPsCmd?.textContent?.trim() || "";
  if (!txt) return;
  rememberInPageClipboard(txt);
  try {
    await navigator.clipboard.writeText(txt);
    const orig = btnCopyWolPs.textContent;
    btnCopyWolPs.textContent = dc && dc.readyState === "open" ? "Copiato e inviato al PC ✓" : "Copiato ✓";
    setTimeout(() => { btnCopyWolPs.textContent = orig; }, 2200);
  } catch {
    prompt("Copia questo comando PowerShell:", txt);
  }
});

btnLogout?.addEventListener("click", async () => {
  await fetch("/api/logout", { method: "POST" });
  location.reload();
});

signalingInput.value = defaultSignalingUrl();
const isLocalHostOrigin =
  location.hostname === "localhost" ||
  location.hostname === "127.0.0.1" ||
  /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(location.hostname) ||
  Boolean(location.port);

if (isLocalHostOrigin) {
  fetch("/api/info")
    .then((r) => (r.ok ? r.json() : null))
    .then((info) => {
      if (!info) return;
      serverModeBadge.textContent = `Locale · ${info.width}×${info.height} · ${info.encoder} @ ${info.fps} fps`;
      if (info.pinRequired) {
        pinInput.placeholder = "Richiesto dall'host";
      }
    })
    .catch(() => {
      serverModeBadge.textContent = "desk.verotek.io · HTTPS P2P";
    });
} else {
  serverModeBadge.textContent = "desk.verotek.io · HTTPS P2P";
}

document.querySelectorAll("[data-sponsor]").forEach((el) => {
  el.addEventListener("click", () => {
    trackVero("sponsor_click", {
      campaign: el.getAttribute("data-sponsor") || "vc7-core",
      slot: el.getAttribute("data-slot") || "home",
    });
  });
});

document.querySelectorAll("[data-download]").forEach((el) => {
  el.addEventListener("click", () => {
    trackVero("download_click", { target: el.getAttribute("data-download") || "unknown" });
  });
});

cinemaAd = initCinemaAdPlayer({
  container: document.getElementById("cinemaAdStage"),
  summaryVideoEl: document.getElementById("summarySponsorVideo"),
  track: trackVero,
});

assistHost = initAssistHost({
  signalingInput,
  defaultSignalingUrl,
  track: trackVero,
  getCurrentUserName: () => currentUserName,
});

const tabControl = document.getElementById("tabControl");
const tabAssist = document.getElementById("tabAssist");
const panelControl = document.getElementById("panelControl");
const panelAssist = document.getElementById("panelAssist");

function setHomeTab(mode) {
  const isAssist = mode === "assist";
  tabControl?.classList.toggle("is-active", !isAssist);
  tabControl?.setAttribute("aria-selected", String(!isAssist));
  tabAssist?.classList.toggle("is-active", isAssist);
  tabAssist?.setAttribute("aria-selected", String(isAssist));
  panelControl?.classList.toggle("hidden", isAssist);
  panelAssist?.classList.toggle("hidden", !isAssist);
  if (isAssist) assistHost?.ensureReady();
}

tabControl?.addEventListener("click", () => setHomeTab("control"));
tabAssist?.addEventListener("click", () => setHomeTab("assist"));

// Link invito ?assist=714920385 (e opzionale &pin=123456 da QR 1-scansione)
const urlParams = new URLSearchParams(location.search);
const assistParam = normalizeCode(urlParams.get("assist"));
const assistPinParam = String(urlParams.get("pin") || "").replace(/\D/g, "").slice(0, 6);
if (assistParam) {
  setHomeTab("control");
  codeInput.value = formatCode(assistParam);
  rememberCheck.checked = false;
  if (assistPinParam.length === 6) {
    pinInput.value = assistPinParam;
    // Rimuove subito il PIN dalla barra indirizzi/cronologia
    history.replaceState({}, "", `/?assist=${assistParam}`);
    setStatus(`Codice ${formatCode(assistParam)} e PIN precompilati da QR. Premi "Connetti al PC" per richiedere accesso.`, "ok");
    connectBtn.focus();
  } else {
    pinInput.focus();
    setStatus(`Codice assistenza ${formatCode(assistParam)} precompilato. Inserisci il PIN per richiedere accesso.`, "ok");
  }
}

initAccount();

