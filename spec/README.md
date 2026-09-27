# spec: ortak davranış fikstürleri

Bu klasördeki JSON dosyaları yabidi'nin platformdan bağımsız kurallarını örneklerle sabitler. iOS, Android ve Go API aynı dosyaları okur ve hepsini geçmek zorundadır. Bir kural değişecekse önce fikstür değişir, sonra üç taraf.

## Dosyalar

| Dosya | Ne sabitler | iOS karşılığı |
| --- | --- | --- |
| `format.json` | Para, sayı, yüzde ve tarih biçimleri; uygulama saati (26 Eylül 2026, İstanbul) | `Fmt`, `AppClock` |
| `debt-plan.json` | Borç kapatma simülasyonu: mock borçlarla 7.500 ₺/ay çığ ve kartopu, elle kontrol edilebilir küçük durumlar | `DebtPlanner.simulate` |
| `budget-thresholds.json` | Bütçe durumu: normal, %80 uyarı, aşım, sabit gider ödendi | `BudgetState.classify` |
| `due-badges.json` | Son ödeme rozeti: ton, metin, sembol; 30 ve 7 günlük pencereler | `DueRule` |
| `amount-parse.json` | Kullanıcının yazdığı tutarı çözme ve yazarken biçimleme (TR klavye). Yalnızca istemciler (iOS, Android) için; API kanonik ondalık metin (`"1250.00"`) alır ve bu fikstüre tabi değildir | `AmountParser` |
| `turkish-suffix.json` | Türkçe ekler: iyelik, bulunma, ayrılma, yönelme, -ki, de/da | `TurkishSuffix` |
| `chart-axis.json` | Grafik ekseni etiketi ve yuvarlak adım | `ChartAxis` |
| `mock-data.json` | MockData'nın JSON dışa aktarımı; modellerin Codable biçimi | `MockData`, modeller |
| `mock-view.json` | Türkiye örnek veri modunun görünümü; sunucu `mock-data.json`'dan hesaplar | `FinanceView.demoFile` |
| `mock-data.us.json`, `mock-data.ca.json` | ABD ve Kanada örnek verisi (aynı şema, elle yazılır) | `DemoMarket`, modeller |
| `mock-view.us.json`, `mock-view.ca.json` | ABD ve Kanada örnek görünümü; sunucu hesaplar | `FinanceView.demoFile(for:)` |
| `demo-chat.us.json`, `demo-chat.ca.json`, `demo-chat.tr.json` | Ekran görüntüleri için örnek sohbet; rakamlar setin görünümünden | `DemoChatTests` |
| `widget-summary.json` | Widget özeti (`GET /v1/widget/summary`): örnek verinin 26 Eylül özeti, tutarlar açık ve gizli. API üretir (`go test ./internal/widget -update`) | `WidgetSummary` |
| `document-masking.json` | Fiş ve ekstre metninin telefondan çıkmadan önce maskelenmesi: kart numarası (Luhn, `•••• 1234`), IBAN, TCKN, SSN, SIN, e-posta, profildeki ad soyad; tutar, tarih ve işyeri adı kalır. İstemciler (iOS, Android) uygular; sunucu kart kuralını güvenlik ağı olarak yeniden uygular (`api/internal/chat/cardmask.go`) | `DocumentMasker` (testi uygulama hedefinde: `YabidiTests/DocumentMaskerTests`) |

`chat-scope.jsonl` ve `fixtures/` API tarafınındır; biçimlerini API belgeler, iOS testleri bunlara bakmaz.

## Pazara göre örnek setler

İlk yayın ABD, Kanada ve Türkiye'de. Ekran görüntüleri ve testler hangi pazarın setiyse onu gösterir. Sürüm derlemesinde örnek veri yalnızca `-ybDemoData` argümanıyla açılır (`docs/decisions/launch-v1.md` §5).

- **Seçim (uygulama, `DemoMarket`; yalnızca örnek veri modunda açılışta):**
  1. `-ybDemoMarket us|ca|tr` argümanı.
  2. Cihazın ilk dili Türkçeyse Türkiye.
  3. Cihaz bölgesi: US, CA, TR; diğer bölgeler ve bölge yoksa ABD.
  - Gerçek modda (SwiftUI önizlemeleri, uygulama içi testler, widget galerisi) örnek görünüm Türkiye setidir.
  - Ayrıntı: `docs/decisions/markets-and-localization.md` §4.
