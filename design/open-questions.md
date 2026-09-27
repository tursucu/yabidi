# Açık sorular: tasarım, handoff ve kod

26 Eylül 2026. `design/icons.json`, `enums.json` ve `screens.json` hazırlanırken çıkan kararlar.

Karşılaştırılan kaynaklar: tasarım sistemi (`design/system`), canvas'taki 47 `Yb*` ekran, `yabidi iOS · Geliştirici Handoff.md` ve `ios/` kodu. Satır numaraları bugünkü koda göredir; kod değiştikçe kayabilir. Handoff'un kendi "Açık sorular" listesi (fiyatlar, açık bankacılık, Face ID süresi, atasözü) burada tekrarlanmadı.

Her başlıkta soru, nerede görüldüğü, seçenekler ve öneri var. Karar verilince başlığın altına **Karar:** satırı ekleyin; JSON dosyaları ve kod ona göre güncellenir.

## Ölçüler

### 1. Sekme etiketi boyutu

- **Soru:** Sekme etiketi 11/13 mü, 10/12 mi?
- **Nerede:** Handoff.md:97 ve :204 (`caption-2` 11/13, 500); `TabBar/README.md:8`; `bundle.css:82` (`.yb-tab` 10/12). Kod sistem `TabView` kullanıyor (`MainTabView.swift:21–45`); boyutu iOS belirliyor.
- **Seçenekler:** A) 11/13; CSS düzelir. B) 10/12; handoff ve README düzelir. C) iOS'ta sistem boyutu; belgeler "sistem etiketi" der.
- **Öneri:** C. iOS'ta etikete boyut verilmez. CSS önizleme için 10/12 kalır. Android'de Material 3 gezinme çubuğunun kendi etiketi (12 sp) kullanılır.

### 2. Sayfa noktaları: 7 pt mi, 8 pt mi?

- **Soru:** Tanıtımdaki sayfa noktası kaç pt?
- **Nerede:** Handoff.md:155 (8 pt, etkin 20 pt); `bundle.css:422–423` (7 px, etkin 20 px); YbLaunch (7 px); `LaunchView.swift:128` (7 pt).
- **Seçenekler:** A) 7 pt; yalnız handoff düzelir. B) 8 pt; CSS, canvas ve kod düzelir.
- **Öneri:** A. Tasarım sistemi, canvas ve kod 7 diyor. Android'de 7 dp.

### 3. Kutlama halkası boyutu

- **Soru:** Kutlama halkası kaç pt?
- **Nerede:** Handoff.md:222 ("80–100 pt"); `bundle.css:436` ve `:439` (halka 112, çekirdek 80); YbPaidOff (140 / 100); kod `Feedback.swift:135, 139` (112 / 80) ve `PlanCelebration.swift:22–23` (1,25 kat → 140 / 100).
- **Seçenekler:** A) Her yerde 112 / 80. B) İki boy: kart içinde 112 / 80, tam ekranda 140 / 100 (bugünkü kod). C) Handoff'taki 80–100 aralığı.
- **Öneri:** B. İki token olsun: `celebration-md` (112 / 80) ve `celebration-lg` (140 / 100). Handoff'taki "80–100" çekirdek çapı olarak yazılsın.

### 4. Gezinme çubuğunda ikon sınırı

- **Soru:** Özet'teki 3 ikon + "+" kurala aykırı. Hangisi değişecek?
- **Nerede:** `NavigationBar/README.md:7` ve `:13` (en fazla 2 ikon + 1 birincil, toplam 3 eylem); Handoff.md:205; `SummaryScreen` önizlemesi (gizle, profil, "+"); YbHome (gizle, zil, profil, "+"); `HomeView.swift:43–80`.
- **Seçenekler:** A) Kural 3 ikon + 1 birincil olur. B) Gizli mod düğmesi Net değer kartına taşınır; çubukta zil, profil ve "+" kalır. C) Zil Profil ekranına taşınır.
- **Öneri:** B. `NetWorthCard/README.md:8` ve önizlemesi göz düğmesini zaten kartta çiziyor. Bildirim görünür kalır, kural bozulmaz. Hesaplar'da da aynı düzen kullanılır.

### 5. Küçük düğmelerde dokunma alanı

- **Soru:** 32–36 pt düğmelerin dokunma alanı nasıl tamamlanacak?
- **Nerede:** Tasarım: sheet başlık düğmeleri 36 pt (YbAdd, YbFilter, YbSplit, YbPaywall); gezinme kapsülündeki ikonlar 36 pt genişlik (`bundle.css:76`); gönder düğmesi 32 pt (`bundle.css:386`); Net değer kartındaki göz 32 pt. Kod: `PaywallView.swift:71–73` doğru (36 görünür, 44 alan); sheet başlıkları sistem toolbar'ı; `AssistantView.swift:199` (mikrofon) ve `:216–218` (gönder) 32 × 44.
- **Seçenekler:** A) Görünür boyut aynı kalır; dokunma alanı her yerde en az 44 × 44 pt (Android 48 × 48 dp). B) Görünür düğme 44 pt'ye büyür.
- **Öneri:** A. Kural README'ye yazılsın. Asistan giriş çubuğundaki mikrofon ve gönder alanı 44 × 44 olsun.

