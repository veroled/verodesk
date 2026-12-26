import SwiftUI
import UIKit
import VeroLEDUI

/// Calcolo puro dello spostamento cursore dalla fascia trackpad sopra la tastiera iOS.
enum KeyboardTrackpadMath {
    static func applyDelta(
        current: CGPoint,
        delta: CGSize,
        viewportSize: CGSize,
        videoSize: CGSize,
        zoomScale: CGFloat
    ) -> CGPoint {
        guard viewportSize.width > 1, viewportSize.height > 1 else { return current }
        let vw = videoSize.width > 0 ? videoSize.width : viewportSize.width
        let vh = videoSize.height > 0 ? videoSize.height : viewportSize.height
        let vAspect = vw / vh
        let bAspect = viewportSize.width / viewportSize.height
        let rW = vAspect > bAspect ? viewportSize.width : viewportSize.height * vAspect
        let rH = vAspect > bAspect ? viewportSize.width / vAspect : viewportSize.height

        let effW = max(1, rW * max(1.0, zoomScale))
        let effH = max(1, rH * max(1.0, zoomScale))
        let gain: CGFloat = 1.35
        let nx = min(1, max(0, current.x + (delta.width * gain) / effW))
        let ny = min(1, max(0, current.y + (delta.height * gain) / effH))
        return CGPoint(x: nx, y: ny)
    }
}

struct SessionView: View {
    @Bindable var store: AppStore
    @Environment(\.vero) private var vero

    @State private var touchMode: TouchControlMode = .trackpad
    @State private var quality: SessionQuality = .balanced
    @State private var cursorNormalized = CGPoint(x: 0.5, y: 0.5)
    @State private var videoSize = CGSize(width: 1920, height: 1080)
    @State private var zoomScale: CGFloat = 1.0
    @State private var panOffset: CGSize = .zero
    @State private var viewportSize: CGSize = .zero
    @State private var didAutoZoomForTyping = false
    @State private var preTypingZoomScale: CGFloat = 1.0
    @State private var preTypingPanOffset: CGSize = .zero

    @State private var showHealthSheet = false
    @State private var showKeyboardBar = false
    @State private var keyboardOpenedByAutoDetect = false
    @State private var keyboardText = "\u{200B}"
    @State private var isPointerActive = false
    @State private var clickPulseCounter = 0
    @State private var dismissedAxWarning = false
    @State private var snapshotProxy = VideoSnapshotProxy()
    @State private var toastMessage: String?
    @State private var kbTrackpadLastPoint: CGPoint?
    @State private var kbTrackpadDidMove = false
    @State private var kbTrackpadActive = false
    @FocusState private var keyboardFocused: Bool

    private static let kbSentinel = "\u{200B}"
    private let hapticLight = UIImpactFeedbackGenerator(style: .light)

    @State private var logoLit: Bool = false
    private var l10n: L10n { L10n(lang: store.language) }

