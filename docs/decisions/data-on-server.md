# Veri yalnızca sunucuda

**Karar (kurucu, 26 Eylül 2026):** "Komple API üzerinden konuşsun."
- Uygulama internetsiz kullanılamaz.
- Telefonda finans verisi tutulmaz. Telefonda yalnızca Keychain'deki yenileme token'ı (ve widget'ın salt okunur token'ı, aşağıda) durur; açık oturumun verisi bellektedir.
- Sunucu tek kaynaktır.

Bu, "önce telefonda" adımının (telefonda kalıcı JSON dosyası) yerine geçer. Örnek veri modu (ekran görüntüsü testleri, önizlemeler) yalnızca bellekte çalışır ve sunucuya bağlanmaz.

## Sözleşme

`api/graph/schema/finance.graphqls`:
- Sorgu: `finance`.
- Mutasyonlar: `syncFinance`, `deleteMyAccount`.

Biçim `spec/mock-data.json` ile aynıdır. iOS modelleri (`Account`, `Transaction`, `Budget`, `Goal`, `RecurringPayment`, `AppNotification`) Codable çıktılarıyla gönderilir ve alınır.

## Akış

1. **Giriş:** Apple ya da Google. DEBUG'da API'nin `DEV_TOKEN`'ı da kullanılabilir (`-ybDevToken <token>`).
2. **Yükleme:** giriş ya da açılıştan sonra `finance` sorgusu çalışır.
   - AppStore doldurulur; gelen veri eşitlemenin **tabanı** olur.
   - Yükleme bitene kadar yükleniyor ekranı görünür.
   - Profilde `onboarded: false` ise ve hiç hesap yoksa kurulum açılır.
3. **Eşitleme:** AppStore'daki her değişiklikten yaklaşık 300 ms sonra istemci belleği tabanla karşılaştırır.
   - Kimliğe göre yeni ya da değişen kayıtlar `upsert…`, tabanda olup bellekte olmayanlar `delete…` olur.
   - Profil alanlarından biri değiştiyse `profile` gönderilir.
   - Partiler en çok 200 kayıttır. Başarılı parti tabanı günceller.
   - Aynı anda tek parti uçar; o sırada gelen değişiklikler bir sonrakine kalır.
4. **Ağ hatası:**
   - İnternet yoksa ya da sunucu yanıt vermiyorsa tam ekran "Bağlantı yok" görünür ve uygulama kullanılamaz.
   - Bekleyen değişiklikler bellekte kalır. Bağlantı gelince aynı parti yeniden gönderilir; mutasyon idempotenttir.
   - Uygulama bu sırada kapanırsa bekleyen değişiklikler kaybolur. Bu, telefonda veri tutmama kararının bedelidir; bağlantı ekranı yeni değişikliği zaten engeller.
5. **Sunucu reddi** (`INVALID_INPUT`, `TOO_MANY_CHANGES`):
   - İstemci `finance`'i yeniden yükler; bellek sunucudaki hale döner.
   - Kullanıcıya "Değişiklik kaydedilemedi" bandı gösterilir.
6. **Çakışma:** şimdilik tek cihaz varsayılır; son yazan kazanır.
7. **Çıkış:** token'lar (widget token'ı dahil) silinir, bellek boşaltılır, widget'lar "yabidi’yi aç"a döner.
8. **Hesabı silme:** `deleteMyAccount` başarılı olursa çıkış yapılır. Hata olursa hiçbir şey silinmemiş sayılır ve kullanıcıya söylenir.

## Sunucu kuralları

- **Saklama:** her koleksiyonda belge `{_id: ObjectID, userId, id: <UUID>, …alanlar, updatedAt}` biçimindedir; `(userId, id)` tekildir.
  - Her okuma ve yazma `userId` ile süzülür. Başka kullanıcının aynı UUID'si ayrı kayıttır; ne okunur ne yazılır.
  - Koleksiyonlar: `accounts`, `transactions`, `budgets`, `goals`, `recurring`, `notifications`. Profil `financeProfiles` koleksiyonunda, `_id = userId` ile tutulur.
- **Tutarlar ve oranlar** Mongo'da Decimal128'dir. Tam ondalıktır; kayan nokta yoktur.
- **Doğrulama önce, yazma sonra.** Partide tek geçersiz alan varsa hiçbir şey yazılmaz. Mongo tek düğüm olduğu için çok belgeli işlem yoktur; yarıda kalan yazma, istemcinin aynı partiyi yeniden göndermesiyle tamamlanır.
- **Sınırlar:**
  - Bir partide en çok 500 kayıt; GraphQL gövdesi en çok 1 MB.
  - Metin: ad ve başlık 200, not 1000 karakter.
  - `lastFour` 4 rakam; `currency` 3 büyük harf; `statementDay` 1–31; sayaçlar negatif olamaz.
  - `netWorthSnapshots` en çok 120 kayıt, ay biçimi `YYYY-MM`.

## Widget'lar (istisna)

Widget'lar uygulamayı açmadan kendi özetini sunucudan okur (kurucunun bildirimi, 27 Eylül 2026: "widget 'yabidi'yi aç' diyor, açınca da veri gelmiyor"). Telefonda yine finans verisi tutulmaz; tek istisna widget'ın token'ıdır.

- **Token Keychain'de, ortak grupta:** uygulama girişte ve her açılışta `POST /v1/auth/widget-token` ile salt okunur bir token alır ve ortak Keychain grubuna (`<takım>.com.yabidi.shared`) yazar; widget yalnızca okur. Başka dosya, App Group ya da önbellek yok.
  - Token yenileme token'ı değildir: kapsamı yalnızca `widget:read`, yani `GET /v1/widget/summary`. 30 gün geçerlidir, oturum ailesine bağlıdır.
  - Çıkışta, hesap silinince ve oturum ailesi iptal edilince (yenileme token'ının tekrar kullanımı) sunucuda iptal edilir; uygulama da Keychain'den siler.
  - Yenileme token'ı uygulamanın kendi grubunda kalır, widget onu göremez.
- **Rakamlar sunucudan:** özet `financeView.dashboard` ile aynı hesaplardan gelir (bugün, bu ayın bütçesi ve dikkat isteyen bütçeler, net değer, sıradaki ödeme). Widget hesap yapmaz; gizli modda tutarlar hiç gönderilmez.
- **Güncelleme:** widget yaklaşık 30 dakikada bir ve gece yarısından hemen sonra yenilenir. Uygulama her başarılı değişiklikten sonra widget'ları yeniden yükler (en çok 20 saniyede bir).
- **Hata:** token yoksa ya da reddedildiyse widget "yabidi’yi aç" der. Ağ hatasında son görüntü "güncellenemedi" notuyla kalır; rakam uydurulmaz. Son özet yalnızca widget sürecinin belleğinde durur, diske yazılmaz.
- **Örnek veri modu ve galeri** örnek görünümü gösterir; uygulama örnek modda açılınca Keychain'e yalnızca bir "örnek" işareti yazar.

Ayrıntı: `api/README.md` › Widget'lar.

## Sonra

- **Sunucuda iş kuralları:** artık karar oldu, bütün hesaplar sunucuya taşınıyor; ayrıntı `server-calculations.md`'de.
- **Sayfalama ve kısmi yükleme:** çok hareketi olan kullanıcılar için.
- **Çok cihaz:** `updatedAt` ile çakışma denetimi.
- **Canlı:** `api.yabidi.com` açılana kadar bu sürüm telefonda çalışmaz. Geliştirme simülatörde, yerel Docker API'siyle yapılır.