### 6. Boş durum başlığı: title-1 mi, title-3 mü?

- **Soru:** Boş durum başlığı `title-1` (28) mi, `title-3` (20) mü?
- **Nerede:** Handoff.md:86 ve `tokens.json:495` (`title-1` "boş durum başlıkları"); `bundle.css:413` (`.yb-empty h4` 20/25); kod `Feedback.swift:80` (`.title3`).
- **Seçenekler:** A) `title-3`; boş durum kart içinde de kullanılıyor. B) `title-1`. C) İki stil: kart içinde `title-3`, tam ekran ilk kullanımda `title-1`.
- **Öneri:** A. Handoff ve `tokens.json` açıklaması düzelsin.

### 7. Token dışı tutar boyutları

- **Soru:** 36 pt ve 24 pt tutarlar token olsun mu?
- **Nerede:** YbGoals ve YbRecurring `amount-lg`'yi 36/44 ile eziyor; YbWidgets `amount-md`'yi 24/30 ile eziyor. Kod `PlanGoalsSection.swift:42` ve `RecurringView.swift:109` (`ybAmountLarge(base: 36)`).
- **Seçenekler:** A) Yeni tokenlar: `amount-lg-compact` 36/44 ve `amount-widget` 24/30. B) Hepsi var olan tokenlara döner (44 ya da 28).
- **Öneri:** A. Hangi durumda 36 kullanılacağı README'ye yazılsın.

### 8. Yarım sheet mi, tam sheet mi?

- **Soru:** Hareket ekle ve ödeme kaydet hangi yükseklikte açılır?
- **Nerede:** `Sheet/README.md:6` ve `design/system/README.md:82` (hızlı işler yarım sheet, örnek "hareket ekle"); Handoff.md:183 (YbAdd tam sheet) ve :189 (YbPayment "sheet"). Canvas'ta bütün sheet'ler tam yükseklik. Kodda hepsi `.large` (`AddTransactionView.swift:116`, `PlanSupport.swift` › `planSheetStyle`); yalnız para ekle ve limit düzenleme `.medium`.
- **Seçenekler:** A) Form içeren her sheet büyük; tek alanlı hızlı işler orta. B) README'deki gibi hareket ekle yarım sheet.
- **Öneri:** A. README'deki örnek düzelsin. Android'de büyük sheet tam yükseklik `ModalBottomSheet` olur.

## Renk

### 9. `cat-brown-soft` ile `cat-orange-soft` aynı

- **Soru:** Eğitim ve Yeme-içme rozetlerinin zemini aynı renk. Bilerek mi?
- **Nerede:** `tokens.json:308` ve `:420` (koyu #3F2717, açık #FEECE1, iki temada da aynı); Handoff.md:68 ve :75.
- **Etki:** Sembol renkleri de yakın (#EEA471 / #B1917B). Renk körlüğünde iki kategori karışır.
- **Seçenekler:** A) Bilerek; belgeye not düşülür. B) `cat-brown-soft` için ayrı, daha nötr bir ton. Örnek: koyu #332820, açık #F3ECE6 (sembol bunlar üzerinde 4,9:1 ve 5,9:1).
- **Öneri:** B. Tonu tasarımcı seçer; 3:1 kontrolü yeniden yapılır.

### 10. Kamera ekranında sabit renkler

- **Soru:** Kamera ekranı hangi tokenları kullanacak?
- **Nerede:** YbCamera işaretlemesi sabit HEX kullanıyor: #000000, #1A1D22, #E9EBEF, #9AA1AC, #5B6270, #7A9CFF, #FFFFFF, #EDEFF2. Kod koyu temaya zorlayıp tokenları kullanıyor ama zemin ve deklanşör sabit: `CameraView.swift:26, 32, 194–195, 221` (`Color.black`, `Color.white`).
- **Seçenekler:** A) Kamera için temadan bağımsız tokenlar: `camera-bg` (#000), `camera-control` (#FFF); vizör ve kâğıt için var olan tokenlar; köşeler koyu tema `primary`. B) Kodun bugünkü yolu: koyu tema tokenları + sabit siyah/beyaz.
- **Öneri:** A. Tasarım işaretlemesi token adlarına döner; Android aynı tokenları kullanır.

### 11. "Diğer" dilimi rengi

- **Soru:** Kategori halkasında "Diğer" dilimi `cat-gray` mı, `chart-neutral` mı?
- **Nerede:** `CategoryDonut/README.md:6` ve YbReport (`cat-gray`); Handoff.md:53 (`chart-neutral`, "Diğer dilimi"); kod `ReportView.swift:596` (`chart-neutral`).
- **Seçenekler:** A) `cat-gray`; Diğer kategorisinin rozetiyle aynı. B) `chart-neutral`; gider serisiyle aynı.
- **Öneri:** A. `chart-neutral` gider çubuğunda kalsın; handoff ve kod düzelsin.

