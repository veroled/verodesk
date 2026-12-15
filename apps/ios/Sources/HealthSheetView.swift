import SwiftUI
import UIKit

struct HealthSheetView: View {
    @Bindable var rtc: WebRTCClient
    let onDisplayOffAndDisconnect: () -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var eventsFilter = "crash"
    @State private var copiedDiagFeedback = false
    @State private var pendingActionConfirm: RemoteSystemAction?
    @State private var confirmDisplayOffAndExit = false

    private var isMacHost: Bool {
        let osLow = (rtc.health?.os ?? "").lowercased()
        return osLow.contains("mac") || osLow.contains("darwin")
    }

    var body: some View {
        NavigationStack {
            List {
                if let h = rtc.health {
                    telemetrySections(h)
                } else {
                    ContentUnavailableView(
                        "Telemetria in attesa",
                        systemImage: "cpu",
                        description: Text("I dati CPU, RAM e dischi arrivano in tempo reale appena il canale P2P è aperto.")
                    )
                }

                if !rtc.viewOnly {
                    actionsSection
                }

                eventsSection
            }
            .navigationTitle("Salute PC Remoto")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Chiudi") { dismiss() }
                }
            }
            .onAppear {
                if rtc.eventsReport == nil && !rtc.isLoadingEvents {
                    rtc.requestEvents(filter: eventsFilter, hours: 72)
                }
            }
            .confirmationDialog(
                pendingActionConfirm == .lockScreen ? "Bloccare lo schermo del PC remoto?" : "Riavviare la shell grafica sul PC remoto?",
                isPresented: Binding(
                    get: { pendingActionConfirm != nil },
                    set: { if !$0 { pendingActionConfirm = nil } }
                ),
                titleVisibility: .visible
            ) {
                if let action = pendingActionConfirm {
                    Button("Conferma", role: .destructive) {
                        rtc.sendSystemAction(action)
                        pendingActionConfirm = nil
                    }
                }
                Button("Annulla", role: .cancel) { pendingActionConfirm = nil }
            }
            .confirmationDialog(
                "Spegni monitor remoto e disconnetti?",
                isPresented: $confirmDisplayOffAndExit,
                titleVisibility: .visible
            ) {
                Button("Spegni monitor e esci", role: .destructive) {
                    dismiss()
                    onDisplayOffAndDisconnect()
                }
                Button("Annulla", role: .cancel) {}
            } message: {
                Text("Il monitor andrà in standby DPMS reale mentre il PC continuerà a lavorare normalmente.")
            }
        }
    }

    @ViewBuilder
    private func telemetrySections(_ h: RemoteHealth) -> some View {
        Section("Stato generale") {
            LabeledContent("Host", value: h.hostName)
            LabeledContent("Stato") {
                Text(statusLabel(h.status))
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(statusColor(h.status))
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(statusColor(h.status).opacity(0.16), in: Capsule())
            }
            LabeledContent("Sistema", value: h.os.isEmpty ? "--" : h.os)
            if let ver = h.version, !ver.isEmpty {
                LabeledContent("VeroDesk Host", value: "v\(ver)")
            }
            LabeledContent("GPU", value: h.gpuName.isEmpty ? "--" : h.gpuName)
            LabeledContent("Uptime", value: VeroCodeFormatter.formatUptime(h.uptimeSec))
        }

        Section("CPU & Memoria") {
            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text("CPU")
                    Spacer()
                    Text(String(format: "%.1f%%", h.cpuPercent))
                        .font(.system(.subheadline, design: .monospaced, weight: .semibold))
                        .monospacedDigit()
                }
                ProgressView(value: min(100, max(0, h.cpuPercent)), total: 100)
                    .tint(metricColor(h.cpuPercent))
                if !h.cpuModel.isEmpty {
                    Text("\(h.cpuModel) · \(h.cpuCores) thread")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
            }
            .padding(.vertical, 4)

            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text("Memoria RAM")
                    Spacer()
                    Text(String(format: "%.1f / %.1f GB", h.ramUsedGB, h.ramTotalGB))
                        .font(.system(.subheadline, design: .monospaced, weight: .semibold))
                        .monospacedDigit()
                }
                ProgressView(value: min(100, max(0, h.ramPercent)), total: 100)
                    .tint(metricColor(h.ramPercent))
            }
            .padding(.vertical, 4)
        }

        if !h.disks.isEmpty {
            Section("Dischi locali") {
                ForEach(h.disks) { disk in
                    VStack(alignment: .leading, spacing: 5) {
                        HStack {
                            Text(disk.mount).font(.subheadline.weight(.semibold))
                            Spacer()
                            Text(String(format: "%.1f GB liberi / %.0f GB", disk.freeGB, disk.totalGB))
                                .font(.system(.caption, design: .monospaced))
                                .monospacedDigit()
                                .foregroundStyle(.secondary)
                        }
                        ProgressView(value: min(100, max(0, disk.usedPercent)), total: 100)
                            .tint(statusColor(disk.status))
                    }
                    .padding(.vertical, 2)
                }
            }
        }

        if let wol = h.wol {
            wolSection(wol)
        }

        if !h.lanIPs.isEmpty {
            Section("Rete LAN") {
                Text(h.lanIPs.joined(separator: ", "))
                    .font(.system(.footnote, design: .monospaced))
            }
        }
    }

    @ViewBuilder
    private func wolSection(_ wol: RemoteWolStatus) -> some View {
        let boardText = [wol.boardVendor, wol.boardModel]
            .compactMap { $0 }
            .filter { !$0.isEmpty }
            .joined(separator: " ")
        Section("Accensione remota (WoL)") {
            LabeledContent("Stato OS") {
                Text(wol.ready == true ? "OS Pronto" : "Da verificare")
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(wol.ready == true ? .green : .orange)
            }
            if let mac = wol.mac, !mac.isEmpty {
                LabeledContent("MAC", value: mac)
            }
            if !boardText.isEmpty {
                LabeledContent("Scheda madre", value: boardText)
            }
            if let issues = wol.issues, !issues.isEmpty {
                ForEach(issues, id: \.self) { issue in
                    Text(issue)
                        .font(.caption)
                        .foregroundStyle(.orange)
                }
            }
        }
    }

    private var actionsSection: some View {
        Section("Azioni rapide PC") {
            Button {
                rtc.sendSystemAction(.taskManager)
            } label: {
                Label(isMacHost ? "Monitoraggio Attività" : "Gestione Attività", systemImage: "gauge.with.dots.needle.67percent")
            }

            Button {
                rtc.sendSystemAction(.terminal)
            } label: {
                Label("Apri Terminale", systemImage: "terminal")
            }

            Button {
                pendingActionConfirm = .restartShell
            } label: {
                Label(isMacHost ? "Riavvia Finder" : "Riavvia Esplora Risorse", systemImage: "arrow.triangle.2.circlepath")
            }

            Button {
                pendingActionConfirm = .lockScreen
            } label: {
                Label("Blocca schermo", systemImage: "lock")
            }

            Button {
                rtc.sendSystemAction(.displayOff)
            } label: {
                Label("Spegni monitor (standby DPMS)", systemImage: "display.trianglebadge.exclamationmark")
            }

            Button(role: .destructive) {
                confirmDisplayOffAndExit = true
            } label: {
                Label("Spegni monitor e disconnetti", systemImage: "power")
            }

            if let msg = rtc.lastActionMessage, !msg.isEmpty {
                Text(msg)
                    .font(.caption)
                    .foregroundStyle(rtc.lastActionOk ? Color.secondary : Color.orange)
            }
        }
    }

    private var eventsSection: some View {
        Section {
            Picker("Filtro eventi", selection: $eventsFilter) {
                Text("Crash & Riavvii").tag("crash")
                Text("Errori").tag("errors")
                Text("Sistema").tag("system")
            }
            .pickerStyle(.segmented)
            .onChange(of: eventsFilter) { _, newVal in
                rtc.requestEvents(filter: newVal, hours: newVal == "crash" ? 72 : 24)
            }

            if rtc.isLoadingEvents {
                HStack(spacing: 10) {
                    ProgressView()
                    Text("Lettura Registro Eventi dal PC remoto…")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
            } else if let rep = rtc.eventsReport {
                Text(rep.summary)
                    .font(.footnote.weight(.medium))
                    .foregroundStyle(statusColor(rep.severity))

                if rep.entries.isEmpty {
                    Text("Nessun evento trovato nelle ultime \(rep.hours)h.")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                } else {
                    ForEach(rep.entries.prefix(20)) { ev in
                        eventRowView(ev)
                    }
                }
            } else {
                Button {
                    rtc.requestEvents(filter: eventsFilter, hours: eventsFilter == "crash" ? 72 : 24)
                } label: {
                    Label("Carica Registro Eventi", systemImage: "doc.text.magnifyingglass")
                }
            }

            Button {
                UIPasteboard.general.string = buildDiagnosticReportText()
                copiedDiagFeedback = true
                Task { @MainActor in
                    try? await Task.sleep(for: .seconds(2))
                    copiedDiagFeedback = false
                }
            } label: {
                Label(
                    copiedDiagFeedback ? "Diagnostica copiata negli appunti" : "Copia diagnostica completa",
                    systemImage: copiedDiagFeedback ? "checkmark.circle.fill" : "doc.on.doc"
                )
            }
        } header: {
            HStack {
                Text("Registro Eventi")
                Spacer()
                Button {
                    rtc.requestEvents(filter: eventsFilter, hours: eventsFilter == "crash" ? 72 : 24)
                } label: {
                    Image(systemName: "arrow.clockwise")
                        .font(.caption)
                }
            }
        }
    }

    private func eventRowView(_ ev: RemoteEventEntry) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 6) {
                Text(ev.eventId > 0 ? "ID \(ev.eventId)" : ev.logName)
                    .font(.caption2.weight(.semibold))
                    .padding(.horizontal, 6)
                    .padding(.vertical, 2)
                    .background(eventColor(ev.level).opacity(0.18), in: Capsule())
                    .foregroundStyle(eventColor(ev.level))
                if ev.count > 1 {
                    Text("×\(ev.count)")
                        .font(.caption2.weight(.bold))
                        .foregroundStyle(.orange)
                }
                Text(ev.source)
                    .font(.caption.weight(.semibold))
                    .lineLimit(1)
                Spacer()
                Text(ev.time)
                    .font(.system(.caption2, design: .monospaced))
                    .foregroundStyle(.secondary)
            }
            Text(ev.message)
                .font(.caption)
                .foregroundStyle(.secondary)
                .lineLimit(3)
        }
        .padding(.vertical, 2)
    }

    private func buildDiagnosticReportText() -> String {
        var lines: [String] = ["=== VeroDesk Diagnostica Completa (iOS) ==="]
        if let h = rtc.health {
            lines.append("Host: \(h.hostName) · \(h.os) · Host v\(h.version ?? "0.3.x")")
            lines.append(String(format: "CPU: %.1f%% (%@, %d thread)", h.cpuPercent, h.cpuModel, h.cpuCores))
            lines.append(String(format: "RAM: %.1f / %.1f GB (%.0f%%)", h.ramUsedGB, h.ramTotalGB, h.ramPercent))
            lines.append("GPU: \(h.gpuName) · Uptime: \(VeroCodeFormatter.formatUptime(h.uptimeSec))")
            if !h.lanIPs.isEmpty {
                lines.append("IP LAN: \(h.lanIPs.joined(separator: ", "))")
            }
            if !h.disks.isEmpty {
                let dStr = h.disks.map { String(format: "%@ %.1f/%.0f GB liberi (%@)", $0.mount, $0.freeGB, $0.totalGB, $0.status) }.joined(separator: " | ")
                lines.append("Dischi: \(dStr)")
            }
        }
        if let rep = rtc.eventsReport {
            lines.append("")
            lines.append("Registro Eventi (\(rep.filter), \(rep.hours)h): \(rep.summary)")
            for e in rep.entries.prefix(25) {
                let idTxt = e.eventId > 0 ? "ID \(e.eventId)" : e.logName
                let cntTxt = e.count > 1 ? " [×\(e.count)]" : ""
                lines.append("[\(e.time)] [\(e.level.uppercased())] \(idTxt) · \(e.source)\(cntTxt): \(e.message)")
            }
        }
        return lines.joined(separator: "\n")
    }

    private func statusLabel(_ st: String) -> String {
        switch st {
        case "critical": return "Critico"
        case "warn": return "Attenzione"
        default: return "Ottimo"
        }
    }

    private func statusColor(_ st: String) -> Color {
        switch st {
        case "critical": return .red
        case "warn": return .orange
        default: return .green
        }
    }

    private func eventColor(_ lvl: String) -> Color {
        switch lvl {
        case "critical": return .red
        case "error": return .orange
        case "power": return .blue
        default: return .secondary
        }
    }

    private func metricColor(_ pct: Double) -> Color {
        if pct >= 92 { return .red }
        if pct >= 80 { return .orange }
        return .green
    }
}

