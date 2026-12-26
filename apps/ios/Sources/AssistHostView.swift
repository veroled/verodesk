import ReplayKit
import SwiftUI
import UIKit
import VeroLEDUI

struct BroadcastPickerRepresentable: UIViewRepresentable {
    let preferredExtension: String

    func makeUIView(context: Context) -> RPSystemBroadcastPickerView {
        let picker = RPSystemBroadcastPickerView(frame: CGRect(x: 0, y: 0, width: 52, height: 52))
        picker.preferredExtension = preferredExtension
        picker.showsMicrophoneButton = false
        for subview in picker.subviews {
            if let button = subview as? UIButton {
                button.imageView?.tintColor = .white
            }
        }
        return picker
    }

    func updateUIView(_ uiView: RPSystemBroadcastPickerView, context: Context) {
        uiView.preferredExtension = preferredExtension
    }
}

struct AssistHostView: View {
    @Bindable var store: AppStore
    let l10n: L10n
    @Environment(\.vero) private var vero

    @State private var assistCode: String = ""
    @State private var assistPin: String = ""
    @State private var broadcastState: AssistBroadcastState = .idle
    @State private var broadcastDetail: String = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            VStack(alignment: .leading, spacing: 6) {
                Text(l10n.t("assist_eyebrow"))
                    .font(.caption2.weight(.semibold))
                    .tracking(1.1)
                    .foregroundStyle(vero.azione)
                Text(l10n.t("assist_title"))
                    .font(.title3.weight(.semibold))
                    .foregroundStyle(vero.text)
                Text(l10n.t("assist_desc"))
                    .font(.footnote)
                    .foregroundStyle(vero.mute)
            }

            statusPill

            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    Text(l10n.t("assist_code_label"))
                        .font(.caption2)
                        .foregroundStyle(vero.mute)
                    Text(AssistSharedConfig.formatCode9(assistCode))
                        .font(.system(.headline, design: .monospaced, weight: .bold))
                        .monospacedDigit()
                        .foregroundStyle(vero.text)
                        .environment(\.layoutDirection, .leftToRight)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(14)
                .vdConcentricSurface(vero.s2, highlight: vero.vetroLuce, minimumRadius: 14)

                VStack(alignment: .leading, spacing: 4) {
                    Text(l10n.t("assist_pin_label"))
                        .font(.caption2)
                        .foregroundStyle(vero.mute)
                    Text(AssistSharedConfig.formatPin6(assistPin))
                        .font(.system(.headline, design: .monospaced, weight: .bold))
                        .monospacedDigit()
                        .foregroundStyle(vero.text)
                        .environment(\.layoutDirection, .leftToRight)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(14)
                .vdConcentricSurface(vero.s2, highlight: vero.vetroLuce, minimumRadius: 14)
            }

            VDGlassGroup(spacing: 8) {
                HStack(spacing: 8) {
                    Button {
                        UIPasteboard.general.string = shareMessage
                        store.showBanner(l10n.t("assist_copied"), isError: false)
                    } label: {
                        Label(l10n.t("assist_copy"), systemImage: "doc.on.doc")
                            .font(.footnote.weight(.semibold))
                            .frame(maxWidth: .infinity)
                    }
                    .vdGlassSecondaryAction(.small)

                    ShareLink(item: shareMessage) {
                        Label(l10n.t("assist_share"), systemImage: "square.and.arrow.up")
                            .font(.footnote.weight(.semibold))
                            .frame(maxWidth: .infinity)
                    }
                    .vdGlassSecondaryAction(.small)

                    Button {
                        regenerateCredentials()
                    } label: {
                        Label(l10n.t("assist_regen"), systemImage: "arrow.triangle.2.circlepath")
                            .font(.footnote.weight(.semibold))
                    }
                    .vdGlassSecondaryAction(.small)
                }
            }

            HStack(spacing: 14) {
                ZStack {
                    Circle()
                        .fill(broadcastState == .live ? vero.alarm : vero.azione)
                        .frame(width: 52, height: 52)
                    BroadcastPickerRepresentable(preferredExtension: AssistSharedConfig.broadcastExtensionBundleID)
                        .frame(width: 52, height: 52)
                }

                VStack(alignment: .leading, spacing: 3) {
                    Text(l10n.t("assist_start_title"))
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(vero.text)
                    Text(l10n.t("assist_start_sub"))
                        .font(.caption)
                        .foregroundStyle(vero.mute)
                }
                Spacer()
            }
            .padding(14)
            .vdConcentricSurface(vero.s2, highlight: broadcastState == .live ? vero.alarm.opacity(0.45) : vero.azione.opacity(0.4), minimumRadius: 16)

            Text(l10n.t("assist_android_note"))
                .font(.caption)
                .foregroundStyle(vero.mute)
        }
        .padding(20)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
        .onAppear {
            loadOrCreateCredentials()
            refreshBroadcastState()
        }
        .task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(1.5))
                refreshBroadcastState()
            }
        }
    }

    private var statusPill: some View {
        HStack(spacing: 8) {
            Circle()
                .fill(statusColor)
                .frame(width: 8, height: 8)
            Text(statusText)
                .font(.caption.weight(.semibold))
                .foregroundStyle(statusColor)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        .background(statusColor.opacity(0.14), in: Capsule())
    }

    private var statusColor: Color {
        switch broadcastState {
        case .idle: return vero.mute
        case .waiting: return vero.warn
        case .live: return vero.ok
        case .error: return vero.alarm
        }
    }

    private var statusText: String {
        switch broadcastState {
        case .idle: return l10n.t("assist_state_idle")
        case .waiting: return l10n.t("assist_state_waiting")
        case .live: return l10n.t("assist_state_live")
        case .error: return broadcastDetail.isEmpty ? l10n.t("assist_state_idle") : broadcastDetail
        }
    }

    private var shareMessage: String {
        let fCode = AssistSharedConfig.formatCode9(assistCode)
        return "VeroDesk iOS Assistance\nID: \(fCode)\nPIN: \(assistPin)\nhttps://desk.verotek.io/?assist=\(assistCode)"
    }

    private func loadOrCreateCredentials() {
        let saved = AssistSharedConfig.loadCredentials()
        if saved.code.count == 9, saved.pin.count == 6 {
            assistCode = saved.code
            assistPin = saved.pin
        } else {
            regenerateCredentials()
        }
    }

    private func regenerateCredentials() {
        assistCode = AssistSharedConfig.randomDigits(9)
        assistPin = AssistSharedConfig.randomDigits(6)
        AssistSharedConfig.saveCredentials(code: assistCode, pin: assistPin)
        AssistSharedConfig.setState(.idle)
        refreshBroadcastState()
    }

    private func refreshBroadcastState() {
        let st = AssistSharedConfig.loadState()
        if st.state == .error && broadcastState != .error {
            Diagnostica.segnala(.errore, "condivisione-schermo-interrotta")
        }
        broadcastState = st.state
        broadcastDetail = st.detail
    }
}
