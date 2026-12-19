import XCTest
@testable import VeroDesk

final class DiagnosticaTests: XCTestCase {
    /// Registra ciò che partirebbe e risponde con gli stati voluti.
    private actor Finto {
        var corpi: [Data] = []
        var stati: [Int?]
        init(_ stati: [Int?]) { self.stati = stati }
        func ricevi(_ d: Data) -> Int? {
            corpi.append(d)
            return stati.count > 1 ? stati.removeFirst() : stati[0]
        }
    }

    private func nuova(_ finto: Finto, consenso: Bool) -> (Diagnostica, String) {
        let nome = "prova-\(UUID().uuidString)"
        let m = UserDefaults(suiteName: nome)!
        m.set(consenso, forKey: Diagnostica.chiaveConsenso)
        let d = Diagnostica(app: "verodesk-ios", memoria: m, attesaBase: .milliseconds(10)) { await finto.ricevi($0) }
        return (d, nome)
    }

    private func attendi(_ cosa: String, _ vero: () async -> Bool) async throws {
        for _ in 0..<300 {
            if await vero() { return }
            try await Task.sleep(for: .milliseconds(10))
        }
        XCTFail("mai successo: \(cosa)")
    }

    func testSenzaConsensoNonParteNulla() async throws {
        let f = Finto([202])
        let (d, nome) = nuova(f, consenso: false)
        await d.accoda(.errore, "prova")
        try await Task.sleep(for: .milliseconds(80))
        let n = await f.corpi.count
        XCTAssertEqual(n, 0)
        XCTAssertNil(UserDefaults(suiteName: nome)?.string(forKey: Diagnostica.chiaveInstallazione))
    }

    func testFormatoERipetizioni() async throws {
        let f = Finto([202])
        let (d, _) = nuova(f, consenso: true)
        await d.accoda(.avviso, "servizio-irraggiungibile", ["codice_errore": .testo("HTTP 503")])
        await d.accoda(.avviso, "servizio-irraggiungibile", ["codice_errore": .testo("HTTP 503")])
        try await attendi("invio") { await d.inAttesa == 0 }
        let corpi = await f.corpi
        XCTAssertEqual(corpi.count, 1)
        let j = try XCTUnwrap(JSONSerialization.jsonObject(with: corpi[0]) as? [String: Any])
        XCTAssertEqual(j["app"] as? String, "verodesk-ios")
        let e = try XCTUnwrap((j["eventi"] as? [[String: Any]])?.first)
        XCTAssertEqual((j["eventi"] as? [Any])?.count, 1)
        XCTAssertEqual(e["livello"] as? String, "avviso")
        XCTAssertEqual((e["dettagli"] as? [String: String]), ["codice_errore": "HTTP 503"])
    }

    func testRitentaSenzaReteERinunciaSeRifiutato() async throws {
        let f = Finto([nil, 503, 429, 400])
        let (d, _) = nuova(f, consenso: true)
        await d.accoda(.errore, "prova")
        try await attendi("rinuncia") { await d.inAttesa == 0 }
        let n = await f.corpi.count
        XCTAssertEqual(n, 4)
    }

    func testSpegnendoNonRestaNulla() async throws {
        let f = Finto([nil])
        let (d, nome) = nuova(f, consenso: true)
        await d.accoda(.errore, "prova")
        try await attendi("primo tentativo") { await f.corpi.count >= 1 }
        await d.consensoCambiato(attivo: false)
        let n = await d.inAttesa
        XCTAssertEqual(n, 0)
        XCTAssertNil(UserDefaults(suiteName: nome)?.string(forKey: Diagnostica.chiaveInstallazione))
    }

    func testDelCodiceErroreNonEsceLaDescrizione() {
        let e = NSError(domain: NSURLErrorDomain, code: -1009, userInfo: [NSLocalizedDescriptionKey: "PC di Mario Rossi, 192.168.1.4"])
        XCTAssertEqual(Diagnostica.codiceErrore(e), "NSURLErrorDomain -1009")
    }

    func testPuntoDellArresto() {
        let j = #"{"callStacks":[{"threadAttributed":false,"callStackRootFrames":[{"binaryName":"A","offsetIntoBinaryTextSegment":1}]},{"threadAttributed":true,"callStackRootFrames":[{"binaryName":"VeroDesk","offsetIntoBinaryTextSegment":4242}]}]}"#
        let p = AscoltoArresti.punto(Data(j.utf8))
        XCTAssertEqual(p?.modulo, "VeroDesk")
        XCTAssertEqual(p?.scarto, 4242)
    }

    /// Prova reale verso il registro: solo se richiesta (TEST_RUNNER_REGISTRO_VERO=1).
    func testEventoVeroNelRegistro() async throws {
        try XCTSkipUnless(ProcessInfo.processInfo.environment["REGISTRO_VERO"] == "1")
        let m = UserDefaults(suiteName: "prova-\(UUID().uuidString)")!
        m.set(true, forKey: Diagnostica.chiaveConsenso)
        let d = Diagnostica(app: "verodesk-ios", memoria: m, attesaBase: .milliseconds(10))
        await d.accoda(.info, "collaudo", ["fase": .testo("prova-dal-vivo")])
        try await attendi("consegna al registro") { await d.inAttesa == 0 }
    }

    @MainActor
    func testInterruttoreSpentoDiPartenzaETradotto() {
        XCTAssertFalse(UserDefaults(suiteName: "prova-\(UUID().uuidString)")!.bool(forKey: Diagnostica.chiaveConsenso))
        for lingua in AppLanguage.allCases where lingua != .it {
            for chiave in ["diag_toggle", "diag_note"] {
                XCTAssertNotEqual(L10n(lang: lingua).t(chiave), L10n(lang: .it).t(chiave), "\(lingua) \(chiave)")
            }
        }
    }
}