## İkonlar

### 12. Aynı kavrama farklı ikon: kredi, hedef bildirimi, hesap bildirimi

- **Soru:** Bu üç yerde tek ikon hangisi olsun?
- **Nerede:**
  - Kredi: model ve listeler `building.columns` (`Models.swift:101`, YbAccounts, YbDebts); hesap ekle seçicisi `doc.text` (`AddAccountView.swift:146`, YbAddAccount).
  - Hedef bildirimi: model `target` (`Models.swift:300`); ekran kodu `flag.fill` (`NotificationsView.swift:162`); canvas çizgi `flag` (YbNotifications).
  - Hesap bildirimi (banka bağlantısı koptu): model `wifi.slash` (`Models.swift:301`); canvas bağlantı hatasında `exclamation-circle-fill` bant ve `xmark-circle` rozet çiziyor; `wifi-slash` tasarımda çevrimdışı bandı.
- **Seçenekler:** Kredi: A) `bank` her yerde; handoff'taki hesap sembolleri listesi de 6 türe 5 sembol veriyor. B) `doc-text` her yerde; ekstreyle karışır. C) Yeni sembol (ör. `turkishlirasign.bank.building`, Android `request_quote`). Hedef: `target` ya da `flag`. Hesap: `exclamation-circle-fill` ya da `wifi-slash`.
- **Öneri:** Kredi `bank`; seçicide alt satır ayırır. Hedef `target`; Planlar sekmesiyle aynı, `flag` tasarım setinden çıkar. Hesap bildirimi `exclamation-circle-fill` (negatif); `wifi-slash` yalnız çevrimdışı için.

### 13. Kilit ve durum ikonları: dolu mu, çizgi mi?

- **Soru:** Handoff `lock.fill` ve dolu durum ikonları diyor; tasarım çoğunlukla çizgi çiziyor. Kural ne?
- **Nerede:** Handoff.md:337 (`lock.fill`, `checkmark.circle.fill`…). Tasarım: `i-lock` çizgi (YbWelcome, YbPaywall, YbSettings, Badge "Premium’da"); `i-lock-fill` hiç kullanılmıyor; rozetlerde çizgi `check-circle`, "Kontrol et"te çizgi üçgen. Kod: kilit çizgi (`SettingsView.swift:221, 227`, `PaywallView.swift:87`); rozetlerde dolu (`TransactionRow.swift:76`, `DebtDetailView.swift:386`, `PlanGoalsSection.swift:90`, `PlanBudgetSection.swift:271`).
- **Seçenekler:** A) Karo ve avantaj listesi ikonları çizgi; rozet, bant ve satır içi hata ikonları dolu. B) Her yerde tasarımdaki gibi çizgi. C) Her yerde dolu.
- **Öneri:** A. Kilit karo ve avantaj ikonu olduğu için çizgi kalır; handoff'taki `lock.fill` yalnız "kilitli özellik" rozetinde kullanılır. "Kontrol et" rozeti için tek ikon: dolu üçgen (`warn-fill`, uyarı tonu).

### 14. `arrow-up-right` ne anlatıyor?

- **Soru:** Bu ok gider yönü mü, artış mı?
- **Nerede:** Handoff.md:335 (gider `arrow.up.right`). Canvas'ta artış: YbHome, YbAccounts, YbGoals, YbRecurring (zam rozeti), YbWidgets. Kod da artış için kullanıyor (`HomeView.swift:115`, `AccountsView.swift:84`, `AccountDetailView.swift:150`, `PlanGoalsSection.swift:46`, `RecurringView.swift:200`, `YabidiWidgets.swift:178`) ve azalış için `arrow.down.right` ekliyor (tasarımda yok). Gider satırında ok değil kategori rozeti var.
- **Seçenekler:** A) Artış göstergesi; handoff'tan "gider yönü" çıkar, tasarım setine `arrow-down-right` eklenir. B) Gider yönü; artış için başka ikon.
- **Öneri:** A.

### 15. Seçili sekmede dolu ikon: Asistan ve Planlar

