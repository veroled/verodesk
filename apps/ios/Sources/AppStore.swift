import AuthenticationServices
import Foundation
import SwiftUI
import UIKit

@MainActor
private final class WebAuthPresentationContext: NSObject, ASWebAuthenticationPresentationContextProviding {
    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
        if let key = scenes.flatMap(\.windows).first(where: \.isKeyWindow) {
            return key
        }
        if let first = scenes.flatMap(\.windows).first {
            return first
        }
        if let scene = scenes.first {
            return UIWindow(windowScene: scene)
        }
        return ASPresentationAnchor()
    }
}

enum StartupAutoConnect {
    static func targetDevice(
        devices: [VeroDevice],
        preferredCode: String?,
        alreadyAttempted: Bool,
        userDisconnectedManually: Bool,
        isConnected: Bool
    ) -> VeroDevice? {
        guard !alreadyAttempted, !userDisconnectedManually, !isConnected else { return nil }
        guard let preferredCode, !preferredCode.isEmpty else { return nil }
        return devices.first(where: { $0.code == preferredCode && $0.online })
    }
}

@MainActor
@Observable
final class AppStore {
    var user: VeroUser?
    var sessionToken: String?
    var devices: [VeroDevice] = []
    var isLoadingDevices = false
    var isSigningInGoogle = false
    var isDeletingAccount = false
    var wakingDeviceIds: Set<String> = []
    var language: AppLanguage = AppLanguage.detectSystem()
    var bannerMessage: String?
    var bannerIsError = false

    private var webAuthSession: ASWebAuthenticationSession?
    private let webAuthPresenter = WebAuthPresentationContext()

    var quickCode = ""
    var quickPin = ""
    var rememberQuickDevice = true
    var activeSummary: SessionSummaryData?
    var autoConnectCode: String?

    private static let autoConnectKey = "verodesk_autoconnect_code_v1"
    private var didAttemptStartupAutoConnect = false
    private var userDisconnectedManually = false

    let rtc = WebRTCClient()

    init() {
        if let savedLang = AssistSharedConfig.loadLanguage(), let parsed = AppLanguage(rawValue: savedLang) {
            language = parsed
        } else {
            language = AppLanguage.detectSystem()
        }
        autoConnectCode = UserDefaults.standard.string(forKey: Self.autoConnectKey)
        sessionToken = KeychainStore.loadSessionToken()
        devices = KeychainStore.loadLocalDevices()

        rtc.onSessionSummary = { [weak self] summary in
            self?.activeSummary = summary
        }
        rtc.onConnectionError = { [weak self] msg in
            self?.showBanner(msg, isError: true)
        }
        rtc.onUserDisconnect = { [weak self] in
            self?.userDisconnectedManually = true
        }
    }

    func isAutoConnectEnabled(for device: VeroDevice) -> Bool {
        autoConnectCode == device.code
    }

    func setAutoConnect(for code: String, enabled: Bool) {
        let norm = VeroCodeFormatter.normalize(code) ?? code
        if enabled {
            autoConnectCode = norm
            UserDefaults.standard.set(norm, forKey: Self.autoConnectKey)
        } else if autoConnectCode == norm {
            autoConnectCode = nil
            UserDefaults.standard.removeObject(forKey: Self.autoConnectKey)
        }
    }

    func tryStartupAutoConnect() {
        guard let target = StartupAutoConnect.targetDevice(
            devices: devices,
            preferredCode: autoConnectCode,
            alreadyAttempted: didAttemptStartupAutoConnect,
            userDisconnectedManually: userDisconnectedManually,
            isConnected: rtc.isConnected
        ) else { return }
        didAttemptStartupAutoConnect = true
        connectToDevice(target)
    }

    func handleAppBecameActive() {
        if rtc.isConnected {
            rtc.reconnectIfNeededAfterForeground()
        } else if !userDisconnectedManually, autoConnectCode != nil, !didAttemptStartupAutoConnect {
            Task {
                await refreshDevices()
                tryStartupAutoConnect()
            }
        }
    }

    var isSignedIn: Bool {
        user != nil && sessionToken != nil
    }

