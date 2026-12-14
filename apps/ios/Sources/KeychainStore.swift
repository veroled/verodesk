import Foundation
import Security

enum KeychainStore {
    private static let service = "io.verotek.desk.keychain"

    static func saveString(_ value: String, account: String) {
        guard let data = value.data(using: .utf8) else { return }
        saveData(data, account: account)
    }

    static func loadString(account: String) -> String? {
        guard let data = loadData(account: account) else { return nil }
        return String(data: data, encoding: .utf8)
    }

    static func saveData(_ data: Data, account: String) {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(query as CFDictionary)
        var item = query
        item[kSecValueData as String] = data
        item[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        SecItemAdd(item as CFDictionary, nil)
    }

    static func loadData(account: String) -> Data? {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne,
        ]
        var result: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        guard status == errSecSuccess else { return nil }
        return result as? Data
    }

    static func delete(account: String) {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
        ]
        SecItemDelete(query as CFDictionary)
    }

    // Archiviazione sicura locale dispositivi rapidi (senza account)
    private static let localDevicesKey = "local_devices_v1"
    private static let sessionTokenKey = "bearer_session_v1"
    private static let viewerIDKey = "viewer_id_v1"

    static func loadOrCreateViewerID() -> String {
        if let existing = loadString(account: viewerIDKey), existing.count >= 12 {
            return existing
        }
        let hex = UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()
        let fresh = "vw_ios_\(hex.prefix(24))"
        saveString(fresh, account: viewerIDKey)
        return fresh
    }

    static func saveSessionToken(_ token: String) {
        saveString(token, account: sessionTokenKey)
    }

    static func loadSessionToken() -> String? {
        loadString(account: sessionTokenKey)
    }

    static func clearSessionToken() {
        delete(account: sessionTokenKey)
    }

    static func saveLocalDevices(_ devices: [VeroDevice]) {
        if let data = try? JSONEncoder().encode(devices) {
            saveData(data, account: localDevicesKey)
        }
    }

    static func loadLocalDevices() -> [VeroDevice] {
        guard let data = loadData(account: localDevicesKey),
              let decoded = try? JSONDecoder().decode([VeroDevice].self, from: data)
        else {
            return []
        }
        return decoded
    }
}
