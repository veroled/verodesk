import Foundation
import MetricKit
import UIKit

/// Invio degli errori tecnici al registro VEROTEK (`log.verotek.io`, formato in `apps/log/src/schema.js`).
///
/// - Spento finché la persona non lo accende; spegnendolo si cancellano la coda e l'identificativo.
/// - ⛔ Mai codice del PC, PIN, nomi, indirizzi, ciò che si scrive o immagini.
/// - ⛔ Mai il testo di un errore o il motivo mandato dall'host: solo dominio e numero.
actor Diagnostica {
    struct Evento: Encodable, Sendable {
        let id: String
        let ts: Int
        let livello: String
        let codice: String
        let messaggio: String
        let dettagli: [String: Valore]
    }

    enum Valore: Encodable, Sendable, Equatable {
        case testo(String)
        case numero(Int)

        func encode(to encoder: Encoder) throws {
            var c = encoder.singleValueContainer()
            switch self {
            case .testo(let s): try c.encode(s)
            case .numero(let n): try c.encode(n)
            }
        }
    }

    struct Lotto: Encodable, Sendable {
        let app: String
        let versione: String
        let piattaforma: String
        let installazione: String
        let sessione: String
        let eventi: [Evento]
    }

    enum Livello: String, Sendable { case info, avviso, errore, fatale }

    typealias Trasporto = @Sendable (Data) async -> Int?

    static let chiaveConsenso = "diagnostica.attiva"
    static let chiaveInstallazione = "diagnostica.installazione"
    static let condivisa = Diagnostica(app: "verodesk-ios")

    private static let maxCoda = 200
    private static let maxLotto = 25

    private let app: String
    private let memoria: UserDefaults
    private let trasporto: Trasporto
    private let attesaBase: Duration
    private let sessione = UUID().uuidString.lowercased()
    private var coda: [Evento] = []
    private var recenti: [String: Date] = [:]
    private var giro: Task<Void, Never>?

    init(
        app: String,
        memoria: sending UserDefaults = .standard,
        attesaBase: Duration = .seconds(5),
        trasporto: @escaping Trasporto = Diagnostica.spedisci
    ) {
        self.app = app
        self.memoria = memoria
        self.attesaBase = attesaBase
        self.trasporto = trasporto
    }

    var inAttesa: Int { coda.count }

    /// Da chiamare da qualunque punto: senza consenso non fa nulla e non blocca mai.
    nonisolated static func segnala(_ livello: Livello, _ codice: String, _ dettagli: [String: Valore] = [:]) {
        Task { await condivisa.accoda(livello, codice, dettagli) }
    }

    /// Una richiesta di rete fallita.
    nonisolated static func segnalaRete(_ errore: Error) {
        // Una richiesta annullata dall'app o dalla persona non è un guasto.
        if errore is CancellationError || (errore as? URLError)?.code == .cancelled { return }
        segnala(.avviso, "servizio-irraggiungibile", ["codice_errore": .testo(codiceErrore(errore))])
    }

    nonisolated static func segnalaHTTP(_ stato: Int) {
        guard stato >= 500 else { return }
        segnala(.errore, "servizio-irraggiungibile", ["codice_errore": .testo("HTTP \(stato)")])
    }

    /// Dominio e numero, mai la descrizione: può citare indirizzi, file o nomi.
    nonisolated static func codiceErrore(_ errore: Error) -> String {
        let e = errore as NSError
        return "\(e.domain.prefix(40)) \(e.code)"
    }

    func accoda(_ livello: Livello, _ codice: String, _ dettagli: [String: Valore] = [:], adesso: Date = Date()) {
        guard memoria.bool(forKey: Self.chiaveConsenso) else { return }
        // Lo stesso problema al massimo una volta al minuto.
        let chiave = "\(codice)|\(String(describing: dettagli["codice_errore"]))"
        if let prima = recenti[chiave], adesso.timeIntervalSince(prima) < 60 { return }
        recenti[chiave] = adesso
        coda.append(Evento(
            id: UUID().uuidString.lowercased(),
            ts: Int(adesso.timeIntervalSince1970 * 1000),
            livello: livello.rawValue,
            codice: codice,
            messaggio: "",
            dettagli: dettagli
        ))
        if coda.count > Self.maxCoda { coda.removeFirst() }
        avviaGiro()
    }

    /// Il consenso è cambiato: allo spegnimento non resta niente sul dispositivo.
    func consensoCambiato(attivo: Bool) {
        memoria.set(attivo, forKey: Self.chiaveConsenso)
        guard !attivo else { return }
        giro?.cancel()
        giro = nil
        coda.removeAll()
        recenti.removeAll()
        memoria.removeObject(forKey: Self.chiaveInstallazione)
    }

    private func avviaGiro() {
        guard giro == nil else { return }
        giro = Task { [attesaBase] in
            var pausa = attesaBase
            while true {
                try? await Task.sleep(for: pausa)
                // Annullato allo spegnimento: un nuovo giro può già esistere, non lo si tocca.
                if Task.isCancelled { return }
                let fatto = await self.mandaLotto()
                if Task.isCancelled { return }
                if self.coda.isEmpty { break }
                // Senza rete si riprova sempre più di rado, fino a 5 minuti.
                pausa = fatto ? attesaBase : min(pausa * 2, .seconds(300))
            }
            self.giro = nil
        }
    }

    private func mandaLotto() async -> Bool {
        guard memoria.bool(forKey: Self.chiaveConsenso), !coda.isEmpty else { return true }
        let eventi = Array(coda.prefix(Self.maxLotto))
        let lotto = Lotto(
            app: app,
            versione: Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "",
            piattaforma: await Self.piattaforma(),
            installazione: installazione(),
            sessione: sessione,
            eventi: eventi
        )
        guard let corpo = try? JSONEncoder().encode(lotto) else { return true }
        let stato = await trasporto(corpo)
        // Accettato, oppure rifiutato per sempre: in entrambi i casi non si ripete.
        guard let stato, stato < 500, stato != 429 else { return false }
        let mandati = Set(eventi.map(\.id))
        coda.removeAll { mandati.contains($0.id) }
        return true
    }

    private func installazione() -> String {
        if let id = memoria.string(forKey: Self.chiaveInstallazione) { return id }
        let id = UUID().uuidString.lowercased()
        memoria.set(id, forKey: Self.chiaveInstallazione)
        return id
    }

    @MainActor private static func piattaforma() -> String {
        "\(UIDevice.current.systemName) \(UIDevice.current.systemVersion)"
    }

    private static let spedisci: Trasporto = { corpo in
        guard let url = URL(string: "https://log.verotek.io/v1/eventi") else { return nil }
        let conf = URLSessionConfiguration.ephemeral
        conf.httpShouldSetCookies = false
        conf.timeoutIntervalForRequest = 8
        let sessione = URLSession(configuration: conf)
        defer { sessione.finishTasksAndInvalidate() }
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.httpBody = corpo
        return (try? await sessione.data(for: req)).flatMap { ($0.1 as? HTTPURLResponse)?.statusCode }
    }
}

