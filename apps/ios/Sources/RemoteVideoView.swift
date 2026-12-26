import SwiftUI
import UIKit
@preconcurrency import WebRTC

@MainActor
final class VideoSnapshotProxy {
    weak var targetView: UIView?

    func captureImage() -> UIImage? {
        guard let view = targetView, view.bounds.width > 4, view.bounds.height > 4 else { return nil }
        let renderer = UIGraphicsImageRenderer(bounds: view.bounds)
        return renderer.image { _ in
            view.drawHierarchy(in: view.bounds, afterScreenUpdates: false)
        }
    }
}

/// Rendering video hardware Metal (RTCMTLVideoView) incapsulato in contenitore clipsToBounds
/// così il layer CAMetalLayer non può mai sbordare sopra la barra di controllo neanche a zoom 10×.
struct MetalVideoCanvas: UIViewRepresentable {
    let track: RTCVideoTrack?
    let snapshotProxy: VideoSnapshotProxy?
    let onFirstFrame: @MainActor () -> Void
    let onVideoSize: @MainActor (CGSize) -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(onFirstFrame: onFirstFrame, onVideoSize: onVideoSize)
    }

    func makeUIView(context: Context) -> UIView {
        let container = UIView(frame: .zero)
        container.backgroundColor = .black
        container.clipsToBounds = true
        container.layer.masksToBounds = true
        container.isUserInteractionEnabled = false

        let view = RTCMTLVideoView(frame: container.bounds)
        view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.videoContentMode = .scaleAspectFit
        view.backgroundColor = .black
        view.isUserInteractionEnabled = false
        view.clipsToBounds = true
        view.layer.masksToBounds = true
        view.delegate = context.coordinator

        container.addSubview(view)
        context.coordinator.videoView = view
        snapshotProxy?.targetView = view
        return container
    }

    func updateUIView(_ uiView: UIView, context: Context) {
        guard let videoView = context.coordinator.videoView else { return }
        snapshotProxy?.targetView = videoView
        if videoView.frame != uiView.bounds {
            videoView.frame = uiView.bounds
        }
        if context.coordinator.currentTrack !== track {
            context.coordinator.currentTrack?.remove(videoView)
            context.coordinator.currentTrack = track
            context.coordinator.didReportFirstFrame = false
            track?.add(videoView)
        }
    }

    static func dismantleUIView(_ uiView: UIView, coordinator: Coordinator) {
        if let videoView = coordinator.videoView {
            coordinator.currentTrack?.remove(videoView)
        }
        coordinator.currentTrack = nil
        coordinator.videoView = nil
    }

    final class Coordinator: NSObject, RTCVideoViewDelegate, @unchecked Sendable {
        weak var currentTrack: RTCVideoTrack?
        weak var videoView: RTCMTLVideoView?
        var didReportFirstFrame = false
        let onFirstFrame: @MainActor () -> Void
        let onVideoSize: @MainActor (CGSize) -> Void

        init(onFirstFrame: @escaping @MainActor () -> Void, onVideoSize: @escaping @MainActor (CGSize) -> Void) {
            self.onFirstFrame = onFirstFrame
            self.onVideoSize = onVideoSize
        }

        nonisolated func videoView(_ videoView: any RTCVideoRenderer, didChangeVideoSize size: CGSize) {
            guard size.width > 0, size.height > 0 else { return }
            Task { @MainActor [weak self] in
                guard let self else { return }
                self.onVideoSize(size)
                if !self.didReportFirstFrame {
                    self.didReportFirstFrame = true
                    self.onFirstFrame()
                }
            }
        }
    }
}

/// Overlay interattivo mobile Pro:
/// - Pinch-to-zoom fino a 10× + pan simultaneo a 2 dita con clamping preciso sui bordi dello schermo zoomato
/// - Auto-pan fluido della finestra zoomata quando il cursore mouse si avvicina ai bordi in modalità trackpad
/// - In modalità tocco diretto con zoom attivo: 1 dito sposta la finestra, tap clicca esattamente sul pixel zoomato
/// - Click destro a 2 dita, scroll a 2 dita (a zoom 1×), drag con pressione prolungata
struct RemoteTouchSurface: UIViewRepresentable {
    static let minZoomScale: CGFloat = 1.0
    static let maxZoomScale: CGFloat = 10.0

    static func clampedZoom(_ proposed: CGFloat) -> CGFloat {
        min(maxZoomScale, max(minZoomScale, proposed))
    }

