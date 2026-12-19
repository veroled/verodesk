import AppKit
import Carbon.HIToolbox

// Interfaccia macOS degli screenshot: icona nella barra dei menu, scorciatoie globali, cattura e avvisi.
// Parla con l'host in JSON, una riga per messaggio. Non conosce Google, token o rete.

struct Voce: Decodable { let id: String; let testo: String?; let attiva: Bool }
struct Comando: Decodable {
    let tipo: String
    let n: Int?
    let voci: [Voce]?
    let esito, titolo, testo, percorso: String?
    let zona: Bool?
    let versione: Int?
}

func rispondi(_ d: [String: Any]) {
    guard var b = try? JSONSerialization.data(withJSONObject: d) else { return }
    b.append(0x0A)
    try? FileHandle.standardOutput.write(contentsOf: b)
}

let scorciatoie: [(id: String, tasto: Int, carattere: String)] = [
    ("schermo", kVK_ANSI_3, "3"), ("zona", kVK_ANSI_4, "4"),
]

final class Screenshot: NSObject, NSApplicationDelegate {
    private var icona: NSStatusItem!
    private var tasti: [EventHotKeyRef?] = []
    private var avviso: NSPanel?
    private var chiusura: Timer?

    func applicationDidFinishLaunching(_ n: Notification) {
        icona = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        icona.button?.image = NSImage(systemSymbolName: "camera.viewfinder", accessibilityDescription: "VeroDesk Screenshot")
        let occupate = registraTasti()
        rispondi(["tipo": "pronto", "lingua": Locale.preferredLanguages.first ?? "en", "occupate": occupate])
        DispatchQueue.global(qos: .userInitiated).async {
            while let riga = readLine() {
                guard let c = try? JSONDecoder().decode(Comando.self, from: Data(riga.utf8)) else { continue }
                DispatchQueue.main.async { self.esegui(c) }
            }
            DispatchQueue.main.async { NSApp.terminate(nil) } // l'host è uscito
        }
    }

    private func registraTasti() -> [String] {
        var tipo = EventTypeSpec(eventClass: OSType(kEventClassKeyboard), eventKind: UInt32(kEventHotKeyPressed))
        InstallEventHandler(GetApplicationEventTarget(), { _, evento, _ in
            var id = EventHotKeyID()
            GetEventParameter(evento, EventParamName(kEventParamDirectObject), EventParamType(typeEventHotKeyID),
                              nil, MemoryLayout<EventHotKeyID>.size, nil, &id)
            rispondi(["tipo": "comando", "id": scorciatoie[Int(id.id)].id])
            return noErr
        }, 1, &tipo, nil, nil)
        var occupate: [String] = []
        for (i, s) in scorciatoie.enumerated() {
            var rif: EventHotKeyRef?
            let id = EventHotKeyID(signature: OSType(0x56445353), id: UInt32(i)) // "VDSS"
            if RegisterEventHotKey(UInt32(s.tasto), UInt32(controlKey | optionKey), id, GetApplicationEventTarget(), 0, &rif) != noErr {
                occupate.append("⌃⌥" + s.carattere)
            }
            tasti.append(rif)
        }
        return occupate
    }

    private func esegui(_ c: Comando) {
        switch c.tipo {
        case "menu": mostraMenu(c.voci ?? [])
        case "avviso": mostraAvviso(c.esito ?? "ok", c.titolo ?? "", c.testo ?? "")
        case "cattura": cattura(c)
        case "immagine":
            let p = NSPasteboard.general
            guard let b = c.percorso.flatMap({ FileManager.default.contents(atPath: $0) }) else {
                return rispondi(["tipo": "esito", "n": c.n ?? 0, "ok": false])
            }
            p.clearContents()
            let ok = p.setData(b, forType: .png)
            rispondi(["tipo": "esito", "n": c.n ?? 0, "ok": ok, "versione": p.changeCount])
        case "testo":
            let p = NSPasteboard.general
            var ok = false
            if let t = c.testo, (c.versione ?? -1) < 0 || c.versione == p.changeCount {
                p.clearContents()
                ok = p.setString(t, forType: .string)
            }
            rispondi(["tipo": "esito", "n": c.n ?? 0, "ok": ok])
        default: break
        }
    }

    // MARK: cattura

    private func cattura(_ c: Comando) {
        let fine = { (esito: String) in rispondi(["tipo": "esito", "n": c.n ?? 0, "ok": esito == "ok", "motivo": esito]) }
        guard let percorso = c.percorso else { return fine("errore") }
        guard CGPreflightScreenCaptureAccess() else {
            CGRequestScreenCaptureAccess()
            return fine("permesso")
        }
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/usr/sbin/screencapture")
        if c.zona == true {
            p.arguments = ["-x", "-i", "-s", percorso]
        } else {
            // Schermo su cui si trova il puntatore, in coordinate globali con origine in alto a sinistra.
            let punto = CGEvent(source: nil)?.location ?? .zero
            var id = CGMainDisplayID()
            var quanti: UInt32 = 0
            CGGetDisplaysWithPoint(punto, 1, &id, &quanti)
            let r = CGDisplayBounds(id)
            p.arguments = ["-x", "-R\(Int(r.minX)),\(Int(r.minY)),\(Int(r.width)),\(Int(r.height))", percorso]
        }
        p.terminationHandler = { _ in
            let a = try? FileManager.default.attributesOfItem(atPath: percorso)
            if (a?[.size] as? Int ?? 0) > 0 { return fine("ok") }
            fine(c.zona == true ? "annullata" : "errore") // Esc durante la selezione non crea il file
        }
        do { try p.run() } catch { fine("errore") }
    }

