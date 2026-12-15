#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
APP_BUNDLE="$DIST_DIR/VeroDeskHost.app"
DMG_PATH="$DIST_DIR/VeroDesk-macOS.dmg"
BUNDLE_ID="com.veroled.verodesk.host"

REBUILD="${1:-}"
if [ "$REBUILD" = "--rebuild" ] || [ ! -d "$APP_BUNDLE" ]; then
  echo "=== Compilazione VeroDeskHost.app ==="
  "$ROOT_DIR/scripts/build-mac.sh"
fi

if [ ! -d "$APP_BUNDLE" ]; then
  echo "ERRORE: $APP_BUNDLE non trovato."
  exit 1
fi

DEV_ID="${VERODESK_SIGN_IDENTITY:-}"
if [ -z "$DEV_ID" ]; then
  DEV_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Developer ID Application:/ {if (!f) {print $2; f=1}}')"
fi

IS_DEVELOPER_ID=0
if [ -n "$DEV_ID" ] && [[ "$DEV_ID" == *"Developer ID Application:"* ]]; then
  IS_DEVELOPER_ID=1
  echo "=== Firma Developer ID con timestamp sicuro per Notarizzazione Apple ==="
  codesign --force --deep --options runtime --timestamp --identifier "$BUNDLE_ID" --sign "$DEV_ID" "$APP_BUNDLE"
  codesign --verify --deep --strict "$APP_BUNDLE"
else
  echo "=== Firma locale rilevata (non Developer ID) ==="
  echo "Nota: per distribuire il DMG a utenti esterni senza blocco Gatekeeper serve un certificato 'Developer ID Application' nel Portachiavi."
  codesign --verify --deep --strict "$APP_BUNDLE"
fi

STAGE_DIR="$(mktemp -d "${TMPDIR:-/tmp}/verodesk-dmg-stage.XXXXXX")"
echo "=== Preparazione contenuto DMG in $STAGE_DIR ==="
cp -R "$APP_BUNDLE" "$STAGE_DIR/VeroDeskHost.app"
ln -s /Applications "$STAGE_DIR/Applications"
if [ -f "$ROOT_DIR/CHANGELOG.md" ]; then
  cp -f "$ROOT_DIR/CHANGELOG.md" "$STAGE_DIR/NOVITA.txt"
fi

cat > "$STAGE_DIR/LEGGIMI.txt" <<'EOF'
VeroDesk Host per macOS
=======================

1. Trascina "VeroDeskHost.app" dentro la cartella "Applications".
2. Apri "VeroDeskHost.app" dalla cartella Applicazioni.
3. Alla prima apertura concedi una sola volta i permessi in:
   Impostazioni di Sistema -> Privacy e sicurezza:
   - Registrazione schermo -> VeroDesk Host
   - Accessibilita -> VeroDesk Host

Per avviare una sessione remota dal browser visita:
https://desk.verotek.io/
EOF

if [ -f "$DMG_PATH" ]; then
  rm -f "$DMG_PATH"
fi

echo "=== Creazione immagine compressa $DMG_PATH ==="
hdiutil create \
  -volname "VeroDesk Host" \
  -srcfolder "$STAGE_DIR" \
  -ov \
  -format UDZO \
  "$DMG_PATH"

if [ "$IS_DEVELOPER_ID" -eq 1 ]; then
  echo "=== Firma DMG con Developer ID ==="
  codesign --force --timestamp --sign "$DEV_ID" "$DMG_PATH"
  codesign --verify --verbose=2 "$DMG_PATH"

  if [ -n "${VERODESK_NOTARY_PROFILE:-}" ]; then
    echo "=== Invio Notarizzazione Apple (profilo: $VERODESK_NOTARY_PROFILE) ==="
    xcrun notarytool submit "$DMG_PATH" --keychain-profile "$VERODESK_NOTARY_PROFILE" --wait
    xcrun stapler staple "$DMG_PATH"
    xcrun stapler validate "$DMG_PATH"
    echo "NOTARIZZAZIONE COMPLETATA E FISSATA SUL DMG."
  else
    echo "Nota: imposta VERODESK_NOTARY_PROFILE=<profilo> (creato con xcrun notarytool store-credentials) per notarizzare automaticamente il DMG."
  fi
fi

# Pulizia cartella temporanea in /tmp (mai sul repo)
if [ -d "$STAGE_DIR" ]; then
  mv "$STAGE_DIR" "$HOME/.Trash/verodesk-dmg-stage-$(date +%Y%m%d-%H%M%S)" 2>/dev/null || true
fi

DMG_SIZE="$(du -h "$DMG_PATH" | awk '{print $1}')"
echo ""
echo "DMG PRONTO: $DMG_PATH ($DMG_SIZE)"
echo "Per pubblicare su R2 (dopo approvazione e notarizzazione):"
echo "  wrangler r2 object put verodesk-downloads/VeroDesk-macOS.dmg --file=\"$DMG_PATH\" --content-type=\"application/x-apple-diskimage\""
