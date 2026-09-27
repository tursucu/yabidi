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

Görüntüler derlemede AVIF ve WebP'ye, 300/600/900 px genişliğe çevrilir (`src/components/PhoneScreen.astro`); kaynak
PNG'ler 256 renge sıkıştırılır. Görüntü değişince `src/i18n/<dil>.json` › `screens.items.*.alt` açıklamaları da
görüntüye göre güncellenir.

## `en/`: nasıl çekildi

- Tarih: 27 Eylül 2026, İngilizce arayüzün geldiği `main` (358a0e5) üzerinden Debug derlemesi.
- Simülatör: `yabidi-shots` (iPhone 17 Pro Max, iOS 26.4, 1320 × 2868), cihaz dili en-US ve 12 saat (durum çubuğunda
  9:41), pil göstergesi şimşeksiz.
- Çekim (repo kökünden):

  ```bash
  YB_SIM=yabidi-shots YB_DEMO_MARKET=us YB_LANG=en YB_LOCALE=en_US YB_SNAP_WAIT=9 YB_SNAP_STABLE=1 \
    YB_BATTERY=discharging \
    YB_SCREENS="home transactions plans-budget plans-goals plans-debts report assistant-chat-dining" \
    ios/scripts/snap.sh <Yabidi.app> <ham klasör> dark light
  python3 ios/scripts/appstore-compose.py web --raw <ham klasör> --out web/src/assets/screens/en
  ```

- Asistan ekranı `spec/demo-chat.us.json`'un 2. turudur: uygulama DEBUG'da `-ybDemoChat` ile sohbeti gerçek sohbet
  motorundan oynatır (`ios/Yabidi/App/DemoChat.swift`), sunucuya gitmez.

## `tr/`: GEÇİCİ

26 Eylül 2026'da `main` (7f24cd4) üzerinden `yabidi-web` simülatöründe (iPhone 17 Pro, 1206 × 2622) çekilen eski
Türkçe görüntüler. Türkçe çoğul metinlerinin düzeltmesi gelince yukarıdaki komutla
(`YB_DEMO_MARKET=tr YB_LANG=tr YB_LOCALE=tr_TR`, çıktı `tr/`) yeniden çekilecek ve asistan ekranı örnek sohbete
geçecek; o zaman `tr.json` › `screens.items.assistant.alt` da güncellenir.

## Dikkat

- **Hesaplar ekranı** sitede kullanılmıyor (Türkiye setinde "banka bağlantısı koptu" bandı vardı; banka bağlantısı yok).
- Örnek veride gerçek banka ve marka adları var (ABD: Amex Gold, Quicksilver, Chase, Ally, Whole Foods, Starbucks…;
  Türkiye: Garanti Bonus, Yapı Kredi, Akbank, Migros…). Pazarlama görsellerinde üçüncü taraf markaları için hukuk
  görüşü alınmalı ya da örnek veride kurgusal veya genel adlar kullanılmalı.
- Gerçek kişi verisi görünmez; yalnızca örnek veri kullanılır.
