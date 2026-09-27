# Pazarlar, ülkeye göre deneyim ve diller

**Karar (kurucu, 26 Eylül 2026):**
- **Birincil pazar ABD.** Uygulama ABD, Kanada, Avrupa ve Türkiye'de paralel çıkar; aralarda uzun süre olmaz. Öncelik sırası: ABD → Kanada → Avrupa → Türkiye.
- **Dil önceliği:** İngilizce (ABD), Kanada, Avrupa dilleri, sonra Türkçe. App Store Connect kaydı birincil dil English (U.S.) ile açıldı (`yabidi`, `com.yabidi.app`, SKU `yabidi-ios`).
- **Ülkeye göre deneyim:** kullanıcı uygulamayı hangi ülkeden indirdiyse o ülkenin bankalarını ve o ülkeye özgü kategori ve önerileri görür.
  - ABD'den indiren ABD bankalarını, Kanada'dan indiren Kanada bankalarını, Almanya'dan indiren Alman bankalarını görür.
  - Avrupa'daki diğer ülkeler de kendi bankalarıyla gelir.

Aşağıdaki "öneri" işaretli bölümler bu kararın uygulanma biçimidir; kurucu onayıyla kesinleşir.

## 1. Ülke ve dil ayrı tutulur (öneri)
- **Ülke** bankaları, para birimini, kart kurallarını ve kategori önerilerini belirler.
  - **Kaynak:** App Store ülkesi, yani StoreKit `Storefront.current.countryCode`, "hangi ülkeden indirildi" sorusunun cevabıdır. Yoksa cihaz bölgesi, o da yoksa ABD kullanılır.
  - **Kurulumda:** "Ülke: Amerika Birleşik Devletleri · Değiştir" satırıyla onaylatılır; Ayarlar'dan da değişir.
  - **Sunucuda:** `FinanceProfile.country` alanında tutulur (ISO 3166-1 alfa-2, ör. "US"); varsayılanları sunucu seçer.
- **Dil** cihazın dil tercihinden gelir; iOS'ta uygulama başına dil seçimi de vardır. Sunucu bildirim, e-posta ve sohbet metnini kullanıcının `locale` değerine göre üretir.
  - Uygulama `locale` değerini her açılışta yazar. `registerDevice` zaten `locale` taşıyor.
- **Neden ayrı:** App Store hesabı Türkiye'de kalmış ama Almanya'da yaşayan biri ülkeyi Almanya seçer, Alman bankalarını görür, dil Türkçe kalır. Yurt dışındaki Türkler bu yüzden doğal bir kullanıcı grubu.

## 2. Ülke profili sunucudadır (öneri)
Telefon yalnızca gösterir (server-calculations.md). Ülkeye özgü her şey sunucudaki ülke profilinden gelir.
- Profiller tarihli ve kaynaklıdır: `spec/countries/<ülke>.json`, API bunları gömer. Kural koda gömülmez; docs/README.md "Ürün ilkeleri".
- **Para birimi:** varsayılan `baseCurrency` ülkeden gelir: USD, CAD, EUR, GBP, CHF, SEK, NOK, DKK, PLN, CZK, HUF, RON, TRY…
  - Bugün sunucu varsayılanı TRY (`internal/calc/rates.go`), saat dilimi varsayılanı Europe/Istanbul (`internal/calc/clock.go`); ikisi de ülkeye bağlanır.
  - Sayı ve tarih biçimi dilden gelir (CLDR).
- **Kurumlar:** banka, kredi birliği (credit union), dijital banka, kart çıkaran kuruluş ve aracı kurum.
  - Her kurumun adı, kısa adı, türü, desteklediği hesap türleri, ekstre ve hareket metinlerindeki takma adları ve popülerlik sırası tutulur.
  - Hesap eklerken önce ülkenin kurumları önerilir; listede olmayan elle yazılır.
  - Logo yok (marka izni); baş harfli renkli simge kullanılır.
- **Hesap alt türleri:**

  | Ülke | Alt türler |
  |---|---|
  | ABD | checking, savings, CD, 401(k), IRA, Roth IRA, HSA |
  | Kanada | chequing, savings, RRSP, TFSA, FHSA |
  | Almanya | Girokonto, Tagesgeld, Festgeld, Depot, Bausparvertrag |
  | Birleşik Krallık | current account, ISA, pension |
  | Türkiye | vadesiz, vadeli, KMH, BES, altın hesabı |
