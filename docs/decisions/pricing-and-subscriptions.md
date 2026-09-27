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

## Uygulama notları (27 Eylül 2026)

### Sunucu (`api/internal/billing`)
- **Uçlar:**
  - `POST /v1/billing/transactions` (Bearer): uygulamanın gönderdiği `{"signedTransaction","signedRenewalInfo"}`. Yanıt `{"plan","subscription"}`, `me` ile aynı adlarla.
  - `POST /v1/webhooks/appstore` (kimliksiz): App Store Server Notifications V2, gövde `{"signedPayload"}`.
  - Ayrıntı ve hata kodları: `api/README.md` › "Abonelik".
- **İmza doğrulama:**
  - JWS ES256; `x5c` zinciri tam üç sertifikadır ve gömülü Apple Root CA - G3'e zincirlenir (SHA-256 `63343abf…3e9179`).
  - İmza sertifikasında `1.2.840.113635.100.6.11.1`, ara sertifikada `1.2.840.113635.100.6.2.1` uzantısı aranır. Geçerlilik imza anında (`signedDate`) denetlenir; OCSP yok.
  - Denetim Apple'ın App Store Server Library'sindekiyle aynıdır. Apple'ın gerçek üretim zinciri testte geçer.
  - Bundle kimliği `com.yabidi.app` olmalı. Ortam `APPSTORE_ENVIRONMENTS`'ta olmalı: her ortamda `Production,Sandbox`, çünkü App Review ve TestFlight satın alımları canlı uygulamada da Sandbox'tır.
  - Xcode'daki yerel StoreKit testinin imzası (`environment: Xcode`, tek sertifika) yalnızca `APP_ENV=dev`'de kabul edilir.
- **Kayıt:** `appStoreSubscriptions`, (ortam, `originalTransactionId`) başına bir belge.
  - Alanlar: ürün, son işlem, `expiresAt`, deneme mi, deneme kullanıldı mı, otomatik yenileme, ek süre, ödeme denemesi, iade, durum ve kullanıcıya bağ.
  - Sıra: yeni dönem (daha geç satın alma) eskisinin yerini alır. Aynı işlemin daha yeni imzalısı yalnızca iadeyi günceller. Eski dönem, yenisini ezmez; yenileme bilgisi de imza sırasıyla uygulanır. İyimser kilit (`version`) vardır.
- **Sahiplik:**
  - Uygulama satın alırken `appAccountToken` verir: `me.appAccountToken`, kullanıcı kimliğinden UUIDv5 (ad alanı `c60ad520-3905-4b66-ad4c-abc2ffa0ce3b`, ad `yabidi:user:<hex>`). Sunucu bunu oturumdaki kullanıcınınkiyle karşılaştırır; farklıysa `403 account_mismatch`.
  - Token'sız işlem (App Store'da kod kullanımı gibi) onu ilk gönderen kullanıcıya bağlanır; başka kullanıcı alamaz.
  - Aynı Apple hesabıyla başka bir yabidi hesabı yeniden abone olursa zincir yeni token'a geçer.
- **Hak:**
  - Premium: dönem sürüyorsa ya da Apple'ın ek süresi (billing grace period) içindeyse. Süre dolunca bildirim gelmese de biter. İnceleme hesabı (`reviewAccount`) aboneliksiz Premium'dur.
  - Durumlar: `ACTIVE`, `GRACE_PERIOD`, `BILLING_RETRY`, `EXPIRED`, `REVOKED`.
  - `me`: `plan`, `subscription { productId status expiresAt gracePeriodExpiresAt isTrial trialUsed willRenew autoRenewProductId environment }`, `aiQuota { used limit resetsAt }` (Premium'da `limit` null), `appAccountToken`.
  - Sohbet kotası `chat.Quota.IsPremium = billing.Service.IsPremium`; karar yalnızca sunucuda.
- **Bildirimler:**
  - `notificationUUID` ile tekildir (`appStoreNotifications`, 180 gün TTL).
  - `SUBSCRIBED`, `DID_RENEW`, `DID_CHANGE_RENEWAL_STATUS`, `DID_FAIL_TO_RENEW` (ek süre), `EXPIRED`, `REFUND`, `REVOKE` ve listede olmayan türler aynı yoldan işlenir: içindeki imzalı işlem ve yenileme bilgisi kayda uygulanır.
  - `EXPIRED` ve `GRACE_PERIOD_EXPIRED` ek süreyi de kapatır. `TEST` yalnızca günlüğe yazılır.
  - Ortamı kabul edilmeyen ama imzası geçerli bildirim 200 ile yok sayılır. İmzasız bildirim 400 alır. Yazılamazsa 500 döner; Apple production'da beş kez yeniden dener (1, 12, 24, 48 ve 72 saat arayla), sandbox'ta denemez.
- **Hesap silme:** `deleteMyAccount`, kullanıcının abonelik kayıtlarını ve bunların bildirim kayıtlarını da siler. Apple aboneliği ayrıca iptal edilmelidir; Ayarlar'daki uyarı bunu söyler.
- **Caddy:** yalnızca `POST /v1/webhooks/appstore` ve yalnızca `17.0.0.0/8`'den (Apple'ın bildirim ağı) anahtarsız geçer. Güvenlik başlıkları aynıdır (`deploy/README.md` 14. adım).

