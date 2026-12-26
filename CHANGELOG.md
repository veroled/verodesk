# VeroDesk — Note di aggiornamento (Changelog)

## App iOS v1.1.2 (build 13, preparata) — 26/12/2026

- **UI Apple 2.1 Liquid Glass + `VeroLEDUI`:** adottato il pacchetto Swift `VeroLEDUI` (`.veroled(.sistema)` e `@Environment(\.vero)`) con supporto tema Chiaro/Scuro adattivo su Home e Darkroom sul video remoto, card concentriche `ConcentricRectangle` senza bordini grezzi 1 px, barra sessione e pulsanti in Liquid Glass nativo (`GlassEffectContainer`, `.glassEffect`, `.glassProminent`, `.glass` con fallback iOS 17–25).
- **Fascia trackpad sopra la tastiera iOS:** barra trackpad dedicata nella toolbar sopra la tastiera per spostare il cursore (e far scorrere la vista zoomata) scorrendo col pollice e fare clic sinistro con un tap, senza conflitti coi tasti `Ctrl+C`/`Ctrl+V` o con la tastiera di sistema.
- **Auto-aggancio (avvio + riaggancio sessione):** riaggancio automatico fino a 3 tentativi se la rete cambia o l'app torna dal background (con pulsante *Annulla* e stop immediato su *Disconnetti*), più switch *Auto-aggancio all'apertura* per singolo PC preferito.
- **Incolla da iPhone con `Ctrl+V` / `⌘V` e campo testo:** premendo `Ctrl+V` (o `⌘V` verso Mac) nella barra tastiera, se su iPhone è stato copiato nuovo testo lo sincronizza e lo incolla subito sul PC remoto tramite `clipboard_paste` (senza sovrascrivere file/immagini copiati sul PC quando gli appunti iPhone non sono cambiati); anche l'incolla nativo iOS dentro il campo tastiera invia l'intero testo in un unico comando atomico. `Ctrl+C` richiede subito gli appunti del PC.
- **Zoom massimo portato a `10×` (prima `4×`):** pinch-to-zoom fluido fino a 10× con pan preciso su tutti gli angoli anche su schermi 2560×1440 / 4K, e l'auto-zoom tastiera rispetta lo zoom già impostato dall'utente senza ridurlo.
- **Registro errori `log.verotek.io`:** interruttore «Invia errori tecnici a VEROTEK» nella schermata iniziale, spento di partenza, in italiano, inglese, cinese e arabo. Solo codici: `signaling-interrotto`, `host-non-online`, `chiuso-dall-host`, `negoziazione-fallita`, `motore-non-avviato`, `p2p-non-riuscito`, `collegamento-caduto`, `video-non-arrivato`, `server-ice-non-disponibili`, `servizio-irraggiungibile`, `accesso-fallito`, `condivisione-schermo-interrotta`, `arresto`, `blocco`. Mai ID del PC, PIN, testo dell'errore o immagini.
- Privacy manifest e informativa `desk.verotek.io/privacy/` aggiornati (l'informativa va pubblicata prima dell'app). Primi test dell'app in `apps/ios/Tests`.

## Viewer web · Host v0.5.1 — 21/12/2026

- **Fix bande verdi su Chrome e 0 fotogrammi su Safari/iOS (H.264 multi-slice):** [`NALSplitter.Feed`](apps/host-windows/internal/capture/h264.go) riassembla ora tutte le slice orizzontali appartenenti allo stesso fotogramma (`first_mb_in_slice > 0`) in un unico `AccessUnit` WebRTC invece di chiudere un frame a ogni slice (bug introdotto quando `libx264 -tune zerolatency` o encoder hardware emettono più slice per frame).
- **Video assente all'avvio:** il viewer lascia all'host il tempo di avviare la cattura invece di farla ripartire a 3,5 e 7 secondi; l'host 0.5.1 ignora i riavvii mentre la cattura sta partendo e conserva il punto raggiunto nella catena degli encoder.
- **Cambio qualità:** l'host apriva la nuova cattura prima di chiudere la vecchia e, contendendosi la scheda video, il video si fermava. Ora ne gira una alla volta, la qualità scelta durante l'avvio viene applicata e il viewer non manda più un secondo riavvio.
- **PC molto carico (Windows):** l'host 0.5.1 gira a priorità alta e la cattura sopra il normale; prima, con la CPU piena, video e clic restavano in coda dietro agli altri programmi.
- **Clic che non arrivano:** l'host 0.5.1 riconosce gli input rifiutati (su Windows, finestra aperta come amministratore; su macOS, Accessibilità non concessa) e il viewer lo mostra.
- **Registro errori `log.verotek.io`** (`apps/log/`): Worker e D1 nell'Unione Europea, 30 giorni. Il viewer invia i soli codici tecnici; sull'host è spento e si attiva con `--diagnostica`.

## v0.5.0 (Web & Host Windows/macOS) · App iOS v1.1.1 — 16/12/2026

