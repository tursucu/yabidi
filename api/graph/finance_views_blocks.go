package graph

// FinanceView'un hesaplanmış blokları: calc sonuçlarının GraphQL biçimi.

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

const zeroAmount = decimal.Decimal("0.00")

func decPtr(d decimal.Decimal) *decimal.Decimal { return &d }

func floatPtr(f float64) *float64 { return &f }

func intPtr(n int) *int { return &n }

func strPtr(s string) *string { return &s }

func tonePtr(t calc.DueTone) *model.DueTone {
	v := model.DueTone(t)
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
	return floatPtr(calc.Ratio(net, income))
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
// geçmiş ayda geçmişteki değer, geçmişin dışındaysa kayıtlı ay sonu değeri, o da
// yoksa bugünkü değerden o aydan sonraki net akış çıkarılarak (calc.History kuralı).
func monthNetWorth(bk *calc.Book, month time.Time) decimal.Decimal {
	clk := bk.Clock
	current := bk.NetWorth().Net
	if !month.Before(clk.CurrentMonth()) {
		return current
	}
	key := clk.MonthKey(month)
	for _, h := range bk.History() {
		if h.Key == key {
			return h.NetWorth
		}
	}
	for _, s := range bk.State.Profile.NetWorthSnapshots {
		if s.Month == key {
			return calc.Canonical(s.Value)
		}
	}
	end := clk.AddMonths(1, clk.StartOfMonth(month))
	var after []store.Transaction
	for _, tx := range bk.State.Transactions {
		if !tx.Date.Before(end) {
			after = append(after, tx)
		}
	}
	flow, _ := calc.NetTotal(after, bk.Rates)
	return calc.Sub(current, flow)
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

// spendingBlock gider kategorileri ve önceki ay (bu ayda örnek modun sabit geçen ayı).
func spendingBlock(bk *calc.Book, month time.Time) []model.CategorySpend {
	clk := bk.Clock
	cur, _ := calc.SpentByCategory(bk.State.Transactions, month, clk, bk.Rates)
	prev := map[string]decimal.Decimal{}
	if month.Equal(clk.CurrentMonth()) {
		for _, c := range bk.LastMonthByCategory() {
			prev[c.Category] = c.Amount
		}
	} else {
		prev, _ = calc.SpentByCategory(bk.State.Transactions, clk.AddMonths(-1, month), clk, bk.Rates)
	}
	total := bk.Month(month).Expense
	out := make([]model.CategorySpend, 0, len(calc.ExpenseCategories()))
	for _, c := range calc.ExpenseCategories() {
		amount, previous := zeroAmount, zeroAmount
		if v, ok := cur[c]; ok {
			amount = v
		}
		if v, ok := prev[c]; ok {
			previous = calc.Canonical(v)
		}
		s := model.CategorySpend{Category: model.CategoryKey(c), Amount: amount, PreviousAmount: previous, Share: calc.Ratio(amount, total)}
		if calc.Sign(previous) > 0 {
			s.Change = floatPtr(calc.ChangeRatio(amount, previous))
		}
		out = append(out, s)
	}
	return out
}

// ---- Bütçe ----

func budgetLine(s calc.BudgetStatus) model.BudgetLine {
	line := model.BudgetLine{
		BudgetID: s.BudgetID, Category: model.CategoryKey(s.Category), Limit: s.Limit, Spent: s.Spent,
		Remaining: s.Remaining, Progress: s.Progress, UsedPercent: s.Percent, State: model.BudgetState(s.State), IsFixed: s.IsFixed,
	}
	if s.State == calc.BudgetOver {
		line.SuggestedLimit = decPtr(calc.RoundUpToStep(s.Spent, "250"))
	}
	return line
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
		out.Suggestion = budgetSuggestion(bk)
	case month.After(current):
		out.DaysLeft = clk.DaysInMonth(month)
	}
	return out
}

// Öneri kuralları (PlanBudgetSection'daki sabit 3.240 örneğinin yerine).
const (
	suggestionMonths = 3
	suggestionStep   = "500"
)

// budgetSuggestion sabit olmayan bütçelerden son 3 ayın (ilk hareketin ayından
// sonrası) ortalaması 500'e yukarı yuvarlanınca limiti aşanlardan en çok aşanı.
func budgetSuggestion(bk *calc.Book) *model.BudgetSuggestion {
	clk := bk.Clock
	txs := bk.State.Transactions
	if len(txs) == 0 || len(bk.State.Budgets) == 0 {
		return nil
	}
	first := txs[0].Date
	for _, tx := range txs[1:] {
		if tx.Date.Before(first) {
			first = tx.Date
		}
	}
	firstMonth := clk.StartOfMonth(first)
	var months []map[string]decimal.Decimal
	for back := 1; back <= suggestionMonths; back++ {
		m := clk.AddMonths(-back, clk.CurrentMonth())
		if m.Before(firstMonth) {
			break
		}
		sums, _ := calc.SpentByCategory(txs, m, clk, bk.Rates)
		months = append(months, sums)
	}
	if len(months) == 0 {
		return nil
	}
	var best *model.BudgetSuggestion
	var bestGap decimal.Decimal
	for _, b := range bk.State.Budgets {
		if b.IsFixed {
			continue
		}
		var parts []decimal.Decimal
		for _, sums := range months {
			if v, ok := sums[b.Category]; ok {
				parts = append(parts, v)
			}
		}
		average := calc.InstallmentAmount(calc.Sum(parts...), len(months)) // toplam / ay, kuruşa
		suggested := calc.RoundUpToStep(average, suggestionStep)
		if calc.Cmp(b.Limit, suggested) >= 0 {
			continue
		}
		gap := calc.Sub(suggested, b.Limit)
		if best == nil || calc.Cmp(gap, bestGap) > 0 {
			best = &model.BudgetSuggestion{Category: model.CategoryKey(b.Category), Months: len(months),
				Average: average, Limit: calc.Canonical(b.Limit), SuggestedLimit: suggested}
			bestGap = gap
		}
	}
	return best
}

// ---- Özet ----

func dashboardBlock(bk *calc.Book) *model.Dashboard {
	clk := bk.Clock
	upcoming := calc.UpcomingPayments(bk.State.Accounts, clk)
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
	goals := bk.State.Goals
	statuses := bk.Goals()
	totals := calc.GoalTotalsOf(goals)
	out := &model.GoalsOverview{
		Items: make([]model.GoalStatus, 0, len(statuses)), TotalSaved: totals.TotalSaved, SavedThisMonth: totals.SavedThisMonth,
		ActiveCount: totals.ActiveCount, CompletedCount: totals.CompletedCount,
	}
	for i, s := range statuses {
		item := model.GoalStatus{
			GoalID: s.GoalID, Progress: s.Progress, ProgressPercent: s.Percent, Remaining: s.Remaining,
			SavedThisMonth: calc.Canonical(goals[i].SavedThisMonth), IsCompleted: s.IsCompleted,
			MonthlyNeeded: s.MonthlyNeeded, DeadlinePassed: s.DeadlinePassed && !s.IsCompleted,
		}
		if goals[i].Deadline != nil && !s.IsCompleted {
			item.MonthsLeft = intPtr(s.MonthsLeft)
		}
		out.Items = append(out.Items, item)
	}
	// Sıradaki hedef: tamamlanmamışlardan ilerlemesi en yüksek; eşitse en yeni
	// (uygulama hedefleri yeniden eskiye tutar ve ilk en yükseği seçer).
	best := -1
	for i := len(statuses) - 1; i >= 0; i-- {
		if statuses[i].IsCompleted {
			continue
		}
		if best < 0 || statuses[best].Progress < statuses[i].Progress {
			best = i
		}
	}
	if best >= 0 {
		out.NextGoalID = strPtr(statuses[best].GoalID)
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
	for _, line := range p.Lines {
		out.FirstMonthPayments = append(out.FirstMonthPayments, model.DebtAmount{AccountID: line.ID, Amount: line.FirstMonthPayment})
	}
	return out
}

func debtsBlock(bk *calc.Book) *model.DebtsOverview {
	clk, st := bk.Clock, bk.State
	inputs := bk.DebtInputs()
	avalanche, snowball := calc.Avalanche, calc.Snowball
	plan := bk.DebtPlan(nil, nil)
	av := bk.DebtPlan(&avalanche, nil)
	sb := bk.DebtPlan(&snowball, nil)
	lower, upper, step := calc.DebtBudgetRange(inputs)
	out := &model.DebtsOverview{
		LiabilitiesTotal: bk.NetWorth().Liabilities, OriginalTotal: calc.DebtOriginalTotal(st.Accounts, bk.Rates),
		PaidRatio: calc.DebtPaidRatio(st.Accounts, bk.Rates), MinimumTotal: calc.MinimumPaymentTotal(inputs),
		BudgetMin: lower, BudgetMax: upper, BudgetStep: step,
		Plan: debtPlanBlock(plan, clk), Avalanche: debtPlanBlock(av, clk), Snowball: debtPlanBlock(sb, clk),
		InterestDifference: calc.Sub(sb.TotalInterest, av.TotalInterest),
	}
	for _, id := range sb.Order {
		m, ok := av.PayoffMonth[id]
		if !ok || sb.PayoffMonth[id] < m {
			out.QuickWinAccountID = strPtr(id)
			break
		}
	}
	// Sıra: plandaki açık borçlar, planda olmayan açıklar, kapananlar, arşivdekiler.
	var planned, open, closed, archived []store.Account
	inPlan := map[string]int{}
	for i, id := range plan.Order {
		inPlan[id] = i
	}
	byOrder := make([]*store.Account, len(plan.Order))
	for _, a := range st.Accounts {
		if !calc.IsLiability(a.Kind) {
			continue
		}
		switch {
		case a.IsArchived:
			archived = append(archived, a)
		case calc.Sign(a.Balance) <= 0:
			closed = append(closed, a)
			out.ClosedCount++
		default:
			if i, ok := inPlan[a.ID]; ok {
				acc := a
				byOrder[i] = &acc
			} else {
				open = append(open, a)
			}
		}
	}
	for _, a := range byOrder {
		if a != nil {
			planned = append(planned, *a)
		}
	}
	all := append(append(append(planned, open...), closed...), archived...)
	out.Items = make([]model.DebtStatus, 0, len(all))
	for _, a := range all {
		out.Items = append(out.Items, debtStatus(bk, a, plan))
	}
	return out
}

func debtStatus(bk *calc.Book, a store.Account, plan calc.DebtPlan) model.DebtStatus {
	clk := bk.Clock
	owed := maxZero(a.Balance)
	closed := calc.Sign(a.Balance) <= 0
	s := model.DebtStatus{
		AccountID: a.ID, IsClosed: closed, Owed: owed, MonthlyInterest: calc.MonthlyInterest(a),
		PlannedThisMonth: zeroAmount, NextInstallments: []model.Installment{},
	}
	if a.OriginalBalance != nil && calc.Sign(*a.OriginalBalance) > 0 {
		r := calc.Ratio(calc.Sub(*a.OriginalBalance, owed), *a.OriginalBalance)
		s.PaidRatio = floatPtr(min(1, max(0, r)))
	}
	if a.Kind == calc.AccountCreditCard && a.CardLimit != nil && calc.Sign(*a.CardLimit) > 0 {
		s.CardUtilization = floatPtr(min(1, calc.Ratio(owed, *a.CardLimit)))
		s.CardAvailable = decPtr(maxZero(calc.Sub(*a.CardLimit, owed)))
	}
	if a.Kind == calc.AccountLoan && a.InstallmentsTotal != nil {
		s.InstallmentsLeft = intPtr(max(*a.InstallmentsTotal-intOr(a.InstallmentsPaid, 0), 0))
	}
	if a.NextPaymentDate != nil {
		days := calc.DueDaysLeft(*a.NextPaymentDate, clk)
		s.DueDaysLeft = intPtr(days)
		if !closed {
			s.DueTone = tonePtr(calc.DueToneFor(days, calc.DebtWindow))
		}
	}
	if v, ok := plan.FirstMonthPayments[a.ID]; ok {
		s.PlannedThisMonth = v
	}
	if m, ok := plan.PayoffMonth[a.ID]; ok {
		s.PayoffMonth = intPtr(m)
		if date, ok := plan.PayoffDate(a.ID, clk); ok {
			d := date.UTC()
			s.PayoffDate = &d
		}
	}
	for i, id := range plan.Order {
		if id == a.ID {
			s.Order = intPtr(i + 1)
		}
	}
	if a.Kind == calc.AccountLoan && !closed {
		paid := intOr(a.InstallmentsPaid, 0)
		left := max(intOr(a.InstallmentsTotal, 0)-paid, 0)
		amount := zeroAmount
		switch {
		case a.NextPaymentAmount != nil:
			amount = calc.Canonical(*a.NextPaymentAmount)
		case a.MinimumPayment != nil:
			amount = calc.Canonical(*a.MinimumPayment)
		}
		start := clk.Today()
		if a.NextPaymentDate != nil {
			start = *a.NextPaymentDate
		}
		for k := range min(6, left) {
			date := clk.AddMonths(k, start)
			s.NextInstallments = append(s.NextInstallments, model.Installment{
				Number: paid + 1 + k, Date: date.UTC(), Amount: amount, DaysLeft: calc.DueDaysLeft(date, clk),
			})
		}
	}
	if a.Kind == calc.AccountCreditCard && a.StatementDay != nil {
		cut := clk.StatementDate(*a.StatementDay, clk.CurrentMonth())
		isCut := cut.Before(clk.Today())
		amount := a.Balance
		if isCut && a.NextPaymentAmount != nil {
			amount = *a.NextPaymentAmount
		}
		s.Statement = &model.CardStatement{CutDate: cut.UTC(), IsCut: isCut, Amount: maxZero(amount)}
	}
	var last *store.Transaction
	for i := range bk.State.Transactions {
		if tx := bk.State.Transactions[i]; tx.ToAccountID != nil && *tx.ToAccountID == a.ID {
			last = &bk.State.Transactions[i]
		}
	}
	if last != nil {
		s.LastPaymentAmount = decPtr(calc.Canonical(last.Amount))
		if closed {
			s.ClosedAmount = decPtr(maxZero(calc.Add(a.Balance, last.Amount)))
		}
	}
	return s
}

// ---- Hesaplar ----

// amountIn hareket tutarının hesabın para birimindeki karşılığı (calc.Balances kuralı).
func amountIn(tx store.Transaction, a store.Account, rates calc.Rates) (decimal.Decimal, bool) {
	if calc.CurrencyOf(tx.Currency) == calc.CurrencyOf(a.Currency) {
		return calc.Canonical(tx.Amount), true
	}
	if calc.CurrencyOf(a.Currency) == calc.BaseCurrency && tx.ApproxTRY != nil {
		return calc.Canonical(*tx.ApproxTRY), true
	}
	return rates.Convert(tx.Amount, tx.Currency, a.Currency)
}

func accountStatsBlock(bk *calc.Book) []model.AccountStat {
	clk := bk.Clock
	inMonth := calc.TransactionsInMonth(bk.State.Transactions, clk.CurrentMonth(), clk)
	assets := bk.NetWorth().Assets
	out := make([]model.AccountStat, 0, len(bk.State.Accounts))
	for _, a := range bk.State.Accounts {
		var in, outs []decimal.Decimal
		for _, tx := range inMonth {
			v, ok := amountIn(tx, a, bk.Rates)
			if !ok {
				continue
			}
			from := tx.AccountID != nil && *tx.AccountID == a.ID
			to := tx.ToAccountID != nil && *tx.ToAccountID == a.ID
			switch tx.Kind {
			case calc.KindIncome:
				if from {
					in = append(in, v)
				}
			case calc.KindExpense:
				if from {
					outs = append(outs, v)
				}
			case calc.KindTransfer:
				if to {
					in = append(in, v)
				}
				if from {
					outs = append(outs, v)
				}
			}
		}
		s := model.AccountStat{AccountID: a.ID, MonthIn: calc.Sum(in...), MonthOut: calc.Sum(outs...)}
		if a.Kind == calc.AccountInvestment {
			if start, ok := investmentMonthStart(a.Balance, a.MonthChangePercent); ok {
				s.MonthStartValue = decPtr(start)
				s.MonthChange = decPtr(calc.Sub(a.Balance, start))
			}
		}
		if calc.IsLiability(a.Kind) && a.NextPaymentDate != nil {
			days := calc.DueDaysLeft(*a.NextPaymentDate, clk)
			s.DueDaysLeft = intPtr(days)
			if calc.Sign(a.Balance) > 0 {
				s.DueTone = tonePtr(calc.DueToneFor(days, calc.DebtWindow))
			}
		}
		if !a.IsArchived && !calc.IsLiability(a.Kind) {
			if v, ok := bk.Rates.ToBase(a.Balance, a.Currency); ok {
				s.AssetShare = floatPtr(calc.Ratio(v, assets))
			}
		}
		out = append(out, s)
	}
	return out
}

// accountGroupOrder Hesaplar ekranının grupları (AccountsView.groups).
var accountGroupOrder = [][]string{
	{calc.AccountBank}, {calc.AccountCash}, {calc.AccountInvestment},
	{calc.AccountCreditCard, calc.AccountLoan}, {calc.AccountPerson},
}

func accountGroupsBlock(bk *calc.Book) []model.AccountGroup {
	out := []model.AccountGroup{}
	for _, kinds := range accountGroupOrder {
		g := model.AccountGroup{Kind: model.AccountKind(kinds[0]), AccountIDs: []string{}, IsLiability: calc.IsLiability(kinds[0])}
		for _, k := range kinds {
			g.Kinds = append(g.Kinds, model.AccountKind(k))
		}
		var totals []decimal.Decimal
		for _, a := range bk.State.Accounts {
			if a.IsArchived || !containsStr(kinds, a.Kind) {
				continue
			}
			g.AccountIDs = append(g.AccountIDs, a.ID)
			if v, ok := bk.Rates.ToBase(a.Balance, a.Currency); ok {
				totals = append(totals, v)
			}
		}
		if len(g.AccountIDs) == 0 {
			continue
		}
		g.Total = calc.Sum(totals...)
		out = append(out, g)
	}
	return out
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// investmentMonthStart yatırımın ay başı değeri: bakiye / (1 + yüzde/100),
// kuruşa yarım yukarı (AccountDetailView.monthStartValue). Yüzde yoksa ya da
// −100 ve altıysa false.
func investmentMonthStart(balance decimal.Decimal, pct *float64) (decimal.Decimal, bool) {
	if pct == nil || *pct <= -100 {
		return "", false
	}
	factor, ok := new(big.Rat).SetString(strconv.FormatFloat(1+*pct/100, 'f', -1, 64))
	if !ok || factor.Sign() <= 0 {
		return "", false
	}
	b, ok := new(big.Rat).SetString(string(balance))
	if !ok {
		return "", false
	}
	return roundRat(new(big.Rat).Quo(b, factor), 2), true
}

// investmentChangePercent (değer / ay başı − 1) × 100; ay başı ≤ 0 ise false.
func investmentChangePercent(value, base decimal.Decimal) (float64, bool) {
	v, ok1 := new(big.Rat).SetString(string(value))
	b, ok2 := new(big.Rat).SetString(string(base))
	if !ok1 || !ok2 || b.Sign() <= 0 {
		return 0, false
	}
	r, _ := new(big.Rat).Sub(new(big.Rat).Quo(v, b), big.NewRat(1, 1)).Float64()
	return r * 100, true
}

// roundRat kesri scale ondalığa yarım sıfırdan uzağa yuvarlar ve kablo biçiminde yazar.
func roundRat(r *big.Rat, scale int) decimal.Decimal {
	s := r.FloatString(scale + 1)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	// scale+1 basamak kesilmiş (sıfıra doğru); son basamak ≥ 5 ise yukarı.
	exact := new(big.Rat).Abs(r)
	shift := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil))
	scaled := new(big.Rat).Mul(exact, shift)
	q := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	rem := new(big.Rat).Sub(scaled, new(big.Rat).SetInt(q))
	if rem.Cmp(big.NewRat(1, 2)) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	_ = s
	out := new(big.Rat).SetFrac(q, shift.Num())
	txt := out.FloatString(scale)
	if neg && out.Sign() != 0 {
		txt = "-" + txt
	}
	return calc.Canonical(decimal.Decimal(txt))
}

// ---- Tekrarlayan ----

func recurringBlock(bk *calc.Book) *model.RecurringOverview {
	clk := bk.Clock
	ov := calc.RecurringOverviewOf(bk.State.Recurring, bk.State.Transactions, clk, bk.Rates)
	out := &model.RecurringOverview{
		MonthlyTotal: ov.MonthlyTotal, IncomeSharePercent: ov.IncomeShare, ActiveCount: ov.ActiveCount,
		PaidTotal: ov.PaidTotal, Items: make([]model.RecurringStatus, 0, len(bk.State.Recurring)),
	}
	month := clk.CurrentMonth()
	previous := clk.AddMonths(-1, month)
	for _, r := range bk.State.Recurring {
		days := calc.DueDaysLeft(r.NextDate, clk)
		item := model.RecurringStatus{RecurringID: r.ID, State: model.RecurringStateUpcoming, DaysLeft: days,
			DueTone: model.DueTone(calc.DueToneFor(days, calc.SoonWindow))}
		tx, paid := calc.LatestRecurringTransaction(r, bk.State.Transactions, &month, clk)
		switch {
		case r.IsPaused:
			item.State = model.RecurringStatePaused
		case paid:
			item.State = model.RecurringStatePaid
			item.PaidTransactionID = strPtr(tx.ID)
			if prev, ok := calc.LatestRecurringTransaction(r, bk.State.Transactions, &previous, clk); ok && calc.Cmp(tx.Amount, prev.Amount) > 0 {
				diff := calc.Sub(tx.Amount, prev.Amount)
				item.PriceChange = &model.PriceChange{PreviousAmount: calc.Canonical(prev.Amount), NewAmount: calc.Canonical(tx.Amount),
					Difference: diff, YearlyDifference: mulInt(diff, 12)}
			}
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// ---- Hareket toplamları ----

func totalsOf(bk *calc.Book, txs []store.Transaction) *model.TransactionTotals {
	var income, expense []decimal.Decimal
	for _, tx := range txs {
		v, ok := bk.Rates.TransactionInBase(tx)
		if !ok {
			continue
		}
		switch tx.Kind {
		case calc.KindIncome:
			income = append(income, v)
		case calc.KindExpense:
			expense = append(expense, v)
		}
	}
	total, _ := calc.NetTotal(txs, bk.Rates)
	return &model.TransactionTotals{Count: len(txs), Total: total, Income: calc.Sum(income...), Expense: calc.Sum(expense...),
		Days: dayTotals(bk, txs)}
}

func dayTotals(bk *calc.Book, txs []store.Transaction) []model.DayTotal {
	sections := calc.DaySections(txs, bk.Clock, bk.Rates)
	out := make([]model.DayTotal, 0, len(sections))
	for _, s := range sections {
		out = append(out, model.DayTotal{Day: dayKey(bk.Clock, s.Day), Total: s.Total, Count: len(s.Transactions)})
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
	return totalsOf(bk, txs)
}

// ---- Önizlemeler ----

func (r *Resolver) previewBook(ctx context.Context) (*calc.Book, *book, error) {
	b, err := r.query(ctx)
	if err != nil {
		return nil, nil, err
	}
	bk := calc.NewBook(b.state, b.clk, fxRates)
	bk.Fixed = r.DemoFixed
	return bk, b, nil
}

// maxTotalsIDs transactionTotals'ta en çok kimlik.
const maxTotalsIDs = 5000

// reportBlock dönem raporu (calc.BuildReport gelince onu kullanır).
func reportBlock(ctx context.Context, bk *calc.Book, period model.ReportPeriod) (*model.Report, error) {
	return nil, &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Rapor henüz hazır değil.", Extensions: map[string]any{"code": "NOT_IMPLEMENTED"}}
}

func goalPreview(ctx context.Context, bk *calc.Book, target decimal.Decimal, saved *decimal.Decimal, deadline *time.Time) (*model.GoalPreview, error) {
	c := &checker{}
	c.positive("target", target)
	g := store.Goal{Target: calc.Canonical(target), Saved: zeroAmount, Deadline: deadline}
	if saved != nil {
		c.notNegative("saved", *saved)
		g.Saved = calc.Canonical(*saved)
	}
	c.optTimestamp("deadline", deadline)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	out := &model.GoalPreview{}
	if deadline == nil {
		return out, nil
	}
	out.Months = intPtr(calc.GoalMonthsLeft(*deadline, bk.Clock))
	if v, ok := calc.GoalMonthlyNeeded(g, bk.Clock); ok {
		out.MonthlyNeeded = &v
	}
	return out, nil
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
	from := c.optID("fromAccountID", fromAccountID)
	var source *store.Account
	if from != nil {
		if source = b.account(*from); source == nil {
			c.fail("fromAccountID", "hesap bulunamadı")
		}
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	out := &model.PaymentPreview{
		DebtRemaining: maxZero(calc.Sub(debt.Balance, amount)),
		ClosesDebt:    calc.Sign(debt.Balance) > 0 && calc.Cmp(amount, debt.Balance) >= 0,
	}
	if source != nil {
		left := calc.Sub(source.Balance, amount)
		out.SourceRemaining = &left
		out.InsufficientFunds = calc.Sign(left) < 0
	}
	return out, nil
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
		if account = b.account(*id); account == nil {
			c.fail("input.accountID", "hesap bulunamadı")
		}
	}
	c.timestamp("input.date", in.Date)
	currency := calc.BaseCurrency
	if in.Currency != nil {
		c.currency("input.currency", *in.Currency)
		currency = *in.Currency
	}
	n := 1
	cardExpense := in.Kind == model.TransactionKindExpense && account != nil && account.Kind == calc.AccountCreditCard
	if in.Installments != nil && cardExpense {
		if *in.Installments < 1 || *in.Installments > maxInstallments {
			c.fail("input.installments", fmt.Sprintf("1 ile %d arasında olmalı", maxInstallments))
		}
		n = *in.Installments
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	out := &model.TransactionPreview{Installments: n, InstallmentAmount: calc.InstallmentAmount(amount, n)}
	if calc.CurrencyOf(currency) != calc.BaseCurrency {
		if rate, ok := fxRates.ToBase("1", currency); ok {
			out.FxRate = &rate
		}
		if v, ok := calc.ApproxTRY(out.InstallmentAmount, currency, fxRates); ok {
			out.ApproxTry = &v
		}
	}
	if account != nil && account.Kind == calc.AccountCreditCard && account.StatementDay != nil {
		out.StatementMonth = strPtr(b.clk.MonthKey(b.clk.StatementMonth(in.Date, *account.StatementDay)))
	}
	return out, nil
}
