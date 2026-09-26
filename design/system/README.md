yabidi, gelir-gider takibi, bütçe, birikim hedefleri, borç kapatma planı ve hesap/yatırım takibini bir AI asistanla konuşarak yapmayı sağlayan kişisel finans uygulamasıdır. Hedef kullanıcı borcunu kapatmak, birikim yapmak ya da harcamalarını takip etmek isteyen kişidir. Uygulama finansal veya yatırım tavsiyesi vermez. Platform iPhone; görünüm iOS 27’ye göre tasarlandı, en düşük sürüm iOS 26. Ana dil Türkçe; İngilizce ve diğer Avrupa dilleri destekli. His: sakin, sade, güven veren; bol boşluk, yuvarlak köşeler, az ama net vurgu.

## İçerik ve ses

- Samimi, net, kısa. Kullanıcıya "sen" diye hitap et; asistan kendinden "ben" diye bahseder.
- Önce sonuç, sonra neden. Rakam ver: "Eylül’de markete 4.210 ₺ harcadın, Ağustos’tan %12 az."
- Uygulama tavsiye dili kullanmaz. "Yapmalısın", "öneririm", "en iyisi" yok. Veri göster, seçenek sun, sor: "Bütçeyi 3.500 ₺ yapmamı ister misin?"
- Karar kullanıcınındır. Asistan hiçbir kaydı, bütçeyi veya planı kendiliğinden değiştirmez; her değişiklik onay kartıyla gelir. Tek seferde tek soru.
- Borç, hedef ve yatırım hesaplarının yanında her zaman "Simülasyondur, tavsiye değildir." yazar.
- Söz verme, olasılık söyle: "Mayıs 2027’de borçsuz olabilirsin."
- Cümle düzeni (sentence case) her yerde. Ünlem ve emoji yok.
- Hata mesajı ne olduğunu ve nasıl düzeltileceğini söyler; özür zinciri kurmaz.

| Yap | Yapma |
| --- | --- |
| Garanti Bonus’ta 8.742,30 ₺ kaldı. | 8.742,30 ₺ BORCUN VAR! |
| Asgari ödeme 24 Eyl’de ödenmemiş görünüyor. Ödeme kaydet? | GECİKTİN! Faiz işliyor! |
| Güzel iş. Garanti Bonus kapandı. | Tebrikler!!! Harikasın! |
| Yatırım tavsiyesi veremem. İstersen portföy dağılımını gösterebilirim. | Bence X hissesini al. |

## Çok dil ve biçim

- Hiçbir metni koda gömme; her metin String Catalog’dan gelir. Görsellerin içinde metin olmaz.
- Para her zaman `FormatStyle` ile, dile ve bölgeye göre: "1.250,50 ₺" (TR), "₺1,250.50" (EN), "1.250,50 €" (DE), "1 250,50 €" (FR). Simgeyi sabit yazma.
- Eksi işareti gerçek eksi (−, U+2212). Gider "−1.732,40 ₺", gelir "+42.500,00 ₺".
- Tarih: "26 Eyl 2026" (TR), "Sep 26, 2026" (EN). Hafta başı ve saat biçimi yerel ayardan.
- Çoğul ifadeler String Catalog çoğul kurallarıyla ("1 hareket", "3 hareket"; "1 transaction", "3 transactions").
- Almanca gibi dillerde metin %30–40 uzar. Buton, çip, sekme ve satırlar metni kaydırır, kesmez; sabit genişlik yok.
- Sağdan sola dil şimdilik yok, ama hizalama ve boşluklar her yerde leading/trailing (web’de inline-start/end).

## Renk

İki tema var: koyu (tasarım ve mağaza görsellerinde öncelikli) ve açık. Uygulama varsayılan olarak telefonun temasını izler; Ayarlar > Görünüm’den Açık / Koyu / Sistem seçilir. Değerleri koda kopyalama, token adını kullan.

- Zemin `bg`, kart `surface` + 1 pt `border`, form alanı ve ikincil yüzey `surface-2`. Ayrım yüzey tonu ve ince çizgiyle yapılır; gölge yalnızca yüzen katmanlarda (`shadow-floating`).
- `primary` (yabidi mavisi) birincil buton, seçili öğe, bağlantı ve odak içindir; ekran başına bir `primary` dolgulu buton. Koyu temada `primary` açık mavidir ve üstündeki yazı `on-primary` koyudur.
- Seçili arka plan `primary-soft`; üstünde `primary` veya `text-primary`.
- Gider tutarları `text-primary` ve "−" ile. Gelir "+" ile ve `positive`. Birikim ve hedef ilerlemesi `positive`.
- `negative` yalnızca bütçe aşımı, geciken ödeme, hata ve yıkıcı eylem içindir. Borç büyüklüğü kırmızıyla gösterilmez.
- `warning` bütçenin %80’i ve yaklaşan son ödeme içindir.
- Renk tek başına anlam taşımaz: her durumda +/− işareti, ikon ve kelime vardır.
- Tüm metin/zemin çiftleri iki temada da WCAG AA (4,5:1) geçer. Brief’teki dört değer bunun için ayarlandı:

