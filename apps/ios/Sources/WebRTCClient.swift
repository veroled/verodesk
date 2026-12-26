import Foundation
import UIKit
@preconcurrency import WebRTC

private struct SendableVideoTrack: @unchecked Sendable {
    let track: RTCVideoTrack
}

private struct SendableJSON: @unchecked Sendable {
    let dict: [String: Any]
}

enum AutoReconnectPolicy {
    static let maxAttempts = 3
    static let backoffSeconds: [Double] = [1.0, 2.5, 4.0]

    static func nextDelay(
        attempt: Int,
        userDisconnected: Bool,
        hadActiveSession: Bool,
        isAuthFailure: Bool
    ) -> Double? {
        guard !userDisconnected, hadActiveSession, !isAuthFailure else { return nil }
        guard attempt >= 0, attempt < maxAttempts else { return nil }
        return backoffSeconds[min(attempt, backoffSeconds.count - 1)]
    }
}

enum RemotePasteDecision: Equatable, Sendable {
    /// Gli appunti iPhone sono cambiati dall'ultima sincronizzazione col PC: invia il testo e incolla.
    case syncAndPaste(String)
    /// Nessun nuovo testo copiato su iPhone: esegue solo Ctrl+V / Cmd+V sul PC (senza sovrascrivere file/immagini del PC).
    case pasteRemoteOnly
}

enum RemoteClipboardSync {
    static func decidePaste(
        hasStrings: Bool,
        currentChangeCount: Int,
        lastSyncedChangeCount: Int?,
        readString: () -> String?
    ) -> RemotePasteDecision {
        guard hasStrings else { return .pasteRemoteOnly }
        if let last = lastSyncedChangeCount, last == currentChangeCount {
            return .pasteRemoteOnly
        }
        if let text = readString(), !text.isEmpty {
            return .syncAndPaste(text)
        }
        return .pasteRemoteOnly
    }
}

@MainActor
@Observable
final class WebRTCClient: NSObject {
    var isConnected = false
    var isWaitingForFirstFrame = true
    var isPendingConsent = false
    var isAutoReconnecting = false
    var autoReconnectAttempt = 0
    var hostAccessibilityMissing = false
    var currentStep: ConnectionStep = .signal
    var overlayTitle = "Crittografia end-to-end in corso"
    var overlaySubtitle = "Negoziazione canale cifrato WebRTC..."
    var showStallRetry = false
    var errorMessage: String?

    var hostName = "PC Remoto"
    var remoteOS = ""
    var activeCode = ""
    var viewOnly = false
    var resolutionText = "--×--"
    var fpsText = "-- fps"
    var rttText = "-- ms"
    var health: RemoteHealth?
    var eventsReport: RemoteEventsReport?
    var isLoadingEvents = false
    var lastActionMessage: String?
    var lastActionOk = true
    var privacyScreenActive = false
    var monitors: [RemoteMonitor] = []
    var activeMonitor = 0
    var videoTrack: RTCVideoTrack?

    var onSessionSummary: ((SessionSummaryData) -> Void)?
    var onConnectionError: ((String) -> Void)?
    var onRemoteTextInputChanged: ((Bool) -> Void)?
    var onUserDisconnect: (() -> Void)?

    private static let factory: RTCPeerConnectionFactory = {
        RTCInitializeSSL()
        let encoderFactory = RTCDefaultVideoEncoderFactory()
        let decoderFactory = RTCDefaultVideoDecoderFactory()
        return RTCPeerConnectionFactory(encoderFactory: encoderFactory, decoderFactory: decoderFactory)
    }()

    private var wsTask: URLSessionWebSocketTask?
    private var wsReceiveTask: Task<Void, Never>?
    private var statsTask: Task<Void, Never>?
    private var stallTask: Task<Void, Never>?
    private var peerConnection: RTCPeerConnection?
    private var controlChannel: RTCDataChannel?
    private var mouseChannel: RTCDataChannel?
    private var hasRemoteDescription = false
    private var pendingRemoteCandidates: [RTCIceCandidate] = []
    private var disconnectGraceTask: Task<Void, Never>?
    private var autoReconnectTask: Task<Void, Never>?
    private var userInitiatedDisconnect = false

    private var activePin = ""
    private var requesterName = "VeroDesk iOS"
    private var signalingBaseURL = "wss://desk.verotek.io/ws"
    private var sessionStartDate: Date?
    private var rttSamples: [Int] = []
    private var lastMoveTime: TimeInterval = 0
    private var pendingMouseMove: (Double, Double)?
    private var mouseFlushTask: Task<Void, Never>?
    private var lastSyncedPasteboardChangeCount: Int?

    var primaryShortcutModifier: String {
        remoteOS == "darwin" ? "MetaLeft" : "ControlLeft"
    }

