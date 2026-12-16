# Handoff tecnico per Claude — VeroDesk (15–16/12/2026)

> Documento di passaggio consegne dalla sessione Antigravity (`8c6f69f0-508e-4060-9424-ee2806a23256`) a **Claude** (Windows e Mac) per revisione, verifica sul campo e ottimizzazioni successive.
> Transcript completo su Windows: `C:\Users\CRI90\.gemini\antigravity\brain\8c6f69f0-508e-4060-9424-ee2806a23256\.system_generated\logs\transcript.jsonl`

---

## 1. Cosa è stato fatto, committato e pubblicato (`origin/main`)

Tutti i commit seguenti sono già su `origin/main` (testati `23/23` su `tests/arch-verification.test.mjs` + `apps/signaling/src/protocol.test.mjs` e `go test ./...` su `apps/host-windows`):

1. **`f1154ae` · `style(web-viewer): allineamento UI a veroled-ui 2.1, barra sessione e telemetria Liquid Glass`**
   - Caricato **`Google Sans Flex` Variable** self-hosted (`apps/web-viewer/assets/fonts/`).
   - Portata l'intera palette da Tailwind legacy (`#0b0c0e`, `#14161a`, `#3b82f6`, `#22c55e`, `#f59e0b`, `#f97316` — 0 residui) ad **Apple Charcoal `veroled-ui 2.1`** (`#161618`, `#222225`, `#2c2c2e`, Apple System Colors `#30d158`, `#ffd60a`, `#ff453a`, `#0a84ff`).
   - Ripulita la barra sessione `.session-hud` (stile toolbar macOS senza 8 scatolotti bordati) e riprogettato `.health-drawer` in **Liquid Glass senza scatole dentro scatole** (hairline `1 px`, lista WoL senza riquadri verdi, Azioni Rapide Apple Tinted, Segmented Control su 1 riga per Registro Eventi, lista eventi cronologica hairline senza card arancioni, 1 sola CTA primaria bianca).
   - **Conformità legale Apple**: rimossi i 2 loghi isolati della mela morsicata dai pulsanti di download `macOS` e `iPhone e iPad` (sostituiti con 3 icone hardware lineari neutre).
   - **Fix SVG Sign in with Apple**: sostituito il vecchio path SVG corrotto della mela su `#btnLoginApple` (mancava la foglia superiore e aveva una punta rotta in basso a destra) con il tracciato integro (`viewBox="0 0 814 1000"`) e colori ufficiali Apple HIG (`#FFFFFF` / `#000000`).
   - Deploy Cloudflare completato su `desk.verotek.io`, `desk.veroled.it`, `desk.veroled.com`.

2. **`abe43c1` · `fix(assist-host): negoziazione WebRTC Unified Plan, coda ICE e diagnostica browser`**
   - Risolto il blocco a **0 pacchetti video** nella modalità browser *«Ricevi assistenza»* (`Cliente XXX-XXX-XXX` su Edge/Chrome):
     - `assist-host.js`: ora chiama `pc.setRemoteDescription(offer)` **prima** di agganciare la traccia video al transceiver remoto (`videoTransceiver.direction = "sendonly"` + `replaceTrack`), evitando `a=inactive` in Unified Plan.
     - `assist-host.js`: aggiunta coda `pendingRemoteIce` + `hasRemoteDescription` per non perdere i candidati ICE del tecnico durante `await fetch("/api/ice-servers")`.
     - `app.js`: quando `viewOnlySession === true` non mostra più il messaggio fuorviante su PowerShell Windows Host.
   - Verificato con test WebRTC reale in Chrome headless (`answerHasSendonly: true`, `queuedIceFlushed: 2`, `packetsReceived: 20`, `framesDecoded: 2`) e deployato online (`?v=20261215b`).

3. **`b0c2759` · `feat(host-win): VeroDesk.exe 1-clic zero-PowerShell (default desk.verotek.io, auto-PIN e auto-FFmpeg)`**
   - Risolta l'esigenza del titolare di poter **controllare mouse e tastiera** su PC di clienti Windows senza chiedere comandi PowerShell né estrazione ZIP:
     - `apps/host-windows/cmd/verodesk-host/main.go`: default cambiato a modalità remota `wss://desk.verotek.io/ws` (`--local` ora default `false`), generazione automatica PIN a 6 cifre salvato in `%LOCALAPPDATA%\VeroDesk\config.json`, finestra pulita con ID/PIN e log tecnici instradati su `host.log`.
     - `apps/host-windows/internal/capture/ffmpeg_bootstrap.go` (+ unit test): se manca `ffmpeg.exe` sul PC del cliente, lo scarica ed estrae atomicamente da `https://desk.verotek.io/download/ffmpeg-win64.zip` in `%LOCALAPPDATA%\VeroDesk\ffmpeg.exe`.
     - Aggiunti `VeroDesk.exe` e `ffmpeg-win64.zip` alla whitelist `/download/` in `apps/signaling/src/index.ts`; pulsante Windows su `desk.verotek.io` puntato direttamente a `/download/VeroDesk.exe`.
     - Compilati e caricati su R2 `verodesk-downloads`: `VeroDesk.exe` (11,37 MB), `VeroDesk-Windows-x64.zip` (13,92 MB), `ffmpeg-win64.zip` (89,74 MB); Worker deployato (`Version ID: 31ca374f-f99e-4a70-bc80-11bd3540d01e`).