    var body: some View {
        VStack(spacing: 0) {
            dockedTopBar
                .zIndex(100)

            if store.rtc.hostAccessibilityMissing && !dismissedAxWarning && !store.rtc.isWaitingForFirstFrame {
                accessibilityWarningBar
                    .zIndex(95)
            }

            ZStack {
                Color.black

                GeometryReader { geo in
                    ZStack {
                        MetalVideoCanvas(
                            track: store.rtc.videoTrack,
                            snapshotProxy: snapshotProxy,
                            onFirstFrame: { store.rtc.markFirstFrameRendered() },
                            onVideoSize: { size in videoSize = size }
                        )
                        .scaleEffect(zoomScale)
                        .offset(panOffset)
                        .allowsHitTesting(false)

                        RemoteTouchSurface(
                            mode: touchMode,
                            videoSize: videoSize,
                            viewOnly: store.rtc.viewOnly,
                            cursorNormalized: $cursorNormalized,
                            zoomScale: $zoomScale,
                            panOffset: $panOffset,
                            isPointerActive: $isPointerActive,
                            clickPulseCounter: $clickPulseCounter,
                            onMouseMove: { x, y in store.rtc.sendMouseMove(nx: x, ny: y) },
                            onMouseClick: { x, y, btn in store.rtc.sendMouseClick(nx: x, ny: y, button: btn) },
                            onMouseDown: { x, y, btn in store.rtc.sendMouseButton(down: true, nx: x, ny: y, button: btn) },
                            onMouseUp: { x, y, btn in store.rtc.sendMouseButton(down: false, nx: x, ny: y, button: btn) },
                            onWheel: { dx, dy in store.rtc.sendMouseWheel(deltaX: dx, deltaY: dy) }
                        )

                        if touchMode == .trackpad && !store.rtc.viewOnly && !store.rtc.isWaitingForFirstFrame {
                            cursorReticle(in: geo.size)
                                .opacity(isPointerActive ? 0.96 : 0.72)
                                .animation(.easeOut(duration: 0.22), value: isPointerActive)
                        }
                    }
                    .frame(width: geo.size.width, height: geo.size.height)
                    .clipped()
                    .contentShape(Rectangle())
                    .onAppear {
                        viewportSize = geo.size
                    }
                    .onChange(of: geo.size) { _, newSize in
                        viewportSize = newSize
                        if didAutoZoomForTyping && showKeyboardBar {
                            applyAutoZoomToCursor(in: newSize, animated: true)
                        }
                    }
                }

                if store.rtc.isWaitingForFirstFrame {
                    vc7IgnitionOverlay
                        .transition(.opacity)
                }

                if let toast = toastMessage {
                    VStack {
                        Text(toast)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(.white)
                            .padding(.horizontal, 14)
                            .padding(.vertical, 8)
                            .vdLiquidGlass(in: Capsule())
                            .padding(.top, 12)
                        Spacer()
                    }
                    .transition(.opacity)
                    .allowsHitTesting(false)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .clipped()
            .contentShape(Rectangle())
            .zIndex(1)

            if showKeyboardBar && !store.rtc.viewOnly {
                mobileKeyboardToolbar
                    .zIndex(100)
            }
        }
        .background(Color.black.ignoresSafeArea())
        .preferredColorScheme(.dark)
        .statusBarHidden(true)
        .sheet(isPresented: $showHealthSheet) {
            HealthSheetView(
                rtc: store.rtc,
                onDisplayOffAndDisconnect: {
                    store.rtc.sendSystemAction(.displayOff)
                    showToast("Monitor remoto in standby · Chiusura sessione…")
                    Task { @MainActor in
                        try? await Task.sleep(for: .milliseconds(420))
                        store.rtc.disconnect(emitSummary: true)
                    }
                }
            )
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
        }
        .onAppear {
            dismissedAxWarning = false
            store.rtc.onRemoteTextInputChanged = { isText in
                guard !store.rtc.viewOnly else { return }
                if isText {
                    openKeyboard(autoDetected: true)
                } else if showKeyboardBar && keyboardOpenedByAutoDetect {
                    closeKeyboard()
                }
            }
        }
        .onDisappear {
            store.rtc.onRemoteTextInputChanged = nil
        }
    }

    private func openKeyboard(autoDetected: Bool) {
        keyboardText = Self.kbSentinel
        if !didAutoZoomForTyping {
            preTypingZoomScale = zoomScale
            preTypingPanOffset = panOffset
            didAutoZoomForTyping = true
        }
        if !showKeyboardBar {
            keyboardOpenedByAutoDetect = autoDetected
            showKeyboardBar = true
        } else if !autoDetected {
            keyboardOpenedByAutoDetect = false
        }
        applyAutoZoomToCursor(in: viewportSize, animated: true)
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(75))
            if showKeyboardBar {
                keyboardFocused = true
            }
        }
    }

    private func closeKeyboard() {
        keyboardFocused = false
        showKeyboardBar = false
        keyboardOpenedByAutoDetect = false
        keyboardText = Self.kbSentinel
        restoreAutoZoomIfNeeded()
    }

