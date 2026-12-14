import AppKit
import QuartzCore
import Foundation

// VeroDesk macOS Native Session Indicator & Privacy Curtain Helper
// - Perimetro luminoso blu pulsante click-through (escluso dalla cattura video via sharingType = .none)
// - Pillola discreta in alto con pulsante 1-clic "Disconnetti" (scrive "disconnect\n" su stdout)
// - Modalita' opzionale Schermo Privacy (oscura fisicamente il monitor senza bloccare cattura/input remoti)

final class BorderView: NSView {
    override func draw(_ dirtyRect: NSRect) {
        NSColor.clear.setFill()
        dirtyRect.fill()
        let borderRect = bounds.insetBy(dx: 2, dy: 2)
        let path = NSBezierPath(rect: borderRect)
        path.lineWidth = 4
        NSColor(calibratedRed: 0.231, green: 0.510, blue: 0.965, alpha: 1.0).setStroke()
        path.stroke()
    }
}

final class CurtainView: NSView {
    override func draw(_ dirtyRect: NSRect) {
        NSColor(calibratedRed: 0.03, green: 0.035, blue: 0.045, alpha: 1.0).setFill()
        dirtyRect.fill()

        let title = "VERODESK  ·  by VEROLED  ·  Sessione protetta attiva"
        let attrs: [NSAttributedString.Key: Any] = [
            .font: NSFont.systemFont(ofSize: 22, weight: .semibold),
            .foregroundColor: NSColor(calibratedWhite: 0.94, alpha: 0.92)
        ]
        let size = (title as NSString).size(withAttributes: attrs)
        let origin = NSPoint(x: (bounds.width - size.width) / 2, y: (bounds.height - size.height) / 2)
        (title as NSString).draw(at: origin, withAttributes: attrs)
    }
}

final class OverlayAppDelegate: NSObject, NSApplicationDelegate {
    private var borderWindows: [NSWindow] = []
    private var curtainWindows: [NSWindow] = []
    private var pillWindow: NSWindow?
    private var statusLabel: NSTextField?
    private var pulseTimer: Timer?
    private var pulsePhase: Double = 0

    func applicationDidFinishLaunching(_ notification: Notification) {
        setupBorders()
        setupPill()
        startPulse()
        listenStdin()
    }

