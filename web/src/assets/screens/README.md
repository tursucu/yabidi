# Uygulama ekran görüntüleri — GEÇİCİ (placeholder)

> **Bu klasördeki görüntüler geçicidir.** Uygulama bugün Türkçe olduğu için Türkçe örnek veri (₺, Garanti Bonus,
> Migros…) gösterirler. İngilizce arayüz ve ABD örnek verisi gelince (docs/decisions/markets-and-localization.md
> › Diller, Örnek veri) **aynı dosya adlarıyla İngilizce görüntüler** konacak.

Sitede görüntünün dili sayfanın dilinden farklıysa galerinin altında "Screens shown are from the Turkish version of the
app." notu kendiliğinden çıkar (`src/data/screens.ts` › `lang`).

## Nasıl çekildi

- Tarih: 26 Eylül 2026, `main` (7f24cd4) üzerinden Debug derlemesi.
- Simülatör: `yabidi-web` (iPhone 17 Pro, iOS 26.4) — web sitesine ayrılmış simülatör.
- Komut: `YB_SIM=yabidi-web ios/scripts/snap.sh <Yabidi.app> <çıktı>` (örnek veri modu, saat 9:41, açık ve koyu).
- Zamanlaması yetmeyen dört ekran (`plans-debts` açık/koyu, `plans-goals` koyu, `report` açık) aynı argümanlarla
  daha uzun bekleyerek yeniden çekildi.
- Seçilen 7 ekran × 2 tema buraya kayıpsız sıkıştırılarak kopyalandı (sharp, PNG sıkıştırma 9). Sitede AVIF ve
  WebP'ye, 300/600/900 px genişliğe derlemede çevrilir (`src/components/PhoneScreen.astro`).

| Dosya | Ekran | Sitede |
| --- | --- | --- |
| `home-{light,dark}.png` | Özet | Hero |
| `transactions-*.png` | Hareketler | Galeri |
| `plans-budget-*.png` | Planlar › Bütçe | Galeri |
| `plans-goals-*.png` | Planlar › Hedefler | Galeri |
| `plans-debts-*.png` | Planlar › Borçlar | Galeri |
| `report-*.png` | Aylık rapor | Galeri |
| `assistant-*.png` | Asistan | Asistan bölümü |

## İngilizce görüntüler gelince

1. Uygulamayı İngilizce ve ABD örnek verisiyle derle; `snap.sh`'ı `YB_SIM=yabidi-web` ile çalıştır.
2. Yukarıdaki dosyaların üstüne aynı adlarla kopyala (açık ve koyu).
3. `src/data/screens.ts` içinde `lang: 'tr'` değerlerini `'en'` yap; not kendiliğinden kalkar.
4. `src/i18n/*.json` › `screens.items.*.alt` açıklamalarını yeni görüntülere göre güncelle.
5. Bu README'yi "geçici" uyarısı olmadan güncelle.

## Dikkat

- **Asistan ekranı** "Fiş gönder" ve "Ekstre yükle" çiplerini gösteriyor; bu özellikler henüz "yakında". İngilizce
  görüntü çekilirken ya bu çipler olmadan çekilmeli ya da özellik yayında olmalı.
- **Hesaplar ekranı** örnek veride "Akbank bağlantısı koptu" bandı gösterdiği için (banka bağlantısı henüz yok)
  sitede kullanılmadı.
- Örnek veride gerçek banka ve marka adları var (Garanti Bonus, Ziraat, Enpara, Yapı Kredi, Migros…). Pazarlama
  görsellerinde üçüncü taraf markaları için ya hukuk görüşü alınmalı ya da İngilizce örnek veride kurgusal ya da
  genel adlar kullanılmalı.
- App Store görsellerinde olduğu gibi, gerçek kişi verisi görünmemeli; yalnızca örnek veri kullanılır.