    // MARK: menu

    private func mostraMenu(_ voci: [Voce]) {
        let menu = NSMenu()
        menu.autoenablesItems = false
        for v in voci {
            if v.id.isEmpty { menu.addItem(.separator()); continue }
            let m = NSMenuItem(title: v.testo ?? "", action: #selector(scelta(_:)), keyEquivalent: "")
            if let s = scorciatoie.first(where: { $0.id == v.id }) {
                m.keyEquivalent = s.carattere
                m.keyEquivalentModifierMask = [.control, .option]
            }
            m.target = self
            m.isEnabled = v.attiva
            m.representedObject = v.id
            menu.addItem(m)
        }
        icona.menu = menu
    }

    @objc private func scelta(_ m: NSMenuItem) {
        rispondi(["tipo": "comando", "id": m.representedObject as? String ?? ""])
    }

    // MARK: avviso

    private func mostraAvviso(_ esito: String, _ titolo: String, _ testo: String) {
        chiusura?.invalidate()
        avviso?.orderOut(nil)

        let simbolo = ["ok": "checkmark.circle.fill", "attesa": "arrow.up.circle", "errore": "exclamationmark.triangle.fill"][esito] ?? "info.circle"
        let immagine = NSImageView(image: NSImage(systemSymbolName: simbolo, accessibilityDescription: nil) ?? NSImage())
        immagine.symbolConfiguration = .init(pointSize: 20, weight: .medium)
        immagine.contentTintColor = esito == "ok" ? .systemGreen : esito == "errore" ? .systemOrange : .controlAccentColor
        immagine.setContentHuggingPriority(.required, for: .horizontal)
        immagine.setContentCompressionResistancePriority(.required, for: .horizontal)

        func etichetta(_ s: String, _ f: NSFont, _ c: NSColor) -> NSTextField {
            let e = NSTextField(wrappingLabelWithString: s)
            e.font = f
            e.textColor = c
            e.isSelectable = false
            e.preferredMaxLayoutWidth = 280
            return e
        }
        let righe = NSStackView(views: [etichetta(titolo, .systemFont(ofSize: 13, weight: .semibold), .labelColor)])
        righe.orientation = .vertical
        righe.alignment = .leading
        righe.spacing = 2
        if !testo.isEmpty { righe.addArrangedSubview(etichetta(testo, .systemFont(ofSize: 12), .secondaryLabelColor)) }
        let riga = NSStackView(views: [immagine, righe])
        riga.spacing = 12
        riga.translatesAutoresizingMaskIntoConstraints = false
        let contenuto = NSView()
        contenuto.addSubview(riga)
        NSLayoutConstraint.activate([
            riga.leadingAnchor.constraint(equalTo: contenuto.leadingAnchor, constant: 16),
            riga.trailingAnchor.constraint(equalTo: contenuto.trailingAnchor, constant: -18),
            riga.topAnchor.constraint(equalTo: contenuto.topAnchor, constant: 14),
            riga.bottomAnchor.constraint(equalTo: contenuto.bottomAnchor, constant: -14),
        ])
        if NSLocale.characterDirection(forLanguage: Locale.preferredLanguages.first ?? "en") == .rightToLeft {
            riga.userInterfaceLayoutDirection = .rightToLeft
            righe.userInterfaceLayoutDirection = .rightToLeft
        }

        let fondo: NSView
        if #available(macOS 26.0, *) {
            let v = NSGlassEffectView()
            v.cornerRadius = 18
            v.tintColor = NSColor.windowBackgroundColor.withAlphaComponent(0.7) // leggibile su qualunque sfondo
            v.contentView = contenuto
            fondo = v
        } else {
            let v = NSVisualEffectView()
            v.material = .popover
            v.state = .active
            v.wantsLayer = true
            v.layer?.cornerRadius = 18
            v.layer?.masksToBounds = true
            contenuto.autoresizingMask = [.width, .height]
            v.addSubview(contenuto)
            fondo = v
        }
        let misura = contenuto.fittingSize
        let punto = NSEvent.mouseLocation
        let schermo = NSScreen.screens.first { $0.frame.contains(punto) } ?? NSScreen.main
        guard let area = schermo?.visibleFrame else { return }
        let w = NSPanel(contentRect: NSRect(x: area.maxX - misura.width - 16, y: area.maxY - misura.height - 12, width: misura.width, height: misura.height),
                        styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
        w.isReleasedWhenClosed = false
        w.backgroundColor = .clear
        w.isOpaque = false
        w.hasShadow = true
        w.level = .statusBar
        w.ignoresMouseEvents = true
        // Fuori dalle catture: lo scatto successivo non deve contenere l'avviso di quello prima.
        w.sharingType = ProcessInfo.processInfo.environment["VERODESK_PROVA_AVVISI"] == nil ? .none : .readOnly
        w.collectionBehavior = [.canJoinAllSpaces, .stationary, .ignoresCycle, .fullScreenAuxiliary]
        w.contentView = fondo
        w.orderFrontRegardless()
        NSAccessibility.post(element: w, notification: .announcementRequested,
                             userInfo: [.announcement: titolo + ". " + testo, .priority: NSAccessibilityPriorityLevel.high.rawValue])
        avviso = w
        if esito != "attesa" {
            chiusura = Timer.scheduledTimer(withTimeInterval: esito == "errore" ? 7 : 4, repeats: false) { _ in w.orderOut(nil) }
        }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let delegato = Screenshot()
app.delegate = delegato
app.run()
