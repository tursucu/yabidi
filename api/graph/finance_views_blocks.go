package graph

// FinanceView'un hesaplanmış blokları ve önizlemeler: bütün rakamlar
// internal/calc'tan gelir; burada yalnızca GraphQL biçimine çevrilir.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

const zeroAmount = decimal.Decimal("0.00")

// maxTotalsIDs transactionTotals'ta en çok kimlik.
const maxTotalsIDs = 5000

func decPtr(d decimal.Decimal) *decimal.Decimal { return &d }

func intPtr(n int) *int { return &n }

func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func tonePtr(t *calc.DueTone) *model.DueTone {
	if t == nil {
		return nil
	}
	v := model.DueTone(*t)
	return &v
}

func utcPtrTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}

// maxZero max(d, 0).
func maxZero(d decimal.Decimal) decimal.Decimal { return calc.Max(d, zeroAmount) }

// ---- Net değer ve aylar ----

func netWorthBlock(bk *calc.Book) *model.NetWorth {
	nw := bk.NetWorth()
	return &model.NetWorth{Value: nw.Net, Assets: nw.Assets, Liabilities: nw.Liabilities, ChangeThisMonth: bk.NetWorthChangeThisMonth()}
}

func savingsRate(income, net decimal.Decimal) *float64 {
	if calc.Sign(income) <= 0 {
		return nil
	}
	v := calc.Ratio(net, income)
	return &v
}

// monthSummary ayın özeti. Bu ay için gider değişimi geçmişten (örnek modda
// sabit seri), diğer aylarda önceki ayın hareketlerinden.
func monthSummary(bk *calc.Book, month time.Time) *model.MonthSummary {
	clk := bk.Clock
	flows := bk.Month(month)
	var change float64
	if month.Equal(clk.CurrentMonth()) {
		change = bk.ExpenseChangeVsLastMonth()
	} else {
		change = calc.ChangeRatio(flows.Expense, bk.Month(clk.AddMonths(-1, month)).Expense)
	}
	return &model.MonthSummary{
		Month: flows.Key, Income: flows.Income, Expense: flows.Expense, Net: flows.Net,
		SavingsRate: savingsRate(flows.Income, flows.Net), ExpenseChange: change,
		NetWorth: monthNetWorth(bk, month),
	}
}

// monthNetWorth ayın sonundaki net değer: bu ay ve sonrası için bugünkü değer;
// geçmiş ayda geçmişteki değer (yıl geçmişi 6 aydan uzun olabilir).
func monthNetWorth(bk *calc.Book, month time.Time) decimal.Decimal {
	clk := bk.Clock
	if !month.Before(clk.CurrentMonth()) {
		return bk.NetWorth().Net
	}
	key := clk.MonthKey(month)
	for _, list := range [][]calc.MonthSummary{bk.History(), calc.YearHistory(bk.State, clk, bk.Rates)} {
		for _, h := range list {
			if h.Key == key {
				return h.NetWorth
			}
		}
	}
	// İlk hareketten önceki ay: kayıtlı ay sonu değeri, yoksa bugünkü değerden sonraki akış çıkarılarak.
	for _, s := range bk.State.Profile.NetWorthSnapshots {
		if s.Month == key {
			return calc.Canonical(s.Value)
		}
	}
	end := clk.AddMonths(1, clk.StartOfMonth(month))
	flow, _ := calc.NetTotal(calc.TransactionsBetween(bk.State.Transactions, end, clk.AddMonths(1200, end)), bk.Rates)
	return calc.Sub(bk.NetWorth().Net, flow)
}

func historyBlock(bk *calc.Book) []model.MonthSummary {
	history := bk.History()
	out := make([]model.MonthSummary, 0, len(history))
	for i, h := range history {
		var prevExpense decimal.Decimal
		switch {
		case i > 0:
			prevExpense = history[i-1].Expense
		case bk.Fixed == nil:
			prevExpense = bk.Month(bk.Clock.AddMonths(-1, h.Month)).Expense
		default:
			prevExpense = zeroAmount
		}
		net := calc.Sub(h.Income, h.Expense)
		out = append(out, model.MonthSummary{
			Month: h.Key, Income: calc.Canonical(h.Income), Expense: calc.Canonical(h.Expense), Net: net,
			SavingsRate: savingsRate(h.Income, net), ExpenseChange: calc.ChangeRatio(h.Expense, prevExpense),
			NetWorth: calc.Canonical(h.NetWorth),
		})
	}
	return out
}