struct WhatsNewSheet: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            List {
                Section {
                    releaseRow(
                        icon: "bolt.horizontal.circle",
                        title: "Wake-on-LAN nativo (Wi-Fi LAN + Cloud)",
                        detail: "Accendi un PC spento direttamente da iPhone o iPad: invio simultaneo UDP sulla Wi-Fi locale (anche senza NAS) e via Peer/NAS Relay da fuori ufficio."
                    )
                    releaseRow(
                        icon: "camera.viewfinder",
                        title: "Screenshot 1-tap copiato negli appunti",
                        detail: "Cattura lo schermo remoto dal menu sessione e incollalo subito in chat, email o note."
                    )
                    releaseRow(
                        icon: "doc.text.magnifyingglass",
                        title: "Registro Eventi live e Diagnostica completa",
                        detail: "Controlla crash, spegnimenti imprevisti e errori servizi di Windows/macOS dentro Salute PC con deduplica automatica e copia report in 1 tap."
                    )
                    releaseRow(
                        icon: "display.trianglebadge.exclamationmark",
                        title: "Azioni rapide PC e Spegni monitor (DPMS)",
                        detail: "Apri Gestione Attività o Terminale, blocca lo schermo oppure spegni fisicamente il monitor remoto lasciando acceso il PC."
                    )
                } header: {
                    Text("Versione 1.1.0 · 15 Dicembre 2026")
                }

