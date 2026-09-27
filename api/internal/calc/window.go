package calc

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Sohbet özetinin (FinanceSnapshotBuilder) harcama pencereleri: son 30 gün,
// bu hafta ve geçen hafta. Sohbet bağlamı artık sunucudaki veriden kurulur;
// toplamlar, bütçe, hedef, borç ve plan satırları Book'tan gelir.

// SpendMerchant bir yerdeki harcama (başlığa göre, büyük/küçük harf duyarsız).
type SpendMerchant struct {
	// Name en yeni hareketteki yazım (CleanName ile temizlenmiş).
	Name   string
	Amount decimal.Decimal
	Count  int
}

// SpendWindow bir tarih aralığındaki gider dağılımı.
type SpendWindow struct {
	// From ve To aralığın ilk ve son günü (YYYY-MM-DD, ikisi dahil).
	From, To string
	Total    decimal.Decimal
	// ByCategory tutara göre büyükten küçüğe (eşitse kategori sırası), en çok 11.
	ByCategory []CategoryAmount
	// TopMerchants tutar, sayı, ad sırasıyla en çok n yer (n = 0 ise yok).
	TopMerchants []SpendMerchant
}

// WeekStart t'nin haftasının ilk günü, 00:00: takvimin haftası (varsayılan
// Pazartesi, AppClock firstWeekday = 2; ABD ve Kanada'da Pazar, WithWeekStart).
func (c Clock) WeekStart(t time.Time) time.Time {
	day := c.StartOfDay(t)
	offset := (int(day.Weekday()) - int(c.firstDay) + 7) % 7
	return c.AddDays(-offset, day)
}

// SpendWindowOf from ve to günleri dahil gider dağılımı (FinanceSnapshotBuilder.window).
// Gider: kind expense ve kategori income değil. merchants > 0 ise en çok
// harcanan yerler (TopMerchants değil: başlıklar Türkçe küçük harfe göre
// gruplanır, ad en yeni hareketinki).
func SpendWindowOf(txs []store.Transaction, from, to time.Time, merchants int, clk Clock, rates Rates) SpendWindow {
	lower := clk.StartOfDay(from)
	upper := clk.AddDays(1, clk.StartOfDay(to))
	var items []store.Transaction
	for _, tx := range txs {
		if tx.Kind == KindExpense && tx.Category != CategoryIncome && !tx.Date.Before(lower) && tx.Date.Before(upper) {
			items = append(items, tx)
		}
	}
	sums, _ := expenseSums(items, rates)
	total := zero()
	for _, v := range sums {
		total = add(total, v)
	}
	cats := sortedCategories(sums)
	if len(cats) > 11 {
		cats = cats[:11]
	}
	w := SpendWindow{From: lower.Format(dayKey), To: clk.StartOfDay(to).Format(dayKey), Total: wire(total), ByCategory: cats}
	if merchants > 0 {
		w.TopMerchants = spendMerchants(items, rates, merchants)
	}
	return w
}

func spendMerchants(items []store.Transaction, rates Rates, n int) []SpendMerchant {
	type group struct {
		name   string
		amount *apd.Decimal
		count  int
	}
	sorted := append([]store.Transaction(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Date.After(sorted[j].Date) })
	groups := map[string]*group{}
	var keys []string
	for _, tx := range sorted {
		name := CleanName(tx.Title, "")
		if name == "" {
			continue
		}
		v, ok := rates.txBase(tx)
		if !ok {
			continue
		}
		key := strings.ToLowerSpecial(unicode.TurkishCase, name)
		g, found := groups[key]
		if !found {
			g = &group{name: name, amount: zero()}
			groups[key] = g
			keys = append(keys, key)
		}
		g.amount = add(g.amount, v)
		g.count++
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := groups[keys[i]], groups[keys[j]]
		if c := a.amount.Cmp(b.amount); c != 0 {
			return c > 0
		}
		if a.count != b.count {
			return a.count > b.count
		}
		return a.name < b.name
	})
	if len(keys) > n {
		keys = keys[:n]
	}
	out := make([]SpendMerchant, 0, len(keys))
	for _, k := range keys {
		g := groups[k]
		out = append(out, SpendMerchant{Name: g.name, Amount: wire(g.amount), Count: g.count})
	}
	return out
}

// CleanName sohbet özetindeki ad temizliği (FinanceSnapshotBuilder.clean):
// kontrol karakterleri ve açılı parantezler atılır, boşluklar tekleşir, en çok
// 60 karakter; sonuç boşsa fallback.
func CleanName(text, fallback string) string {
	var b strings.Builder
	for _, r := range text {
		if unicode.IsControl(r) || r == '<' || r == '>' {
			continue
		}
		b.WriteRune(r)
	}
	collapsed := strings.Join(strings.Fields(b.String()), " ")
	if rs := []rune(collapsed); len(rs) > 60 {
		collapsed = string(rs[:60])
	}
	if collapsed == "" {
		return fallback
	}
	return collapsed
}
