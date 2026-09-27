# App Store ekran görüntüleri

İlk yayın (ABD, Kanada, Türkiye) için iPhone ekran görüntüleri. Konumlandırma "AI-powered personal finance manager":
önce asistan, sonra Özet, bütçe, borç planı ve hedefler (docs/decisions/launch-v1.md, docs/launch/app-review.md §6).

| Klasör | Mağaza dili | Örnek veri | Durum |
| --- | --- | --- | --- |
| `en-US/` | English (U.S.) | ABD seti | İngilizce arayüz |
| `en-CA/` | English (Canada) | Kanada seti | borç grafiği düzeltmesiyle yeniden üretiliyor |
| `tr/` | Türkçe | Türkiye seti | Türkçe arayüz |

fr-CA için alt yazı yazılmadı; gerekirse `appstore-captions.json`'a eklenip `appstore-shots.sh ca fr-CA` çalıştırılır.

Her klasörde `manifest.json` görüntülerin hangi commit'ten, hangi arayüz diliyle üretildiğini yazar. Arayüz dili
mağaza dilinden farklıysa (`"draft": true`) görüntülerin üstünde "DRAFT … do not upload" etiketi durur; bunlar
yüklenmez.

## Boyutlar

- `NN-ad.png`: 6,9" iPhone (App Store Connect'in istediği boy), 1320 × 2868, alfasız PNG.
- `iphone-6.5/NN-ad.png`: 6,5" iPhone, 1242 × 2688. İsteğe bağlı: 6,9" yüklenince App Store Connect küçük boyları ondan
  üretir.

Yükleme: App Store Connect › sürüm › iPhone 6.9" Display, dosya adındaki sırayla (01 önce).

## Sıra ve alt yazılar

Alt yazılar `ios/scripts/appstore-captions.json`'da (elle düzenlenir; en çok iki satır, cümle düzeni).

| Dosya | Ekran | en-US / en-CA | tr |
| --- | --- | --- | --- |
| `01-assistant-add` | Asistan bir mesajdan hareket hazırlar, onay bekler | Just tell yabidi what you spent | Harcamanı yaz ya da söyle |
| `02-summary` | Özet | See where your money goes | Paranın nereye gittiğini gör |
| `03-budget` | Planlar › Bütçe | A budget that keeps you on track | Bütçeni yolunda tut |
| `04-debt-plan` | Planlar › Borçlar (borçsuz tahmini, çığ/kartopu, kapanış planı) | Your debt-free date, step by step | Borçsuz olacağın güne adım adım |
| `05-goals` | Planlar › Hedefler | Save for what matters | Hedeflerin için biriktir |
| `06-assistant-ask` | Asistan "Bu ay yeme-içmeye ne kadar harcadım?" sorusunu kendi rakamlarıyla cevaplar | Talk to your money | Paranla konuş |

Doğruluk kuralları: yalnızca derlemede olan özellikler (banka bağlantısı v1'de yok); tavsiye dili yok; görüntüde
uygulama fiyatı yok (kural 2.3.7); yalnızca örnek veri. Asistana belge ekleme (fotoğraf, PDF) v1 kararı
(docs/decisions/launch-v1.md › Güncelleme) ama bugünkü derlemede kapalı (`Capabilities.documentReading`); açılınca
asistan ekranları yeniden çekilir, alt yazılar ancak o zaman fişten söz edebilir. Asistan ekranlarında
"You're talking to AI", "tavsiye vermem" notu, onay kartı ve "Report" gerçek uygulamadaki gibi görünür.

## Yeniden üretme

```bash
ios/scripts/appstore-shots.sh us en-US --web   # ABD verisi, İngilizce; web sitesinin İngilizce görselleri de
ios/scripts/appstore-shots.sh tr tr --web      # Türkiye verisi, Türkçe; web sitesinin Türkçe görselleri de
ios/scripts/appstore-shots.sh ca en-CA         # Kanada verisi, İngilizce (Kanada)
ios/scripts/appstore-shots.sh us en-US --compose-only   # yalnızca alt yazı ya da görünüş değişince (çekim yok)
```

Bir dil ~3–5 dakika sürer (yüklü makinede her ekran için 9 sn bekleme). Ham çekimler `$TMPDIR/yabidi-appstore/raw/`
altına gider, git'e girmez (`YB_WORK` ile değişir).

## Nasıl çalışır

1. **Simülatör:** kendi `yabidi-shots` simülatörü (iPhone 17 Pro Max, 1320 × 2868; yoksa betik kurar). Cihaz dili
   en-US ve 12 saat: durum çubuğunda 9:41, şimşeksiz dolu pil. Kurucunun `yabidi-live` ve `yabidi-e2e`
   simülatörlerine dokunulmaz.
2. **Derleme:** Debug, kendi DerivedData'sında.
3. **Çekim:** `ios/scripts/snap.sh` örnek veri modunda (`-ybDemoData YES -ybDemoMarket <pazar>`, saat 09:41) uygulamanın
   dilini ve bölgesini argümanla verir (`-AppleLanguages`, `-AppleLocale`), ekran durulana kadar bekler. Klavye ve
   hata ayıklama arayüzü yok.
4. **Asistan ekranları:** `spec/demo-chat.<pazar>.json` sohbetinin 1. (hareket ekleme) ve 2. (yeme-içme sorusu) turu.
   Uygulama DEBUG'da `-ybDemoChat <dosya> -ybDemoChatPlay <tur>` ile sohbeti gerçek sohbet motorundan oynatır
   (`ios/Yabidi/App/DemoChat.swift`); balonlar, akan metin, onay kartı ve "Report" Claude'la konuşan kullanıcının
   gördüğüyle aynıdır, sunucuya gidilmez. Rakamlar setin sunucu görünümüyle aynıdır (`DemoChatTests`). 3. tur (borç
   planı simülasyonu) da çekilebilir: `appstore-captions.json`'da bir ekranın `capture` değerini
   `assistant-chat-debt` yap.
5. **Kurulum:** `ios/scripts/appstore-compose.py` (Pillow). Zemin tasarım tokenı `primary` (açık tema, #2B5CF0), alt
   yazı `on-primary` (beyaz), SF Pro Rounded Bold (uygulamanın büyük başlıklarıyla aynı aile). Cihaz çerçevesi web
   sitesindekiyle aynı oranlarda (`web/src/components/PhoneScreen.astro`), altında yumuşak gölge. Uygulama ekranları
   koyu temada (tasarım sistemi: mağaza görsellerinde koyu önce).

## Kurucunun onayı bekleyenler

- **Alt yazılar** (yukarıdaki tablo).
- **Zemin rengi:** `primary` mavisi üstünde koyu tema ekranlar. Alternatif: açık tema ekranlar ya da `bg` zemin
  (`appstore-captions.json` › `theme`, `background`).
- **Yazı tipi:** alt yazılar macOS'taki SF Pro Rounded ile çiziliyor. Apple'ın font lisansı SF Pro'yu Apple
  platformlarındaki arayüz maketleri için veriyor; mağaza görsellerinde yaygın ama istenirse açık lisanslı bir fontla
  (ör. Inter) değiştirilir (`caption.fonts`).
- **Örnek verideki marka adları:** Starbucks, Amex Gold, Quicksilver, Whole Foods, Chase, Ally (ABD); Garanti Bonus,
  Yapı Kredi, Akbank (Türkiye). Pazarlama görsellerinde üçüncü taraf markaları için hukuk görüşü ya da kurgusal adlar.