                Section {
                    releaseRow(
                        icon: "hand.point.up.left",
                        title: "Auto-zoom tastiera e cursore preciso",
                        detail: "Zoom automatico centrato sul campo di testo con ripristino su Invio, accesso rapido con Apple/Google e assistenza schermo da iPhone."
                    )
                } header: {
                    Text("Versione 1.0.0 · 14 Dicembre 2026")
                }
            }
            .navigationTitle("Note di aggiornamento")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Chiudi") { dismiss() }
                }
            }
        }
    }

    private func releaseRow(icon: String, title: String, detail: String) -> some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: icon)
                .symbolRenderingMode(.hierarchical)
                .font(.title3)
                .foregroundStyle(.white)
                .frame(width: 28)
            VStack(alignment: .leading, spacing: 3) {
                Text(title)
                    .font(.subheadline.weight(.semibold))
                Text(detail)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
        .padding(.vertical, 4)
    }
}

struct SessionSummarySheet: View {
    let summary: SessionSummaryData
    let onReconnect: () -> Void
    let onClose: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            VStack(alignment: .leading, spacing: 4) {
                Text("SESSIONE TERMINATA")
                    .font(.caption2.weight(.semibold))
                    .tracking(1.1)
                    .foregroundStyle(Color.accentColor)
                Text("Connessione chiusa in sicurezza")
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(.white)
            }

