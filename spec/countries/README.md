# spec/countries: ülke profilleri

Kurucu kararı (26 Eylül 2026, [`docs/decisions/markets-and-localization.md`](../../docs/decisions/markets-and-localization.md)): kullanıcı uygulamayı hangi ülkeden indirdiyse o ülkenin bankalarını, kategori kurallarını ve önerilerini görür. ABD'den indiren ABD bankalarını, Kanada'dan indiren Kanada bankalarını görür; Avrupa'daki her ülke kendi bankalarıyla gelir.

Ülkeye özgü her şey bu klasörde, tarihli ve kaynaklı durur. Kural koda gömülmez (docs/README.md › Ürün ilkeleri). Sunucu bu dosyaları okur; telefon yalnızca gösterir.

## Dosyalar

| Dosya | İçerik |
| --- | --- |
| `schema.json` | Profil biçimi (JSON Schema 2020-12). Katıdır: şemada olmayan alan hata verir. |
| `validate.mjs` | Doğrulayıcı (Node 20, bağımlılık yok). Eşleştirme normalizasyonunun başvuru kodu da buradadır (`normalize`). |
| `us.json`, `ca.json`, `gb.json`, `ie.json`, `tr.json` | ABD, Kanada, Birleşik Krallık, İrlanda, Türkiye (A grubu, bu belge). |
| `de.json`, `at.json`, `ch.json`, `fr.json`, `be.json`, `nl.json`, `lu.json`, `it.json`, `es.json`, `pt.json` | Batı Avrupa (B grubu); ayrıntı `notes-b.md`. |
| `se.json`, `no.json`, `dk.json`, `fi.json`, `is.json`, `pl.json`, `cz.json`, `sk.json`, `hu.json`, `ro.json`, `bg.json`, `hr.json`, `si.json`, `ee.json`, `lv.json`, `lt.json`, `gr.json`, `cy.json`, `mt.json` | Kuzey, Orta ve Doğu Avrupa (C grubu); ayrıntı `notes-c.md`. |

Bu klasör API'nindir. iOS'taki `SpecCoverageTests` yalnızca kökteki `spec/*.json` dosyalarına bakar, alt klasörlere bakmaz; buraya dosya eklemek iOS testlerini etkilemez.

## Doğrulama

```bash
node spec/countries/validate.mjs                    # klasördeki bütün profiller
node spec/countries/validate.mjs us.json tr.json    # yalnızca verilenler
```

- Her dosya için sayılar, hatalar ve uyarılar yazılır. Hata varsa çıkış kodu 1 olur.
- Şemaya ek olarak şunlar denetlenir:
  - dosya adı `country` ile aynı mı;
  - `id` önekleri (`us.`) doğru mu;
  - `id` ve `rank` tekil mi;
  - aynı normalize desen iki satıcıda var mı;
  - çıplak U+00A0, U+202F, U+2212 var mı (spec/README.md yazım kuralı);
  - `verified` ya da `asOf` gelecekte mi.
- Uyarılar çıkışı etkilemez: normalize edilmemiş desen, `floorCurrency` ile `currency` farkı, iki kurumda ortak takma ad, boşluklu `rank`.

## Ülke nereden gelir, API nasıl sunar (öneri)

1. **Ülke kaynağı:** App Store ülkesi, yani StoreKit `Storefront.current.countryCode`.
   - Bu değer **ISO 3166-1 alfa-3**'tür ("USA", "CAN", "GBR", "IRL", "TUR"; [Apple belgesi](https://developer.apple.com/documentation/storekit/storefront/countrycode)). Profil ve `FinanceProfile.country` alfa-2 kullanır; uygulama çevirir.
   - Storefront yoksa cihaz bölgesi (`Locale.current.region`), o da yoksa `US`.