    private func keepCursorVisibleInViewport(_ cursor: CGPoint, in size: CGSize) {
        guard zoomScale > 1.05, size.width > 10, size.height > 10 else { return }
        let vw = videoSize.width > 0 ? videoSize.width : size.width
        let vh = videoSize.height > 0 ? videoSize.height : size.height
        let vAspect = vw / vh
        let bAspect = size.width / size.height
        let rW = vAspect > bAspect ? size.width : size.height * vAspect
        let rH = vAspect > bAspect ? size.width / vAspect : size.height
        let baseRect = CGRect(x: (size.width - rW) / 2, y: (size.height - rH) / 2, width: rW, height: rH)
        let cx = size.width / 2
        let cy = size.height / 2
        let screenX = (baseRect.minX + cursor.x * rW - cx) * zoomScale + cx + panOffset.width
        let screenY = (baseRect.minY + cursor.y * rH - cy) * zoomScale + cy + panOffset.height
        let marginX = size.width * 0.14
        let marginY = size.height * 0.14
        var nextPan = panOffset
        if screenX < marginX {
            nextPan.width += (marginX - screenX)
        } else if screenX > size.width - marginX {
            nextPan.width -= (screenX - (size.width - marginX))
        }
        if screenY < marginY {
            nextPan.height += (marginY - screenY)
        } else if screenY > size.height - marginY {
            nextPan.height -= (screenY - (size.height - marginY))
        }
        panOffset = RemoteTouchSurface.clampedPanOffset(
            nextPan,
            scale: zoomScale,
            baseVideoRect: baseRect,
            in: CGRect(origin: .zero, size: size)
        )
    }

    private func applyAutoZoomToCursor(in size: CGSize, animated: Bool) {
        guard size.width > 10, size.height > 10 else { return }
        let targetZoom = min(RemoteTouchSurface.maxZoomScale, max(zoomScale, 2.6))
        let vw = videoSize.width > 0 ? videoSize.width : size.width
        let vh = videoSize.height > 0 ? videoSize.height : size.height
        let vAspect = vw / vh
        let bAspect = size.width / size.height
        let rW = vAspect > bAspect ? size.width : size.height * vAspect
        let rH = vAspect > bAspect ? size.width / vAspect : size.height
        let ox = (size.width - rW) / 2
        let oy = (size.height - rH) / 2

        let baseX = ox + cursorNormalized.x * rW
        let baseY = oy + cursorNormalized.y * rH
        let cx = size.width / 2
        let cy = size.height / 2

        // Centra il punto di scrittura orizzontalmente e al 44% dell'area visibile sopra la tastiera
        let targetScreenX = size.width * 0.5
        let targetScreenY = size.height * 0.44
        let rawPanW = targetScreenX - cx - (baseX - cx) * targetZoom
        let rawPanH = targetScreenY - cy - (baseY - cy) * targetZoom

        let maxX = max(0, (rW * targetZoom - size.width) / 2 + 24)
        let maxY = max(0, (rH * targetZoom - size.height) / 2 + 24)
        let clampedPan = CGSize(
            width: min(maxX, max(-maxX, rawPanW)),
            height: min(maxY, max(-maxY, rawPanH))
        )

        if animated {
            withAnimation(.spring(response: 0.34, dampingFraction: 0.86)) {
                zoomScale = targetZoom
                panOffset = clampedPan
            }
        } else {
            zoomScale = targetZoom
            panOffset = clampedPan
        }
    }

    private func restoreAutoZoomIfNeeded() {
        guard didAutoZoomForTyping else { return }
        didAutoZoomForTyping = false
        let targetZoom = preTypingZoomScale
        let targetPan = preTypingPanOffset
        withAnimation(.spring(response: 0.36, dampingFraction: 0.88)) {
            zoomScale = targetZoom
            panOffset = targetPan
        }
    }