    func connect(code: String, pin: String, requesterName: String, signalingURL: String = "wss://desk.verotek.io/ws") {
        teardownTransportOnly()
        guard let normalized = VeroCodeFormatter.normalize(code) else {
            onConnectionError?("Inserisci un ID VeroDesk valido a 9 cifre.")
            return
        }

        self.userInitiatedDisconnect = false
        self.isAutoReconnecting = false
        self.autoReconnectAttempt = 0
        self.activeCode = normalized
        self.activePin = pin
        self.requesterName = requesterName.isEmpty ? "VeroDesk iOS" : requesterName
        self.signalingBaseURL = signalingURL
        self.errorMessage = nil
        self.health = nil
        self.eventsReport = nil
        self.isLoadingEvents = false
        self.lastActionMessage = nil
        self.lastActionOk = true
        self.privacyScreenActive = false
        self.monitors = []
        self.activeMonitor = 0
        self.remoteOS = ""
        self.lastSyncedPasteboardChangeCount = nil
        self.viewOnly = false
        self.rttSamples = []
        self.sessionStartDate = nil
        self.resolutionText = "--×--"
        self.fpsText = "-- fps"
        self.rttText = "-- ms"

        self.isConnected = true
        self.isWaitingForFirstFrame = true
        self.isPendingConsent = false
        self.hostAccessibilityMissing = false
        self.showStallRetry = false
        self.currentStep = .signal
        self.overlayTitle = "Connessione al segnale P2P"
        self.overlaySubtitle = "Ricerca dispositivo \(VeroCodeFormatter.format(normalized))..."

        openSignalingSocket(normalized: normalized, signalingURL: signalingURL)
    }

    private func openSignalingSocket(normalized: String, signalingURL: String) {
        guard let url = URL(string: "\(signalingURL)?code=\(normalized)&role=viewer") else {
            failAndClose("URL di signaling non valido.", codice: "signaling-interrotto")
            return
        }

        let task = URLSession.shared.webSocketTask(with: url)
        self.wsTask = task
        task.resume()
        armStallWatchdog()

        wsReceiveTask = Task { [weak self] in
            await self?.receiveLoop(task: task)
        }
    }

    private func teardownTransportOnly() {
        stallTask?.cancel()
        stallTask = nil
        mouseFlushTask?.cancel()
        mouseFlushTask = nil
        pendingMouseMove = nil
        disconnectGraceTask?.cancel()
        disconnectGraceTask = nil
        autoReconnectTask?.cancel()
        autoReconnectTask = nil
        statsTask?.cancel()
        statsTask = nil
        wsReceiveTask?.cancel()
        wsReceiveTask = nil

        if let ws = wsTask {
            sendWS(["type": "bye"])
            ws.cancel(with: .normalClosure, reason: nil)
            wsTask = nil
        }

        controlChannel?.close()
        controlChannel = nil
        mouseChannel?.close()
        mouseChannel = nil
        peerConnection?.close()
        peerConnection = nil
        hasRemoteDescription = false
        pendingRemoteCandidates = []
        videoTrack = nil
    }

    func retry() {
        guard !activeCode.isEmpty else { return }
        connect(code: activeCode, pin: activePin, requesterName: requesterName, signalingURL: signalingBaseURL)
    }

    /// Chiamato quando l'app torna in primo piano (es. dopo aver copiato testo da WhatsApp/Safari):
    /// se la sessione era attiva ma il trasporto si e' interrotto in background, riaggancia subito.
    func reconnectIfNeededAfterForeground() {
        guard isConnected, !userInitiatedDisconnect, !isPendingConsent, !isAutoReconnecting else { return }
        let ice = peerConnection?.iceConnectionState
        let wsDead = wsTask == nil || wsTask?.state != .running
        let p2pBroken = peerConnection == nil || ice == .disconnected || ice == .failed || ice == .closed
        if (sessionStartDate != nil && p2pBroken) || (wsDead && p2pBroken) {
            triggerAutoReconnect(reason: "Ritorno in primo piano")
        }
    }

    private func triggerAutoReconnect(reason: String, isAuthFailure: Bool = false) -> Bool {
        let hadActive = sessionStartDate != nil
        guard let delay = AutoReconnectPolicy.nextDelay(
            attempt: autoReconnectAttempt,
            userDisconnected: userInitiatedDisconnect,
            hadActiveSession: hadActive,
            isAuthFailure: isAuthFailure
        ) else {
            return false
        }
        guard !activeCode.isEmpty else { return false }

        autoReconnectAttempt += 1
        let attemptNum = autoReconnectAttempt
        teardownTransportOnly()

        isAutoReconnecting = true
        isWaitingForFirstFrame = true
        showStallRetry = false
        currentStep = .signal
        overlayTitle = "Riaggancio automatico (\(attemptNum)/\(AutoReconnectPolicy.maxAttempts))"
        overlaySubtitle = "\(hostName) · \(reason)…"

        let codeCopy = activeCode
        let urlCopy = signalingBaseURL
        autoReconnectTask = Task { @MainActor [weak self] in
            try? await Task.sleep(for: .milliseconds(Int(delay * 1000)))
            guard let self, !Task.isCancelled, self.isConnected, !self.userInitiatedDisconnect else { return }
            self.openSignalingSocket(normalized: codeCopy, signalingURL: urlCopy)
        }
        return true
    }

