#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
APP_BUNDLE="$DIST_DIR/VeroDeskHost.app"
DMG_PATH="$DIST_DIR/VeroDesk-macOS.dmg"
BUNDLE_ID="com.veroled.verodesk.host"

# Opzioni:
#   --rebuild       ricompila VeroDeskHost.app prima di creare il DMG
#   --solo-locale   build di PROVA senza Developer ID né notarizzazione:
#                   produce VeroDesk-macOS-SOLO-LOCALE.dmg, che NON va pubblicato
#                   (Gatekeeper lo rifiuta sui Mac dei clienti).
# Senza --solo-locale lo script si FERMA se manca il certificato
# "Developer ID Application" o se la notarizzazione Apple non riesce
# (16/12/2026: il DMG online firmato "Apple Development" non si apriva).
REBUILD=""
SOLO_LOCALE=0
for arg in "$@"; do
  case "$arg" in
    --rebuild) REBUILD="--rebuild" ;;
    --solo-locale) SOLO_LOCALE=1 ;;
    *) echo "Opzione sconosciuta: $arg" >&2; exit 2 ;;
  esac
done
if [ "$SOLO_LOCALE" -eq 1 ]; then
  DMG_PATH="$DIST_DIR/VeroDesk-macOS-SOLO-LOCALE.dmg"
fi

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
elif [ "$SOLO_LOCALE" -eq 1 ]; then
  echo "=== Build SOLO LOCALE: nessun Developer ID, il DMG NON è distribuibile ==="
  codesign --verify --deep --strict "$APP_BUNDLE"
else
  echo "ERRORE: nel Portachiavi non c'è un certificato 'Developer ID Application'." >&2
  echo "Senza di esso macOS (Gatekeeper) rifiuta VeroDeskHost.app sui Mac dei clienti." >&2
  echo "Il certificato lo crea l'Account Holder su developer.apple.com → Certificates → Developer ID Application." >&2
  echo "Per una build di prova usare: $0 --solo-locale" >&2
  exit 1
fi

# Credenziali di notarizzazione: profilo notarytool oppure chiave API App Store Connect.
NOTARY_ARGS=()
if [ -n "${VERODESK_NOTARY_PROFILE:-}" ]; then
  NOTARY_ARGS=(--keychain-profile "$VERODESK_NOTARY_PROFILE")
elif [ -n "${ASC_KEY_ID:-}" ] && [ -n "${ASC_ISSUER_ID:-}" ]; then
  ASC_KEY_PATH="${ASC_KEY_PATH:-$HOME/.appstoreconnect/private_keys/AuthKey_${ASC_KEY_ID}.p8}"
  if [ ! -f "$ASC_KEY_PATH" ]; then
    echo "ERRORE: chiave API App Store Connect non trovata in $ASC_KEY_PATH" >&2
    exit 1
  fi
  NOTARY_ARGS=(--key "$ASC_KEY_PATH" --key-id "$ASC_KEY_ID" --issuer "$ASC_ISSUER_ID")
fi
if [ "$IS_DEVELOPER_ID" -eq 1 ] && [ "${#NOTARY_ARGS[@]}" -eq 0 ]; then
  echo "ERRORE: credenziali di notarizzazione assenti." >&2
  echo "Impostare VERODESK_NOTARY_PROFILE oppure ASC_KEY_ID + ASC_ISSUER_ID (chiave .p8 in ~/.appstoreconnect/private_keys)." >&2
  exit 1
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

  echo "=== Invio Notarizzazione Apple ==="
  NOTARY_OUT="$(xcrun notarytool submit "$DMG_PATH" "${NOTARY_ARGS[@]}" --wait 2>&1)" || true
  echo "$NOTARY_OUT"
  if ! echo "$NOTARY_OUT" | grep -q "status: Accepted"; then
    echo "ERRORE: notarizzazione NON accettata da Apple. DMG rinominato e da non pubblicare." >&2
    echo "Dettagli: xcrun notarytool log <submission-id> ${NOTARY_ARGS[*]}" >&2
    mv -f "$DMG_PATH" "${DMG_PATH%.dmg}-NON-NOTARIZZATO.dmg"
    exit 1
  fi
  xcrun stapler staple "$DMG_PATH"
  xcrun stapler validate "$DMG_PATH"

  echo "=== Controllo Gatekeeper (come sul Mac di un cliente) ==="
  spctl -a -vv -t open --context context:primary-signature "$DMG_PATH"
  MNT="$(mktemp -d "${TMPDIR:-/tmp}/verodesk-dmg-check.XXXXXX")"
  hdiutil attach -nobrowse -readonly -mountpoint "$MNT" "$DMG_PATH" >/dev/null
  if ! spctl -a -vv -t exec "$MNT/VeroDeskHost.app"; then
    hdiutil detach "$MNT" -quiet || true
    echo "ERRORE: Gatekeeper rifiuta VeroDeskHost.app dentro il DMG." >&2
    exit 1
  fi
  hdiutil detach "$MNT" -quiet || true
  echo "NOTARIZZAZIONE COMPLETATA, FISSATA SUL DMG E ACCETTATA DA GATEKEEPER."
fi

# Pulizia cartella temporanea in /tmp (mai sul repo)
if [ -d "$STAGE_DIR" ]; then
  mv "$STAGE_DIR" "$HOME/.Trash/verodesk-dmg-stage-$(date +%Y%m%d-%H%M%S)" 2>/dev/null || true
fi

DMG_SIZE="$(du -h "$DMG_PATH" | awk '{print $1}')"
echo ""
echo "DMG PRONTO: $DMG_PATH ($DMG_SIZE)"
if [ "$SOLO_LOCALE" -eq 1 ]; then
  echo "ATTENZIONE: build SOLO LOCALE, non firmata Developer ID né notarizzata. NON pubblicare su R2."
  exit 0
fi
echo "Per pubblicare su R2 (DMG notarizzato e verificato con Gatekeeper):"
echo "  wrangler r2 object put verodesk-downloads/VeroDesk-macOS.dmg --file=\"$DMG_PATH\" --content-type=\"application/x-apple-diskimage\""
