// Package calc finans hesaplarının sunucudaki tek kopyasıdır. iOS'taki
// AppStore, DebtPlanner, Rules ve Formatting hesaplarını birebir taşır
// (docs/decisions/server-calculations.md, server-calculations-inventory.md).
// Telefon yalnızca gösterir; bakiye, toplam, bütçe durumu, borç planı gibi
// bütün rakamlar buradan gelir. Türkçe metin biçimleri (tutar, tarih, ekler)
// alt paket calc/tr'dedir.
//
// Girdiler depo modelleridir (store.Account, store.Transaction, store.Budget,
// store.Goal, store.RecurringPayment, store.FinanceState). Referans an ve
// kullanıcının saat dilimi Clock ile verilir (varsayılan Europe/Istanbul).
// Fonksiyonlar saftır: girdiye dokunmaz, depoya yazmaz, aynı girdiye aynı
// sonucu verir. Book aynı hesapları tek kullanıcının verisi üzerinde bir arada
// sunar (GraphQL görünümleri için).
//
// # Ondalık
//
// Tutarlar girişte ve çıkışta decimal.Decimal'dir (kablodaki ondalık metin).
// Hesap içeride github.com/cockroachdb/apd/v3 ile taban-10 yapılır. Neden apd:
// Swift Decimal taban-10'dur, en çok 38 anlamlı basamak tutar ve
// NSDecimalRound(.plain) yarımı sıfırdan uzağa yuvarlar. apd aynı modeli
// kurar: bağlam hassasiyeti 38 basamak, yuvarlama RoundHalfUp (yarım sıfırdan
// uzağa), bölme sabit ondalık basamakla değil anlamlı basamakla sınırlanır ve
// Swift gibi 38. basamaktan sonrasını atar (2/3 = 0.666…66). shopspring/decimal
// bölmeyi sabit 16 ondalık basamakla yapar, bu yüzden seçilmedi. Toplama,
// çıkarma ve çarpma kesindir; float hiçbir tutar hesabına girmez.
//
// Çıkan tutarlar Swift WireFormat.decimalString biçimindedir: en çok 8
// ondalığa yarım yukarı yuvarlanır, sondaki sıfırlar atılır, en az 2 ondalık
// yazılır ("8742.30", "17080.00", "0.33333333"). Oranlar (bütçe ilerlemesi,
// birikim oranı, geçen aya göre değişim) Swift'teki gibi float64'tür; kesin
// ondalık bölümün en yakın float64 değeridir. Tam sayı yüzdeler (Percent)
// kesin ondalıkla yarım yukarı yuvarlanır.
//
// Geçersiz ondalık metin 0 sayılır; depo yalnızca doğrulanmış değer yazar.
//
// # Takvim
//
// Clock iOS AppClock'un karşılığıdır: Gregoryen takvim, kullanıcının saat
// dilimi. Gün farkı takvim günüdür (saat farkı sayılmaz), ay eklemek ayın son
// gününe kırpar (31 Ocak + 1 ay = 28 Şubat), ay farkı Foundation Calendar'ın
// .month farkıyla aynıdır.
//
// # Para birimi
//
// Toplamlar taban para birimindedir (TRY). TRY dışı tutar Rates ile çevrilir:
// hareketin kayıtlı approxTRY değeri varsa o, yoksa tutar × kur (kuruşa
// yuvarlanır). Kuru bilinmeyen tutar toplama girmez ve MissingRates'te
// listelenir. iOS bugün para birimini yok sayıyor (her tutarı olduğu gibi
// topluyor); örnek veri yalnızca TRY olduğu için sonuçlar aynıdır.
package calc