    private var accessibilityWarningBar: some View {
        HStack(spacing: 8) {
            Image(systemName: "exclamationmark.triangle.fill")
                .font(.caption.weight(.semibold))
                .foregroundStyle(vero.warn)
            Text("Accessibilità macOS disattivata sul Mac: abilita VeroDesk Host in Impostazioni → Privacy → Accessibilità per cliccare.")
                .font(.caption2)
                .foregroundStyle(.white)
                .frame(maxWidth: .infinity, alignment: .leading)
            Button {
                dismissedAxWarning = true
            } label: {
                Image(systemName: "xmark")
                    .font(.caption2.weight(.bold))
                    .foregroundStyle(.secondary)
                    .frame(width: 28, height: 28)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        .background(vero.warn.opacity(0.18))
    }

    private var dockedTopBar: some View {
        HStack(spacing: 8) {
            HStack(spacing: 6) {
                Circle()
                    .fill(store.rtc.isAutoReconnecting ? vero.warn : vero.ok)
                    .frame(width: 7, height: 7)
                Text(store.rtc.hostName)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(.white)
                    .lineLimit(1)
                    .truncationMode(.tail)
                if zoomScale <= 1.05 {
                    Text(store.rtc.fpsText)
                        .font(.system(.caption2, design: .monospaced))
                        .monospacedDigit()
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .fixedSize(horizontal: true, vertical: false)
                    Text(store.rtc.rttText)
                        .font(.system(.caption2, design: .monospaced))
                        .monospacedDigit()
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .fixedSize(horizontal: true, vertical: false)
                }
            }
            .padding(.horizontal, 10)
            .frame(minHeight: 36)
            .vdLiquidGlass(in: Capsule())
            .layoutPriority(0)

            Spacer(minLength: 4)

            VDGlassGroup(spacing: 6) {
                HStack(spacing: 6) {
                    if zoomScale > 1.05 {
                        Button {
                            withAnimation(.snappy) {
                                zoomScale = 1.0
                                panOffset = .zero
                            }
                        } label: {
                            Text("\(String(format: "%.1f×", zoomScale))")
                                .font(.caption2.weight(.semibold))
                                .monospacedDigit()
                                .lineLimit(1)
                                .fixedSize(horizontal: true, vertical: false)
                                .padding(.horizontal, 10)
                                .frame(minHeight: 36)
                                .vdLiquidGlass(in: Capsule(), interactive: true)
                                .contentShape(Capsule())
                        }
                        .buttonStyle(.plain)
                    }

                    if !store.rtc.viewOnly {
                        Button {
                            touchMode = (touchMode == .trackpad) ? .direct : .trackpad
                        } label: {
                            Image(systemName: touchMode.iconName)
                                .symbolRenderingMode(.hierarchical)
                                .font(.subheadline.weight(.semibold))
                                .frame(width: 36, height: 36)
                                .vdLiquidGlass(in: Circle(), interactive: true)
                                .contentShape(Circle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel("Modalità \(touchMode.label)")

                        Button {
                            if showKeyboardBar {
                                closeKeyboard()
                            } else {
                                openKeyboard(autoDetected: false)
                            }
                        } label: {
                            Image(systemName: "keyboard")
                                .symbolRenderingMode(.hierarchical)
                                .font(.subheadline.weight(.semibold))
                                .frame(width: 36, height: 36)
                                .vdLiquidGlass(in: Circle(), interactive: true, tint: showKeyboardBar ? vero.azione : nil)
                                .contentShape(Circle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel("Tastiera remota")
                    }

                    Button {
                        showHealthSheet = true
                    } label: {
                        HStack(spacing: 4) {
                            Circle()
                                .fill(healthColor)
                                .frame(width: 7, height: 7)
                            if let h = store.rtc.health {
                                Text("\(Int(h.cpuPercent.rounded()))%")
                                    .font(.system(.caption2, design: .monospaced))
                                    .monospacedDigit()
                                    .lineLimit(1)
                                    .fixedSize(horizontal: true, vertical: false)
                            } else {
                                Image(systemName: "cpu")
                                    .font(.caption2)
                            }
                        }
                        .padding(.horizontal, 10)
                        .frame(minHeight: 36)
                        .vdLiquidGlass(in: Capsule(), interactive: true)
                        .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Salute PC remoto")

                    Menu {
                        if store.rtc.monitors.count > 1 {
                            Section("Monitor del PC") {
                                ForEach(store.rtc.monitors) { m in
                                    Button {
                                        store.rtc.selectMonitor(m.index)
                                        showToast("Passaggio a \(m.name)")
                                    } label: {
                                        Label(m.label, systemImage: store.rtc.activeMonitor == m.index ? "checkmark" : "display")
                                    }
                                }
                            }
                        }
                        ForEach(SessionQuality.allCases) { q in
                            Button {
                                quality = q
                                store.rtc.setQuality(q)
                            } label: {
                                Label(q.label, systemImage: quality == q ? "checkmark" : "")
                            }
                        }
                        Divider()
                        Button {
                            if let img = snapshotProxy.captureImage() {
                                UIPasteboard.general.image = img
                                showToast("Screenshot copiato negli appunti")
                            } else {
                                showToast("Attendi il video prima di scattare lo screenshot")
                            }
                        } label: {
                            Label("Screenshot negli appunti", systemImage: "camera.viewfinder")
                        }
                        if !store.rtc.viewOnly {
                            Button {
                                let next = !store.rtc.privacyScreenActive
                                store.rtc.setPrivacyScreen(next)
                                showToast(next ? "Schermo privacy attivato" : "Schermo privacy disattivato")
                            } label: {
                                Label(
                                    store.rtc.privacyScreenActive ? "Disattiva schermo privacy" : "Attiva schermo privacy",
                                    systemImage: store.rtc.privacyScreenActive ? "eye" : "eye.slash"
                                )
                            }
                            Button {
                                store.rtc.sendSystemAction(.displayOff)
                                showToast("Monitor remoto in standby DPMS")
                            } label: {
                                Label("Spegni monitor remoto", systemImage: "display.trianglebadge.exclamationmark")
                            }
                        }
                        Divider()
                        Button {
                            if let clip = UIPasteboard.general.string, !clip.isEmpty {
                                store.rtc.sendClipboard(clip)
                                showToast("Appunti inviati al PC remoto")
                            }
                        } label: {
                            Label("Invia appunti iPhone al PC", systemImage: "doc.on.clipboard")
                        }
                    } label: {
                        Image(systemName: "slider.horizontal.3")
                            .font(.subheadline.weight(.semibold))
                            .frame(width: 36, height: 36)
                            .vdLiquidGlass(in: Circle(), interactive: true)
                            .contentShape(Circle())
                    }
                    .accessibilityLabel("Qualità e appunti")

                    Button {
                        store.rtc.disconnect(emitSummary: true, userInitiated: true)
                    } label: {
                        Image(systemName: "xmark")
                            .font(.subheadline.weight(.bold))
                            .foregroundStyle(.white)
                            .frame(width: 36, height: 36)
                            .vdLiquidGlass(in: Circle(), interactive: true, tint: vero.alarm)
                            .contentShape(Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Disconnetti")
                }
            }
            .fixedSize(horizontal: true, vertical: false)
            .layoutPriority(1)
            .foregroundStyle(.white)
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 8)
        .frame(minHeight: 52)
        .background(Color.black.ignoresSafeArea(edges: .top))
    }

    private var healthColor: Color {
        switch store.rtc.health?.status {
        case "critical": return vero.alarm
        case "warn": return vero.warn
        default: return vero.ok
        }
    }

    private func showToast(_ text: String) {
        withAnimation(.easeInOut(duration: 0.2)) {
            toastMessage = text
        }
        Task { @MainActor in
            try? await Task.sleep(for: .seconds(2.4))
            if toastMessage == text {
                withAnimation(.easeInOut(duration: 0.25)) {
                    toastMessage = nil
                }
            }
        }
    }

    private func cursorReticle(in size: CGSize) -> some View {
        let vw = videoSize.width > 0 ? videoSize.width : size.width
        let vh = videoSize.height > 0 ? videoSize.height : size.height
        let vAspect = vw / vh
        let bAspect = size.width / max(1, size.height)
        let rW = vAspect > bAspect ? size.width : size.height * vAspect
        let rH = vAspect > bAspect ? size.width / vAspect : size.height
        let ox = (size.width - rW) / 2
        let oy = (size.height - rH) / 2

        // Applica lo stesso zoom + pan del video così la punta del mouse è sempre allineata al pixel esatto!
        let baseX = ox + cursorNormalized.x * rW
        let baseY = oy + cursorNormalized.y * rH
        let cx = size.width / 2
        let cy = size.height / 2
        let screenX = (baseX - cx) * zoomScale + cx + panOffset.width
        let screenY = (baseY - cy) * zoomScale + cy + panOffset.height

        let arrowW: CGFloat = 11
        let arrowH: CGFloat = 16.5

        // Puntatore freccia desktop compatto bianco (11×16.5 pt, bordo sottile nero leggibile su ogni sfondo)
        return ZStack {
            MouseArrowShape()
                .fill(Color.white)
            MouseArrowShape()
                .stroke(Color.black.opacity(0.85), style: StrokeStyle(lineWidth: 1.1, lineCap: .round, lineJoin: .round))
        }
        .frame(width: arrowW, height: arrowH)
        .phaseAnimator([false, true], trigger: clickPulseCounter) { content, active in
            content.scaleEffect(active ? 0.84 : 1.0, anchor: .topLeading)
        } animation: { _ in
            .easeOut(duration: 0.09)
        }
        .shadow(color: Color.black.opacity(0.45), radius: 1.8, x: 0, y: 1)
        .position(x: screenX + arrowW / 2, y: screenY + arrowH / 2)
        .allowsHitTesting(false)
    }

    private var vc7IgnitionOverlay: some View {
        ZStack {
            Color.black

            VStack(spacing: 20) {
                Image("VeroledLogoWhite")
                    .resizable()
                    .scaledToFit()
                    .frame(width: 208)
                    .opacity(logoLit ? 1.0 : 0.14)
                    .shadow(color: Color.white.opacity(logoLit ? 0.45 : 0.0), radius: 14)
                    .shadow(color: Color.white.opacity(logoLit ? 0.18 : 0.0), radius: 34)
                    .onAppear {
                        logoLit = false
                        withAnimation(.easeInOut(duration: 1.25).repeatForever(autoreverses: true)) {
                            logoLit = true
                        }
                    }

                Text(store.rtc.overlayTitle)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.white)
                    .multilineTextAlignment(.center)

                Text(store.rtc.overlaySubtitle)
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 28)

                if store.rtc.showStallRetry || store.rtc.isPendingConsent || store.rtc.isAutoReconnecting {
                    VDGlassGroup(spacing: 10) {
                        HStack(spacing: 10) {
                            if store.rtc.showStallRetry {
                                Button("Riprova") {
                                    store.rtc.retry()
                                }
                                .vdGlassProminentAction(.regular)
                            }
                            Button("Annulla") {
                                store.rtc.disconnect(emitSummary: false, userInitiated: true)
                            }
                            .vdGlassSecondaryAction(.regular)
                        }
                    }
                    .padding(.top, 4)
                }
            }
            .padding(24)
        }
    }

    /// Fascia trackpad dedicata nella toolbar sopra la tastiera iOS: scorri col pollice per muovere il cursore, tocca per clic sinistro.
    private var keyboardTrackpadStrip: some View {
        HStack(spacing: 8) {
            Image(systemName: "hand.point.up.left.and.text")
                .symbolRenderingMode(.hierarchical)
                .font(.caption.weight(.semibold))
                .foregroundStyle(kbTrackpadActive ? vero.azione : .secondary)
            Text(l10n.t("trackpad_bar_hint"))
                .font(.caption2.weight(.medium))
                .foregroundStyle(kbTrackpadActive ? .white : .secondary)
                .lineLimit(1)
            Spacer(minLength: 4)
            Image(systemName: "line.3.horizontal")
                .font(.caption2.weight(.semibold))
                .foregroundStyle(.tertiary)
        }
        .padding(.horizontal, 12)
        .frame(height: 32)
        .frame(maxWidth: .infinity)
        .vdLiquidGlass(in: Capsule(), interactive: true, tint: kbTrackpadActive ? vero.azione : nil)
        .contentShape(Capsule())
        .highPriorityGesture(
            DragGesture(minimumDistance: 0, coordinateSpace: .local)
                .onChanged { value in
                    if !kbTrackpadActive {
                        kbTrackpadActive = true
                        isPointerActive = true
                    }
                    if let prev = kbTrackpadLastPoint {
                        let dx = value.location.x - prev.x
                        let dy = value.location.y - prev.y
                        if hypot(value.translation.width, value.translation.height) >= 4 {
                            kbTrackpadDidMove = true
                        }
                        if kbTrackpadDidMove {
                            let next = KeyboardTrackpadMath.applyDelta(
                                current: cursorNormalized,
                                delta: CGSize(width: dx, height: dy),
                                viewportSize: viewportSize,
                                videoSize: videoSize,
                                zoomScale: zoomScale
                            )
                            cursorNormalized = next
                            store.rtc.sendMouseMove(nx: next.x, ny: next.y)
                            keepCursorVisibleInViewport(next, in: viewportSize)
                        }
                    }
                    kbTrackpadLastPoint = value.location
                }
                .onEnded { _ in
                    if !kbTrackpadDidMove {
                        hapticLight.impactOccurred()
                        clickPulseCounter &+= 1
                        store.rtc.sendMouseMove(nx: cursorNormalized.x, ny: cursorNormalized.y)
                        store.rtc.sendMouseClick(nx: cursorNormalized.x, ny: cursorNormalized.y, button: 0)
                    }
                    kbTrackpadLastPoint = nil
                    kbTrackpadDidMove = false
                    kbTrackpadActive = false
                }
        )
        .padding(.horizontal, 12)
    }

    private var mobileKeyboardToolbar: some View {
        VStack(spacing: 8) {
            keyboardTrackpadStrip

            ScrollView(.horizontal, showsIndicators: false) {
                VDGlassGroup(spacing: 6) {
                    HStack(spacing: 6) {
                        let isMacHost = store.rtc.remoteOS == "darwin"
                        let mod = store.rtc.primaryShortcutModifier
                        specialKey("Esc", codes: ["Escape"])
                        specialKey("Tab", codes: ["Tab"])
                        specialKey("Invio", codes: ["Enter"])
                        specialKey("⌫", codes: ["Backspace"])
                        Button {
                            store.rtc.sendKeyCombo([mod, "KeyC"])
                            Task { @MainActor in
                                try? await Task.sleep(for: .milliseconds(140))
                                store.rtc.requestRemoteClipboard()
                            }
                        } label: {
                            specialKeyLabel(isMacHost ? "⌘C" : "Ctrl+C")
                        }
                        .buttonStyle(.plain)
                        Button {
                            if store.rtc.pasteFromiPhoneOrRemote() {
                                showToast("Incollato da iPhone")
                            }
                        } label: {
                            specialKeyLabel(isMacHost ? "⌘V" : "Ctrl+V")
                        }
                        .buttonStyle(.plain)
                        specialKey(isMacHost ? "⌘Z" : "Ctrl+Z", codes: [mod, "KeyZ"])
                        specialKey("Alt+Tab", codes: ["AltLeft", "Tab"])
                        specialKey("↑", codes: ["ArrowUp"])
                        specialKey("↓", codes: ["ArrowDown"])
                        specialKey("←", codes: ["ArrowLeft"])
                        specialKey("→", codes: ["ArrowRight"])
                        specialKey("Win/⌘", codes: ["MetaLeft"])
                    }
                    .padding(.horizontal, 12)
                }
            }

            HStack(spacing: 8) {
                TextField("Scrivi sul PC remoto...", text: $keyboardText)
                    .focused($keyboardFocused)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled(true)
                    .submitLabel(.return)
                    .padding(.horizontal, 12)
                    .frame(height: 36)
                    .vdLiquidGlass(in: Capsule())
                    .onAppear {
                        Task { @MainActor in
                            try? await Task.sleep(for: .milliseconds(60))
                            if showKeyboardBar {
                                keyboardFocused = true
                            }
                        }
                    }
                    .onChange(of: keyboardText) { oldVal, newVal in
                        if newVal == Self.kbSentinel { return }
                        if newVal.isEmpty {
                            // Sentinella cancellata -> utente ha premuto Backspace!
                            store.rtc.sendKeyTap(code: "Backspace")
                            keyboardText = Self.kbSentinel
                            return
                        }
                        let cleanOld = oldVal.replacingOccurrences(of: Self.kbSentinel, with: "")
                        let cleanNew = newVal.replacingOccurrences(of: Self.kbSentinel, with: "")
                        if cleanNew.count > cleanOld.count {
                            let added = String(cleanNew.dropFirst(cleanOld.count))
                            if added.count > 1 {
                                store.rtc.sendClipboardPaste(added)
                                keyboardText = Self.kbSentinel
                                showToast("Incollato sul PC")
                                return
                            }
                            if let ch = added.first {
                                store.rtc.sendTypedCharacter(ch)
                            }
                        } else if cleanNew.count < cleanOld.count {
                            let diff = cleanOld.count - cleanNew.count
                            for _ in 0..<diff {
                                store.rtc.sendKeyTap(code: "Backspace")
                            }
                        }
                        if cleanNew.count >= 16 {
                            keyboardText = Self.kbSentinel
                        }
                    }
                    .onSubmit {
                        store.rtc.sendKeyTap(code: "Enter")
                        closeKeyboard()
                    }

                Button("Chiudi") {
                    closeKeyboard()
                }
                .font(.footnote.weight(.semibold))
                .vdGlassSecondaryAction(.small)
            }
            .padding(.horizontal, 12)
        }
        .padding(.vertical, 8)
        .background(vero.s1.opacity(0.92))
    }

    private func specialKeyLabel(_ title: String) -> some View {
        Text(title)
            .font(.caption.weight(.semibold))
            .foregroundStyle(.white)
            .padding(.horizontal, 10)
            .frame(height: 30)
            .vdLiquidGlass(in: Capsule(), interactive: true)
    }

    private func specialKey(_ title: String, codes: [String]) -> some View {
        Button {
            if codes.count == 1, let first = codes.first {
                store.rtc.sendKeyTap(code: first)
                if first == "Enter" {
                    closeKeyboard()
                }
            } else {
                store.rtc.sendKeyCombo(codes)
            }
        } label: {
            specialKeyLabel(title)
        }
        .buttonStyle(.plain)
    }
}

/// Puntatore freccia classico stile macOS (proporzioni slanciate 14×21 pt, punta esatta 0,0).
private struct MouseArrowShape: Shape {
    func path(in rect: CGRect) -> Path {
        let w = rect.width
        let h = rect.height
        var p = Path()
        p.move(to: CGPoint(x: 0.04 * w, y: 0.02 * h))
        p.addLine(to: CGPoint(x: 0.04 * w, y: 0.78 * h))
        p.addLine(to: CGPoint(x: 0.28 * w, y: 0.60 * h))
        p.addLine(to: CGPoint(x: 0.49 * w, y: 0.96 * h))
        p.addLine(to: CGPoint(x: 0.64 * w, y: 0.90 * h))
        p.addLine(to: CGPoint(x: 0.44 * w, y: 0.55 * h))
        p.addLine(to: CGPoint(x: 0.88 * w, y: 0.55 * h))
        p.closeSubpath()
        return p
    }
}
