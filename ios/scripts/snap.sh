#!/bin/zsh
# Ekran görüntüsü seti çeker (tekleştirmenin görünümü bozmadığını kanıtlamak için).
# Kullanım: ios/scripts/snap.sh <Yabidi.app yolu> <çıktı klasörü> [light dark]
# Ayrı "yabidi-snap" simülatörünü kullanır; saat 9:41'e, uygulama saati -ybClockTime ile sabitlenir.
# Başka bir simülatör için adını YB_SIM ile ver (ör. web sitesi görselleri: YB_SIM=yabidi-web).
# Dil ve bölge YB_LANG ve YB_LOCALE ile verilir (ör. YB_LANG=en YB_LOCALE=en_US, YB_LANG=fr-CA YB_LOCALE=fr_CA);
# verilmezse simülatörün ayarı kullanılır. Makine yüklüyken ekranın çizilmesi için bekleme YB_WAIT ile uzatılır (saniye,
# varsayılan 3.5). YB_ONLY="home settings" yalnızca o ekranları yeniden çeker.
set -euo pipefail
APP=$1; OUT=$2; shift 2
if (( $# )); then THEMES=("$@"); else THEMES=(light dark); fi
SIM=${YB_SIM:-yabidi-snap}
UDID=$(xcrun simctl list devices -j | SIM=$SIM python3 -c "
import json,os,sys
for rt, devs in json.load(sys.stdin)['devices'].items():
    for d in devs:
        if d['name'] == os.environ['SIM']: print(d['udid'])")
[[ -z "$UDID" ]] && { echo "$SIM simülatörü yok"; exit 1; }
xcrun simctl boot "$UDID" 2>/dev/null || true
xcrun simctl bootstatus "$UDID" -b >/dev/null
xcrun simctl status_bar "$UDID" override --time 9:41 --dataNetwork wifi --wifiMode active --wifiBars 3 \
  --cellularMode notSupported --batteryState charged --batteryLevel 100
xcrun simctl install "$UDID" "$APP"
# Kurulumdan sonraki ilk açılış yavaştır; ilk ekran boş çekilmesin diye uygulama bir kez açılıp kapatılır.
xcrun simctl launch "$UDID" com.yabidi.app -ybDemoData YES -yb.session active -yb.faceID NO >/dev/null
sleep ${YB_WAIT:-3.5}
xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)   # simctl göreli yolu kendi klasörüne göre çözer

GARANTI=0A000000-0000-0000-0000-000000000005
MAAS=0A000000-0000-0000-0000-000000000001
MARKET=0B000000-0000-0000-0000-000000000001
ACILFON=0C000000-0000-0000-0000-000000000001
SCREENS=(
  "home|"
  "transactions|yabidi://transactions"
  "assistant|yabidi://assistant"
  "plans-budget|yabidi://budget"
  "plans-goals|yabidi://goals"
  "plans-debts|yabidi://debts"
  "accounts|yabidi://accounts"
  "report|yabidi://report"
  "notifications|yabidi://notifications"
  "settings|yabidi://settings"
  "profile|yabidi://profile"
  "search|yabidi://search"
  "recurring|yabidi://recurring"
  "account-detail|yabidi://account/$MAAS"
  "account-new|yabidi://account/new"
  "debt-detail|yabidi://debt/$GARANTI"
  "tx-detail|yabidi://tx/$MARKET"
  "sheet-add|yabidi://add"
  "sheet-filter|yabidi://filter"
  "sheet-paywall|yabidi://paywall"
  "sheet-goal-new|yabidi://goal/new"
  "sheet-add-money|yabidi://goal/$ACILFON/add"
  "sheet-payment|yabidi://debt/$GARANTI/pay"
  "sheet-split|yabidi://tx/$MARKET/split"
)
for theme in $THEMES; do
  for entry in $SCREENS; do
    name=${entry%%|*}; url=${entry#*|}
    # YB_ONLY="home settings" yalnızca verilen ekranları çeker.
    [[ -n "${YB_ONLY:-}" && " $YB_ONLY " != *" $name "* ]] && continue
    xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
    args=(-ybDemoData YES -yb.session active -yb.faceID NO -yb.appearance $theme -ybClockTime 09:41)
    [[ -n "${YB_LANG:-}" ]] && args+=(-AppleLanguages "($YB_LANG)")
    [[ -n "${YB_LOCALE:-}" ]] && args+=(-AppleLocale "$YB_LOCALE")
    [[ -n "$url" ]] && args+=(-ybOpen "$url")
    xcrun simctl launch "$UDID" com.yabidi.app $args >/dev/null
    sleep ${YB_WAIT:-3.5}
    xcrun simctl io "$UDID" screenshot "$OUT/$name-$theme.png" >/dev/null 2>&1 || { sleep 1; xcrun simctl io "$UDID" screenshot "$OUT/$name-$theme.png" >/dev/null; }
    echo "$name-$theme"
  done
done
xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
