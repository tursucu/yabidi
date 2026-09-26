package calc

import (
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// ReportPeriod rapor dönemi.
type ReportPeriod string

// Rapor dönemleri.
const (
	// ReportWeek son 7 gün (bugün dahil).
	ReportWeek ReportPeriod = "week"
	// ReportMonth bu ay.
	ReportMonth ReportPeriod = "month"
	// ReportYear bu yıl.
	ReportYear ReportPeriod = "year"
)

// ReportBar bir gün ya da ayın gelir ve gider çubuğu.
type ReportBar struct {
	// Key gün (YYYY-MM-DD, hafta) ya da ay (YYYY-MM).
	Key       string
	Income    decimal.Decimal
	Expense   decimal.Decimal
	IsCurrent bool
}

// ReportSlice gider dilimi.
type ReportSlice struct {
	// Category boşsa kalanların toplamıdır ("Diğer"; other kategorisi de buradadır).
	Category string
	Amount   decimal.Decimal
	// Share = Amount / CategoryTotal (Swift doubleValue).
	Share float64
}

// ReportPoint çizgi noktası.
type ReportPoint struct {
	// X 1'den başlar.
	X int
	// Key noktanın günü (YYYY-MM-DD) ya da ayı (YYYY-MM, yıl).
	Key   string
	Value decimal.Decimal
}

// ReportSeries çizgi: "main" bu dönem, "alt" karşılaştırma.
type ReportSeries struct {
	ID     string
	Points []ReportPoint
}

// ReportMerchant en çok harcanan yer (başlığa göre).
type ReportMerchant struct {
	Title string
	// Category en son hareketin kategorisi.
	Category            string
	Count               int
	Total               decimal.Decimal
	LatestTransactionID string
}

// Report Rapor ekranının bütün rakamları (ReportView, HomeReportSnapshot).
type Report struct {
	Period ReportPeriod
	// From ve To dönemin ilk ve son günü (YYYY-MM-DD, ikisi dahil).
	From, To string
	Income   decimal.Decimal
	Expense  decimal.Decimal
	Net      decimal.Decimal
	// SavingsRate Net / Income; gelir yoksa nil.
	SavingsRate   *float64
	Bars          []ReportBar
	Categories    []ReportSlice
	CategoryTotal decimal.Decimal
	Series        []ReportSeries
	// XMax x ekseninin son değeri.
	XMax      int
	Merchants []ReportMerchant
	// MissingRates kuru bilinmediği için sayılmayan para birimleri.
	MissingRates MissingRates
}

const dayKey = "2006-01-02"

// Report dönem raporu.
//   - Hafta: son 7 gün (bugün dahil); çubuklar günler; dilimler ve yerler o
//     günlerin gideri; çizgiler son 7 gün (main) ve önceki 7 gün (alt)
//     birikimli harcama; x 7.
//   - Ay: bu ay; çubuklar geçmişin son en çok 5 ayı + bu ay; dilimler ve yerler
//     bu ayın gideri; çizgiler bu ay bugüne kadar (main) ve geçen ayın tamamı
//     (alt; geçen ay harcama yoksa yok) birikimli harcama; x ayın gün sayısı ile
//     geçen ayın uzunluğunun büyüğü.
//   - Yıl: bu yılın önceki ayları (YearHistory; örnek modda sabit geçmiş) + bu
//     ay; gelir ve gider bunların toplamı; dilimler 1 Ocak'tan bu ayın sonuna
//     giderler (örnek modda bu ay + sabit geçen ay); çizgi ay sonu net
//     değerleri ve bugünkü net değer; yerler takvim yılının giderleri; x nokta
//     sayısı, en az 2.
func (b *Book) Report(period ReportPeriod) Report {
	switch period {
	case ReportWeek:
		return b.weekReport()
	case ReportYear:
		return b.yearReport()
	}
	return b.monthReport()
}

func (b *Book) weekReport() Report {
	clk, rates, txs := b.Clock, b.Rates, b.State.Transactions
	today := clk.Today()
	start := clk.AddDays(-6, today)
	end := clk.AddDays(1, today)
	previous := clk.AddDays(-7, start)
	inRange := TransactionsBetween(txs, start, end)
	r := Report{Period: ReportWeek, From: start.Format(dayKey), To: today.Format(dayKey)}
	income := sumKind(inRange, KindIncome, rates, &r.MissingRates)
	expense := sumKind(inRange, KindExpense, rates, &r.MissingRates)
	r.setTotals(income, expense)
	for i := 0; i < 7; i++ {
		day := clk.AddDays(i, start)
		items := TransactionsBetween(inRange, day, clk.AddDays(1, day))
		r.Bars = append(r.Bars, ReportBar{
			Key:       day.Format(dayKey),
			Income:    wire(sumKind(items, KindIncome, rates, &r.MissingRates)),
			Expense:   wire(sumKind(items, KindExpense, rates, &r.MissingRates)),
			IsCurrent: i == 6,
		})
	}
	sums, missing := expenseSums(inRange, rates)
	r.MissingRates.merge(missing)
	r.setCategories(sums)
	r.Series = []ReportSeries{
		{ID: "alt", Points: points(CumulativeExpense(txs, previous, 7, clk, rates), previous, clk)},
		{ID: "main", Points: points(CumulativeExpense(txs, start, 7, clk, rates), start, clk)},
	}
	r.XMax = 7
	r.Merchants = TopMerchants(expensesOf(inRange), rates, 3)
	return r
}

func (b *Book) monthReport() Report {
	clk, rates, txs := b.Clock, b.Rates, b.State.Transactions
	month := clk.CurrentMonth()
	today := clk.Today()
	flows := b.CurrentMonth()
	r := Report{Period: ReportMonth, From: month.Format(dayKey), To: today.Format(dayKey), MissingRates: flows.MissingRates}
	r.setTotals(num(flows.Income), num(flows.Expense))
	var previous []MonthSummary
	for _, h := range b.History() {
		if h.Month.Before(month) {
			previous = append(previous, h)
		}
	}
	if len(previous) > 5 {
		previous = previous[len(previous)-5:]
	}
	for _, h := range previous {
		r.Bars = append(r.Bars, ReportBar{Key: h.Key, Income: h.Income, Expense: h.Expense})
	}
	r.Bars = append(r.Bars, ReportBar{Key: flows.Key, Income: flows.Income, Expense: flows.Expense, IsCurrent: true})
	inMonth := TransactionsInMonth(txs, month, clk)
	sums, missing := expenseSums(inMonth, rates)
	r.MissingRates.merge(missing)
	r.setCategories(sums)
	last := clk.AddMonths(-1, month)
	lastValues := b.LastMonthCumulative()
	hasLast := false
	for _, v := range lastValues {
		if Sign(v) > 0 {
			hasLast = true
		}
	}
	if hasLast {
		var pts []ReportPoint
		for i, v := range lastValues {
			pts = append(pts, ReportPoint{X: i + 1, Key: clk.AddDays(i, last).Format(dayKey), Value: v})
		}
		r.Series = append(r.Series, ReportSeries{ID: "alt", Points: pts})
	}
	elapsed := clk.Day(today)
	r.Series = append(r.Series, ReportSeries{ID: "main", Points: points(CumulativeExpense(txs, month, elapsed, clk, rates), month, clk)})
	r.XMax = clk.DaysInMonth(month)
	if hasLast && len(lastValues) > r.XMax {
		r.XMax = len(lastValues)
	}
	r.Merchants = TopMerchants(expensesOf(inMonth), rates, 3)
	return r
}

func (b *Book) yearReport() Report {
	clk, rates, txs := b.Clock, b.Rates, b.State.Transactions
	month := clk.CurrentMonth()
	today := clk.Today()
	year := month.Year()
	jan := clk.Date(year, time.January, 1, 0, 0)
	flows := b.CurrentMonth()
	r := Report{Period: ReportYear, From: jan.Format(dayKey), To: today.Format(dayKey), MissingRates: flows.MissingRates}
	var history []MonthSummary
	if b.Fixed != nil {
		for _, h := range b.Fixed.History {
			if h.Month.Year() == year && h.Month.Before(month) {
				history = append(history, h)
			}
		}
	} else {
		history = YearHistory(b.State, clk, rates)
	}
	income, expense := num(flows.Income), num(flows.Expense)
	for _, h := range history {
		income, expense = add(income, num(h.Income)), add(expense, num(h.Expense))
		r.Bars = append(r.Bars, ReportBar{Key: h.Key, Income: h.Income, Expense: h.Expense})
	}
	r.setTotals(income, expense)
	r.Bars = append(r.Bars, ReportBar{Key: flows.Key, Income: flows.Income, Expense: flows.Expense, IsCurrent: true})

	var sums map[string]*apd.Decimal
	var missing MissingRates
	if b.Fixed != nil {
		sums, missing = expenseSums(TransactionsInMonth(txs, month, clk), rates)
		if clk.AddMonths(-1, month).Year() == year {
			for _, c := range b.Fixed.LastMonthByCategory {
				if cur, ok := sums[c.Category]; ok {
					sums[c.Category] = add(cur, num(c.Amount))
				} else {
					sums[c.Category] = num(c.Amount)
				}
			}
		}
	} else {
		sums, missing = expenseSums(TransactionsBetween(txs, jan, clk.AddMonths(1, month)), rates)
	}
	r.MissingRates.merge(missing)
	r.setCategories(sums)

	var pts []ReportPoint
	for i, h := range history {
		pts = append(pts, ReportPoint{X: i + 1, Key: h.Key, Value: h.NetWorth})
	}
	pts = append(pts, ReportPoint{X: len(pts) + 1, Key: flows.Key, Value: b.NetWorth().Net})
	r.Series = []ReportSeries{{ID: "main", Points: pts}}
	r.XMax = len(pts)
	if r.XMax < 2 {
		r.XMax = 2
	}
	var yearExpenses []store.Transaction
	for _, tx := range txs {
		if tx.Kind == KindExpense && tx.Date.In(clk.Location()).Year() == year {
			yearExpenses = append(yearExpenses, tx)
		}
	}
	r.Merchants = TopMerchants(yearExpenses, rates, 3)
	return r
}

func (r *Report) setTotals(income, expense *apd.Decimal) {
	net := sub(income, expense)
	r.Income, r.Expense, r.Net = wire(income), wire(expense), wire(net)
	if income.Sign() > 0 {
		v := toFloat(quo(net, income))
		r.SavingsRate = &v
	}
}

// setCategories en büyük 4 kategori (other hariç; eşitse anahtar sırası),
// sonra kalanların toplamı (HomeReportSnapshot.setCategories).
func (r *Report) setCategories(sums map[string]*apd.Decimal) {
	total := zero()
	var keys []string
	for k, v := range sums {
		total = add(total, v)
		if k != CategoryOther && v.Sign() > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if c := sums[keys[i]].Cmp(sums[keys[j]]); c != 0 {
			return c > 0
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 4 {
		keys = keys[:4]
	}
	top := zero()
	share := func(v *apd.Decimal) float64 { return ratio(v, total) }
	for _, k := range keys {
		top = add(top, sums[k])
		r.Categories = append(r.Categories, ReportSlice{Category: k, Amount: wire(sums[k]), Share: share(sums[k])})
	}
	if rest := sub(total, top); rest.Sign() > 0 {
		r.Categories = append(r.Categories, ReportSlice{Amount: wire(rest), Share: share(rest)})
	}
	r.CategoryTotal = wire(total)
}

func points(values []decimal.Decimal, start time.Time, clk Clock) []ReportPoint {
	out := make([]ReportPoint, len(values))
	for i, v := range values {
		out[i] = ReportPoint{X: i + 1, Key: clk.AddDays(i, start).Format(dayKey), Value: v}
	}
	return out
}

func expensesOf(txs []store.Transaction) []store.Transaction {
	var out []store.Transaction
	for _, tx := range txs {
		if tx.Kind == KindExpense {
			out = append(out, tx)
		}
	}
	return out
}

// TopMerchants harcamaları başlığa göre (birebir) toplar; toplam büyükten
// küçüğe, eşitse başlık sırasıyla ilk n yer (ReportView.merchants). Kategori ve
// kimlik en son hareketinkidir (tarih eşitse listede önce gelen).
func TopMerchants(expenses []store.Transaction, rates Rates, n int) []ReportMerchant {
	type group struct {
		latest store.Transaction
		count  int
		total  *apd.Decimal
	}
	groups := map[string]*group{}
	var titles []string
	for _, tx := range expenses {
		v, ok := rates.txBase(tx)
		if !ok {
			continue
		}
		g, found := groups[tx.Title]
		if !found {
			g = &group{latest: tx, total: zero()}
			groups[tx.Title] = g
			titles = append(titles, tx.Title)
		} else if g.latest.Date.Before(tx.Date) {
			g.latest = tx
		}
		g.count++
		g.total = add(g.total, v)
	}
	sort.SliceStable(titles, func(i, j int) bool {
		a, b := groups[titles[i]], groups[titles[j]]
		if c := a.total.Cmp(b.total); c != 0 {
			return c > 0
		}
		return titles[i] < titles[j]
	})
	if len(titles) > n {
		titles = titles[:n]
	}
	out := make([]ReportMerchant, 0, len(titles))
	for _, t := range titles {
		g := groups[t]
		out = append(out, ReportMerchant{Title: t, Category: g.latest.Category, Count: g.count, Total: wire(g.total), LatestTransactionID: g.latest.ID})
	}
	return out
}

// DayTotal bir günün net toplamı.
type DayTotal struct {
	// Day YYYY-MM-DD.
	Day string
	// Total gelir − gider (transfer 0), TRY.
	Total decimal.Decimal
	Count int
}

// TransactionTotals hareket listesinin toplamları (süzülmüş liste, arama).
type TransactionTotals struct {
	Count   int
	Total   decimal.Decimal
	Income  decimal.Decimal
	Expense decimal.Decimal
	// Days günlere göre, yeniden eskiye.
	Days []DayTotal
}

// TotalsOf hareketlerin toplamları (SearchView özeti, gün başlıkları).
func TotalsOf(txs []store.Transaction, clk Clock, rates Rates) TransactionTotals {
	var missing MissingRates
	income := sumKind(txs, KindIncome, rates, &missing)
	expense := sumKind(txs, KindExpense, rates, &missing)
	return TransactionTotals{
		Count: len(txs), Total: wire(sub(income, expense)), Income: wire(income), Expense: wire(expense),
		Days: DayTotals(txs, clk, rates),
	}
}

// DayTotals hareketi olan her günün net toplamı, yeniden eskiye.
func DayTotals(txs []store.Transaction, clk Clock, rates Rates) []DayTotal {
	var out []DayTotal
	for _, s := range DaySections(txs, clk, rates) {
		out = append(out, DayTotal{Day: s.Day.Format(dayKey), Total: s.Total, Count: len(s.Transactions)})
	}
	return out
}