- **Soru:** `sparkles` ve `target` için SF Symbols'ta dolu varyant yok. Seçili sekme nasıl görünecek?
- **Nerede:** `design/system/README.md:86` ve `TabBar/README.md` (seçili sekmede `.fill`). Tasarım `sparkles-fill` ve `target-fill` çiziyor. SF Symbols'ta `sparkles.fill` ve `target.fill` yok; iOS'ta bu iki sekme seçiliyken de çizgi kalır. Material Symbols'ta dolu varyant var (FILL ekseni).
- **Seçenekler:** A) iOS'ta çizgi kalır; seçim renk ve zeminle anlaşılır. B) Özel SF sembolü (custom symbol) çizilir.
- **Öneri:** A. Dolu çizimler Android için kalır; iOS notu handoff'a yazılır.

### 16. "Fişten" rozeti

- **Soru:** "Fişten" rozeti nötr mü, AI tonunda mı?
- **Nerede:** YbTxDetail `doc-text` nötr; YbAssistantReceipt `sparkles` AI tonu. Kod aynı ikiliği taşıyor: `TransactionDetailView.swift:145` ve `AssistantCardViews.swift:464`. Hareket listesi satırı bu rozeti hiç göstermiyor (`TransactionRow.swift:72–79`).
- **Seçenekler:** A) Nötr + `doc-text`; "Ekstreden" gibi bir kaynak rozeti. B) AI tonu + `sparkles`.
- **Öneri:** A. AI tonu yalnız "AI ile eklendi" için kalsın. Satırdaki rozet sırası `enums.json` › `transactionBadges`.

## Davranış ve içerik

### 17. Gizli modda tutar: "•••• ₺" mi, "••••" mı?

- **Soru:** Gizli modda para birimi simgesi kalsın mı?
- **Nerede:** `Amount/README.md:10` ("para birimi simgesi kalır"); Amount, AccountCard ve AccountRow önizlemeleri "•••• ₺". Handoff.md:243 ve `design/system/README.md:110` yalnız "••••" diyor. Kod simgeyi de gizliyor: `AppStore.swift:333` (`money()` → `Fmt.hidden`), `Formatting.swift:99`, `Display.swift:341` (`AmountText`).
- **Seçenekler:** A) "•••• ₺": simge kalır, işaret (+ / −) gizlenir. B) "••••": her şey gizli.
- **Öneri:** A. Çoklu para biriminde tutarın birimi anlaşılır, tutar sızmaz. Kodda tek yerde (`AppStore.money`) değişir; Android aynı kuralı izler. Ekran okuyucu "gizli tutar" der.

### 18. Yaklaşan ödeme eşiği: 7 gün mü, 30 gün mü?

- **Soru:** Son ödeme ne zaman `warning` olur?
- **Nerede:** `UpcomingPaymentCard/README.md:6` (7 gün ve altı). Kod iki pencereyi kural olarak yazmış: `Rules.swift:18` (`DueRule.debtWindow` 30, kart ve kredi) ve `:20` (`soonWindow` 7, tekrarlayan ve Özet). Ekranlar da öyle: 7 gün `AppStore.swift:26` (tarih karosu) ve `RecurringView.swift:221`; 30 gün `PlanSupport.swift:176`, `PlanDebtsSection.swift:278`, `AccountsView.swift:276` (rozetler). Canvas da ikiye bölünmüş: 16 gün kalan Garanti Bonus ödemesi YbHome'da nötr, YbAccounts, YbDebts ve YbDebtDetail'de uyarı rozetli.
- **Seçenekler:** A) Her yerde 7 gün. B) Her yerde 30 gün. C) Bugünkü kod: borçta 30, diğerlerinde 7 gün; README buna göre yazılır.
- **Öneri:** A. Aynı ödeme Özet'te nötr, Hesaplar'da uyarı görünmemeli. 30 gün yalnız Özet'teki "Yaklaşan" listesinin penceresi kalsın. Eşikler `enums.json` › `dueTones`.

### 19. "+" düğmesinin anlamı sekmeye göre değişiyor

- **Soru:** Kök ekrandaki birincil "+" her yerde hareket mi ekler?
- **Nerede:** Handoff.md:168 ve `design/system/README.md:81` (her kökte "+" hareket ekler). Canvas'ta Planlar "+" Yeni hedef ya da Borç ekle, Hesaplar "+" Hesap ekle; Asistan'da "+" yok. Kod `PlansView.swift:57`: Bütçe bölümünde de Yeni hedef açıyor (etiketi "Yeni plan").
- **Seçenekler:** A) "+" her yerde hareket ekler; bölüm eylemleri içerikte düğme olur. B) "+" bağlama göre değişir; handoff düzelir.
- **Öneri:** B. Bütçe bölümünde "+" gizlensin ya da "Bütçe ekle" olsun; "Yeni plan" etiketi belirsiz.

### 20. Karşılama: YbWelcome mu, YbLaunch son karesi mi?