### Uygulama (`ios/Yabidi/Services/SubscriptionService.swift`)
- **StoreKit 2:**
  - Ürünler yüklenir; fiyat ve dönem App Store'dan gelir.
  - Satın almada `appAccountToken` sunucudan gelir.
  - Açılıştan itibaren `Transaction.updates` ve abonelik durum değişiklikleri dinlenir.
  - Her doğrulanmış işlem imzalı yenileme bilgisiyle sunucuya gider. Sunucu onaylayınca (ya da işlem başka hesabınsa) `finish()` edilir.
  - Sunucuya ulaşılamazsa işlem bitmemiş kalır; girişte ve öne gelişte yeniden gönderilir.
  - Girişte cihazdaki geçerli abonelik de gönderilir.
  - Geri yükleme `AppStore.sync()` ile yapılır.
- **Plan gösterimi:** yalnızca sunucunun kararıdır (`me.plan` → `AppStore.isPremium`, `aiQuota.limit` → `AppStore.aiMessagesLimit`).
- **Ödeme ekranı** (`PaywallView`, her yerden `router.present(.paywall)` ya da `yabidi://paywall`):
  - Yalnızca sınırsız asistan (yazılı ve sesli) satılır.
  - Fiyat `displayPrice`'tan gelir. Dönem, otomatik yenileme, 24 saat kuralı ve iptal yazılır.
  - Deneme yalnızca yıllıkta ve `isEligibleForIntroOffer` ise gösterilir.
  - "Satın alımları geri yükle", Kullanım Koşulları (`https://yabidi.com/terms`) ve Gizlilik Politikası (`https://yabidi.com/privacy`) bağlantıları vardır.
  - Premium açılınca ekran kapanır.
- **Ayarlar:**
  - `SubscriptionRow` planı ve yenileme ya da bitiş tarihini gösterir; ücretsizde bu ayki mesaj sayısını gösterir.
  - Premium'da "Aboneliği yönet", App Store'un abonelik sayfasını açar (`AppStore.showManageSubscriptions`).
  - Kullanım koşulları ve Gizlilik politikası satırları yabidi.com'daki tam metni açar.
  - Olmayan Premium özellikleri kaldırıldı: iCloud yedekleme anahtarı ile "belge okuma, çoklu para birimi" bandı.
- **Yerel test:** `ios/YabidiTests/Yabidi.storekit` Debug şemasının Run ayarına bağlıdır. İçinde iki ürün, ABD fiyatları ve yıllıkta 1 haftalık ücretsiz deneme vardır.
  - Mantık testleri (`SubscriptionServiceTests`) sahte StoreKit ve sahte sunucuyla her ortamda koşar (`StoreKitGateway`).
  - `SKTestSession`'lı testler (`SubscriptionStoreKitTests`, `SubscriptionLiveTests`) aynı dosyayı kullanır. iOS 26.3 ve 26.4 simülatöründe `SKTestSession` komut satırından açılmıyor (FB22237318); bu testler orada kendiliğinden atlanır, Xcode'dan (önce Cmd+R, sonra Cmd+U) koşar.
  - Gerçek sunucuyla uçtan uca akış ve ekran görüntüleri: `ios/scripts/subscription-e2e.sh` (aynı kısıtla).

### Sandbox satın alımları canlı sunucuda (seçim)
- **Seçim:** canlı sunucu Sandbox imzalı işlemi de kabul eder (`APPSTORE_ENVIRONMENTS=Production,Sandbox`, varsayılan) ve Premium'u herkese aynı kuralla verir. Ortam kayda yazılır (`subscription.environment`: `SANDBOX` ya da `PRODUCTION`).
- **Neden:**
  - App Review canlı sunucuya bağlı derlemede Sandbox ile satın alır; reddedilirse Premium hiç açılmaz (app-review.md S5).
  - Sandbox imzalı işlemi yalnızca bizim sandbox test hesaplarımız, TestFlight test kullanıcıları ve App Review üretebilir; App Store'dan indiren kişi üretemez.
  - İmza yine Apple'ın köküne zincirlenir. Sandbox'ı yalnızca belirli hesaplara açmak için bir izin listesi gerekirdi; App Review'un kendi sandbox hesaplarını önceden bilemeyiz.