func spendingBlock(bk *calc.Book, month time.Time) []model.CategorySpend {
	spending := bk.Spending(month)
	out := make([]model.CategorySpend, 0, len(spending))
	for _, s := range spending {
		out = append(out, model.CategorySpend{Category: model.CategoryKey(s.Category), Amount: s.Amount, PreviousAmount: s.Previous,
			Change: s.Change, Share: s.Share})
	}
	return out
}

// ---- Bütçe ----

func budgetLine(s calc.BudgetStatus) model.BudgetLine {
	return model.BudgetLine{
		BudgetID: s.BudgetID, Category: model.CategoryKey(s.Category), Limit: s.Limit, Spent: s.Spent,
		Remaining: s.Remaining, Progress: s.Progress, UsedPercent: s.Percent, State: model.BudgetState(s.State), IsFixed: s.IsFixed,
		SuggestedLimit: s.SuggestedLimit,
	}
}

func budgetBlock(bk *calc.Book, month time.Time) *model.BudgetOverview {
	clk := bk.Clock
	statuses := bk.Budgets(month)
	totals := calc.SumBudgets(statuses)
	alert := calc.TopBudgetAlert(statuses)
	out := &model.BudgetOverview{
		Month: clk.MonthKey(month), Lines: make([]model.BudgetLine, 0, len(statuses)),
		LimitTotal: totals.Limit, SpentTotal: totals.Spent, Remaining: totals.Remaining, Progress: totals.Progress,
		State: model.BudgetState(totals.State), TopAlert: &model.BudgetAlert{},
	}
	for _, s := range statuses {
		out.Lines = append(out.Lines, budgetLine(s))
	}
	if alert.Over != nil {
		l := budgetLine(*alert.Over)
		out.TopAlert.Over = &l
	}
	if alert.Warning != nil {
		l := budgetLine(*alert.Warning)
		out.TopAlert.Warning = &l
	}
	switch current := clk.CurrentMonth(); {
	case month.Equal(current):
		out.DaysLeft = calc.DaysLeftInMonth(clk)
		if s := bk.BudgetSuggestion(); s != nil {
			out.Suggestion = &model.BudgetSuggestion{Category: model.CategoryKey(s.Category), Months: s.Months, Average: s.Average,
				Limit: s.Limit, SuggestedLimit: s.SuggestedLimit}
		}
	case month.After(current):
		out.DaysLeft = clk.DaysInMonth(month)
	}
	return out
}

// ---- Özet ----

func dashboardBlock(bk *calc.Book) *model.Dashboard {
	clk := bk.Clock
	upcoming := bk.Upcoming()
	today := calc.TodaysTransactions(bk.State.Transactions, clk)
	total, _ := calc.NetTotal(today, bk.Rates)
	d := &model.Dashboard{
		NetWorth: netWorthBlock(bk), Month: monthSummary(bk, clk.CurrentMonth()), Budget: budgetBlock(bk, clk.CurrentMonth()),
		UpcomingPayments: make([]model.UpcomingPayment, 0, len(upcoming)), TodayTransactionIDs: make([]string, 0, len(today)),
		TodayTotal: total,
	}
	for _, u := range upcoming {
		d.UpcomingPayments = append(d.UpcomingPayments, model.UpcomingPayment{
			AccountID: u.AccountID, Title: u.Title, Institution: u.Institution, Kind: model.AccountKind(u.Kind),
			Amount: u.Amount, Date: u.Date.UTC(), DaysLeft: u.DaysLeft, IsSoon: u.IsSoon,
		})
	}
	for _, tx := range today {
		d.TodayTransactionIDs = append(d.TodayTransactionIDs, tx.ID)
	}
	for _, n := range bk.State.Notifications {
		if !n.IsRead {
			d.UnreadNotificationCount++
		}
	}
	return d
}

// ---- Hedefler ----