- **Soru:** Giriş düğmelerinin üstünde tanıtım kaydırıcısı mı, avantaj listesi mi var?
- **Nerede:** YbWelcome (başlık "Paranı konuşarak yönet." + 3 avantaj); YbLaunch son karesi (3 sayfalık kaydırıcı); Handoff.md:148–149 ve :155 kaydırıcıyı tarif ediyor. Kod `LaunchView.swift` kaydırıcıyı çiziyor; YbWelcome yerleşimi kodda yok.
- **Seçenekler:** A) Kaydırıcı (bugünkü kod); YbWelcome canvas'tan kalkar ya da metni kaydırıcıya taşınır. B) YbWelcome; kaydırıcı kalkar. C) İkisi: ilk açılışta kaydırıcı, çıkış yaptıktan sonra animasyonsuz YbWelcome.
- **Öneri:** A. Handoff'taki zaman çizelgesiyle ve prototiple aynı.

### 21. Apple ve Google ile giriş düğmeleri

- **Soru:** Resmi düğmeler mi, özel çizim mi?
- **Nerede:** Handoff.md:339 (resmi dosyalar, `ASAuthorizationAppleIDButton`). Kod `LaunchView.swift:140` `apple.logo` ile özel düğme çiziyor (SF'de bu sembol yalnız Apple ile Giriş için); `:150` Google için "G" harfi. Canvas'ta kesikli yer tutucu.
- **Seçenekler:** A) iOS'ta sistem `SignInWithAppleButton`, Google için resmi düğme ve logo. B) Özel stil, resmi logo dosyasıyla.
- **Öneri:** A. Android'de Google için Credential Manager düğmesi. Android'de Apple ile giriş olacak mı, ayrıca karar gerekir.

### 22. Filtre: "Transfer" ve "Son 3 ay"

- **Soru:** Filtre seçeneklerinde tasarım mı, kod mu geçerli?
- **Nerede:** YbFilter: Tür'de "Transfer", Tarih'te "Son 3 ay". Kod: `Router.swift:127` (`TransactionFilter.Kind` yalnız all / expense / income), `FilterView.swift:81` (Bu ay, Geçen ay, Özel ay menüsü). Kodda ek olarak Kaynak (`FilterView.swift:154`) ve "Kontrol bekleyenler" (`:174`) filtresi var; tasarımda yok.
- **Seçenekler:** A) Tasarımdakiler koda eklenir, koddaki ekler tasarıma işlenir. B) Kod olduğu gibi kalır, tasarım güncellenir.
- **Öneri:** A. Anahtarlar `enums.json` › `transactionFilterKinds`.

### 23. Kullanıcı kategorisi ("Yeni")

- **Soru:** Kullanıcı kendi kategorisini ekleyebilecek mi?
- **Nerede:** `CategoryPicker/README.md:9` (son hücre "Yeni", paletten renk); YbCategorySheet ("Yeni" ve "Seyahat" hücreleri). Kodda kapalı liste: `Models.swift:5` (`Category`), `TxCategorySheet.swift`. API taslağında da kapalı enum: `api/graph/draft/finance.graphqls:32` (`CategoryKey`).
- **API etkisi:** Kategori kapalı bir anahtar listesi mi, yoksa kullanıcı kaydı (id, ad, renk, ikon) mı?
- **Seçenekler:** A) v1'de yok; "Yeni" hücresi tasarımdan kalkar. B) v1'de var; API'de sistem ve kullanıcı kategorileri.
- **Öneri:** A. `CategoryKey` sistem kategorileri için kalır; kullanıcı kategorisi gelince harekete ayrı bir alan (ör. `customCategoryId`) eklenir, var olan anahtarlar bozulmaz.

### 24. Hedef simgesi

- **Soru:** Hedefin simgesi olacak mı, nasıl saklanacak?
- **Nerede:** Tasarımda hedef simgesi yok (YbNewGoal, YbGoals). Kod simge seçici ekledi (`NewGoalView.swift:28–31`) ve simgeyi SF adıyla saklıyor (`Models.swift:246`, `Goal.symbol: String`). API taslağı da SF adı bekliyor (`api/graph/draft/finance.graphqls:195–196`); Android bu adı çizemez. Mock'taki `sun.max` seçicide yok; `iphone` Apple'ın kısıtlı sembolü.
- **Seçenekler:** A) Simge kalır; API platformdan bağımsız anahtar saklar (`enums.json` › `goalIcons`). B) Simge kalkar (tasarım gibi).
- **Öneri:** A. Simge kutlama ve para ekle ekranında kullanılıyor. `iphone` yerine `smartphone`.

### 25. Silme metni "kalıcı" diyor ama geri alınabiliyor