- **Sonuç:** TestFlight test kullanıcıları canlı hesaplarında ücretsiz Premium alabilir (sandbox yenilemeleri hızlanır ve birkaç yenilemeden sonra durur). Kabul edilebilir. Kapatmak için canlıda `APPSTORE_ENVIRONMENTS=Production`; o zaman App Review'da Premium açılmaz.
- **İnceleme hesapları:** `reviewAccount: true` olan kullanıcı abonelik olmadan Premium'dur (launch-v1.md, karar 10). Satın alma akışı başka bir hesapla denenir (Apple ile giriş boş hesap açar).

### App Store Connect'te açılacaklar
Adlar ve açıklamalar docs/launch/app-review.md §9 ile aynıdır.
- **Abonelik grubu:** referans ve görünen ad `yabidi Premium`; grup adında aksanlı harf olmaz.
- **Ürünler:** ikisi de grupta 1. seviyede (aralarında geçiş yapılabilir). Aile Paylaşımı kapalı; açılırsa kapatılamaz. Satış ülkeleri: ABD, Kanada ve Türkiye.

  | Referans adı | Ürün kimliği | Süre | ABD (temel) | Kanada | Türkiye |
  |---|---|---|---|---|---|
  | Premium Monthly | `com.yabidi.app.premium.monthly` | 1 ay | $9,99 | Apple eşitler | ₺149,99 (elle) |
  | Premium Yearly | `com.yabidi.app.premium.yearly` | 1 yıl | $79,99 | Apple eşitler | ₺1.199,99 (elle) |
- **Tanıtım teklifi:** yalnızca yıllıkta: ücretsiz deneme, 1 hafta, yeni aboneler, üç ülke. Grupta tek tanıtım teklifi olur.
- **Görünen ad ve açıklama:** görünen ad 2–30 karakter, açıklama en çok 45 karakter. en-CA, en-US'e düşer.

  | Dil | Aylık | Yıllık | Açıklama (ikisinde de) |
  |---|---|---|---|
  | en-US | Premium Monthly | Premium Yearly | No monthly limit on AI assistant messages |
  | fr-CA | Premium mensuel | Premium annuel | Aucune limite mensuelle de messages IA |
  | tr | Premium Aylık | Premium Yıllık | Yapay zekâ asistanında aylık sınır yok |
- **İnceleme ekran görüntüsü** (1206 × 2622, `ios/scripts/subscription-e2e.sh` üretir):
  - Aylık ürün: aylık seçili ödeme ekranı (`paywall-monthly-light.png`).
  - Yıllık ürün: yıllık seçili, deneme satırıyla (`paywall-yearly-light.png`).
- **İnceleme notu:** "Premium removes the monthly limit on AI assistant messages (text and voice); the free plan has 10 per month and every tracking feature. The review account is already Premium. To test the purchase, sign in with Apple (new account), open the assistant or Profile › yabidi Premium, and buy with your sandbox account."
- **App Store Server Notifications (Version 2):**
  - Sandbox: `https://test.yabidi.com/v1/webhooks/appstore`.
  - Production: `https://api.yabidi.com/v1/webhooks/appstore` (canlı sunucu açılınca).
  - Sonra "Request a Test Notification" ile dene; günlükte `result=test` görünür.
  - App Review'un sandbox satın alımı canlıya uygulamadan gelir ve Premium hemen açılır; bildirimleri Sandbox adresine gider (deploy/README.md 14. adım).
- **Gerek olmayanlar:**
  - App-Specific Shared Secret gerekmez (eski `verifyReceipt` kullanılmıyor).
  - In-App Purchase anahtarı (App Store Server API) şimdilik gerekmez. İade geçmişi ya da işlem sorgusu gerekirse eklenir.
- **Önce yapılacaklar:** Paid Apps sözleşmesi, vergi ve banka bilgileri; sandbox test hesapları (Users and Access › Sandbox).

### Gerçek cihaz ya da sandbox hesabı isteyenler
- Apple'ın sandbox imzalı işlemi ve bildirimleri (Xcode dışı zincir): TestFlight ya da geliştirme derlemesi, sandbox hesabı ve test sunucusu.
- Sandbox'ta hızlandırılmış yenileme, ödeme sorunu ve ek süre ("Enable Billing Grace Period" ve sandbox hesabında "Allow Purchases & Renewals" kapatma).
- "Satın Almayı Sor" (Aile Paylaşımı), abonelik yönetim sayfası ve iade isteği.
- `appAppleId` denetimi: `APPSTORE_APP_APPLE_ID` doldurulunca.
- Yerel StoreKit testleri ve fiyatlı ödeme ekranı görüntüleri: Xcode'dan ya da düzeltilmiş simülatörde (FB22237318, yukarıda).