2. **Kurulumda onay:** "Ülke: Amerika Birleşik Devletleri · Değiştir" satırı. Ayarlar'dan da değişir. Seçim `FinanceProfile.country` alanına yazılır.
3. **Sunucu:** API profilleri derlemeye gömer (`go:embed`) ve açılışta şemaya göre doğrular. Bozuk profil yayına çıkmaz.
4. **Telefona giden:**
   - Kurum önerileri: hesap eklerken seçilen hesap türüne göre (`kinds`) süzülür, `rank` sırasıyla gelir. Arama `name`, `aliases` ve `brands` içinde yapılır ("Bonus" yazan Garanti BBVA'yı bulur). Listede olmayan kurum elle yazılır.
   - Hesap alt türleri.
   - Kart varsayılanları: faiz tabanı (`interestBasis`), tipik oran, asgari ödeme kuralı ve yüzdesi.
   - Kategori sırası (`categoryOrder`), maaş sıklığı (`payFrequency`) ve tekrarlayan ödeme önerileri.
5. **Sunucuda kalan:**
   - Satıcı kuralları: ekstre, fiş ve sohbetten gelen hareketi sunucu sınıflandırır.
   - Destek hatları: sohbet kriz, borç ve kumar metnini bunlardan kurar. Model numara üretmez.
6. **Ülke değişince** yalnızca öneriler ve varsayılanlar değişir. Mevcut hesaplar, hareketler, oranlar ve `baseCurrency` olduğu gibi kalır; para birimi değişikliği ayrıca sorulur.
7. **Profili olmayan ülke:** kurum ve satıcı önerisi gelmez. Kart oranı APR olarak sorulur. Destek metni yalnızca genel yönlendirme verir (açık soru).
8. **Sürüm:** yanıt profilin `asOf` değerini taşır; telefon ETag ile önbelleğe alabilir.
9. **Kurum bağlantısı:** `Account.institution` bugün serbest metin. Kurum kimliğini (`us.chase`) saklamak için bir `institutionID` alanı gerekir; eşleştirme ve baş harfli simge buna dayanır.

## Eşleştirme

API ekstre satırına ve desene aynı normalizasyonu uygular (`validate.mjs` › `normalize`):

1. Unicode NFKD; birleşik işaretler silinir (é → E, Ş → S, İ → I).
2. Özel harfler: ß → SS, Ø → O, Æ → AE, Œ → OE, Ł → L, Đ/Ð → D, Þ → TH, ı → I.
3. Büyük harf.
4. Kesme işaretleri silinir: "McDonald's" → "MCDONALDS", "Sainsbury's" → "SAINSBURYS".
5. Harf ya da rakam olmayan her dizi tek boşluk olur, baştaki ve sondaki boşluk kırpılır. Latin dışı harfler (Yunan, Kiril) korunur; o ülkelerde yerel yazılı biçim `aliases` içine yazılır.

Eşleşme kuralları:
- Desen, normalize satırda **kelime sınırında** geçerse eşleşir: `" " + satır + " "` içinde `" " + desen + " "`. Düzenli ifade değildir.
- Birden çok desen tutarsa **en uzun** kazanır: "UBER EATS" "UBER"i, "COSTCO GAS" "COSTCO"yu yener. Eşit uzunlukta satırda önce gelen, o da eşitse dosyada önce gelen kazanır.
- Satırın bir de harf-rakam sınırlarına boşluk konmuş biçimi denenir: "MURPHY7369ATWAL" → "MURPHY 7369 ATWAL", "AMERICAN AIR0018304662045" → "AMERICAN AIR 0018304662045". Desenler bölünmez.
- Önce ayıklanır:
  - Bankanın tür kodları: İngiltere'de DD, SO, FPI/FPO, BGC, TFR; Lloyds grubunda ATM için LNK. Ayıklanmazsa "LNK TESCO" market harcaması sayılır.
  - `tags: ["processor"]` olan önekler (SQ, TST, PAYPAL, SUMUP, IYZICO…). Kalan metin yeniden eşleştirilir; hiçbir desene uymazsa işlemcinin kendi satırı kullanılır.
- Sıra: tür kodları ve işlemci önekleri ayıklanır → kullanıcının kendi düzeltmeleri → satıcı desenleri ile kurum takma adları birlikte, en uzun kazanır. Kurum takma adı kazanırsa satır o kuruma giden bir kart ödemesi ya da transferdir ("CHASE CREDIT CRD AUTOPAY").
- Yön tutardan gelir: satıcı kuralları çıkışları sınıflandırır. Aynı satıcıdan gelen giriş iadedir (ör. ABD'de "FRANCHISE TAX BD" hem ödeme hem iade satırıdır).
- Ortak markalı kart ödemeleri satıcıyla karışır: "ROGERS BANK MASTERCARD" telekom, "CANADIAN TIRE MASTERCARD" mağaza sanılır. Kart ödemesi ve transfer satırları (`transactionKind: "transfer"`) bu yüzden uzun ve özgül yazılır.
- Sarmalayıcı satırlar gerçek hizmeti gizler: APPLE.COM/BILL iCloud+, Apple Music ve her uygulama aboneliğini; "GOOGLE *" YouTube, Google One ve Play'i kapsar. Tutardan ayırt edilir ya da kullanıcıya sorulur.
- Dosyalardaki desenler zaten normalize yazılır; doğrulayıcı değilse uyarır.

Satıcı alanları:
- `transactionKind`: varsayılan `expense`. `transfer` harcama değildir (P2P, ATM, kendi hesabına, kart ödemesi). `income` maaş, yardım ve iadedir.
- `altCategories`: belirsiz satıcılar (Amazon, Costco, Target, eczane zincirleri). Uygulama sorar ya da kullanıcının düzeltmesinden öğrenir.
- `tags`: `gambling` (sohbet `support.gambling` metnini önerebilir), `bnpl`, `crypto`, `atm`, `processor`.

## Güncelleme politikası

- **Tarih:** her profil `asOf` taşır; araştırmanın yapıldığı gündür (bu beş profil için 26 Eylül 2026).
- **Kaynak:** her kurum, kart kuralı ve kredi notu kaynak URL'si taşır. Kaynaksız satır eklenmez. Doğrulanamayan kısım notta "not verified" diye yazılır.
- **Destek hatları:**
  - Her girişte `verified` (numaranın resmi sayfada görüldüğü gün) ve `source` (o sayfa) vardır.
  - Numara kaynağında görülmeden yazılmaz. Doğrulanamayan hat dosyaya girmez, aşağıda "Açık sorular"da durur.
  - Her App Store yayınından önce ve en geç 6 ayda bir hepsi yeniden doğrulanır. Sayfanın nereye yönlendiğine de bakılır: eski bir yardım hattı alan adı kumar sitesine yönlenebilir (B grubu, `aide-aux-joueurs.be`).
- **Periyodik gözden geçirme (6 ayda bir):** kurumlar (birleşme, ad değişikliği, lisans), satıcılar (kapanan zincirler), kart istatistikleri (ABD Fed G.19 çeyreklik; İngiltere Bank of England aylık; İrlanda Central Bank aylık).
- **Olaya bağlı güncelleme:**
  - Türkiye: TCMB azami kart faizlerini her ayın sondan beşinci iş gününde bir sonraki ay için yayımlar; her ay kontrol edilir. BDDK asgari ödeme, taksit ve vade kararları yılda birkaç kez değişir.
  - Düzenleyici değişiklikleri (İngiltere BNPL düzenlemesi, Québec asgari ödeme kuralı, İtalya çeyreklik tefecilik eşikleri).
  - Birleşmeler ve kapanışlar. Açık olanlar aşağıda "Yeniden kontrol edilecek kurum değişiklikleri"nde.
- **Değişiklik yolu:** dosya ve `asOf` güncellenir, `validate.mjs` çalışır. Commit mesajı neyin neden değiştiğini ve kaynağı yazar.
- **Kimlikler:**
  - `id` bir kez verilince başka kuruma verilmez.
  - Birleşen ya da kapanan kurum hemen silinmez; eski adı ekstrelerde bir süre görünür. Takma adları alıcı kuruma taşınır ve `note` yazılır. Kapanan satıcı zinciri, yeni satır üretmediği anda çıkarılır (Kanada'da Hudson's Bay, ABD'de Rite Aid).

## Kategori anahtarları

`category` uygulamanın bugünkü anahtarlarından biridir (`api/graph/schema/finance.graphqls` › `CategoryKey`). Üç grup aynı politikayı uygular:

| Anahtar | Ne girer |
| --- | --- |
| `market` | Süpermarket, indirim marketi, bakkal ve market zinciri, drogeri (dm, Rossmann), hipermarket ve toptan kulüp (`altCategories: ["shopping"]`), market teslimatı (Instacart, Getir), alkol satıcısı ve devlet alkol tekeli (LCBO, SAQ, Systembolaget) |
| `food` | Restoran, kafe, fast food, yemek teslimatı (DoorDash, Deliveroo, Yemeksepeti) |
| `transport` | Toplu taşıma, tren, şehir içi vapur ve feribot, taksi ve yolculuk uygulaması, araç paylaşımı, otopark, köprü ve otoyol, araç muayenesi |
| `home` | Kira, site aidatı (HOA, service charge), yapı market, mobilya, ev eşyası; konut kredisi ödemesi (kredi hesap olarak izleniyorsa transferdir) |
| `bills` | Elektrik, doğalgaz, su, telefon, internet, yayın ücreti (TV Licence, Rundfunkbeitrag), çöp toplama (İrlanda), iCloud, Google One, Microsoft 365 |
| `health` | Eczane, doktor, hastane, laboratuvar, diş, göz, spor salonu |
| `shopping` | Giyim, elektronik, mağaza, pazar yeri (Amazon, `altCategories` ile), BNPL satırları (`tags: ["bnpl"]`) |
| `entertainment` | Dizi ve müzik aboneliği, sinema, etkinlik, oyun, uygulama mağazası satırları (`altCategories: ["bills"]`), kumar ve piyango (`tags: ["gambling"]`) |
| `education` | Okul, üniversite harcı, kurs, eğitim uygulaması, kitapçı (`altCategories: ["shopping"]`; uygulamadaki "kitap" anahtar kelimesiyle aynı) |
| `other` | Yukarıdakilere uymayan; önerilen anahtarı olan satırlar; transferler, ATM ve işlemci önekleri |
| `income` | Maaş, sosyal yardım, vergi iadesi, mevduat faizi (`transactionKind: "income"`) |

## Önerilen yeni kategoriler

Daha iyi bir anahtar gerektiğinde satır `"category": "other", "proposedCategory": "<anahtar>"` olarak yazılır. Anahtar kabul edilene kadar API aşağıdaki yedek anahtarı kullanabilir; böylece bugünkü sınıflandırma "other"a düşmez. Her yeni anahtar Claude Design'da renk ve ikon ister.

Kullanım sayıları satıcı/tekrarlayan satır sayısıdır. A = US, CA, GB, IE, TR (bu belge); B = 10 Batı Avrupa ülkesi (`notes-b.md`); C = 19 Kuzey, Orta ve Doğu Avrupa ülkesi (`notes-c.md`). Toplam 34 profil.

| Anahtar | Ne girer | Bugünkü yedek | US | CA | GB | IE | TR | A | B | C | Toplam |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `insurance` | Sigorta şirketleri, sağlık sigortası primleri, DASK, trafik sigortası | `bills` | 4/9 | 7/4 | 9/7 | 11/7 | 11/7 | 42/34 | 104/36 | 69/35 | **320** |
| `fuel` | Akaryakıt istasyonları, EV şarj | `transport` | 20/0 | 11/0 | 8/0 | 6/0 | 10/0 | 55/0 | 58/0 | 81/0 | **194** |
| `travel` | Havayolu, otel, konaklama, seyahat sitesi, araç kiralama, uzun yol feribotu | `transport` (havayolu, kiralama), `other` (otel) | 11/0 | 5/0 | 8/0 | 6/0 | 7/0 | 37/0 | 61/0 | 74/0 | **172** |
| `taxes` | Vergi dairesi, emlak ve araç vergisi, council tax, trafik cezası | `bills` | 2/3 | 5/4 | 3/4 | 3/3 | 5/3 | 18/17 | 26/30 | 25/26 | **142** |
| `giftsDonations` | Bağış kuruluşları, bağış platformları | `other` | 2/0 | 1/0 | 3/0 | 3/0 | 5/1 | 14/1 | 38/1 | 13/0 | **67** |
| `kids` | Kreş ve çocuk bakımı, oyuncak ve bebek mağazası | `shopping` (oyuncak), `education` (kreş) | 0/0 | 1/1 | 2/1 | 1/1 | 2/1 | 6/4 | 18/8 | 7/19 | **62** |
| `personalCare` | Kuaför, berber, kozmetik ve güzellik zincirleri | `shopping` | 3/0 | 1/0 | 2/0 | 0/0 | 5/0 | 11/0 | 25/0 | 10/0 | **46** |
| `savings` | Otomatik birikim uygulamaları, BES ve emeklilik katkısı, yatırım hesabına aktarım | `other` (transfer) | 1/0 | 1/2 | 2/0 | 1/2 | 1/1 | 6/5 | 0/18 | 0/14 | **43** |
| `pets` | Evcil hayvan mağazası, veteriner | `shopping` | 3/0 | 3/0 | 2/0 | 3/0 | 2/0 | 13/0 | 19/0 | 9/0 | **41** |
| `fees` | Banka ve kart ücretleri, faiz satırları, kart damga vergisi (İrlanda) | `other` | 2/0 | 4/0 | 3/0 | 2/0 | 6/1 | 17/1 | 0/0 | 0/0 | **18** |

Okuma:
- **Sigorta** en güçlü aday. ABD'de sağlık ve oto primleri, Avrupa'da doğrudan ödenen sağlık sigortası (Krankenkasse, zorgverzekering, mutuelle), Türkiye'de DASK, trafik sigortası ve kasko.
- **Akaryakıt** ve **seyahat** satıcı sayısında büyük. Bugün `transport` yedeği işi büyük ölçüde görür; ayrı anahtar bütçede "ulaşım" ile "yakıt"ı ayırmak içindir.
- **Vergiler** tekrarlayan ödemelerde öne çıkıyor: İngiltere council tax, ABD tahmini vergi ve emlak vergisi, Türkiye MTV ve emlak vergisi.
- **Çocuk** C grubunda tekrarlayan ödemelerde öne çıkıyor (kreş ücretleri).
- **Ücretler** B ve C gruplarında hiç kullanılmadı, çünkü banka ücret satırlarının yazımı doğrulanamadı. A grubunda satırlar ülke metinleriyle yazıldı ("MONTHLY SERVICE FEE", "KART AIDATI", "GOVT STAMP DUTY").

## Kredi türleri sözlüğü

`loans.commonTypes` ve `loans.details[].type` camelCase anahtar alır:

| Anahtar | Anlamı |
| --- | --- |
| `mortgage` | Konut kredisi |
| `auto` | Taşıt kredisi, HP ve PCP |
| `student` | Öğrenim kredisi |
| `personal` | İhtiyaç (tüketici) kredisi, kredi birliği kredisi |
| `heloc` | Konut teminatlı açık kredi hattı (ABD, Kanada) |
| `overdraft` | Hesaba bağlı ek hesap (KMH, arranged overdraft, Dispo) |
| `lineOfCredit` | Teminatsız açık kredi hattı |
| `cardInstallment` | Kart taksiti ya da kart taksit planı |
| `bnpl` | Şimdi al sonra öde |
| `payday` | Maaş günü kredisi, tefeci benzeri kısa vadeli kredi |
| `business` | Ticari kredi |
| `leasing` | Araç kiralama/leasing (DE, CH, IT, FR, NL) |
| `salaryAssignment` | Maaştan kesintili kredi (İtalya, cessione del quinto) |
| `housingSavings` | Konut tasarruf sözleşmesi ve ona bağlı kredi (CZ stavební spoření, SK stavebné sporenie, HR stambena štednja) |

## İsteğe bağlı uzantılar

Üzerinde anlaşılan biçime eklenen alanlar. Hepsi isteğe bağlıdır; ayrıntı `schema.json` açıklamalarındadır.

| Yer | Alan | Ne için |
| --- | --- | --- |
| kök | `$schema` | Editör desteği: `"./schema.json"` |
| kök | `timeZone` | Cihaz saat dilimi vermezse varsayılan IANA bölgesi (bugün sunucu varsayılanı Europe/Istanbul) |
| kök | `payFrequency` (`common`, `extraPayments`, `note`, `sources`) | Maaşın olağan sıklığı ve 13./14. maaş gibi ek ödemelerin geldiği aylar; gelir eklerken varsayılan |
| kök | `categoryOrder` | Ülkeye göre kategori sırası (önerilen anahtarlar dahil; API desteklemediğini atlar) |
| `name` | dil anahtarları | `en`, `local` dışında `tr`, `fr`, `es`, `ga`, `cy`… |
| kurum | `type: "pensionProvider"` | Emeklilik şirketi ya da emeklilik planı yöneticisi (BES şirketleri, PRSA sağlayıcıları, Empower, Nest) |
| kurum | `kinds: []` | Yalnızca transfer ağları (Zelle, Interac e-Transfer, Zippay); hesap sağlayıcı değildir, eşleştirme içindir |
| kurum | `brands` | Kart programı ve ürün adları (Bonus, Maximum, World); yalnızca aramada kullanılır, çoğu sıradan kelime olduğu için ekstre eşleştirmesinde kullanılmaz |
| kurum | `group`, `regions`, `note` | Bağlı olduğu grup, bölgesel kurumun eyaleti/ili (ISO 3166-2), birleşme ve ad değişikliği notu |
| alt tür | `taxAdvantaged`, `sources` | Vergi avantajlı hesap (401(k), TFSA, ISA, BES) ve kaynak |
| kart | `defaultRatePercent` | Oran alanını dolduracak tipik oran (`interestBasis` biriminde) |
| kart | `minimumPayment.plusInterestAndFees` | Asgari = yüzde × bakiye **artı** o ayın faizi ve ücretleri (ABD, İngiltere) |
| kart | `minimumPayment.flatEquivalentPercent` | Tek yüzdeyle çalışan motor için yaklaşık eşdeğer |
| kart | `minimumPayment.tierBasis`, `tiers` | Limite ya da bakiyeye göre dilimli yüzde (Türkiye) |
| kart | `minimumPayment.regional` | Eyalet kuralı (Québec) |
| kart | `rateCaps` (`tiers[].product` dahil) | Düzenleyicinin azami oranları: TCMB bakiye dilimleri, Kanada suç faizi tavanı, İtalya ürün bazlı eşikler |
| kart | `notes` | Kartlara özgü diğer kurallar |
| kredi | `details[]` (`appFit`: fits, partial, missing) | Kredi türünün nasıl ödendiği ve bugünkü kredi modeline uyup uymadığı |
| satıcı | `aliases`, `altCategories`, `transactionKind`, `regions`, `tags` | Bkz. "Eşleştirme" |
| tekrarlayan | `pattern`, `frequency`, `regions` | Ekstre metni, olağan sıklık, bölge |
| sıklık | `fourWeekly`, `bimonthly` ve diğerleri | `weekly`, `biweekly` (iki haftada bir), `fourWeekly` (dört haftada bir, yılda 13), `semimonthly` (ayda iki), `monthly`, `bimonthly` (iki ayda bir), `quarterly`, `semiannual`, `yearly`, `irregular`. Uygulama weekly, biweekly, semimonthly, monthly ve yearly destekler (27 Eylül 2026) |
| destek | `channels`, `hours`, `free`, `languages`, `regions` | Kanal, saatler, ücretsiz mi, diller, bölge |
| destek | ek diziler | `crisis`, `debt`, `gambling` dışında aynı biçimde diziler: Türkiye'de `consumer` (şikâyet kanalları) ve `violence` (Alo 183) |

## A grubu sayıları

| Ülke | Kurum | Alt tür | Satıcı | Tekrarlayan | Destek (kriz/borç/kumar/diğer) |
| --- | --- | --- | --- | --- | --- |
| US | 50 (31 banka, kredi birliği, dijital banka ve kart şirketi; 8 aracı kurum, 5 BNPL, 5 cüzdan, 1 emeklilik) | 21 | 181 | 73 | 3 / 2 / 2 |
| CA | 35 (26 banka, Desjardins, kredi birliği, dijital banka ve kart şirketi; 3 aracı kurum, 4 BNPL, 2 cüzdan) | 15 | 153 | 59 | 3 / 2 / 9 |
| GB | 44 (33 banka, yapı kooperatifi, dijital banka, kart şirketi ve NS&I; 6 aracı kurum, 2 BNPL, 1 cüzdan, 2 emeklilik) | 17 | 167 | 57 | 4 / 6 / 3 |
| IE | 28 (13 banka, kredi birliği, An Post ve devlet tasarrufu; 5 aracı kurum, 5 emeklilik, 3 cüzdan, 2 BNPL) | 23 | 120 | 54 | 5 / 2 / 4 |
| TR | 49 (32 banka ve dijital banka, 9'u katılım bankası; 7 aracı kurum ve kripto platformu, 5 BES şirketi, 5 e-para kuruluşu) | 19 | 194 | 58 | 1 / 0 / 1 / 4 |

- Satıcı sayıları istenen 60–120 aralığının üstünde (IE hariç). Fazlası ayrı ve yaygın zincirler ile yardımcı kurallardır (maaş, transfer, ücret, işlemci önekleri); gerekirse bölgesel zincirlerden kırpılır.
- Kurumların `rank` değeri resmi sıralama değildir: mevduat ve aktif büyüklüğü, müşteri sayısı ve tüketici erişimi harmanlanır. Yöntem her dosyanın `notes` alanındadır.

## Ürünü etkileyen bulgular

### Kartlar
1. **Faiz tabanı:** ABD, Kanada, İngiltere ve İrlanda APR ile, Türkiye aylık oranla konuşur. Hesap motoru aylık oranla çalışır (`monthlyInterestPercent`); 27 Eylül 2026'dan beri form ABD ve Kanada'da APR alır (`annualInterestPercent`, aylık = APR ÷ 12, 4 ondalık; `api/internal/calc/market.go`), İngiltere ve İrlanda'nın efektif APR'si henüz ayrı çevrilmiyor. Dönüşüm ülkeye göre değişir:
   - ABD ve Kanada'da kart APR'si nominaldir: aylık = APR/12 (ABD'de faiz günlük APR/365 işler). ABD ortalaması 2026 ikinci çeyrekte faiz ödenen hesaplarda %22,15 (Fed G.19).
   - İngiltere ve İrlanda'da APR ücretleri de içeren efektif yıllık orandır: aylık = (1+APR)^(1/12) − 1. İrlanda'da APR yıllık 30 € kart damga vergisini de içerir: Bank of Ireland Classic'te faiz %16,12, APR %22,1.
2. **Asgari ödeme:** bugünkü motor "bakiye × tek yüzde, varsayılan %20" (Türkiye kuralı). Diğer ülkelerde %20 çok yüksektir:
   - **ABD:** taban tutar ya da bakiyenin %1'i + o ayın faizi + ücretler, hangisi büyükse. Taban Chase ve Bank of America'da 35 $, Citi'de 41 $. Tek yüzdeyle yaklaşık %2,85.
   - **Kanada:** 10 $ + faiz ve ücretler, ya da 10 $ ile bakiyenin %3'ünden büyüğü (FCAC). Québec'te 1 Ağustos 2025'ten beri bütün kartlarda en az %5.
   - **İngiltere:** 5 £ (bazı kartlarda 25 £) taban; faiz + ücretler + bakiyenin %1'i, ya da bazı kartlarda %2,25–4,25. FCA kalıcı borç kuralları: 18 ayda uyarı, 27 ayda yeniden, 36 ayda 3–4 yıllık geri ödeme teklifi ya da kartın askıya alınması.
   - **İrlanda:** yasal formül yok; AIB %3 ya da 6,35 €, Bank of Ireland %2,5.
   - **Türkiye:** yüzde kart **limitine** göre: limit 50.000 TL'ye kadar %20, üstü %40 (BDDK 10970). Faiz tavanı ise **bakiyeye** göre (TCMB, 1 Ocak 2026'dan beri): 30.000 TL altı aylık %3,25, 30.000–180.000 TL %3,75, üstü %4,25; gecikme +0,30 puan. Tavanlara KKDF (%15) ve BSMV (%15) eklenir; gerçek maliyet yaklaşık 1,3 katı. 2027 başına kadar limitler gelire göre yeniden hizalanıyor, daha çok kart %20 dilimine düşecek.
   - **Batı Avrupa'nın çoğu, ayrıca DK, HR, IS ve SI:** kartlar ay sonunda tamamen ödenir (charge ya da ertelenmiş borç kartı; `defaultPercent` "100").
   - **Öneri:** asgari ödeme motoru formülü profilden alsın: `defaultPercent`, `plusInterestAndFees`, `floor`, `tiers` (limit dilimi), `regional`.
   - **Uygulandı (27 Eylül 2026, ABD, Kanada, Türkiye):** kullanıcı oran yazmadıysa sunucu ülkenin kuralını uygular (`api/internal/calc/market.go`; değerler bu profillerle testte karşılaştırılır): ABD en az 35 $ ya da %1 + o ayın faizi, Kanada en az 10 $ ya da %3, Türkiye limit 50.000 TL'ye kadar %20, üstü %40. Québec'in %5'i (`regional`) bölge bilgisi gelince eklenir.
3. **Karta bağlı alt bakiyeler** modelde yok: ABD'de charge kart (Amex, her ay tamamı), mağaza kartlarında ertelenmiş faiz (deferred interest), kart taksit planları (My Chase Plan, Citi Flex, Amex Plan It, CIBC Pace It), İngiltere'de 0% promosyon bakiyeleri.

### Gelir ve tekrarlayan ödemeler
4. **Maaş sıklığı:** ABD'de işyerlerinin %43'ü iki haftada bir, %27'si haftalık, %19,8'i ayda iki kez, %10,3'ü aylık öder (BLS). Kanada'da iki haftalık yaygın. İngiltere'de dört haftalık bordro var; Child Benefit ve devlet emekli aylığı dört haftada bir gelir. `biweekly` ve `semimonthly` 27 Eylül 2026'da eklendi (kural: `docs/decisions/server-calculations.md` › Düzenli kurallar); `fourWeekly` eksik. Batı Avrupa'da 13. ve 14. maaşlar var (`payFrequency.extraPayments`).
5. **Faturalar ayda bir gelmiyor:**
   - İki ayda bir: Hydro-Québec, BC Hydro, İrlanda'da enerji.
   - Üç ayda bir: ABD tahmini vergi; ödeme günleri arası 2, 3 ve 4 ay.
   - Yılda iki kez: Türkiye'de MTV (Ocak, Temmuz) ve emlak vergisi (Mayıs, Kasım); İngiltere Self Assessment (31 Ocak, 31 Temmuz); ABD emlak vergisi ve 6 aylık oto sigortası.
   - İngiltere council tax varsayılan olarak 10 aylık taksittir.
   - Düzensiz: İrlanda'da çöp toplama (kaldırma ya da ağırlık başına), otoyol hesabı yüklemeleri.
6. **BNPL "Pay in 4"** iki haftada bir ödenir; bugünkü tekrarlara uymuyor.

### Krediler
7. **Döner krediler** (Türkiye KMH, Kanada line of credit ve HELOC, ABD HELOC, İngiltere ve İrlanda overdraft) sabit taksitli kredi modeline uymuyor. Profillerde `loan` türünde listelendi, ama kart motoruna (limit + aylık oran + faiz kadar asgari) daha yakınlar. Ayrı bir "creditLine" türü önerilir.
8. **Öğrenim kredileri gelire bağlı:**
   - ABD federal kredisi: 1 Temmuz 2026'dan itibaren yeni borçlular için Repayment Assistance Plan; ödeme brüt gelirin %1–10'u, bakmakla yükümlü kişi başına 50 $ az; 30 yılda kalan silinir. Erteleme ve af var.
   - İngiltere: eşiği aşan gelirin %9'u (lisansüstü %6) maaştan kesilir, 25–40 yılda silinir; banka hesabında görünmez.
   - Kanada federal kısmı ve Türkiye KYK faizsiz; İrlanda'da devlet öğrenim kredisi yok.
   Sabit taksit modeli bunları gösteremez.
9. **Konut kredisi:**
   - ABD'de aylık ödeme escrow (emlak vergisi ve sigorta) içerir ve sabit faizde bile değişir; ARM'lerde faiz sıfırlanır.
   - Kanada'da 5 yıllık dönem + yenileme, hızlandırılmış iki haftalık ödeme.
   - İngiltere ve İrlanda'da 2–5 yıl sabit, sonra değişken faiz.
   - Türkiye'de sabit taksit, modele uyuyor.
10. **Araç finansmanı:** İngiltere ve İrlanda'da PCP sonunda isteğe bağlı balon ödeme var; kredi modeline "son ödeme" alanı gerekir.
11. **Türkiye:** faize KKDF %15 + BSMV %15 eklenir (konut kredisi hariç). Kart taksiti market, akaryakıt, yemek, telekom, kozmetik ve yurt dışı harcamada yasak; diğerlerinde çoğunlukla en çok 12 ay (sektöre göre 3 ile 18 ay arası). İhtiyaç kredisi vadesi tutara göre 36, 24 ya da 12 ay.
12. **Tavanlar:** Kanada'da 1 Ocak 2025'ten beri yıllık %35 suç faizi tavanı, payday için 100 $ başına 14 $. ABD'de payday tek seferlik geri ödenir (yaklaşık %391 APR), İngiltere'de günlük %0,8 tavanı var.

### Takvim, yerel ayar ve kurumlar
13. **Hafta başlangıcı:** ABD, Kanada, İzlanda ve Malta'da pazar (CLDR); diğer profillerde pazartesi. 27 Eylül 2026'dan beri sunucunun haftası ülkeden gelir (ABD ve Kanada pazar, diğerleri pazartesi; `api/internal/calc/market.go`): haftalık özet bildirimi ve sohbetin haftası. Haftalık rapor son 7 gündür.
14. **Storefront alfa-3** döner, profil alfa-2 kullanır (yukarıda).
15. **Sunucu varsayılanları** TRY ve Europe/Istanbul; profildeki `currency` ve `timeZone` kullanılmalı.
16. **Ödeme ağları harcama değildir:** Zelle, Venmo, Cash App, Interac e-Transfer, FAST/EFT/havale, Zippay transferdir. ABD'de ve Kanada'da kira da çoğu zaman bu yollarla ödenir.
17. **Türkiye destek hatları:** resmi bir ulusal intihar ya da kriz hattı ve ücretsiz borç danışma hattı bulunamadı. Kriz metni 112'ye, kumar metni YEDAM 115'e yönlendirir. Borç için yalnızca şikâyet kanalları var (`consumer`: Alo 175, BDDK, TCMB).
18. **ABD kumar hattı değişti:** NCPG 29 Ocak 2026'dan beri 1-800-MY-RESET kullanıyor (1-800-522-4700 de çalışıyor). 1-800-GAMBLER artık New Jersey'deki CCGNJ'nindir; reklamlarda hâlâ geçtiği için ikinci satırda duruyor.
19. **Kanada'da kumar hatları eyalet bazlı**, `regions` ile seçilir.

## Açık sorular

### Kurucu kararı gerekenler
1. Hangi yeni kategori anahtarları eklenecek? 34 profildeki kullanıma göre sıra: insurance, fuel, travel, taxes, giftsDonations, kids, personalCare, savings, pets, fees.
2. Döner krediler için ayrı hesap türü ("creditLine") açılsın mı, yoksa kart motoru mu kullanılsın?
3. ABD ve Kanada APR girişi ve ABD, Kanada, Türkiye asgari ödeme kuralları geldi (27 Eylül 2026). Efektif APR dönüşümü (İngiltere, İrlanda) ve eyalet kuralı (Québec %5) ne zaman gelecek?
4. `biweekly` ve `semimonthly` eklendi; diğer tekrar sıklıkları (`fourWeekly`, `bimonthly`, `quarterly`, `semiannual`) eklensin mi?
5. Haftanın ilk günü ülkeye göre oldu (27 Eylül 2026: ABD ve Kanada pazar). İzlanda ve Malta profilleri bağlanınca onlar da pazar başlar.
6. Gelire bağlı öğrenim kredileri ve escrow'lu konut kredisi nasıl gösterilecek?
7. Satıcı listeleri 60–120 hedefinin üstünde; kırpılsın mı?
8. Profili olmayan ülkede kullanıcı ne görecek?
9. `Account.institutionID` alanı eklensin mi?

### Doğrulanamayan destek hatları (dosyalarda yok)
- **US:** HUD konut danışma hattı (hud.gov bu ağdan açılmadı). NFCC ana sayfasındaki 877-360-6322 ve 833-746-7578 numaraları yazılmadı; iletişim sayfasındaki (800) 388-2227 kullanıldı.
- **CA:**
  - New Brunswick, Prince Edward Island ve bölgelerin kumar hatları.
  - Alberta Addiction Helpline 1-866-332-2322 (siteler bağlantıyı reddetti; Alberta'nın 2026 sayfası 211'e yönlendiriyor).
  - Québec 1-866-APPELLE kriz hattı.
- **GB:**
  - MoneyHelper (site insan doğrulaması istiyor; başka resmi sayfa açılmadı).
  - NHS 111 Galler, NHS 24 İskoçya.
  - Citizens Advice İskoçya Adviceline numarası.
- **IE:** GRAI ulusal kumar dışlama kaydı henüz başlamadı. Text About It anahtar kelimesi: kendi sitesi TALK, HSE sayfaları HELLO diyor; TALK yazıldı.
- **TR:** Sağlık Bakanlığı psikolojik destek sayfası okunamadı; ulusal intihar hattı doğrulanmadı.
- **B grubu:** listesi `notes-b.md` › "Unverified or omitted" (FR SOS Amitié, IT Telefono Verde, ES Teléfono de la Esperanza, NL OpenOverGokken, BE 106/107, PT SNS 24 ve diğerleri).
- **C grubu** (ayrıntı `notes-c.md`):
  - Dosyaya girmeyenler: PL 116 123 (alan adında barındırma sayfası çıkıyor), SK Nezábudka, RO Telefonul Sufletului (alan adı çözülmüyor), LV ve CY 116 111, GR 10306 (Bakanlık yalnızca salgın dönemi hattı olarak listeliyor).
  - GR 1018 dosyada, ama saatleri doğrulanmadı.
  - Borç danışma hattı doğrulanamayan ülkeler: RO, BG, HR, SI, EE, LV, LT, GR, CY, MT.
  - Kumar yardım hattı doğrulanamayan ülkeler: CZ, SK, HU, BG, HR, SI, EE, LV, LT, GR.

### Doğrulanamayan veri (dosyada, notta işaretli)
- **Ekstre biçimleri** gerçek ekstrelerle karşılaştırılmadı:
  - ABD kart ödeme satırları (CHASE CREDIT CRD EPAY, DISCOVER E-PAYMENT, APPLECARD GSBANK).
  - Kanada gelir satırları (CANADA RIT, GST, CCB, CPP/OAS, EI) ve Interac yazımları.
  - İngiltere'de Chip, Plum ve PAYPAL PPWDL satırları.
  - İrlanda maaş, Sosyal Koruma, Revenue ve banka ücreti satırları.
  - Türkiye'de Martı ve File satırları.
- **Kart ve kredi koşulları:**
  - ABD: Capital One asgari ödeme tabanı ve Amex Plan It koşulları.
  - İrlanda: PTSB ve Avant Money asgari ödeme koşulları.
  - Türkiye: VakıfBank ve DenizBank kart programı adları.
- **Yasal adlar:**
  - Bazı kurumların yasal adı boş bırakıldı: Current, Sezzle, Wealthsimple, KOHO, Questrade, DEGIRO, Hepsipay, Paribu, BtcTurk.
  - İrlanda'da Aviva Life, Trading 212 ve eToro yasal adları resmi kayıttan değil, siteden ya da genel bilgiden alındı.
- **Sıralamalar:** Türkiye banka sıralaması 2025–2026 aktif verisiyle yeniden çekilmedi; BES şirketlerinin sırası doğrulanmadı.

### Yeniden kontrol edilecek kurum değişiklikleri
- **US:**
  - Discover kartları Capital One sistemlerine 27 Temmuz 2026'dan 2027 başına kadar dalgalarla taşınıyor.
  - Apple Card, 7 Ocak 2026 anlaşmasıyla yaklaşık 24 ayda Goldman Sachs'tan Chase'e geçiyor.
  - Chime, Stride Bank'ı alıyor (kapanış 2027'nin ilk yarısı).
- **CA:** Laurentian Bank, Fairstone ve National Bank arasında bölünüyor (kapanış 1 Kasım 2026 bekleniyor). KOHO'nun banka lisansı henüz yok.
- **GB:**
  - The Co-operative Bank Coventry Building Society'ye geçiyor (1 Ocak 2027 planı).
  - Revolut müşterileri e-para şirketinden Revolut Bank UK'e taşınıyor.
  - Hargreaves Lansdown, Freetrade ve interactive investor sahiplikleri yeniden doğrulanmadı.
- **IE:** PTSB BAWAG'a satılıyor (2026 son çeyrek ya da 2027 ilk çeyrek). Pepper Advantage, Dilosk'u (ICS Mortgages) alıyor.
- **TR:**
  - Papara TMSF'den Emlak Katılım'a satıldı (Nisan 2026); hizmet durumunu yeniden kontrol et.
  - Param için Eylül 2026'da TMSF kayyımı atandı.
  - A101, CarrefourSA'yı devralıyor.
