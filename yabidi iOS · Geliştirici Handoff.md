# yabidi iOS · Geliştirici Handoff

Sep 26, 2026 · @Mehmet Turşucu

## Kapsam

Bu handoff, yabidi iPhone uygulamasının ilk sürümünü kapsar: 47 ekran, 56 bileşen ve v1’den gelen açılış animasyonları. En düşük sürüm iOS 26, görünüm hedefi iOS 27; önerilen yapı SwiftUI.

| Kaynak | İçerik | Nerede |
| --- | --- | --- |
| [yabidi tasarım sistemi](https://claude.ai/artifact/1xczyvK5tZBX89Lqrw5q5V) | Tokenlar, 56 bileşen (koyu ve açık, tüm durumlar), marka kitabı, logo ve ikon dosyaları | Tek kaynak. Değer kopyalama, token adını kullan. |
| [Tasarım canvas’ı](https://claude.ai/artifact/RKyzdofFkiPmEsxrBNGdJZ), “yabidi · iOS 27” sayfası | 47 ekran, 8 satır, birbirine bağlı prototip | Ekran adları `Yb` ile başlar (ör. `YbHome`). |
| Aynı canvas, “v1 · ilk taslak” sayfası | Açılış animasyonu (`Main`), kare kare storyboard (`Motion`), açılıştan karşılamaya tam akış (`Flow`), karşılama kaydırıcısı (`Welcome`) | Yalnızca hareket referansı. Renkler v1’e ait; uygularken yeni tokenlara çevir. |

- Önizlemeler web’de çizildiği için SF Pro ve SF Symbols yerine benzerleri görünür. Uygulamada her zaman sistem fontu ve SF Symbols kullan.
- Play modunda çalışan ekranlar: `YbDebts` (Çığ/Kartopu), `YbAdd` (tür, tarih, taksit), `YbOnbGoals` (hedef seçimi), `YbPayment` (ödeme seçeneği).
- Varsayılan teknoloji: SwiftUI, Swift Charts, String Catalog, StoreKit 2, WidgetKit, App Intents. Farklı bir yığın kullanılacaksa sadece “SwiftUI” notları değişir; ölçüler ve kurallar aynı kalır.

## Tasarım tokenları

Her renk iki temalıdır; koyu tema önceliklidir. Uygulama varsayılan olarak telefonun temasını izler, Ayarlar > Görünüm’den Açık / Koyu / Sistem seçilir. Değer yazma: her renk bir Asset Catalog rengi (Any + Dark) olsun, kod token adını kullansın.

### Renk

| Token | Koyu | Açık | Kullanım |
| --- | --- | --- | --- |
| `bg` | #111317 | #F7F8FA | Ekran zemini. |
| `surface` | #181B20 | #FFFFFF | Kartlar, gruplu listeler, sohbet asistan balonu. |
| `surface-2` | #20242B | #F0F2F5 | Form alanı dolgusu, segment kontrol izi, ikincil yüzey, iskelet yükleme blokları. |
| `surface-pressed` | #262B33 | #E9ECF0 | Basılı liste satırı ve kart vurgusu. |
| `surface-inverse` | #EDEFF2 | #20242B | Bildirim bandı (toast) zemini. |
| `border` | #2A2F37 | #E1E4EA | Dekoratif ayraç ve kart çizgisi (0,5–1 pt). |
| `border-strong` | #727985 | #7E8591 | Kontrolü tanımlayan çizgi: kapalı onay kutusu halkası, çip çerçevesi. En az 3:1. |
| `text-primary` | #EDEFF2 | #15181D | Ana metin ve tüm gider tutarları. |
| `text-secondary` | #A3A9B3 | #5B6270 | İkincil metin, etiket, meta veri. |
| `text-tertiary` | #8A919C | #666E7C | Yalnızca placeholder ve pasif ipucu. |
| `text-disabled` | #6B727D | #8A919C | Yalnızca pasif kontrol etiketleri; kontrast şartından muaf. |
| `primary` | #7A9CFF | #2B5CF0 | yabidi mavisi: birincil buton, seçili öğe, bağlantı, odak, grafiklerde ana seri. |
| `primary-pressed` | #A3BAFF | #2149C8 | Birincil butonun basılı hali. |
| `on-primary` | #111317 | #FFFFFF | `primary` dolgu üstündeki yazı ve ikon. Koyu temada koyu yazı. |
| `on-negative` | = on-primary | = on-primary | Yıkıcı butonun yazısı. |
| `control-thumb` | #3A404A | #FFFFFF | Segment kontrolün seçili parçası. |
| `primary-soft` | #1E2A4A | #E8EEFE | Seçili arka plan: seçili satır, ikincil buton, AI öneri çipi. |
| `primary-soft-pressed` | #26365F | #D5E0FD | İkincil butonun ve seçili çipin basılı hali. |
| `on-inverse` | #15181D | #EDEFF2 | `surface-inverse` üstündeki metin. |
| `on-inverse-accent` | #2B5CF0 | #7A9CFF | `surface-inverse` üstündeki eylem (bantta “Geri al”). |
| `positive` | #5CD68D | #0F8043 | Gelir (+ ile), birikim, hedef ilerlemesi, başarı. |
| `positive-soft` | #15301F | #EAF6EF | `positive` metin ve ikon zemini; ilerleme izi. |
| `negative` | #FF7A66 | #C8372A | Yalnızca bütçe aşımı, geciken ödeme, hata ve yıkıcı eylem. |
| `negative-soft` | #3A1C18 | #FCEDEB | `negative` metin ve ikon zemini. |
| `warning` | #FFB84D | #A15C00 | Bütçe %80 uyarısı, yaklaşan son ödeme. |
| `warning-soft` | #3A2A12 | #FDF1E0 | `warning` metin ve ikon zemini. |
| `chart-neutral` | #727985 | #858C97 | Grafiklerde gider serisi ve “Diğer” dilimi. |
| `focus` | = primary | = primary | Klavye ve Switch Control odağı. |
| `glass` | #252A33B8 | #FFFFFFB8 | Cam taklidi, yalnızca web önizleme. |
| `glass-tinted` | #1B1E24F2 | #F7F8FAF2 | iOS 27 cam kaydırıcısı “tam renkli”yken ve Şeffaflığı Azalt açıkken camın yerine geçen yüzey. |
| `glass-edge` | #FFFFFF24 | #FFFFFFE6 | Cam öğelerin üst kenar parlaması. |
| `glass-shade` | #0000004D | #15181D14 | Cam öğelerin koyulaşan dış kenarı (iOS 27). |
| `scrim` | #00000099 | #15181D52 | Sheet ve diyalog arkasındaki karartma. |

Tüm metin/zemin çiftleri iki temada da WCAG AA (4,5:1) geçer. Brief’teki `text-tertiary`, `positive-soft` ve `negative-soft` değerleri bunun için ayarlandı; brief’in gri değerleri `text-disabled` olarak duruyor. `glass*` değerleri yalnızca web önizlemesi içindir; uygulamada sistem cam malzemesi kullanılır.

### Kategori paleti

| Kategori | Sembol | Koyu (sembol / zemin) | Açık (sembol / zemin) |
| --- | --- | --- | --- |
| Market (`cat-green`) | `cart` | #86C387 / #1F3420 | #448648 / #E4F6E3 |
| Yeme-içme (`cat-orange`) | `fork.knife` | #EEA471 / #3F2717 | #BA6826 / #FEECE1 |
| Ulaşım (`cat-sky`) | `car` | #71BFEB / #143141 | #1C7EAB / #E1F3FE |
| Ev ve kira (`cat-indigo`) | `house` | #A1A7EC / #292B44 | #5C5FAC / #EDEFFE |
| Faturalar (`cat-ochre`) | `bolt` | #D8C477 / #352E11 | #9B852B / #F7F0D9 |
| Sağlık (`cat-teal`) | `cross.case` | #6CCAC4 / #0B3533 | #107F7A / #D9F8F5 |
| Alışveriş (`cat-pink`) | `bag` | #EB9DBB / #40242F | #B96989 / #FEEAF1 |
| Eğlence (`cat-plum`) | `ticket` | #C186C4 / #39263A | #7B407F / #FCE9FC |
| Eğitim (`cat-brown`) | `book` | #B1917B / #3F2717 | #75523A / #FEECE1 |
| Diğer (`cat-gray`) | `ellipsis` | #9FA5AC / #2B2E32 | #6F757B / #ECF1F5 |

Kategori rengi metin rengi değildir. Rozet her zaman sembol ve adla birlikte görünür; grafiklerde en fazla 4 kategori ve “Diğer”.

### Tipografi

| Stil | Font | Boyut / satır (pt) | Ağırlık | SwiftUI | Kullanım |
| --- | --- | --- | --- | --- | --- |
| `amount-lg` | SF Pro Rounded | 44 / 52 | 600 | `.system(size: 44, weight: .semibold, design: .rounded)` | Ekranın tek büyük tutarı. |
| `large-title` | SF Pro Rounded | 34 / 41 | 700 | `.largeTitle`, rounded, bold | Büyük başlıklı gezinme çubuğu. |
| `title-1` | SF Pro Rounded | 28 / 34 | 700 | `.title`, rounded, bold | Onboarding, kutlama, boş durum başlığı. |
| `amount-md` | SF Pro Rounded | 28 / 34 | 600 | `.title`, rounded, semibold | Kart içindeki ana tutar. |
| `amount-sm` | SF Pro Rounded | 17 / 22 | 600 | `.body`, rounded, semibold | Satır tutarı. |
| `title-2` | SF Pro | 22 / 28 | 600 | `.title2`, semibold | Bölüm ve sheet başlığı. |
| `title-3` | SF Pro | 20 / 25 | 600 | `.title3`, semibold | Kart başlığı. |
| `headline` | SF Pro | 17 / 22 | 600 | `.headline` | Satır başlığı, buton etiketi. |
| `body` | SF Pro | 17 / 22 | 400 | `.body` | Okuma metni, sohbet mesajı. |
| `callout` | SF Pro | 16 / 21 | 400 | `.callout` | Kart açıklaması, AI kart gövdesi. |
| `subheadline` | SF Pro | 15 / 20 | 400 | `.subheadline` | Destek metni; form etiketi (500). |
| `footnote` | SF Pro | 13 / 18 | 400 | `.footnote` | Meta veri, yardım ve hata metni. |
| `caption-1` | SF Pro | 12 / 16 | 400 | `.caption` | Rozet (600), grafik ekseni. |
| `caption-2` | SF Pro | 11 / 13 | 400 | `.caption2` | Sekme etiketi (500). |

- Tüm tutarlar `.monospacedDigit()`. `amount-lg` boyutu `@ScaledMetric(relativeTo: .largeTitle)` ile ölçeklenir.
- Harf aralıkları HIG izleme değerleridir; sistem fontunda elle verilmez.

### Boşluk, köşe ve boyut

| Token | pt | Kullanım |
| --- | --- | --- |
| `space-1` | 4 | İkon ile etiket arası (rozet, çip). |
| `space-2` | 8 | Etiket ile alan arası; çipler arası. |
| `space-3` | 12 | Satır içi yatay boşluk; kart içi ilgili öğeler. |
| `space-4` | 16 | Ekran kenar boşluğu, kart iç boşluğu, kartlar arası. |
| `space-5` | 20 | Büyük kart iç boşluğu, buton yatay iç boşluğu. |
| `space-6` | 24 | Bölümler arası. |
| `space-8` | 32 | Yeni içerik grubundan önce; boş durum iç boşluğu. |
| `space-10` | 40 | Onboarding görseli ile başlık arası. |
| `space-12` | 48 | Onboarding ve kutlama ekranı üst boşluğu. |
| `radius-sm` | 8 | Kategori rozeti (32 pt), küçük öğeler. |
| `radius-md` | 12 | Buton, form alanı, 44 pt rozet. |
| `radius-lg` | 16 | Kart ve gruplu liste. |
| `radius-xl` | 24 | Büyük kart, özel sheet, sohbet balonu (20). |
| `radius-full` | kapsül | Çip, avatar, ilerleme çubuğu, sekme çubuğu, yüzen buton. |
| `control-sm` | 32 | Kompakt buton, çip (dokunma alanı 44). |
| `control-md` | 44 | Varsayılan buton, form ve arama alanı. |
| `control-lg` | 50 | Tam genişlik birincil buton. |
| `touch-min` | 44 | En küçük dokunma alanı. |
| `badge-md` / `badge-lg` | 32 / 44 | Kategori rozeti: liste / seçici ve detay. |
| `tab-bar` | 62 | Cam sekme çubuğu yüksekliği. |

Köşeler eş merkezlidir: iç köşe = dış köşe − aradaki boşluk. SwiftUI’de `ConcentricRectangle` ya da `.containerShape` kullan.

### Gölge ve cam

Kartlar gölgesizdir: `surface` ve 1 pt `border`. Gölge yalnızca yüzen katmanlarda: sheet, menü, diyalog ve bant, sistem gölgesiyle. Cam yalnızca sistem çubuklarında ve yüzen butonlarda: `.glassEffect(.regular, in: .capsule)`, birden fazlası `GlassEffectContainer` içinde. Odak halkası 2 pt boşluk ve 2 pt `focus`.

## Açılış ve animasyonlar

Açılış, v1’deki hareketi aynen korur: üç katman alttan üste düşüp istiflenir, işaret logoya dönüşür, logo karşılama ekranındaki yerine kayar ve içerik açılır. Toplam 2,9 sn; yalnızca ilk açılışta ve oturum kapalıyken oynar. Renkler v1’in marka mavisinden yeni tokenlara taşındı; canvas’ta `YbLaunch` bu sürümü Play modunda oynatır, `Main`, `Motion`, `Flow`, `Welcome` v1 referansıdır.

### Zaman çizelgesi

| Zaman | Olay | Süre | Eğri | SwiftUI karşılığı |
| --- | --- | --- | --- | --- |
| 0 ms | Yalnızca `bg` zemin. LaunchScreen bu kareyle birebir aynı. | — | — | `UILaunchScreen` > `UIColorName` = `bg` |
| 200 ms | Alt katman 18 pt yukarıdan düşer, esneyerek oturur; opaklık 0→1 | 560 ms (opaklık 220 ms) | `cubic-bezier(0.34, 1.35, 0.64, 1)` | `.spring(response: 0.45, dampingFraction: 0.7)` |
| 380 ms | Orta katman aynı hareketle | 560 ms | aynı | aynı, 0,18 sn gecikme |
| 560 ms | Üst katman, işaret tamamlanır | 560 ms | aynı | aynı, 0,36 sn gecikme |
| 1250 ms | İşaret %150’den %100’e küçülüp 94 pt sola kayar; “yabidi” yazısı 24 pt sağdan gelir | 640 ms (yazı opaklığı 360 ms, 140 ms gecikme) | `cubic-bezier(0.3, 1.12, 0.45, 1)` | `.spring(response: 0.5, dampingFraction: 0.82)` |
| 2300 ms | Logo karşılama ekranındaki yerine kayar: sol üst, 112 pt genişlik (%44) | 640 ms | `cubic-bezier(0.3, 1.05, 0.45, 1)` | `matchedGeometryEffect` + `.spring(response: 0.5, dampingFraction: 0.9)` |
| 2460 ms | Alttaki giriş butonları aşağıdan gelir | 560 ms | `cubic-bezier(0.32, 0.72, 0, 1)` (iOS sayfa eğrisi) | `.transition(.move(edge: .bottom))` + `.smooth(duration: 0.56)` |
| 2660 ms | Tanıtım 12 pt aşağıdan belirir | opaklık 420 ms, konum 520 ms | `cubic-bezier(0.2, 0.8, 0.2, 1)` | `.opacity` + `.offset(y: 12)`, `.easeOut(duration: 0.45)` |
| 6060 ms | Tanıtım 2. sayfaya kayar, sonra her 3,4 sn’de bir | 560 ms | iOS sayfa eğrisi | `TabView(.page)` + zamanlayıcı |

### Ölçüler

- İşaret 64 pt kare, ekranın ortasında; kilitli logo 252 × 64 pt. Katman düşüşü işaret yüksekliğinin %28’i (18 pt).
- İşaret katmanları `primary`, “yabidi” yazısı `text-primary`. Koyu temada `bg` #111317 üzerinde #7A9CFF, açık temada #F7F8FA üzerinde #2B5CF0.
- Tanıtım 3 sayfa: “Konuşarak kaydet”, “Bütçen ve hedeflerin tek yerde”, “Borç planını adım adım izle”. Sayfa noktaları 8 pt, etkin olan 20 pt genişler (300 ms).

### Kurallar

- Kullanıcı bir kez kaydırınca otomatik geçiş durur; 40 pt’den kısa kaydırma sayfa değiştirmez.
- Ekrana dokunmak animasyonu son kareye atlatır; butonlar 2460 ms’den itibaren dokunulabilir.
- Oturumu açık kullanıcıda katman animasyonu oynamaz: LaunchScreen’den doğrudan Face ID kilidine (`YbLock`) ya da Özet’e 200 ms çapraz geçiş.
- Hareketi Azalt açıksa animasyon oynamaz: son kare görünür, tanıtım otomatik kaymaz, geçişler 200 ms çapraz geçiş olur.
- Açılışta haptik yok. Prototipteki tekrar (loop) yalnızca inceleme içindir; uygulama bir kez oynatır.
- v1’deki logo altı atasözü (“Damlaya damlaya göl olur”) beklemede; bu sürüme dahil değil.

## Uygulama yapısı ve ekranlar

Uygulama beş sabit sekmeden oluşur: Özet, Hareketler, Asistan, Planlar, Hesaplar. Detaylar push, hızlı girişler yarım sheet, seçiciler tam sheet olarak açılır; hareket eklemek için her kök ekranın sağ üstünde birincil “+” vardır.

| Bölüm | Ekran (canvas) | Amaç | Sunum | Giriş noktası |
| --- | --- | --- | --- | --- |
| Başlangıç | `YbLaunch` | Açılış animasyonu ve tanıtım | Tam ekran | İlk açılış, oturum kapalı |
| Başlangıç | `YbSplash`, `YbWelcome` | Açılışın son karesi; Apple, Google, e-posta ile giriş | Tam ekran | `YbLaunch` sonu |
| Kurulum | `YbOnbGoals` → `YbOnbAccounts` → `YbOnbBudget` → `YbOnbNotify` | Hedefler, ilk hesaplar, aylık bütçe, bildirim izni (4 adım) | Push, ilerleme çubuğu | Giriş sonrası; her adımda “Atla” |
| Güvenlik | `YbLock` | Face ID kilidi, tutarlar gizli | Tam ekran | Oturum açık açılış |
| Özet | `YbHome` | Net değer, en önemli uyarı, bu ay, bütçe, yaklaşan ödemeler, bugün | Sekme kökü | Sekme 1 |
| Özet | `YbNotifications` | Günlere göre bildirimler | Push | Zil |
| Özet | `YbReport` | Ay raporu: gelir-gider, kategoriler, trend | Push | “Eylül” kartı |
| Özet | `YbSettings`, `YbPaywall` | Profil ve ayarlar; Premium planları | Push; tam sheet | Profil düğmesi; Premium bandı |
| Hareketler | `YbTransactions` | Günlere göre liste, arama, filtre | Sekme kökü | Sekme 2 |
| Hareketler | `YbSearch`, `YbFilter`, `YbRecurring` | Arama sonuçları; filtre; tekrarlayan ödemeler | Push; tam sheet; push | Arama alanı; filtre ve tekrar düğmeleri |
| Hareketler | `YbTxDetail`, `YbSplit`, `YbDeleteConfirm` | Hareket detayı; bölme; silme onayı | Push; sheet; diyalog | Satır; “Hareketi böl”; “Hareketi sil” |
| Hareketler | `YbAdd`, `YbCategorySheet`, `YbTransactionsSaved` | Hareket ekle; kategori seç; kaydedildi bandı | Tam sheet; tam sheet; bant | “+”; kategori satırı; Kaydet |
| Hareketler | `YbTransactionsEmpty` | İlk kullanım boş durumu | Sekme kökü | Hiç hareket yokken |
| Asistan | `YbAssistant`, `YbAttach` | Sohbet, öneri çipleri; ek menüsü | Sekme kökü; menü | Sekme 3; “+” |
| Asistan | `YbCamera`, `YbAssistantReceipt`, `YbReceiptError` | Fiş tarama; fiş onayı; okunamadı | Tam ekran; sohbet | “Fotoğraf çek”, “Fiş gönder” |
| Asistan | `YbAssistantStatement`, `YbAssistantSim` | Ekstre okuma ve çoklu onay; simülasyon ve sınır mesajı | Sohbet | “Dosya seç”, öneri çipi |
| Planlar | `YbPlans`, `YbGoals`, `YbDebts` | Bütçe, hedefler, borç planı (üstte segment) | Sekme kökü | Sekme 4 |
| Planlar | `YbNewGoal`, `YbDebtDetail`, `YbPayment`, `YbPaidOff` | Yeni hedef; borç detayı; ödeme kaydet; kutlama | Tam sheet; push; sheet; tam ekran | “+”; borç satırı; “Ödeme kaydet”; tam ödeme |
| Hesaplar | `YbAccounts`, `YbAccountDetail`, `YbAddAccount` | Net değer ve hesap grupları; hesap detayı; hesap ekle | Sekme kökü; push; push | Sekme 5; satır; “+” |
| Sistem | `YbWidgets` | Ana ekran ve kilit ekranı widget’ları, Kontrol Merkezi kontrolleri, Siri kısayolu | WidgetKit, App Intents | — |
| Açık tema | `YbHomeLight` … `YbAccountsLight` | Beş sekme kökünün açık tema karşılığı | — | Aynı ekranlar |

- Sekme çubuğu kaydırırken küçülür (`.tabBarMinimizeBehavior(.onScrollDown)`); ayrı arama sekmesi yok, arama ilgili listenin içinde.
- Sheet içinde kaydedilmemiş veri varken aşağı çekmek onay sorar (`interactiveDismissDisabled`).
- Derin bağlantılar: bildirim ve widget dokunuşları ilgili detaya gider (ör. “Kredi taksiti” → `YbDebtDetail`).

## Bileşenler

Her bileşenin koyu ve açık temada tüm durumları tasarım sisteminde yan yana çizili; aşağıdaki tablo ölçüleri ve sistem karşılıklarını verir. Önce sistem bileşenini kullan, görünümü tokenlarla ver.

| Bileşen | Varyant | Ölçü ve tokenlar | Durumlar | SwiftUI |
| --- | --- | --- | --- | --- |
| Sekme çubuğu | 5 sekme | 62 pt kapsül, cam; seçili: dolgulu sembol, `primary`, `primary-soft` zemin; etiket `caption-2` 500 | Normal, seçili, basılı, rozet (8 pt `negative`) | `TabView` + `Tab` |
| Gezinme çubuğu | Büyük başlık, satır içi, kaydırılmış | 44 pt cam düğmeler; en fazla 2 ikon + 1 birincil | Normal, kaydırılmış (iOS 27 tekdüze çubuk), eşitleniyor | `.navigationTitle`, `.toolbar` |
| Segment seçici | 2–4 bölüm | 38 pt kapsül, iz `surface-2`, seçili `control-thumb` | Normal, seçili, basılı, pasif | `Picker(.segmented)` |
| Buton | Birincil, ikincil, metin, yıkıcı | 44 pt, tam genişlik 50 pt, kompakt 32 pt; köşe 12; `headline` | Normal, basılı, pasif, yükleniyor (spinner + fiil), hata (altında ikonlu metin) | `Button` + özel `ButtonStyle` |
| Metin alanı | Tek satır | 44 pt, `surface-2`, köşe 12, etiket her zaman görünür | Boş, odak (2 pt `primary`), dolu, hata (2 pt `negative`), yükleniyor, pasif | `TextField` |
| Tutar girişi | Para birimli | `amount-lg` 44 pt, para birimi kapsülü, `.decimalPad` | Boş, giriliyor, hata, pasif | `TextField(value:format: .currency)` |
| Arama alanı | — | 44 pt kapsül, `surface-2`, dikte ikonu | Boş, odak + “Vazgeç”, aranıyor, hata, pasif | `.searchable` |
| Seçiciler | Tarih, hesap, kategori, para birimi, taksit | Kategori: 4 sütun, 44 pt rozet; taksit: Tek çekim/2/3/6/9/12 | Seçili, pasif (nedeni alt satırda), hata | `DatePicker`, `List`, `LazyVGrid` |
| Hareket satırı | Gider, gelir, döviz, rozetli | Min 52 pt; 32 pt rozet; tutar `amount-sm` | Normal, basılı, kontrol bekliyor, iskelet | `List` satırı + `swipeActions` |
| Hesap / kategori / ayar satırı | Anahtar, ok, değer | 30 pt ikon karosu; anahtar açıkken `primary` | Normal, basılı, pasif, yükleniyor, bağlantı hatası | `Toggle`, `NavigationLink`, `LabeledContent` |
| Bölüm başlığı | Toplamlı | `headline` + `subheadline` toplam | Normal, hesaplanıyor | `Section(header:)` |
| Kartlar | Nakit akışı, içgörü, bütçe, hedef, borç, hesap, net değer, yaklaşan ödeme | `surface`, 1 pt `border`, köşe 16 (büyük 24), iç boşluk 16 (büyük 20) | Normal, uyarı (%80), aşıldı, gecikti, tamamlandı, yükleniyor, hata | Özel `View` |
| İlerleme | Çubuk, halka | Çubuk 8 pt; halka 64 / 96 pt | Normal `primary`, %80 `warning`, aşım `negative`, hedef `positive` | `ProgressView` + özel stil |
| Çip ve rozet | Filtre, AI öneri; kaynak, durum, Premium | Çip 32 pt (dokunma 44); rozet 22 pt `caption-1` 600 | Seçili, basılı, pasif | Özel `View` |
| Grafikler | Gelir-gider, trend, kategori halkası, borç zaman çizelgesi, strateji | 2 pt çizgi, uçları 4 pt yuvarlak çubuk, tek eksen, lejant | Seçili ay ipucu, yükleniyor | Swift Charts |
| Sheet, menü, diyalog, bant | Yarım/tam; bağlam menüsü; onay; toast ve kalıcı bant | Sheet köşe 32, tutamaç; toast kapsül `surface-inverse` | Normal, işlem sürüyor | `.sheet`, `.contextMenu`, `.alert`, özel toast |
| Sohbet | Kullanıcı, asistan, yazıyor, giriş çubuğu, ek menüsü | Balon köşe 20, kuyruk köşesi 6; giriş 44 pt cam | Gönderildi, okundu, gönderilemedi, çevrimdışı | Özel `View`, `AttributedString(markdown:)` |
| AI kartları | Onay (tekli/çoklu), öneri, simülasyon, özet, sınır | `surface`, köşe 24, iç boşluk 16 | Okunuyor, okunamadı, onaylandı | Özel `View` |
| Şablonlar | Boş durum, onboarding, izin ön ekranı, paywall, iskelet, kutlama | Boş durum ikonu 64 pt; kutlama halkası 80–100 pt | — | `ContentUnavailableView`, `SubscriptionStoreView` |

## Etkileşim, durumlar ve haptik

Her kayıt, silme ve değişiklik kullanıcıya geri bildirim verir ve mümkünse geri alınabilir. Hareketler sade: sistem yayları, geçişler 0,25–0,35 sn.

| Durum veya olay | Davranış | Görsel | Haptik |
| --- | --- | --- | --- |
| Kayıt (hareket, ödeme, hedef) | Sheet kapanır, listede yeni satır 1,5 sn `primary-soft` vurgulanır | “Kaydedildi · Geri al” bandı, 6 sn | `.success` |
| Silme | Onay diyaloğu, sonra silme; toplu silmede “Geri al” | Diyalog; bant | `.warning` |
| Seçim değişimi | Segment, çip, taksit, radyo | Seçili stil anında | `.selection` |
| Satıra sola kaydırma | Sil (onaylı); sağa kaydırma: kategori | Sistem kaydırma eylemleri | — |
| Basılı tutma | Bağlam menüsü; ikon yalnızca Düzenle ve Sil’de (iOS 27) | Satır kalkar, arka plan bulanıklaşır | Sistem |
| Aşağı çekme | Hesapları eşitler | Sistem yenileme göstergesi; başlık altında “Eşitleniyor” | — |
| Yükleniyor | 300 ms’den uzun sürerse iskelet; buton içinde spinner ve fiil | `surface-2` bloklar, yavaş nabız | — |
| Hata | Ne olduğunu ve nasıl düzeleceğini söyler; “Tekrar dene” | Alan: 2 pt `negative` + ikonlu metin; kart: ikon + açıklama + buton | `.error` yalnızca kullanıcının başlattığı işlemde |
| Boş | İkon, başlık, açıklama, bir birincil eylem | Boş durum şablonu | — |
| Çevrimdışı | Yazılanlar kuyruğa alınır; asistan gönderimi pasif | Kalıcı `warning-soft` bant | — |
| Bağlantı kopması (banka) | Hesap satırında rozet, üstte bant | `negative-soft` bant + “Yeniden bağlan” | — |
| Bütçe %80 / aşım | Özet’te en önemli tek uyarı, bildirim | `warning` / `negative` + ikon + metin | — |
| Borç kapandı, hedef tamamlandı | Kutlama ekranı, olay başına bir kez | Genişleyen iki halka, konfeti yok | `.success` |
| Gizli mod | Tüm tutarlar “••••”; uygulama değiştiricide de gizli | Göz ikonu | — |

Uygulama arka plana geçince ekran görüntüsü bulanıklaştırılır (`scenePhase` + gizlilik örtüsü). Face ID açıksa 5 dakikadan uzun arka planda kalmak kilidi yeniden ister.

## Asistan akışları

Asistan hiçbir kaydı, bütçeyi ya da planı kendiliğinden değiştirmez: her değişiklik bir onay kartıyla gelir ve kullanıcı “Onayla” demeden veri yazılmaz. Tavsiye dili kullanılmaz; veri gösterilir, seçenek sunulur, tek soru sorulur.

### Belge okuma

1. Kullanıcı fiş fotoğrafı (`YbCamera`), PDF fatura ya da ekstre (`YbAttach` → Dosya seç) gönderir. Kamera fişi algılayınca çerçeve `primary` köşelerle kilitlenir ve otomatik çeker.
2. Okunurken sohbette iskeletli “Fiş okunuyor” kartı görünür.
3. Sonuç: önce bir cümlelik özet (“14 hareketin 11’i zaten kayıtlıydı; 3 yeni hareket buldum”), ardından onay kartı.
4. Kayıtlı hareketlerle eşleşenler tekrar eklenmez; tutar ve tarih tutan fiş mevcut harekete bağlanır (“Fiş eşleşti”).
5. Emin olunmayan satır “Kontrol et” rozetiyle ve seçilmemiş gelir; nedeni kartın altında yazar.
6. Okunamazsa neden ve üç ipucu gösterilir; eylemler “Tekrar çek” ve “Elle gir” (`YbReceiptError`).
7. Onaydan sonra kart tek satıra küçülür ve “Kaydedildi” rozeti alır.

### Kart türleri

| Kart | Ne zaman | İçerik | Eylemler |
| --- | --- | --- | --- |
| Onay (tekli) | Fiş, yazılan harcama | Satır önizlemesi, kaynak rozeti | Onayla · Düzenle · Vazgeç |
| Onay (çoklu) | Ekstre, döküm | Onay kutulu satırlar, “3 hareketten 2’si seçili” | “2 hareketi kaydet” · Düzenle · Vazgeç |
| Öneri | Bütçe, hedef, borç | Önce veri, sonra soru | Uygula · Şimdi değil |
| Simülasyon | “Ayda 1.000 ₺ fazla ödesem?” | Mini grafik, iki rakam (yeni büyük, eski üstü çizili) | Planı güncelle · Başka tutar dene |
| Özet | Ay sonu, istek üzerine | Dört rakam, en fazla üç madde | Raporu aç |
| Sınır | Yatırım tavsiyesi, kredi başvurusu gibi istekler | Ne yapılamadığı + yapılabilecek alternatif | Alternatif çipleri |

- Borç, hedef ve yatırım hesaplarının yanında her zaman “Simülasyondur, tavsiye değildir.” yazar; kaldırılamaz.
- Yasal not (“Finansal tavsiye vermem…”) sohbetin başında bir kez, `footnote` ile.
- Asistan balonu kalın yazı ve madde listesi destekler; rakamlar kalın.
- Siri ve Kısayollar: “yabidi’ye 85 lira kahve ekle” bir App Intent’tir ve aynı onay kartını Siri arayüzünde gösterir.

## Biçimlendirme ve yerelleştirme

Hiçbir metin koda gömülmez; her metin String Catalog’dan, her sayı ve tarih `FormatStyle` ile gelir. Ana dil Türkçe; İngilizce ve Avrupa dilleri destekli.

| Biçim | Türkçe | İngilizce | Almanca | Fransızca |
| --- | --- | --- | --- | --- |
| Para | 1.250,50 ₺ | ₺1,250.50 | 1.250,50 € | 1 250,50 € |
| Gider / gelir | −1.732,40 ₺ / +42.500,00 ₺ | −₺1,732.40 / +₺42,500.00 | −1.732,40 € | −1 732,40 € |
| Tarih (kısa) | 26 Eyl 2026 | Sep 26, 2026 | 26. Sept. 2026 | 26 sept. 2026 |
| Liste başlığı | Bugün, Dün, 25 Eyl, Cuma | Today, Yesterday, Fri, Sep 25 | Heute, Gestern | Aujourd’hui, Hier |
| Yüzde | %82 | 82% | 82 % | 82 % |

- Türkçede ₺ tutarın arkasındadır (brief kararı); diğer dillerde yerel kuralı izle. Eksi işareti gerçek eksidir (U+2212).
- Gider `text-primary` ve “−” ile, gelir “+” ile ve `positive`. Kredi kartı borçları pozitif tutar ve “borç” etiketiyle.
- Farklı para biriminde asıl tutarın altında “≈ 5.760,00 ₺ · 26 Eyl kuru”; kur alınamazsa son bilinen kur ve tarihi.
- Çoğullık String Catalog kurallarıyla (“1 hareket”, “3 hareket”; “1 transaction”, “3 transactions”).
- Almanca gibi dillerde metin %30–40 uzar: buton, çip, sekme ve satırlar metni kaydırır, kesmez; sabit genişlik yok. Tek istisna: 1 satır olması gereken tutarlar küçülmez, satır alta iner.
- Yerleşim leading/trailing ile kurulur; sağdan sola dil şimdilik yok ama ayna görünüm bozulmamalı.
- Görsellerin içinde metin yok; logo dahil tüm görseller çeviriden bağımsız.

## Erişilebilirlik

Hedef WCAG 2.2 AA ve Apple’ın erişilebilirlik ayarlarının tümü. Renk hiçbir yerde tek başına anlam taşımaz: her durumda işaret, ikon ve kelime vardır.

| Alan | Kural | Örnek |
| --- | --- | --- |
| VoiceOver satırları | Satır tek öğe; sıra: ad, tutar, kategori, hesap, saat | “Mahalle Market, eksi 642 lira 50 kuruş, Market, Garanti Bonus, 14.32” |
| İkon düğmeleri | Her birinde `accessibilityLabel` | “Hareket ekle”, “Tutarları gizle”, “Bildirimler, 3 yeni” |
| İlerleme | Yüzde `accessibilityValue` olarak, durum kelimeyle | “Eğlence bütçesi, yüzde 115, 220 lira aşıldı” |
| Grafikler | `accessibilityChartDescriptor` ile sesli grafik; özet cümle | “Eylül gelir 42.500, gider 31.860 lira” |
| Gizli mod | Tutar yerine “gizli tutar” okunur | — |
| Odak sırası | Başlık → üst eylemler → içerik yukarıdan aşağı → sekme çubuğu; sheet açılınca odak başlığa | — |
| Duyurular | Toast ve “Kaydedildi” `UIAccessibility.post(.announcement)`; hata alanına odak | — |
| Dynamic Type | En büyük erişilebilirlik boyutuna kadar; yan yana öğeler alt alta geçer (`ViewThatFits`), tutarlar kesilmez | Satırda tutar başlığın altına iner |
| Dokunma alanı | En az 44 × 44 pt | 32 pt çip ve kompakt buton alanı 44’e tamamlanır |
| Kontrast | Metin 4,5:1; kontrol kenarı, ikon, odak halkası 3:1 | Tokenlar iki temada da kontrol edildi |
| Hareketi Azalt | Animasyonlar kapanır, 200 ms çapraz geçiş; iskelet nabzı ve yazıyor göstergesi durur | Açılış son kareyle başlar |
| Şeffaflığı Azalt, Kontrastı Artır | Cam opak `glass-tinted` olur, ayraçlar belirginleşir | Sistem camı otomatik uygular |
| Tam Klavye Erişimi | Tüm eylemler klavyeyle; odak halkası `focus` | — |

## Varlıklar

Tüm logo ve ikon dosyaları [tasarım sisteminin](https://claude.ai/artifact/1xczyvK5tZBX89Lqrw5q5V) varlık gruplarından SVG olarak indirilir; çizimler yeniden yapılmaz.

| Grup | Dosyalar | Kullanım |
| --- | --- | --- |
| Logo | `yabidi-logo-dark.svg`, `yabidi-logo-light.svg`, `yabidi-logo-mono-ink.svg`, `yabidi-logo-mono-white.svg` | Koyu ve açık zemin; tek renk baskı. Koruma alanı logo yüksekliğinin ¼’ü, en küçük 88 pt. |
| Icon (işaret) | `yabidi-mark-primary.svg`, `-primary-dark`, `-white`, `-ink` | Asistan avatarı, küçük alanlar; en küçük 16 pt. Açılış animasyonunda üç katman ayrı çizilir. |
| AppIcon | `app-icon-default/dark/clear/tinted.svg`, `icon-layer-1-top`, `-2-middle`, `-3-bottom` | Icon Composer: üç katman ayrı cam katmanı; kırılma yalnızca üst katmanda (iOS 27). 1024 × 1024, köşesiz. |
| design | `yabidi_logo_black.svg`, `yabidi_icon_black.svg` | Orijinal kaynak dosyalar. |

### SF Symbols

| Yer | Sembol |
| --- | --- |
| Sekmeler (seçilince `.fill`) | `chart.pie`, `list.bullet.rectangle`, `sparkles`, `target`, `wallet.bifold` |
| Kategoriler | `cart`, `fork.knife`, `car`, `house`, `bolt`, `cross.case`, `bag`, `ticket`, `book`, `ellipsis` |
| Hesaplar | `building.columns`, `creditcard`, `banknote`, `chart.line.uptrend.xyaxis`, `person` |
| Hareket yönü | Gelir `arrow.down.left`, gider `arrow.up.right`, transfer `arrow.right` |
| Eylemler | `plus`, `square.and.pencil`, `trash`, `pencil`, `line.3.horizontal.decrease`, `repeat`, `magnifyingglass`, `mic`, `paperclip`, `camera`, `photo`, `doc.text` |
| Durumlar | `checkmark.circle.fill`, `exclamationmark.circle.fill`, `exclamationmark.triangle.fill`, `calendar`, `bell`, `wifi.slash`, `lock.fill`, `crown`, `eye.slash`, `faceid` |

Apple ve Google giriş butonlarındaki logolar resmi dosyalardan gelir (Apple: Sign in with Apple HIG, `ASAuthorizationAppleIDButton`; Google: Google Sign-In marka yönergeleri). Tasarımlarda kesikli çizgili yer tutucu var.

## Kenar durumlar ve açık sorular

| Durum | Davranış |
| --- | --- |
| Çok uzun hareket veya hesap adı | Başlık 2 satıra kadar kayar, sonra sonda “…”; tutar hiç kısalmaz |
| Çok büyük tutar (1.000.000,00 ₺ ve üzeri) | `amount-lg` tek satıra sığmazsa %80’e kadar küçülür (`minimumScaleFactor(0.8)`), sonra alta iner |
| Negatif net değer | “−” ile `text-primary`; kırmızı kullanılmaz |
| Satır sayısı çok (bin+) | Listeler tembel yükleme, gün başlıkları sabit kalır |
| Hiç veri yok | Her sekmenin kendi boş durumu; Özet’te “Hesap ekle” ve “Ekstre yükle” |
| Tek hesap, tek kategori | Grafikler tek seriyle çizilir, lejant gizlenir |
| Kategori sayısı 4’ten fazla | Halkada ilk 4 + “Diğer”; tam liste raporda |
| Kur alınamadı | Son bilinen kur ve tarihi, `warning` bant |
| Yavaş bağlantı | 300 ms sonra iskelet; 10 sn sonra “Hâlâ yükleniyor” ve “Tekrar dene” |
| Belge çok büyük veya şifreli PDF | Asistan nedeni söyler, fotoğraf veya elle giriş önerir |
| Bildirim izni reddedildi | Ayarlar’daki anahtarlar pasif ve “Ayarlar’dan izin ver” bağlantısı |
| Face ID başarısız | Cihaz şifresiyle açma seçeneği |

### Açık sorular

- [ ] Premium fiyatları (799,99 ₺ yıllık, 99,99 ₺ aylık) örnek değer; gerçek fiyatlar App Store Connect’ten gelecek.
- [ ] Açık bankacılık bağlantısı ilk sürümde olacak mı? Tasarımlarda “yakında” yazıyor.
- [ ] Face ID’nin yeniden sorulacağı süre (varsayım: 5 dakika arka plan).
- [ ] Açılış animasyonu oturumu açık kullanıcıda da kısa bir sürümle oynasın mı? Şu an yalnızca ilk açılışta.
- [ ] Logo altındaki atasözü (v1, 21 dil) sonraki sürüme mi kalsın?
- [ ] Apple ve Google logolarının resmi dosyaları eklenecek.