    func disconnect(emitSummary: Bool, userInitiated: Bool = true) {
        if userInitiated {
            userInitiatedDisconnect = true
            onUserDisconnect?()
        }
        let hadSession = sessionStartDate != nil
        let summary: SessionSummaryData? = (emitSummary && hadSession) ? SessionSummaryData(
            hostName: hostName,
            code: activeCode,
            durationSec: max(0, Int(Date().timeIntervalSince(sessionStartDate ?? Date()))),
            avgRttMs: rttSamples.isEmpty ? nil : rttSamples.reduce(0, +) / rttSamples.count
        ) : nil

        teardownTransportOnly()
        eventsReport = nil
        isLoadingEvents = false
        lastActionMessage = nil
        privacyScreenActive = false
        sessionStartDate = nil
        isConnected = false
        isWaitingForFirstFrame = true
        isPendingConsent = false
        isAutoReconnecting = false
        autoReconnectAttempt = 0
        hostAccessibilityMissing = false
        showStallRetry = false

        if let summary {
            onSessionSummary?(summary)
            Task {
                await VeroDeskAPI.shared.trackEvent("session_end", meta: ["durationSec": String(summary.durationSec)])
            }
        }
    }

    func markFirstFrameRendered() {
        guard isWaitingForFirstFrame else { return }
        isWaitingForFirstFrame = false
        isAutoReconnecting = false
        autoReconnectAttempt = 0
        showStallRetry = false
        currentStep = .video
        stallTask?.cancel()
        stallTask = nil
        if sessionStartDate == nil {
            sessionStartDate = Date()
            Task {
                await VeroDeskAPI.shared.trackEvent("session_start", meta: ["role": "viewer_ios"])
            }
        }
    }

    // MARK: - Control & Input Commands

    func selectMonitor(_ index: Int) {
        activeMonitor = index
        sendControl(["type": "select_monitor", "monitor": index])
    }

    func setQuality(_ quality: SessionQuality) {
        sendControl(["type": "quality", "preset": quality.rawValue])
        isWaitingForFirstFrame = true
        showStallRetry = false
        currentStep = .video
        overlayTitle = "Ottimizzazione flusso · \(quality.label)"
        overlaySubtitle = "Riallineamento encoder hardware H.264 sull'host..."
        armStallWatchdog()
    }

    func sendClipboard(_ text: String) {
        guard !text.isEmpty else { return }
        lastSyncedPasteboardChangeCount = UIPasteboard.general.changeCount
        sendControl(["type": "clipboard_set", "text": text])
    }

    func sendClipboardPaste(_ text: String) {
        guard !viewOnly, !text.isEmpty else { return }
        sendControl(["type": "clipboard_paste", "text": text])
    }

    func requestRemoteClipboard() {
        guard !viewOnly else { return }
        sendControl(["type": "clipboard_get"])
    }

    /// Incolla sul PC remoto: se su iPhone è stato copiato nuovo testo, lo sincronizza e lo incolla
    /// atomicamente (`clipboard_paste`); altrimenti invia Ctrl+V (Windows) o Cmd+V (macOS) nativo.
    /// Restituisce `true` se è stato incollato contenuto proveniente dagli appunti dell'iPhone.
    @discardableResult
    func pasteFromiPhoneOrRemote() -> Bool {
        guard !viewOnly else { return false }
        let pb = UIPasteboard.general
        let currentCount = pb.changeCount
        let decision = RemoteClipboardSync.decidePaste(
            hasStrings: pb.hasStrings,
            currentChangeCount: currentCount,
            lastSyncedChangeCount: lastSyncedPasteboardChangeCount,
            readString: { pb.string }
        )
        switch decision {
        case .syncAndPaste(let text):
            lastSyncedPasteboardChangeCount = pb.changeCount
            sendClipboardPaste(text)
            return true
        case .pasteRemoteOnly:
            sendKeyCombo([primaryShortcutModifier, "KeyV"])
            return false
        }
    }

    func requestEvents(filter: String = "crash", hours: Int = 72) {
        isLoadingEvents = true
        sendControl(["type": "events_get", "filter": filter, "hours": hours])
        Task { @MainActor [weak self] in
            try? await Task.sleep(for: .seconds(9))
            if self?.isLoadingEvents == true {
                self?.isLoadingEvents = false
            }
        }
    }

    func sendSystemAction(_ action: RemoteSystemAction) {
        guard !viewOnly else { return }
        lastActionMessage = "Invio comando sicuro…"
        lastActionOk = true
        sendControl(["type": "system_action", "action": action.rawValue])
    }

