#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
HOST_DIR="$ROOT_DIR/apps/host-windows"
SIG_DIR="$ROOT_DIR/apps/signaling"
DIST_DIR="$ROOT_DIR/dist"
APP_BUNDLE="$DIST_DIR/VeroDeskHost.app"
BUNDLE_ID="com.veroled.verodesk.host"

echo "=== Verifica prerequisiti macOS ==="
if ! command -v go >/dev/null 2>&1; then
  echo "ERRORE: Go non installato. Esegui: brew install go"
  exit 1
fi
if ! command -v ffmpeg >/dev/null 2>&1; then
  echo "ERRORE: FFmpeg non installato. Esegui: brew install ffmpeg"
  exit 1
fi

echo "=== 1. Test Signaling ==="
if command -v node >/dev/null 2>&1; then
  (cd "$SIG_DIR" && node --test src/protocol.test.mjs)
fi

echo "=== 2. Test Host Go (macOS) ==="
(cd "$HOST_DIR" && go mod tidy && go test -v ./...)

echo "=== 3. Compilazione verodesk-host-mac (CGO CoreGraphics + VideoToolbox) ==="
mkdir -p "$DIST_DIR" "$APP_BUNDLE/Contents/MacOS" "$APP_BUNDLE/Contents/Resources"
# Client Google «App desktop» per gli screenshot su Drive: il JSON scaricato da Google Cloud resta
# fuori dal repository. Senza, il programma si compila lo stesso ma Drive risulta non disponibile.
LDFLAGS="-s -w"
GOOGLE_JSON="${VERODESK_GOOGLE_JSON:-$HOME/.config/verodesk/google-desktop.json}"
if [ -f "$GOOGLE_JSON" ]; then
  PKG="verodesk/host-windows/internal/screenshot"
  LDFLAGS="$LDFLAGS -X $PKG.googleClientID=$(plutil -extract installed.client_id raw -o - "$GOOGLE_JSON")"
  LDFLAGS="$LDFLAGS -X $PKG.googleClientSecret=$(plutil -extract installed.client_secret raw -o - "$GOOGLE_JSON")"
  echo "Google Drive: client desktop trovato"
else
  echo "AVVISO: manca $GOOGLE_JSON, gli screenshot non potranno andare su Google Drive"
fi
(cd "$HOST_DIR" && CGO_ENABLED=1 go build -ldflags="$LDFLAGS" -o "$DIST_DIR/verodesk-host-mac" ./cmd/verodesk-host)

echo "=== 4. Creazione bundle VeroDeskHost.app ($BUNDLE_ID) e firma Apple stabile ==="
cp -f "$DIST_DIR/verodesk-host-mac" "$APP_BUNDLE/Contents/MacOS/verodesk-host-mac"
chmod +x "$APP_BUNDLE/Contents/MacOS/verodesk-host-mac"

if [ -f "$HOST_DIR/macos-overlay/main.swift" ] && command -v swiftc >/dev/null 2>&1; then
  echo "=== 4b. Compilazione helper nativo AppKit verodesk-overlay ==="
  swiftc -O -framework AppKit -framework QuartzCore "$HOST_DIR/macos-overlay/main.swift" -o "$DIST_DIR/verodesk-overlay"
  cp -f "$DIST_DIR/verodesk-overlay" "$APP_BUNDLE/Contents/MacOS/verodesk-overlay"
  chmod +x "$APP_BUNDLE/Contents/MacOS/verodesk-overlay"
fi

echo "=== 4c. Compilazione helper nativo AppKit verodesk-screenshot ==="
swiftc -O -target "$(uname -m)-apple-macos13.0" -framework AppKit -framework Carbon "$HOST_DIR/macos-screenshot/main.swift" -o "$DIST_DIR/verodesk-screenshot"
cp -f "$DIST_DIR/verodesk-screenshot" "$APP_BUNDLE/Contents/MacOS/verodesk-screenshot"

if [ -f "$HOST_DIR/assets/AppIcon.icns" ]; then
  cp -f "$HOST_DIR/assets/AppIcon.icns" "$APP_BUNDLE/Contents/Resources/AppIcon.icns"
fi

cat > "$APP_BUNDLE/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>it</string>
  <key>CFBundleExecutable</key>
  <string>verodesk-host-mac</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundleIdentifier</key>
  <string>$BUNDLE_ID</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>VeroDesk Host</string>
  <key>CFBundleDisplayName</key>
  <string>VeroDesk Host</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>0.5.1</string>
  <key>CFBundleVersion</key>
  <string>5</string>
  <key>NSHumanReadableCopyright</key>
  <string>© 2026 VEROLED S.R.L.</string>
  <key>LSUIElement</key>
  <true/>
  <key>NSScreenCaptureUsageDescription</key>
  <string>VeroDesk Host (VEROLED) trasmette lo schermo in sessione remota autorizzata e, se lo attivi, salva i tuoi screenshot.</string>
</dict>
</plist>
EOF

# Seleziona identita' Apple persistente dal Portachiavi (Developer ID Application -> Apple Development)
# Cosi' macOS TCC lega Registrazione schermo e Accessibilita' a Bundle ID + certificato Apple,
# invece che all'hash volatile (CDHash) di un binario ad-hoc.
SIGN_ID="${VERODESK_SIGN_IDENTITY:-}"
if [ -z "$SIGN_ID" ]; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Developer ID Application:/ {print $2; exit}')"
fi
if [ -z "$SIGN_ID" ]; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Apple Development:/ {print $2; exit}')"
fi

if [ -n "$SIGN_ID" ]; then
  echo "Firma Apple trovata: $SIGN_ID"
  codesign --force --deep --options runtime --timestamp=none --identifier "$BUNDLE_ID" --sign "$SIGN_ID" "$APP_BUNDLE"
  codesign --verify --deep --strict "$APP_BUNDLE"
  codesign --force --options runtime --timestamp=none --identifier "$BUNDLE_ID" --sign "$SIGN_ID" "$DIST_DIR/verodesk-host-mac"
else
  echo "AVVISO: nessuna identita' Apple nel Portachiavi; eseguo firma ad-hoc con identifier $BUNDLE_ID"
  codesign --force --deep --identifier "$BUNDLE_ID" --sign - "$APP_BUNDLE"
fi

echo ""
echo "BUILD OK: $APP_BUNDLE"
echo "Binario:  $APP_BUNDLE/Contents/MacOS/verodesk-host-mac"
echo ""
echo "Avvio in locale (controllabile da Windows/iPad/altro Mac in LAN):"
echo "  $APP_BUNDLE/Contents/MacOS/verodesk-host-mac --local --port 8787 --pin <TUO_PIN>"
echo ""
echo "Nota macOS: alla prima esecuzione concedi una sola volta in Impostazioni di Sistema -> Privacy e sicurezza:"
echo "  1) Registrazione schermo -> VeroDesk Host"
echo "  2) Accessibilita -> VeroDesk Host"