            HStack(spacing: 12) {
                statBox(label: "ID Host", value: VeroCodeFormatter.format(summary.code))
                statBox(label: "Durata", value: VeroCodeFormatter.formatDuration(summary.durationSec))
                statBox(label: "Latenza", value: summary.avgRttMs.map { "\($0) ms" } ?? "--")
            }

            VStack(alignment: .leading, spacing: 6) {
                Text("SPONSOR · VC7 VEROLED CORE")
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(.secondary)
                Text("Regia locale 7M DIN · 100% SELV · Zero cloud.")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.white)
                if let url = URL(string: "https://veroled.com/hardware/vc7/?utm_source=verodesk-ios&utm_medium=summary&utm_campaign=vc7-core") {
                    Link("Scopri VC7 Core →", destination: url)
                        .font(.footnote.weight(.semibold))
                }
            }
            .padding(14)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color.white.opacity(0.06), in: RoundedRectangle(cornerRadius: 12, style: .continuous))

            HStack(spacing: 10) {
                Button("Riconnetti") { onReconnect() }
                    .buttonStyle(.borderedProminent)
                    .frame(maxWidth: .infinity)
                Button("Torna alla Home") { onClose() }
                    .buttonStyle(.bordered)
                    .frame(maxWidth: .infinity)
            }
        }
        .padding(20)
    }

    private func statBox(label: String, value: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label)
                .font(.caption2)
                .foregroundStyle(.secondary)
            Text(value)
                .font(.system(.subheadline, design: .monospaced, weight: .semibold))
                .monospacedDigit()
                .foregroundStyle(.white)
                .lineLimit(1)
                .minimumScaleFactor(0.75)
        }
        .padding(10)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color.white.opacity(0.05), in: RoundedRectangle(cornerRadius: 10, style: .continuous))
    }
}