    func setPrivacyScreen(_ enabled: Bool) {
        guard !viewOnly else { return }
        sendControl(["type": "privacy_screen", "enabled": enabled])
    }

    func sendMouseMove(nx: Double, ny: Double) {
        guard !viewOnly else { return }
        let cx = clamp01(nx)
        let cy = clamp01(ny)
        let now = Date().timeIntervalSinceReferenceDate
        let ch: RTCDataChannel?
        if let m = mouseChannel, m.readyState == .open {
            ch = m
        } else if mouseChannel == nil, let c = controlChannel, c.readyState == .open {
            ch = c
        } else {
            ch = nil
        }

        // Throttle ~65 Hz (15 ms) + controllo backpressure SCTP: se il buffer ha già > 8 KB in coda
        // non accodare vecchi mouse_move (evita blocchi da 3-5s su 4G/Wi-Fi), ma conserva solo l'ultima posizione.
        let maxBuffered: UInt64 = (ch === mouseChannel) ? 8192 : 4096
        if let ch, (now - lastMoveTime) >= 0.015, ch.bufferedAmount <= maxBuffered {
            lastMoveTime = now
            pendingMouseMove = nil
            sendJSON(["type": "mouse_move", "x": cx, "y": cy], on: ch)
            return
        }

        pendingMouseMove = (cx, cy)
        if mouseFlushTask == nil {
            mouseFlushTask = Task { @MainActor [weak self] in
                try? await Task.sleep(for: .milliseconds(16))
                guard let self else { return }
                self.mouseFlushTask = nil
                guard self.isConnected, !self.viewOnly else {
                    self.pendingMouseMove = nil
                    return
                }
                if let pending = self.pendingMouseMove {
                    self.pendingMouseMove = nil
                    self.sendMouseMove(nx: pending.0, ny: pending.1)
                }
            }
        }
    }

    func sendMouseButton(down: Bool, nx: Double, ny: Double, button: Int = 0) {
        guard !viewOnly else { return }
        pendingMouseMove = nil
        mouseFlushTask?.cancel()
        mouseFlushTask = nil
        sendControl([
            "type": down ? "mouse_down" : "mouse_up",
            "x": clamp01(nx),
            "y": clamp01(ny),
            "button": button,
        ])
    }

    func sendMouseClick(nx: Double, ny: Double, button: Int = 0) {
        guard !viewOnly else { return }
        sendMouseButton(down: true, nx: nx, ny: ny, button: button)
        Task { @MainActor [weak self] in
            try? await Task.sleep(for: .milliseconds(28))
            self?.sendMouseButton(down: false, nx: nx, ny: ny, button: button)
        }
    }

    func sendMouseWheel(deltaX: Double, deltaY: Double) {
        guard !viewOnly else { return }
        sendControl(["type": "mouse_wheel", "deltaX": deltaX, "deltaY": deltaY])
    }

    func sendKeyTap(code: String) {
        guard !viewOnly else { return }
        sendControl(["type": "key_down", "code": code])
        sendControl(["type": "key_up", "code": code])
    }

    func sendKeyCombo(_ codes: [String]) {
        guard !viewOnly, !codes.isEmpty else { return }
        for c in codes {
            sendControl(["type": "key_down", "code": c])
        }
        for c in codes.reversed() {
            sendControl(["type": "key_up", "code": c])
        }
    }

    func sendTypedCharacter(_ ch: Character) {
        guard !viewOnly else { return }
        if ch == "\n" {
            sendKeyTap(code: "Enter")
            return
        }
        if ch == "\t" {
            sendKeyTap(code: "Tab")
            return
        }
        if ch == " " {
            sendKeyTap(code: "Space")
            return
        }
        let s = String(ch)
        let upper = s.uppercased()
        if let ascii = upper.unicodeScalars.first?.value {
            if ascii >= 65 && ascii <= 90 {
                let needsShift = s == upper
                if needsShift {
                    sendKeyCombo(["ShiftLeft", "Key\(upper)"])
                } else {
                    sendKeyTap(code: "Key\(upper)")
                }
                return
            }
            if ascii >= 48 && ascii <= 57 {
                sendKeyTap(code: "Digit\(s)")
                return
            }
        }
        // Caratteri speciali e simboli (es. @, /, :, -, ., _, accentate): invio via clipboard_set + Ctrl+V fallback pulito
        switch s {
        case ".": sendKeyTap(code: "Period")
        case ",": sendKeyTap(code: "Comma")
        case "-": sendKeyTap(code: "Minus")
        case "/": sendKeyTap(code: "Slash")
        case ";": sendKeyTap(code: "Semicolon")
        default:
            sendControl(["type": "clipboard_paste", "text": s])
        }
    }

    // MARK: - Signaling Loop

