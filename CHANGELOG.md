# VeroDesk — Note di aggiornamento (Changelog)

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
