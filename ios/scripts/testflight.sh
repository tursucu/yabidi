#!/bin/zsh
# Uygulamayı arşivleyip TestFlight'a yükler (App Store Connect API anahtarıyla; Apple şifresi gerekmez).
# Kullanım: ios/scripts/testflight.sh [sunucu ayar dosyası]
#   Sunucu ayar dosyası DOMAIN ve CLIENT_KEY taşır; varsayılan ~/yabidi-secrets/test/compose.env (test.yabidi.com).
# Gerekenler (~/yabidi-secrets/apple/):
#   apple.env      ASC_KEY_ID, ASC_ISSUER_ID, ASC_KEY_FILE, APPLE_TEAM_ID
#   signing/       yabidi'nin kendi dağıtım sertifikası: keychain-password (yabidi-signing anahtarlığı) ve
#                  profiles.txt ("<bundle id> <profil uuid> <ad>"; profiller API ile açıldı, 26 Eylül 2027'ye kadar geçerli)
# İmza elle seçilir: aynı adlı başka bir dağıtım sertifikası (başka projenin anahtarlığında) kullanılmaz, şifre sorulmaz.
# yabidi-signing anahtarlığı yalnızca dışa aktarma sırasında anahtarlık listesine eklenir, sonra liste eski haline döner.
# Derleme numarası ana daldaki commit sayısıdır; aynı commit'ten ikinci yükleme için BUILD_NUMBER=<daha büyük> verilir.
# Sırlar komut satırına ve günlüğe yazılmaz: sunucu adresi ve anahtar geçici bir xcconfig dosyasıyla verilir.
set -euo pipefail
cd "${0:A:h}/.."

SERVER_ENV=${1:-$HOME/yabidi-secrets/test/compose.env}
source "$HOME/yabidi-secrets/apple/apple.env"
SIGN=$HOME/yabidi-secrets/apple/signing
KC=$HOME/Library/Keychains/yabidi-signing.keychain-db
DOMAIN=$(sed -n 's/^DOMAIN=//p' "$SERVER_ENV")
CLIENT_KEY=$(sed -n 's/^CLIENT_KEY=//p' "$SERVER_ENV")
[[ -n "$DOMAIN" && -n "$CLIENT_KEY" ]] || { echo "$SERVER_ENV içinde DOMAIN ve CLIENT_KEY olmalı"; exit 1; }
APP_PROFILE=$(awk '$1 == "com.yabidi.app" { print $2 }' "$SIGN/profiles.txt")
WIDGET_PROFILE=$(awk '$1 == "com.yabidi.app.widgets" { print $2 }' "$SIGN/profiles.txt")
security unlock-keychain -p "$(cat "$SIGN/keychain-password")" "$KC"
IDENTITY=$(security find-identity -v -p codesigning "$KC" | awk '/Apple Distribution/ { print $2; exit }')
[[ -n "$APP_PROFILE" && -n "$WIDGET_PROFILE" && -n "$IDENTITY" ]] || { echo "İmza sertifikası ya da profil eksik ($SIGN)"; exit 1; }

BUILD_NUMBER=${BUILD_NUMBER:-$(git rev-list --count HEAD)}
OUT=build/testflight
rm -rf "$OUT" && mkdir -p "$OUT"
umask 077
ORIG_KEYCHAINS=("${(@f)$(security list-keychains -d user | sed -E 's/^[[:space:]]*"(.*)"$/\1/')}")
cleanup() {
  security list-keychains -d user -s "${ORIG_KEYCHAINS[@]}"
  rm -f "$OUT/server.xcconfig"
}
trap cleanup EXIT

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
	<key>signingStyle</key><string>manual</string>
	<key>signingCertificate</key><string>$IDENTITY</string>
	<key>provisioningProfiles</key>
	<dict>
		<key>com.yabidi.app</key><string>$APP_PROFILE</string>
		<key>com.yabidi.app.widgets</key><string>$WIDGET_PROFILE</string>
	</dict>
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
security list-keychains -d user -s "$KC" "${ORIG_KEYCHAINS[@]}"
xcodebuild -exportArchive -archivePath "$OUT/Yabidi.xcarchive" -exportPath "$OUT/export" \
  -exportOptionsPlist "$OUT/ExportOptions.plist" "${AUTH[@]}" \
  > "$OUT/export.log" 2>&1 || { grep -iE "error|fail" "$OUT/export.log" | head -20; exit 1; }
grep -E "Upload succeeded|EXPORT SUCCEEDED|Uploaded" "$OUT/export.log" | tail -3
echo "Yüklendi: derleme 1.0 ($BUILD_NUMBER). App Store Connect işledikten sonra TestFlight'ta görünür (5–15 dk)."