    private func receiveLoop(task: URLSessionWebSocketTask) async {
        while !Task.isCancelled {
            do {
                let message = try await task.receive()
                let text: String
                switch message {
                case .string(let s): text = s
                case .data(let d): text = String(data: d, encoding: .utf8) ?? ""
                @unknown default: continue
                }
                await handleSignalingText(text)
            } catch {
                if !Task.isCancelled && isConnected {
                    if !triggerAutoReconnect(reason: "Rete interrotta") {
                        failAndClose("Connessione al server di signaling interrotta.", codice: "signaling-interrotto", errore: error)
                    }
                }
                break
            }
        }
    }

    private func handleSignalingText(_ text: String) async {
        guard let data = text.data(using: .utf8),
              let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let type = json["type"] as? String
        else { return }

        switch type {
        case "host_offline":
            failAndClose("Nessun PC online con questo ID VeroDesk.", codice: "host-non-online", livello: .avviso)

        case "peer_ready", "peer_joined":
            let viewerId = KeychainStore.loadOrCreateViewerID()
            sendWS([
                "type": "auth",
                "pin": activePin,
                "viewerId": viewerId,
                "viewerName": requesterName,
                "requesterName": requesterName,
                "requesterAuthenticated": requesterName != "VeroDesk iOS",
            ])

        case "auth_pending":
            currentStep = .signal
            isPendingConsent = true
            overlayTitle = "In attesa di autorizzazione"
            overlaySubtitle = (json["reason"] as? String) ?? "Conferma la richiesta sul PC remoto..."
            stallTask?.cancel()
            showStallRetry = false

        case "auth_fail":
            isPendingConsent = false
            failAndClose((json["reason"] as? String) ?? "PIN non corretto o accesso rifiutato.", isAuthFailure: true)

        case "auth_ok":
            isPendingConsent = false
            hostName = (json["hostName"] as? String) ?? "PC Remoto"
            remoteOS = ((json["os"] as? String) ?? "").lowercased()
            viewOnly = (json["mode"] as? String) == "view_only"
            hostAccessibilityMissing = (json["accessibilityMissing"] as? Bool) ?? false
            if let w = json["width"] as? Int, let h = json["height"] as? Int, w > 0, h > 0 {
                resolutionText = "\(w)×\(h)"
            }
            let encoder = (json["encoder"] as? String) ?? "H.264"
            let fps = (json["fps"] as? Int) ?? 60
            currentStep = .crypto
            overlayTitle = "Crittografia end-to-end in corso"
            overlaySubtitle = "\(hostName) · \(VeroCodeFormatter.format(activeCode)) · \(encoder) @ \(fps) fps"
            armStallWatchdog()
            await startPeerConnection()

        case "answer":
            if let sdp = json["sdp"] as? String, let pc = peerConnection {
                let desc = RTCSessionDescription(type: .answer, sdp: sdp)
                do {
                    try await pc.setRemoteDescription(desc)
                    hasRemoteDescription = true
                    let queued = pendingRemoteCandidates
                    pendingRemoteCandidates = []
                    for cand in queued {
                        try? await pc.add(cand)
                    }
                } catch {
                    failAndClose("Errore SDP risposta host: \(error.localizedDescription)", codice: "negoziazione-fallita", errore: error)
                }
            }

        case "ice":
            if let cand = json["candidate"] as? [String: Any],
               let sdp = cand["candidate"] as? String,
               !sdp.isEmpty {
                let sdpMLineIndex = Int32((cand["sdpMLineIndex"] as? Int) ?? (cand["sdpMLineIndex"] as? NSNumber)?.intValue ?? 0)
                let sdpMid = cand["sdpMid"] as? String
                let ice = RTCIceCandidate(sdp: sdp, sdpMLineIndex: sdpMLineIndex, sdpMid: sdpMid)
                if hasRemoteDescription, let pc = peerConnection {
                    try? await pc.add(ice)
                } else {
                    pendingRemoteCandidates.append(ice)
                }
            }

        case "peer_left", "bye":
            if sessionStartDate != nil {
                disconnect(emitSummary: true)
            } else {
                failAndClose((json["reason"] as? String) ?? "L'host ha chiuso la sessione.", codice: "chiuso-dall-host", livello: .avviso)
            }

        default:
            break
        }
    }

