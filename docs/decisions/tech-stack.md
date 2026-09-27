# Teknoloji kararları

Son güncelleme: 26 Eylül 2026. İlk sürüm 25 Eylül 2026 planlama oturumundan; backend kararı 26 Eylül'de değişti (Supabase yerine kendi API'miz).

## Bağlam

yabidi global ve sade bir kişisel finans uygulaması. İki tip kullanıcıya hizmet eder:
- **Borcu olanlar:** borçlarını nasıl ve ne zaman kapatabileceklerini görmek isteyenler.
- **Borcu olmayanlar:** birikimlerini yönetmek, hedeflerine ulaşmak isteyenler.

İkisinin ortak temeli gelir-gider takibi ve bütçe. Kullanıcı gelir ve harcamalarını yapay zekayla sohbet ederek de girebilir. Uygulama finansal veya yatırım tavsiyesi vermez ve sorumluluk almaz. Önce iOS, sonra Android; ilk günden çok dilli (TR, EN, diğer Avrupa dilleri; sağdan sola dil yok). Gelir modeli freemium + abonelik. Hedef cihaz şimdilik telefon; iPad ve tablet sonra, masaüstü uygulaması yok.

## Bir bakışta

| Katman | Seçim |
|---|---|
| iOS | Swift 6 derleyici + SwiftUI, minimum iOS 26, Swift Charts, WidgetKit, App Intents, String Catalogs |
| Android (sonra) | Kotlin + Jetpack Compose, aynı API ve aynı bileşen kaydı (`design/`) |
| API | Go, `api.yabidi.com`: GraphQL (gqlgen, önce şema) + ayrı REST uçları (sohbet akışı, dosya yükleme, webhook) |
| Veritabanı | MongoDB Atlas, Frankfurt |
| Giriş | Sign in with Apple ve Google; API kendi JWT'sini ve dönen yenileme jetonunu verir |
| Yapay zeka | Claude, resmi Anthropic Go SDK ile, yalnızca sunucudan |
| Hesap | Deterministik motor; ortak test örnekleri `spec/` altında |
| Abonelik | StoreKit 2 ve kendi sunucumuz (RevenueCat yok; pricing-and-subscriptions.md) |
| İzleme | Sentry (çökme) + gizlilik odaklı analitik |
| Yerel geliştirme | Docker Compose (MongoDB + API) |

## Mimari ilkeler

1. **Rakamları AI değil, kod hesaplar.** Bütçe, birikim projeksiyonu, faiz ve borç planı deterministik motorda hesaplanır. AI yalnızca konuşur, yorumlar ve araç çağırır.
2. **AI önerir, kullanıcı onaylar.** AI hiçbir kaydı kendi başına yazmaz; öneri onay kartıyla gelir.
3. **Tek sözleşme.** GraphQL şeması (`api/graph/schema/`), bileşen kaydı (`design/`) ve ortak test örnekleri (`spec/`) iOS, Android, admin ve web için tek kaynaktır.
4. **API anahtarları asla uygulamada durmaz.** Claude çağrıları yalnızca sunucudan yapılır.
5. **Çok dil ve çok para birimi baştan düşünülür.**
6. **Minimum veri.** Kart numarasının tamamı, CVV, son kullanma tarihi, IBAN, TCKN istenmez ve saklanmaz. Belgelerdeki kimlik bilgisi cihazda maskelenir.
7. **Yatırım tavsiyesi verilmez.** Birikim takip edilir, nerede değerlendirileceği önerilmez.
8. **Ülkeye özgü kural koda gömülmez.** Asgari ödeme oranı gibi değerler kullanıcıdan alınır; vergi oranları tarihli ülke profillerinde tutulur.

## iOS

| Konu | Seçim |
|---|---|
| Dil / UI | Swift 6 derleyici (Swift 5 dil modu), SwiftUI, Observation, async/await, Xcode 26 |
| Minimum iOS | iOS 26 |
| Yapı | Xcode projesi, eşitlenmiş klasörler: `Yabidi/` (uygulama), `Shared/` (model ve tokenlar; uygulama ve widget ortak), `YabidiWidgets/` |
| Tasarım sistemi | Claude Design'daki 56 bileşen; iOS'ta her biri tek `YB<Ad>` tipi (`design/registry.json`) |
| API istemcisi | Apollo iOS (şemadan tip üretir); sohbet için `URLSession.bytes` ile NDJSON akışı |
| Giriş | `ASAuthorizationAppleIDProvider`; Google için `ASWebAuthenticationSession` + PKCE. Jetonlar Keychain'de |
| Grafik | Swift Charts |
| Güvenlik | Face ID ile uygulama kilidi, arka planda gizlilik örtüsü |
| Hatırlatma | UserNotifications (cihazda) |
| Belge | VisionKit/Vision OCR, PDFKit; kimlik bilgisi cihazda maskelenir |
| Çok dil | String Catalogs; para, tarih, sayı `FormatStyle` ile |
| Test | Swift Testing (`ios/Package.swift` ile `swift test`), ekran görüntüsü karşılaştırması (`ios/scripts/snap.sh`) |

## API (Go)