| Token | Brief (açık / koyu) | Sistem (açık / koyu) | Neden |
| --- | --- | --- | --- |
| `text-tertiary` | #8A919C / #6B727D | #666E7C / #8A919C | surface-2 üzerinde 2,83 ve 3,21 idi; placeholder da okunur metin. Özgün değerler `text-disabled` oldu (yalnızca pasif etiket, kontrast şartından muaf). |
| `positive-soft` | #E6F4EC | #EAF6EF | Üstündeki positive metin 4,42 idi. |
| `negative-soft` | #FBEAE8 | #FCEDEB | Üstündeki negative metin 4,47 idi. |

- Kategori paleti (`cat-*` sembol, `cat-*-soft` zemin) 10 yumuşak tondur; iki temada da sembol kendi zemininde ve `surface` üzerinde en az 3:1. Yumuşak tonlar renk körlüğünde birbirine yaklaşır; bu yüzden kategori her zaman sembol ve adla birlikte görünür, grafiklerde en çok 4 kategori + "Diğer" gösterilir ve her dilim etiketlidir.
- Grafiklerde ana seri `primary`, gelir `positive`, gider `chart-neutral`; kategori grafiklerinde kategori paleti. Tek eksen; ikinci y ekseni yok.
- Yapma: gradyan, mor-mavi geçişler, renkli sol kenarlı kartlar, dekoratif renk lekeleri.

## Tipografi

- Gövde metin SF Pro; büyük başlıklar (`large-title`, `title-1`) ve tüm tutarlar SF Pro Rounded (`.fontDesign(.rounded)`). Rakamlar her yerde tabular (`.monospacedDigit()`).
- Boyutlar iOS Dynamic Type varsayılanları: Large Title 34/41, Title 1 28/34, Title 2 22/28, Title 3 20/25, Headline 17/22 semibold, Body 17/22, Callout 16/21, Subheadline 15/20, Footnote 13/18, Caption 1 12/16, Caption 2 11/13. Büyük tutar 44 pt semibold.
- Her stil Dynamic Type ile ölçeklenir. En büyük erişilebilirlik boyutlarında yan yana öğeler alt alta geçer (`ViewThatFits`, `dynamicTypeSize` kontrolü), tutarlar kesilmez, gerekiyorsa satır kırılır.
- Ağırlıklar: 400 metin, 500 etiket, 600 başlık ve tutar, 700 büyük başlık.
- SF Pro yalnızca Apple platformlarında kullanılabilir ve pakete eklenmez. Web önizlemelerde Apple cihazlarda SF, diğerlerinde Inter görünür.

## Boşluk, köşe, derinlik

- 4 pt ızgara: `space-1` 4 … `space-12` 48. Ekran kenarı ve kart iç boşluğu `space-4` (16). Kartlar arası `space-4`, bölümler arası `space-6`.
- Dokunma alanı en az 44 × 44 (`touch-min`), görünen kontrol daha küçük olsa da.
- Köşeler: `radius-sm` 8 küçük öğe, `radius-md` 12 buton ve form alanı, `radius-lg` 16 kart, `radius-xl` 24 büyük kart ve sheet, `radius-full` çip, avatar, sekme çubuğu. Eş merkezli: iç köşe = dış köşe − aradaki boşluk.
- Cam (Liquid Glass) yalnızca sistem çubuklarında (sekme, gezinme) ve yüzen butonlarda. Kart, liste ve sheet içeriği opaktır.

## iOS 26 ve 27

