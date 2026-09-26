# Veri yalnızca sunucuda

**Karar (kurucu, 26 Eylül 2026):** "Komple API üzerinden konuşsun."
- Uygulama internetsiz kullanılamaz.
- Telefonda finans verisi tutulmaz. Telefonda yalnızca Keychain'deki yenileme token'ı durur; açık oturumun verisi bellektedir.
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
7. **Çıkış:** token'lar silinir, bellek boşaltılır.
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

## Sonra

- **Sunucuda iş kuralları:** bakiye etkisi, bütçe durumu, borç planı (`graph/draft/finance.graphqls`); Android ile paylaşım için.
- **Sayfalama ve kısmi yükleme:** çok hareketi olan kullanıcılar için.
- **Çok cihaz:** `updatedAt` ile çakışma denetimi.
- **Widget'lar:** veriyi API'den okur. Uygulamayla ortak Keychain ve App Group gerekir; o zamana kadar widget "Aç" durumunu gösterir.
- **Canlı:** `api.yabidi.com` açılana kadar bu sürüm telefonda çalışmaz. Geliştirme simülatörde, yerel Docker API'siyle yapılır.