- **Kart ve borç kuralları:**
  - **Faiz girişi:** ABD, Kanada ve Avrupa'da yıllık oran (APR, effektiver Jahreszins), Türkiye'de aylık oran. Hesabı her ülkede sunucudaki aynı motor yapar.
  - **Asgari ödemenin varsayılanı ülke profilinden gelir, kullanıcı değiştirebilir.** ABD, Kanada ve Türkiye kuralları sunucuda uygulanıyor (27 Eylül; kullanıcı oran yazmadıysa, `api/internal/calc/market.go`). Tipik kurallar:
    - Türkiye: limite göre %20 ya da %40 (bugünkü varsayılan %20).
    - ABD: bakiyenin %1'i + faiz + ücretler; en az 25–40 $.
    - Kanada: bakiyenin %2–3'ü, en az 10 $.
    - Almanya: kartların çoğu her ay tamamen ödenir.
  - **Taksit:** Türkiye'de kart taksiti; ABD ve Avrupa'da "şimdi al, sonra öde" (Affirm, Klarna, Afterpay). İkisi de bugünkü taksit alanlarıyla gösterilir.
- **Kategoriler:** anahtarlar dünyada aynıdır, çünkü raporlar ve sohbet bunlara dayanır. Ülke profili varsayılan görünen kategorileri, sıralarını ve yerel satıcı kurallarını verir:
  - ABD: Walmart, Costco, Trader Joe's → market; Shell, Chevron → ulaşım; Venmo, Zelle → transfer.
  - Almanya: REWE, EDEKA, Aldi, Lidl → market; Deutsche Bahn → ulaşım.
  - Türkiye: Migros, BİM, A101, Şok → market.
  - ABD ve Avrupa için yeni anahtarlar gerekebilir: sigorta, seyahat, çocuk, evcil hayvan, kişisel bakım, bağış ve hediye, banka ücretleri. Her yeni anahtar Claude Design'da renk ve ikon ister.
- **Tekrarlayan ödeme ipuçları:** ülkenin bilinen abonelikleri ve faturaları. Örnekler:
  - ABD: Hulu, Con Edison, PG&E.
  - Kanada: Crave, Rogers, Hydro One.
  - Almanya: Rundfunkbeitrag, Stadtwerke.
  - Türkiye: İGDAŞ, Türk Telekom.
- **Destek kaynakları:** sohbetteki kriz ve borç metinleri ülkeye göre onaylı metinden gelir; model numara üretmez. Numaralar yayından önce kaynağından yeniden doğrulanır.
  - Kriz hattı: ABD ve Kanada 988; Birleşik Krallık Samaritans 116 123; Almanya TelefonSeelsorge 0800 111 0 111.
  - Borç danışma: ABD NFCC, Kanada Credit Counselling Canada, Almanya Schuldnerberatung, Birleşik Krallık StepChange.
- **Sonra gelecekler:**
  - Vergi profili (Faz 3).
  - Banka bağlantısı sağlayıcısı: ABD ve Kanada'da Plaid ya da benzeri; Avrupa'da PSD2 toplayıcıları (Tink, TrueLayer, GoCardless, Salt Edge); Türkiye'de lisanslı açık bankacılık sağlayıcıları.

## 3. Diller (öneri)
- **Kaynak dil İngilizce olur.**
  - Bugün geliştirme dili Türkçe (`developmentRegion = tr`), metinler koda gömülü ve String Catalog yok.
  - Metinler İngilizce kaynakla String Catalog'a taşınır. Bugünkü Türkçe metinler `tr` çevirisi olur; hiçbir metin kaybolmaz.
- **Sıra:**
  1. en (ABD; Kanada da İngilizceyi kullanır)
  2. fr (Kanada/Quebec ve Fransa; ayrı bir Kanada Fransızcası yalnızca gerektiği yerde)
  3. de, es, it, nl (ilk Avrupa dalgası)
  4. tr
  - Diğer Avrupa dilleri (pl, pt, sv, da, fi, nb, cs…) ikinci dalgada gelir. O ülkelerde uygulama İngilizce açılır ama bankalar yereldir.
- **Sunucu metinleri de aynı dillerde olur:**
  - Hatırlatmalar: bugün yalnızca Türkçe (`internal/reminder/text.go`).
  - Giriş kodu e-postası: bugün `lang="tr"` (`internal/sender/resend.go`).
  - Sohbet kotası mesajı.
  - Sohbet sistem talimatı İngilizce yazılır; model kullanıcının dilinde cevap verir.
- **Türkçe ek kuralları** (`internal/calc/tr/suffix.go`, `spec/turkish-suffix.json`) yalnızca Türkçe metinde kullanılır.
- **App Store sayfası** her dilde ayrı hazırlanır: ad, alt başlık, açıklama, anahtar kelimeler ve ekran görüntüleri.