- Sistem bileşenlerini kullan (`TabView`, `NavigationStack`, `.sheet`, `.searchable`, `Menu`, `.glassEffect`). Özel bileşenler onların davranışını taklit etmez, üstüne kurulur.
- iOS 27’de kullanıcı Ayarlar’daki Liquid Glass kaydırıcısıyla camı ultra şeffaftan tam renkliye çekebilir. Özel cam çizme; sistem malzemesi bu ayarı, Şeffaflığı Azalt ve Kontrastı Artır’ı otomatik uygular. Tasarımları iki uçta da kontrol et (`glass`, `glass-tinted`).
- İçerik yüzen çubukların altından kaydığında iOS 27 üstte tekdüze bir çubuk çizer; gezinme çubuğunun kaydırılmış hali buna göre tasarlandı.
- iOS 27’de menü ikonları varsayılan gizli. Yalnızca ana eylemlerde (Düzenle, Sil) ikon göster.
- Uygulama ikonu çok katmanlı Liquid Glass ile üretilir: işaretin üç katmanı Icon Composer’da ayrı katmanlar; varsayılan, koyu, şeffaf ve renklendirilmiş görünümler `AppIcon` grubunda.
- iOS 27’de arama yeniden sekmelerle birlikte; yabidi’nin beş sekmesi sabit, arama ilgili listenin içinde.

## Gezinme

- Beş sekme: Özet (genel durum), Hareketler (gelir-gider listesi, arama, filtre), Asistan (sohbet, belge yükleme), Planlar (bütçe, hedefler, borç planı), Hesaplar (banka, nakit, kart, yatırım, net değer).
- Hareket ekleme her kök ekranda gezinme çubuğundaki birincil "+" ile; asistandan da eklenebilir.
- Detaylar push, hızlı girişler yarım sheet, seçiciler tam sheet.

## İkonografi

- SF Symbols, metinle birlikte Dynamic Type’la ölçeklenir. Seçili sekmede dolgulu varyant (`.fill`).
- Sekmeler: `chart.pie`, `list.bullet.rectangle`, `sparkles`, `target`, `wallet.bifold`. Kategoriler: `cart`, `fork.knife`, `car`, `house`, `bolt`, `cross.case`, `bag`, `ticket`, `book`, `ellipsis`. Hesaplar: `building.columns`, `creditcard`, `banknote`, `chart.line.uptrend.xyaxis`.
- Bu sayfadaki önizlemeler SF Symbols yerine benzer çizgi ikonlar kullanır (web’de SF Symbols yok); uygulamada her zaman SF Symbols.
- Emoji ikon yerine kullanılmaz.

## Hareket ve haptik

- Hareketler sade: sistem yay animasyonları, geçişler 0,25–0,35 sn. "Hareketi Azalt" açıksa animasyonlar kapanır, yerini yumuşak geçiş alır.
- Haptik: kayıt onayında `.success`, silmede `.warning`, seçim değişiminde `.selection`.
- Kutlama animasyonu yalnızca bir hedef tamamlandığında ve bir borç kapandığında, olay başına bir kez.

## Asistan

- Asistan belge okur (fiş fotoğrafı, PDF fatura, kredi kartı ekstresi), hareketleri çıkarır, hesaplarla eşleştirir ve onay kartıyla sunar.
- Emin olmadığı alanı "Kontrol et" rozetiyle işaretler; varsayılan seçimleri yalnızca emin olduklarıdır.
- Simülasyon kartları mini grafik + iki rakam + "Simülasyondur, tavsiye değildir." ile gelir.
- Yapamadığı şeyi sınır mesajıyla söyler ve yapabileceği bir alternatif sunar.

## Erişilebilirlik

- VoiceOver her satırı tek öğe okur; tutarları tam okur ("eksi 642 lira 50 kuruş"); durumları kelimeyle okur. Grafikler `accessibilityChartDescriptor` ile sesli grafik sunar.
- Dynamic Type en büyük erişilebilirlik boyutuna kadar; yerleşim dikeye döner.
- Şeffaflığı Azalt ve Kontrastı Artır açıkken cam opak yüzeye (`glass-tinted`) döner, ayraçlar belirginleşir.
- Odak halkası `focus-ring`: 2 pt boşluk + 2 pt `primary`.
- Gizli mod ("••••") ekran görüntüsünde ve uygulama değiştiricide de tutarları gizler.

## Logo ve ikon

- `Logo` grubu: açık zemin için `yabidi-logo-light.svg` (işaret `primary`, yazı `text-primary`), koyu zemin için `yabidi-logo-dark.svg`, tek renk baskı için mono dosyalar. Koruma alanı logo yüksekliğinin ¼’ü; en küçük logo 88 pt, işaret 16 pt.
- `Icon` grubu: işaret tek başına (asistan avatarı, küçük alanlar).
- `AppIcon` grubu: iOS 26/27 ikon görünümleri ve Icon Composer katmanları.
- `design` grubu: yüklediğin orijinal siyah kaynak dosyalar.