| Konu | Seçim |
|---|---|
| Uçlar | `/graphql` (veri), `/v1/chat` (NDJSON akışı), `/v1/chat/memory/extract`, `/v1/auth/{apple,google,refresh,logout}`, `/v1/uploads`, `/v1/billing/transactions`, `/v1/webhooks/appstore`, `/healthz` |
| GraphQL | gqlgen, önce şema; sorgu derinliği ve maliyet sınırı; yalnızca uygulamanın bildiği sorgular (persisted queries) |
| Tutarlar | Veritabanında `int64` kuruş + ISO 4217; GraphQL'de `Money { amount: String!, currency: String! }` |
| Kullanıcı ayrımı | Her veritabanı erişimi `userId`'yi zorunlu ekleyen tek depo katmanından geçer; testle korunur |
| Veri bütünlüğü | Koleksiyonlarda JSON Schema doğrulaması; çok belgeli işlerde MongoDB transaction |
| Barındırma | Tek konteyner, Frankfurt (Fly.io `fra` ya da Cloud Run `europe-west3`) |
| Maliyet (başlangıç) | Atlas M0/Flex + Fly.io ≈ aylık 0–36 $; büyüyünce Atlas M10 ile ≈ 65–70 $ |

**Neden Supabase değil:** 26 Eylül'de kurucu kendi API'mizi istedi. Maliyet iki seçenekte de başlangıçta benzer (Supabase Pro + alan adı eklentisi 35 $). Supabase'in hazır verdiği giriş, dosya depolama, zamanlanmış işler ve yönetim ekranını artık biz yazıyoruz; karşılığında şema, veritabanı ve dil üzerinde tam kontrol bizde.

## Yapay zeka (Claude)

| Konu | Seçim |
|---|---|
| SDK | Resmi Anthropic Go SDK |
| Model | Sohbet `claude-sonnet-5`, hafıza çıkarımı `claude-haiku-4-5-20251001`; ortam değişkeniyle değişir. Daha güçlü modele geçmek maliyet kararıdır ve eval sonuçlarıyla verilir |
| Akış | Satır satır JSON (NDJSON), sürümlü olaylar |
| Araçlar | Öneri araçları (onay kartı) ve veri/hesap araçları (uygulama hesaplar, sonucu geri gönderir) |
| Kapsam | Yalnızca para konuları; kapsam dışına nazik ret + kullanıcının verisinden köprü (`docs/README.md` › Sohbet politikası) |
| Hafıza | Kullanıcı mesajlarından kısa gerçekler; kullanıcı görür ve siler |
| Maliyet kontrolü | Prompt önbelleği (sabit sistem talimatı ve araçlar), kullanıcı başına aylık kota |

## Deterministik motor

- **Gelir, gider, bütçe:** aylık akış, kategori limitleri, düzenli gelir-gider, ay sonu tahmini.
- **Birikim:** hedef tutar ve tarihe göre gereken aylık birikim, tahmini ulaşma tarihi. Getiri varsayımı yapılmaz.
- **Borç:** kredi kartı (bakiye, aylık faiz, asgari oran), taksitli kredi (ödeme takvimi), kişisel borç (faizsiz). Stratejiler: çığ, kartopu. Çıktılar: takvim, toplam faiz, bitiş tarihi, karşılaştırma.
- Bugün Swift'te (`ios/Shared/Model/DebtPlanner.swift`); API v1'de Go'ya taşınır. İkisi de `spec/` örneklerini geçmek zorunda.

## Çok dillilik ve biçim

- Metinler String Catalog'da (prototipte Türkçe metinler henüz kodda; taşınacak). Çeviri platformu iOS ve Android'i birlikte besler.
- Para, tarih ve sayı `FormatStyle` ile: "1.250,50 ₺" (TR), "₺1,250.50" (EN), "1.250,50 €" (DE), "1 250,50 €" (FR). Eksi işareti U+2212.
- Metin uzaması (Almanca %30–40) ve Dynamic Type baştan hesaba katılır.

## Uyum

- Onboarding'de "tavsiye değildir" metni; uygulamada tavsiye dili yok.
- Apple 5.1.2(i) yapay zekaya veri göndermeden önce onay; 5.1.1(v) uygulama içinden hesap silme (Apple jetonu iptali dahil); 4.7.1 yapay zeka içeriği için "Bildir"; 4.8 Sign in with Apple.
- Apple Developer hesabı şirket olarak açılması önerilir.
- AB: GDPR, AI Act şeffaflığı ("Yapay zekayla konuşuyorsun").
- KVKK: veri Türkiye dışına çıkıyor (Atlas Frankfurt, Anthropic ABD). 2024 değişikliğinden sonra (md. 9) düzenli aktarımda açık rıza tek başına yetmiyor; standart sözleşme ve Kurul'a bildirim gerekiyor. Hukuk incelemesi şart.
- Anthropic API verisi eğitimde kullanılmaz; AB içi çıkarım seçeneği yok, gizlilik politikasında yazılır.
- Google Play (Android fazı): Financial features beyanı, AI içeriği için uygulama içi bildirme.

## Riskler

- Yatırım tavsiyesi sınırı: sohbet "paramı nerede değerlendireyim" sorusuna kayabilir; sistem talimatı ve eval setiyle korunur.
- AI maliyeti ve kötüye kullanım: kota, hız sınırı, kapsam dışı mesajların da kotadan düşmesi.
- Kendi backend'imizin bakım yükü: giriş, güvenlik, yedekleme bizde.
- Hassas sohbet verisi: saklama süresi sınırlı, dışa aktarılabilir, silinebilir.
