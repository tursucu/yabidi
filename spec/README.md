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
| `widget-summary.json` | Widget özeti (`GET /v1/widget/summary`): örnek verinin 26 Eylül özeti, tutarlar açık ve gizli. API üretir (`go test ./internal/widget -update`) | `WidgetSummary` |

`chat-scope.jsonl` ve `fixtures/` API tarafınındır; biçimlerini API belgeler, iOS testleri bunlara bakmaz.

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

iOS testleri `ios/Tests/YabidiModelTests/` altındadır ve fikstürleri depo köküne göre bulur. Yeni bir fikstür eklenip `SpecCoverageTests.covered` listesine ve bir teste bağlanmazsa kapsam testi hata verir.

Android ve Go API testleri de aynı dosyaları depo kökündeki `spec/` yolundan okur.
