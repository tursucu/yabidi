# E-postayla giriş, telefon doğrulaması (v1'den kaldırıldı) ve otomatik bildirimler

**Karar (kurucu, 26 Eylül 2026):**
- E-postayla kayıt ve giriş olacak. E-posta doğrulama koduyla doğrulanır; rastgele adres yazılamaz.
- ~~Her kullanıcı telefon numarası ekler ve SMS koduyla doğrular. Bu zorunludur.~~ **Kaldırıldı (kurucu, 26 Eylül 2026):** v1'de telefon doğrulaması yok; bkz. §2.
- Bildirimler önemlidir. Ödeme hatırlatmaları ve uyarılar, uygulama açılmasa da sunucudan kendiliğinden gider.

## 1. E-postayla giriş (şifresiz, kodlu)

Şifre yoktur; bu yüzden "şifremi unuttum" da yoktur. Aynı akış hem kayıt hem giriştir.

- `POST /v1/auth/email/start` `{ "email": "ad@ornek.com" }` → **204**.
  - Adres kayıtlı olsun olmasın aynı yanıt döner; hesap varlığı sızdırılmaz.
  - 6 haneli kod e-postayla gider.
- `POST /v1/auth/email/verify` `{ "email", "code" }` → **200**.
  - Yanıt `TokenResponse`'tur; Apple ve Google girişindekiyle aynı biçimde.
  - Kullanıcı yoksa oluşturulur: sağlayıcı `email`, `sub` = küçük harfe çevrilmiş adres, `emailVerified = true`.
- **Kod kuralları:**
  - 6 rakam, 10 dakika geçerli, en çok 5 deneme; sonra geçersiz olur.
  - Yeni kod 60 saniyede bir istenebilir. Adres başına saatte en çok 5 kod, IP başına saatte en çok 20 istek.
  - Kod veritabanında düz saklanmaz; sunucu sırrıyla HMAC-SHA256 özeti tutulur. Başarılı doğrulamada kod silinir.
- **Hata kodları** (mevcut biçim `{"error":{"code","message"}}`):
  - `invalid_email`
  - `code_invalid`: yanlış ya da süresi dolmuş kod.
  - `code_attempts_exceeded`
  - `too_many_requests`: bekleme süresiyle birlikte, `Retry-After` başlığında.
- **Gönderim:** e-posta `Mailer` arayüzünden gider.
  - Dev'de sağlayıcı yoksa kod sunucu günlüğüne yazılır; yalnızca `APP_ENV=dev`.
  - Canlıda Resend kullanılır: `RESEND_API_KEY`, `MAIL_FROM="yabidi <notify@yabidi.com>"`.
- **Hesap birleştirme yok (v0 kuralı sürer):** aynı adresle Google'dan ve e-postadan giren iki ayrı hesap olur. Birleştirme ileride ayrıca karar verilecek.

## 2. Telefon doğrulaması — v1'den kaldırıldı (26 Eylül 2026)

> **Kurucu kararı, 26 Eylül 2026:** telefon doğrulaması v1'den tamamen kaldırıldı; giriş e-posta kodu, Apple ya da Google ile yapılır.
> Sunucudan `/v1/phone/start|verify`, telefon kapısı (`PHONE_VERIFICATION_REQUIRED`, `phone_verification_required`),
> `User.phone` ve `User.phoneVerified`, kullanıcıdaki telefon alanlarının tekil indeksi, Twilio göndericisi ve SMS ayarları silindi.
> Eski belgelerde kalan telefon alanları okunmaz. Aşağıdaki metin geçmiş kayıt olarak durur; telefon ileride yeniden gelirse yeni bir kararla açılır.

- `POST /v1/phone/start` `{ "phone": "+905321234567" }` → **204**.
  - Oturum gerekir. Numara E.164 biçiminde olmalı.
  - SMS'le 6 haneli kod gider; kurallar e-postadaki gibidir.
- `POST /v1/phone/verify` `{ "phone", "code" }` → **200** `{ "phone", "phoneVerifiedAt" }`. Kullanıcıya `phone` ve `phoneVerified = true` yazılır.
- **Tekillik:** doğrulanmış bir numara tek hesaba aittir. Başka hesapta doğrulanmışsa `phone_in_use` (409) döner. Bu, ücretsiz sohbet kotasının çok hesapla aşılmasını da engeller.
- **Zorunluluk sunucuda uygulanır.** Telefonu doğrulanmamış kullanıcıda aşağıdakiler `PHONE_VERIFICATION_REQUIRED` döner:
  - `finance`, `syncFinance` ve `/v1/chat`: GraphQL'de hata kodu, REST'te 403 + `phone_verification_required`.
  - Serbest kalanlar: `me`, `registerDevice`, `unregisterDevice`, `deleteMyAccount`, çıkış ve yenileme.
  - Dev token kullanıcısı doğrulanmış sayılır.
- **Sağlayıcı (kurucu, 26 Eylül):** Twilio.
  - SMS numaradan değil "YABIDI" gönderici adıyla gider. Twilio Programmable Messaging kullanılır; Verify kullanılmaz, çünkü kodu zaten sunucu üretiyor.
  - Türkiye'de gönderici adı önceden kaydettirilmek zorunda: yaklaşık 2 hafta, şirket belgeleri isteniyor; ad şirket adından farklıysa marka ya da web sitesi bağlantısı gösterilir. 18 Kasım 2026'dan sonra kayıtsız adlar engellenir.
  - Mesajda bağlantı olmaz. ABD ve Kanada ad desteklemez; oralara numaradan gider.
