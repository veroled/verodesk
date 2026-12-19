# VeroDesk — Note di aggiornamento (Changelog)

## Screenshot con Google Drive · Host Windows/macOS (preparato, non pubblicato) — 19/12/2026

- **Screenshot senza collegarsi a un altro PC:** icona nella barra dei menu (Mac) o vicino all'orologio (Windows) e scorciatoie. Mac: `⌃⌥3` lo schermo con il puntatore, `⌃⌥4` una zona. Windows: `Ctrl+Stamp` e `Ctrl+Shift+Stamp`.
- **Google Drive:** si collega una volta dal menu. L'immagine va nella cartella «Screenshot» e negli appunti resta il link. Il file è privato: VeroDesk non crea mai condivisioni.
- **Niente si perde:** l'immagine è subito negli appunti; senza rete, senza permesso o con lo spazio finito resta in Immagini › VeroDesk, un avviso lo dice e dal menu si invia più tardi, senza doppioni. Se nel frattempo si è copiato altro, il link non lo sovrascrive.
- **Privacy:** permesso `drive.file` (solo i file creati da VeroDesk). Immagini e token vanno dal PC a Google, mai sui nostri server; il token è nel Portachiavi o cifrato con DPAPI.
- **Spento di partenza:** si attiva con `"screenshot": true` in `config.json` o `--screenshot`; `--solo-screenshot` lo usa senza controllo remoto.
- Testi in italiano, inglese, cinese e arabo. Viewer web e app iOS invariati.

## Viewer web · Host v0.5.1 (preparato, non pubblicato) — 19/12/2026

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