- **Più monitor:** l'host invia l'elenco degli schermi (`monitors`) e cambia schermo su `select_monitor`. macOS: `CGGetActiveDisplayList` = indice `Capture screen N` di avfoundation; Windows: DXGI adattatore 0 = `ddagrab output_idx`, schermi su un'altra GPU con `gdigrab` e offset. Il mouse viene mappato sul rettangolo dello schermo scelto (`MOUSEEVENTF_VIRTUALDESK` su Windows).
- **Qualità adattiva (Web):** se il tempo di andata e ritorno resta oltre la soglia per 2 s, la qualità scende di un gradino (al massimo una volta ogni 15 s) per evitare secondi di ritardo sul cursore.
- **Durate dei fotogrammi reali:** l'host non taglia più a 120 ms la durata dopo una pausa della cattura (disallineava l'orologio RTP dal tempo reale).
- **Bitrate iniziale 8M** allineato al preset «Fluida 8M» del viewer (prima 10M).
- **App iOS v1.1.1 (build 12):** selettore monitor nel menu sessione + correzione blocco mouse 3–5 s (commit 447c257, mai pubblicata con la build 10).

## v0.4.0 (Web & Host Windows/macOS) · App iOS v1.1.0 — 15/12/2026

### Web (`desk.verotek.io`)
- **Restyling completo stile Apple / Dieter Rams:** tipografia SF Pro su tutti i pulsanti e controlli, raggio uniforme 10 px, CTA primarie ad alto contrasto, card dispositivi allineate, griglia 3 colonne scure per i download e zero errori console.
- **Screenshot copiato negli appunti + Ritaglio area:** scorciatoie sicure (`Ctrl+Shift+S`, `Alt+S`, `Ctrl+Alt+A` per schermo intero; `Alt+Shift+S` per ritaglio) compatibili con Safari e Chrome, più download PNG opzionale.
- **Copia/Incolla nativo affidabile su Safari e Chrome:** trappola editabile invisibile (`pasteTrap`) con focus persistente desktop per `Cmd+V` / `Ctrl+V` senza bollone "Incolla" né popup permessi.
- **Registro Eventi remoto e Diagnostica 1-clic** dentro *Salute PC*: filtri Crash & Riavvii, Errori e Sistema, deduplica automatica spam servizi, diagnosi sintetica e copia completa del report.
- **Azioni rapide PC & Spegni monitor (DPMS):** Gestione Attività, Terminale, Riavvia Esplora/Finder, Blocca schermo e **Spegni monitor** (standby reale del display lasciando acceso il PC), con avviso automatico se VeroDesk Host sul PC va aggiornato.
- **Note di aggiornamento integrate** accessibili direttamente dal badge versione e dal footer.

### Software Host Windows & macOS (`v0.4.0`)
- **Spegnimento monitor da remoto (`display_off`):** standby DPMS reale via Win32 `SC_MONITORPOWER` su Windows e `pmset displaysleepnow` su macOS (il PC e i servizi in background restano accesi).
- **Registro Eventi remoto on-demand (`events_get`):** lettura sicura e veloce degli eventi Windows (`Get-WinEvent` UTF-8) e macOS (`DiagnosticReports` + `pmset` + Unified Log) con deduplica automatica.
- **Azioni rapide whitelisted (`system_action`):** solo 5 comandi sicuri predefiniti, zero shell arbitraria.
- **Versione esposta in telemetria & CLI (`--version`):** visibile in *Salute PC* e nei log di avvio.

### App iOS & iPadOS (`v1.1.0`)
- **Wake-on-LAN nativo su iPhone e iPad:** pulsante *Accendi PC (WoL)* sulle schede offline con doppio invio automatico (Magic Packet UDP diretto in Wi-Fi locale + relay cloud Peer/NAS da fuori ufficio) e verifica online automatica.
- **Screenshot 1-tap in sessione:** cattura immediata del fotogramma remoto copiato negli appunti di iPhone/iPad.
- **Registro Eventi live e Azioni rapide PC** (incluso **Spegni monitor**) direttamente nel pannello *Salute PC*.
- **Note di aggiornamento integrate** nella Home dell'app.

---

## v0.3.1 (Web & Host) · App iOS v1.0.0 — 14/12/2026
- **Wake-on-LAN & Guida facile BIOS:** accensione remota via Peer/NAS relay, check automatico scheda di rete, MAC e Avvio Rapido Windows, guida BIOS passo-passo per marca scheda madre.
- **Pubblicazione ufficiale App Store iOS/iPadOS (`v1.0.0`):** accesso con Apple e Google, rubrica cifrata AES-256-GCM, cursore compatto ad alta precisione, auto-zoom intelligente sui campi di testo con ripristino su Invio, supporto IT / EN / AR.
- **Ottimizzazione cattura macOS & Windows:** avvio flusso VideoToolbox/AMF in < 1 secondo, gestione automatica Accessibilità macOS e riconnessione pulita delle sessioni.