    static func clampedPanOffset(_ proposed: CGSize, scale: CGFloat, baseVideoRect base: CGRect, in bounds: CGRect) -> CGSize {
        guard scale > 1.01, bounds.width > 0, bounds.height > 0 else { return .zero }
        let scaledW = base.width * scale
        let scaledH = base.height * scale
        let maxX = max(0, (scaledW - bounds.width) / 2 + 24)
        let maxY = max(0, (scaledH - bounds.height) / 2 + 24)
        return CGSize(
            width: min(maxX, max(-maxX, proposed.width)),
            height: min(maxY, max(-maxY, proposed.height))
        )
    }
    let mode: TouchControlMode
    let videoSize: CGSize
    let viewOnly: Bool
    @Binding var cursorNormalized: CGPoint
    @Binding var zoomScale: CGFloat
    @Binding var panOffset: CGSize
    @Binding var isPointerActive: Bool
    @Binding var clickPulseCounter: Int

    let onMouseMove: (Double, Double) -> Void
    let onMouseClick: (Double, Double, Int) -> Void
    let onMouseDown: (Double, Double, Int) -> Void
    let onMouseUp: (Double, Double, Int) -> Void
    let onWheel: (Double, Double) -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(parent: self)
    }

    func makeUIView(context: Context) -> UIView {
        let view = UIView()
        view.backgroundColor = .clear
        view.isMultipleTouchEnabled = true
        view.clipsToBounds = true

        let tap1 = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handleSingleTap(_:)))
        tap1.numberOfTapsRequired = 1
        tap1.numberOfTouchesRequired = 1
        tap1.cancelsTouchesInView = false
        tap1.delegate = context.coordinator

        let tap2Fingers = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handleRightClickTap(_:)))
        tap2Fingers.numberOfTapsRequired = 1
        tap2Fingers.numberOfTouchesRequired = 2
        tap2Fingers.cancelsTouchesInView = false

        let pan1 = UIPanGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handleOneFingerPan(_:)))
        pan1.minimumNumberOfTouches = 1
        pan1.maximumNumberOfTouches = 1
        pan1.cancelsTouchesInView = false
        pan1.delegate = context.coordinator

        let pan2 = UIPanGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handleTwoFingerPanOrScroll(_:)))
        pan2.minimumNumberOfTouches = 2
        pan2.maximumNumberOfTouches = 2
        pan2.delegate = context.coordinator

        let pinch = UIPinchGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handlePinch(_:)))
        pinch.delegate = context.coordinator

        let longPress = UILongPressGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.handleLongPress(_:)))
        longPress.minimumPressDuration = 0.45
        longPress.allowableMovement = 10
        longPress.delegate = context.coordinator

        context.coordinator.tap1Gesture = tap1
        context.coordinator.oneFingerPanGesture = pan1
        context.coordinator.pinchGesture = pinch
        context.coordinator.twoFingerPanGesture = pan2
        context.coordinator.longPressGesture = longPress

        view.addGestureRecognizer(tap1)
        view.addGestureRecognizer(tap2Fingers)
        view.addGestureRecognizer(pan1)
        view.addGestureRecognizer(pan2)
        view.addGestureRecognizer(pinch)
        view.addGestureRecognizer(longPress)
        return view
    }

    func updateUIView(_ uiView: UIView, context: Context) {
        context.coordinator.parent = self
    }

    @MainActor
    final class Coordinator: NSObject, UIGestureRecognizerDelegate {
        var parent: RemoteTouchSurface
        weak var tap1Gesture: UITapGestureRecognizer?
        weak var oneFingerPanGesture: UIPanGestureRecognizer?
        weak var pinchGesture: UIPinchGestureRecognizer?
        weak var twoFingerPanGesture: UIPanGestureRecognizer?
        weak var longPressGesture: UILongPressGestureRecognizer?

        private var lastPanPoint: CGPoint = .zero
        private var panStartPoint: CGPoint = .zero
        private var panPassedDeadzone = false
        private var lastLongPressPoint: CGPoint = .zero
        private var lastTwoFingerPoint: CGPoint = .zero
        private var startZoom: CGFloat = 1.0
        private var lastPinchScale: CGFloat = 1.0
        private var isDraggingButton = false
        private var pointerFadeTask: Task<Void, Never>?
        private let hapticLight = UIImpactFeedbackGenerator(style: .light)
        private let hapticMedium = UIImpactFeedbackGenerator(style: .medium)

        private func setPointerActive(_ active: Bool, scheduleFade: Bool = false) {
            pointerFadeTask?.cancel()
            pointerFadeTask = nil
            if parent.isPointerActive != active {
                parent.isPointerActive = active
            }
            if active && scheduleFade {
                pointerFadeTask = Task { @MainActor [weak self] in
                    try? await Task.sleep(for: .milliseconds(450))
                    guard !Task.isCancelled, let self else { return }
                    if self.parent.isPointerActive {
                        self.parent.isPointerActive = false
                    }
                }
            }
        }

        private func pulsePointerGuide() {
            setPointerActive(true, scheduleFade: true)
        }

        init(parent: RemoteTouchSurface) {
            self.parent = parent
        }

        // MAI restituire false su oneFingerPanGesture per piccoli movimenti: in UIKit metterebbe pan1
        // in stato .failed per tutto il tocco (bloccando il mouse finché non si solleva il dito).
        // Blocca invece longPress se un pan ad 1 dito è già attivo.
        func gestureRecognizerShouldBegin(_ gestureRecognizer: UIGestureRecognizer) -> Bool {
            if gestureRecognizer === longPressGesture,
               let pan = oneFingerPanGesture,
               pan.state == .began || pan.state == .changed {
                return false
            }
            return true
        }

        // Consente pinch-to-zoom e spostamento con 2 dita simultaneamente senza conflitti UIKit
        func gestureRecognizer(
            _ gestureRecognizer: UIGestureRecognizer,
            shouldRecognizeSimultaneouslyWith otherGestureRecognizer: UIGestureRecognizer
        ) -> Bool {
            let isPinchAndPan2 =
                (gestureRecognizer === pinchGesture && otherGestureRecognizer === twoFingerPanGesture) ||
                (gestureRecognizer === twoFingerPanGesture && otherGestureRecognizer === pinchGesture)
            return isPinchAndPan2
        }

        private func baseVideoRect(in bounds: CGRect) -> CGRect {
            guard bounds.width > 0, bounds.height > 0 else { return .zero }
            let vw = parent.videoSize.width > 0 ? parent.videoSize.width : bounds.width
            let vh = parent.videoSize.height > 0 ? parent.videoSize.height : bounds.height
            let videoAspect = vw / vh
            let boxAspect = bounds.width / bounds.height

            var renderW = bounds.width
            var renderH = bounds.height
            var offsetX: CGFloat = 0
            var offsetY: CGFloat = 0
            if videoAspect > boxAspect {
                renderH = bounds.width / videoAspect
                offsetY = (bounds.height - renderH) / 2
            } else {
                renderW = bounds.height * videoAspect
                offsetX = (bounds.width - renderW) / 2
            }
            return CGRect(x: offsetX, y: offsetY, width: renderW, height: renderH)
        }

        private func clampPan(_ proposed: CGSize, scale: CGFloat, in bounds: CGRect) -> CGSize {
            RemoteTouchSurface.clampedPanOffset(proposed, scale: scale, baseVideoRect: baseVideoRect(in: bounds), in: bounds)
        }

        /// Converte una posizione sullo schermo del telefono (tenendo conto di zoomScale + panOffset)
        /// in coordinate normalizzate [0..1] sullo schermo del PC remoto.
        private func normalizedPoint(from location: CGPoint, in view: UIView) -> CGPoint? {
            let bounds = view.bounds
            guard bounds.width > 0, bounds.height > 0 else { return nil }
            let scale = max(1.0, parent.zoomScale)
            let cx = bounds.width / 2
            let cy = bounds.height / 2

            // Inverti .scaleEffect(scale) seguito da .offset(panOffset)
            let unzoomedX = (location.x - parent.panOffset.width - cx) / scale + cx
            let unzoomedY = (location.y - parent.panOffset.height - cy) / scale + cy

            let base = baseVideoRect(in: bounds)
            guard base.width > 0, base.height > 0 else { return nil }
            let nx = (unzoomedX - base.minX) / base.width
            let ny = (unzoomedY - base.minY) / base.height
            return CGPoint(x: min(1, max(0, nx)), y: min(1, max(0, ny)))
        }

        /// Sposta automaticamente la finestra zoomata quando il cursore in modalità trackpad si avvicina ai bordi visibili.
        private func keepCursorVisibleInZoomedViewport(cursor: CGPoint, in bounds: CGRect) {
            let scale = parent.zoomScale
            guard scale > 1.05, bounds.width > 0, bounds.height > 0 else { return }
            let base = baseVideoRect(in: bounds)
            let cx = bounds.width / 2
            let cy = bounds.height / 2

            let baseX = base.minX + cursor.x * base.width
            let baseY = base.minY + cursor.y * base.height
            let screenX = (baseX - cx) * scale + cx + parent.panOffset.width
            let screenY = (baseY - cy) * scale + cy + parent.panOffset.height

            let marginX = bounds.width * 0.14
            let marginY = bounds.height * 0.14
            var nextPan = parent.panOffset

            if screenX < marginX {
                nextPan.width += (marginX - screenX)
            } else if screenX > bounds.width - marginX {
                nextPan.width -= (screenX - (bounds.width - marginX))
            }
            if screenY < marginY {
                nextPan.height += (marginY - screenY)
            } else if screenY > bounds.height - marginY {
                nextPan.height -= (screenY - (bounds.height - marginY))
            }

            parent.panOffset = clampPan(nextPan, scale: scale, in: bounds)
        }

        @objc func handleSingleTap(_ g: UITapGestureRecognizer) {
            guard !parent.viewOnly, let view = g.view else { return }
            hapticLight.impactOccurred()
            pulsePointerGuide()
            parent.clickPulseCounter &+= 1
            if parent.mode == .direct, let pt = normalizedPoint(from: g.location(in: view), in: view) {
                parent.cursorNormalized = pt
                parent.onMouseMove(pt.x, pt.y)
                parent.onMouseClick(pt.x, pt.y, 0)
            } else {
                let pt = parent.cursorNormalized
                parent.onMouseMove(pt.x, pt.y)
                parent.onMouseClick(pt.x, pt.y, 0)
            }
        }

        @objc func handleRightClickTap(_ g: UITapGestureRecognizer) {
            guard !parent.viewOnly else { return }
            hapticMedium.impactOccurred()
            pulsePointerGuide()
            parent.clickPulseCounter &+= 1
            let pt = parent.cursorNormalized
            parent.onMouseMove(pt.x, pt.y)
            parent.onMouseClick(pt.x, pt.y, 2)
        }

        private func applyTrackpadDelta(rawDx: CGFloat, rawDy: CGFloat, speed: CGFloat, in view: UIView) {
            // Velocità fisica uniforme su X e Y (proporzionata al rettangolo video reale, zero distorsione portrait!)
            // + curva di accelerazione progressiva stile Apple Magic Trackpad
            let base = baseVideoRect(in: view.bounds)
            let effW = max(1, base.width * max(1.0, parent.zoomScale))
            let effH = max(1, base.height * max(1.0, parent.zoomScale))
            let accel: CGFloat
            if speed < 110 {
                accel = 0.85
            } else if speed < 480 {
                accel = 0.85 + ((speed - 110) / 370) * 1.15
            } else {
                accel = min(2.9, 2.0 + ((speed - 480) / 900) * 0.9)
            }

            let dx = (rawDx * accel) / effW
            let dy = (rawDy * accel) / effH
            let next = CGPoint(
                x: min(1, max(0, parent.cursorNormalized.x + dx)),
                y: min(1, max(0, parent.cursorNormalized.y + dy))
            )
            parent.cursorNormalized = next
            parent.onMouseMove(next.x, next.y)
            keepCursorVisibleInZoomedViewport(cursor: next, in: view.bounds)
        }

        @objc func handleOneFingerPan(_ g: UIPanGestureRecognizer) {
            guard let view = g.view else { return }
            let loc = g.location(in: view)

            // Quando lo schermo è zoomato in sola visione o in modalità tocco diretto, 1 dito sposta fluidamente la finestra!
            if (parent.viewOnly || parent.mode == .direct) && parent.zoomScale > 1.05 {
                switch g.state {
                case .began:
                    lastPanPoint = loc
                case .changed:
                    let dx = loc.x - lastPanPoint.x
                    let dy = loc.y - lastPanPoint.y
                    lastPanPoint = loc
                    let proposed = CGSize(width: parent.panOffset.width + dx, height: parent.panOffset.height + dy)
                    parent.panOffset = clampPan(proposed, scale: parent.zoomScale, in: view.bounds)
                default:
                    break
                }
                return
            }

            guard !parent.viewOnly else { return }

            if parent.mode == .trackpad {
                switch g.state {
                case .began:
                    panStartPoint = loc
                    lastPanPoint = loc
                    panPassedDeadzone = false
                    setPointerActive(true, scheduleFade: false)
                case .changed:
                    if !panPassedDeadzone {
                        if hypot(loc.x - panStartPoint.x, loc.y - panStartPoint.y) < 3.0 {
                            return
                        }
                        panPassedDeadzone = true
                        lastPanPoint = panStartPoint
                    }
                    let rawDx = loc.x - lastPanPoint.x
                    let rawDy = loc.y - lastPanPoint.y
                    lastPanPoint = loc
                    let vel = g.velocity(in: view)
                    applyTrackpadDelta(rawDx: rawDx, rawDy: rawDy, speed: hypot(vel.x, vel.y), in: view)
                case .ended, .cancelled, .failed:
                    panPassedDeadzone = false
                    setPointerActive(true, scheduleFade: true)
                default:
                    break
                }
            } else if let pt = normalizedPoint(from: loc, in: view) {
                parent.cursorNormalized = pt
                switch g.state {
                case .began:
                    parent.onMouseDown(pt.x, pt.y, 0)
                case .changed:
                    parent.onMouseMove(pt.x, pt.y)
                case .ended, .cancelled:
                    parent.onMouseUp(pt.x, pt.y, 0)
                default:
                    break
                }
            }
        }

        @objc func handleTwoFingerPanOrScroll(_ g: UIPanGestureRecognizer) {
            guard let view = g.view else { return }
            let loc = g.location(in: view)
            switch g.state {
            case .began:
                lastTwoFingerPoint = loc
            case .changed:
                let dx = loc.x - lastTwoFingerPoint.x
                let dy = loc.y - lastTwoFingerPoint.y
                lastTwoFingerPoint = loc
                if parent.zoomScale > 1.03 {
                    // Con zoom attivo, 2 dita spostano sempre la finestra in tutte le direzioni!
                    let proposed = CGSize(
                        width: parent.panOffset.width + dx,
                        height: parent.panOffset.height + dy
                    )
                    parent.panOffset = clampPan(proposed, scale: parent.zoomScale, in: view.bounds)
                } else if !parent.viewOnly {
                    parent.onWheel(-dx * 2.5, -dy * 3.0)
                }
            default:
                break
            }
        }

        @objc func handlePinch(_ g: UIPinchGestureRecognizer) {
            guard let view = g.view else { return }
            let bounds = view.bounds
            switch g.state {
            case .began:
                startZoom = parent.zoomScale
                lastPinchScale = parent.zoomScale
            case .changed:
                let nextScale = RemoteTouchSurface.clampedZoom(startZoom * g.scale)
                let ratio = nextScale / max(0.01, lastPinchScale)
                lastPinchScale = nextScale

                // Zoom ancorato al punto tra le due dita (stile Apple Foto / Mappe)
                let focus = g.location(in: view)
                let cx = bounds.width / 2
                let cy = bounds.height / 2
                let fx = focus.x - cx
                let fy = focus.y - cy
                let adjustedPan = CGSize(
                    width: parent.panOffset.width * ratio + fx * (1 - ratio),
                    height: parent.panOffset.height * ratio + fy * (1 - ratio)
                )

                parent.zoomScale = nextScale
                if nextScale <= 1.02 {
                    parent.zoomScale = 1.0
                    parent.panOffset = .zero
                } else {
                    parent.panOffset = clampPan(adjustedPan, scale: nextScale, in: bounds)
                }
            case .ended, .cancelled:
                if parent.zoomScale <= 1.03 {
                    parent.zoomScale = 1.0
                    parent.panOffset = .zero
                } else {
                    parent.panOffset = clampPan(parent.panOffset, scale: parent.zoomScale, in: bounds)
                }
            default:
                break
            }
        }

        @objc func handleLongPress(_ g: UILongPressGestureRecognizer) {
            guard !parent.viewOnly, let view = g.view else { return }
            let loc = g.location(in: view)
            switch g.state {
            case .began:
                hapticMedium.impactOccurred()
                lastLongPressPoint = loc
                setPointerActive(true, scheduleFade: false)
                if parent.mode == .direct, let pt = normalizedPoint(from: loc, in: view) {
                    parent.cursorNormalized = pt
                    parent.onMouseMove(pt.x, pt.y)
                }
                isDraggingButton = true
                parent.onMouseDown(parent.cursorNormalized.x, parent.cursorNormalized.y, 0)
            case .changed:
                if parent.mode == .direct, let pt = normalizedPoint(from: loc, in: view) {
                    parent.cursorNormalized = pt
                    parent.onMouseMove(pt.x, pt.y)
                } else if parent.mode == .trackpad {
                    let rawDx = loc.x - lastLongPressPoint.x
                    let rawDy = loc.y - lastLongPressPoint.y
                    lastLongPressPoint = loc
                    applyTrackpadDelta(rawDx: rawDx, rawDy: rawDy, speed: hypot(rawDx, rawDy) * 60, in: view)
                }
            case .ended, .cancelled, .failed:
                if isDraggingButton {
                    isDraggingButton = false
                    parent.onMouseUp(parent.cursorNormalized.x, parent.cursorNormalized.y, 0)
                }
                setPointerActive(true, scheduleFade: true)
            default:
                break
            }
        }
    }
}
