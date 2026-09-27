#!/bin/zsh
# App Store ekran görüntüleri (iPhone 6,9" 1320 × 2868 ve 6,5" 1242 × 2688) ve istenirse web sitesi görselleri.
#
# Kullanım: ios/scripts/appstore-shots.sh <pazar> <dil> [--web] [--no-build] [--compose-only]
#   pazar: us | ca | tr (örnek veri seti, -ybDemoMarket)    dil: en-US | en-CA | fr-CA | tr (App Store dili)
#   ör. appstore-shots.sh us en-US --web · appstore-shots.sh tr tr --web · appstore-shots.sh ca en-CA
#   --web          web sitesi görsellerini de yazar (us → web/src/assets/screens/en, tr → .../tr; açık ve koyu tema)
#   --no-build     derlemeyi atlar (son derleme kullanılır)
#   --compose-only simülatöre dokunmaz; son ham çekimlerden yeniden kurar (ör. alt yazı değişince)
#
# Adımlar: kendi simülatörü "yabidi-shots" (iPhone 17 Pro Max; yoksa kurulur; cihaz dili en-US ve 12 saat, durum
# çubuğunda 9:41) → Debug derlemesi (kendi DerivedData'sı) → ios/scripts/snap.sh ile ham çekimler (örnek veri modu,
# asistan ekranları spec/demo-chat.<pazar>.json'dan) → ios/scripts/appstore-compose.py ile design/appstore/<dil>/.
# Alt yazılar, sıra ve görünüş: ios/scripts/appstore-captions.json. Ayrıntı: design/appstore/README.md.
#
# Ayarlar: YB_SIM (varsayılan yabidi-shots; kurucunun yabidi-live ve yabidi-e2e simülatörleri reddedilir),
# YB_WORK (derleme ve ham çekimler, varsayılan $TMPDIR/yabidi-appstore; git'e girmez), YB_APP (hazır Yabidi.app),
# YB_SNAP_WAIT (açılıştan sonra bekleme, sn, varsayılan 9), YB_UI_LANG (arayüz dilini elle ver).
set -euo pipefail

SELF=${0:A}
usage() { sed -n '4,9p' "$SELF" | sed 's/^# \{0,1\}//'; exit 2; }
(( $# >= 2 )) || usage
MARKET=$1; LOCALE=$2; shift 2
WEB=0; BUILD=1; CAPTURE=1
for flag in "$@"; do
  case $flag in
    --web) WEB=1 ;;
    --no-build) BUILD=0 ;;
    --compose-only) BUILD=0; CAPTURE=0 ;;
    *) usage ;;
  esac
done
case $MARKET in us|ca|tr) ;; *) echo "bilinmeyen pazar: $MARKET (us, ca, tr)"; exit 2 ;; esac
case $LOCALE in
  en-US) APP_LANG=en; APP_LOCALE=en_US ;;
  en-CA) APP_LANG=en-CA; APP_LOCALE=en_CA ;;
  fr-CA) APP_LANG=fr-CA; APP_LOCALE=fr_CA ;;
  tr) APP_LANG=tr; APP_LOCALE=tr_TR ;;
  *) echo "bilinmeyen dil: $LOCALE (en-US, en-CA, fr-CA, tr)"; exit 2 ;;
esac
WEB_SET=""
if (( WEB )); then
  case "$MARKET/$LOCALE" in
    us/en-US) WEB_SET=en ;;
    tr/tr) WEB_SET=tr ;;
    *) echo "--web yalnızca 'us en-US' (İngilizce sayfa) ve 'tr tr' (Türkçe sayfa) için"; exit 2 ;;
  esac
fi

ROOT=${0:A:h:h:h}
SCRIPTS=$ROOT/ios/scripts
SIM=${YB_SIM:-yabidi-shots}
[[ $SIM == yabidi-live || $SIM == yabidi-e2e ]] && { echo "$SIM kurucunun simülatörü; kullanılmaz"; exit 1; }
WORK=${YB_WORK:-${TMPDIR:-/tmp}/yabidi-appstore}
RAW=$WORK/raw/$LOCALE
APP=${YB_APP:-$WORK/DerivedData/Build/Products/Debug-iphonesimulator/Yabidi.app}
CAPTIONS=$SCRIPTS/appstore-captions.json
mkdir -p "$WORK"

# Mağaza ekranları (koyu ya da açık tema, captions dosyasından) ve web ekranları (iki tema).
STORE_THEME=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["theme"])' "$CAPTIONS")
STORE_SCREENS=$(python3 -c 'import json,sys; print(" ".join(s["capture"] for s in json.load(open(sys.argv[1]))["shots"]))' "$CAPTIONS")
WEB_SCREENS="home transactions plans-budget plans-goals plans-debts report assistant-chat-dining"

