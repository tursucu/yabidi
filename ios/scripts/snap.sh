#!/bin/zsh
# Ekran görüntüsü seti çeker (tekleştirmenin görünümü bozmadığını kanıtlamak için).
# Kullanım: ios/scripts/snap.sh <Yabidi.app yolu> <çıktı klasörü> [light dark]
# Ayrı "yabidi-snap" simülatörünü kullanır; saat 9:41'e, uygulama saati -ybClockTime ile sabitlenir.
# Başka bir simülatör için adını YB_SIM ile ver (ör. web sitesi görselleri: YB_SIM=yabidi-web).
# Örnek veri seti cihazın dilinden ve bölgesinden seçilir (DemoMarket; yabidi-snap'te bölge TR → Türkiye seti).
# Başka bir set için YB_DEMO_MARKET=us|ca|tr ver (uygulamaya -ybDemoMarket geçer). Kimlikler (0A…05 kart,
# 0A…01 banka, 0B…01 bugünün market alışverişi, 0C…01 acil durum fonu) üç sette de aynı görevdedir.
# Uygulamanın dili ve bölgesi YB_LANG ve YB_LOCALE ile verilir (ör. YB_LANG=en YB_LOCALE=en_US YB_DEMO_MARKET=us,
# YB_LANG=fr-CA YB_LOCALE=fr_CA YB_DEMO_MARKET=ca); verilmezse simülatörün ayarı kullanılır.
# Makine yüklüyken ekran açılış animasyonunda yakalanabilir; bekleme süresini YB_SNAP_WAIT ile uzat (saniye, varsayılan
# 3.5; eski adı YB_WAIT). YB_ONLY="home settings" yalnızca o ekranları yeniden çeker.
set -euo pipefail
APP=$1; OUT=$2; shift 2
if (( $# )); then THEMES=("$@"); else THEMES=(light dark); fi
SIM=${YB_SIM:-yabidi-snap}
DEMO_MARKET=${YB_DEMO_MARKET:-}
WAIT=${YB_SNAP_WAIT:-${YB_WAIT:-3.5}}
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
sleep $WAIT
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
    [[ -n "$DEMO_MARKET" ]] && args+=(-ybDemoMarket "$DEMO_MARKET")
    [[ -n "${YB_LANG:-}" ]] && args+=(-AppleLanguages "($YB_LANG)")
    [[ -n "${YB_LOCALE:-}" ]] && args+=(-AppleLocale "$YB_LOCALE")
    [[ -n "$url" ]] && args+=(-ybOpen "$url")
    xcrun simctl launch "$UDID" com.yabidi.app $args >/dev/null
    sleep $WAIT
    xcrun simctl io "$UDID" screenshot "$OUT/$name-$theme.png" >/dev/null 2>&1 || { sleep 1; xcrun simctl io "$UDID" screenshot "$OUT/$name-$theme.png" >/dev/null; }
    echo "$name-$theme"
  done
done
xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
