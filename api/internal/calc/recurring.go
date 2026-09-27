package calc

import (
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// RecurringMonthlyTotal duraklatılmamış tekrarlayan giderlerin aylık toplamı
// (AppStore.recurringMonthlyTotal): haftalık × 4, iki haftalık × 26 / 12
// (yılda 26 ödeme; kuruşa yuvarlanır), ayda iki kez × 2, aylık × 1, yıllık /
// 12 (kuruşa yuvarlanır). Gelirler ve bilinmeyen sıklık sayılmaz.
func RecurringMonthlyTotal(items []store.RecurringPayment) decimal.Decimal {
	total := zero()
	for _, r := range items {
		if r.IsIncome || r.IsPaused {
			continue
		}
		total = add(total, recurringMonthly(r))
	}
	return wire(total)
}

func recurringMonthly(r store.RecurringPayment) *apd.Decimal {
	amount := num(r.Amount)
	switch r.Frequency {
	case FrequencyWeekly:
		return mul(amount, fromInt(4))
	case FrequencyBiweekly:
		return roundTo(quo(mul(amount, fromInt(26)), fromInt(12)), 2)
	case FrequencySemimonthly:
		return mul(amount, fromInt(2))
	case FrequencyMonthly:
		return amount
	case FrequencyYearly:
		return roundTo(quo(amount, fromInt(12)), 2)
	}
	return zero()
}

// RecurringKey eşleştirme anahtarı: Türkçe küçük harf, baş ve sondaki boşluk atılır.
func RecurringKey(s string) string {
	return strings.TrimFunc(strings.ToLowerSpecial(unicode.TurkishCase, s), unicode.IsSpace)
}

// RecurringMatches hareket tekrarlayan ödemeye karşılık geliyor mu
// (TxRecurring.matches): transfer değil; gelir/gider türü aynı; giderde
// kategori aynı; başlıklar (küçük harf) biri diğerinin başıysa ("Elektrik
// faturası" ↔ "Elektrik"). 3 harften kısa başlıklar tam eşit olmalı.
func RecurringMatches(r store.RecurringPayment, tx store.Transaction) bool {
	if tx.Kind == KindTransfer || (tx.Kind == KindIncome) != r.IsIncome {
		return false
	}
	if !r.IsIncome && tx.Category != r.Category {
		return false
	}
	a, b := RecurringKey(r.Title), RecurringKey(tx.Title)
	if utf8.RuneCountInString(a) < 3 || utf8.RuneCountInString(b) < 3 {
		return a == b && a != ""
	}
	return strings.HasPrefix(b, a) || strings.HasPrefix(a, b)
}

// RecurringFor hareketin eşleştiği ilk tekrarlayan ödemenin sırası; yoksa −1.
func RecurringFor(items []store.RecurringPayment, tx store.Transaction) int {
	for i, r := range items {
		if RecurringMatches(r, tx) {
			return i
		}
	}
	return -1
}

// NextMonthlyDate tekrarlayan ödemenin ilk aylık tekrarı: tarihten bir ay
// sonrası, bugünü geçene kadar birer ay eklenir (TxRecurring.nextMonthly).
func NextMonthlyDate(after time.Time, clk Clock) time.Time {
	today := clk.Today()
	next := clk.AddMonths(1, after)
	for !next.After(today) {
		next = clk.AddMonths(1, next)
	}
	return next
}

// maxRecurringSteps yeni serinin ilk tarihi aranırken en çok dönem (haftalıkta
// ~40 yıl); bozuk tarihte döngüyü sınırlar.
const maxRecurringSteps = 2080

// NextRecurringDate hareketten açılan serinin ilk tarihi: hareketin tarihinden
// dönem adımlarıyla (RecurringStep) bugünden sonraki ilk tarih. Aylık ve
// bilinmeyen sıklık NextMonthlyDate'tir (uygulamanın bugünkü kuralı).
func NextRecurringDate(frequency string, after time.Time, clk Clock) time.Time {
	if frequency == FrequencyMonthly || !KnownFrequency(frequency) {
		return NextMonthlyDate(after, clk)
	}
	today := clk.Today()
	for k := 1; k <= maxRecurringSteps; k++ {
		if next := RecurringStep(frequency, after, k, clk); next.After(today) {
			return next
		}
	}
	return NextMonthlyDate(after, clk)
}

// RecurringSync hareketin tekrarlayan işaretine göre yapılacak değişiklik
// (TxRecurring.sync). Add doluysa eklenir, RemoveID doluysa o kayıt silinir.
type RecurringSync struct {
	Add      *store.RecurringPayment
	RemoveID string
}

// SyncRecurring hareket kaydedilince tekrarlayan listesini günceller: hareket
// tekrarlayan işaretliyse ve eşleşen kayıt yoksa yeni kayıt açılır (sıklık
// frequency, boşsa aylık; ilk tarih NextRecurringDate); işaret kaldırıldıysa
// (original işaretliydi) eşleşen kayıt silinir. Eşleşme önce yeni hâle, yoksa
// eski hâle göre aranır (ad değişse de aynı seri). Var olan serinin sıklığı
// değişmez. Transferde değişiklik yoktur.
func SyncRecurring(items []store.RecurringPayment, tx store.Transaction, original *store.Transaction, frequency string, clk Clock, newID string) RecurringSync {
	if tx.Kind == KindTransfer {
		return RecurringSync{}
	}
	i := RecurringFor(items, tx)
	if i < 0 && original != nil {
		i = RecurringFor(items, *original)
	}
	if tx.IsRecurring {
		if i >= 0 {
			return RecurringSync{}
		}
		if !KnownFrequency(frequency) {
			frequency = FrequencyMonthly
		}
		return RecurringSync{Add: &store.RecurringPayment{
			UserID: tx.UserID, ID: newID, Title: tx.Title, Amount: tx.Amount, Category: tx.Category,
			AccountID: tx.AccountID, Frequency: frequency, NextDate: NextRecurringDate(frequency, tx.Date, clk),
			IsIncome: tx.Kind == KindIncome,
		}}
	}
	if original != nil && original.IsRecurring && i >= 0 {
		return RecurringSync{RemoveID: items[i].ID}
	}
	return RecurringSync{}
}

// LatestRecurringTransaction ödemeye karşılık gelen en son hareket (ayda ya da
// month nil ise tümünde; TxRecurring.latestTransaction). Yoksa false.
func LatestRecurringTransaction(r store.RecurringPayment, txs []store.Transaction, month *time.Time, clk Clock) (store.Transaction, bool) {
	pool := txs
	if month != nil {
		pool = TransactionsInMonth(txs, *month, clk)
	}
	var best store.Transaction
	found := false
	for _, tx := range pool {
		if !RecurringMatches(r, tx) {
			continue
		}
		if !found || best.Date.Before(tx.Date) {
			best, found = tx, true
		}
	}
	return best, found
}

// RecurringPaid bu ay ödenmiş tekrarlayan gider ve karşılık gelen hareket.
type RecurringPaid struct {
	Payment       store.RecurringPayment
	TransactionID string
}

// RecurringOverview Tekrarlayan ödemeler ekranının rakamları (RecurringView).
type RecurringOverview struct {
	// Paid duraklatılmamış giderlerden bu ay karşılığı olan hareket bulunanlar (liste sırasıyla).
	Paid []RecurringPaid
	// Upcoming bu ay henüz ödenmemişler, sonraki tarihe göre (eşitse liste sırası).
	Upcoming []store.RecurringPayment
	// PaidTotal ödenenlerin planlanan tutarları toplamı ("Bu ay ödendi"; gerçek
	// harcanan tutar değil).
	PaidTotal decimal.Decimal
	// MonthlyTotal RecurringMonthlyTotal.
	MonthlyTotal decimal.Decimal
	// IncomeShare aylık toplamın bu ayki gelire yüzdesi ("Gelirinin %35’i");
	// gelir yoksa nil.
	IncomeShare *int
	// ActiveCount duraklatılmamış tekrarlayan gider sayısı.
	ActiveCount int
}

// RecurringOverviewOf tekrarlayan ödemelerin ay görünümü.
func RecurringOverviewOf(items []store.RecurringPayment, txs []store.Transaction, clk Clock, rates Rates) RecurringOverview {
	month := clk.CurrentMonth()
	inMonth := TransactionsInMonth(txs, month, clk)
	out := RecurringOverview{MonthlyTotal: RecurringMonthlyTotal(items)}
	paidTotal := zero()
	for _, r := range items {
		if r.IsIncome || r.IsPaused {
			continue
		}
		out.ActiveCount++
		if tx, ok := LatestRecurringTransaction(r, inMonth, nil, clk); ok {
			out.Paid = append(out.Paid, RecurringPaid{Payment: r, TransactionID: tx.ID})
			paidTotal = add(paidTotal, num(r.Amount))
		} else {
			out.Upcoming = append(out.Upcoming, r)
		}
	}
	sort.SliceStable(out.Upcoming, func(i, j int) bool { return out.Upcoming[i].NextDate.Before(out.Upcoming[j].NextDate) })
	out.PaidTotal = wire(paidTotal)
	income := MonthFlowsOf(txs, month, clk, rates).Income
	if num(income).Sign() > 0 {
		p := Percent(out.MonthlyTotal, income)
		out.IncomeShare = &p
	}
	return out
}
