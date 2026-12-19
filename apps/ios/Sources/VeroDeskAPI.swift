import Foundation

enum VeroAPIError: LocalizedError {
    case invalidResponse
    case serverError(String)
    case unauthorized

    var errorDescription: String? {
        switch self {
        case .invalidResponse: return "Risposta del server non valida."
        case .serverError(let msg): return msg
        case .unauthorized: return "Sessione scaduta. Accedi nuovamente."
        }
    }
}

actor VeroDeskAPI {
    static let shared = VeroDeskAPI()
    static let baseURL = URL(string: "https://desk.verotek.io")!
    static let telemetryURL = URL(string: "https://telemetry.veroled.com/t")!

    private let session: URLSession

    init() {
        let cfg = URLSessionConfiguration.default
        cfg.timeoutIntervalForRequest = 15
        cfg.timeoutIntervalForResource = 25
        self.session = URLSession(configuration: cfg)
    }

    private func authorizedRequest(path: String, method: String = "GET", token: String?) -> URLRequest {
        var req = URLRequest(url: Self.baseURL.appendingPathComponent(path))
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        if let token, !token.isEmpty {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return req
    }

    /// Ogni richiesta del servizio passa di qui: rete caduta e risposte 5xx vanno al registro errori, senza percorso.
    private func dati(per req: URLRequest) async throws -> (Data, URLResponse) {
        do {
            let (data, resp) = try await session.data(for: req)
            if let http = resp as? HTTPURLResponse { Diagnostica.segnalaHTTP(http.statusCode) }
            return (data, resp)
        } catch {
            Diagnostica.segnalaRete(error)
            throw error
        }
    }

    struct MeResponse: Decodable {
        let authenticated: Bool
        let user: VeroUser?
    }

    func fetchMe(token: String) async throws -> VeroUser? {
        let req = authorizedRequest(path: "api/me", token: token)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse, http.statusCode == 200 else {
            throw VeroAPIError.invalidResponse
        }
        let decoded = try JSONDecoder().decode(MeResponse.self, from: data)
        return decoded.authenticated ? decoded.user : nil
    }

    struct NativeAppleAuthResponse: Decodable {
        let ok: Bool
        let token: String
        let user: VeroUser
    }

    func signInWithApple(identityToken: String, fullName: String?) async throws -> (token: String, user: VeroUser) {
        var req = authorizedRequest(path: "api/auth/apple-native", method: "POST", token: nil)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        var payload: [String: String] = ["identityToken": identityToken]
        if let fullName, !fullName.isEmpty {
            payload["fullName"] = fullName
        }
        req.httpBody = try JSONSerialization.data(withJSONObject: payload)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode != 200 {
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String
            throw VeroAPIError.serverError(msg ?? "Accesso Apple non riuscito.")
        }
        let decoded = try JSONDecoder().decode(NativeAppleAuthResponse.self, from: data)
        return (decoded.token, decoded.user)
    }

    func exchangeIosAuthTicket(_ ticket: String) async throws -> (token: String, user: VeroUser) {
        var req = authorizedRequest(path: "api/auth/ios-exchange", method: "POST", token: nil)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.httpBody = try JSONSerialization.data(withJSONObject: ["ticket": ticket])
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode != 200 {
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String
            throw VeroAPIError.serverError(msg ?? "Accesso Google non riuscito.")
        }
        let decoded = try JSONDecoder().decode(NativeAppleAuthResponse.self, from: data)
        return (decoded.token, decoded.user)
    }

    func deleteAccount(token: String) async throws {
        let req = authorizedRequest(path: "api/account", method: "DELETE", token: token)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode == 401 { throw VeroAPIError.unauthorized }
        if http.statusCode >= 400 {
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String
            throw VeroAPIError.serverError(msg ?? "Eliminazione account non riuscita.")
        }
    }

    private struct DevicesResponse: Decodable {
        let devices: [VeroDevice]
    }

    func fetchDevices(token: String) async throws -> [VeroDevice] {
        let req = authorizedRequest(path: "api/devices", token: token)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode == 401 { throw VeroAPIError.unauthorized }
        guard http.statusCode == 200 else { throw VeroAPIError.invalidResponse }
        let decoded = try JSONDecoder().decode(DevicesResponse.self, from: data)
        return decoded.devices
    }

    func saveDevice(token: String, code: String, name: String, os: String, pin: String, mac: String = "", keepExistingPin: Bool = false) async throws {
        var req = authorizedRequest(path: "api/devices", method: "POST", token: token)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        var body: [String: Any] = [
            "code": code,
            "name": name,
            "os": os,
            "pin": pin,
            "keepExistingPin": keepExistingPin,
        ]
        let cleanMac = mac.trimmingCharacters(in: .whitespacesAndNewlines)
        if !cleanMac.isEmpty {
            body["mac"] = cleanMac
        }
        req.httpBody = try JSONSerialization.data(withJSONObject: body)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode == 401 { throw VeroAPIError.unauthorized }
        if http.statusCode >= 400 {
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String
            throw VeroAPIError.serverError(msg ?? "Salvataggio dispositivo non riuscito.")
        }
    }

    struct WakeDeviceResponse: Decodable {
        let ok: Bool?
        let alreadyOnline: Bool?
        let mac: String?
        let sentVia: [String]?
        let error: String?
    }

    func wakeDevice(token: String, id: String) async throws -> WakeDeviceResponse {
        let req = authorizedRequest(path: "api/devices/\(id)/wol", method: "POST", token: token)
        let (data, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse else { throw VeroAPIError.invalidResponse }
        if http.statusCode == 401 { throw VeroAPIError.unauthorized }
        let decoded = try? JSONDecoder().decode(WakeDeviceResponse.self, from: data)
        if http.statusCode >= 400 {
            throw VeroAPIError.serverError(decoded?.error ?? "Invio Wake-on-LAN cloud non riuscito.")
        }
        return decoded ?? WakeDeviceResponse(ok: true, alreadyOnline: false, mac: nil, sentVia: nil, error: nil)
    }

    func deleteDevice(token: String, id: String) async throws {
        let req = authorizedRequest(path: "api/devices/\(id)", method: "DELETE", token: token)
        let (_, resp) = try await dati(per: req)
        guard let http = resp as? HTTPURLResponse, http.statusCode < 400 else {
            throw VeroAPIError.invalidResponse
        }
    }

    private struct OnlineResponse: Decodable {
        let status: [String: Bool]
    }

    func fetchOnlineStatus(codes: [String]) async -> [String: Bool] {
        let clean = codes.compactMap { VeroCodeFormatter.normalize($0) }
        guard !clean.isEmpty else { return [:] }
        var comps = URLComponents(url: Self.baseURL.appendingPathComponent("api/online"), resolvingAgainstBaseURL: false)
        comps?.queryItems = [URLQueryItem(name: "codes", value: clean.joined(separator: ","))]
        guard let url = comps?.url else { return [:] }
        do {
            let (data, resp) = try await dati(per: URLRequest(url: url))
            guard let http = resp as? HTTPURLResponse, http.statusCode == 200 else { return [:] }
            let decoded = try JSONDecoder().decode(OnlineResponse.self, from: data)
            return decoded.status
        } catch {
            return [:]
        }
    }

    func trackEvent(_ event: String, meta: [String: String] = [:]) async {
        var req = URLRequest(url: Self.telemetryURL)
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        var payload: [String: Any] = [
            "tool": "verodesk-ios",
            "event": event,
            "os": "iOS",
            "version": "1.1.0",
            "host": "ios.desk.verotek.io",
            "path": "/app",
        ]
        if !meta.isEmpty {
            payload["meta"] = meta
        }
        req.httpBody = try? JSONSerialization.data(withJSONObject: payload)
        _ = try? await session.data(for: req)
    }
}
