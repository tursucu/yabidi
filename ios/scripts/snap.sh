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
# YB_SNAP_STABLE=1: beklemeden sonra ekran art arda iki çekimde aynı olana kadar yeniden çeker (en çok 5 sn daha).
# Mağaza görüntüleri için (ios/scripts/appstore-shots.sh):
# - YB_SCREENS="home plans-budget": yalnızca bu ekranlar, bu sırayla. EXTRA_SCREENS'teki örnek sohbetli asistan
#   ekranları yalnızca burada adı verilince çekilir; sohbet YB_DEMO_CHAT dosyasından gelir (varsayılan
#   spec/demo-chat.<YB_DEMO_MARKET>.json; uygulamaya -ybDemoChat, ios/Yabidi/App/DemoChat.swift).
# - YB_BATTERY=discharging: şimşeksiz dolu pil (varsayılan charged).
set -euo pipefail
APP=$1; OUT=$2; shift 2
if (( $# )); then THEMES=("$@"); else THEMES=(light dark); fi
SIM=${YB_SIM:-yabidi-snap}
DEMO_MARKET=${YB_DEMO_MARKET:-}
WAIT=${YB_SNAP_WAIT:-${YB_WAIT:-3.5}}
ROOT=${0:A:h:h:h}
UDID=$(xcrun simctl list devices -j | SIM=$SIM python3 -c "
import json,os,sys
for rt, devs in json.load(sys.stdin)['devices'].items():
    for d in devs:
        if d['name'] == os.environ['SIM']: print(d['udid'])")
[[ -z "$UDID" ]] && { echo "$SIM simülatörü yok"; exit 1; }
xcrun simctl boot "$UDID" 2>/dev/null || true
xcrun simctl bootstatus "$UDID" -b >/dev/null
xcrun simctl status_bar "$UDID" override --time 9:41 --dataNetwork wifi --wifiMode active --wifiBars 3 \
  --cellularMode notSupported --batteryState ${YB_BATTERY:-charged} --batteryLevel 100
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
# Yalnızca YB_SCREENS ile: "ad|bağlantı|ek argümanlar". Örnek sohbetin 1. turu hareket ekler, 2. turu yeme-içme
# harcamasını cevaplar, 3. turu borç planını simüle eder. Bu pazarlama ekranlarında yazma alanı gerçek veridekiyle aynı
# görünür: "+" (ek menüsü) -ybShowAttachButton YES ile (yalnızca düğme; örnek veride belge okuma açılmaz), boş alanın
# sağında sesli sohbet. *-free ekranları ücretsiz planın kilitlerini gösterir (-ybDemoPlan free: hedef sınırı dolu,
# birden çok borcun planı Premium'da; varsayılan örnek görünüm her şeyi açık gösterir).
EXTRA_SCREENS=(
  "assistant-chat-add|yabidi://assistant|-ybDemoChatPlay 1 -ybShowAttachButton YES"
  "assistant-chat-dining|yabidi://assistant|-ybDemoChatPlay 2 -ybShowAttachButton YES"
  "assistant-chat-debt|yabidi://assistant|-ybDemoChatPlay 3 -ybShowAttachButton YES"
  "plans-debts-free|yabidi://debts|-ybDemoPlan free"
  "plans-goals-free|yabidi://goals|-ybDemoPlan free"
  "debt-detail-free|yabidi://debt/$GARANTI|-ybDemoPlan free"
  "sheet-paywall-goals|yabidi://goal/new|-ybDemoPlan free"
  "sheet-paywall-debtplan|yabidi://paywall/debtPlan|-ybDemoPlan free"
)
if [[ -n "${YB_SCREENS:-}" ]]; then
  picked=()
  for want in ${=YB_SCREENS}; do
    found=""
    for entry in $SCREENS $EXTRA_SCREENS; do
      [[ ${entry%%|*} == "$want" ]] && { found=$entry; break; }
    done
    [[ -z "$found" ]] && { echo "bilinmeyen ekran: $want"; exit 1; }
    picked+=("$found")
  done
  SCREENS=("${picked[@]}")
fi
DEMO_CHAT=${YB_DEMO_CHAT:-$ROOT/spec/demo-chat.${DEMO_MARKET:-tr}.json}

# Ekranı çeker; YB_SNAP_STABLE ile ekran durulana kadar (art arda iki çekim bayt bayt aynı) yeniden çeker.
snap() {
  xcrun simctl io "$UDID" screenshot "$1" >/dev/null 2>&1 || { sleep 1; xcrun simctl io "$UDID" screenshot "$1" >/dev/null; }
  [[ -n "${YB_SNAP_STABLE:-}" ]] || return 0
  for _ in 1 2 3 4 5; do
    sleep 1
    xcrun simctl io "$UDID" screenshot "$1.next.png" >/dev/null 2>&1 || continue
    if cmp -s "$1.next.png" "$1"; then break; fi
    mv "$1.next.png" "$1"
  done
  rm -f "$1.next.png"
}

for theme in $THEMES; do
  for entry in $SCREENS; do
    name=${entry%%|*}; rest=${entry#*|}; url=${rest%%|*}; extra=""
    [[ $rest == *"|"* ]] && extra=${rest#*|}
    # YB_ONLY="home settings" yalnızca verilen ekranları çeker.
    [[ -n "${YB_ONLY:-}" && " $YB_ONLY " != *" $name "* ]] && continue
    xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
    args=(-ybDemoData YES -yb.session active -yb.faceID NO -yb.appearance $theme -ybClockTime 09:41)
    [[ -n "$DEMO_MARKET" ]] && args+=(-ybDemoMarket "$DEMO_MARKET")
    [[ -n "${YB_LANG:-}" ]] && args+=(-AppleLanguages "($YB_LANG)")
    [[ -n "${YB_LOCALE:-}" ]] && args+=(-AppleLocale "$YB_LOCALE")
    [[ -n "$url" ]] && args+=(-ybOpen "$url")
    if [[ -n "$extra" ]]; then
      args+=(${=extra})
      [[ $extra == *-ybDemoChatPlay* ]] && args+=(-ybDemoChat "$DEMO_CHAT")
    fi
    xcrun simctl launch "$UDID" com.yabidi.app $args >/dev/null
    sleep $WAIT
    snap "$OUT/$name-$theme.png"
    echo "$name-$theme"
  done
done
xcrun simctl terminate "$UDID" com.yabidi.app 2>/dev/null || true
