# yabidi belgeleri

Ekip ve ajanlar (tasarım, iOS, Android, API, test, pazarlama, yazım) buradan ve aşağıdaki kaynaklardan okur. Kurallar tek yerde durur, başka yerde tekrar edilmez.

## Nerede ne var

| Konu | Kaynak |
|---|---|
| Teknoloji kararları | [`decisions/tech-stack.md`](decisions/tech-stack.md) |
| Pazarlar, ülkeye göre deneyim, diller (ABD birincil) | [`decisions/markets-and-localization.md`](decisions/markets-and-localization.md) |
| Yayın (v1) kararları ve App Review hazırlığı | [`decisions/launch-v1.md`](decisions/launch-v1.md), [`launch/app-review.md`](launch/app-review.md) |
| Canlı sunucu (api.yabidi.com): satın alma, DNS, Resend, SPF ve DMARC, Apple anahtarı, inceleme hesabı, lansman günü | [`launch/production.md`](launch/production.md) |
| Diğer kararlar (veri ve hesaplar sunucuda, giriş ve bildirimler, aile planı) | [`decisions/`](decisions/) |
| Tasarım sistemi (marka, ses, renk, 56 bileşen) | [`../design/system/README.md`](../design/system/README.md) ve [`../design/README.md`](../design/README.md) |
| Bileşen kaydı (iOS ↔ Android) | [`../design/registry.json`](../design/registry.json) |
| Ortak test örnekleri (biçim, borç planı, kurallar) | [`../spec/`](../spec/) |
| API ve sohbet protokolü | [`../api/README.md`](../api/README.md) |
| iOS uygulaması | [`../ios/README.md`](../ios/README.md) |
| Web sitesi (yabidi.com: tanıtım, gizlilik, koşullar, destek, hesap silme) | [`../web/README.md`](../web/README.md) |
| Geliştirici handoff'u (ölçüler, açılış animasyonu) | [`../yabidi iOS · Geliştirici Handoff.md`](../yabidi%20iOS%20·%20Geliştirici%20Handoff.md) |

## Ürün ilkeleri

- **Sade ve global.** Gelir-gider, bütçe, birikim hedefleri, borç kapatma planı ve hesap takibi. Borcu olan da olmayan da kullanır.
- **Tavsiye yok, sorumluluk yok.** Uygulama veri gösterir, seçenek sunar, sorar. "Yapmalısın", "öneririm", "en iyisi" denmez. Borç, hedef ve yatırım projeksiyonlarının yanında her zaman "Simülasyondur, tavsiye değildir." yazar.
- **Karar kullanıcının.** Hiçbir kayıt, bütçe ya da plan onaysız değişmez; her değişiklik onay kartıyla gelir ve geri alınabilir.
- **Rakamları kod hesaplar.** Yapay zeka rakam uydurmaz; rakamlar deterministik motordan gelir.
- **Minimum veri.** Kart numarasının tamamı, CVV, son kullanma tarihi, IBAN, TCKN istenmez.
- **Ülkeye özgü kural koda gömülmez.** Oranlar kullanıcıdan ya da tarihli ülke profillerinden gelir.
- **Erişilebilirlik ve çok dil ilk günden.** Dynamic Type, VoiceOver, metin uzaması, yerel para ve tarih biçimi.

## Sohbet politikası

Sohbet sekmesi yapay zekaya (Claude) bağlıdır ve yalnızca para konularında konuşur.

- **Kapsam içi:** harcama, gelir, bütçe, birikim hedefleri, borçlar, abonelikler, faturalar; paraya dokunan hayat olayları (tatil, düğün, taşınma, iş değişikliği, bebek); genel finans okuryazarlığı; uygulamanın kullanımı. Selam ve teşekküre kısa, doğal cevap.
- **Kapsam dışı:** hava, haber, spor, genel bilgi, kod, ödev, tarif; sağlık, hukuk, vergi danışmanlığı, siyaset; belirli yatırım ürünü önerisi (hisse, kripto, altın, döviz al-sat).
- **Kapsam dışı cevap:** tek cümlelik nazik ret, ardından kullanıcının kendi verisinden bir köprü. Örnek: "Hava durumuna bakamıyorum ama bu hafta dışarıda yemeye 640 ₺ harcadın, geçen haftadan az. Bakalım mı?" Ders verir gibi konuşmaz.
- **Kriz:** ağır borç sıkıntısı, kumar ya da kendine zarar işaretlerinde empatiyle cevap verir ve onaylı destek metnini gösterir. Model telefon numarası üretmez.
- **Kota:** kapsam dışı mesajlar da kotadan düşer.
- **Hafıza:** sohbetten kısa gerçekler çıkarılır ("Yaz tatili için biriktiriyor"). Tutar, sağlık, din, siyaset ve üçüncü kişilerin gerçek adları saklanmaz. Kullanıcı Ayarlar › Sohbet hafızası'ndan görür ve siler.
- **Şeffaflık:** başlıkta "Yapay zekayla konuşuyorsun"; ilk mesajdan önce onay ekranı; her asistan mesajında "Bildir".

## Ses ve üslup

Kısa özet; ayrıntı `design/system/README.md` › İçerik ve ses bölümünde.

- Samimi, net, kısa. Kullanıcıya "sen"; asistan kendinden "ben" diye bahseder.
- Önce sonuç, sonra neden; rakam ver.
- Söz verme, olasılık söyle: "Mayıs 2027'de borçsuz olabilirsin."
- Cümle düzeni; ünlem ve emoji yok. Hata mesajı ne olduğunu ve nasıl düzeltileceğini söyler.

## Geliştirme notları

- **Sırlar repoya girmez.** Anahtarlar yalnızca `api/.env.local` gibi `.gitignore`'daki dosyalarda durur; `.env.example` yalnızca şablondur.
- **Sır kancası:** depoyu klonlayınca bir kez `git config core.hooksPath .githooks` çalıştır. `.githooks/pre-commit` eklenen satırlarda API anahtarı ya da özel anahtar görürse commit'i durdurur.
