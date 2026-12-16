import Foundation

struct VeroUser: Codable, Sendable, Equatable {
    let id: String
    let email: String
    let name: String
    let provider: String
}

struct RemoteWolStatus: Codable, Sendable, Equatable {
    let ready: Bool?
    let mac: String?
    let isEthernet: Bool?
    let nicWolEnabled: Bool?
    let fastStartupDisabled: Bool?
    let boardVendor: String?
    let boardModel: String?
    let biosHint: String?
    let issues: [String]?
}

struct VeroDevice: Codable, Identifiable, Sendable, Equatable {
    let id: String
    let code: String
    let name: String
    let os: String
    let pin: String
    let hasPin: Bool
    var online: Bool
    let mac: String?
    let wolStatus: RemoteWolStatus?

    init(
        id: String,
        code: String,
        name: String,
        os: String,
        pin: String,
        hasPin: Bool,
        online: Bool,
        mac: String? = nil,
        wolStatus: RemoteWolStatus? = nil
    ) {
        self.id = id
        self.code = code
        self.name = name
        self.os = os
        self.pin = pin
        self.hasPin = hasPin
        self.online = online
        self.mac = mac
        self.wolStatus = wolStatus
    }

    var formattedCode: String {
        VeroCodeFormatter.format(code)
    }

    var hasMac: Bool {
        guard let mac, !mac.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return false }
        return true
    }
}

struct RemoteDisk: Codable, Identifiable, Sendable, Equatable {
    var id: String { mount }
    let mount: String
    let freeGB: Double
    let totalGB: Double
    let usedPercent: Double
    let status: String
}

struct RemoteHealth: Codable, Sendable, Equatable {
    let status: String
    let hostName: String
    let version: String?
    let cpuPercent: Double
    let cpuModel: String
    let cpuCores: Int
    let ramUsedGB: Double
    let ramTotalGB: Double
    let ramPercent: Double
    let gpuName: String
    let os: String
    let uptimeSec: Double
    let lanIPs: [String]
    let disks: [RemoteDisk]
    let wol: RemoteWolStatus?

    init(
        status: String = "ok",
        hostName: String = "PC Remoto",
        version: String? = nil,
        cpuPercent: Double = 0,
        cpuModel: String = "",
        cpuCores: Int = 0,
        ramUsedGB: Double = 0,
        ramTotalGB: Double = 0,
        ramPercent: Double = 0,
        gpuName: String = "",
        os: String = "",
        uptimeSec: Double = 0,
        lanIPs: [String] = [],
        disks: [RemoteDisk] = [],
        wol: RemoteWolStatus? = nil
    ) {
        self.status = status
        self.hostName = hostName
        self.version = version
        self.cpuPercent = cpuPercent
        self.cpuModel = cpuModel
        self.cpuCores = cpuCores
        self.ramUsedGB = ramUsedGB
        self.ramTotalGB = ramTotalGB
        self.ramPercent = ramPercent
        self.gpuName = gpuName
        self.os = os
        self.uptimeSec = uptimeSec
        self.lanIPs = lanIPs
        self.disks = disks
        self.wol = wol
    }
}

struct RemoteEventEntry: Codable, Identifiable, Sendable, Equatable {
    var id: String { "\(time)-\(eventId)-\(source)-\(message.prefix(24))" }
    let time: String
    let eventId: Int
    let level: String
    let source: String
    let logName: String
    let message: String
    let count: Int

    enum CodingKeys: String, CodingKey {
        case time
        case eventId = "id"
        case level
        case source
        case logName
        case message
        case count
    }
}

struct RemoteEventsReport: Codable, Sendable, Equatable {
    let filter: String
    let hours: Int
    let os: String
    let hostName: String
    let generatedAt: String
    let severity: String
    let summary: String
    let entries: [RemoteEventEntry]
}

enum RemoteSystemAction: String, CaseIterable, Identifiable, Sendable {
    case taskManager = "task_manager"
    case terminal = "terminal"
    case restartShell = "restart_shell"
    case lockScreen = "lock_screen"
    case displayOff = "display_off"

    var id: String { rawValue }
}

/// Schermo del PC remoto (messaggio "monitors" dell'host VeroDesk 0.5+).
struct RemoteMonitor: Identifiable, Hashable, Sendable {
    let index: Int
    let name: String
    let width: Int
    let height: Int
    var id: Int { index }
    var label: String { width > 0 && height > 0 ? "\(name) · \(width)×\(height)" : name }
}

enum SessionQuality: String, CaseIterable, Identifiable, Sendable {
    case light
    case balanced
    case ultra

    var id: String { rawValue }

    var label: String {
        switch self {
        case .light: return "Leggera 3M"
        case .balanced: return "Fluida 8M"
        case .ultra: return "Ultra 14M"
        }
    }
}

enum TouchControlMode: String, CaseIterable, Identifiable, Sendable {
    case trackpad
    case direct

    var id: String { rawValue }

    var label: String {
        switch self {
        case .trackpad: return "Trackpad"
        case .direct: return "Touch diretto"
        }
    }

    var iconName: String {
        switch self {
        case .trackpad: return "rectangle.and.hand.point.up.left"
        case .direct: return "hand.tap"
        }
    }
}

enum ConnectionStep: Int, CaseIterable, Sendable {
    case signal = 0
    case crypto = 1
    case channel = 2
    case video = 3

    var label: String {
        switch self {
        case .signal: return "Segnale"
        case .crypto: return "Crittografia"
        case .channel: return "Canale P2P"
        case .video: return "Video H.264"
        }
    }
}

struct SessionSummaryData: Sendable, Equatable {
    let hostName: String
    let code: String
    let durationSec: Int
    let avgRttMs: Int?
}

enum VeroCodeFormatter {
    static func normalize(_ raw: String) -> String? {
        let digits = raw.filter(\.isNumber)
        return digits.count == 9 ? digits : nil
    }

    static func format(_ raw: String) -> String {
        let clean = String(raw.filter(\.isNumber).prefix(9))
        if clean.count <= 3 { return clean }
        if clean.count <= 6 {
            let i = clean.index(clean.startIndex, offsetBy: 3)
            return "\(clean[..<i])-\(clean[i...])"
        }
        let i1 = clean.index(clean.startIndex, offsetBy: 3)
        let i2 = clean.index(clean.startIndex, offsetBy: 6)
        return "\(clean[..<i1])-\(clean[i1..<i2])-\(clean[i2...])"
    }

    static func formatDuration(_ sec: Int) -> String {
        let s = max(0, sec)
        return String(format: "%02d:%02d", s / 60, s % 60)
    }

    static func formatUptime(_ sec: Double) -> String {
        let s = max(0, Int(sec))
        let d = s / 86400
        let h = (s % 86400) / 3600
        let m = (s % 3600) / 60
        if d > 0 { return "\(d)g \(h)h \(m)m" }
        if h > 0 { return "\(h)h \(m)m" }
        return "\(m)m"
    }
}