## 4. Örnek veri (kurucu, 27 Eylül 2026: ilk yayın ABD, Kanada, Türkiye)
- İlk yayının üç pazarının her biri için bir örnek set var. Ekran görüntüleri ve testler bu setlerle çalışır.
  - Sürüm derlemesinde örnek veri yalnızca açılış argümanıyla açılır (`-ybDemoData`; launch-v1.md §5). "Örnek verilerle dene" seçimini yalnızca geliştirme derlemesi okur.
  - App Review, örnek verili bir inceleme hesabıyla gerçek modda çalışır. Hesabın verisi aynı setten `syncFinance` ile yazılabilir (demoexport'un yaptığı gibi).
  - **Türkiye (varsayılan):** `spec/mock-data.json` → `spec/mock-view.json`; TRY, Europe/Istanbul.
  - **ABD:** `spec/mock-data.us.json` → `spec/mock-view.us.json`; USD, America/New_York.
    - Hesaplar: Chase, Amex Gold, Capital One Quicksilver, Ally taşıt kredisi, Nelnet öğrenim kredisi ve Fidelity 401(k).
  - **Kanada:** `spec/mock-data.ca.json` → `spec/mock-view.ca.json`; CAD, America/Toronto.
    - Hesaplar: RBC, TD, CIBC Dividend Visa, TD Auto Finance ve Wealthsimple TFSA.
  - Üçü de aynı ana göredir: 26 Eylül 2026 12:00, setin saat diliminde. Setlerin hikâyesi `spec/README.md`'de.
- **Rakamları sunucu hesaplar.** `api/internal/calc/demoexport` her seti bellek deposuna yazar ve toplamları setin para biriminde hesaplar (`calc.Rates.In`). Görünüm GraphQL `financeView` yanıtıdır; telefon yalnızca gösterir.
- **Faiz:** hesap motoru aylık oranla çalışır (`monthlyInterestPercent`). ABD ve Kanada'da form yıllık oranı (APR) sorar (`annualInterestPercent`); hangisinin sorulacağını görünümdeki `marketRules.interestBasis` söyler. Sunucu aylığa çevirir: APR ÷ 12, 4 ondalığa yuvarlanır (%27,24 → 2,27; %20,99 → 1,7492). ABD ve Kanada setleri yıllık oranla yazılır.
- **Uygulama seti örnek veri modunda açılışta bir kez seçer** (`DemoMarket`):
  1. `-ybDemoMarket us|ca|tr` argümanı (ekran görüntüleri; `YB_DEMO_MARKET=us ios/scripts/snap.sh …`).
  2. Cihazın ilk dili Türkçeyse Türkiye.
     - Geçici kural: arayüz bugün yalnızca Türkçe ve TR ekran görüntüsü tabanı değişmemeli. İngilizce arayüz gelince kaldırılır.
  3. Cihaz bölgesi: US → ABD, CA → Kanada, TR → Türkiye, diğerleri ABD. Bölge yoksa ABD.
  - Gerçek modda (önizlemeler, uygulama içi testler, widget galerisi) örnek görünüm Türkiye setidir, bölgeden bağımsız.
- **App Store ülkesi (StoreKit `Storefront.current`) kullanılmıyor.**
  - Bu değer yalnızca async okunuyor, set ise ilk kareden önce gerekiyor.
  - Senkron `SKPaymentQueue.storefront` iOS 18'den beri kullanımdan kalktı.
  - Hesap ülkesi (bölüm 1) gelince örnek set de ona bağlanabilir.
- **Örnek modun saati ve para birimi setinkidir** (`WireFormat.timeZone`, `Fmt.defaultCurrency`).
  - Gerçek mod değişmedi: İstanbul ve TRY.
  - Gerçek modda sunucu tabanı `profile.baseCurrency`'ye bağlanınca `Fmt.defaultCurrency` da ona bağlanmalı.
- **Sayı biçimi henüz Türkçedir** (1.250,50 $). İngilizce arayüzle birlikte yerel biçime geçer ($1,250.50).
- **Örnek sohbetler:** `spec/demo-chat.{us,ca,tr}.json`, ekran görüntüleri için 3 tur.
  - İçerik: asistan bir hareket ekler, bu ayki yeme-içme harcamasını söyler ve borç planını simüle eder.
  - Rakamlar setin görünümüyle testte karşılaştırılır.

## 5. Canlı sunucunun yeri (öneri; kurucu kararı)
- Uygulama tamamen API'den çalıştığı için her ekran sunucuya gider; gecikme doğrudan hissedilir.
- **Öneri: canlı sunucu ABD'nin doğusunda** (Hetzner Ashburn, Virginia). Yaklaşık gecikmeler:
  - ABD ve Kanada: 10–40 ms.
  - Avrupa: 90–110 ms.
  - Türkiye: 130–150 ms.
- **AB bölgesi:** Avrupa kullanıcıları artınca Almanya'da ikinci bir bölge açılır; her kullanıcı ülkesine göre bir bölgeye bağlanır. Bunun için kullanıcı kaydına şimdiden `region` alanı konur.
- **Önceki plan:** "canlı sunucu Almanya'da" planı Türkiye birincil pazarken yapılmıştı; kurucu onaylarsa bu öneri onun yerine geçer.
- **Test sunucusu** Helsinki'de kalır.

## 6. Hukuk ve mağaza (yayından önce)
- **ABD:**
  - Gizlilik politikası; Kaliforniya CCPA/CPRA dahil eyalet yasalarına uygun olmalı.
  - "Finansal tavsiye değildir" metinleri.
- **Kanada:** PIPEDA; Quebec için Law 25 ve Fransızca.
- **AB ve Birleşik Krallık:**
  - GDPR. AB dışındaki bir şirket AB'de hizmet verirse bir AB temsilcisi atar (GDPR md. 27); Birleşik Krallık için ayrıca bir UK temsilcisi atanır.
  - App Store Connect'te DSA "tacir" (trader) beyanı gerekir. Adres, telefon ve e-posta AB mağaza sayfasında görünür; beyan yoksa uygulama AB'de yayınlanmaz.
  - AI Act md. 50 bildirimi uygulamada var ("Yapay zekayla konuşuyorsun").
- **Türkiye:** KVKK; yurt dışına aktarım için standart sözleşme ve Kurul'a bildirim.
- **Geliştirici hesabı:**
  - Bugün bireysel hesap (Apple Distribution: Mehmet Tursucu).
  - App Review, finans alanındaki uygulamaların şirket hesabından yayınlanmasını isteyebilir (kural 5.1.1(ix)); banka bağlantısı gelince bu risk büyür.
  - Yayından önce kuruluş hesabına geçiş (D-U-N-S numarasıyla) ve ABD'de şirket kurma birlikte değerlendirilir.
- **Fiyat:** App Store Connect'te fiyat eşitlemenin temel ülkesi ABD olur; diğer ülke fiyatları oradan türetilir. Fiyatları kurucu belirler.

## 7. İş kalemleri (kurucu "başla" deyince, paralel ekiplerle)
1. **iOS dil altyapısı:** İngilizce kaynak, String Catalog, yerel para, sayı ve tarih biçimi, izin metinleri (`InfoPlist`) ve widget'lar. Türkçe çeviri korunur.
2. **Sunucuda ülke ve dil:**
   - `FinanceProfile.country`, `locale` ve `region`.
   - Ülke varsayılanları: para birimi, saat dilimi, kart kuralları, faiz tabanı.
   - Kurum listesi sorgusu ve kategori kuralları.
   - Çok dilli hatırlatma, e-posta ve sohbet metinleri.
3. **Veri araştırması:** ülke başına banka listeleri, satıcı kuralları, abonelik ve fatura ipuçları ve destek kaynakları; her biri kaynaklı ve tarihli.
4. **Kurulum ve Ayarlar:** ülke onayı adımı, Ayarlar'da ülke satırı, hesap eklerken ülkenin bankaları.
5. **Örnek veri ve mağaza:** ABD örnek verisi, İngilizce App Store metinleri ve ekran görüntüleri.
6. **Tasarım (Claude Design):** yeni kategori renk ve ikonları, ülke adımı, İngilizce ekranlar.

## Açık sorular (kurucu)
- İlk Avrupa dil dalgası de, fr, es, it, nl olsun mu?
- Birleşik Krallık, İsviçre ve Norveç ilk Avrupa dalgasında mı?
- Yeni kategori anahtarları eklenecek mi: sigorta, seyahat, çocuk, evcil hayvan, kişisel bakım, bağış ve hediye, ücretler?
- Canlı sunucu nerede olacak: ABD doğusu (öneri), Almanya ya da baştan iki bölge?
- Şirket: Apple hesabı kuruluşa ne zaman geçer, ABD'de şirket kurulacak mı?
- Vergi şeffaflığında (Faz 3) ilk ülke ABD mi olur?
