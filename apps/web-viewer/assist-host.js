/**
 * VeroDesk Assist Host (Browser P2P) — Modalità "Ricevi assistenza"
 * - Genera ID (9 cifre) + PIN (6 cifre), momentanei oppure fissi su scelta dell'utente
 * - Condivisione 1-clic: Share nativo OS, WhatsApp, Email, Telegram, Copia link e QR Code client-side
 * - Notifica con suono + Browser Notification e approvazione esplicita (Solo questa sessione o 15/30/60 min)
 * - Consenso esplicito opzionale "Consenti salvataggio nell'account del tecnico per il futuro" con revoca 1-clic
 */

import { renderQrSvg } from "./qr.js";

const IDENTITY_STORAGE_KEY = "verodesk_assist_identity_v1";
const TRUSTED_STORAGE_KEY = "verodesk_assist_trusted_v1";

function randomDigits(len) {
  const bytes = new Uint8Array(len);
  crypto.getRandomValues(bytes);
  let out = "";
  for (let i = 0; i < len; i++) {
    out += String(bytes[i] % 10);
  }
  return out;
}

function formatCode9(digits) {
  const d = String(digits || "").replace(/\D/g, "").slice(0, 9);
  if (d.length !== 9) return d;
  return `${d.slice(0, 3)}-${d.slice(3, 6)}-${d.slice(6)}`;
}

function formatPin6(digits) {
  const d = String(digits || "").replace(/\D/g, "").slice(0, 6);
  if (d.length !== 6) return d;
  return `${d.slice(0, 3)} ${d.slice(3)}`;
}

function formatCountdown(ms) {
  const sec = Math.max(0, Math.ceil(ms / 1000));
  const m = String(Math.floor(sec / 60)).padStart(2, "0");
  const s = String(sec % 60).padStart(2, "0");
  return `${m}:${s}`;
}

function playNotificationChime() {
  try {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    const notes = [880, 1174.66]; // A5 -> D6 cristallino
    notes.forEach((freq, i) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "sine";
      osc.frequency.value = freq;
      const start = ctx.currentTime + i * 0.14;
      gain.gain.setValueAtTime(0.0001, start);
      gain.gain.exponentialRampToValueAtTime(0.16, start + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.0001, start + 0.42);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(start);
      osc.stop(start + 0.45);
    });
    setTimeout(() => ctx.close().catch(() => {}), 900);
  } catch {
    // ignore autoplay audio block
  }
}

function sendBrowserNotification(title, body) {
  try {
    if ("Notification" in window && Notification.permission === "granted") {
      new Notification(title, { body, icon: "/favicon.svg", tag: "verodesk-assist" });
    }
  } catch {
    // ignore
  }
}

function readStoredIdentity() {
  try {
    const raw = JSON.parse(localStorage.getItem(IDENTITY_STORAGE_KEY) || "null");
    if (raw && /^\d{9}$/.test(raw.code || "") && /^\d{6}$/.test(raw.pin || "")) {
      return {
        code: raw.code,
        pin: raw.pin,
        keepFixed: Boolean(raw.keepFixed),
        deviceName: String(raw.deviceName || "").trim().slice(0, 48),
      };
    }
  } catch {
    // ignore
  }
  return null;
}

function writeStoredIdentity(identity) {
  try {
    if (!identity || !identity.keepFixed) {
      localStorage.removeItem(IDENTITY_STORAGE_KEY);
      return;
    }
    localStorage.setItem(IDENTITY_STORAGE_KEY, JSON.stringify(identity));
  } catch {
    // ignore
  }
}

function readTrustedTechs() {
  try {
    const arr = JSON.parse(localStorage.getItem(TRUSTED_STORAGE_KEY) || "[]");
    return Array.isArray(arr) ? arr : [];
  } catch {
    return [];
  }
}

function writeTrustedTechs(list) {
  try {
    localStorage.setItem(TRUSTED_STORAGE_KEY, JSON.stringify(list.slice(0, 20)));
  } catch {
    // ignore
  }
}