    private func resolveIceServers() async -> [RTCIceServer] {
        let fallback: [RTCIceServer] = [
            RTCIceServer(urlStrings: [
                "stun:stun.cloudflare.com:3478",
                "stun:stun.l.google.com:19302",
            ])
        ]
        var req = URLRequest(url: URL(string: "https://desk.verotek.io/api/ice-servers")!)
        req.timeoutInterval = 2.5
        req.cachePolicy = .reloadIgnoringLocalCacheData
        do {
            let (data, resp) = try await URLSession.shared.data(for: req)
            guard let http = resp as? HTTPURLResponse, http.statusCode == 200,
                  let obj = try JSONSerialization.jsonObject(with: data) as? [String: Any],
                  let arr = obj["iceServers"] as? [[String: Any]]
            else {
                Diagnostica.segnala(.avviso, "server-ice-non-disponibili")
                return fallback
            }

            var parsed: [RTCIceServer] = []
            for item in arr {
                let urls: [String]
                if let list = item["urls"] as? [String] {
                    urls = list
                } else if let single = item["urls"] as? String {
                    urls = [single]
                } else {
                    continue
                }
                let username = item["username"] as? String
                let credential = item["credential"] as? String
                parsed.append(RTCIceServer(urlStrings: urls, username: username, credential: credential))
            }
            return parsed.isEmpty ? fallback : parsed
        } catch {
            Diagnostica.segnala(.avviso, "server-ice-non-disponibili", ["codice_errore": .testo(Diagnostica.codiceErrore(error))])
            return fallback
        }
    }

    private func startPeerConnection() async {
        hasRemoteDescription = false
        pendingRemoteCandidates = []
        let config = RTCConfiguration()
        config.iceServers = await resolveIceServers()
        config.sdpSemantics = .unifiedPlan
        config.continualGatheringPolicy = .gatherContinually

        let constraints = RTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
        guard let pc = Self.factory.peerConnection(with: config, constraints: constraints, delegate: self) else {
            failAndClose("Impossibile inizializzare il motore WebRTC.", codice: "motore-non-avviato")
            return
        }
        self.peerConnection = pc

        let initTransceiver = RTCRtpTransceiverInit()
        initTransceiver.direction = .recvOnly
        pc.addTransceiver(of: .video, init: initTransceiver)

        let ctrlCfg = RTCDataChannelConfiguration()
        ctrlCfg.isOrdered = true
        if let ctrl = pc.dataChannel(forLabel: "control", configuration: ctrlCfg) {
            ctrl.delegate = self
            self.controlChannel = ctrl
        }

        let mouseCfg = RTCDataChannelConfiguration()
        mouseCfg.isOrdered = false
        mouseCfg.maxRetransmits = 0
        if let mch = pc.dataChannel(forLabel: "mouse", configuration: mouseCfg) {
            mch.delegate = self
            self.mouseChannel = mch
        }

        do {
            let offer = try await pc.offer(for: constraints)
            try await pc.setLocalDescription(offer)
            sendWS(["type": "offer", "sdp": offer.sdp])
        } catch {
            failAndClose("Negoziazione WebRTC fallita: \(error.localizedDescription)", codice: "negoziazione-fallita", errore: error)
            return
        }

        startStatsLoop()
    }

    private func startStatsLoop() {
        statsTask?.cancel()
        statsTask = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(1))
                guard let self, let pc = self.peerConnection else { break }
                let report = await pc.statistics()
                for (_, stat) in report.statistics {
                    if stat.type == "inbound-rtp", (stat.values["kind"] as? String) == "video" {
                        if let w = stat.values["frameWidth"] as? NSNumber,
                           let h = stat.values["frameHeight"] as? NSNumber,
                           w.intValue > 0, h.intValue > 0 {
                            let nextRes = "\(w.intValue)×\(h.intValue)"
                            if self.resolutionText != nextRes { self.resolutionText = nextRes }
                        }
                        if let fps = stat.values["framesPerSecond"] as? NSNumber {
                            let nextFps = "\(Int(fps.doubleValue.rounded())) fps"
                            if self.fpsText != nextFps { self.fpsText = nextFps }
                        }
                        if let decoded = stat.values["framesDecoded"] as? NSNumber,
                           decoded.intValue > 0,
                           self.isWaitingForFirstFrame {
                            self.markFirstFrameRendered()
                        }
                    } else if stat.type == "candidate-pair",
                              (stat.values["state"] as? String) == "succeeded",
                              let rtt = stat.values["currentRoundTripTime"] as? NSNumber {
                        let ms = Int((rtt.doubleValue * 1000).rounded())
                        let nextRtt = "\(ms) ms"
                        if self.rttText != nextRtt { self.rttText = nextRtt }
                        self.rttSamples.append(ms)
                    }
                }
            }
        }
    }

    private func armStallWatchdog() {
        stallTask?.cancel()
        stallTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(10))
            guard let self, !Task.isCancelled, self.isWaitingForFirstFrame, self.isConnected else { return }
            self.overlayTitle = "Attesa fotogramma dall'host"
            self.overlaySubtitle = "L'encoder hardware dell'host sta impiegando più tempo del previsto."
            self.showStallRetry = true
            Diagnostica.segnala(.errore, "video-non-arrivato", ["fase": .testo("\(self.currentStep)")])
        }
    }

    /// Con `codice` la chiusura va anche al registro errori: mai `reason`, che può arrivare dall'host.
    private func failAndClose(_ reason: String, codice: String? = nil, livello: Diagnostica.Livello = .errore, errore: Error? = nil, isAuthFailure: Bool = false) {
        if let codice {
            var d: [String: Diagnostica.Valore] = ["fase": .testo("\(currentStep)")]
            if let errore { d["codice_errore"] = .testo(Diagnostica.codiceErrore(errore)) }
            Diagnostica.segnala(livello, codice, d)
        }
        errorMessage = reason
        disconnect(emitSummary: false, userInitiated: isAuthFailure)
        onConnectionError?(reason)
    }

    private func sendWS(_ dict: [String: Any]) {
        guard let ws = wsTask,
              let data = try? JSONSerialization.data(withJSONObject: dict),
              let text = String(data: data, encoding: .utf8)
        else { return }
        Task {
            try? await ws.send(.string(text))
        }
    }

    private func sendControl(_ dict: [String: Any]) {
        guard let ch = controlChannel, ch.readyState == .open else { return }
        sendJSON(dict, on: ch)
    }

    private func sendJSON(_ dict: [String: Any], on channel: RTCDataChannel) {
        guard let data = try? JSONSerialization.data(withJSONObject: dict) else { return }
        channel.sendData(RTCDataBuffer(data: data, isBinary: false))
    }

    private func clamp01(_ v: Double) -> Double {
        min(1.0, max(0.0, v))
    }
}

