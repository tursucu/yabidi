package calc

import (
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// CategoryAmount kategori toplamı.
type CategoryAmount struct {
	Category string
	Amount   decimal.Decimal
}

// ExpenseByCategory gider hareketlerinin kategori toplamları (TRY), tutara göre
// büyükten küçüğe, eşitse kategori sırasıyla (Category.allCases). Sıfır toplam atılır.
func ExpenseByCategory(txs []store.Transaction, rates Rates) ([]CategoryAmount, MissingRates) {
	sums, missing := expenseSums(txs, rates)
	return sortedCategories(sums), missing
}

func sortedCategories(sums map[string]*apd.Decimal) []CategoryAmount {
	rank := map[string]int{}
	for i, c := range Categories() {
		rank[c] = i
	}
	keys := make([]string, 0, len(sums))
	for k, v := range sums {
		if v.Sign() != 0 {
			keys = append(keys, k)
		}
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := sums[keys[i]], sums[keys[j]]
		if c := a.Cmp(b); c != 0 {
			return c > 0
		}
		ri, oki := rank[keys[i]]
		rj, okj := rank[keys[j]]
		if oki != okj {
			return oki
		}
		if ri != rj {
			return ri < rj
		}
		return keys[i] < keys[j]
	})
	out := make([]CategoryAmount, len(keys))
	for i, k := range keys {
		out[i] = CategoryAmount{Category: k, Amount: wire(sums[k])}
	}
	return out
}

// LastMonthByCategory geçen ayın kategori harcamaları (AppStore.lastMonthByCategory,
// gerçek mod): içgörü ve rapor karşılaştırması.
func LastMonthByCategory(txs []store.Transaction, clk Clock, rates Rates) ([]CategoryAmount, MissingRates) {
	last := clk.AddMonths(-1, clk.CurrentMonth())
	return ExpenseByCategory(TransactionsInMonth(txs, last, clk), rates)
}

// CumulativeExpense from gününden başlayarak days gün boyunca günlük birikimli
// gider (ReportView.cumulative): i. eleman from + i günün sonundaki toplam.
func CumulativeExpense(txs []store.Transaction, from time.Time, days int, clk Clock, rates Rates) []decimal.Decimal {
	if days <= 0 {
		return nil
	}
	start := clk.StartOfDay(from)
	perDay := make([]*apd.Decimal, days)
	for i := range perDay {
		perDay[i] = zero()
	}
	for _, tx := range txs {
		if tx.Kind != KindExpense {
			continue
		}
		d := clk.DaysBetween(start, tx.Date)
		if d < 0 || d >= days {
			continue
		}
		if v, ok := rates.txBase(tx); ok {
			perDay[d] = add(perDay[d], v)
		}
	}
	out := make([]decimal.Decimal, days)
	running := zero()
	for i, v := range perDay {
		running = add(running, v)
		out[i] = wire(running)
	}
	return out
}

// LastMonthCumulative geçen ayın günlük birikimli harcaması, ayın gün sayısı
// kadar (AppStore.lastMonthCumulative, gerçek mod): rapor çizgisi.
func LastMonthCumulative(txs []store.Transaction, clk Clock, rates Rates) []decimal.Decimal {
	last := clk.AddMonths(-1, clk.CurrentMonth())
	return CumulativeExpense(TransactionsInMonth(txs, last, clk), last, clk.DaysInMonth(last), clk, rates)
}

// DaysLeftInMonth ay sonuna kalan gün, bugün hariç: max(0, gelecek ayın 1'ine
// kalan gün − 1) (AppStore.daysLeftInMonth). 26 Eylül → 4.
func DaysLeftInMonth(clk Clock) int {
	end := clk.AddMonths(1, clk.CurrentMonth())
	if d := clk.DaysBetween(clk.Today(), end) - 1; d > 0 {
		return d
	}
	return 0
}

// TodaysTransactions bugünün hareketleri, yeniden eskiye (AppStore.todaysTransactions).
func TodaysTransactions(txs []store.Transaction, clk Clock) []store.Transaction {
	var out []store.Transaction
	for _, tx := range txs {
		if clk.SameDay(tx.Date, clk.Today()) {
			out = append(out, tx)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	return out
}

// NetTotal hareketlerin net toplamı: gelir − gider, transfer 0 (DaySection.total,
// Özet'teki "Bugün" toplamı), TRY.
func NetTotal(txs []store.Transaction, rates Rates) (decimal.Decimal, MissingRates) {
	total := zero()
	var missing MissingRates
	for _, tx := range txs {
		if tx.Kind == KindTransfer {
			continue
		}
		v, ok := rates.txBase(tx)
		if !ok {
			missing.add(CurrencyOf(tx.Currency))
			continue
		}
		total = add(total, signed(v, tx.Kind))
	}
	return wire(total), missing
}

// DaySection bir günün hareketleri (AppStore.daySections).
type DaySection struct {
	// Day günün başlangıcı.
	Day time.Time
	// Transactions yeniden eskiye.
	Transactions []store.Transaction
	// Total gelir − gider (transfer 0), TRY.
	Total decimal.Decimal
}

// DaySections hareketleri günlere böler, en yeni gün önce.
func DaySections(txs []store.Transaction, clk Clock, rates Rates) []DaySection {
	groups := map[int64][]store.Transaction{}
	var days []time.Time
	for _, tx := range txs {
		day := clk.StartOfDay(tx.Date)
		k := day.Unix()
		if _, ok := groups[k]; !ok {
			days = append(days, day)
		}
		groups[k] = append(groups[k], tx)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].After(days[j]) })
	out := make([]DaySection, 0, len(days))
	for _, day := range days {
		items := groups[day.Unix()]
		sort.SliceStable(items, func(i, j int) bool { return items[i].Date.After(items[j].Date) })
		total, _ := NetTotal(items, rates)
		out = append(out, DaySection{Day: day, Transactions: items, Total: total})
	}
	return out
}