func goalsBlock(bk *calc.Book) *model.GoalsOverview {
	o := calc.GoalsOverviewOf(bk.State.Goals, bk.Clock)
	out := &model.GoalsOverview{
		Items: make([]model.GoalStatus, 0, len(o.Items)), TotalSaved: o.TotalSaved, SavedThisMonth: o.SavedThisMonth,
		ActiveCount: o.ActiveCount, CompletedCount: o.CompletedCount, NextGoalID: optStr(o.NextGoalID),
		CanAddGoal: bk.CanAddGoal(),
	}
	for _, s := range o.Items {
		out.Items = append(out.Items, model.GoalStatus{
			GoalID: s.GoalID, Progress: s.Progress, ProgressPercent: s.Percent, Remaining: s.Remaining,
			SavedThisMonth: s.SavedThisMonth, IsCompleted: s.IsCompleted, MonthsLeft: s.MonthsLeft,
			MonthlyNeeded: s.MonthlyNeeded, DeadlinePassed: s.DeadlinePassed,
		})
	}
	return out
}

// ---- Borçlar ----

func debtPlanBlock(p calc.DebtPlan, clk calc.Clock) *model.DebtPlan {
	out := &model.DebtPlan{
		Strategy: model.PayoffStrategy(p.Strategy), MonthlyBudget: p.MonthlyBudget, Months: p.Months,
		DebtFreeDate: p.DebtFreeDate(clk).UTC(), TotalInterest: p.TotalInterest, IsFeasible: p.IsFeasible,
		Order: append([]string{}, p.Order...), Payoffs: []model.DebtPayoff{}, FirstMonthPayments: []model.DebtAmount{},
		CumulativeInterest: append([]decimal.Decimal{}, p.CumulativeInterest...),
		TotalBalance:       append([]decimal.Decimal{}, p.TotalBalance...),
	}
	for _, id := range p.Order {
		if date, ok := p.PayoffDate(id, clk); ok {
			out.Payoffs = append(out.Payoffs, model.DebtPayoff{AccountID: id, Month: p.PayoffMonth[id], Date: date.UTC()})
		}
	}
	for _, x := range p.FirstMonthList() { // kapanış sırası, sonra kapanmayanlar
		out.FirstMonthPayments = append(out.FirstMonthPayments, model.DebtAmount{AccountID: x.ID, Amount: x.Amount})
	}
	return out
}

