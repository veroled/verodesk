import AuthenticationServices
import SwiftUI
import VeroLEDUI

struct HomeView: View {
    @Bindable var store: AppStore
    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
    @Environment(\.colorScheme) private var colorScheme
    @Environment(\.vero) private var vero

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
            .background(vero.bg.ignoresSafeArea())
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
                DeviceEditorSheet(
                    existing: nil,
                    initialAutoConnect: false,
                    l10n: l10n
                ) { name, code, os, pin, mac, autoConnect in
                    let ok = await store.saveDevice(name: name, code: code, os: os, pin: pin, mac: mac)
                    if ok {
                        store.setAutoConnect(for: code, enabled: autoConnect)
                    }
                    return ok
                }
            }
            .sheet(item: $editingDevice) { dev in
                DeviceEditorSheet(
                    existing: dev,
                    initialAutoConnect: store.isAutoConnectEnabled(for: dev),
                    l10n: l10n
                ) { name, code, os, pin, mac, autoConnect in
                    let ok = await store.saveDevice(name: name, code: code, os: os, pin: pin, mac: mac)
                    if ok {
                        store.setAutoConnect(for: code, enabled: autoConnect)
                    }
                    return ok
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
                VeroOfficialVMark()
                    .fill(vero.text)
                    .frame(width: 16, height: 19)
            }
            .frame(width: 38, height: 38)
            .vdLiquidGlass(in: RoundedRectangle(cornerRadius: 11, style: .continuous))

            VStack(alignment: .leading, spacing: 1) {
                Text("VERODESK")
                    .font(.headline.weight(.semibold))
                    .tracking(2.0)
                    .foregroundStyle(vero.text)
                Text(l10n.t("subtitle"))
                    .font(.footnote)
                    .foregroundStyle(vero.mute)
            }

            Spacer()

            VDGlassGroup(spacing: 8) {
                HStack(spacing: 8) {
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
                            .foregroundStyle(vero.text)
                            .padding(.horizontal, 12)
                            .frame(height: 36)
                            .vdLiquidGlass(in: Capsule(), interactive: true)
                    }
                    .accessibilityLabel("Language")

                    Button {
                        Task { await store.refreshDevices() }
                    } label: {
                        Image(systemName: "arrow.clockwise")
                            .symbolRenderingMode(.hierarchical)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(vero.text)
                            .frame(width: 36, height: 36)
                            .vdLiquidGlass(in: Circle(), interactive: true)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Aggiorna stato dispositivi")
                }
            }
        }
    }

    private func bannerView(text: String, isError: Bool) -> some View {
        let accent = isError ? vero.warn : vero.ok
        return HStack(spacing: 10) {
            Image(systemName: isError ? "exclamationmark.triangle.fill" : "checkmark.circle.fill")
                .symbolRenderingMode(.hierarchical)
                .foregroundStyle(accent)
            Text(text)
                .font(.footnote)
                .foregroundStyle(vero.text)
                .frame(maxWidth: .infinity, alignment: .leading)
            Button {
                store.bannerMessage = nil
            } label: {
                Image(systemName: "xmark")
                    .font(.caption.weight(.bold))
                    .foregroundStyle(vero.mute)
            }
            .buttonStyle(.plain)
        }
        .padding(14)
        .vdConcentricSurface(accent.opacity(0.14), highlight: accent.opacity(0.35), minimumRadius: 16)
    }

    private var accountCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            if let user = store.user {
                HStack(spacing: 12) {
                    Image(systemName: "person.crop.circle.fill")
                        .symbolRenderingMode(.hierarchical)
                        .font(.title2)
                        .foregroundStyle(vero.azione)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(user.name.isEmpty ? user.email : user.name)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(vero.text)
                        Text("Account \(user.provider == "google" ? "Google" : "Apple") · \(l10n.t("account_encrypted"))")
                            .font(.caption)
                            .foregroundStyle(vero.mute)
                    }
                    Spacer()
                }
                VDGlassGroup(spacing: 10) {
                    HStack(spacing: 10) {
                        Button(l10n.t("sign_out")) {
                            store.signOut()
                        }
                        .font(.footnote.weight(.semibold))
                        .vdGlassSecondaryAction(.small)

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
                        .vdGlassSecondaryAction(.small)
                        .disabled(store.isDeletingAccount)
                    }
                }
            } else {
                VStack(alignment: .leading, spacing: 10) {
                    Text(l10n.t("sync_eyebrow"))
                        .font(.caption2.weight(.semibold))
                        .tracking(1.1)
                        .foregroundStyle(vero.azione)
                    Text(l10n.t("sync_desc"))
                        .font(.footnote)
                        .foregroundStyle(vero.mute)
                    SignInWithAppleButton(.signIn) { request in
                        request.requestedScopes = [.fullName, .email]
                    } onCompletion: { result in
                        Task { await store.handleAppleSignIn(result: result) }
                    }
                    .signInWithAppleButtonStyle(colorScheme == .dark ? .white : .black)
                    .frame(height: 44)
                    .clipShape(Capsule())

                    Button {
                        store.signInWithGoogle()
                    } label: {
                        HStack(spacing: 8) {
                            if store.isSigningInGoogle {
                                ProgressView()
                                    .controlSize(.small)
                            } else {
                                Image(systemName: "g.circle.fill")
                                    .symbolRenderingMode(.hierarchical)
                                    .font(.headline)
                            }
                            Text(l10n.t("sign_in_google"))
                                .font(.subheadline.weight(.semibold))
                        }
                        .foregroundStyle(vero.text)
                        .frame(maxWidth: .infinity)
                        .frame(height: 44)
                        .vdLiquidGlass(in: Capsule(), interactive: true)
                    }
                    .buttonStyle(.plain)
                    .disabled(store.isSigningInGoogle)
                }
            }
        }
        .padding(18)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
    }

    private var devicesCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text(store.isSignedIn ? l10n.t("devices_personal") : l10n.t("devices_quick"))
                        .font(.caption2.weight(.semibold))
                        .tracking(1.1)
                        .foregroundStyle(vero.azione)
                    Text(l10n.t("devices_title"))
                        .font(.headline)
                        .foregroundStyle(vero.text)
                }
                Spacer()
                Button {
                    showAddSheet = true
                } label: {
                    Label(l10n.t("add"), systemImage: "plus")
                        .font(.footnote.weight(.semibold))
                }
                .vdGlassSecondaryAction(.small)
            }

            if store.isLoadingDevices && store.devices.isEmpty {
                HStack(spacing: 10) {
                    ProgressView()
                    Text("Aggiornamento stato dispositivi...")
                        .font(.footnote)
                        .foregroundStyle(vero.mute)
                }
                .padding(.vertical, 8)
            } else if store.devices.isEmpty {
                Text(l10n.t("devices_empty"))
                    .font(.footnote)
                    .foregroundStyle(vero.mute)
                    .padding(.vertical, 4)
            } else {
                LazyVStack(spacing: 12) {
                    ForEach(store.devices) { device in
                        deviceRow(device)
                    }
                }
            }
        }
        .padding(20)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
    }

    private func deviceRow(_ device: VeroDevice) -> some View {
        let isAuto = store.isAutoConnectEnabled(for: device)
        return VStack(alignment: .leading, spacing: 10) {
            HStack {
                HStack(spacing: 8) {
                    Image(systemName: device.os.lowercased().contains("mac") ? "laptopcomputer" : "desktopcomputer")
                        .symbolRenderingMode(.hierarchical)
                        .foregroundStyle(vero.text)
                    Text(device.name)
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(vero.text)
                }
                Spacer()
                HStack(spacing: 6) {
                    Circle()
                        .fill(device.online ? vero.ok : vero.faint)
                        .frame(width: 8, height: 8)
                    Text(device.online ? "Online" : "Offline")
                        .font(.caption.weight(.medium))
                        .foregroundStyle(device.online ? vero.ok : vero.mute)
                }
            }

            HStack(spacing: 8) {
                Text(device.formattedCode)
                    .font(.system(.footnote, design: .monospaced, weight: .medium))
                    .monospacedDigit()
                    .foregroundStyle(vero.mute)
                if !device.os.isEmpty {
                    Text("· \(device.os)")
                        .font(.caption)
                        .foregroundStyle(vero.mute)
                }
                if isAuto {
                    Label(l10n.t("auto_badge"), systemImage: "bolt.fill")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(vero.azioneTesto)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 2)
                        .background(vero.azione.opacity(0.16), in: Capsule())
                }
                if device.hasPin {
                    Text("PIN")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(vero.ok)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 2)
                        .background(vero.ok.opacity(0.14), in: Capsule())
                }
                if device.hasMac {
                    Text("WoL")
                        .font(.caption2.weight(.semibold))
                        .foregroundStyle(vero.warn)
                        .padding(.horizontal, 7)
                        .padding(.vertical, 2)
                        .background(vero.warn.opacity(0.16), in: Capsule())
                }
            }

            VDGlassGroup(spacing: 8) {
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
                        }
                        .vdGlassProminentAction(.regular)
                        .tint(.orange)
                        .disabled(store.wakingDeviceIds.contains(device.id))
                    } else {
                        Button {
                            store.connectToDevice(device)
                        } label: {
                            Text("Connetti")
                                .font(.subheadline.weight(.semibold))
                                .frame(maxWidth: .infinity)
                        }
                        .vdGlassProminentAction(.regular)
                    }

                    Button {
                        store.setAutoConnect(for: device.code, enabled: !isAuto)
                    } label: {
                        Image(systemName: isAuto ? "bolt.fill" : "bolt")
                            .foregroundStyle(isAuto ? vero.azione : vero.text)
                            .frame(width: 24, height: 22)
                    }
                    .vdGlassSecondaryAction(.small)
                    .accessibilityLabel(l10n.t("auto_connect"))

                    Button {
                        editingDevice = device
                    } label: {
                        Image(systemName: "pencil")
                            .frame(width: 24, height: 22)
                    }
                    .vdGlassSecondaryAction(.small)
                    .accessibilityLabel("Modifica \(device.name)")

                    Button(role: .destructive) {
                        Task { await store.deleteDevice(device) }
                    } label: {
                        Image(systemName: "trash")
                            .frame(width: 24, height: 22)
                    }
                    .vdGlassSecondaryAction(.small)
                    .accessibilityLabel("Rimuovi \(device.name)")
                }
            }
        }
        .padding(14)
        .vdConcentricSurface(vero.s2, highlight: vero.vetroLuce, minimumRadius: 16)
    }

    private var connectCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(l10n.t("connect_eyebrow"))
                .font(.caption2.weight(.semibold))
                .tracking(1.1)
                .foregroundStyle(vero.azione)
            Text(l10n.t("connect_title"))
                .font(.title3.weight(.semibold))
                .foregroundStyle(vero.text)

            VStack(alignment: .leading, spacing: 6) {
                Text(l10n.t("id_label"))
                    .font(.caption)
                    .foregroundStyle(vero.mute)
                TextField("482-917-305", text: Binding(
                    get: { store.quickCode },
                    set: { store.quickCode = VeroCodeFormatter.format($0) }
                ))
                .keyboardType(.numberPad)
                .font(.system(.title3, design: .monospaced, weight: .semibold))
                .monospacedDigit()
                .foregroundStyle(vero.text)
                .environment(\.layoutDirection, .leftToRight)
                .padding(14)
                .vdConcentricSurface(vero.s2, highlight: vero.vetroLuce, minimumRadius: 14)
            }

            VStack(alignment: .leading, spacing: 6) {
                Text(l10n.t("pin_label"))
                    .font(.caption)
                    .foregroundStyle(vero.mute)
                SecureField(l10n.t("pin_placeholder"), text: $store.quickPin)
                    .foregroundStyle(vero.text)
                    .padding(14)
                    .vdConcentricSurface(vero.s2, highlight: vero.vetroLuce, minimumRadius: 14)
            }

            Toggle(l10n.t("remember_toggle"), isOn: $store.rememberQuickDevice)
                .font(.footnote)
                .foregroundStyle(vero.mute)

            Button {
                store.connectQuick()
            } label: {
                Text(l10n.t("connect_btn"))
                    .font(.headline)
                    .frame(maxWidth: .infinity)
            }
            .vdGlassProminentAction(.large)
        }
        .padding(20)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
    }

    private var sponsorCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("SPONSOR · MANTIENE VERODESK GRATIS")
                    .font(.caption2.weight(.semibold))
                    .tracking(0.8)
                    .foregroundStyle(vero.mute)
                Spacer()
                Text("VC7 · 7M DIN")
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(vero.text)
                    .padding(.horizontal, 9)
                    .padding(.vertical, 3)
                    .background(vero.s2, in: Capsule())
            }

            Text("VC7 · VEROLED Core")
                .font(.headline)
                .foregroundStyle(vero.text)

            Text("Centrale di regia locale 7 moduli DIN 100% SELV: vetro fumé dead-front, dissipazione passiva, PoE e bus KNX / RS-485 isolati. Zero pubblicità sullo schermo remoto.")
                .font(.footnote)
                .foregroundStyle(vero.mute)

            if let url = URL(string: "https://veroled.com/hardware/vc7/?utm_source=verodesk-ios&utm_medium=sponsor&utm_campaign=vc7-core") {
                Link(destination: url) {
                    Text("Scopri VC7 Core")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(vero.pienoTesto)
                        .padding(.horizontal, 16)
                        .padding(.vertical, 9)
                        .background(vero.pienoFondo, in: Capsule())
                }
            }
        }
        .padding(20)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
    }

    private var diagnosticsRow: some View {
        VStack(alignment: .leading, spacing: 6) {
            Toggle(l10n.t("diag_toggle"), isOn: $inviaErrori)
                .font(.subheadline)
                .foregroundStyle(vero.text)
                .onChange(of: inviaErrori) { _, attivo in
                    Task { await Diagnostica.condivisa.consensoCambiato(attivo: attivo) }
                }
            Text(l10n.t("diag_note"))
                .font(.caption)
                .foregroundStyle(vero.mute)
        }
        .padding(20)
        .vdConcentricSurface(vero.s1, highlight: vero.vetroLuce, minimumRadius: 22)
    }

    private var footerLinks: some View {
        HStack(spacing: 16) {
            if let privacyURL = URL(string: "https://desk.verotek.io/privacy/") {
                Link(l10n.t("privacy"), destination: privacyURL)
            }
            Text("·")
                .foregroundStyle(vero.faint)
            if let supportURL = URL(string: "https://desk.verotek.io/privacy/#supporto") {
                Link(l10n.t("support"), destination: supportURL)
            }
            Text("·")
                .foregroundStyle(vero.faint)
            Button("v1.1.2 · Novità") {
                showWhatsNewSheet = true
            }
            .buttonStyle(.plain)
            .foregroundStyle(vero.text)
            Spacer()
            Text("© 2026 VEROLED S.R.L.")
                .foregroundStyle(vero.faint)
        }
        .font(.caption)
        .foregroundStyle(vero.mute)
        .padding(.horizontal, 4)
        .padding(.top, 4)
    }
}

struct DeviceEditorSheet: View {
    let existing: VeroDevice?
    let initialAutoConnect: Bool
    let l10n: L10n
    let onSave: (String, String, String, String, String, Bool) async -> Bool

    @Environment(\.dismiss) private var dismiss
    @State private var name = ""
    @State private var code = ""
    @State private var os = "Windows"
    @State private var pin = ""
    @State private var mac = ""
    @State private var autoConnect = false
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
                Section {
                    Toggle(l10n.t("auto_connect"), isOn: $autoConnect)
                } footer: {
                    Text(l10n.t("auto_connect_desc"))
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
                            let ok = await onSave(name, code, os, pin, mac, autoConnect)
                            isSaving = false
                            if ok { dismiss() }
                        }
                    }
                    .disabled(isSaving || VeroCodeFormatter.normalize(code) == nil || name.trimmingCharacters(in: .whitespaces).isEmpty)
                }
            }
            .onAppear {
                autoConnect = initialAutoConnect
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