// MARK: - RTCPeerConnectionDelegate
extension WebRTCClient: RTCPeerConnectionDelegate {
    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didChange stateChanged: RTCSignalingState) {}

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didAdd stream: RTCMediaStream) {
        if let track = stream.videoTracks.first {
            let box = SendableVideoTrack(track: track)
            Task { @MainActor [weak self] in
                self?.videoTrack = box.track
                if self?.isWaitingForFirstFrame == true {
                    self?.currentStep = .video
                    self?.overlayTitle = "Decodifica flusso H.264"
                    self?.overlaySubtitle = "Canale DTLS/SRTP attivo · Caricamento primo fotogramma..."
                }
            }
        }
    }

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didRemove stream: RTCMediaStream) {}
    nonisolated func peerConnectionShouldNegotiate(_ peerConnection: RTCPeerConnection) {}

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didChange newState: RTCIceConnectionState) {
        Task { @MainActor [weak self] in
            guard let self else { return }
            switch newState {
            case .checking:
                if self.isWaitingForFirstFrame {
                    self.currentStep = .crypto
                    self.overlayTitle = "Crittografia end-to-end in corso"
                    self.overlaySubtitle = "Scambio chiavi DTLS 1.3 / SRTP punto-a-punto..."
                }
            case .connected, .completed:
                self.disconnectGraceTask?.cancel()
                self.disconnectGraceTask = nil
                if self.isWaitingForFirstFrame {
                    self.currentStep = .channel
                    self.overlayTitle = "Canale sicuro stabilito"
                    self.overlaySubtitle = "Avvio flusso video hardware H.264..."
                }
            case .disconnected:
                guard self.isConnected else { return }
                self.disconnectGraceTask?.cancel()
                self.disconnectGraceTask = Task { [weak self] in
                    try? await Task.sleep(for: .seconds(5))
                    guard let self, !Task.isCancelled, self.isConnected else { return }
                    let st = self.peerConnection?.iceConnectionState
                    if st == .disconnected || st == .failed || st == .closed {
                        if self.sessionStartDate != nil {
                            if !self.triggerAutoReconnect(reason: "Cambio rete o segnale perso") {
                                Diagnostica.segnala(.errore, "collegamento-caduto")
                                self.disconnect(emitSummary: true, userInitiated: false)
                            }
                        } else {
                            self.failAndClose("Connessione P2P interrotta.", codice: "p2p-non-riuscito")
                        }
                    }
                }
            case .failed, .closed:
                self.disconnectGraceTask?.cancel()
                self.disconnectGraceTask = nil
                if self.isConnected {
                    if self.sessionStartDate != nil {
                        if !self.triggerAutoReconnect(reason: "Canale P2P interrotto") {
                            Diagnostica.segnala(.errore, "collegamento-caduto")
                            self.disconnect(emitSummary: true, userInitiated: false)
                        }
                    } else {
                        self.failAndClose("Connessione P2P non riuscita (NAT/Firewall).", codice: "p2p-non-riuscito")
                    }
                }
            default:
                break
            }
        }
    }

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didChange newState: RTCIceGatheringState) {}

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didGenerate candidate: RTCIceCandidate) {
        let box = SendableJSON(dict: [
            "type": "ice",
            "candidate": [
                "candidate": candidate.sdp,
                "sdpMid": candidate.sdpMid ?? "",
                "sdpMLineIndex": Int(candidate.sdpMLineIndex),
            ],
        ])
        Task { @MainActor [weak self] in
            self?.sendWS(box.dict)
        }
    }

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didRemove candidates: [RTCIceCandidate]) {}
    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didOpen dataChannel: RTCDataChannel) {}

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didAdd rtpReceiver: RTCRtpReceiver, streams mediaStreams: [RTCMediaStream]) {
        if let track = rtpReceiver.track as? RTCVideoTrack {
            let box = SendableVideoTrack(track: track)
            Task { @MainActor [weak self] in
                self?.videoTrack = box.track
                if self?.isWaitingForFirstFrame == true {
                    self?.currentStep = .video
                    self?.overlayTitle = "Decodifica flusso H.264"
                    self?.overlaySubtitle = "Canale DTLS/SRTP attivo · Caricamento primo fotogramma..."
                }
            }
        }
    }

    nonisolated func peerConnection(_ peerConnection: RTCPeerConnection, didStartReceivingOn transceiver: RTCRtpTransceiver) {
        if let track = transceiver.receiver.track as? RTCVideoTrack {
            let box = SendableVideoTrack(track: track)
            Task { @MainActor [weak self] in
                self?.videoTrack = box.track
                if self?.isWaitingForFirstFrame == true {
                    self?.currentStep = .video
                    self?.overlayTitle = "Decodifica flusso H.264"
                    self?.overlaySubtitle = "Canale DTLS/SRTP attivo · Caricamento primo fotogramma..."
                }
            }
        }
    }
}

