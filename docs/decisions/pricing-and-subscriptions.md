# Fiyatlar ve abonelik altyapısı (v1)

**Karar (kurucu, 27 Eylül 2026):**
- **İlk yayın:** ABD, Kanada ve Türkiye. Avrupa sonra gelir (markets-and-localization.md).
- **Planlar:**
  - Ücretsiz: takip özelliklerinin hepsi açık; yapay zeka asistanında ayda 10 mesaj (`FREE_AI_MESSAGES_PER_MONTH`).
  - **yabidi Premium (Bireysel):** sınırsız asistan (yazılı ve sesli). Aile planı v2'de (family-plan.md).
- **Fiyatlar:**

  | Ülke | Aylık | Yıllık |
  |---|---|---|
  | ABD (temel ülke) | $9,99 | $79,99 |
  | Kanada | Apple ABD fiyatından otomatik eşitler | Apple eşitler |
  | Türkiye (elle, yerel fiyat) | ₺149,99 | ₺1.199,99 |
- **Ücretsiz deneme:** yalnızca yıllık planda 7 gün (tanıtım teklifi). Aylık plan hemen ücretli başlar.
- **Altyapı:** doğrudan Apple, StoreKit 2 ve kendi sunucumuz. RevenueCat kullanılmaz; bu, family-plan.md'deki eski "RevenueCat üzerinden" notunun yerine geçer.
  - Ek hesap ya da komisyon yok, satın alma verisi üçüncü tarafa gitmez.
  - Android gelince Google Play faturalandırması sunucuya ayrıca eklenir.

## Nasıl çalışır (uygulama planı)
- **App Store Connect:**
  - Tek abonelik grubu "yabidi Premium" ve iki ürün: `com.yabidi.app.premium.monthly`, `com.yabidi.app.premium.yearly`. İkisi aynı seviyededir, kullanıcı aralarında geçiş yapabilir.
  - Yıllığa 7 günlük ücretsiz tanıtım teklifi tanımlanır.
  - Fiyatlar yukarıdaki tablodan: temel ülke ABD, Türkiye elle.
  - Satış ve sandbox testi için kurucunun Paid Apps sözleşmesini, vergi ve banka bilgilerini tamamlaması gerekir.
- **Uygulama:**
  - StoreKit 2 ile satın alır; fiyatları `Product.displayPrice` ile mağazadan okur, koda yazmaz.
  - İmzalı işlemi (JWS) sunucuya gönderir.
  - Ödeme ekranı App Store kuralı 3.1.2'ye uyar:
    - fiyat, dönem ve otomatik yenileme açıkça yazılır;
    - deneme koşulları gösterilir;
    - "Satın alımları geri yükle" düğmesi vardır;
    - Kullanım Koşulları ve Gizlilik bağlantıları bulunur;
    - yalnızca uygulamada var olan özellikler satılır.
- **Sunucu:**
  - İşlemin imzasını Apple'ın kök sertifikalarıyla doğrular ve hakkı (entitlement) kullanıcıya yazar.
  - App Store Server Notifications V2'yi (yenileme, iptal, iade, fatura sorunu) imzasını doğrulayarak işler.
  - Hakkı `me` üzerinden bildirir; sohbet kotası Premium'da sınırsızdır.
  - Hak ve kota kararları yalnızca sunucuda verilir.
- **Bildirim uç noktası:** Apple'ın bildirimleri anahtarsız gelir. Caddy yalnızca bu yol için anahtar kapısını açar; sunucu da yalnızca Apple'ın imzasını taşıyan istekleri kabul eder.