func debtsBlock(bk *calc.Book) *model.DebtsOverview {
	clk := bk.Clock
	d := bk.Debts()
	out := &model.DebtsOverview{
		Items: make([]model.DebtStatus, 0, len(d.Items)), LiabilitiesTotal: d.LiabilitiesTotal, OriginalTotal: d.OriginalTotal,
		PaidRatio: d.PaidRatio, MinimumTotal: d.MinimumTotal, BudgetMin: d.BudgetMin, BudgetMax: d.BudgetMax, BudgetStep: d.BudgetStep,
		ClosedCount: d.ClosedCount, PlanLocked: d.PlanLocked, InterestDifference: d.InterestDifference,
		QuickWinAccountID: optStr(d.QuickWinAccountID),
	}
	// Kilitli planda (ücretsiz plan, birden çok borç) planlar gönderilmez: Premium kartı gösterilir.
	if !d.PlanLocked {
		out.Plan, out.Avalanche, out.Snowball = debtPlanBlock(d.Plan, clk), debtPlanBlock(d.Avalanche, clk), debtPlanBlock(d.Snowball, clk)
	}
	for _, s := range d.Items {
		item := model.DebtStatus{
			AccountID: s.AccountID, IsClosed: s.IsClosed, Owed: s.Owed, PaidRatio: s.PaidRatio, CardUtilization: s.CardUtilization,
			CardAvailable: s.CardAvailable, MonthlyInterest: s.MonthlyInterest, InstallmentsLeft: s.InstallmentsLeft,
			DueDaysLeft: s.DueDaysLeft, DueTone: tonePtr(s.DueTone), PlannedThisMonth: s.PlannedThisMonth, PayoffMonth: s.PayoffMonth,
			PayoffDate: utcPtrTime(s.PayoffDate), Order: s.Order, NextInstallments: make([]model.Installment, 0, len(s.NextInstallments)),
			LastPaymentAmount: s.LastPaymentAmount, ClosedAmount: s.ClosedAmount,
		}
		for _, in := range s.NextInstallments {
			item.NextInstallments = append(item.NextInstallments, model.Installment{Number: in.Number, Date: in.Date.UTC(), Amount: in.Amount, DaysLeft: in.DaysLeft})
		}
		if s.Statement != nil {
			item.Statement = &model.CardStatement{CutDate: s.Statement.CutDate.UTC(), IsCut: s.Statement.IsCut, Amount: s.Statement.Amount}
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// ---- Hesaplar ----

func accountStatsBlock(bk *calc.Book) []model.AccountStat {
	stats := bk.AccountStats()
	out := make([]model.AccountStat, 0, len(stats))
	for _, s := range stats {
		out = append(out, model.AccountStat{AccountID: s.AccountID, MonthIn: s.MonthIn, MonthOut: s.MonthOut,
			MonthStartValue: s.MonthStartValue, MonthChange: s.MonthChange, DueDaysLeft: s.DueDaysLeft, DueTone: tonePtr(s.DueTone),
			AssetShare: s.AssetShare})
	}
	return out
}

func accountGroupsBlock(bk *calc.Book) []model.AccountGroup {
	groups := calc.AccountGroups(bk.State.Accounts, bk.Rates)
	out := make([]model.AccountGroup, 0, len(groups))
	for _, g := range groups {
		m := model.AccountGroup{Kind: model.AccountKind(g.Kind), AccountIDs: append([]string{}, g.AccountIDs...), Total: g.Total, IsLiability: g.IsLiability}
		for _, k := range g.Kinds {
			m.Kinds = append(m.Kinds, model.AccountKind(k))
		}
		out = append(out, m)
	}
	return out
}

// ---- Tekrarlayan ----

func recurringBlock(bk *calc.Book) *model.RecurringOverview {
	ov := calc.RecurringOverviewOf(bk.State.Recurring, bk.State.Transactions, bk.Clock, bk.Rates)
	statuses := bk.RecurringStatuses()
	out := &model.RecurringOverview{
		MonthlyTotal: ov.MonthlyTotal, IncomeSharePercent: ov.IncomeShare, ActiveCount: ov.ActiveCount,
		PaidTotal: ov.PaidTotal, Items: make([]model.RecurringStatus, 0, len(statuses)),
	}
	for _, s := range statuses {
		item := model.RecurringStatus{RecurringID: s.RecurringID, State: model.RecurringState(s.State),
			PaidTransactionID: optStr(s.PaidTransactionID), DaysLeft: s.DaysLeft, DueTone: model.DueTone(s.DueTone)}
		if p := s.PriceChange; p != nil {
			item.PriceChange = &model.PriceChange{PreviousAmount: p.Previous, NewAmount: p.New, Difference: p.Difference, YearlyDifference: p.YearlyDifference}
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// ---- Rapor ----

func reportBlock(bk *calc.Book, period model.ReportPeriod) *model.Report {
	r := bk.Report(calc.ReportPeriod(period))
	out := &model.Report{
		Period: period, From: r.From, To: r.To, Income: r.Income, Expense: r.Expense, Net: r.Net, SavingsRate: r.SavingsRate,
		Bars: make([]model.ReportBar, 0, len(r.Bars)), Categories: make([]model.ReportSlice, 0, len(r.Categories)),
		CategoryTotal: r.CategoryTotal, Series: make([]model.ReportSeries, 0, len(r.Series)), XMax: r.XMax,
		Merchants: make([]model.ReportMerchant, 0, len(r.Merchants)),
	}
	for _, b := range r.Bars {
		out.Bars = append(out.Bars, model.ReportBar{Key: b.Key, Income: b.Income, Expense: b.Expense, IsCurrent: b.IsCurrent})
	}
	for _, c := range r.Categories {
		s := model.ReportSlice{Amount: c.Amount, Share: c.Share}
		if c.Category != "" {
			k := model.CategoryKey(c.Category)
			s.Category = &k
		}
		out.Categories = append(out.Categories, s)
	}
	for _, s := range r.Series {
		series := model.ReportSeries{ID: s.ID, Points: make([]model.ReportPoint, 0, len(s.Points))}
		for _, p := range s.Points {
			series.Points = append(series.Points, model.ReportPoint{X: p.X, Key: p.Key, Value: p.Value})
		}
		out.Series = append(out.Series, series)
	}
	for _, m := range r.Merchants {
		out.Merchants = append(out.Merchants, model.ReportMerchant{Title: m.Title, Category: model.CategoryKey(m.Category), Count: m.Count,
			Total: m.Total, LatestTransactionID: m.LatestTransactionID})
	}
	return out
}

// ---- Hareket toplamları ----

func totalsBlock(t calc.TransactionTotals) *model.TransactionTotals {
	return &model.TransactionTotals{Count: t.Count, Total: t.Total, Income: t.Income, Expense: t.Expense, Days: dayTotalsBlock(t.Days)}
}

func dayTotalsBlock(days []calc.DayTotal) []model.DayTotal {
	out := make([]model.DayTotal, 0, len(days))
	for _, d := range days {
		out = append(out, model.DayTotal{Day: d.Day, Total: d.Total, Count: d.Count})
	}
	return out
}

func transactionTotalsBlock(bk *calc.Book, ids []string) *model.TransactionTotals {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[strings.ToUpper(id)] = true
	}
	var txs []store.Transaction
	for _, tx := range bk.State.Transactions {
		if want[tx.ID] {
			txs = append(txs, tx)
		}
	}
	return totalsBlock(calc.TotalsOf(txs, bk.Clock, bk.Rates))
}

// ---- Önizlemeler ----

func (r *Resolver) previewBook(ctx context.Context) (*calc.Book, *book, error) {
	b, err := r.query(ctx)
	if err != nil {
		return nil, nil, err
	}
	bk := calc.NewBook(b.State, b.Clock, b.Rates)
	bk.Fixed = r.DemoFixed
	bk.FreePlan = b.FreePlan
	return bk, b, nil
}

func goalPreview(ctx context.Context, bk *calc.Book, target decimal.Decimal, saved *decimal.Decimal, deadline *time.Time) (*model.GoalPreview, error) {
	c := &checker{}
	c.positive("target", target)
	s := zeroAmount
	if saved != nil {
		c.notNegative("saved", *saved)
		s = calc.Canonical(*saved)
	}
	c.optTimestamp("deadline", deadline)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	p := calc.PreviewGoal(calc.Canonical(target), s, deadline, bk.Clock)
	return &model.GoalPreview{Months: p.Months, MonthlyNeeded: p.MonthlyNeeded}, nil
}

func paymentPreview(ctx context.Context, b *book, debtID string, amount decimal.Decimal, fromAccountID *string) (*model.PaymentPreview, error) {
	debt, err := b.existingAccount(ctx, "debtID", debtID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	if !calc.IsLiability(debt.Kind) {
		c.fail("debtID", "borç hesabı (kart, kredi, kişi) olmalı")
	}
	c.notNegative("amount", amount)
	var source *store.Account
	if from := c.optID("fromAccountID", fromAccountID); from != nil {
		if source = b.Account(*from); source == nil {
			c.fail("fromAccountID", "hesap bulunamadı")
		}
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	p := calc.PreviewPayment(*debt, calc.Canonical(amount), source)
	return &model.PaymentPreview{DebtRemaining: p.DebtRemaining, ClosesDebt: p.ClosesDebt, SourceRemaining: p.SourceRemaining,
		InsufficientFunds: p.InsufficientFunds}, nil
}

func transactionPreview(ctx context.Context, b *book, in model.TransactionPreviewInput) (*model.TransactionPreview, error) {
	c := &checker{}
	amount := zeroAmount
	if in.Amount != nil {
		c.notNegative("input.amount", *in.Amount)
		amount = calc.Canonical(*in.Amount)
	}
	var account *store.Account
	if id := c.optID("input.accountID", in.AccountID); id != nil {
		if account = b.Account(*id); account == nil {
			c.fail("input.accountID", "hesap bulunamadı")
		}
	}
	c.timestamp("input.date", in.Date)
	currency := b.Rates.Base()
	if in.Currency != nil {
		c.currency("input.currency", *in.Currency)
		currency = *in.Currency
	}
	n := 1
	if in.Installments != nil {
		if *in.Installments < 1 || *in.Installments > maxInstallments {
			c.fail("input.installments", fmt.Sprintf("1 ile %d arasında olmalı", maxInstallments))
		}
		n = *in.Installments
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	p := calc.PreviewTransaction(calc.TransactionPreviewInput{Kind: string(in.Kind), Amount: amount, Account: account, Date: in.Date,
		Installments: n, Currency: currency}, b.Clock, b.Rates)
	if b.Rates.Base() != approxCurrency {
		p.ApproxTRY = nil // TL karşılığı yalnızca TRY tabanında anlamlı; kur (fxRate) tabana göredir
	}
	return &model.TransactionPreview{Installments: p.Installments, InstallmentAmount: p.InstallmentAmount, ApproxTry: p.ApproxTRY,
		FxRate: p.FXRate, StatementMonth: optStr(p.StatementMonth)}, nil
}
