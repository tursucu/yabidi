package calc

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Fixed örnek veri modunun sabit serileridir (MockData.history,
// lastMonthByCategory, lastMonthCumulative). iOS örnek modunda bu değerler
// hareketlerden hesaplanmaz; sunucu da örnek görünümü üretirken bunları
// kullanır. Gerçek kullanıcıda Book.Fixed nil'dir.
type Fixed struct {
	History             []MonthSummary
	LastMonthByCategory []CategoryAmount
	LastMonthCumulative []decimal.Decimal
	// CategoryAverages bütçe önerisinin kategori ortalamaları (hareketlerden
	// hesaplanmaz; örnek: yeme-içme, 3 ay, 3.240 ₺).
	CategoryAverages []CategoryAverage
	// RecurringPreviousAmounts tekrarlayan ödemenin önceki tutarı,
	// RecurringKey(başlık) → tutar (örnek: "video aboneliği" → 199.99).
	RecurringPreviousAmounts map[string]decimal.Decimal
}

// CategoryAverage bir kategorinin önceki aylardaki ortalama gideri.
type CategoryAverage struct {
	Category string
	// Months ortalamaya giren ay sayısı (1–3).
	Months  int
	Average decimal.Decimal
}

// Book tek kullanıcının finans verisi üzerindeki hesaplardır (GraphQL
// görünümleri için). Alanlar okunur; Book veriyi değiştirmez.
type Book struct {
	State store.FinanceState
	Clock Clock
	// Rates TRY dışı tutarların çevrimi; nil ise PhoneRates.
	Rates Rates
	// Fixed örnek veri modu; gerçek kullanıcıda nil.
	Fixed *Fixed
	// FreePlan kullanıcı ücretsiz planda: Premium'a ait hesaplar yapılmaz (limits.go; birden çok borcun planı).
	// Sıfır değeri her özelliği açar (Premium, örnek görünüm, sunucunun kendi hesapları).
	FreePlan bool
}

// NewBook kullanıcının verisi, takvimi ve kurlarıyla hesap defteri kurar.
func NewBook(state store.FinanceState, clk Clock, rates Rates) *Book {
	return &Book{State: state, Clock: clk, Rates: rates}
}

// NetWorth arşivlenmemiş hesaplardan net değer.
func (b *Book) NetWorth() NetWorth { return NetWorthOf(b.State.Accounts, b.Rates) }

// Month ayın gelir, gider, net ve birikim oranı.
func (b *Book) Month(month time.Time) MonthFlows {
	return MonthFlowsOf(b.State.Transactions, month, b.Clock, b.Rates)
}

// CurrentMonth bu ayın gelir, gider, net ve birikim oranı.
func (b *Book) CurrentMonth() MonthFlows { return b.Month(b.Clock.CurrentMonth()) }

// History önceki en çok 6 ay (örnek modda sabit seri).
func (b *Book) History() []MonthSummary {
	if b.Fixed != nil {
		return b.Fixed.History
	}
	return History(b.State, b.Clock, b.Rates)
}

// NetWorthChangeThisMonth bu ayki net değer değişimi.
func (b *Book) NetWorthChangeThisMonth() decimal.Decimal {
	return NetWorthChangeThisMonth(b.NetWorth().Net, b.History())
}

// ExpenseChangeVsLastMonth bu ayın giderinin geçen aya göre değişimi.
func (b *Book) ExpenseChangeVsLastMonth() float64 {
	return ExpenseChangeVsLastMonth(b.CurrentMonth().Expense, b.History())
}

// LastMonthByCategory geçen ayın kategori harcamaları (örnek modda sabit).
func (b *Book) LastMonthByCategory() []CategoryAmount {
	if b.Fixed != nil {
		return b.Fixed.LastMonthByCategory
	}
	out, _ := LastMonthByCategory(b.State.Transactions, b.Clock, b.Rates)
	return out
}

// LastMonthCumulative geçen ayın günlük birikimli harcaması (örnek modda sabit).
func (b *Book) LastMonthCumulative() []decimal.Decimal {
	if b.Fixed != nil {
		return b.Fixed.LastMonthCumulative
	}
	return LastMonthCumulative(b.State.Transactions, b.Clock, b.Rates)
}

// Budgets ayın bütçe durumları.
func (b *Book) Budgets(month time.Time) []BudgetStatus {
	out, _ := BudgetStatuses(b.State.Budgets, b.State.Transactions, month, b.Clock, b.Rates)
	return out
}

// Spent ayın kategori harcaması (TRY; AppStore.spent).
func (b *Book) Spent(category string, month time.Time) decimal.Decimal {
	sums, _ := SpentByCategory(b.State.Transactions, month, b.Clock, b.Rates)
	if v, ok := sums[category]; ok {
		return v
	}
	return "0.00"
}

// Upcoming 30 gün içindeki borç ödemeleri.
func (b *Book) Upcoming() []UpcomingPayment { return UpcomingPayments(b.State.Accounts, b.Clock) }

// Goals hedeflerin hesaplanan değerleri, depo sırasıyla (eskiden yeniye).
func (b *Book) Goals() []GoalStatus { return GoalStatuses(b.State.Goals, b.Clock) }

// DebtInputs simülasyona giren borçlar.
func (b *Book) DebtInputs() []DebtInput {
	out, _ := DebtPlanInputs(b.State.Accounts, b.Rates)
	return out
}

// DebtPlan borç planı. strategy ya da monthlyBudget nil ise profildeki değer
// kullanılır (AppStore.debtPlan(strategy:monthlyBudget:)).
func (b *Book) DebtPlan(strategy *PayoffStrategy, monthlyBudget *decimal.Decimal) DebtPlan {
	s := PayoffStrategy(b.State.Profile.DebtStrategy)
	if strategy != nil {
		s = *strategy
	}
	budget := b.State.Profile.DebtMonthlyBudget
	if monthlyBudget != nil {
		budget = *monthlyBudget
	}
	return SimulateDebtPlan(b.DebtInputs(), budget, s)
}

// CategoryInsight Özet'teki asistan içgörüsü: bir kategorinin bu ay ve geçen
// ayki harcaması (HomeView market kartı).
type CategoryInsight struct {
	Category string
	Current  decimal.Decimal
	Previous decimal.Decimal
	// Change (bu ay − geçen ay) / geçen ay; geçen ay 0 ise 0.
	Change float64
	// Shown iki ayda da harcama varsa true (kart yalnızca o zaman görünür).
	Shown bool
	// Trend −1 azaldı (değişim < −%0,5), 1 arttı (> %0,5), 0 değişmedi.
	Trend int
}

// Insight kategorinin bu ay ve geçen ay karşılaştırması.
func (b *Book) Insight(category string) CategoryInsight {
	current := b.Spent(category, b.Clock.CurrentMonth())
	previous := decimal.Decimal("0.00")
	for _, c := range b.LastMonthByCategory() {
		if c.Category == category {
			previous = c.Amount
		}
	}
	change := ChangeRatio(current, previous)
	trend := 0
	switch {
	case change < -0.005:
		trend = -1
	case change > 0.005:
		trend = 1
	}
	return CategoryInsight{
		Category: category, Current: current, Previous: previous, Change: change,
		Shown: Sign(previous) > 0 && Sign(current) > 0, Trend: trend,
	}
}

// Overview Özet ekranının ve sohbet özetinin temel rakamları.
type Overview struct {
	Today time.Time
	// Month bu ayın anahtarı ("2026-09").
	Month                    string
	NetWorth                 NetWorth
	NetWorthChangeThisMonth  decimal.Decimal
	Flows                    MonthFlows
	ExpenseChangeVsLastMonth float64
	DaysLeftInMonth          int
	Budgets                  []BudgetStatus
	BudgetTotals             BudgetTotals
	Alert                    BudgetAlert
	Upcoming                 []UpcomingPayment
	TodayTransactions        []store.Transaction
	TodayTotal               decimal.Decimal
	Goals                    []GoalStatus
	GoalTotals               GoalTotals
	// DebtPlan profildeki yöntem ve bütçeyle; kapanacak borç yoksa ya da plan Premium kapısındaysa nil.
	DebtPlan *DebtPlan
	// DebtPlanLocked ücretsiz planda plana birden çok borç giriyor: plan hesaplanmadı (limits.go).
	DebtPlanLocked        bool
	DebtOriginalTotal     decimal.Decimal
	DebtPaidRatio         float64
	RecurringMonthlyTotal decimal.Decimal
	History               []MonthSummary
	LastMonthByCategory   []CategoryAmount
	LastMonthCumulative   []decimal.Decimal
	MarketInsight         CategoryInsight
	UnreadNotifications   int
	// MissingRates kuru bilinmediği için toplamlara girmeyen para birimleri.
	MissingRates MissingRates
}

// Overview bütün temel rakamları bir kerede hesaplar.
func (b *Book) Overview() Overview {
	clk, rates, st := b.Clock, b.Rates, b.State
	month := clk.CurrentMonth()
	nw := b.NetWorth()
	flows := b.CurrentMonth()
	history := b.History()
	budgets, budgetMissing := BudgetStatuses(st.Budgets, st.Transactions, month, clk, rates)
	today := TodaysTransactions(st.Transactions, clk)
	todayTotal, todayMissing := NetTotal(today, rates)
	o := Overview{
		Today:                    clk.Today(),
		Month:                    clk.MonthKey(month),
		NetWorth:                 nw,
		NetWorthChangeThisMonth:  NetWorthChangeThisMonth(nw.Net, history),
		Flows:                    flows,
		ExpenseChangeVsLastMonth: ExpenseChangeVsLastMonth(flows.Expense, history),
		DaysLeftInMonth:          DaysLeftInMonth(clk),
		Budgets:                  budgets,
		BudgetTotals:             SumBudgets(budgets),
		Alert:                    TopBudgetAlert(budgets),
		Upcoming:                 b.Upcoming(),
		TodayTransactions:        today,
		TodayTotal:               todayTotal,
		Goals:                    b.Goals(),
		GoalTotals:               GoalTotalsOf(st.Goals),
		DebtOriginalTotal:        DebtOriginalTotal(st.Accounts, rates),
		DebtPaidRatio:            DebtPaidRatio(st.Accounts, rates),
		RecurringMonthlyTotal:    RecurringMonthlyTotal(st.Recurring),
		History:                  history,
		LastMonthByCategory:      b.LastMonthByCategory(),
		LastMonthCumulative:      b.LastMonthCumulative(),
		MarketInsight:            b.Insight(CategoryMarket),
	}
	inputs, debtMissing := DebtPlanInputs(st.Accounts, rates)
	o.DebtPlanLocked = b.FreePlan && DebtPlanNeedsPremium(inputs)
	if len(inputs) > 0 && !o.DebtPlanLocked {
		plan := SimulateDebtPlan(inputs, st.Profile.DebtMonthlyBudget, PayoffStrategy(st.Profile.DebtStrategy))
		o.DebtPlan = &plan
	}
	for _, n := range st.Notifications {
		if !n.IsRead {
			o.UnreadNotifications++
		}
	}
	for _, m := range []MissingRates{nw.MissingRates, flows.MissingRates, budgetMissing, todayMissing, debtMissing} {
		o.MissingRates.merge(m)
	}
	return o
}
