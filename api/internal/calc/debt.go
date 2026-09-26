package calc

import (
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// PayoffStrategy borç kapatma yöntemi (iOS PayoffStrategy).
type PayoffStrategy string

// Yöntemler. Bilinmeyen değer çığ sayılır.
const (
	// Avalanche (çığ): önce en yüksek faizli borç; eşitse küçük bakiye.
	Avalanche PayoffStrategy = "avalanche"
	// Snowball (kartopu): önce en küçük borç; eşitse yüksek faiz.
	Snowball PayoffStrategy = "snowball"
)

// MaxPlanMonths simülasyonun en çok ay sayısıdır.
const MaxPlanMonths = 240

// Aylık borç bütçesi seçicisinin sınırları (PlanDebtsSection).
const (
	DebtBudgetStep = 500
	DebtBudgetMax  = 100_000
)

// DebtInput simülasyona giren borç (iOS DebtPlanInput).
type DebtInput struct {
	ID      string
	Name    string
	Balance decimal.Decimal
	// MonthlyRatePercent aylık faiz yüzdesi (4.25 = %4,25); faizsizse 0.
	MonthlyRatePercent decimal.Decimal
	MinimumPayment     decimal.Decimal
}

// DebtPlanLine bir borcun plan sonucu (girdi sırasıyla).
type DebtPlanLine struct {
	ID   string
	Name string
	// PayoffMonth borcun kapandığı ay (1 = önümüzdeki ay); kapanmıyorsa nil.
	PayoffMonth *int
	// FirstMonthPayment ilk ay bu borca yapılacak ödeme (asgari + ek).
	FirstMonthPayment decimal.Decimal
}

// DebtPlan simülasyon sonucu (iOS DebtPlanResult).
type DebtPlan struct {
	Strategy      PayoffStrategy
	MonthlyBudget decimal.Decimal
	// Order kapanış sırası (ilk kapanan önce; aynı ay kapananlar girdi sırasıyla).
	Order []string
	// PayoffMonth borç kimliği → kapandığı ay (1 = önümüzdeki ay).
	PayoffMonth map[string]int
	// Months simülasyonun sürdüğü ay sayısı (borçsuz kalınan ay).
	Months int
	// TotalInterest toplam faiz, kuruşa yuvarlanmış.
	TotalInterest decimal.Decimal
	// CumulativeInterest ay ay birikimli faiz (0. eleman başlangıç, 0).
	CumulativeInterest []decimal.Decimal
	// TotalBalance ay ay kalan toplam borç (0. eleman başlangıç).
	TotalBalance []decimal.Decimal
	// FirstMonthPayments borç kimliği → ilk ayda yapılacak ödeme.
	FirstMonthPayments map[string]decimal.Decimal
	// IsFeasible bütçe asgari ödemelere yetmiyorsa false.
	IsFeasible bool
	// Lines borç başına sonuç, girdi sırasıyla.
	Lines []DebtPlanLine
}

// DebtAmount borç kimliği ve tutar.
type DebtAmount struct {
	ID     string
	Amount decimal.Decimal
}

// FirstMonthList ilk ay ödemeleri liste olarak: önce kapanış sırasıyla
// (Order), sonra planda kapanmayanlar girdi sırasıyla. Örnek görünüm
// (spec/mock-view.json) bu sırayı kullanır.
func (p DebtPlan) FirstMonthList() []DebtAmount {
	var out []DebtAmount
	seen := map[string]bool{}
	for _, id := range p.Order {
		if v, ok := p.FirstMonthPayments[id]; ok {
			out = append(out, DebtAmount{ID: id, Amount: v})
			seen[id] = true
		}
	}
	for _, l := range p.Lines {
		if v, ok := p.FirstMonthPayments[l.ID]; ok && !seen[l.ID] {
			out = append(out, DebtAmount{ID: l.ID, Amount: v})
		}
	}
	return out
}

// PayoffDate borcun kapanış tarihi: bugün + kapanış ayı (DebtPlanResult.payoffDate).
func (p DebtPlan) PayoffDate(id string, clk Clock) (time.Time, bool) {
	m, ok := p.PayoffMonth[id]
	if !ok {
		return time.Time{}, false
	}
	return clk.AddMonths(m, clk.Today()), true
}

// DebtFreeDate borçsuz kalınan tarih: bugün + Months ay (DebtPlanResult.debtFreeDate).
func (p DebtPlan) DebtFreeDate(clk Clock) time.Time { return clk.AddMonths(p.Months, clk.Today()) }

// SimulateDebtPlan deterministik borç kapatma simülasyonu (DebtPlanner.simulate).
// Her ay sırayla:
//  1. faiz = bakiye × aylık oran / 100, kuruşa yarım yukarı yuvarlanır;
//  2. asgari ödemeler girdi sırasıyla, bütçe yettiğince (yetmezse IsFeasible false);
//  3. kalan bütçe öncelik sırasıyla (çığ ya da kartopu).
//
// Kapanan borç o ayla işaretlenir. En çok 240 ay sürer; bütçe yetmiyor ve
// toplam borç azalmıyorsa durur. Ek ödeme senaryosu ("ayda X ₺ fazla") bütçe
// + X ile yeniden çağrılarak hesaplanır.
func SimulateDebtPlan(debts []DebtInput, monthlyBudget decimal.Decimal, strategy PayoffStrategy) DebtPlan {
	n := len(debts)
	balance := make([]*apd.Decimal, n)
	rate := make([]*apd.Decimal, n)
	minimum := make([]*apd.Decimal, n)
	hundred := fromInt(100)
	for i, d := range debts {
		balance[i] = num(d.Balance)
		rate[i] = num(d.MonthlyRatePercent)
		minimum[i] = num(d.MinimumPayment)
	}
	total := func() *apd.Decimal {
		t := zero()
		for _, b := range balance {
			t = add(t, b)
		}
		return t
	}
	budget0 := num(monthlyBudget)
	payoff := make([]int, n)
	var order []int
	cumulative := []*apd.Decimal{zero()}
	totals := []*apd.Decimal{total()}
	interestSum := zero()
	first := make([]*apd.Decimal, n)
	feasible := true
	month := 0

	priority := func(active []int) []int {
		ids := append([]int(nil), active...)
		sort.SliceStable(ids, func(x, y int) bool {
			a, b := ids[x], ids[y]
			if strategy == Snowball {
				if c := balance[a].Cmp(balance[b]); c != 0 {
					return c < 0
				}
				return rate[a].Cmp(rate[b]) > 0
			}
			if c := rate[a].Cmp(rate[b]); c != 0 {
				return c > 0
			}
			return balance[a].Cmp(balance[b]) < 0
		})
		return ids
	}

	for month < MaxPlanMonths {
		var active []int
		for i := range debts {
			if balance[i].Sign() > 0 {
				active = append(active, i)
			}
		}
		if len(active) == 0 {
			break
		}
		month++

		// 1) Faiz
		for _, i := range active {
			interest := roundTo(mul(balance[i], quo(rate[i], hundred)), 2)
			balance[i] = add(balance[i], interest)
			interestSum = add(interestSum, interest)
		}

		// 2) Asgari ödemeler
		budget := budget0
		paid := make([]*apd.Decimal, n)
		for _, i := range active {
			due := minNum(minimum[i], balance[i])
			pay := minNum(due, budget)
			if pay.Cmp(due) < 0 {
				feasible = false
			}
			balance[i] = sub(balance[i], pay)
			paid[i] = addOpt(paid[i], pay)
			budget = sub(budget, pay)
		}

		// 3) Kalan bütçe öncelik sırasıyla
		for _, i := range priority(active) {
			if budget.Sign() <= 0 {
				break
			}
			b := balance[i]
			if b.Sign() <= 0 {
				continue
			}
			pay := minNum(b, budget)
			balance[i] = sub(b, pay)
			paid[i] = addOpt(paid[i], pay)
			budget = sub(budget, pay)
		}

		if month == 1 {
			first = paid
		}
		for _, i := range active {
			if balance[i].Sign() <= 0 && payoff[i] == 0 {
				payoff[i] = month
				order = append(order, i)
			}
		}
		cumulative = append(cumulative, interestSum)
		totals = append(totals, total())

		if !feasible && month > 1 && totals[len(totals)-1].Cmp(totals[len(totals)-2]) >= 0 {
			break
		}
	}

	plan := DebtPlan{
		Strategy:           strategyOf(strategy),
		MonthlyBudget:      wire(budget0),
		PayoffMonth:        map[string]int{},
		Months:             month,
		TotalInterest:      wire(roundTo(interestSum, 2)),
		FirstMonthPayments: map[string]decimal.Decimal{},
		IsFeasible:         feasible,
	}
	for _, i := range order {
		plan.Order = append(plan.Order, debts[i].ID)
	}
	for _, c := range cumulative {
		plan.CumulativeInterest = append(plan.CumulativeInterest, wire(c))
	}
	for _, t := range totals {
		plan.TotalBalance = append(plan.TotalBalance, wire(t))
	}
	for i, d := range debts {
		line := DebtPlanLine{ID: d.ID, Name: d.Name, FirstMonthPayment: "0.00"}
		if payoff[i] > 0 {
			m := payoff[i]
			line.PayoffMonth = &m
			plan.PayoffMonth[d.ID] = m
		}
		if first[i] != nil {
			line.FirstMonthPayment = wire(first[i])
			plan.FirstMonthPayments[d.ID] = line.FirstMonthPayment
		}
		plan.Lines = append(plan.Lines, line)
	}
	return plan
}

func addOpt(a, b *apd.Decimal) *apd.Decimal {
	if a == nil {
		return b
	}
	return add(a, b)
}

func strategyOf(s PayoffStrategy) PayoffStrategy {
	if s == Snowball {
		return Snowball
	}
	return Avalanche
}

// DebtPlanInputs simülasyona giren borçlar (AppStore.debtPlanInputs):
// arşivlenmemiş borç hesapları, bakiye > 0, hesap sırasıyla. Faiz yoksa 0,
// asgari yoksa 0. TRY dışı borcun bakiyesi ve asgarisi TRY'ye çevrilir; kuru
// bilinmeyen borç plana girmez.
func DebtPlanInputs(accounts []store.Account, rates Rates) ([]DebtInput, MissingRates) {
	var out []DebtInput
	var missing MissingRates
	for _, a := range DebtAccounts(accounts) {
		if num(a.Balance).Sign() <= 0 {
			continue
		}
		balance, ok1 := rates.toBase(num(a.Balance), a.Currency)
		minimum, ok2 := rates.toBase(numPtr(a.MinimumPayment), a.Currency)
		if !ok1 || !ok2 {
			missing.add(CurrencyOf(a.Currency))
			continue
		}
		out = append(out, DebtInput{
			ID: a.ID, Name: a.Name, Balance: wire(balance),
			MonthlyRatePercent: wire(numPtr(a.MonthlyInterestPercent)),
			MinimumPayment:     wire(minimum),
		})
	}
	return out, missing
}

// MinimumPaymentTotal borçların asgari ödemeleri toplamı.
func MinimumPaymentTotal(debts []DebtInput) decimal.Decimal {
	t := zero()
	for _, d := range debts {
		t = add(t, num(d.MinimumPayment))
	}
	return wire(t)
}

// DebtBudgetRange aylık borç bütçesi seçicisinin sınırları (PlanDebtsSection):
// alt sınır max(500, asgariler toplamı 500'ün katına yukarı), üst sınır
// 100.000, adım 500.
func DebtBudgetRange(debts []DebtInput) (lower, upper, step decimal.Decimal) {
	stepN := fromInt(DebtBudgetStep)
	up := RoundUpToStep(MinimumPaymentTotal(debts), wire(stepN))
	return wire(maxNum(stepN, num(up))), wire(fromInt(DebtBudgetMax)), wire(stepN)
}

// DebtOriginalTotal borçların başlangıç toplamı (AppStore.debtOriginalTotal):
// her borcun originalBalance'ı, yoksa bugünkü bakiyesi (TRY).
func DebtOriginalTotal(accounts []store.Account, rates Rates) decimal.Decimal {
	return wire(debtOriginal(accounts, rates))
}

func debtOriginal(accounts []store.Account, rates Rates) *apd.Decimal {
	t := zero()
	for _, a := range DebtAccounts(accounts) {
		v := num(a.Balance)
		if a.OriginalBalance != nil {
			v = num(*a.OriginalBalance)
		}
		if b, ok := rates.toBase(v, a.Currency); ok {
			t = add(t, b)
		}
	}
	return t
}

// DebtPaidRatio borçların ödenen oranı: (başlangıç − bugünkü borç) /
// başlangıç; başlangıç ≤ 0 ise 0 (AppStore.debtPaidRatio).
func DebtPaidRatio(accounts []store.Account, rates Rates) float64 {
	orig := debtOriginal(accounts, rates)
	if orig.Sign() <= 0 {
		return 0
	}
	_, liabilities, _ := netWorthParts(accounts, rates)
	return toFloat(quo(sub(orig, liabilities), orig))
}

// MinimumPayment kart asgari ödemesi: max(borç, 0) × oran / 100, kuruşa
// yarım yukarı (AppStore.minimumPayment). Kart kaydedilirken hesaplanıp
// saklanır; oran boşsa 20 (AddAccountView).
func MinimumPayment(balance, percent decimal.Decimal) decimal.Decimal {
	return wire(roundTo(quo(mul(maxNum(num(balance), zero()), num(percent)), fromInt(100)), 2))
}

// DefaultMinimumPaymentPercent kart asgari ödeme oranı girilmezse kullanılır.
const DefaultMinimumPaymentPercent = "20"

// MonthlyInterest borcun bu ay işleyecek yaklaşık faizi: max(bakiye, 0) × aylık
// oran / 100, kuruşa yuvarlanır (PlanDebtInfo.monthlyInterest).
func MonthlyInterest(a store.Account) decimal.Decimal {
	return wire(roundTo(quo(mul(maxNum(num(a.Balance), zero()), numPtr(a.MonthlyInterestPercent)), fromInt(100)), 2))
}

// OriginalBalanceAfterEdit kart ve kredi kaydedilirken başlangıç borcu:
// max(eski başlangıç ya da bakiye, yeni bakiye) (AddAccountView.buildAccount).
func OriginalBalanceAfterEdit(previousOriginal *decimal.Decimal, balance decimal.Decimal) decimal.Decimal {
	prev := num(balance)
	if previousOriginal != nil {
		prev = num(*previousOriginal)
	}
	return wire(maxNum(prev, num(balance)))
}