// MARK: - RTCDataChannelDelegate
extension WebRTCClient: RTCDataChannelDelegate {
    nonisolated func dataChannelDidChangeState(_ dataChannel: RTCDataChannel) {
        let label = dataChannel.label
        let state = dataChannel.readyState
        if label == "control" && state == .open {
            Task { @MainActor [weak self] in
                guard let self else { return }
                if self.isWaitingForFirstFrame {
                    self.currentStep = .video
                    self.overlayTitle = "Decodifica flusso H.264"
                    self.overlaySubtitle = "Canale controllo attivo · Attesa primo fotogramma..."
                }
            }
        }
    }

    nonisolated func dataChannel(_ dataChannel: RTCDataChannel, didReceiveMessageWith buffer: RTCDataBuffer) {
        guard !buffer.isBinary else { return }
        let data = buffer.data
        guard let raw = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let msgType = raw["type"] as? String
        else { return }

        if msgType == "health", let decoded = try? JSONDecoder().decode(RemoteHealth.self, from: data) {
            Task { @MainActor [weak self] in
                self?.health = decoded
            }
        } else if msgType == "events_list", let decoded = try? JSONDecoder().decode(RemoteEventsReport.self, from: data) {
            Task { @MainActor [weak self] in
                self?.eventsReport = decoded
                self?.isLoadingEvents = false
            }
        } else if msgType == "action_result" {
            let ok = (raw["ok"] as? Bool) ?? false
            let msg = (raw["message"] as? String) ?? (ok ? "Azione eseguita." : "Azione non riuscita.")
            Task { @MainActor [weak self] in
                self?.lastActionOk = ok
                self?.lastActionMessage = msg
            }
        } else if msgType == "monitors", let list = raw["monitors"] as? [[String: Any]] {
            let parsed = list.compactMap { m -> RemoteMonitor? in
                guard let idx = m["index"] as? Int else { return nil }
                return RemoteMonitor(
                    index: idx,
                    name: (m["name"] as? String) ?? "Schermo \(idx + 1)",
                    width: (m["width"] as? Int) ?? 0,
                    height: (m["height"] as? Int) ?? 0
                )
            }
            let active = (raw["active"] as? Int) ?? 0
            Task { @MainActor [weak self] in
                self?.monitors = parsed
                self?.activeMonitor = active
            }
        } else if msgType == "privacy_status" {
            let enabled = (raw["enabled"] as? Bool) ?? false
            Task { @MainActor [weak self] in
                self?.privacyScreenActive = enabled
            }
        } else if msgType == "clipboard_update", let text = raw["text"] as? String, !text.isEmpty {
            Task { @MainActor [weak self] in
                UIPasteboard.general.string = text
                self?.lastSyncedPasteboardChangeCount = UIPasteboard.general.changeCount
            }
        } else if msgType == "cursor_state", let textInput = raw["textInput"] as? Bool {
            Task { @MainActor [weak self] in
                self?.onRemoteTextInputChanged?(textInput)
            }
        } else if msgType == "capture_status", let state = raw["state"] as? String, state != "streaming" {
            let detail = (raw["detail"] as? String) ?? ""
            let enc = (raw["encoder"] as? String) ?? "auto"
            Task { @MainActor [weak self] in
                guard let self, self.isWaitingForFirstFrame else { return }
                self.overlaySubtitle = detail.isEmpty ? "Riavvio cattura host (\(enc))..." : "Host (\(enc)): \(detail)"
            }
        }
    }
}