- **Gönderim:** SMS `SMSSender` arayüzünden gider.
  - Dev'de kod sunucu günlüğüne yazılır.
  - Canlı sağlayıcı sonra seçilecek: Türkiye için yerli bir SMS firması ya da küresel Twilio. Metin: "yabidi doğrulama kodun: 123456. Kimseyle paylaşma."
- **GraphQL `User` alanları:** `phone`, `phoneVerified: Boolean!`, `emailVerified: Boolean!`. `AuthProvider`'a `EMAIL` eklenir.

**Risk notu:** App Store 5.1.1 (veri azaltma) zorunlu telefon bilgisini sorgulayabilir. Amaç ekranda ve gizlilik politikasında açıkça yazılmalı: hesap güvenliği, hesap kurtarma, hatırlatmalar. KVKK aydınlatma metnine telefon ve e-posta işleme amaçları eklenir.

## 3. Otomatik bildirimler

Veri artık sunucuda olduğu için hatırlatmaları sunucu hesaplar ve gönderir; uygulamanın açık olması gerekmez.

### Cihaz kaydı (GraphQL)
```graphql
enum DevicePlatform { ios android }
enum PushEnvironment { sandbox production }
input DeviceInput { token: String!, platform: DevicePlatform!, environment: PushEnvironment!, locale: String! }
extend type Mutation {
  registerDevice(input: DeviceInput!): Boolean!
  unregisterDevice(token: String!): Boolean!
}
```
- Cihazlar `devices` koleksiyonunda `(userId, token)` ile tutulur. Aynı token başka kullanıcıya geçerse eski kayıt silinir.
- APNs "geçersiz token" derse kayıt silinir. Çıkışta uygulama `unregisterDevice` çağırır.

### Tercihler (`FinanceProfile`'a eklenir, uygulamanın Ayarlar anahtarları)
| Alan | Varsayılan | Anlamı |
|---|---|---|
| `notifyPayments: Boolean!` | true | Kart son ödeme, kredi taksiti, tekrarlayan ödeme hatırlatmaları |
| `paymentReminderDays: Int!` | 3 | Kaç gün önce hatırlatılsın (0–7) |
| `notifyBudget: Boolean!` | true | Bütçe %80'i ve aşım |
| `notifyWeekly: Boolean!` | false | Haftalık özet |
| `timeZone: String!` | "Europe/Istanbul" | IANA saat dilimi; uygulama her açılışta yazar |

`FinanceProfileInput`'ta hepsi isteğe bağlıdır. Mevcut istemciler bu alanları istemediği için değişiklik geriye uyumludur.

### Hatırlatma kuralları (v1)
Her hatırlatma kullanıcının yerel saatiyle hesaplanır.

1. **Kart son ödeme ve kredi taksiti:** arşivlenmemiş, borcu > 0 olan ve `nextPaymentDate`'i dolu hesaplar için.
   - Ödemeden `paymentReminderDays` gün önce saat 09:00'da ve son gün 09:00'da gider.
   - Örnek metin: "Garanti Bonus son ödeme 3 gün sonra · asgari 1.748,46 ₺". Bağlantı `yabidi://debt/<id>`.
2. **Tekrarlayan gider:** duraklatılmamış, gelir olmayan kayıtlar için `nextDate`'ten 1 gün önce 09:00'da. Bağlantı `yabidi://recurring`.
3. **Bütçe:** bu ay bir kategori %80'i ve %100'ü geçince, en geç 5 dakika içinde. Her eşik ayda bir kez gider. Bağlantı `yabidi://budget`.
4. **Haftalık özet:** Pazar 19:00'da, bu haftanın harcaması ve en çok harcanan kategori. Bağlantı `yabidi://report`.

**Nasıl gider:**
- Her hatırlatma iki yerde görünür: uygulamanın bildirim listesinde (`notifications` koleksiyonuna sunucunun yazdığı kayıt) ve anlık bildirim olarak (APNs).
- Aynı hatırlatma bir kez gider: `sentReminders` koleksiyonunda `(userId, key)` tekildir. Anahtar örneği: `payment:<accountId>:2026-10-12:d3`.
- Sunucu kapalı kaldıysa 24 saatten eski hatırlatmalar gönderilmez.
- **Zamanlayıcı:** API sürecinde, 5 dakikada bir çalışır. Tek sunucu varsayılır.
- Dev'de `POST /v1/dev/notifications/run` ile istenen "şimdi" anı verilerek hemen çalıştırılabilir; yalnızca `APP_ENV=dev`.
- **APNs:** token tabanlı (.p8); ayarlar `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_KEY_FILE`, `APNS_TOPIC=com.yabidi.app`.
  - Cihazın `environment` alanına göre sandbox ya da production uç noktası kullanılır.
  - Ayar yoksa (dev) bildirimler günlüğe yazılır.
- **Uygulama:**
  - Bildirim izni kurulumdaki "Bildirimler" adımında istenir; tasarım sisteminde `PermissionPrimer` bileşeni var. Ardından cihaz token'ı `registerDevice` ile kaydedilir.
  - Bildirime dokununca derin bağlantı açılır.
  - Uygulama öne gelince `finance` yeniden yüklenir; sunucunun yazdığı bildirimler listeye düşer.

## Canlı için gerekenler (kurucu)
- **Resend hesabı + API anahtarı:** Namecheap'e DKIM/SPF kayıtları eklenir.
- ~~**SMS sağlayıcısı hesabı**~~: v1'de gerekmez (telefon doğrulaması kaldırıldı, 26 Eylül 2026).
- **Apple Developer → Keys → .p8 anahtarı:** Apple Push Notifications ve Sign in with Apple (hesap silmede token iptali için) açık olmalı. Key ID ile Team ID de gerekir.