    private func setupBorders() {
        for screen in NSScreen.screens {
            let w = NSWindow(
                contentRect: screen.frame,
                styleMask: [.borderless],
                backing: .buffered,
                defer: false
            )
            w.backgroundColor = .clear
            w.isOpaque = false
            w.hasShadow = false
            w.ignoresMouseEvents = true
            w.level = .statusBar
            w.sharingType = .none
            w.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle, .fullScreenAuxiliary]
            w.contentView = BorderView(frame: NSRect(origin: .zero, size: screen.frame.size))
            w.orderFrontRegardless()
            borderWindows.append(w)
        }
    }

    private func setupPill() {
        guard let main = NSScreen.main ?? NSScreen.screens.first else { return }
        let pillW: CGFloat = 296
        let pillH: CGFloat = 34
        let x = main.frame.origin.x + (main.frame.width - pillW) / 2
        let y = main.visibleFrame.maxY - pillH - 10

        let w = NSWindow(
            contentRect: NSRect(x: x, y: y, width: pillW, height: pillH),
            styleMask: [.borderless],
            backing: .buffered,
            defer: false
        )
        w.backgroundColor = .clear
        w.isOpaque = false
        w.hasShadow = true
        w.ignoresMouseEvents = false
        w.level = .statusBar
        w.sharingType = .none
        w.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle, .fullScreenAuxiliary]

        let root = NSView(frame: NSRect(x: 0, y: 0, width: pillW, height: pillH))
        root.wantsLayer = true
        root.layer?.backgroundColor = NSColor(calibratedRed: 0.06, green: 0.07, blue: 0.085, alpha: 0.94).cgColor
        root.layer?.cornerRadius = 17
        root.layer?.borderColor = NSColor(calibratedRed: 0.231, green: 0.510, blue: 0.965, alpha: 0.65).cgColor
        root.layer?.borderWidth = 1

        let dot = NSView(frame: NSRect(x: 14, y: 13, width: 8, height: 8))
        dot.wantsLayer = true
        dot.layer?.backgroundColor = NSColor(calibratedRed: 0.20, green: 0.83, blue: 0.45, alpha: 1.0).cgColor
        dot.layer?.cornerRadius = 4
        root.addSubview(dot)

        let lbl = NSTextField(labelWithString: "VERODESK · Connesso")
        lbl.frame = NSRect(x: 28, y: 8, width: 168, height: 18)
        lbl.font = NSFont.systemFont(ofSize: 12.5, weight: .semibold)
        lbl.textColor = NSColor(calibratedWhite: 0.96, alpha: 1.0)
        root.addSubview(lbl)
        statusLabel = lbl

        let btn = NSButton(frame: NSRect(x: 200, y: 4, width: 90, height: 26))
        btn.title = "Disconnetti"
        btn.bezelStyle = .rounded
        btn.isBordered = false
        btn.wantsLayer = true
        btn.layer?.backgroundColor = NSColor(calibratedRed: 0.86, green: 0.22, blue: 0.24, alpha: 1.0).cgColor
        btn.layer?.cornerRadius = 13
        btn.attributedTitle = NSAttributedString(
            string: "Disconnetti",
            attributes: [
                .font: NSFont.systemFont(ofSize: 12, weight: .semibold),
                .foregroundColor: NSColor.white
            ]
        )
        btn.target = self
        btn.action = #selector(onDisconnectClicked)
        root.addSubview(btn)

        w.contentView = root
        w.orderFrontRegardless()
        pillWindow = w
    }

    private func startPulse() {
        pulseTimer = Timer.scheduledTimer(withTimeInterval: 0.08, repeats: true) { [weak self] _ in
            guard let self = self else { return }
            self.pulsePhase += 0.16
            let alpha = CGFloat(0.68 + 0.30 * sin(self.pulsePhase))
            for w in self.borderWindows {
                w.alphaValue = alpha
            }
        }
    }

    private func setPrivacy(_ enabled: Bool) {
        if !enabled {
            for w in curtainWindows { w.orderOut(nil) }
            curtainWindows.removeAll()
            statusLabel?.stringValue = "VERODESK · Connesso"
            return
        }
        if curtainWindows.isEmpty {
            for screen in NSScreen.screens {
                let w = NSWindow(
                    contentRect: screen.frame,
                    styleMask: [.borderless],
                    backing: .buffered,
                    defer: false
                )
                w.backgroundColor = .black
                w.isOpaque = true
                w.hasShadow = false
                w.ignoresMouseEvents = true
                w.level = NSWindow.Level(rawValue: Int(CGWindowLevelForKey(.statusWindow)) - 1)
                w.sharingType = .none
                w.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle, .fullScreenAuxiliary]
                w.contentView = CurtainView(frame: NSRect(origin: .zero, size: screen.frame.size))
                w.orderFrontRegardless()
                curtainWindows.append(w)
            }
        }
        pillWindow?.orderFrontRegardless()
        statusLabel?.stringValue = "VERODESK · Privacy ON"
    }

    @objc private func onDisconnectClicked() {
        FileHandle.standardOutput.write(Data("disconnect\n".utf8))
        fflush(stdout)
    }

    private func listenStdin() {
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            while let line = readLine(strippingNewline: true) {
                let cmd = line.trimmingCharacters(in: .whitespacesAndNewlines)
                DispatchQueue.main.async {
                    if cmd == "privacy on" {
                        self?.setPrivacy(true)
                    } else if cmd == "privacy off" {
                        self?.setPrivacy(false)
                    } else if cmd == "quit" {
                        NSApp.terminate(nil)
                    }
                }
            }
            DispatchQueue.main.async {
                NSApp.terminate(nil)
            }
        }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let delegate = OverlayAppDelegate()
app.delegate = delegate
app.run()
