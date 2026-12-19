# VeroDesk — Decisioni Architetturali e di Prodotto

> Brand autonomo separato da `veroled.it` (convalidato dal Sovrano). Obiettivo: alternativa gratuita, velocissima e senza limiti ad AnyDesk, sostenibile tramite pubblicità pulita e mai invasiva.

## 1. Principi Non Negoziabili
- **100% Proprietario / Licenze permissive:** nessuna dipendenza AGPL/GPL nel core (Go + Pion WebRTC MIT + Cloudflare Workers + Web Viewer HTML/TS).
- **Zero limiti artificiali:** nessun timer di disconnessione, nessun blocco «uso commerciale», nessun banner sopra lo schermo remoto.
- **Pubblicità pulita:** consentita solo su Home (card laterale), attesa connessione, riepilogo fine sessione, Viewer Web e future app mobile (AdMob). Mai sull'area video remota.
- **P2P-first:** 85–90% del traffico video/input viaggia direttamente peer-to-peer tramite WebRTC (DTLS/SRTP cifrato end-to-end). Il server di signaling non riceve mai fotogrammi video.
- **Sicurezza e anti-abuso:** consenso esplicito o PIN numerico opzionale, codice sessione a 9 cifre (`XXX-XXX-XXX`), avviso visivo lato host quando una sessione remota è attiva.

## 2. Struttura Repository (Mattone 1 — MVP)
- `apps/host-windows/` — Agente nativo Windows in Go (`Pion WebRTC v4`), cattura schermo GPU `DXGI (ddagrab)` + encoder hardware (`h264_amf`, `h264_nvenc`, `h264_qsv`, `h264_mf`, fallback `libx264`), controllo mouse/tastiera nativo Win32 `SendInput` (ScanCode layout-indipendente), modalità `--local` (server integrato su LAN per test immediato Mac → Windows) e `--signaling` (Cloudflare Worker).
- `apps/signaling/` — Cloudflare Worker + Durable Objects (TypeScript) per pairing tramite codice a 9 cifre, autenticazione Google/Apple, rubrica dispositivi su D1 (`verodesk-db`), distribuzione pacchetti/media R2 e scambio SDP/ICE WebRTC.
- `apps/telemetry/` — Cloudflare Worker + D1 (`veroled-telemetry`, dominio `telemetry.veroled.com`, DB `veroled-telemetry-db`) per la telemetria unica zero-cookie di VeroDesk e dei web tool (`*.veroled.com`, `*.verotek.io`, `*.veroled.it`, `*.veroledsrl.com`). Confermata questa sede rispetto a `veroled.com` (sito statico Pages senza Worker D1).
- `apps/web-viewer/` — Interfaccia Web Viewer minimalista (stile Apple pulito, zero emoji, zero sovrapposizioni sull'area remota) utilizzabile da qualsiasi browser (macOS, iOS, iPadOS, Windows, Linux) senza installare nulla.
- `scripts/` — Script riproducibili di build, test e avvio locale.
- `docs/` e `tests/` — Documentazione delle verifiche architetturali (`docs/verifica-architetturale.md`) e test di regressione mirati (`tests/arch-verification.test.mjs`).

## 3. Roadmap a Mattoni
- **Mattone 1 (corrente):** Host Windows Go + WebRTC P2P 60 fps + Controllo Mouse/Tastiera + Signaling Cloudflare Worker + Viewer Web nel browser + test locale immediato su LAN.
- **Mattone 2:** Servizio Windows Sessione 0 (login + UAC), accesso non presidiato cifrato, audio bidirezionale, trasferimento file P2P, host macOS (`ScreenCaptureKit + VideoToolbox`) e host Android (player LEDwall).
- **Mattone 3:** Firma digitale Azure Trusted Signing (Windows) + Apple Notarization (macOS), relay TURN europeo per NAT simmetrico (10–15%), pagina di download pubblica e integrazione monetizzazione ads/sponsor.

## 4. Vincoli Brand e Conformità Verificati (13/12/2026)
- **Naming hardware sponsor (`EUTM 014713523`):** la centrale fisica ex «Hub ONE» è esclusivamente **`VC7 · VEROLED Core`** (7M DIN, 100% SELV) e l'app ufficiale è **`VeroHUB`**. Vietato usare `Hub ONE`, `VEROLED One` o `One Lite` nei testi visibili.
- **Logo ufficiale `VERODESK`:** `apps/web-viewer/assets/verodesk-logo-white.svg` (`viewBox="0 0 970 133.42"`) replica esattamente i glifi certificati `V, E, R, O, D, E, K` di `VEROLED`/`VEROTEK`/`VEROCRM` e adotta spessore tratto `6.55` sulla `S` (nota: la `S` è attualmente una curva `stroke="#ffffff"` aperta; nella variante nera o nel lock centrale `veroled-agenti/brand/verodesk/` va aggiornato anche `stroke` o espansa in contorno chiuso `fill`).
- **Telemetria unica D1:** sede confermata in `apps/telemetry/` (`telemetry.veroled.com`, D1 `295f3256-19ea-4944-9dc2-fcf8ab1f9b1a`), client `t.js < 1 KB`, zero cookie/localStorage/IP. Dettagli completi in `docs/verifica-architetturale.md`.

## 5. Registro eventi dei programmi — `log.verotek.io` (19/12/2026)
- Richiesta del titolare: ogni programma segnala i propri errori a verotek.io. Un solo raccoglitore (`apps/log/`), un solo formato, pagina di consultazione protetta.
- Separato dalla telemetria di utilizzo (`apps/telemetry/`): qui arrivano errori, là contatori.
- ⛔ Mai codici PC, PIN, nomi, varchi, indirizzi, token, testo digitato o immagini. Il server accetta solo le chiavi di dettaglio elencate in `apps/log/src/schema.js`.
- Nei programmi installati dai clienti l'invio è spento e parte solo su consenso (verdetto del Sovrano, 19/12/2026).
- Un programma nuovo si aggiunge all'elenco `app` dello schema, poi usa lo stesso `POST /v1/eventi`.

## 6. Screenshot con Google Drive (19/12/2026)
- Richiesta del titolare; progetto approvato dal Sovrano. Vive nell'host (`internal/screenshot`), non nel viewer: deve funzionare anche senza una sessione.
- ⛔ Solo il permesso `drive.file`. ⛔ Mai chiamare `permissions`: il file resta privato.
- ⛔ Immagini e token Google non passano dal nostro Worker. Client OAuth «App desktop» separato da quello web dell'accesso, PKCE e ritorno su `127.0.0.1`; token nel Portachiavi / DPAPI.
- Il JSON del client Google resta fuori dal repository: lo leggono gli script di build. Procedura in `docs/screenshot-google-drive.md`.
- Prima il file e gli appunti, poi la rete: la copia locale si toglie solo dopo la conferma di Google.
- Helper macOS separato (`verodesk-screenshot`): un vecchio `verodesk-overlay` già installato, chiamato con un'opzione nuova, mostrerebbe il bordo di sessione.
- Spento di partenza, per non far comparire icona e scorciatoie sui PC dei clienti già installati.
