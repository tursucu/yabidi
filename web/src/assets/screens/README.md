# Uygulama ekran görüntüleri

Sitedeki telefon görselleri iki settir; sayfa kendi dilindeki seti gösterir (`src/data/screens.ts` › `screenFor`):

| Klasör | Arayüz | Örnek veri | Sayfalar |
| --- | --- | --- | --- |
| `en/` | İngilizce | ABD seti (Emily, $, Amex Gold, Whole Foods…) | İngilizce sayfa ve Türkçe dışındaki diller |
| `tr/` | Türkçe | Türkiye seti (Ayşe, ₺, Garanti Bonus, Migros…) | Türkçe sayfa |

Görüntünün arayüz dili sayfanın dilinden farklıysa (bugün yalnızca kapalı diller, ör. fr) galerinin altında
`screens.placeholderNote` notu kendiliğinden çıkar.

Her sette 7 ekran × açık/koyu tema, dosya adı `<ekran>-<light|dark>.png`:

| Dosya | Ekran | Sitede |
| --- | --- | --- |
| `home-*.png` | Summary / Özet | Hero |
| `transactions-*.png` | Transactions / Hareketler | Galeri |
| `plans-budget-*.png` | Plans › Budget / Bütçe | Galeri |
| `plans-goals-*.png` | Plans › Goals / Hedefler | Galeri |
| `plans-debts-*.png` | Plans › Debts / Borçlar | Galeri |
| `report-*.png` | Aylık rapor | Galeri |
| `assistant-*.png` | Asistan (sette örnek sohbet varsa: "How much did I spend on dining this month?" cevabı) | Asistan bölümü |

Ekranlar sekme çubuğunun hemen üstünden kesilir (1320 × 2581): camın arkasında kırılan, aynalanan metin ve tutarlar
görünmez. Sitede telefonun alt kenarı yoktur, alta doğru solar (`src/components/PhoneScreen.astro`, CSS maskesi).
Görüntüler derlemede AVIF ve WebP'ye, 300/600/900 px genişliğe çevrilir; kaynak PNG'ler 256 renge sıkıştırılır.
Görüntü değişince `src/i18n/<dil>.json` › `screens.items.*.alt` açıklamaları da görüntüye göre güncellenir.

Para birimi ve dil denetimi (Apple Vision OCR): `ios/scripts/appstore-check.py web/src/assets/screens`. İngilizce
sette yalnızca "$" (₺, TL, TRY, CA$, US$ yok), Türkçe sette yalnızca ₺ ($, USD, CA$ yok); öbür dilin arayüz kelimesi
uyarı verir. `appstore-shots.sh` her çalışmada kendisi denetler.

## Yeniden üretme

App Store görüntüleriyle aynı çekimden gelirler (repo kökünden; ayrıntı `design/appstore/README.md`):

```bash
ios/scripts/appstore-shots.sh us en-US --theme both --web   # en/: İngilizce arayüz, ABD örnek verisi
ios/scripts/appstore-shots.sh tr tr --theme both --web      # tr/: Türkçe arayüz, Türkiye örnek verisi
ios/scripts/appstore-shots.sh tr tr --web --only plans-debts   # yalnızca değişen bir ekran
```

- Son çekim: 27 Eylül 2026, Debug derlemesi, 708ff8f (asistanın yeni yazma alanı: solda "+", alan boşken sağda sesli
  sohbet dalgası; başlıkta yalnızca yeni sohbet). Değişmeyen ekranlar bayt bayt aynı kaldı.
- Simülatör: `yabidi-shots` (iPhone 17 Pro Max, iOS 26.4, 1320 × 2868), cihaz dili en-US ve 12 saat (durum çubuğunda
  9:41), pil göstergesi şimşeksiz; uygulamanın dili ve bölgesi açılış argümanıyla.
- Asistan ekranı `spec/demo-chat.<pazar>.json`'un 2. turudur: uygulama DEBUG'da `-ybDemoChat` ile sohbeti gerçek
  sohbet motorundan oynatır (`ios/Yabidi/App/DemoChat.swift`), sunucuya gitmez. Yazma alanındaki "+" örnek veride
  `-ybShowAttachButton YES` ile görünür (yalnızca düğme; örnek veride belge okunmaz).

## Dikkat

- **Hesaplar ekranı** sitede kullanılmıyor (Türkiye setinde "banka bağlantısı koptu" bandı vardı; banka bağlantısı yok).
- Örnek veride gerçek banka ve marka adları var (ABD: Amex Gold, Quicksilver, Chase, Ally, Whole Foods, Starbucks…;
  Türkiye: Garanti Bonus, Yapı Kredi, Akbank, Migros…). Pazarlama görsellerinde üçüncü taraf markaları için hukuk
  görüşü alınmalı ya da örnek veride kurgusal veya genel adlar kullanılmalı.
- Gerçek kişi verisi görünmez; yalnızca örnek veri kullanılır.
