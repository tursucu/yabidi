package calc

import (
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// ActiveAccounts arşivlenmemiş hesaplar (AppStore.activeAccounts). Toplamlar,
// borç planı ve yaklaşan ödemeler bunu kullanır; eski hareketlerin hesap adı
// için arşivdekiler de tutulur.
func ActiveAccounts(accounts []store.Account) []store.Account {
	var out []store.Account
	for _, a := range accounts {
		if !a.IsArchived {
			out = append(out, a)
		}
	}
	return out
}

// AssetAccounts arşivlenmemiş varlık hesapları (banka, nakit, yatırım).
func AssetAccounts(accounts []store.Account) []store.Account {
	var out []store.Account
	for _, a := range accounts {
		if !a.IsArchived && !IsLiability(a.Kind) {
			out = append(out, a)
		}
	}
	return out
}

// DebtAccounts arşivlenmemiş borç hesapları (kart, kredi, kişi).
func DebtAccounts(accounts []store.Account) []store.Account {
	var out []store.Account
	for _, a := range accounts {
		if !a.IsArchived && IsLiability(a.Kind) {
			out = append(out, a)
		}
	}
	return out
}

// NetWorth varlık ve borç toplamları (TRY).
type NetWorth struct {
	Assets      decimal.Decimal
	Liabilities decimal.Decimal
	// Net = Assets − Liabilities.
	Net decimal.Decimal
	// MissingRates kuru bilinmediği için toplama girmeyen hesap para birimleri.
	MissingRates MissingRates
}

// NetWorthOf arşivlenmemiş hesaplardan net değer (AppStore.assetsTotal,
// liabilitiesTotal, netWorth). Borç bakiyesi pozitif kalan borçtur.
func NetWorthOf(accounts []store.Account, rates Rates) NetWorth {
	assets, liabilities, missing := netWorthParts(accounts, rates)
	return NetWorth{Assets: wire(assets), Liabilities: wire(liabilities), Net: wire(sub(assets, liabilities)), MissingRates: missing}
}

func netWorthParts(accounts []store.Account, rates Rates) (assets, liabilities *apd.Decimal, missing MissingRates) {
	assets, liabilities = zero(), zero()
	for _, a := range accounts {
		if a.IsArchived {
			continue
		}
		v, ok := rates.toBase(num(a.Balance), a.Currency)
		if !ok {
			missing.add(CurrencyOf(a.Currency))
			continue
		}
		if IsLiability(a.Kind) {
			liabilities = add(liabilities, v)
		} else {
			assets = add(assets, v)
		}
	}
	return assets, liabilities, missing
}

// TransactionsInMonth ayın hareketleri: ay başı ≤ tarih < gelecek ay başı
// (AppStore.transactions(in:)), girdi sırasıyla.
func TransactionsInMonth(txs []store.Transaction, month time.Time, clk Clock) []store.Transaction {
	start := clk.StartOfMonth(month)
	return TransactionsBetween(txs, start, clk.AddMonths(1, start))
}

// TransactionsBetween from ≤ tarih < to aralığındaki hareketler, girdi sırasıyla.
func TransactionsBetween(txs []store.Transaction, from, to time.Time) []store.Transaction {
	var out []store.Transaction
	for _, tx := range txs {
		if !tx.Date.Before(from) && tx.Date.Before(to) {
			out = append(out, tx)
		}
	}
	return out
}

// sumKind hareketlerin verilen türdeki TRY toplamı.
func sumKind(txs []store.Transaction, kind string, rates Rates, missing *MissingRates) *apd.Decimal {
	total := zero()
	for _, tx := range txs {
		if tx.Kind != kind {
			continue
		}
		v, ok := rates.txBase(tx)
		if !ok {
			missing.add(CurrencyOf(tx.Currency))
			continue
		}
		total = add(total, v)
	}
	return total
}

// MonthFlows bir ayın gelir ve gideri (TRY).
type MonthFlows struct {
	// Month ayın başlangıcı; Key "2026-09".
	Month time.Time
	Key   string
	// Income gelir hareketleri, Expense gider hareketleri toplamı; transferler sayılmaz.
	Income  decimal.Decimal
	Expense decimal.Decimal
	// Net = Income − Expense (AppStore.monthNet).
	Net decimal.Decimal
	// SavingsRate Net / Income; gelir yoksa 0 (AppStore.savingsRate).
	SavingsRate float64
	// MissingRates kuru bilinmediği için sayılmayan hareket para birimleri.
	MissingRates MissingRates
}

// MonthFlowsOf ayın gelir, gider, net ve birikim oranı (AppStore.income(in:),
// expense(in:), monthIncome, monthExpense, monthNet, savingsRate).
func MonthFlowsOf(txs []store.Transaction, month time.Time, clk Clock, rates Rates) MonthFlows {
	start := clk.StartOfMonth(month)
	in := TransactionsInMonth(txs, start, clk)
	var missing MissingRates
	income := sumKind(in, KindIncome, rates, &missing)
	expense := sumKind(in, KindExpense, rates, &missing)
	net := sub(income, expense)
	return MonthFlows{
		Month: start, Key: clk.MonthKey(start),
		Income: wire(income), Expense: wire(expense), Net: wire(net),
		SavingsRate:  ratio(net, income),
		MissingRates: missing,
	}
}

// MonthSummary geçmiş bir ayın özeti (iOS MonthSummary): gelir, gider ve ay
// sonu net değeri.
type MonthSummary struct {
	// Month ayın başlangıcı; Key "2026-08".
	Month    time.Time
	Key      string
	Income   decimal.Decimal
	Expense  decimal.Decimal
	NetWorth decimal.Decimal
}

// HistoryMonths geçmişte gösterilen en çok ay sayısıdır.
const HistoryMonths = 6

// History önceki en çok 6 ayın özeti, eskiden yeniye (AppStore.history, gerçek
// mod). İlk hareketin ayından önceki aylar atlanır; hiç hareket yoksa boş.
// Ay sonu net değeri: o ayın kayıtlı değeri (profildeki netWorthSnapshots,
// aynı ay birden çoksa sonuncusu) yoksa bugünkü net değerden o aydan sonraki
// net akış (gelir − gider, transfer 0) çıkarılarak.
func History(state store.FinanceState, clk Clock, rates Rates) []MonthSummary {
	first, ok := firstTransactionMonth(state.Transactions, clk)
	if !ok {
		return nil
	}
	current := clk.CurrentMonth()
	var months []time.Time
	for back := HistoryMonths; back >= 1; back-- {
		if month := clk.AddMonths(-back, current); !month.Before(first) {
			months = append(months, month)
		}
	}
	return monthSummaries(state, clk, rates, months)
}

// YearHistory bu yılın önceki ayları, eskiden yeniye: 1 Ocak ya da ilk
// hareketin ayından (hangisi sonraysa) geçen aya kadar; History'nin kuralıyla,
// 6 ay sınırı olmadan (yıllık rapor).
func YearHistory(state store.FinanceState, clk Clock, rates Rates) []MonthSummary {
	first, ok := firstTransactionMonth(state.Transactions, clk)
	if !ok {
		return nil
	}
	current := clk.CurrentMonth()
	jan := clk.Date(current.Year(), time.January, 1, 0, 0)
	if first.Before(jan) {
		first = jan
	}
	var months []time.Time
	for m := first; m.Before(current); m = clk.AddMonths(1, m) {
		months = append(months, m)
	}
	return monthSummaries(state, clk, rates, months)
}

func firstTransactionMonth(txs []store.Transaction, clk Clock) (time.Time, bool) {
	if len(txs) == 0 {
		return time.Time{}, false
	}
	first := txs[0].Date
	for _, tx := range txs[1:] {
		if tx.Date.Before(first) {
			first = tx.Date
		}
	}
	return clk.StartOfMonth(first), true
}

// monthSummaries verilen ay başlarının gelir, gider ve ay sonu net değeri.
func monthSummaries(state store.FinanceState, clk Clock, rates Rates, months []time.Time) []MonthSummary {
	txs := state.Transactions
	snapshots := map[string]decimal.Decimal{}
	for _, s := range state.Profile.NetWorthSnapshots {
		snapshots[s.Month] = s.Value
	}
	assets, liabilities, _ := netWorthParts(state.Accounts, rates)
	current := sub(assets, liabilities)
	var out []MonthSummary
	for _, month := range months {
		end := clk.AddMonths(1, month)
		key := clk.MonthKey(month)
		var worth *apd.Decimal
		if v, ok := snapshots[key]; ok {
			worth = num(v)
		} else {
			flowAfter := zero()
			for _, tx := range txs {
				if tx.Date.Before(end) {
					continue
				}
				if v, ok := rates.txBase(tx); ok {
					flowAfter = add(flowAfter, signed(v, tx.Kind))
				}
			}
			worth = sub(current, flowAfter)
		}
		flows := MonthFlowsOf(txs, month, clk, rates)
		out = append(out, MonthSummary{Month: month, Key: key, Income: flows.Income, Expense: flows.Expense, NetWorth: wire(worth)})
	}
	return out
}

// NetWorthChangeThisMonth bu ayki net değer değişimi: net değer − geçmişin son
// ayının net değeri; geçmiş yoksa 0 (AppStore.netWorthChangeThisMonth).
func NetWorthChangeThisMonth(netWorth decimal.Decimal, history []MonthSummary) decimal.Decimal {
	if len(history) == 0 {
		return "0.00"
	}
	return wire(sub(num(netWorth), num(history[len(history)-1].NetWorth)))
}

// ExpenseChangeVsLastMonth bu ayın giderinin geçmişin son ayına göre değişimi
// (−0,068 = %6,8 az). Geçmiş yoksa ya da o ayın gideri 0 ise 0
// (AppStore.expenseChangeVsLastMonth).
func ExpenseChangeVsLastMonth(monthExpense decimal.Decimal, history []MonthSummary) float64 {
	if len(history) == 0 {
		return 0
	}
	last := num(history[len(history)-1].Expense)
	if last.Sign() <= 0 {
		return 0
	}
	return toFloat(quo(sub(num(monthExpense), last), last))
}

// ChangeRatio (current − previous) / previous; previous ≤ 0 ise 0 (Özet'teki
// market içgörüsü: bu ay ve geçen ay kategori harcaması).
func ChangeRatio(current, previous decimal.Decimal) float64 {
	p := num(previous)
	if p.Sign() <= 0 {
		return 0
	}
	return toFloat(quo(sub(num(current), p), p))
}

// NetWorthSnapshotLimit profilde tutulan en çok ay sonu kaydıdır.
const NetWorthSnapshotLimit = 120

// RecordNetWorthSnapshot bu ayın net değerini ay sonu kayıtlarına yazar
// (AppStore.financeState, gerçek mod). Telefon bunu her eşitlemede yapıyordu;
// artık sunucu her finans değişikliğinden sonra yapar. Değer aynıysa (sayısal)
// changed false. Sonuç aya göre sıralı, her ay bir kez, en yeni 120 kayıt.
func RecordNetWorthSnapshot(snapshots []store.NetWorthSnapshot, clk Clock, netWorth decimal.Decimal) (out []store.NetWorthSnapshot, changed bool) {
	byMonth := map[string]decimal.Decimal{}
	for _, s := range snapshots {
		byMonth[s.Month] = s.Value
	}
	key := clk.MonthKey(clk.Now())
	if v, ok := byMonth[key]; !ok || num(v).Cmp(num(netWorth)) != 0 {
		byMonth[key] = Canonical(netWorth)
		changed = true
	}
	keys := make([]string, 0, len(byMonth))
	for k := range byMonth {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) > NetWorthSnapshotLimit {
		keys = keys[len(keys)-NetWorthSnapshotLimit:]
	}
	out = make([]store.NetWorthSnapshot, 0, len(keys))
	for _, k := range keys {
		out = append(out, store.NetWorthSnapshot{Month: k, Value: byMonth[k]})
	}
	return out, changed
}
