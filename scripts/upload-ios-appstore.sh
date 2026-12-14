#!/usr/bin/env bash
set -euo pipefail

# Archivia e carica VeroDesk iOS/iPadOS (io.verotek.desk) su App Store Connect / TestFlight.
# Prerequisito: record App "VeroDesk" (Bundle ID io.verotek.desk) creato su App Store Connect.

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
IOS_DIR="$ROOT_DIR/apps/ios"
ARCHIVE_PATH="$ROOT_DIR/dist/VeroDesk-iOS.xcarchive"
EXPORT_DIR="/tmp/verodesk-ios-export"

KEY_ID="${ASC_KEY_ID:?Imposta ASC_KEY_ID}"
ISSUER_ID="${ASC_ISSUER_ID:?Imposta ASC_ISSUER_ID}"
KEY_PATH="${ASC_KEY_PATH:-$HOME/.appstoreconnect/private_keys/AuthKey_${KEY_ID}.p8}"

if [[ ! -f "$KEY_PATH" ]]; then
  echo "Errore: chiave App Store Connect non trovata in $KEY_PATH" >&2
  exit 1
fi

echo "▶ 1/4 Verifica conformità SwiftUI..."
node /Users/veroled/veroled-ui/scripts/verifica-swift.mjs "$IOS_DIR"

echo "▶ 2/4 Rigenerazione progetto XcodeGen..."
cd "$IOS_DIR"
/opt/homebrew/bin/xcodegen generate

echo "▶ 3/4 Archiviazione Release arm64 ($ARCHIVE_PATH)..."
rm -rf "$ARCHIVE_PATH" "$EXPORT_DIR"
xcodebuild archive \
  -project VeroDesk.xcodeproj \
  -scheme VeroDesk \
  -configuration Release \
  -destination 'generic/platform=iOS' \
  -archivePath "$ARCHIVE_PATH" \
  -allowProvisioningUpdates \
  -authenticationKeyPath "$KEY_PATH" \
  -authenticationKeyID "$KEY_ID" \
  -authenticationKeyIssuerID "$ISSUER_ID"

echo "▶ 4/4 Upload firmato su App Store Connect..."
xcodebuild -exportArchive \
  -archivePath "$ARCHIVE_PATH" \
  -exportOptionsPlist "$IOS_DIR/ExportOptions.plist" \
  -exportPath "$EXPORT_DIR" \
  -allowProvisioningUpdates \
  -authenticationKeyPath "$KEY_PATH" \
  -authenticationKeyID "$KEY_ID" \
  -authenticationKeyIssuerID "$ISSUER_ID"

echo "✅ Upload VeroDesk iOS su App Store Connect completato."