- **Soru:** Tekli silme geri alınabilir mi?
- **Nerede:** YbDeleteConfirm ve `TxComponents.swift:413` ("kalıcı olarak silinecek"). Silmeden sonra "Silindi · Geri al" bandı çıkıyor (`TransactionDetailView.swift`, `TransactionsView.swift`). Handoff.md:231 geri almayı "toplu silmede" diyor; `Toast/README.md` "silmede her zaman" diyor.
- **Seçenekler:** A) Geri al kalır; metinden "kalıcı olarak" çıkar. B) Tekli silmede geri al kalkar.
- **Öneri:** A. Metin: "Mahalle Market · −642,50 ₺ silinecek. Bağlı fiş de kaldırılır."

### 26. Bant süresi

- **Soru:** Eylemsiz bant kaç saniye kalır?
- **Nerede:** `Toast/README.md:6` (4 sn, eylem varsa 6 sn); Handoff.md:230 (6 sn); kodda her bant 6 sn (`MainTabView.swift:168`).
- **Seçenekler:** A) README: eylemsiz 4 sn, "Geri al"lı 6 sn. B) Her bant 6 sn.
- **Öneri:** A. Kod ve handoff düzelir.

### 27. Para, yüzde ve metin yerelleştirmesi

- **Soru:** Karar verilmiş (String Catalogs ve `FormatStyle`, `docs/decisions/tech-stack.md`); kod ne zaman uyacak?
- **Nerede:** Handoff "Biçimlendirme ve yerelleştirme" (simge sabit yazılmaz). Kod `Formatting.swift:65` (`tr_TR` sabit) ve `:85–97` (simge elle sona ekleniyor); String Catalog yok, metinler koda gömülü. YbAccounts'ta "+2,4%" yazıyor; Türkçe kural "%2,4" (kod doğru).
- **Seçenekler:** A) Şimdi: `Fmt` cihaz diline bağlanır, String Catalog açılır. B) v1 yalnız Türkçe çıkar, diğer diller sonra.
- **Öneri:** A. Android aynı anahtarlarla (`strings.xml`) başlayacak. `enums.json`'daki İngilizce başlıklar taslak (`enDraft`). Canvas'taki "+2,4%" düzelsin.

## Android

### 28. Android yazı tipi

- **Soru:** SF Pro ve SF Pro Rounded yerine ne kullanılacak?
- **Nerede:** `design/system/README.md:60` (SF Pro yalnız Apple platformlarında); `tokens.json:446` web yedeği olarak Inter tanımlı. Tutarlar ve büyük başlıklar yuvarlak yüz istiyor.
- **Seçenekler:** A) Inter (metin) + Nunito (tutar, `large-title`, `title-1`); ikisi de OFL lisanslı. B) Yalnız Inter; tutarlarda tabular rakam (`tnum`). C) Sistem Roboto Flex + yuvarlak için Google Sans Flex (yuvarlaklık ekseni; lisans ve sürüm doğrulanmalı).
- **Öneri:** A. Inter zaten web yedeği. Nunito'da tabular rakam desteği doğrulanmalı; yoksa tutarlarda B. Boyutlar sp; Dynamic Type yerine sistem yazı ölçeği.

### 29. Android ikon seti

- **Soru:** Material Symbols Rounded eşlemesi onaylanıyor mu?
- **Nerede:** `design/icons.json` (97 kayıt, hepsi `materialVerified: false`). İyi karşılığı olmayanlar: `faceid` (→ `fingerprint`, yalnız anlamca), `apple.logo` (yok), `questionmark.folder` (→ `folder_off`). Taç için `workspace_premium`, hedef için `track_changes` önerildi; Material'de `crown` ve `target` adları varsa onlar kullanılır.
- **Seçenekler:** A) Material Symbols Rounded, ağırlık 400, optik boy 20/24, seçili sekmede FILL=1. B) Tasarım sprite'ındaki SVG'lerden özel set.
- **Öneri:** A. Android geliştirici adları doğruladıkça `materialVerified: true` yapar. Taşma menüsü dikey üç nokta (`more_vert`), geri `arrow_back`.

### 30. Android dokunma alanı ve sekme çubuğu

- **Soru:** 44 pt kuralı ve cam sekme çubuğu Android'de nasıl olacak?
- **Nerede:** `design/system/README.md:65` ve Handoff.md:311 (en az 44 × 44 pt); Material'de en az 48 × 48 dp. Liquid Glass Android'de yok (`TabBar/README.md`).
- **Seçenekler:** Dokunma: A) `touch-min` platforma göre: iOS 44 pt, Android 48 dp. B) Her yerde 48. Sekme çubuğu: A) Material 3 gezinme çubuğu, opak `surface` / `glass-tinted`. B) Yüzen kapsül taklidi.
- **Öneri:** İkisinde de A. Görünür boyutlar (32 / 44 / 50) değişmez, yalnız dokunma alanı büyür. Seçili sekmede `primary-soft` gösterge ve FILL=1 ikon.

