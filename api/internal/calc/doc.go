// Package calc finans hesaplarının sunucudaki tek kopyasıdır. iOS'taki
// AppStore, DebtPlanner, Rules, Formatting ve ekranlardaki satır içi hesapları
// birebir taşır (docs/decisions/server-calculations.md,
// server-calculations-inventory.md). Telefon yalnızca gösterir; bakiye,
// toplam, bütçe durumu, borç planı, rapor gibi bütün rakamlar buradan gelir.
// Türkçe metin biçimleri (tutar, sayı, yüzde, tarih, ekler, eksen etiketi)
// alt paket calc/tr'dedir; örnek veri modunun görünümünü (spec/mock-view.json)
// calc/demoexport gerçek GraphQL sunucusundan üretir.
//
// Girdiler depo modelleridir (store.Account, store.Transaction, store.Budget,
// store.Goal, store.RecurringPayment, store.FinanceState). Referans an ve
// kullanıcının saat dilimi Clock ile verilir (varsayılan Europe/Istanbul).
// Fonksiyonlar saftır: girdiye dokunmaz, depoya yazmaz, aynı girdiye aynı
// sonucu verir. Book aynı hesapları tek kullanıcının verisi üzerinde bir arada
// sunar (GraphQL görünümleri); işlemler (AddTransaction, SplitTransaction,
// AddMoneyToGoal…) yalnızca değişen kayıtları döndürür.
//
// # Ondalık
//
// Tutarlar girişte ve çıkışta decimal.Decimal'dir (kablodaki ondalık metin).
// Hesap içeride github.com/cockroachdb/apd/v3 ile taban-10 yapılır. Neden apd:
// Swift Decimal taban-10'dur, en çok 38 anlamlı basamak tutar ve
// NSDecimalRound(.plain) yarımı sıfırdan uzağa yuvarlar. apd aynı modeli
// kurar: bağlam hassasiyeti 38 basamak, yuvarlama RoundHalfUp (yarım sıfırdan
// uzağa), büyük tamsayı katsayıyla kesin toplama, çıkarma ve çarpma.
// shopspring/decimal bölmeyi sabit 16 ondalık basamakla yapar ve bağlam
// (hassasiyet, yuvarlama kipi) tutmaz, bu yüzden seçilmedi. Float hiçbir tutar
// hesabına girmez.
//
// Bölme Swift'in kendi algoritmasıyla yapılır (swiftQuo): bölünen 10^38'le
// çarpılıp tam bölünür, 128 bitlik mantise sığana kadar kesilir, hiç
// yuvarlanmaz (2/3 = 0.666…66). Oranlar (bütçe ilerlemesi, birikim oranı,
// geçen aya göre değişim, ödenen oran) Swift'teki gibi float64'tür ve
// NSDecimalNumber.doubleValue'nun yöntemiyle çevrilir (swiftDouble); böylece
// son bitine kadar uygulamanın bugünkü değeriyle aynıdır.
//
// Çıkan tutarlar Swift WireFormat.decimalString biçimindedir: en çok 8
// ondalığa yarım yukarı yuvarlanır, sondaki sıfırlar atılır, en az 2 ondalık
// yazılır ("8742.30", "17080.00", "0.33333333"). Tam sayı yüzdeler (Percent)
// kesin ondalıkla yarım yukarı yuvarlanır. Geçersiz ondalık metin 0 sayılır;
// depo yalnızca doğrulanmış değer yazar.
//
// # Takvim
//
// Clock iOS AppClock'un karşılığıdır: Gregoryen takvim, kullanıcının saat
// dilimi, hafta Pazartesi başlar (ABD ve Kanada'da Pazar: ClockFor, Market).
// Gün farkı takvim günüdür (saat farkı
// sayılmaz), ay eklemek ayın son gününe kırpar (31 Ocak + 1 ay = 28 Şubat), ay
// farkı Foundation Calendar'ın .month farkıyla aynıdır.
//
// # Para birimi
//
// Toplamlar taban para birimindedir: Rates'in tabanı, kullanıcının
// profile.baseCurrency'si (Rates.In); verilmezse TRY. Taban dışındaki tutar
// Rates ile çevrilir: taban TRY iken hareketin kayıtlı approxTRY değeri varsa
// o, yoksa kurla (tablo TRY üzerindendir; tutar × kur(birim) / kur(taban),
// kuruşa yuvarlanır). Kuru bilinmeyen tutar toplama girmez ve MissingRates'te
// listelenir; bakiye etkisinde kur yoksa işlem MissingRateError ile reddedilir.
// nil Rates TRY taban ve telefondaki sabit kurlardır (PhoneRates). Gerçek
// sunucu kullanıcının tabanını verir: ledger.Derive kurları profile.baseCurrency
// ile kurar (Rates.In; kullanıcı seçmediyse ülkeden, ülke de yoksa TRY); ABD
// ve Kanada örnek görünümlerinde taban örnek profilin para birimidir
// (calc/demoexport). iOS bugün para birimini yok sayıyor
// (her tutarı olduğu gibi topluyor); örnek veri tek para birimli olduğu için
// sonuçlar aynıdır.
//
// # Örnek veri modu
//
// Book.Fixed doluysa (DemoFixed) geçmiş, geçen ayın kategori harcaması ve
// birikimli serisi, bütçe önerisinin ortalaması ve tekrarlayan ödemenin önceki
// fiyatı iOS MockData'nın sabit değerlerinden gelir; gerçek kullanıcıda nil.
//
// # Swift'ten bilinçli farklar
//
//   - Para birimi çevrimi (yukarıda).
//   - Yıllık rapor 1 Ocak'tan (ilk hareketin ayından) başlar; iOS gerçek
//     modda 6 aylık geçmişle sınırlıydı.
//   - RemoveMoneyFromGoal hedef tamamlanmıyorsa tamamlanma tarihini siler
//     (iOS geri almada silmiyordu).
//   - Üsleri 19 ve daha çok farklı iki sayının bölümünde Swift önce
//     NSDecimalNormalize yapar; tutarlarda bu durum oluşmadığı için taşınmadı.
package calc
