#!/bin/zsh
# Uygulamayı arşivleyip TestFlight'a yükler (App Store Connect API anahtarıyla; Apple şifresi gerekmez).
# Kullanım: ios/scripts/testflight.sh [sunucu ayar dosyası]
#   Sunucu ayar dosyası DOMAIN ve CLIENT_KEY taşır; varsayılan ~/yabidi-secrets/test/compose.env (test.yabidi.com).
# Gerekenler: ~/yabidi-secrets/apple/apple.env (ASC_KEY_ID, ASC_ISSUER_ID, ASC_KEY_FILE, APPLE_TEAM_ID).
# Derleme numarası ana daldaki commit sayısıdır; aynı commit'ten ikinci yükleme için BUILD_NUMBER=<daha büyük> verilir.
# Sırlar komut satırına ve günlüğe yazılmaz: sunucu adresi ve anahtar geçici bir xcconfig dosyasıyla verilir.
set -euo pipefail
cd "${0:A:h}/.."

SERVER_ENV=${1:-$HOME/yabidi-secrets/test/compose.env}
source "$HOME/yabidi-secrets/apple/apple.env"
DOMAIN=$(sed -n 's/^DOMAIN=//p' "$SERVER_ENV")
CLIENT_KEY=$(sed -n 's/^CLIENT_KEY=//p' "$SERVER_ENV")
[[ -n "$DOMAIN" && -n "$CLIENT_KEY" ]] || { echo "$SERVER_ENV içinde DOMAIN ve CLIENT_KEY olmalı"; exit 1; }

BUILD_NUMBER=${BUILD_NUMBER:-$(git rev-list --count HEAD)}
OUT=build/testflight
rm -rf "$OUT" && mkdir -p "$OUT"
umask 077
cat > "$OUT/server.xcconfig" <<EOF
YB_API_BASE_URL = https:/\$()/$DOMAIN
YB_API_CLIENT_KEY = $CLIENT_KEY
CURRENT_PROJECT_VERSION = $BUILD_NUMBER
EOF
cat > "$OUT/ExportOptions.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>method</key><string>app-store-connect</string>
	<key>destination</key><string>upload</string>
	<key>teamID</key><string>$APPLE_TEAM_ID</string>
	<key>signingStyle</key><string>automatic</string>
	<key>manageAppVersionAndBuildNumber</key><false/>
	<key>uploadSymbols</key><true/>
</dict>
</plist>
EOF
AUTH=(-allowProvisioningUpdates -authenticationKeyPath "$ASC_KEY_FILE"
      -authenticationKeyID "$ASC_KEY_ID" -authenticationKeyIssuerID "$ASC_ISSUER_ID")

echo "Arşivleniyor: derleme $BUILD_NUMBER, sunucu $DOMAIN"
xcodebuild -project Yabidi.xcodeproj -scheme Yabidi -configuration Release \
  -destination 'generic/platform=iOS' -archivePath "$OUT/Yabidi.xcarchive" \
  -xcconfig "$OUT/server.xcconfig" "${AUTH[@]}" DEVELOPMENT_TEAM="$APPLE_TEAM_ID" \
  archive > "$OUT/archive.log" 2>&1 || { grep -E "error:|ERROR" "$OUT/archive.log" | head -20; exit 1; }

echo "App Store Connect'e yükleniyor"
xcodebuild -exportArchive -archivePath "$OUT/Yabidi.xcarchive" -exportPath "$OUT/export" \
  -exportOptionsPlist "$OUT/ExportOptions.plist" "${AUTH[@]}" \
  > "$OUT/export.log" 2>&1 || { grep -iE "error|fail" "$OUT/export.log" | head -20; exit 1; }
rm -f "$OUT/server.xcconfig"
grep -E "Upload succeeded|EXPORT SUCCEEDED|Uploaded" "$OUT/export.log" | tail -3
echo "Yüklendi: derleme 1.0 ($BUILD_NUMBER). App Store Connect işledikten sonra TestFlight'ta görünür (5–15 dk)."
