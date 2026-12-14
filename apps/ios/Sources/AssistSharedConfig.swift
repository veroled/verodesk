import Foundation

enum AssistBroadcastState: String, Sendable {
    case idle
    case waiting
    case live
    case error
}

enum AssistSharedConfig {
    static let appGroupID = "group.io.verotek.desk"
    static let broadcastExtensionBundleID = "io.verotek.desk.broadcast"

    private static let keyCode = "assist.code"
    private static let keyPin = "assist.pin"
    private static let keySignaling = "assist.signaling"
    private static let keyState = "assist.state"
    private static let keyDetail = "assist.detail"
    private static let keyLang = "app.language"

    static var defaults: UserDefaults {
        UserDefaults(suiteName: appGroupID) ?? .standard
    }

    static func saveCredentials(code: String, pin: String, signalingURL: String = "wss://desk.verotek.io/ws") {
        let d = defaults
        d.set(code, forKey: keyCode)
        d.set(pin, forKey: keyPin)
        d.set(signalingURL, forKey: keySignaling)
    }

    static func loadCredentials() -> (code: String, pin: String, signalingURL: String) {
        let d = defaults
        let code = d.string(forKey: keyCode) ?? ""
        let pin = d.string(forKey: keyPin) ?? ""
        let sig = d.string(forKey: keySignaling) ?? "wss://desk.verotek.io/ws"
        return (code, pin, sig)
    }

    static func setState(_ state: AssistBroadcastState, detail: String = "") {
        let d = defaults
        d.set(state.rawValue, forKey: keyState)
        d.set(detail, forKey: keyDetail)
    }

    static func loadState() -> (state: AssistBroadcastState, detail: String) {
        let d = defaults
        let raw = d.string(forKey: keyState) ?? AssistBroadcastState.idle.rawValue
        let st = AssistBroadcastState(rawValue: raw) ?? .idle
        let det = d.string(forKey: keyDetail) ?? ""
        return (st, det)
    }

    static func saveLanguage(_ code: String) {
        defaults.set(code, forKey: keyLang)
    }

    static func loadLanguage() -> String? {
        defaults.string(forKey: keyLang)
    }

    static func randomDigits(_ count: Int) -> String {
        var out = ""
        out.reserveCapacity(count)
        for _ in 0..<count {
            out.append(String(Int.random(in: 0...9)))
        }
        return out
    }

    static func formatCode9(_ digits: String) -> String {
        let clean = digits.filter(\.isNumber)
        guard clean.count == 9 else { return clean }
        let i3 = clean.index(clean.startIndex, offsetBy: 3)
        let i6 = clean.index(clean.startIndex, offsetBy: 6)
        return "\(clean[..<i3])-\(clean[i3..<i6])-\(clean[i6...])"
    }

    static func formatPin6(_ digits: String) -> String {
        let clean = digits.filter(\.isNumber)
        guard clean.count == 6 else { return clean }
        let i3 = clean.index(clean.startIndex, offsetBy: 3)
        return "\(clean[..<i3]) \(clean[i3...])"
    }
}