    func bootstrap() async {
        await VeroDeskAPI.shared.trackEvent("view", meta: ["surface": "ios_app"])
        if let token = sessionToken {
            do {
                if let me = try await VeroDeskAPI.shared.fetchMe(token: token) {
                    self.user = me
                    await refreshDevices()
                    tryStartupAutoConnect()
                    return
                } else {
                    signOut()
                }
            } catch {
                // Mantiene dispositivi locali offline se la rete non risponde
            }
        }
        await refreshLocalOnlineStatus()
        tryStartupAutoConnect()
    }

    func handleAppleSignIn(result: Result<ASAuthorization, Error>) async {
        switch result {
        case .failure(let err):
            let nsErr = err as NSError
            if nsErr.code == ASAuthorizationError.canceled.rawValue { return }
            Diagnostica.segnala(.errore, "accesso-fallito", ["fase": .testo("apple"), "codice_errore": .testo(Diagnostica.codiceErrore(err))])
            showBanner("Accesso con Apple non riuscito: \(err.localizedDescription)", isError: true)

        case .success(let auth):
            guard let cred = auth.credential as? ASAuthorizationAppleIDCredential,
                  let tokenData = cred.identityToken,
                  let idToken = String(data: tokenData, encoding: .utf8)
            else {
                showBanner("Token Apple non disponibile.", isError: true)
                return
            }

            let fullName = [cred.fullName?.givenName, cred.fullName?.familyName]
                .compactMap { $0 }
                .joined(separator: " ")
                .trimmingCharacters(in: .whitespaces)

            do {
                let res = try await VeroDeskAPI.shared.signInWithApple(
                    identityToken: idToken,
                    fullName: fullName.isEmpty ? nil : fullName
                )
                self.sessionToken = res.token
                self.user = res.user
                KeychainStore.saveSessionToken(res.token)
                showBanner("Accesso eseguito come \(res.user.name.isEmpty ? res.user.email : res.user.name).", isError: false)
                await refreshDevices()
            } catch {
                showBanner(error.localizedDescription, isError: true)
            }
        }
    }

    func signInWithGoogle() {
        guard !isSigningInGoogle else { return }
        guard let authURL = URL(string: "https://desk.verotek.io/auth/google?client=ios") else { return }
        isSigningInGoogle = true

        let session = ASWebAuthenticationSession(url: authURL, callbackURLScheme: "verodesk") { [weak self] callbackURL, error in
            Task { @MainActor [weak self] in
                guard let self else { return }
                self.webAuthSession = nil
                self.isSigningInGoogle = false

                if let error {
                    let nsErr = error as NSError
                    if nsErr.domain == ASWebAuthenticationSessionErrorDomain &&
                        nsErr.code == ASWebAuthenticationSessionError.canceledLogin.rawValue {
                        return
                    }
                    Diagnostica.segnala(.errore, "accesso-fallito", ["fase": .testo("google"), "codice_errore": .testo(Diagnostica.codiceErrore(error))])
                    self.showBanner("Accesso con Google non riuscito: \(error.localizedDescription)", isError: true)
                    return
                }

                guard let callbackURL,
                      let comps = URLComponents(url: callbackURL, resolvingAgainstBaseURL: false)
                else {
                    self.showBanner("Risposta Google non valida.", isError: true)
                    return
                }

                if let errCode = comps.queryItems?.first(where: { $0.name == "error" })?.value {
                    self.showBanner("Accesso Google annullato o non riuscito (\(errCode)).", isError: true)
                    return
                }

                guard let ticket = comps.queryItems?.first(where: { $0.name == "ticket" })?.value,
                      !ticket.isEmpty
                else {
                    self.showBanner("Ticket di accesso Google mancante.", isError: true)
                    return
                }

                do {
                    let res = try await VeroDeskAPI.shared.exchangeIosAuthTicket(ticket)
                    self.sessionToken = res.token
                    self.user = res.user
                    KeychainStore.saveSessionToken(res.token)
                    self.showBanner("Accesso Google eseguito come \(res.user.name.isEmpty ? res.user.email : res.user.name).", isError: false)
                    await self.refreshDevices()
                } catch {
                    self.showBanner(error.localizedDescription, isError: true)
                }
            }
        }
        session.presentationContextProvider = webAuthPresenter
        session.prefersEphemeralWebBrowserSession = false
        self.webAuthSession = session
        if !session.start() {
            self.webAuthSession = nil
            self.isSigningInGoogle = false
            self.showBanner("Impossibile avviare la finestra di accesso Google.", isError: true)
        }
    }