export function initAssistHost({ signalingInput, defaultSignalingUrl, track, getCurrentUserName }) {
  const codeEl = document.getElementById("assistCodeDisplay");
  const pinEl = document.getElementById("assistPinDisplay");
  const codeLabel = document.getElementById("assistCodeLabel");
  const pinLabel = document.getElementById("assistPinLabel");
  const stateBadge = document.getElementById("assistStateBadge");
  const stateDot = document.getElementById("assistStateDot");
  const statusMsg = document.getElementById("assistStatusMsg");
  const btnStart = document.getElementById("btnAssistToggle");
  const btnRegen = document.getElementById("btnAssistRegen");
  const btnCopyCreds = document.getElementById("btnAssistCopyCreds");
  const btnCopyLink = document.getElementById("btnAssistCopyLink");
  const btnNotifyPerm = document.getElementById("btnAssistNotifyPerm");

  // Persistenza ID fisso + nome dispositivo
  const keepIdCheck = document.getElementById("assistKeepIdCheck");
  const deviceNameInput = document.getElementById("assistDeviceNameInput");

  // Condivisione multicanale + QR client-side
  const btnShareNative = document.getElementById("btnAssistShareNative");
  const btnShareWhatsApp = document.getElementById("btnAssistShareWhatsApp");
  const btnShareEmail = document.getElementById("btnAssistShareEmail");
  const btnShareTelegram = document.getElementById("btnAssistShareTelegram");
  const btnToggleQr = document.getElementById("btnAssistToggleQr");
  const qrBox = document.getElementById("assistQrBox");
  const qrSvgBox = document.getElementById("assistQrSvg");
  const qrUrlPreview = document.getElementById("assistQrUrlPreview");
  const qrIncludePinCheck = document.getElementById("assistQrIncludePin");
  const btnQrClose = document.getElementById("btnAssistQrClose");

  // Tecnici autorizzati dal cliente
  const trustedBox = document.getElementById("assistTrustedBox");
  const trustedListEl = document.getElementById("assistTrustedList");
  const btnRevokeAllTrusted = document.getElementById("btnAssistRevokeAllTrusted");

  // Card notifica richiesta in arrivo
  const requestBox = document.getElementById("assistRequestBox");
  const requestWho = document.getElementById("assistRequestWho");
  const durationBtns = Array.from(document.querySelectorAll("[data-assist-ttl]"));
  const allowSaveCheck = document.getElementById("assistAllowSaveCheck");
  const btnApprove = document.getElementById("btnAssistApprove");
  const btnDeny = document.getElementById("btnAssistDeny");

  // Card sessione attiva
  const activeBox = document.getElementById("assistActiveBox");
  const activeMeta = document.getElementById("assistActiveMeta");
  const activeTimer = document.getElementById("assistActiveTimer");
  const btnRevoke = document.getElementById("btnAssistRevoke");

  if (!codeEl || !pinEl || !btnStart) {
    return { ensureReady() {}, stop() {} };
  }

  let tempCode = "";
  let tempPin = "";
  let keepFixedId = false;
  let ws = null;
  let pc = null;
  let hasRemoteDescription = false;
  let pendingRemoteIce = [];
  let mediaStream = null;
  let listening = false;
  let sessionApproved = false;
  let sessionSavedForFuture = false;
  let pendingRequester = null;
  let selectedTtlSec = 0; // 0 = Solo questa sessione
  let sessionExpiresAt = 0;
  let countdownInterval = null;
  let pingInterval = null;
  let singleSessionMode = true;
  let currentModeLabel = "Solo questa sessione";

  function getDeviceLabel() {
    const custom = (deviceNameInput?.value || "").trim();
    if (custom) return custom;
    const accName = typeof getCurrentUserName === "function" ? String(getCurrentUserName() || "").trim() : "";
    if (accName) return `PC ${accName}`;
    return `Cliente ${formatCode9(tempCode)}`;
  }

  function buildInviteLink(includePin = false) {
    const base = `${location.origin}/?assist=${tempCode}`;
    return includePin ? `${base}&pin=${tempPin}` : base;
  }

  function buildShareMessage() {
    const link = buildInviteLink(false);
    return (
      `Richiesta assistenza VeroDesk\n` +
      `ID: ${formatCode9(tempCode)}\n` +
      `PIN: ${tempPin}\n` +
      `Apri: ${link}`
    );
  }

  function updateShareTargets() {
    const text = buildShareMessage();
    const link = buildInviteLink(false);

    if (btnShareWhatsApp) {
      btnShareWhatsApp.href = `https://wa.me/?text=${encodeURIComponent(text)}`;
    }
    if (btnShareEmail) {
      const subject = `Assistenza remota VeroDesk — ID ${formatCode9(tempCode)}`;
      btnShareEmail.href = `mailto:?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(text)}`;
    }
    if (btnShareTelegram) {
      const tgText = `Assistenza VeroDesk — ID: ${formatCode9(tempCode)} | PIN: ${tempPin}`;
      btnShareTelegram.href = `https://t.me/share/url?url=${encodeURIComponent(link)}&text=${encodeURIComponent(tgText)}`;
    }
    if (qrBox && !qrBox.classList.contains("hidden")) {
      renderQrPanel();
    }
  }

  function renderQrPanel() {
    if (!qrSvgBox) return;
    const includePin = Boolean(qrIncludePinCheck?.checked);
    const url = buildInviteLink(includePin);
    try {
      qrSvgBox.innerHTML = renderQrSvg(url, { quietZone: 3, fg: "#0b0c0e", bg: "#ffffff" });
    } catch {
      qrSvgBox.textContent = "Impossibile generare il QR Code.";
    }
    if (qrUrlPreview) {
      qrUrlPreview.textContent = includePin
        ? `${location.origin}/?assist=${tempCode}&pin=••••••`
        : `${location.origin}/?assist=${tempCode}`;
    }
  }

  function syncPersistenceUI() {
    if (keepIdCheck) keepIdCheck.checked = keepFixedId;
    if (deviceNameInput) deviceNameInput.classList.toggle("hidden", !keepFixedId);
    if (codeLabel) {
      codeLabel.textContent = keepFixedId ? "ID fisso di questo PC (9 cifre)" : "ID momentaneo (9 cifre)";
    }
    if (pinLabel) {
      pinLabel.textContent = keepFixedId ? "PIN attivo (6 cifre · revocabile)" : "PIN temporaneo (6 cifre)";
    }
    writeStoredIdentity({
      code: tempCode,
      pin: tempPin,
      keepFixed: keepFixedId,
      deviceName: (deviceNameInput?.value || "").trim(),
    });
  }

  function renderTrustedList() {
    if (!trustedBox || !trustedListEl) return;
    const list = readTrustedTechs();
    if (!list.length) {
      trustedBox.classList.add("hidden");
      trustedListEl.innerHTML = "";
      return;
    }
    trustedBox.classList.remove("hidden");
    trustedListEl.innerHTML = "";
    list.forEach((item) => {
      const row = document.createElement("div");
      row.className = "assist-trusted-item";

      const info = document.createElement("div");
      info.className = "assist-trusted-info";
      const name = document.createElement("strong");
      name.textContent = item.name || "Tecnico VeroDesk";
      const meta = document.createElement("span");
      const when = item.authorizedAt
        ? new Date(item.authorizedAt).toLocaleDateString("it-IT", { day: "2-digit", month: "2-digit", year: "numeric" })
        : "";
      meta.textContent = `${item.authenticated ? "Account verificato" : "Browser"} · Autorizzato il ${when}`;
      info.append(name, meta);

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "btn-danger-ghost";
      btn.textContent = "Revoca";
      btn.addEventListener("click", () => revokeTrustedTech(item.id));

      row.append(info, btn);
      trustedListEl.appendChild(row);
    });
  }

  function addTrustedTech(requester) {
    const list = readTrustedTechs();
    const id = `${requester.name.toLowerCase().replace(/[^a-z0-9]+/g, "-")}-${Date.now()}`;
    const filtered = list.filter((x) => x.name !== requester.name);
    filtered.unshift({
      id,
      name: requester.name,
      authenticated: Boolean(requester.authenticated),
      authorizedAt: Date.now(),
    });
    writeTrustedTechs(filtered);
    renderTrustedList();
  }

  function revokeTrustedTech(id) {
    const next = readTrustedTechs().filter((x) => x.id !== id);
    writeTrustedTechs(next);
    // Rigenera il PIN così il vecchio PIN salvato dal tecnico smette subito di funzionare
    const wasListening = listening;
    stopSharingOnly(true, "Autorizzazione revocata dal cliente.");
    tempPin = randomDigits(6);
    pinEl.textContent = formatPin6(tempPin);
    if (!next.length && !keepFixedId) {
      tempCode = randomDigits(9);
      codeEl.textContent = formatCode9(tempCode);
    }
    syncPersistenceUI();
    updateShareTargets();
    renderTrustedList();
    if (wasListening) {
      startListening();
    }
    setAssistStatus("Autorizzazione revocata: nuovo PIN generato, il vecchio accesso salvato non funziona più.", "ok");
    track("assist_trusted_revoked", { remaining: next.length });
  }

  function generateCredentials(forceNew = false) {
    if (!forceNew) {
      const saved = readStoredIdentity();
      if (saved && saved.keepFixed) {
        tempCode = saved.code;
        tempPin = saved.pin;
        keepFixedId = true;
        if (deviceNameInput && saved.deviceName) {
          deviceNameInput.value = saved.deviceName;
        }
        codeEl.textContent = formatCode9(tempCode);
        pinEl.textContent = formatPin6(tempPin);
        syncPersistenceUI();
        updateShareTargets();
        return;
      }
    }
    tempCode = randomDigits(9);
    tempPin = randomDigits(6);
    codeEl.textContent = formatCode9(tempCode);
    pinEl.textContent = formatPin6(tempPin);
    if (forceNew) {
      // Rigenerazione manuale invalida anche eventuali tecnici salvati con il vecchio PIN
      if (readTrustedTechs().length > 0) {
        writeTrustedTechs([]);
        renderTrustedList();
      }
    }
    syncPersistenceUI();
    updateShareTargets();
  }

  function setAssistStatus(text, kind = "") {
    if (!statusMsg) return;
    statusMsg.textContent = text;
    statusMsg.className = `status-box ${kind}`.trim();
  }

  function updateBadge(state, label) {
    if (stateBadge) stateBadge.textContent = label;
    if (stateDot) {
      stateDot.className = `assist-dot ${state}`.trim();
    }
  }

  function updateNotifyButton() {
    if (!btnNotifyPerm) return;
    if (!("Notification" in window)) {
      btnNotifyPerm.classList.add("hidden");
      return;
    }
    if (Notification.permission === "granted") {
      btnNotifyPerm.textContent = "Notifiche desktop attive";
      btnNotifyPerm.disabled = true;
    } else if (Notification.permission === "denied") {
      btnNotifyPerm.textContent = "Notifiche bloccate dal browser";
      btnNotifyPerm.disabled = true;
    } else {
      btnNotifyPerm.textContent = "Attiva notifiche browser";
      btnNotifyPerm.disabled = false;
    }
  }

  function clearCountdown() {
    if (countdownInterval) {
      clearInterval(countdownInterval);
      countdownInterval = null;
    }
  }

  function clearPing() {
    if (pingInterval) {
      clearInterval(pingInterval);
      pingInterval = null;
    }
  }

  function stopSharingOnly(sendBye = true, reason = "Sessione di assistenza terminata dall'utente.") {
    clearCountdown();
    sessionApproved = false;
    sessionExpiresAt = 0;
    if (sendBye && ws && ws.readyState === WebSocket.OPEN) {
      try {
        ws.send(JSON.stringify({ type: "bye", reason }));
      } catch {
        // ignore
      }
    }
    if (pc) {
      try { pc.close(); } catch { /* ignore */ }
      pc = null;
    }
    hasRemoteDescription = false;
    pendingRemoteIce = [];
    if (mediaStream) {
      mediaStream.getTracks().forEach((t) => {
        try { t.stop(); } catch { /* ignore */ }
      });
      mediaStream = null;
    }
    activeBox?.classList.add("hidden");
    requestBox?.classList.add("hidden");
    pendingRequester = null;
  }

  function stopListening(reason = "") {
    clearPing();
    stopSharingOnly(true, reason || "Assistenza disattivata.");
    if (ws) {
      try { ws.close(); } catch { /* ignore */ }
      ws = null;
    }
    listening = false;
    btnStart.textContent = "Attiva codice assistenza";
    btnStart.classList.remove("btn-secondary");
    btnStart.classList.add("btn-primary");
    updateBadge("idle", "Non attivo");
    if (reason) setAssistStatus(reason);
  }

  function startListening() {
    if (listening && ws && ws.readyState === WebSocket.OPEN) return;
    if (!tempCode || !tempPin) generateCredentials();
    stopListening();

    const baseWs = (signalingInput?.value || "").trim() || defaultSignalingUrl();
    const wsUrl = `${baseWs}?code=${tempCode}&role=host`;
    updateBadge("connecting", "Attivazione...");
    setAssistStatus("Registrazione codice sul server P2P...");

    ws = new WebSocket(wsUrl);
    ws.onopen = () => {
      listening = true;
      clearPing();
      pingInterval = setInterval(() => {
        if (ws && ws.readyState === WebSocket.OPEN) {
          try {
            ws.send(JSON.stringify({ type: "ping" }));
          } catch {
            // ignore
          }
        }
      }, 25_000);
      btnStart.textContent = "Disattiva codice";
      btnStart.classList.remove("btn-primary");
      btnStart.classList.add("btn-secondary");
      updateBadge("online", "In ascolto · Protetto da consenso");
      setAssistStatus("Condividi ID, PIN o QR Code al tecnico. Nessuno entra senza la tua autorizzazione esplicita.", "ok");
      track("assist_ready", { mode: "browser", keepFixedId });
    };

    ws.onmessage = async (ev) => {
      let msg;
      try {
        msg = JSON.parse(ev.data);
      } catch {
        return;
      }

      switch (msg.type) {
        case "auth": {
          const provided = String(msg.pin || "").replace(/\s+/g, "");
          if (provided !== tempPin) {
            ws?.send(JSON.stringify({ type: "auth_fail", reason: "PIN non corretto o revocato." }));
            setAssistStatus("Tentativo respinto: PIN errato.", "error");
            return;
          }

          const requester = String(msg.requesterName || "Tecnico remoto").trim().slice(0, 60);
          const authenticated = Boolean(msg.requesterAuthenticated);
          pendingRequester = { name: requester, authenticated };
          if (allowSaveCheck) allowSaveCheck.checked = false;

          ws?.send(
            JSON.stringify({
              type: "auth_pending",
              reason: "Richiesta ricevuta · In attesa che l'utente autorizzi la condivisione...",
            })
          );

          if (requestWho) {
            const badge = authenticated ? " (account VeroDesk verificato)" : "";
            requestWho.textContent = `${requester}${badge} richiede di vedere il tuo schermo (connessione cifrata P2P).`;
          }
          requestBox?.classList.remove("hidden");
          updateBadge("pending", "Richiesta in arrivo");
          setAssistStatus(`Richiesta di assistenza da ${requester}: scegli durata, eventuale salvataggio futuro e autorizza.`);
          playNotificationChime();
          sendBrowserNotification("VeroDesk — Richiesta di assistenza", `${requester} vuole collegarsi al tuo schermo.`);
          track("assist_request_received", { mode: "browser", authenticated });
          break;
        }

        case "offer": {
          if (!mediaStream || !msg.sdp) return;
          if (pc) {
            try { pc.close(); } catch { /* ignore */ }
            pc = null;
          }
          // Reset sincrono prima di qualsiasi await: i candidati ICE in arrivo durante
          // fetch('/api/ice-servers') vengono accodati in pendingRemoteIce e non persi.
          hasRemoteDescription = false;
          pendingRemoteIce = [];

          let iceServers = [
            { urls: ["stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"] },
          ];
          try {
            const ac = new AbortController();
            const t = setTimeout(() => ac.abort(), 2000);
            const iceRes = await fetch("/api/ice-servers", { cache: "no-store", signal: ac.signal });
            clearTimeout(t);
            if (iceRes.ok) {
              const iceData = await iceRes.json();
              if (Array.isArray(iceData?.iceServers) && iceData.iceServers.length > 0) {
                iceServers = iceData.iceServers;
              }
            }
          } catch {
            // fallback STUN
          }
          if (!mediaStream) return;
          pc = new RTCPeerConnection({ iceServers });

          pc.onicecandidate = (e) => {
            if (e.candidate && ws && ws.readyState === WebSocket.OPEN) {
              ws.send(JSON.stringify({ type: "ice", candidate: e.candidate.toJSON() }));
            }
          };

          pc.onconnectionstatechange = () => {
            const st = pc?.connectionState;
            if (st === "disconnected" || st === "failed" || st === "closed") {
              handleSessionEnded("Il tecnico si è disconnesso.");
            }
          };

          // Unified Plan: setRemoteDescription PRIMA di associare la traccia video
          // al transceiver recvonly dell'offer (altrimenti m=video resta inactive -> 0 pacchetti).
          await pc.setRemoteDescription({ type: "offer", sdp: msg.sdp });
          hasRemoteDescription = true;

          const videoTrack = mediaStream.getVideoTracks()[0];
          const videoTransceiver = pc
            .getTransceivers()
            .find((tr) => tr.receiver?.track?.kind === "video");
          if (videoTrack && videoTransceiver) {
            videoTransceiver.direction = "sendonly";
            await videoTransceiver.sender.replaceTrack(videoTrack);
          } else {
            mediaStream.getTracks().forEach((tr) => pc.addTrack(tr, mediaStream));
          }

          const queuedIce = pendingRemoteIce;
          pendingRemoteIce = [];
          for (const cand of queuedIce) {
            try {
              await pc.addIceCandidate(cand);
            } catch {
              // ignore
            }
          }

          const answer = await pc.createAnswer();
          await pc.setLocalDescription(answer);
          ws?.send(JSON.stringify({ type: "answer", sdp: answer.sdp }));
          break;
        }

        case "ice": {
          if (!msg.candidate) break;
          if (!pc || !hasRemoteDescription) {
            pendingRemoteIce.push(msg.candidate);
            break;
          }
          try {
            await pc.addIceCandidate(msg.candidate);
          } catch {
            // ignore
          }
          break;
        }

        case "peer_left":
        case "bye": {
          if (sessionApproved) {
            handleSessionEnded("Il tecnico ha chiuso la sessione.");
          } else if (pendingRequester) {
            pendingRequester = null;
            requestBox?.classList.add("hidden");
            updateBadge("online", "In ascolto · Protetto da consenso");
            setAssistStatus("Il tecnico ha annullato la richiesta. Il codice resta in ascolto.");
          }
          break;
        }
      }
    };

    ws.onclose = () => {
      clearPing();
      if (listening) {
        stopListening("Connessione al signaling chiusa.");
      }
    };

    ws.onerror = () => {
      setAssistStatus("Impossibile contattare il server di signaling.", "error");
    };
  }

  function handleSessionEnded(reason) {
    const wasSingle = singleSessionMode;
    const preserveIdentity = keepFixedId || sessionSavedForFuture;
    stopSharingOnly(false);

    if (preserveIdentity) {
      updateBadge("online", "In ascolto · ID fisso protetto da consenso");
      setAssistStatus(`${reason} Il tuo ID resta attivo per i tecnici autorizzati (ogni accesso richiede comunque la tua conferma).`, "ok");
      return;
    }

    if (wasSingle) {
      generateCredentials(true);
      stopListening(`${reason} Codice e PIN monouso invalidati e rigenerati.`);
    } else if (sessionExpiresAt && Date.now() >= sessionExpiresAt) {
      generateCredentials(true);
      stopListening("Tempo di autorizzazione scaduto. Codice e PIN invalidati e rigenerati.");
    } else {
      updateBadge("online", "In ascolto · Protetto da consenso");
      setAssistStatus(reason);
    }
  }

  async function approveRequest() {
    if (!pendingRequester || !ws || ws.readyState !== WebSocket.OPEN) return;
    if (!navigator.mediaDevices || typeof navigator.mediaDevices.getDisplayMedia !== "function") {
      ws.send(JSON.stringify({ type: "auth_fail", reason: "Questo browser non supporta la condivisione schermo." }));
      requestBox?.classList.add("hidden");
      setAssistStatus("Questo browser non supporta la condivisione schermo diretta (usa Chrome, Safari o Edge su PC/Mac).", "error");
      return;
    }

    let stream;
    try {
      stream = await navigator.mediaDevices.getDisplayMedia({
        video: { frameRate: { ideal: 60, max: 60 } },
        audio: false,
      });
    } catch {
      ws.send(JSON.stringify({ type: "auth_fail", reason: "Condivisione schermo annullata dall'utente." }));
      requestBox?.classList.add("hidden");
      pendingRequester = null;
      updateBadge("online", "In ascolto · Protetto da consenso");
      setAssistStatus("Condivisione annullata: nessun accesso concesso.");
      return;
    }

    mediaStream = stream;
    const videoTrack = stream.getVideoTracks()[0];
    const settings = videoTrack?.getSettings ? videoTrack.getSettings() : {};
    const allowSave = Boolean(allowSaveCheck?.checked);
    sessionSavedForFuture = allowSave;

    if (allowSave) {
      keepFixedId = true;
      syncPersistenceUI();
      addTrustedTech(pendingRequester);
    }

    if (videoTrack) {
      videoTrack.onended = () => {
        const keep = keepFixedId || sessionSavedForFuture;
        stopSharingOnly(true, "Condivisione schermo interrotta dall'utente.");
        if (!keep) {
          generateCredentials(true);
          stopListening("Condivisione interrotta. Codice e PIN temporanei invalidati.");
        } else {
          updateBadge("online", "In ascolto · ID fisso protetto da consenso");
          setAssistStatus("Condivisione interrotta. Il tuo ID fisso resta protetto da consenso.");
        }
      };
    }

    singleSessionMode = selectedTtlSec === 0 && !allowSave;
    sessionApproved = true;
    sessionExpiresAt = selectedTtlSec > 0 ? Date.now() + selectedTtlSec * 1000 : 0;
    currentModeLabel = selectedTtlSec === 0
      ? (allowSave ? "Sessione corrente · Salvato per il futuro" : "Solo questa sessione")
      : `Autorizzata per ${Math.round(selectedTtlSec / 60)} min${allowSave ? " · Salvato per il futuro" : ""}`;

    requestBox?.classList.add("hidden");
    activeBox?.classList.remove("hidden");
    updateBadge("sharing", "Condivisione attiva");
    if (activeMeta) {
      activeMeta.textContent = `${pendingRequester.name} · ${currentModeLabel} · Sola visione`;
    }

    clearCountdown();
    if (sessionExpiresAt > 0) {
      const updateTick = () => {
        const rem = sessionExpiresAt - Date.now();
        if (activeTimer) activeTimer.textContent = `Tempo residuo: ${formatCountdown(rem)}`;
        if (rem <= 0) {
          stopSharingOnly(true, "Tempo di autorizzazione scaduto.");
          if (!keepFixedId && !sessionSavedForFuture) {
            generateCredentials(true);
            stopListening("Tempo di autorizzazione scaduto. Sessione chiusa e PIN rigenerato.");
          } else {
            updateBadge("online", "In ascolto · ID fisso protetto da consenso");
            setAssistStatus("Tempo scaduto. Sessione chiusa; il tuo ID fisso resta protetto.");
          }
          track("assist_expired", { ttlSec: selectedTtlSec });
        }
      };
      updateTick();
      countdownInterval = setInterval(updateTick, 1000);
    } else if (activeTimer) {
      activeTimer.textContent = allowSave
        ? "Accesso futuro attivo"
        : "Si invalida alla chiusura";
    }

    ws.send(
      JSON.stringify({
        type: "auth_ok",
        hostName: getDeviceLabel(),
        width: settings.width || 1920,
        height: settings.height || 1080,
        encoder: "Browser WebRTC",
        fps: Math.round(settings.frameRate || 60),
        mode: "view_only",
        allowSave,
        persistent: keepFixedId || allowSave,
        singleSession: singleSessionMode,
        expiresAt: sessionExpiresAt,
      })
    );

    setAssistStatus(
      allowSave
        ? `Autorizzato (${currentModeLabel}). Il tecnico può salvare questo PC nel suo account; puoi revocarlo in qualsiasi momento.`
        : `Autorizzato (${currentModeLabel}). Puoi interrompere in qualsiasi istante.`,
      "ok"
    );
    track("assist_approved", { ttlSec: selectedTtlSec, singleSession: singleSessionMode, allowSave });
  }

  function denyRequest() {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: "auth_fail", reason: "Richiesta rifiutata dall'utente." }));
    }
    requestBox?.classList.add("hidden");
    pendingRequester = null;
    updateBadge("online", "In ascolto · Protetto da consenso");
    setAssistStatus("Richiesta rifiutata. Il codice resta protetto.");
    track("assist_denied", {});
  }

  durationBtns.forEach((btn) => {
    btn.addEventListener("click", () => {
      selectedTtlSec = Number(btn.getAttribute("data-assist-ttl") || 0);
      durationBtns.forEach((b) => {
        const on = b === btn;
        b.classList.toggle("is-selected", on);
        b.setAttribute("aria-pressed", String(on));
      });
    });
  });

  keepIdCheck?.addEventListener("change", () => {
    keepFixedId = Boolean(keepIdCheck.checked);
    syncPersistenceUI();
    setAssistStatus(
      keepFixedId
        ? "ID fisso attivato per questo PC: resterà invariato alle visite future finché non clicchi Rigenera."
        : "Modalità codice momentaneo attiva: i codici si rigenerano al termine della sessione."
    );
  });

  deviceNameInput?.addEventListener("input", () => {
    syncPersistenceUI();
  });

  btnStart.addEventListener("click", () => {
    if (listening) {
      stopListening("Codice assistenza disattivato.");
    } else {
      startListening();
    }
  });

  btnRegen?.addEventListener("click", () => {
    const wasListening = listening;
    stopListening();
    generateCredentials(true);
    if (wasListening) {
      startListening();
    } else {
      setAssistStatus("Nuovo ID e PIN generati (eventuali accessi salvati precedenti invalidati).");
    }
  });

  btnCopyCreds?.addEventListener("click", async () => {
    const text = buildShareMessage();
    try {
      await navigator.clipboard.writeText(text);
      setAssistStatus("ID, PIN e link copiati negli appunti.", "ok");
      track("assist_share", { channel: "copy_creds" });
    } catch {
      prompt("Copia i dati di assistenza:", text);
    }
  });

  btnCopyLink?.addEventListener("click", async () => {
    const link = buildInviteLink(false);
    try {
      await navigator.clipboard.writeText(link);
      setAssistStatus("Link diretto copiato (comunica il PIN a voce/chat oppure usa il QR Code).", "ok");
      track("assist_share", { channel: "copy_link" });
    } catch {
      prompt("Copia link invito:", link);
    }
  });

  btnShareNative?.addEventListener("click", async () => {
    const text = buildShareMessage();
    const url = buildInviteLink(false);
    if (typeof navigator.share === "function") {
      try {
        await navigator.share({
          title: `VeroDesk Assistenza — ${formatCode9(tempCode)}`,
          text,
          url,
        });
        setAssistStatus("Invito condiviso.", "ok");
        track("assist_share", { channel: "native" });
        return;
      } catch (err) {
        if (err && err.name === "AbortError") return;
      }
    }
    // Fallback pulito su desktop senza Web Share API
    try {
      await navigator.clipboard.writeText(text);
      setAssistStatus("Invito completo copiato negli appunti: incollalo in chat o email.", "ok");
      track("assist_share", { channel: "native_fallback_copy" });
    } catch {
      prompt("Copia invito VeroDesk:", text);
    }
  });

  btnShareWhatsApp?.addEventListener("click", () => track("assist_share", { channel: "whatsapp" }));
  btnShareEmail?.addEventListener("click", () => track("assist_share", { channel: "email" }));
  btnShareTelegram?.addEventListener("click", () => track("assist_share", { channel: "telegram" }));

  btnToggleQr?.addEventListener("click", () => {
    if (!qrBox) return;
    const willShow = qrBox.classList.contains("hidden");
    qrBox.classList.toggle("hidden", !willShow);
    btnToggleQr.setAttribute("aria-expanded", String(willShow));
    btnToggleQr.classList.toggle("is-active", willShow);
    if (willShow) {
      renderQrPanel();
      track("assist_share", { channel: "qr_open" });
    }
  });

  qrIncludePinCheck?.addEventListener("change", () => {
    renderQrPanel();
  });

  btnQrClose?.addEventListener("click", () => {
    qrBox?.classList.add("hidden");
    btnToggleQr?.setAttribute("aria-expanded", "false");
    btnToggleQr?.classList.remove("is-active");
  });

  btnRevokeAllTrusted?.addEventListener("click", () => {
    const wasListening = listening;
    stopSharingOnly(true, "Tutti gli accessi autorizzati sono stati revocati dal cliente.");
    writeTrustedTechs([]);
    tempPin = randomDigits(6);
    pinEl.textContent = formatPin6(tempPin);
    syncPersistenceUI();
    updateShareTargets();
    renderTrustedList();
    if (wasListening) startListening();
    setAssistStatus("Tutti i tecnici salvati sono stati revocati: nuovo PIN generato.", "ok");
    track("assist_trusted_revoked_all", {});
  });

  btnNotifyPerm?.addEventListener("click", async () => {
    try {
      if ("Notification" in window) {
        await Notification.requestPermission();
        updateNotifyButton();
      }
    } catch {
      // ignore
    }
  });

  btnApprove?.addEventListener("click", approveRequest);
  btnDeny?.addEventListener("click", denyRequest);

  btnRevoke?.addEventListener("click", () => {
    stopSharingOnly(true, "Accesso revocato manualmente dall'utente.");
    if (!keepFixedId) {
      generateCredentials(true);
      stopListening("Accesso revocato subito. Codice e PIN temporanei distrutti e rigenerati.");
    } else {
      tempPin = randomDigits(6);
      pinEl.textContent = formatPin6(tempPin);
      writeTrustedTechs([]);
      syncPersistenceUI();
      updateShareTargets();
      renderTrustedList();
      stopListening("Accesso revocato subito e nuovo PIN generato.");
    }
    track("assist_revoked", {});
  });

  generateCredentials(false);
  renderTrustedList();
  updateNotifyButton();

  return {
    ensureReady() {
      if (!tempCode || !tempPin) generateCredentials(false);
      updateShareTargets();
      renderTrustedList();
      updateNotifyButton();
    },
    stop() {
      stopListening();
    },
  };
}
