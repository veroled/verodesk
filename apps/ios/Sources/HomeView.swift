import AuthenticationServices
import SwiftUI

struct HomeView: View {
    @Bindable var store: AppStore
    @Environment(\.horizontalSizeClass) private var horizontalSizeClass

    private enum HomeMode: Hashable {
        case control
        case assist
    }

    @State private var mode: HomeMode = .control
    @State private var showAddSheet = false
    @State private var editingDevice: VeroDevice?
    @State private var showDeleteAccountConfirm = false
    @State private var showWhatsNewSheet = false

    private var l10n: L10n { L10n(lang: store.language) }
    @AppStorage(Diagnostica.chiaveConsenso) private var inviaErrori = false

    private let bg = Color(.systemBackground)
    private let surface = Color(.secondarySystemBackground)
    private let border = Color.white.opacity(0.1)

    private var isBroadcastExtensionEmbedded: Bool {
        if let plugInsURL = Bundle.main.builtInPlugInsURL {
            return FileManager.default.fileExists(atPath: plugInsURL.appendingPathComponent("VeroDeskBroadcast.appex").path)
        }
        return false
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 20) {
                    headerRow

                    if isBroadcastExtensionEmbedded {
                        Picker("", selection: $mode) {
                            Text(l10n.t("tab_control")).tag(HomeMode.control)
                            Text(l10n.t("tab_assist")).tag(HomeMode.assist)
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                    }

                    if let msg = store.bannerMessage, !msg.isEmpty {
                        bannerView(text: msg, isError: store.bannerIsError)
                    }

                    if mode == .assist {
                        if horizontalSizeClass == .regular {
                            HStack(alignment: .top, spacing: 20) {
                                AssistHostView(store: store, l10n: l10n)
                                    .frame(maxWidth: .infinity)
                                VStack(spacing: 20) {
                                    accountCard
                                    sponsorCard
                                }
                                .frame(width: 340)
                            }
                        } else {
                            AssistHostView(store: store, l10n: l10n)
                            accountCard
                            sponsorCard
                        }
                    } else if horizontalSizeClass == .regular {
                        HStack(alignment: .top, spacing: 20) {
                            VStack(spacing: 20) {
                                devicesCard
                                connectCard
                            }
                            .frame(maxWidth: .infinity)

                            VStack(spacing: 20) {
                                accountCard
                                sponsorCard
                            }
                            .frame(width: 340)
                        }
                    } else {
                        accountCard
                        devicesCard
                        connectCard
                        sponsorCard
                    }

                    diagnosticsRow
                    footerLinks
                }
                .padding(.horizontal, 18)
                .padding(.vertical, 16)
                .frame(maxWidth: 1120)
                .frame(maxWidth: .infinity)
            }
            .background(bg.ignoresSafeArea())
            .refreshable {
                await store.refreshDevices()
            }
            .toolbar(.hidden, for: .navigationBar)
            .confirmationDialog(
                l10n.t("delete_confirm_title"),
                isPresented: $showDeleteAccountConfirm,
                titleVisibility: .visible
            ) {
                Button(l10n.t("delete_confirm_action"), role: .destructive) {
                    Task { await store.deleteAccount() }
                }
                Button(l10n.t("cancel"), role: .cancel) {}
            } message: {
                Text(l10n.t("delete_confirm_msg"))
            }
            .sheet(isPresented: $showAddSheet) {
                DeviceEditorSheet(existing: nil) { name, code, os, pin, mac in
                    await store.saveDevice(name: name, code: code, os: os, pin: pin, mac: mac)
                }
            }
            .sheet(item: $editingDevice) { dev in
                DeviceEditorSheet(existing: dev) { name, code, os, pin, mac in
                    await store.saveDevice(name: name, code: code, os: os, pin: pin, mac: mac)
                }
            }
            .sheet(isPresented: $showWhatsNewSheet) {
                WhatsNewSheet()
            }
        }
    }

    private var headerRow: some View {
        HStack(spacing: 12) {
            ZStack {
                RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .fill(Color.white.opacity(0.06))
                    .overlay(
                        RoundedRectangle(cornerRadius: 10, style: .continuous)
                            .stroke(border, lineWidth: 1)
                    )
                VeroOfficialVMark()
                    .fill(Color.white)
                    .frame(width: 16, height: 19)
            }
            .frame(width: 36, height: 36)

            VStack(alignment: .leading, spacing: 1) {
                Text("VERODESK")
                    .font(.system(.headline, design: .default, weight: .semibold))
                    .tracking(2.0)
                    .foregroundStyle(.white)
                Text(l10n.t("subtitle"))
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }

            Spacer()

            Menu {
                ForEach(AppLanguage.allCases) { lang in
                    Button {
                        store.setLanguage(lang)
                    } label: {
                        HStack {
                            Text(lang.shortLabel)
                            if store.language == lang {
                                Image(systemName: "checkmark")
                            }
                        }
                    }
                }
            } label: {
                Text(store.language.shortLabel)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(.white)
                    .padding(.horizontal, 10)
                    .frame(height: 36)
                    .background(.ultraThinMaterial, in: Capsule())
            }
            .accessibilityLabel("Language")

            Button {
                Task { await store.refreshDevices() }
            } label: {
                Image(systemName: "arrow.clockwise")
                    .symbolRenderingMode(.hierarchical)
                    .font(.subheadline.weight(.semibold))
                    .frame(width: 36, height: 36)
                    .background(.ultraThinMaterial, in: Circle())
            }
            .accessibilityLabel("Aggiorna stato dispositivi")
        }
    }

    private func bannerView(text: String, isError: Bool) -> some View {
        HStack(spacing: 10) {
            Image(systemName: isError ? "exclamationmark.triangle.fill" : "checkmark.circle.fill")
                .symbolRenderingMode(.hierarchical)
                .foregroundStyle(isError ? Color.orange : Color.green)
            Text(text)
                .font(.footnote)
                .foregroundStyle(.white)
                .frame(maxWidth: .infinity, alignment: .leading)
            Button {
                store.bannerMessage = nil
            } label: {
                Image(systemName: "xmark")
                    .font(.caption.weight(.bold))
                    .foregroundStyle(.secondary)
            }
        }
        .padding(12)
        .background(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .fill((isError ? Color.orange : Color.green).opacity(0.14))
                .overlay(
                    RoundedRectangle(cornerRadius: 12, style: .continuous)
                        .stroke((isError ? Color.orange : Color.green).opacity(0.35), lineWidth: 1)
                )
        )
    }

    private var accountCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            if let user = store.user {
                HStack(spacing: 12) {
                    Image(systemName: "person.crop.circle.fill")
                        .symbolRenderingMode(.hierarchical)
                        .font(.title2)
                        .foregroundStyle(Color.accentColor)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(user.name.isEmpty ? user.email : user.name)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(.white)
                        Text("Account \(user.provider == "google" ? "Google" : "Apple") · \(l10n.t("account_encrypted"))")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                }
                HStack(spacing: 10) {
                    Button(l10n.t("sign_out")) {
                        store.signOut()
                    }
                    .font(.footnote.weight(.semibold))
                    .buttonStyle(.bordered)
                    .controlSize(.small)

                    Spacer()

                    Button(role: .destructive) {
                        showDeleteAccountConfirm = true
                    } label: {
                        if store.isDeletingAccount {
                            ProgressView()
                                .controlSize(.small)
                        } else {
                            Label(l10n.t("delete_account"), systemImage: "trash")
                                .font(.footnote.weight(.medium))
                        }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                    .disabled(store.isDeletingAccount)
                }
            } else {
                VStack(alignment: .leading, spacing: 10) {
                    Text(l10n.t("sync_eyebrow"))
                        .font(.caption2.weight(.semibold))
                        .tracking(1.1)
                        .foregroundStyle(Color.accentColor)
                    Text(l10n.t("sync_desc"))
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                    SignInWithAppleButton(.signIn) { request in
                        request.requestedScopes = [.fullName, .email]
                    } onCompletion: { result in
                        Task { await store.handleAppleSignIn(result: result) }
                    }
                    .signInWithAppleButtonStyle(.white)
                    .frame(height: 44)
                    .clipShape(RoundedRectangle(cornerRadius: 11, style: .continuous))

                    Button {
                        store.signInWithGoogle()
                    } label: {
                        HStack(spacing: 8) {
                            if store.isSigningInGoogle {
                                ProgressView()
                                    .controlSize(.small)
                                    .tint(.white)
                            } else {
                                Image(systemName: "g.circle.fill")
                                    .symbolRenderingMode(.hierarchical)
                                    .font(.headline)
                            }
                            Text(l10n.t("sign_in_google"))
                                .font(.subheadline.weight(.semibold))
                        }
                        .foregroundStyle(.white)
                        .frame(maxWidth: .infinity)
                        .frame(height: 44)
                        .background(
                            RoundedRectangle(cornerRadius: 11, style: .continuous)
                                .fill(Color.white.opacity(0.08))
                                .overlay(
                                    RoundedRectangle(cornerRadius: 11, style: .continuous)
                                        .stroke(border, lineWidth: 1)
                                )
                        )
                    }
                    .buttonStyle(.plain)
                    .disabled(store.isSigningInGoogle)
                }
            }
        }
        .padding(16)
        .background(
            RoundedRectangle(cornerRadius: 16, style: .continuous)
                .fill(surface)
                .overlay(
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private var devicesCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text(store.isSignedIn ? l10n.t("devices_personal") : l10n.t("devices_quick"))
                        .font(.caption2.weight(.semibold))
                        .tracking(1.1)
                        .foregroundStyle(Color.accentColor)
                    Text(l10n.t("devices_title"))
                        .font(.headline)
                        .foregroundStyle(.white)
                }
                Spacer()
                Button {
                    showAddSheet = true
                } label: {
                    Label(l10n.t("add"), systemImage: "plus")
                        .font(.footnote.weight(.semibold))
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
            }

            if store.isLoadingDevices && store.devices.isEmpty {
                HStack(spacing: 10) {
                    ProgressView()
                    Text("Aggiornamento stato dispositivi...")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
                .padding(.vertical, 8)
            } else if store.devices.isEmpty {
                Text(l10n.t("devices_empty"))
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    .padding(.vertical, 4)
            } else {
                LazyVStack(spacing: 10) {
                    ForEach(store.devices) { device in
                        deviceRow(device)
                    }
                }
            }
        }
        .padding(18)
        .background(
            RoundedRectangle(cornerRadius: 16, style: .continuous)
                .fill(surface)
                .overlay(
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private func deviceRow(_ device: VeroDevice) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                HStack(spacing: 8) {
                    Image(systemName: device.os.lowercased().contains("mac") ? "laptopcomputer" : "desktopcomputer")
                        .symbolRenderingMode(.hierarchical)
                        .foregroundStyle(.white)
                    Text(device.name)
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(.white)
                }
                Spacer()
                HStack(spacing: 6) {
                    Circle()
                        .fill(device.online ? Color.green : Color.gray.opacity(0.6))
                        .frame(width: 8, height: 8)
                    Text(device.online ? "Online" : "Offline")
                        .font(.caption)
                        .foregroundStyle(device.online ? Color.green : .secondary)
                }
            }

            HStack(spacing: 8) {
                Text(device.formattedCode)
                    .font(.system(.footnote, design: .monospaced, weight: .medium))
                    .monospacedDigit()
                    .foregroundStyle(.secondary)
                if !device.os.isEmpty {
                    Text("· \(device.os)")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
                if device.hasPin {
                    Text("Password salvata")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(Color.green)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 2)
                        .background(Color.green.opacity(0.14), in: Capsule())
                }
                if device.hasMac {
                    Text("WoL")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(Color.orange)
                        .padding(.horizontal, 7)
                        .padding(.vertical, 2)
                        .background(Color.orange.opacity(0.14), in: Capsule())
                }
            }

            HStack(spacing: 8) {
                if !device.online && device.hasMac {
                    Button {
                        Task { await store.wakeDevice(device) }
                    } label: {
                        HStack(spacing: 6) {
                            if store.wakingDeviceIds.contains(device.id) {
                                ProgressView()
                                    .controlSize(.small)
                            } else {
                                Image(systemName: "power")
                            }
                            Text(store.wakingDeviceIds.contains(device.id) ? "Accensione…" : "Accendi PC")
                                .font(.subheadline.weight(.semibold))
                        }
                        .frame(maxWidth: .infinity)
                        .frame(height: 36)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.orange)
                    .disabled(store.wakingDeviceIds.contains(device.id))
                } else {
                    Button {
                        store.connectToDevice(device)
                    } label: {
                        Text("Connetti")
                            .font(.subheadline.weight(.semibold))
                            .frame(maxWidth: .infinity)
                            .frame(height: 36)
                    }
                    .buttonStyle(.borderedProminent)
                }

                Button {
                    editingDevice = device
                } label: {
                    Image(systemName: "pencil")
                        .frame(width: 36, height: 36)
                }
                .buttonStyle(.bordered)
                .accessibilityLabel("Modifica \(device.name)")

                Button(role: .destructive) {
                    Task { await store.deleteDevice(device) }
                } label: {
                    Image(systemName: "trash")
                        .frame(width: 36, height: 36)
                }
                .buttonStyle(.bordered)
                .accessibilityLabel("Rimuovi \(device.name)")
            }
        }
        .padding(14)
        .background(
            RoundedRectangle(cornerRadius: 12, style: .continuous)
                .fill(bg)
                .overlay(
                    RoundedRectangle(cornerRadius: 12, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private var connectCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(l10n.t("connect_eyebrow"))
                .font(.caption2.weight(.semibold))
                .tracking(1.1)
                .foregroundStyle(Color.accentColor)
            Text(l10n.t("connect_title"))
                .font(.title3.weight(.semibold))
                .foregroundStyle(.white)

            VStack(alignment: .leading, spacing: 6) {
                Text(l10n.t("id_label"))
                    .font(.caption)
                    .foregroundStyle(.secondary)
                TextField("482-917-305", text: Binding(
                    get: { store.quickCode },
                    set: { store.quickCode = VeroCodeFormatter.format($0) }
                ))
                .keyboardType(.numberPad)
                .font(.system(.title3, design: .monospaced, weight: .semibold))
                .monospacedDigit()
                .environment(\.layoutDirection, .leftToRight)
                .padding(12)
                .background(
                    RoundedRectangle(cornerRadius: 11, style: .continuous)
                        .fill(bg)
                        .overlay(
                            RoundedRectangle(cornerRadius: 11, style: .continuous)
                                .stroke(border, lineWidth: 1)
                        )
                )
            }

            VStack(alignment: .leading, spacing: 6) {
                Text(l10n.t("pin_label"))
                    .font(.caption)
                    .foregroundStyle(.secondary)
                SecureField(l10n.t("pin_placeholder"), text: $store.quickPin)
                    .padding(12)
                    .background(
                        RoundedRectangle(cornerRadius: 11, style: .continuous)
                            .fill(bg)
                            .overlay(
                                RoundedRectangle(cornerRadius: 11, style: .continuous)
                                    .stroke(border, lineWidth: 1)
                            )
                    )
            }

            Toggle(l10n.t("remember_toggle"), isOn: $store.rememberQuickDevice)
                .font(.footnote)
                .foregroundStyle(.secondary)

            Button {
                store.connectQuick()
            } label: {
                Text(l10n.t("connect_btn"))
                    .font(.headline)
                    .frame(maxWidth: .infinity)
                    .frame(height: 46)
            }
            .buttonStyle(.borderedProminent)
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        }
        .padding(18)
        .background(
            RoundedRectangle(cornerRadius: 16, style: .continuous)
                .fill(surface)
                .overlay(
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private var sponsorCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("SPONSOR · MANTIENE VERODESK GRATIS")
                    .font(.caption2.weight(.semibold))
                    .tracking(0.8)
                    .foregroundStyle(.secondary)
                Spacer()
                Text("VC7 · 7M DIN")
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(.white)
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(Color.white.opacity(0.08), in: Capsule())
            }

            Text("VC7 · VEROLED Core")
                .font(.headline)
                .foregroundStyle(.white)

            Text("Centrale di regia locale 7 moduli DIN 100% SELV: vetro fumé dead-front, dissipazione passiva, PoE e bus KNX / RS-485 isolati. Zero pubblicità sullo schermo remoto.")
                .font(.footnote)
                .foregroundStyle(.secondary)

            if let url = URL(string: "https://veroled.com/hardware/vc7/?utm_source=verodesk-ios&utm_medium=sponsor&utm_campaign=vc7-core") {
                Link(destination: url) {
                    Text("Scopri VC7 Core")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(.black)
                        .padding(.horizontal, 14)
                        .padding(.vertical, 8)
                        .background(Color.white, in: Capsule())
                }
            }
        }
        .padding(18)
        .background(
            RoundedRectangle(cornerRadius: 16, style: .continuous)
                .fill(surface)
                .overlay(
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private var diagnosticsRow: some View {
        VStack(alignment: .leading, spacing: 6) {
            Toggle(l10n.t("diag_toggle"), isOn: $inviaErrori)
                .font(.subheadline)
                .onChange(of: inviaErrori) { _, attivo in
                    Task { await Diagnostica.condivisa.consensoCambiato(attivo: attivo) }
                }
            Text(l10n.t("diag_note"))
                .font(.caption)
                .foregroundStyle(.secondary)
        }
        .padding(18)
        .background(
            RoundedRectangle(cornerRadius: 16, style: .continuous)
                .fill(surface)
                .overlay(
                    RoundedRectangle(cornerRadius: 16, style: .continuous)
                        .stroke(border, lineWidth: 1)
                )
        )
    }

    private var footerLinks: some View {
        HStack(spacing: 16) {
            if let privacyURL = URL(string: "https://desk.verotek.io/privacy/") {
                Link(l10n.t("privacy"), destination: privacyURL)
            }
            Text("·")
                .foregroundStyle(.tertiary)
            if let supportURL = URL(string: "https://desk.verotek.io/privacy/#supporto") {
                Link(l10n.t("support"), destination: supportURL)
            }
            Text("·")
                .foregroundStyle(.tertiary)
            Button("v1.1.0 · Novità") {
                showWhatsNewSheet = true
            }
            .buttonStyle(.plain)
            .foregroundStyle(.white)
            Spacer()
            Text("© 2026 VEROLED S.R.L.")
                .foregroundStyle(.tertiary)
        }
        .font(.caption)
        .foregroundStyle(.secondary)
        .padding(.horizontal, 4)
        .padding(.top, 4)
    }
}

struct DeviceEditorSheet: View {
    let existing: VeroDevice?
    let onSave: (String, String, String, String, String) async -> Bool

    @Environment(\.dismiss) private var dismiss
    @State private var name = ""
    @State private var code = ""
    @State private var os = "Windows"
    @State private var pin = ""
    @State private var mac = ""
    @State private var isSaving = false

    var body: some View {
        NavigationStack {
            Form {
                Section("Dettagli PC") {
                    TextField("Nome (es. Workstation Ufficio)", text: $name)
                    TextField("ID VeroDesk (9 cifre)", text: Binding(
                        get: { code },
                        set: { code = VeroCodeFormatter.format($0) }
                    ))
                    .keyboardType(.numberPad)
                    .font(.system(.body, design: .monospaced))
                    Picker("Sistema operativo", selection: $os) {
                        Text("Windows").tag("Windows")
                        Text("macOS").tag("macOS")
                    }
                }
                Section("Password / PIN (cifrato AES-256-GCM)") {
                    SecureField("Password o PIN opzionale", text: $pin)
                }
                Section("Wake-on-LAN (opzionale)") {
                    TextField("MAC Address (es. B4:2E:99:A8:FE:4A)", text: $mac)
                        .textInputAutocapitalization(.characters)
                        .autocorrectionDisabled()
                        .font(.system(.body, design: .monospaced))
                }
            }
            .navigationTitle(existing == nil ? "Nuovo dispositivo" : "Modifica dispositivo")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Annulla") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Salva") {
                        isSaving = true
                        Task {
                            let ok = await onSave(name, code, os, pin, mac)
                            isSaving = false
                            if ok { dismiss() }
                        }
                    }
                    .disabled(isSaving || VeroCodeFormatter.normalize(code) == nil || name.trimmingCharacters(in: .whitespaces).isEmpty)
                }
            }
            .onAppear {
                if let existing {
                    name = existing.name
                    code = existing.formattedCode
                    os = existing.os.isEmpty ? "Windows" : existing.os
                    pin = existing.pin
                    mac = existing.mac ?? ""
                }
            }
        }
    }
}