### 31. ConfirmDialog: ortada diyalog mu, alttan sayfa mı

- **Karar (kurucu, 26 Eylül):** Onaylar popover ya da ortada uyarı kutusu olarak değil, alttan açılan sayfa olarak sorulur. iOS'ta `YBConfirmDialog` bu şekilde yapıldı; çıkış, hesap silme, arşivleme ve hareket silme bunu kullanıyor.
- **Nerede:** `design/system/components/ConfirmDialog/preview.html` hâlâ ortada `yb-alert` gösteriyor.
- **Yapılacak:** Claude Design'da ConfirmDialog önizlemesi sayfa olarak güncellenir: üstte 56 pt `negative-soft` daire içinde ikon, `title-3` soru başlığı, `subheadline` gövde, tam genişlik yıkıcı fiil düğmesi ve altında nötr "Vazgeç". Android'de `ModalBottomSheet`.
- **Formlar:** "Değişiklikleri at" onayı da sayfa (kurucu, 26 Eylül: "popup değil"); iptal düğmesi "Düzenlemeye devam et".

## Profil

### 32. Avatar, profil bilgileri ekranı ve kurulumun ad adımı

- **Soru:** Kişi avatarı (fotoğraf ya da baş harfler), "Profil bilgileri" ekranı ve kurulumdaki "Adın ne?" adımı nasıl görünecek?
- **Nerede:** Tasarım sisteminde avatar bileşeni ve profil düzenleme ekranı yok. Kod (27 Eylül, kurallar: `docs/decisions/auth-and-notifications.md` §1):
  - `YBAvatar` (`ios/Yabidi/DesignSystem/Display.swift`; `registry.json` › helpers › Avatar; Android `YbAvatar`): fotoğraf varsa daire içinde fotoğraf; yoksa `primary-soft` daire üstünde `primary` baş harfler (SF Pro Rounded kalın, boyun %40'ı); o da yoksa kişi ikonu. Ayarlar başlığında 64 pt, profil ekranında 96 pt.
  - Ayarlar başlığı: avatar, ad soyad (yoksa `primary` renkte "Adını ekle"), e-posta ve "Profili düzenle"; başlığın tamamı profil ekranını açar.
  - `ProfileView.swift` ("Profil bilgileri"): fotoğraf seç, değiştir, kaldır (onay alttan sayfa); Ad, Soyadı, E-posta satırları. Ad ve soyadı `ProfileNameSheet`'te, e-posta `EmailChangeView.swift`'te değişir (yeni adres → 6 haneli kod; `CodeEntryView` yeniden kullanılır).
  - `OnbNameStep.swift` (`YbOnbName`): yalnızca sunucuda ad yoksa kurulumun ilk adımı; ilerleme çubuğu o zaman 5 parça.
- **Seçenekler:** A) Claude Design'da `Avatar` bileşeni (boylar; fotoğraf, baş harf ve ikon hâlleri; gerekirse düzenleme rozeti) ile bu üç ekran tasarlanır, kod ona uyar. B) Bugünkü kod kalır, tasarım sistemine işlenir.
- **Öneri:** A.
  - Avatar Özet'in gezinme çubuğundaki profil düğmesinde de kullanılabilir (bugün kişi ikonu).
  - Fotoğraf ortadan kare kırpılıyor; "Taşı ve ölçekle" adımı istenirse tasarlanmalı.
  - Ad adımı 4 adımlık kuruluma 5. adım ekliyor. Alternatif: adı kurulumun sonunda ya da ilk Özet'te sormak.

## Asistan

### 33. Sesli sohbet modu

- **Soru:** Sesli sohbet (konuşarak sorma, cevabı sesli dinleme) ve sesle yazma nasıl görünecek?
- **Nerede:** Tasarım sisteminde yok. Kod (27 Eylül; `registry.json` › helpers › VoicePanel):
  - Başlıkta dalga düğmesi (`waveform`; açıkken `waveform.circle.fill`) sesli sohbeti açıp kapatır. Giriş çubuğundaki mikrofonun VoiceOver eylemi de "Sesli sohbeti başlat".
  - Açıkken giriş çubuğunun yerinde cam panel (`AsstVoicePanel`, `Features/Assistant/Voice/VoiceViews.swift`): solda çıkış (X), ortada durum ("Dinliyorum", "Gönderildi", "Konuşuyorum", "Kartı onayla ya da vazgeç", "Mesaj hakkın doldu", "Dinlemeyi durdurdum", "Duraklatıldı") ve canlı metin, sağda ana düğme (dinlerken gönder, okurken sustur, duraklamışken dinle) ve dört çubuklu ses düzeyi. Başlarken ve biterken haptik.
  - Davranış: yaklaşık 1,2 sn sessizlikte gönderir; cevap cümle cümle okunur; okurken dokunmak susturur ve dinlemeye döner; onay kartı gelince kart onaylanana ya da vazgeçilene kadar bekler; 30 sn konuşma olmazsa duraklar; gizli modda tutarlar okunmaz ("gizli tutar", sonunda bir kez nedeni); sekme ya da uygulama değişince kapanır; telefon görüşmesi ya da Siri gelince duraklar, kulaklık çıkınca okuma durur.
  - Sesle yazma: mikrofona dokununca konuşma yazma alanına canlı yazılır; durdur düğmesinin çevresinde ses düzeyi halkası; metin düzeltilip elle gönderilir.
  - İzinler ilk dokunuşta `PermissionPrimer` sayfasıyla istenir; izin kapalıysa Ayarlar'a yönlendiren sayfa.
