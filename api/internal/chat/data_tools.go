package chat

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Veri araçları sunucuda, kullanıcının saklanan verisiyle hesaplanır (telefon
// yalnızca gösterir): query_transactions hareketleri süzer ve toplar,
// simulate_debt_extra borç planını ek ödemeyle yeniden çalıştırır. Sonuç
// modele araç sonucu olarak hemen gider; tutarlar taban para birimindedir
// (kullanıcının profile.baseCurrency'si, calc.Rates ile çevrilmiş), iki
// ondalıklı metindir.

const resultNoData = `{"status":"unavailable","reason":"no_finance_data"}`

// statusPremiumRequired ücretsiz planda Premium'a ait araç: model tek bir nazik cümleyle bunun yabidi Premium'da
// olduğunu söyler (istem kuralı), istemci kartı (aynı girdi) ödeme ekranını açar.
const statusPremiumRequired = "premium_required"

// premiumRequired modele ve istemcinin kartına giden sonuç: {"status":"premium_required","feature":"debtPlan"}.
type premiumRequired struct {
	Status  string `json:"status"`
	Feature string `json:"feature"`
}

// runDataTool aracı hesaplar: modele gidecek sonuç (JSON) ve varsa istemciye
// gidecek kartın girdisi. input normalize edilmiş araç girdisidir.
func runDataTool(b *calc.Book, name string, input json.RawMessage) (string, any) {
	if b == nil {
		return resultNoData, nil
	}
	var result, card any
	switch name {
	case "query_transactions":
		var in queryInput
		if err := json.Unmarshal(input, &in); err != nil {
			return resultNoData, nil
		}
		result = queryTransactions(b, in)
	case "simulate_debt_extra":
		var in simulationInput
		if err := json.Unmarshal(input, &in); err != nil {
			return resultNoData, nil
		}
		// Birden çok borcun simülasyonu Premium'dadır (ücretsiz planda plana tek borç girerken açık).
		if b.DebtPlanLocked() {
			locked := premiumRequired{Status: statusPremiumRequired, Feature: "debtPlan"}
			result, card = locked, locked
			break
		}
		sim := simulateDebtExtra(b, in)
		result = sim
		if sim.Status == "" {
			card = simulationCard{debtSimulation: sim, Balances: sim.balances}
		}
	default:
		return resultUnsupported, nil
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return resultNoData, nil
	}
	return string(raw), card
}

// ---- query_transactions ----

type queryInput struct {
	From         string   `json:"from"`
	To           string   `json:"to"`
	Kind         string   `json:"kind"`
	CategoryKeys []string `json:"categoryKeys"`
	Text         string   `json:"text"`
	MinAmount    string   `json:"minAmount"`
	MaxAmount    string   `json:"maxAmount"`
	GroupBy      string   `json:"groupBy"`
	Limit        int      `json:"limit"`
}

// queryRow bir hareket; tutar taban para biriminde, pozitif.
type queryRow struct {
	Date           string `json:"date"`
	Title          string `json:"title"`
	Amount         string `json:"amount"`
	Kind           string `json:"kind"`
	CategoryKey    string `json:"categoryKey"`
	OriginalAmount string `json:"originalAmount,omitempty"` // TRY dışı harekette kendi tutarı
	Currency       string `json:"currency,omitempty"`
}

// queryGroup bir grubun toplamları.
type queryGroup struct {
	Key      string `json:"key"`
	Count    int    `json:"count"`
	Expense  string `json:"expense"`
	Income   string `json:"income"`
	Transfer string `json:"transfer,omitempty"`
}

type queryResult struct {
	Currency      string       `json:"currency"`
	From          string       `json:"from,omitempty"`
	To            string       `json:"to,omitempty"`
	Count         int          `json:"count"`
	ExpenseTotal  string       `json:"expenseTotal"`
	IncomeTotal   string       `json:"incomeTotal"`
	TransferTotal string       `json:"transferTotal,omitempty"`
	GroupBy       string       `json:"groupBy"`
	Rows          []queryRow   `json:"rows,omitempty"`
	Groups        []queryGroup `json:"groups,omitempty"`
	// Truncated satır ya da grup sayısı limit'i aştı; toplamlar yine hepsinindir.
	Truncated bool `json:"truncated,omitempty"`
	// MissingRates kuru bilinmediği için sayılmayan para birimleri.
	MissingRates []string `json:"missingRates,omitempty"`
}

type matchedTx struct {
	tx     store.Transaction
	amount decimal.Decimal // taban para biriminde
}

// sums tür başına toplamlar.
type sums struct {
	count                     int
	expense, income, transfer decimal.Decimal
}

func (s *sums) add(m matchedTx) {
	s.count++
	switch m.tx.Kind {
	case calc.KindExpense:
		s.expense = calc.Add(s.expense, m.amount)
	case calc.KindIncome:
		s.income = calc.Add(s.income, m.amount)
	default:
		s.transfer = calc.Add(s.transfer, m.amount)
	}
}

func optionalAmountText(d decimal.Decimal) string {
	if calc.Sign(d) == 0 {
		return ""
	}
	return amountText(d)
}

// queryTransactions hareketleri süzer: tarih (kullanıcının saat dilimiyle, iki
// uç dahil), tür, kategori, başlık ya da notta metin (Türkçe büyük/küçük harf
// duyarsız), tutar aralığı (taban para biriminde). groupBy none ise en yeni
// satırlar, değilse gruplar döner; toplamlar süzülen hareketlerin hepsinindir.
func queryTransactions(b *calc.Book, in queryInput) queryResult {
	clk := b.Clock
	out := queryResult{Currency: b.Rates.Base(), From: in.From, To: in.To, GroupBy: in.GroupBy}
	var lower, upper time.Time
	if t, err := time.ParseInLocation(dayLayout, in.From, clk.Location()); err == nil {
		lower = clk.StartOfDay(t)
	}
	if t, err := time.ParseInLocation(dayLayout, in.To, clk.Location()); err == nil {
		upper = clk.AddDays(1, clk.StartOfDay(t))
	}
	cats := map[string]bool{}
	for _, c := range in.CategoryKeys {
		cats[c] = true
	}
	text := strings.ToLowerSpecial(unicode.TurkishCase, in.Text)
	var matched []matchedTx
	missing := map[string]bool{}
	for _, tx := range b.State.Transactions {
		switch {
		case !lower.IsZero() && tx.Date.Before(lower), !upper.IsZero() && !tx.Date.Before(upper):
			continue
		case in.Kind != "" && tx.Kind != in.Kind, len(cats) > 0 && !cats[tx.Category]:
			continue
		case text != "" && !containsFold(tx.Title, text) && (tx.Note == nil || !containsFold(*tx.Note, text)):
			continue
		}
		amount, ok := b.Rates.TransactionInBase(tx)
		if !ok {
			missing[calc.CurrencyOf(tx.Currency)] = true
			continue
		}
		if (in.MinAmount != "" && calc.Cmp(amount, decimal.Decimal(in.MinAmount)) < 0) ||
			(in.MaxAmount != "" && calc.Cmp(amount, decimal.Decimal(in.MaxAmount)) > 0) {
			continue
		}
		matched = append(matched, matchedTx{tx: tx, amount: amount})
	}
	// En yeni önce; eşit tarihte kimlik sırası (kararlı sonuç).
	sort.SliceStable(matched, func(i, j int) bool {
		if !matched[i].tx.Date.Equal(matched[j].tx.Date) {
			return matched[i].tx.Date.After(matched[j].tx.Date)
		}
		return matched[i].tx.ID < matched[j].tx.ID
	})
	var total sums
	for _, m := range matched {
		total.add(m)
	}
	out.Count = total.count
	out.ExpenseTotal, out.IncomeTotal, out.TransferTotal = amountText(total.expense), amountText(total.income), optionalAmountText(total.transfer)
	for c := range missing {
		out.MissingRates = append(out.MissingRates, c)
	}
	sort.Strings(out.MissingRates)
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if in.GroupBy == "" || in.GroupBy == "none" {
		out.GroupBy = "none"
		for i, m := range matched {
			if i == limit {
				out.Truncated = true
				break
			}
			row := queryRow{Date: day(clk, m.tx.Date), Title: calc.CleanName(m.tx.Title, calc.CategoryTitle(m.tx.Category)),
				Amount: amountText(m.amount), Kind: m.tx.Kind, CategoryKey: m.tx.Category}
			if c := lineCurrency(m.tx.Currency, out.Currency); c != "" {
				row.OriginalAmount, row.Currency = amountText(m.tx.Amount), c
			}
			out.Rows = append(out.Rows, row)
		}
		return out
	}
	out.Groups, out.Truncated = groupTransactions(matched, in.GroupBy, limit, clk)
	return out
}

func containsFold(s, lowerNeedle string) bool {
	return strings.Contains(strings.ToLowerSpecial(unicode.TurkishCase, s), lowerNeedle)
}

// groupTransactions hareketleri gruplar. Kategori ve yer: toplam gidere göre
// (eşitse sayı, sonra ad) ilk limit grup. Gün, hafta (Pazartesi) ve ay:
// zamana göre artan, en yeni limit grup.
func groupTransactions(matched []matchedTx, groupBy string, limit int, clk calc.Clock) ([]queryGroup, bool) {
	type group struct {
		name string
		sums sums
	}
	groups := map[string]*group{}
	var keys []string
	for _, m := range matched { // en yeniden eskiye: yerin adı en yeni hareketinki
		var key, name string
		switch groupBy {
		case "category":
			key = m.tx.Category
		case "merchant":
			name = calc.CleanName(m.tx.Title, calc.CategoryTitle(m.tx.Category))
			key = strings.ToLowerSpecial(unicode.TurkishCase, name)
		case "day":
			key = day(clk, m.tx.Date)
		case "week":
			key = day(clk, clk.WeekStart(m.tx.Date))
		default: // month
			key = clk.MonthKey(m.tx.Date)
		}
		g, ok := groups[key]
		if !ok {
			if name == "" {
				name = key
			}
			g = &group{name: name}
			groups[key] = g
			keys = append(keys, key)
		}
		g.sums.add(m)
	}
	truncated := len(keys) > limit
	if groupBy == "category" || groupBy == "merchant" {
		rank := map[string]int{}
		for i, c := range calc.Categories() {
			rank[c] = i
		}
		sort.SliceStable(keys, func(i, j int) bool {
			a, b := groups[keys[i]], groups[keys[j]]
			if c := calc.Cmp(a.sums.expense, b.sums.expense); c != 0 {
				return c > 0
			}
			if a.sums.count != b.sums.count {
				return a.sums.count > b.sums.count
			}
			if groupBy == "category" {
				return rank[keys[i]] < rank[keys[j]]
			}
			return a.name < b.name
		})
		if truncated {
			keys = keys[:limit]
		}
	} else {
		sort.Strings(keys) // YYYY-MM(-DD): metin sırası zaman sırasıdır
		if truncated {
			keys = keys[len(keys)-limit:]
		}
	}
	out := make([]queryGroup, 0, len(keys))
	for _, k := range keys {
		g := groups[k]
		out = append(out, queryGroup{Key: g.name, Count: g.sums.count, Expense: amountText(g.sums.expense),
			Income: amountText(g.sums.income), Transfer: optionalAmountText(g.sums.transfer)})
	}
	return out, truncated
}

// ---- simulate_debt_extra ----

type simulationInput struct {
	ExtraMonthly string `json:"extraMonthly"`
	Strategy     string `json:"strategy"`
}

// planSummary bir borç planının özeti; plan uygulanamıyorsa (bütçe asgari
// ödemelere yetmiyor) ay ve tarih yazılmaz.
type planSummary struct {
	MonthlyBudget string `json:"monthlyBudget"`
	IsFeasible    bool   `json:"isFeasible"`
	Months        *int   `json:"months,omitempty"`
	DebtFreeDate  string `json:"debtFreeDate,omitempty"`
	TotalInterest string `json:"totalInterest,omitempty"`
}

// debtSimulation modele giden sonuç: bugünkü plan ve ek ödemeli plan.
type debtSimulation struct {
	Status       string       `json:"status,omitempty"` // no_debts: kapanacak borç yok
	Currency     string       `json:"currency"`
	Strategy     string       `json:"strategy,omitempty"`
	ExtraMonthly string       `json:"extraMonthly"`
	Current      *planSummary `json:"current,omitempty"`
	Proposed     *planSummary `json:"proposed,omitempty"`
	// MonthsSaved ve InterestSaved iki plan da uygulanabilirse.
	MonthsSaved   *int   `json:"monthsSaved,omitempty"`
	InterestSaved string `json:"interestSaved,omitempty"`

	balances simulationBalances
}

// simulationBalances ay ay kalan toplam borç (0. eleman bugün): kartın grafiği.
type simulationBalances struct {
	Current  []string `json:"current"`
	Proposed []string `json:"proposed"`
}

// simulationCard istemcinin simülasyon kartına giden girdi: sonuç ve bakiye serileri.
type simulationCard struct {
	debtSimulation
	Balances simulationBalances `json:"balances"`
}

// simulateDebtExtra kullanıcının kayıtlı aylık borç bütçesiyle ve bütçe +
// ek ödemeyle planı çalıştırır (calc.SimulateDebtPlan); yöntem verilmezse
// kayıtlı yöntem.
func simulateDebtExtra(b *calc.Book, in simulationInput) debtSimulation {
	out := debtSimulation{Currency: b.Rates.Base(), ExtraMonthly: amountText(decimal.Decimal(in.ExtraMonthly))}
	inputs := b.DebtInputs()
	if len(inputs) == 0 {
		out.Status = "no_debts"
		return out
	}
	strategy := calc.PayoffStrategy(b.State.Profile.DebtStrategy)
	if in.Strategy != "" {
		strategy = calc.PayoffStrategy(in.Strategy)
	}
	base := b.State.Profile.DebtMonthlyBudget
	current := calc.SimulateDebtPlan(inputs, base, strategy)
	proposed := calc.SimulateDebtPlan(inputs, calc.Add(base, decimal.Decimal(in.ExtraMonthly)), strategy)
	out.Strategy = string(current.Strategy)
	out.Current, out.Proposed = summarize(current, b.Clock), summarize(proposed, b.Clock)
	if current.IsFeasible && proposed.IsFeasible {
		saved := current.Months - proposed.Months
		out.MonthsSaved = &saved
		out.InterestSaved = amountText(calc.Sub(current.TotalInterest, proposed.TotalInterest))
	}
	for _, v := range current.TotalBalance {
		out.balances.Current = append(out.balances.Current, amountText(v))
	}
	for _, v := range proposed.TotalBalance {
		out.balances.Proposed = append(out.balances.Proposed, amountText(v))
	}
	return out
}

func summarize(p calc.DebtPlan, clk calc.Clock) *planSummary {
	s := &planSummary{MonthlyBudget: amountText(p.MonthlyBudget), IsFeasible: p.IsFeasible}
	if p.IsFeasible {
		months := min(maxMonths, p.Months)
		s.Months = &months
		s.DebtFreeDate = day(clk, p.DebtFreeDate(clk))
		s.TotalInterest = amountText(p.TotalInterest)
	}
	return s
}
