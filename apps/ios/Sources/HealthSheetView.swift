import SwiftUI

struct HealthSheetView: View {
    let health: RemoteHealth?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            List {
                if let h = health {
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

                    if !h.lanIPs.isEmpty {
                        Section("Rete LAN") {
                            Text(h.lanIPs.joined(separator: ", "))
                                .font(.system(.footnote, design: .monospaced))
                        }
                    }
                } else {
                    ContentUnavailableView(
                        "Telemetria in attesa",
                        systemImage: "cpu",
                        description: Text("I dati CPU, RAM e dischi arrivano in tempo reale appena il canale P2P è aperto.")
                    )
                }
            }
            .navigationTitle("Salute PC Remoto")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Chiudi") { dismiss() }
                }
            }
        }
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

    private func metricColor(_ pct: Double) -> Color {
        if pct >= 92 { return .red }
        if pct >= 80 { return .orange }
        return .green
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
