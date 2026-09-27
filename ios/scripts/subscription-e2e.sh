#!/bin/zsh
# Abonelik uçtan uca: yerel StoreKit testi (ios/YabidiTests/Yabidi.storekit, Xcode imzalı gerçek işlemler) ve gerçek API.
#
#   YB_E2E_API=http://127.0.0.1:8082 YB_E2E_TOKEN=<DEV_TOKEN> ios/scripts/subscription-e2e.sh <çıktı klasörü>
#
# API APP_ENV=dev çalışmalı (APPSTORE_ENVIRONMENTS'ta Xcode) ve DEV_TOKEN açık olmalı; kendi veritabanını kullan:
# geliştirici kullanıcısının verisi silinir (deleteMyAccount). Token yazdırılmaz.
# Simülatör YB_SIM (varsayılan yabidi-subs); kurucunun simülatörlerini (yabidi-live, yabidi-e2e) kullanma.
#
# Adımlar:
#   1. Derleme: uygulama YB_E2E_API'ye bağlanır (YB_API_BASE_URL).
#   2. SubscriptionLiveTests: yıllık deneme, iptal, iade, aylık, süre bitimi, geri yükleme; her adımda sunucunun planı.
#   3. Geliştirici kullanıcısı sıfırlanır ve kurulumu bitmiş sayılır.
#   4. SubscriptionScreenshotTests: Ayarlar'daki abonelik satırı, ödeme ekranı (yıllık ve aylık seçili; açık ve koyu),
#      yıllık deneme satın alma. Görüntüleri bu betik alır (<ad>.ready → <ad>.png).
# Yalnızca bazı adımlar: YB_E2E_STEPS=live ya da YB_E2E_STEPS=shots (varsayılan ikisi). Kota adımı sunucunun
# FREE_AI_MESSAGES_PER_MONTH sınırı kadar sohbet mesajı gönderir (hızlı olsun diye 1; görüntüler için 10).
set -euo pipefail
STEPS=${YB_E2E_STEPS:-live,shots}
: ${YB_E2E_API:?YB_E2E_API gerekli, ör. http://127.0.0.1:8082}
: ${YB_E2E_TOKEN:?YB_E2E_TOKEN gerekli: API DEV_TOKEN değeri}
OUT=${1:?çıktı klasörü gerekli}
SIM=${YB_SIM:-yabidi-subs}
IOS=${0:a:h:h}
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
DD=${YB_DERIVED_DATA:-$OUT/DerivedData}

UDID=$(xcrun simctl list devices -j | SIM=$SIM python3 -c "
import json,os,sys
for rt, devs in json.load(sys.stdin)['devices'].items():
    for d in devs:
        if d['name'] == os.environ['SIM']: print(d['udid'])")
[[ -z "$UDID" ]] && { echo "$SIM simülatörü yok: xcrun simctl create $SIM 'iPhone 17 Pro'"; exit 1; }
xcrun simctl boot "$UDID" 2>/dev/null || true
xcrun simctl bootstatus "$UDID" -b >/dev/null
xcrun simctl status_bar "$UDID" override --time 9:41 --dataNetwork wifi --wifiMode active --wifiBars 3 \
  --cellularMode notSupported --batteryState charged --batteryLevel 100

gql() { # GraphQL isteği (dev token ile)
  curl -sf -X POST "$YB_E2E_API/graphql" -H "Authorization: Bearer $YB_E2E_TOKEN" -H 'Content-Type: application/json' -d "$1"
}
echo "== sunucu: $(curl -sf "$YB_E2E_API/healthz")"

echo "== 1. derleme"
xcodebuild -project "$IOS/Yabidi.xcodeproj" -scheme Yabidi -destination "platform=iOS Simulator,id=$UDID" \
  -derivedDataPath "$DD" YB_API_BASE_URL="$YB_E2E_API" build-for-testing -quiet

run_tests() { # $1 test takımı, sonrakiler ek ortam; TEST_RUNNER_ değişkenleri test sürecine geçer
  local suite=$1 status=0
  shift
  env TEST_RUNNER_YB_E2E_API="$YB_E2E_API" TEST_RUNNER_YB_E2E_TOKEN="$YB_E2E_TOKEN" "$@" \
    xcodebuild -project "$IOS/Yabidi.xcodeproj" -scheme Yabidi -destination "platform=iOS Simulator,id=$UDID" \
    -derivedDataPath "$DD" test-without-building -only-testing:"$suite" > "$OUT/$suite:t.log" 2>&1 || status=$?
  grep -E "E2E |✔|✘|passed|failed|error:" "$OUT/$suite:t.log" || true
  return $status
}

if [[ $STEPS == *live* ]]; then
  echo "== 2. sunucu planı ve sohbet kotası StoreKit'i izler"
  run_tests YabidiTests/SubscriptionLiveTests TEST_RUNNER_YB_E2E_RESET=1
fi
[[ $STEPS == *shots* ]] || exit 0

echo "== 3. geliştirici kullanıcısı: sıfırla, kurulumu bitmiş say"
gql '{"query":"mutation { deleteMyAccount }"}' >/dev/null
gql '{"query":"mutation { syncFinance(changes: {profile: {onboarded: true}}) { upserted } }"}' >/dev/null

echo "== 4. ekran görüntüleri"
rm -f "$OUT"/*.ready(N) "$OUT"/*.done(N)
(
  while true; do
    for f in "$OUT"/*.ready(N); do
      name=${f:t:r}
      xcrun simctl io "$UDID" screenshot "$OUT/$name.png" >/dev/null 2>&1
      mv "$f" "$OUT/$name.done"
      echo "   $name.png"
    done
    sleep 0.3
  done
) &
WATCHER=$!
trap 'kill $WATCHER 2>/dev/null || true' EXIT
run_tests YabidiTests/SubscriptionScreenshotTests TEST_RUNNER_YB_SHOT_DIR="$OUT"
rm -f "$OUT"/*.done(N)
echo "== görüntüler: $OUT"