- **Seçenekler:** A) Claude Design'da `VoicePanel` bileşeni (durumlar: açılıyor, dinliyor, gönderildi, konuşuyor, kart bekliyor, duraklatıldı, hak doldu, ses tanınamadı) ve başlık düğmesi tasarlanır; kod ona uyar. B) Tam ekran sesli mod (büyük dalga, sohbet arkada). C) Bugünkü panel kalır, tasarım sistemine işlenir.
- **Öneri:** A. Sohbet görünür kalmalı (kartlar sesli sohbette de onaylanıyor), panel giriş çubuğunun yerini alsın. Tasarımda: durum metinleri, ses düzeyi göstergesi, Hareketi Azalt hâli, VoiceOver sırası, karanlık mod.

### 34. Yapay zeka onay sayfası ve "Asistan ve yapay zeka" ekranı

- **Soru:** Onay sayfasının metni ve "Asistan ve yapay zeka" ekranı nasıl görünecek; metin hukuken yeterli mi?
- **Nerede:** Kod (27 Eylül; `docs/decisions/launch-v1.md` §8–9):
  - Onay sayfası (`VoiceViews.swift` › `AsstConsentPrimer`, `YBPermissionPrimer` ile): "Asistan yapay zekayla çalışır"; mesaj, sohbet geçmişi, hatırlanan bilgiler ve finans özeti (toplamlar, bütçe, hedef, borç, hesap adları, harcama yapılan yerler) Anthropic'in Claude modeline gider; üç madde (yalnızca metin gider, ses kaydı çıkmaz, e-posta ve kart numarası gitmez; tavsiye yok, onaysız değişiklik yok; Profil › Asistan ve yapay zeka'dan yönetilir); "Kabul et ve devam et" / "Şimdi değil"; alt satırda gizlilik politikası bağlantısı. Kabul sunucuya sürümüyle yazılır (`/v1/me/ai-consent`); sunucu onaysız sohbeti geri çevirir.
  - Profil › "Asistan ve yapay zeka" (`AssistantSettingsView.swift`): paylaşım anahtarı (kapatma onayı alttan sayfa), hafıza listesi (tek tek ya da hepsini sil), sohbet geçmişini sil, gizlilik politikası.
  - Tasarım sisteminde bu ekran ve onay sayfasının bu hâli yok; mevcut bileşenlerle yapıldı.
- **Seçenekler:** A) Metin hukukla gözden geçirilir, Claude Design'da iki ekran tasarlanır, kod ona uyar. B) Bugünkü hâl kalır.
- **Öneri:** A. Gizlilik politikası Anthropic'i alt işleyen olarak ve giden veri türlerini aynı sözlerle yazmalı; "Anthropic modeli bununla eğitmez" cümlesi Anthropic'in ticari koşullarıyla doğrulanınca eklenebilir.

### 35. Destek kaynakları (kriz kartı)

- **Soru:** Model `show_support_resources` çağırınca gösterilen numara ve kurumlar doğru ve onaylı mı?
- **Nerede:** `AssistantToolCardViews.swift` › `AsstSupportResources`, cihazın bölgesine göre: ABD ve Kanada 988; Birleşik Krallık Samaritans 116 123; Almanya TelefonSeelsorge 0800 111 0 111; diğerleri (Türkiye dahil) 112. Borç için NFCC (ABD), Credit Counselling Canada, StepChange (BK), Schuldnerberatung (DE); Türkiye'de ayrı kurum yok.
- **Seçenekler:** A) Her pazar için numaralar kaynağıyla doğrulanır, ülke profillerine (`spec/`) taşınır ve kart oradan okur; Türkiye için kumar ve borç kaynağı eklenir. B) Bugünkü liste kalır.
- **Öneri:** A. Yayından önce kurucu onayı gerekli; numaralar metinde değil kartta, aranabilir bağlantı olarak durur.
