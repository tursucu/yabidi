# App Store ekran görüntüleri

İlk yayın (ABD, Kanada, Türkiye) için iPhone ekran görüntüleri. Konumlandırma "AI-powered personal finance manager":
önce asistan, sonra Özet, bütçe, borç planı ve hedefler (docs/decisions/launch-v1.md, docs/launch/app-review.md §6).

| Klasör | Mağaza dili | Örnek veri | Arayüz |
| --- | --- | --- | --- |
| `en-US/` | English (U.S.) | ABD seti | İngilizce |
| `en-CA/` | English (Canada) | Kanada seti | İngilizce, Kanada biçimleri (CAD) |
| `tr/` | Türkçe | Türkiye seti | Türkçe |

fr-CA için alt yazı yazılmadı; gerekirse `ios/scripts/appstore-captions.json`'a eklenip
`ios/scripts/appstore-shots.sh ca fr-CA` çalıştırılır.

## İki tema

App Store görüntüleri izleyenin açık/koyu görünümüne göre değişmez; tek set yayımlanır.

- **Açık (varsayılan teslim):** `<dil>/NN-ad.png`. Uygulama açık temada; zemin `primary` (#2B5CF0), alt yazı
  `on-primary` (beyaz).
- **Koyu (Product Page Optimization denemesi için):** `<dil>/dark/NN-ad.png`. Uygulama koyu temada; zemin koyu temanın
  `primary-soft`'u (#1E2A4A, marka mavisinin koyusu), alt yazı `text-primary` (#EDEFF2).

Renkler `design/system/tokens.json`'dan; iki temanın görünüşü `appstore-captions.json` › `themes`'te.

## Boyutlar

- `NN-ad.png`: 6,9" iPhone (App Store Connect'in istediği boy), 1320 × 2868, alfasız PNG.
- `iphone-6.5/NN-ad.png`: 6,5" iPhone, 1242 × 2688. İsteğe bağlı: 6,9" yüklenince App Store Connect küçük boyları ondan
  üretir.

Yükleme: App Store Connect › sürüm › iPhone 6.9" Display, dosya adındaki sırayla (01 önce), açık set. Koyu set Product
Page Optimization'da deneme sayfası olarak yüklenir.

Her klasördeki `manifest.json` görüntülerin hangi commit'ten, hangi tema ve arayüz diliyle üretildiğini yazar. Arayüz
dili mağaza dilinden farklıysa (`"draft": true`) görüntülerin üstünde "DRAFT … do not upload" etiketi durur; bunlar
yüklenmez.

## Sıra ve alt yazılar

Alt yazılar `ios/scripts/appstore-captions.json`'da (elle düzenlenir; en çok iki satır, cümle düzeni; iki tema aynı
alt yazıları kullanır).

| Dosya | Ekran | en-US / en-CA | tr |
| --- | --- | --- | --- |
| `01-assistant-add` | Asistan bir mesajdan hareket hazırlar, onay bekler | Just tell yabidi what you spent | Harcamanı yaz ya da söyle |
| `02-summary` | Özet | See where your money goes | Paranın nereye gittiğini gör |
| `03-budget` | Planlar › Bütçe | A budget that keeps you on track | Bütçeni yolunda tut |
| `04-debt-plan` | Planlar › Borçlar (kalan borç eğrisi, borçsuz tahmini, çığ/kartopu, kapanış planı) | Your debt-free date, step by step | Borçsuz olacağın güne adım adım |
| `05-goals` | Planlar › Hedefler | Save for what matters | Hedeflerin için biriktir |
| `06-assistant-ask` | Asistan "Bu ay yeme-içmeye ne kadar harcadım?" sorusunu kendi rakamlarıyla cevaplar | Talk to your money | Paranla konuş |

