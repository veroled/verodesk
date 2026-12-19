#!/usr/bin/env bash
set -euo pipefail

SIGNALING="${1:-wss://desk.verotek.io/ws}"
PIN="${2:-}"
BITRATE="${3:-10M}"
if [ -z "$PIN" ]; then
  PIN="$(LC_ALL=C tr -dc '0-9' </dev/urandom | head -c 6)"
  echo "PIN generato casualmente: $PIN (puoi cambiarlo in ~/.config/verodesk/config.json)"
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC_APP="$ROOT_DIR/dist/VeroDeskHost.app"
SRC_BIN="$ROOT_DIR/dist/verodesk-host-mac"
BUNDLE_ID="com.veroled.verodesk.host"

if [ ! -d "$SRC_APP" ] && [ ! -x "$SRC_BIN" ]; then
  echo "ERRORE: $SRC_APP non trovato. Esegui prima ./scripts/build-mac.sh"
  exit 1
fi

CFG_DIR="$HOME/.config/verodesk"
BIN_DIR="$HOME/.local/bin"
APP_DIR="$HOME/Applications"
DST_APP="$APP_DIR/VeroDeskHost.app"
DST_EXEC="$DST_APP/Contents/MacOS/verodesk-host-mac"
PLIST="$HOME/Library/LaunchAgents/it.verodesk.host.plist"
mkdir -p "$CFG_DIR" "$BIN_DIR" "$APP_DIR" "$HOME/Library/LaunchAgents"

# Installa il bundle .app firmato in ~/Applications/VeroDeskHost.app (preserva firma ed estetica TCC)
if [ -d "$SRC_APP" ]; then
  mkdir -p "$DST_APP/Contents/MacOS" "$DST_APP/Contents/Resources"
  cp -f "$SRC_APP/Contents/Info.plist" "$DST_APP/Contents/Info.plist"
  cp -f "$SRC_APP/Contents/MacOS/verodesk-host-mac" "$DST_EXEC"
  chmod +x "$DST_EXEC"
  if [ -f "$SRC_APP/Contents/MacOS/verodesk-screenshot" ]; then
    cp -f "$SRC_APP/Contents/MacOS/verodesk-screenshot" "$DST_APP/Contents/MacOS/verodesk-screenshot"
  fi
  if [ -d "$SRC_APP/Contents/_CodeSignature" ]; then
    mkdir -p "$DST_APP/Contents/_CodeSignature"
    cp -f "$SRC_APP/Contents/_CodeSignature/CodeResources" "$DST_APP/Contents/_CodeSignature/CodeResources" 2>/dev/null || true
  fi
else
  mkdir -p "$DST_APP/Contents/MacOS"
  cp -f "$SRC_BIN" "$DST_EXEC"
  chmod +x "$DST_EXEC"
fi

# Ri-firma sul percorso finale se e' presente un certificato Apple nel Portachiavi
SIGN_ID="${VERODESK_SIGN_IDENTITY:-}"
if [ -z "$SIGN_ID" ]; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Developer ID Application:/ {if (!f) {print $2; f=1}}')"
fi
if [ -z "$SIGN_ID" ]; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Apple Development:/ {if (!f) {print $2; f=1}}')"
fi
if [ -n "$SIGN_ID" ]; then
  codesign --force --deep --options runtime --timestamp=none --identifier "$BUNDLE_ID" --sign "$SIGN_ID" "$DST_APP"
  codesign --verify --deep --strict "$DST_APP"
fi

# Symlink di retrocompatibilita' in ~/.local/bin/verodesk-host-mac -> binario dentro il bundle firmato
if [ -f "$BIN_DIR/verodesk-host-mac" ] && [ ! -L "$BIN_DIR/verodesk-host-mac" ]; then
  mv "$BIN_DIR/verodesk-host-mac" "$HOME/.Trash/verodesk-host-mac.$(date +%s)" 2>/dev/null || true
fi
ln -sfn "$DST_EXEC" "$BIN_DIR/verodesk-host-mac"

# Preserva config.json esistente se l'utente non ha passato argomenti espliciti
if [ ! -f "$CFG_DIR/config.json" ] || [ $# -gt 0 ]; then
  cat > "$CFG_DIR/config.json" <<EOF
{
  "signaling": "$SIGNALING",
  "pin": "$PIN",
  "bitrate": "$BITRATE",
  "fps": 60,
  "local": false,
  "logFile": "$CFG_DIR/host.log"
}
EOF
fi

cat > "$PLIST" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>it.verodesk.host</string>
  <key>ProgramArguments</key>
  <array>
    <string>$DST_EXEC</string>
    <string>--config</string>
    <string>$CFG_DIR/config.json</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>PATH</key>
    <string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>ProcessType</key>
  <string>Interactive</string>
  <key>StandardOutPath</key>
  <string>$CFG_DIR/stdout.log</string>
  <key>StandardErrorPath</key>
  <string>$CFG_DIR/stderr.log</string>
</dict>
</plist>
EOF

UID_NUM="$(id -u)"
launchctl bootout "gui/$UID_NUM/it.verodesk.host" 2>/dev/null || launchctl unload "$PLIST" 2>/dev/null || true
sleep 1.5
launchctl bootstrap "gui/$UID_NUM" "$PLIST" 2>/dev/null || launchctl load -w "$PLIST"

echo "OK: VeroDesk Host macOS installato come bundle firmato ($DST_APP)"
echo "LaunchAgent: $PLIST"
echo "Log: $CFG_DIR/host.log"