/// Gli arresti li raccoglie iOS e li consegna all'avvio successivo (MetricKit).
final class AscoltoArresti: NSObject, MXMetricManagerSubscriber, Sendable {
    static let condiviso = AscoltoArresti()

    func avvia() { MXMetricManager.shared.add(self) }

    func didReceive(_ payloads: [MXDiagnosticPayload]) {
        for p in payloads {
            for a in p.crashDiagnostics ?? [] {
                var d: [String: Diagnostica.Valore] = [
                    "codice_errore": .testo("eccezione \(a.exceptionType?.intValue ?? 0) segnale \(a.signal?.intValue ?? 0)"),
                ]
                if let punto = Self.punto(a.callStackTree.jsonRepresentation()) {
                    d["file"] = .testo(punto.modulo)
                    d["riga"] = .numero(punto.scarto)
                }
                Diagnostica.segnala(.fatale, "arresto", d)
            }
            for b in p.hangDiagnostics ?? [] {
                Diagnostica.segnala(.avviso, "blocco", [
                    "durata_ms": .numero(Int(b.hangDuration.converted(to: .milliseconds).value)),
                ])
            }
        }
    }

    /// Modulo e posizione nel codice del thread caduto: coi simboli della build si risale alla riga.
    static func punto(_ json: Data) -> (modulo: String, scarto: Int)? {
        guard let radice = try? JSONSerialization.jsonObject(with: json) as? [String: Any],
              let pile = radice["callStacks"] as? [[String: Any]],
              let pila = pile.first(where: { $0["threadAttributed"] as? Bool == true }) ?? pile.first,
              let primo = (pila["callStackRootFrames"] as? [[String: Any]])?.first,
              let modulo = primo["binaryName"] as? String
        else { return nil }
        return (modulo, primo["offsetIntoBinaryTextSegment"] as? Int ?? 0)
    }
}