Doğruluk kuralları: yalnızca derlemede olan özellikler (banka bağlantısı v1'de yok); tavsiye dili yok; görüntüde
uygulama fiyatı yok (kural 2.3.7); yalnızca örnek veri. Asistana belge ekleme (fotoğraf, PDF) v1 kararı
(docs/decisions/launch-v1.md › Güncelleme) ama bugünkü derlemede kapalı (`Capabilities.documentReading`); açılınca
asistan ekranları yeniden çekilir, alt yazılar ancak o zaman fişten söz edebilir. Asistan ekranlarında
"You're talking to AI", "tavsiye vermem" notu, onay kartı ve "Report" gerçek uygulamadaki gibi görünür.

## Yeniden üretme

```bash
ios/scripts/appstore-shots.sh us en-US --theme both --web   # ABD verisi; web sitesinin İngilizce görselleri de
ios/scripts/appstore-shots.sh tr tr --theme both --web      # Türkiye verisi; web sitesinin Türkçe görselleri de
ios/scripts/appstore-shots.sh ca en-CA --theme both         # Kanada verisi
ios/scripts/appstore-shots.sh us en-US --theme both --compose-only    # yalnızca alt yazı ya da görünüş değişince
ios/scripts/appstore-shots.sh tr tr --theme both --web --only plans-debts   # yalnızca değişen ekranı yeniden çek
```

`--theme` verilmezse yalnızca açık set üretilir. Bir dilin iki teması ~4 dakika sürer (yüklü makinede her ekran için
9 sn bekleme). Ham çekimler `$TMPDIR/yabidi-appstore/raw/` altına gider, git'e girmez (`YB_WORK` ile değişir).
`--only` diğer ham çekimleri olduğu gibi kullanır: değişmeyen görüntüler bayt bayt aynı kalır.

## Nasıl çalışır

1. **Simülatör:** kendi `yabidi-shots` simülatörü (iPhone 17 Pro Max, 1320 × 2868; yoksa betik kurar). Cihaz dili
   en-US ve 12 saat: durum çubuğunda 9:41, şimşeksiz dolu pil. Kurucunun `yabidi-live` ve `yabidi-e2e`
   simülatörlerine dokunulmaz.
2. **Derleme:** Debug, kendi DerivedData'sında.
3. **Çekim:** `ios/scripts/snap.sh` örnek veri modunda (`-ybDemoData YES -ybDemoMarket <pazar>`, uygulama saati 09:41)
   uygulamanın dilini ve bölgesini argümanla verir (`-AppleLanguages`, `-AppleLocale`), ekran durulana kadar bekler.
   Klavye ve hata ayıklama arayüzü yok.
4. **Asistan ekranları:** `spec/demo-chat.<pazar>.json` sohbetinin 1. (hareket ekleme) ve 2. (yeme-içme sorusu) turu.
   Uygulama DEBUG'da `-ybDemoChat <dosya> -ybDemoChatPlay <tur>` ile sohbeti gerçek sohbet motorundan oynatır
   (`ios/Yabidi/App/DemoChat.swift`); balonlar, akan metin, onay kartı ve "Report" Claude'la konuşan kullanıcının
   gördüğüyle aynıdır, sunucuya gidilmez. Rakamlar setin sunucu görünümüyle aynıdır (`DemoChatTests`). 3. tur (borç
   planı simülasyonu) da çekilebilir: `appstore-captions.json`'da bir ekranın `capture` değerini
   `assistant-chat-debt` yap.
5. **Kurulum:** `ios/scripts/appstore-compose.py` (Pillow). Temanın zemini ve alt yazı rengi, SF Pro Rounded Bold
   (uygulamanın büyük başlıklarıyla aynı aile). Cihaz çerçevesi web sitesindekiyle aynı oranlarda
   (`web/src/components/PhoneScreen.astro`), altında yumuşak gölge.

## Kurucunun onayı bekleyenler

- **Alt yazılar** (yukarıdaki tablo).
- **Zemin renkleri:** açıkta `primary` mavisi, koyuda `primary-soft` lacivert (`appstore-captions.json` › `themes`).
- **Yazı tipi:** alt yazılar macOS'taki SF Pro Rounded ile çiziliyor. Apple'ın font lisansı SF Pro'yu Apple
  platformlarındaki arayüz maketleri için veriyor; mağaza görsellerinde yaygın ama istenirse açık lisanslı bir fontla
  (ör. Inter) değiştirilir (`caption.fonts`).
- **Örnek verideki marka adları:** Starbucks, Amex Gold, Quicksilver, Whole Foods, Chase, Ally (ABD); Tim Hortons,
  Dividend Visa (Kanada); Garanti Bonus, Yapı Kredi, Akbank (Türkiye). Pazarlama görsellerinde üçüncü taraf markaları
  için hukuk görüşü ya da kurgusal adlar.