4. **`447c257` + `e173ef6` · `fix(ios): risolto blocco mouse 3-5s` + `bump build a 11 (v1.1.0)`**
   - Identificate e corrette le 3 cause del blocco del mouse di 3–5 s sull'app iOS:
     1. `RemoteVideoView.swift`: rimosso il `return false` in `gestureRecognizerShouldBegin` su `oneFingerPanGesture` (che in UIKit mandava `pan1` in `.failed` per l'intero tocco sui movimenti lenti `< 5,5 pt`); deadzone `3 pt` spostata in `.changed`.
     2. `RemoteVideoView.swift`: `longPress` bloccato se `pan1` è già attivo, e implementato il trascinamento trackpad anche in `handleLongPress(.changed)`. Eliminata la ricreazione continua di `Task` in `pulsePointerGuide()` durante il pan.
     3. `WebRTCClient.swift`: throttle `sendMouseMove` portato da `7 ms` (~142 Hz) a `15 ms` (~65 Hz) con **controllo backpressure `ch.bufferedAmount <= 8192`** e *coalescing* su `pendingMouseMove` (zero code SCTP e zero fallback intasante su `control`). Evitate riscritture ridondanti di `@Observable` in `startStatsLoop`.
   - `apps/ios/project.yml` aggiornato a `CURRENT_PROJECT_VERSION: "11"` (`MARKETING_VERSION: "1.1.0"`). Sul Mac è stato eseguito `git pull` e `xcodegen generate` aprendo `VeroDesk.xcodeproj`.

---

## 2. Ottimizzazioni prioritarie proposte per Claude

1. **iOS · Azzerare completamente i re-render SwiftUI durante il movimento del mouse (120 Hz ProMotion)**
   - In `apps/ios/Sources/SessionView.swift` (`L58-L78`, `L480-L515`), `RemoteTouchSurface` scrive ancora `@Binding var cursorNormalized` a ogni movimento del dito, causando il re-render dell'intero `SessionView.body` (inclusi `MetalVideoCanvas.updateUIView` e `dockedTopBar`) fino a 120 volte/s.
   - **Ottimizzazione consigliata**: spostare il cursore freccia (`MouseArrowShape`) in un `CAShapeLayer` nativo dentro la `UIView` di `RemoteTouchSurface` (aggiornato con `CATransaction.setDisableActions(true)` a 0 ms senza toccare lo stato SwiftUI!), sincronizzando `cursorNormalized` verso SwiftUI solo su click / apertura tastiera / fine pan.
   - Verificare in Xcode anche l'eventuale disponibilità di `playoutDelayHint` / low-latency jitter buffer sull'SDK `WebRTC` v159 per iOS, e lanciare `node /Users/veroled/veroled-ui/scripts/verifica-swift.mjs apps/ios` prima dell'upload App Store (`ASC_KEY_ID=6B4G7LNBW4`).

2. **Host Go (`session.go` / `h264.go`) · Evitare freeze video di 2–4 s su PLI RTCP mobile**
   - In `apps/host-windows/internal/webrtc/session.go` (`L380-L404`), quando arriva un `RTCP PLI/FIR` senza keyframe negli ultimi 6 s, l'host chiama `a.restartCapture(...)` uccidendo e riavviando FFmpeg (2–4 s di blocco visivo percepito su iPhone in 4G/5G).
   - **Ottimizzazione consigliata**: verificare/forzare intervallo GOP/IDR regolare (es. `-g 120` o `2s` su tutti gli encoder `amf`, `nvenc`, `qsv`, `videotoolbox`, `x264` con `keyint_min` / `forced-idr`) così `lastKeyNs` resta sempre `< 2,5 s` e il riavvio distruttivo di FFmpeg non scatta mai su perdite di pacchetti normali.

3. **R2 `ffmpeg-win64.zip` · Ridurre il peso del primo avvio su Windows da 89,7 MB a ~30 MB**
   - Attualmente `verodesk-downloads/ffmpeg-win64.zip` su R2 è stato impacchettato dalla build `full_build` locale (`89,74 MB`) perché `gyan.dev` era in throttling.
   - **Ottimizzazione consigliata**: sostituirlo su R2 con una build `essentials` (solo `ffmpeg.exe`, ~30–38 MB compressi) testata con `ddagrab`/`gdigrab`/`h264_nvenc`/`h264_amf`/`h264_qsv`/`libx264`, così il primo avvio 1-clic di `VeroDesk.exe` su un PC cliente vergine scende a pochi secondi.

4. **UX Cliente Windows (`VeroDesk.exe`) · Finestra nativa compatta + SmartScreen**
   - Oggi `VeroDesk.exe` apre una console pulita con ID e PIN. Come evoluzione successiva: piccola finestra Win32/GUI nativa (ID grande + pulsante «Copia ID e PIN» + stato connessione + «Disconnetti») e firma digitale Authenticode (Azure Trusted Signing) per rimuovere l'avviso SmartScreen.

5. **Verifica live end-to-end ancora da fare sul campo**
   - Testare live su iPhone reale la build `11` (`v1.1.0`) contro host Mac e Windows (trackpad lento, long-press drag, 4G/5G).
   - Testare live `VeroDesk.exe` scaricato da `https://desk.verotek.io/download/VeroDesk.exe` su un PC Windows senza FFmpeg preinstallato.
   - Testare live `Ricevi assistenza` da Edge cliente → Chrome tecnico (`abe43c1`).
