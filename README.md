# VeroDesk · by VEROLED S.R.L.

Controllo remoto P2P gratuito, cifrato end-to-end (WebRTC DTLS/SRTP) a **60 fps** direttamente dal browser — per **Windows**, **macOS**, **Web** e **iOS/iPadOS** (`IT · EN · 中文 · AR`).

- **Web Viewer ufficiale:** https://desk.verotek.io/
- **App iPhone & iPad (Apple App Store, gratuita):** https://apps.apple.com/it/app/verodesk/id6846819014 (`io.verotek.desk`, iOS/iPadOS 17+)
- **Zero timer, zero blocco uso commerciale, zero pubblicità sullo schermo remoto**
- **Sicurezza host nativa:** conferma obbligatoria nuovi operatori (TOFU · *Consenti sempre / Solo ora / Rifiuta*), bordo perimetrale luminoso attivo con **Disconnetti 1-clic** e **Schermo Privacy** hardware (`WDA_EXCLUDEFROMCAPTURE` / `NSWindowSharingNone`)

## Architettura

- `apps/host-windows/` — Host Go nativo cross-platform (Windows DXGI/AMF/NVENC/QSV + macOS VideoToolbox/AVFoundation, WakeDisplay DPMS, ScanCode multi-layout, appunti bidirezionali, telemetria Salute PC, overlay nativo Win32/AppKit)
- `apps/web-viewer/` — Viewer Web zero-install + modulo *Ricevi assistenza* con QR Code locale (`IT`, `EN`, `中文`, `العربية` RTL)
- `apps/signaling/` — Cloudflare Worker + Durable Object (`SessionRoom`) + D1/R2 + Google/Apple OAuth
- `apps/ios/` — App nativa SwiftUI iOS/iPadOS + ReplayKit Broadcast Extension
- `apps/telemetry/` — Hub telemetria leggero (< 1 KB `t.js`) con supporto UTM

## Avvio rapido su Windows

```powershell
# Installazione / aggiornamento 1-riga (PowerShell)
irm https://desk.verotek.io/update-win.ps1 | iex

# Oppure da sorgente (Go 1.22+ e FFmpeg):
.\scripts\build.ps1
.\dist\verodesk-host.exe --local --port 8787 --pin <TUO_PIN>
```

## Avvio rapido su macOS

```bash
# Prerequisiti: brew install go ffmpeg
chmod +x scripts/build-mac.sh scripts/install-autostart-mac.sh
./scripts/build-mac.sh

# Avvio locale (encoder hardware Apple VideoToolbox 60 fps):
./dist/VeroDeskHost.app/Contents/MacOS/verodesk-host-mac --local --port 8787 --pin <TUO_PIN>

# Oppure installazione LaunchAgent collegato a desk.verotek.io:
./scripts/install-autostart-mac.sh wss://desk.verotek.io/ws <TUO_PIN>
```

Alla prima esecuzione su macOS concedere in **Impostazioni di Sistema → Privacy e sicurezza**:
1. **Registrazione schermo** → *VeroDesk Host*
2. **Accessibilità** → *VeroDesk Host* (per mouse e tastiera `CGEvent`)

## Screenshot su Google Drive (host, spento di partenza)

Con `"screenshot": true` in `config.json` (o `--screenshot`) compare un'icona con menu. Scorciatoie: Mac `⌃⌥3` schermo, `⌃⌥4` zona; Windows `Ctrl+Stamp`, `Ctrl+Shift+Stamp`. `--solo-screenshot` avvia solo questa funzione, senza controllo remoto. Configurazione Google e prova: [`docs/screenshot-google-drive.md`](docs/screenshot-google-drive.md).

## Modalità Internet (Cloudflare Worker)

- **Web Viewer HTTPS:** `https://desk.verotek.io/`
- **Signaling WebSocket:** `wss://desk.verotek.io/ws`

```bash
cd apps/signaling
npm install
npm test
npx wrangler deploy
```

## Licenza & Autore

Sviluppato nei laboratori di **VEROLED S.R.L.** · [veroled.it](https://veroled.it/) · [verotek.io](https://verotek.io/)
