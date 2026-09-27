# Bütün hesaplamalar sunucuda, telefon yalnızca gösterir

**Karar (kurucu, 26 Eylül 2026):** "Tüm hesaplamalar sunucu tarafından gelmeli, hiçbir hesap telefondan yapılamaz, telefon sadece göstericidir. API bunun için var."

Bu, `data-on-server.md`'deki "iş kuralları şimdilik uygulamada" maddesinin yerine geçer.

## Bugün telefonda yapılan ve sunucuya taşınacak hesaplar
Kaynak: `ios/Shared/Model/AppStore.swift`, `DebtPlanner.swift`, `Rules.swift`.
- **Bakiye etkisi:** gider, gelir, transfer; kart ve kredide yön tersine döner. Düzenleme, silme, geri alma ve bölme de buna dahil.
- **Net değer:** varlık ve borç toplamları, bu ayki değişim, ay sonu kayıtları ve geçmiş.
- **Ay özetleri:**
  - gelir, gider, net, birikim oranı, geçen aya göre değişim;
  - geçen ayın kategori harcamaları;
  - rapor için günlük birikimli harcama serisi.
- **Bütçe:**
  - kategori harcaması, kalan tutar, doluluk yüzdesi ve durum (`BudgetState.classify`: %80 uyarı, aşım, sabit giderde ödendi);
  - Özet'teki en önemli uyarı;
  - varsayılan bütçe dağılımı.
- **Yaklaşan ödemeler:** 30 gün içinde ödemesi olan kart ve krediler, vade rozeti.
- **Hedefler:** ilerleme, gereken aylık birikim, tamamlanma.
- **Borç planı:** avalanche ve snowball simülasyonu, "ayda X ₺ fazla ödesem" senaryosu, kapanış tarihi, toplam faiz, kart asgari ödemesi.
- **Tekrarlayan ödemeler:** aylık toplam.
- **Sohbet bağlamı:** finans özeti artık sunucuda, sunucudaki veriden kurulur.

## Nasıl
- **API işlem yapar, telefon yalnızca ister.** Mutasyonlar işlem adıyla gelir: `addTransaction`, `updateTransaction`, `deleteTransaction`, `restoreTransaction`, `splitTransaction`, `addAccount`, `updateAccount`, `setAccountArchived`, `adjustBalance`, `setBudget`, `deleteBudget`, `createDefaultBudgets`, `addGoal`, `updateGoal`, `addMoneyToGoal`, `recordDebtPayment`, `setDebtStrategy`, tekrarlayan ödeme ve bildirim işlemleri, `updateProfile`.
  - Sunucu kuralları uygular: bakiye, tamamlanma, asgari ödeme.
  - Etkilenen hesaplanmış veriyi döndürür. Telefon bakiye ya da toplam göndermez.
- **Hesaplanmış görünümler (GraphQL):**
  - Özet: net değer, ay özeti, bütçe durumları, en önemli uyarı, yaklaşan ödemeler, bugünün hareketleri.
  - Hesaplar (bakiyeleriyle), hareketler (süzgeç ve sayfalama).
  - Bütçe (ay seçilebilir), hedefler, borçlar ve borç planı (strateji, bütçe ve ek ödeme parametreleriyle).
  - Rapor (ay), net değer geçmişi, tekrarlayanlar.
- **Aynı sonuç:** Go hesapları `spec/` örnekleriyle test edilir (`debt-plan.json`, `budget-thresholds.json`, `due-badges.json`, `format.json`, `chart-axis.json`). Böylece sonuçlar bugünkü uygulamayla aynı kalır; Android de aynı sunucuyu kullanır.
- **Telefon:** `AppStore` hesap yapmaz, sunucudan gelen değerleri tutar ve ekranlara verir.
  - Değişiklik isteği API'ye gider, yanıt gelince ekran güncellenir. İşlem sürerken düğmede bekleme göstergesi görünür.
  - Tutarı gösterme biçimi (`1.748,46 ₺`) ve sıralama gibi sunum işleri telefonda kalır.
- **Örnek veri modu:** yalnızca geliştiricinin önizleme ve ekran görüntüsü testleri içindir. Sabit, önceden hesaplanmış değerlerle çalışır; kullanıcıya açık yolda telefonda hesap yoktur.
- **Eşitleme:** `syncFinance` fark eşitlemesi işlem mutasyonlarına dönüşür. Ham kayıt yazan uçlar kaldırılır ya da yalnızca içe aktarma için kalır.

## Düzenli kurallar (varsayılan kararlar, 26 Eylül; değiştirilebilir)
- **Ay başı:** kullanıcının saatiyle her ayın 1'inde hedeflerin "bu ay biriktirilen" tutarı ve ücretsiz sohbet sayacı sıfırlanır. Ücretsiz sohbet sınırı ayda 10 mesajdır ve sunucu sayar.
- **Tekrarlayan ödeme:** eşleşen bir hareket girilince sonraki tarihe geçer (haftalık +7 gün, iki haftalık +14 gün, aylık +1 ay ay sonuna sıkıştırılarak, yıllık +1 yıl). Ödenmeden tarihi geçerse gün bitiminde yine bir sonraki tarihe geçer.
  - **Ayda iki kez** (27 Eylül): seri her ay D ve D + 15. gündedir. D sonraki tarihin gününden gelir: 1–15 o gün, 16–31 gün − 15, ayın son günü 15. D = 15'in eşi ayın son günüdür (ABD'de yaygın "15'i ve ay sonu" bordrosu); D + 15 ayı aşarsa (Şubat) ayın son günü. Örnekler ve testler: `spec/fixtures/recurrence.json`.
  - Aylık toplam: haftalık × 4, iki haftalık × 26 / 12, ayda iki kez × 2, yıllık ÷ 12.
- **Borç ödemesi:**
  - Kredide taksit tutarı kadar ödeme yapılınca ödenen taksit sayısı bir artar, sonraki ödeme tarihi bir ay ileri gider.
  - Kartta dönem ödemesi tamamlanınca son ödeme tarihi gelecek aya geçer, sonraki ödeme tutarı kalan borç olur, asgari ödeme yeniden hesaplanır.
  - Kredi bitince takvim temizlenir. Kartta borç sıfırlanınca ödenecek tutar boşalır, asgari 0 olur, dönem tarihi devam eder; ödenecek tutar olmadığı için hatırlatma gitmez.
- **Ay sonu net değer kaydı:** her işlemden sonra ve ay sonunda sunucu yazar.
- **Kurlar:** toplamlar TL'ye çevrilir. Şimdilik uygulamadaki sabit kurlar kullanılır (USD 46,20, EUR 50,10); canlıdan önce TCMB günlük kurlarına geçilir. Hareketin bakiyeye etkisi yazıldığı anda saklanır, sonradan kur değişince bakiye kaymaz.

## Sıra
1. Bildirim ve e-posta/telefon işi biter. O iş bütçe ve ödeme hesaplarını zaten sunucuda, ortak bir pakette (`internal/finance/calc`) kuruyor.
2. Hesaplar API'ye taşınır. `spec/` örnekleriyle testleri yazılır.
3. iOS yalnızca gösterir hale gelir.
4. Aile planı v2'de (`family-plan.md`) bunun üstüne kurulur; ortak hesap bakiyesini zaten sunucu hesaplar.