- **Premium kapıları açık:** örnek görünüm her özelliği gösterir (ekran görüntüleri): setlerde iki açık hedef ve birden çok borç olsa da `goalsOverview.canAddGoal` true, `debts.planLocked` false (sunucu `graph.Resolver.AllFeatures` ile üretir). Ücretsiz planın kilitlerini görmek için DEBUG derlemesinde `-ybDemoPlan free` (`ios/scripts/snap.sh`'ın `*-free` ve `sheet-paywall-*` ekranları).
- **Ortak düzen:** üç set de 26 Eylül 2026 Cumartesi 12:00'dedir, setin saat diliminde. Kimlikler aynı görevdedir, bu yüzden `ios/scripts/snap.sh` her sette aynı ekranları açar:
  - `0A…01` ana banka hesabı;
  - `0A…05` ödeme sayfasının kartı (ABD ve Kanada'da kapatılan kart);
  - `0B…01` bugünün market alışverişi (TR setinde fişli);
  - `0C…01` acil durum fonu.
- **Hikâye:** sağlıklı, orta gelirli bir hane ve iki gerçekçi sorun.
  - Yeme-içme bütçesi sınırda (%86 ABD, %85 Kanada); başka aşım yok, toplam bütçe normalde.
  - Bir kart kapatılıyor: başlangıç borcu bugünkünden büyük, bu ay ödeme yapıldı.
  - Maaş iki haftada birdir (11 ve 25 Eylül; Temmuz'da üç maaş). Tekrarlayan listesinde iki haftalık (`biweekly`) seridir, sonraki 9 Ekim.
- **Tarihler** setin saat dilimiyle yazılır: New York ve Toronto'da `-04:00`, Türkiye'de `+03:00`.
- **Faiz:** ABD ve Kanada setlerinde yıllık oran (APR) yazılır (`annualInterestPercent`); aylık oranı (`monthlyInterestPercent`) sunucu hesaplar: APR ÷ 12, 4 ondalığa yuvarlanır (ör. %27,24 → `2.27`, %20,99 → `1.7492`). Formun hangi oranı soracağını görünümdeki `marketRules.interestBasis` söyler.
- **Asgari ödeme:** ABD ve Kanada kartlarında oran yazılmaz; sunucu ülkenin kuralını uygular (ABD en az 35 $ ya da bakiyenin %1'i + o ayın faizi, Kanada en az 10 $ ya da %3). Setteki tutarlar kuralın sonucudur.
- **Metinler** (hesap, hareket, hedef ve bildirim adları) kullanıcının dilindedir: ABD ve Kanada'da İngilizce.
- **Sabit seriler** (geçmiş aylar, Ağustos'un kategori harcamaları ve birikimli harcaması, abonelik zammı) `calc.DemoFixedFor`'dadır.
  - Geçmiş veri dosyasındaki `history` ile aynıdır ve testte denetlenir.
- **Örnek sohbetler** (`demo-chat.*.json`) üç turdur: asistan bir hareket ekler (`propose_transactions`), yeme-içme sorusunu veriden cevaplar (`query_transactions`) ve borç planını simüle eder (`simulate_debt_extra`).
  - `facts` her rakamın görünümdeki yolunu, değerini ve metindeki yazımını verir.
  - Araç girdileri sohbet protokolünün biçimindedir (`api/README.md` › Araçlar).
  - Testler (`api/internal/calc/demoexport`, iOS `DemoChatTests`) rakamları görünümle karşılaştırır.

## Yazım kuralları

- Tutarlar ondalık metin: `"8742.30"` (nokta ayırıcı, gruplama yok). Kayan nokta kullanılmaz.
- Tarihler İstanbul saatiyle ISO 8601: `"2026-09-26T14:32:00+03:00"`. Referans gün 26 Eylül 2026 Cumartesi.
- Gözle ayırt edilmeyen karakterler kaçış dizisiyle yazılır: bölünmez boşluk ` `, dar bölünmez boşluk ` `, gerçek eksi `−`. Çıplak yazılırsa iOS testi hata verir.
- `"pending": true` henüz uygulanmayan hedef davranıştır (ör. İngilizce, Almanca, Fransızca biçimler). Testler bu durumları atlar ve nedenini yazar; uygulanınca bayrak kaldırılır.
- `about` dosyanın kuralını, `note` tek bir durumun nedenini anlatır. Testler bu alanları okumaz.

## Çalıştırma

iOS (model katmanı, Swift Testing):

```bash
cd ios && swift test
```

`mock-data.json` MockData'dan üretilir. MockData ya da modeller değişince yeniden üret:

```bash
cd ios && YB_WRITE_SPEC=1 swift test --filter MockData
```

Örnek görünümleri (`mock-view.json`, `mock-view.us.json`, `mock-view.ca.json`) sunucu üretir. Veri ya da hesaplar değişince yeniden üret ve uygulamadaki kopyaları güncelle:

```bash
cd api && go test ./internal/calc/demoexport -update
cp spec/mock-view*.json ios/Shared/Model/DemoData/
```

iOS testleri `ios/Tests/YabidiModelTests/` altındadır ve fikstürleri depo köküne göre bulur. Yeni bir fikstür eklenip `SpecCoverageTests.covered` listesine ve bir teste bağlanmazsa kapsam testi hata verir.

Android ve Go API testleri de aynı dosyaları depo kökündeki `spec/` yolundan okur.