if (( CAPTURE )); then
  # Simülatör: yoksa en yeni iOS ile kurulur.
  udid() {
    xcrun simctl list devices -j | SIM=$SIM python3 -c "
import json,os,sys
for rt, devs in json.load(sys.stdin)['devices'].items():
    for d in devs:
        if d['name'] == os.environ['SIM'] and d.get('isAvailable', True): print(d['udid']); break"
  }
  UDID=$(udid | head -1)
  if [[ -z "$UDID" ]]; then
    RUNTIME=$(xcrun simctl list runtimes -j | python3 -c "
import json,sys
rts=[r for r in json.load(sys.stdin)['runtimes'] if r.get('platform')=='iOS' and r.get('isAvailable')]
rts.sort(key=lambda r: [int(p) for p in r['version'].split('.')])
print(rts[-1]['identifier'] if rts else '')")
    [[ -z "$RUNTIME" ]] && { echo "iOS simülatör çalışma ortamı yok"; exit 1; }
    UDID=$(xcrun simctl create "$SIM" com.apple.CoreSimulator.SimDeviceType.iPhone-17-Pro-Max "$RUNTIME")
    echo "simülatör kuruldu: $SIM ($UDID)"
  fi
  xcrun simctl boot "$UDID" 2>/dev/null || true
  xcrun simctl bootstatus "$UDID" -b >/dev/null

  # Cihaz dili en-US ve 12 saat: durum çubuğu "9:41" (Türkiye bölgesinde "09:41" olur). Uygulamanın dili ve bölgesi
  # her açılışta argümanla verilir (snap.sh: YB_LANG, YB_LOCALE).
  pref() { xcrun simctl spawn "$UDID" defaults read "Apple Global Domain" "$1" 2>/dev/null || true; }
  if [[ $(pref AppleLocale) != en_US || $(pref AppleICUForce24HourTime) == 1 ]]; then
    xcrun simctl spawn "$UDID" defaults write "Apple Global Domain" AppleLanguages -array en-US
    xcrun simctl spawn "$UDID" defaults write "Apple Global Domain" AppleLocale en_US
    xcrun simctl spawn "$UDID" defaults write "Apple Global Domain" AppleICUForce24HourTime -bool false
    xcrun simctl shutdown "$UDID"
    xcrun simctl boot "$UDID"
    xcrun simctl bootstatus "$UDID" -b >/dev/null
  fi

  if (( BUILD )) && [[ -z "${YB_APP:-}" ]]; then
    echo "derleniyor (Debug, $WORK/DerivedData)…"
    xcodebuild -project "$ROOT/ios/Yabidi.xcodeproj" -scheme Yabidi -configuration Debug \
      -destination "platform=iOS Simulator,id=$UDID" -derivedDataPath "$WORK/DerivedData" build \
      > "$WORK/build.log" 2>&1 || { tail -30 "$WORK/build.log"; echo "derleme başarısız: $WORK/build.log"; exit 1; }
  fi
  [[ -d "$APP" ]] || { echo "Yabidi.app yok: $APP (--no-build olmadan çalıştır ya da YB_APP ver)"; exit 1; }

  # Ham çekimler: önce mağaza teması (mağaza + web ekranları), --web ile öbür tema da (yalnızca web ekranları).
  rm -rf "$RAW"
  typeset -U shots
  shots=(${=STORE_SCREENS})
  (( WEB )) && shots+=(${=WEB_SCREENS})
  export YB_SIM=$SIM YB_DEMO_MARKET=$MARKET YB_LANG=$APP_LANG YB_LOCALE=$APP_LOCALE
  export YB_SNAP_WAIT=${YB_SNAP_WAIT:-9} YB_SNAP_STABLE=1 YB_BATTERY=discharging
  export YB_DEMO_CHAT=$ROOT/spec/demo-chat.$MARKET.json
  YB_SCREENS="${shots[*]}" "$SCRIPTS/snap.sh" "$APP" "$RAW" "$STORE_THEME"
  if (( WEB )); then
    OTHER_THEME=$([[ $STORE_THEME == dark ]] && echo light || echo dark)
    YB_SCREENS="$WEB_SCREENS" "$SCRIPTS/snap.sh" "$APP" "$RAW" "$OTHER_THEME"
  fi
fi
[[ -d "$RAW" ]] || { echo "ham çekim yok: $RAW"; exit 1; }

# Görüntüdeki arayüzün dili: uygulama paketinde o dilin çevirisi varsa o dil; çeviri hiç yoksa (eski, yalnızca
# Türkçe arayüz) tr; varsa ama bu dil yoksa uygulamanın kaynak dili İngilizce. Mağaza dilinden farklıysa taslaktır.
UI_LANG=${YB_UI_LANG:-}
if [[ -z "$UI_LANG" ]]; then
  base=${LOCALE%%-*}
  lprojs=("$APP"/*.lproj(N))
  if [[ -d "$APP/$LOCALE.lproj" || -d "$APP/$base.lproj" ]]; then UI_LANG=$base
  elif (( ${#lprojs} )); then UI_LANG=en
  else UI_LANG=tr
  fi
fi

COMMIT=$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || true)
echo "mağaza görüntüleri: design/appstore/$LOCALE (arayüz: $UI_LANG)"
python3 "$SCRIPTS/appstore-compose.py" store --locale "$LOCALE" --market "$MARKET" --raw "$RAW" \
  --out "$ROOT/design/appstore/$LOCALE" --ui-lang "$UI_LANG" --commit "$COMMIT"
if [[ -n "$WEB_SET" ]]; then
  echo "web görselleri: web/src/assets/screens/$WEB_SET"
  python3 "$SCRIPTS/appstore-compose.py" web --raw "$RAW" --out "$ROOT/web/src/assets/screens/$WEB_SET"
fi
echo "bitti. Ham çekimler: $RAW"