    func deleteAccount() async {
        guard let token = sessionToken, !isDeletingAccount else { return }
        isDeletingAccount = true
        defer { isDeletingAccount = false }
        do {
            try await VeroDeskAPI.shared.deleteAccount(token: token)
            KeychainStore.clearSessionToken()
            KeychainStore.saveLocalDevices([])
            sessionToken = nil
            user = nil
            devices = []
            showBanner("Account VeroDesk e dispositivi sincronizzati eliminati definitivamente.", isError: false)
        } catch VeroAPIError.unauthorized {
            signOut()
            showBanner("Sessione scaduta: accedi nuovamente per eliminare l'account.", isError: true)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func signOut() {
        KeychainStore.clearSessionToken()
        sessionToken = nil
        user = nil
        devices = KeychainStore.loadLocalDevices()
        Task { await refreshLocalOnlineStatus() }
    }

    func refreshDevices() async {
        isLoadingDevices = true
        defer { isLoadingDevices = false }

        if let token = sessionToken, user != nil {
            do {
                let remote = try await VeroDeskAPI.shared.fetchDevices(token: token)
                self.devices = remote
                return
            } catch VeroAPIError.unauthorized {
                signOut()
                showBanner("Sessione scaduta: accedi di nuovo con Apple.", isError: true)
                return
            } catch {
                showBanner("Impossibile aggiornare i dispositivi dal cloud.", isError: true)
            }
        }
        await refreshLocalOnlineStatus()
    }

    private func refreshLocalOnlineStatus() async {
        let local = KeychainStore.loadLocalDevices()
        guard !local.isEmpty else {
            self.devices = []
            return
        }
        let status = await VeroDeskAPI.shared.fetchOnlineStatus(codes: local.map(\.code))
        self.devices = local.map { d in
            var copy = d
            copy.online = status[d.code] ?? false
            return copy
        }
    }

    func saveDevice(name: String, code: String, os: String, pin: String, mac: String = "") async -> Bool {
        guard let norm = VeroCodeFormatter.normalize(code) else {
            showBanner("Inserisci un codice VeroDesk valido a 9 cifre.", isError: true)
            return false
        }
        let cleanName = name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !cleanName.isEmpty else {
            showBanner("Inserisci un nome per il dispositivo.", isError: true)
            return false
        }
        let normMac = LocalWoL.normalizeMAC(mac) ?? ""

        if let token = sessionToken, user != nil {
            do {
                try await VeroDeskAPI.shared.saveDevice(token: token, code: norm, name: cleanName, os: os, pin: pin, mac: normMac)
                await refreshDevices()
                showBanner("Dispositivo salvato e sincronizzato cifrato.", isError: false)
                return true
            } catch {
                showBanner(error.localizedDescription, isError: true)
                return false
            }
        }

        var local = KeychainStore.loadLocalDevices()
        let entry = VeroDevice(
            id: "loc_\(norm)",
            code: norm,
            name: cleanName,
            os: os,
            pin: pin,
            hasPin: !pin.isEmpty,
            online: false,
            mac: normMac.isEmpty ? nil : normMac
        )
        if let idx = local.firstIndex(where: { $0.code == norm }) {
            local[idx] = entry
        } else {
            local.insert(entry, at: 0)
        }
        KeychainStore.saveLocalDevices(Array(local.prefix(20)))
        await refreshLocalOnlineStatus()
        showBanner("Dispositivo salvato nel Portachiavi iOS.", isError: false)
        return true
    }

    func wakeDevice(_ device: VeroDevice) async {
        guard !wakingDeviceIds.contains(device.id) else { return }
        guard let rawMac = device.mac, let normMac = LocalWoL.normalizeMAC(rawMac) else {
            showBanner("Aggiungi prima l'indirizzo MAC del PC (Modifica dispositivo) per usare Wake-on-LAN.", isError: true)
            return
        }

        wakingDeviceIds.insert(device.id)
        defer { wakingDeviceIds.remove(device.id) }

        var channels: [String] = []

        // 1. Invio immediato UDP broadcast sulla Wi-Fi locale (funziona anche senza NAS)
        let sentLocal = await Task.detached(priority: .userInitiated) {
            LocalWoL.sendMagicPacket(mac: normMac)
        }.value
        if sentLocal {
            channels.append("Wi-Fi LAN")
        }

        // 2. Invio parallelo via Cloud Peer/NAS Relay se autenticato (funziona anche da fuori ufficio)
        if let token = sessionToken, user != nil {
            do {
                let res = try await VeroDeskAPI.shared.wakeDevice(token: token, id: device.id)
                if res.alreadyOnline == true {
                    showBanner("\(device.name) è già acceso e online.", isError: false)
                    await refreshDevices()
                    return
                }
                if let via = res.sentVia, !via.isEmpty {
                    channels.append(contentsOf: via)
                }
            } catch {
                if !sentLocal {
                    showBanner(error.localizedDescription, isError: true)
                    return
                }
            }
        }

        if channels.isEmpty {
            showBanner("Impossibile inviare il Magic Packet a \(device.name).", isError: true)
            return
        }

        showBanner("Magic Packet inviato a \(device.name) (\(channels.joined(separator: " + "))). Attesa accensione…", isError: false)

        // Polling automatico ogni 3s fino a 36s per rilevare l'accensione
        for _ in 0..<12 {
            try? await Task.sleep(for: .seconds(3))
            let status = await VeroDeskAPI.shared.fetchOnlineStatus(codes: [device.code])
            if status[device.code] == true {
                showBanner("\(device.name) si è acceso ed è ora ONLINE.", isError: false)
                await refreshDevices()
                return
            }
        }
        showBanner("\(device.name) non risulta ancora online dopo 36s. Controlla cavo Ethernet e BIOS Wake-on-LAN.", isError: true)
    }

    func deleteDevice(_ device: VeroDevice) async {
        if autoConnectCode == device.code {
            setAutoConnect(for: device.code, enabled: false)
        }
        if let token = sessionToken, user != nil {
            try? await VeroDeskAPI.shared.deleteDevice(token: token, id: device.id)
            await refreshDevices()
            return
        }
        let filtered = KeychainStore.loadLocalDevices().filter { $0.code != device.code }
        KeychainStore.saveLocalDevices(filtered)
        await refreshLocalOnlineStatus()
    }

    func connectToDevice(_ device: VeroDevice) {
        userDisconnectedManually = false
        activeSummary = nil
        quickCode = device.formattedCode
        quickPin = device.pin
        rtc.connect(
            code: device.code,
            pin: device.pin,
            requesterName: user?.name ?? "VeroDesk iOS"
        )
    }

    func connectQuick() {
        guard let norm = VeroCodeFormatter.normalize(quickCode) else {
            showBanner("Inserisci un codice VeroDesk valido a 9 cifre.", isError: true)
            return
        }
        userDisconnectedManually = false
        activeSummary = nil
        if rememberQuickDevice {
            let name = "PC \(VeroCodeFormatter.format(norm))"
            let pinToSave = quickPin
            Task {
                _ = await saveDevice(name: name, code: norm, os: "Windows", pin: pinToSave)
            }
        }
        rtc.connect(
            code: norm,
            pin: quickPin,
            requesterName: user?.name ?? "VeroDesk iOS"
        )
    }

    func handleIncomingURL(_ url: URL) {
        if let comps = URLComponents(url: url, resolvingAgainstBaseURL: false),
           let assist = comps.queryItems?.first(where: { $0.name == "assist" })?.value,
           let norm = VeroCodeFormatter.normalize(assist) {
            quickCode = VeroCodeFormatter.format(norm)
            rememberQuickDevice = false
            showBanner("Codice assistenza \(quickCode) precompilato. Inserisci il PIN.", isError: false)
            return
        }
        let pathDigits = url.lastPathComponent
        if let norm = VeroCodeFormatter.normalize(pathDigits) {
            quickCode = VeroCodeFormatter.format(norm)
            rememberQuickDevice = false
        }
    }

    func setLanguage(_ lang: AppLanguage) {
        language = lang
        AssistSharedConfig.saveLanguage(lang.rawValue)
    }

    func showBanner(_ text: String, isError: Bool) {
        bannerMessage = text
        bannerIsError = isError
    }
}
