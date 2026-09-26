package calc

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// testdata/ios-mock-view.json: uygulamanın bugünkü Swift hesaplarıyla üretilmiş
// örnek görünüm (ios-thin, financeView sorgusunun biçimi). calc'ın çıktıları
// GraphQL biçimine çevrilip blok blok karşılaştırılır: tutarlar ve metinler
// birebir, oranlar 1e-9 payla, tarihler güne göre.

func TestIOSMockView(t *testing.T) {
	path := os.Getenv("IOS_GOLDEN")
	if path == "" {
		path = "testdata/ios-mock-view.json"
	}
	var golden struct {
		FinanceView map[string]any `json:"financeView"`
		Previews    map[string]any `json:"previews"`
	}
	readJSON(t, path, &golden)
	b := demoBook(t)
	clk := b.Clock
	fv := golden.FinanceView

	iso := func(tm time.Time) string { return tm.In(clk.Location()).Format(timeISO) }
	optS := func(p *decimal.Decimal) any {
		if p == nil {
			return nil
		}
		return string(*p)
	}
	optI := func(p *int) any {
		if p == nil {
			return nil
		}
		return *p
	}
	optF := func(p *float64) any {
		if p == nil {
			return nil
		}
		return *p
	}
	line := func(s BudgetStatus) map[string]any {
		return map[string]any{"budgetID": s.BudgetID, "category": s.Category, "limit": string(s.Limit), "spent": string(s.Spent),
			"remaining": string(s.Remaining), "progress": s.Progress, "usedPercent": s.Percent, "state": string(s.State),
			"isFixed": s.IsFixed, "suggestedLimit": optS(s.SuggestedLimit)}
	}
	// Geçmiş ve ay özeti.
	hist := b.History()
	var history []any
	prevExpense := ""
	for _, h := range hist {
		m := map[string]any{"month": h.Key, "income": string(h.Income), "expense": string(h.Expense),
			"net": string(Sub(h.Income, h.Expense)), "netWorth": string(h.NetWorth)}
		if Sign(h.Income) > 0 {
			m["savingsRate"] = Ratio(Sub(h.Income, h.Expense), h.Income)
		} else {
			m["savingsRate"] = nil
		}
		m["expenseChange"] = 0.0
		if prevExpense != "" {
			m["expenseChange"] = ChangeRatio(h.Expense, decimal.Decimal(prevExpense))
		}
		prevExpense = string(h.Expense)
		history = append(history, m)
	}
	diff(t, "history", history, fv["history"])

	o := b.Overview()
	var budgetLines []any
	for _, s := range o.Budgets {
		budgetLines = append(budgetLines, line(s))
	}
	var over, warning any
	if o.Alert.Over != nil {
		over = line(*o.Alert.Over)
	}
	if o.Alert.Warning != nil {
		warning = line(*o.Alert.Warning)
	}
	var suggestion any
	if s := b.BudgetSuggestion(); s != nil {
		suggestion = map[string]any{"category": s.Category, "months": s.Months, "average": string(s.Average),
			"limit": string(s.Limit), "suggestedLimit": string(s.SuggestedLimit)}
	}
	var upcoming []any
	for _, u := range o.Upcoming {
		upcoming = append(upcoming, map[string]any{"accountID": u.AccountID, "title": u.Title, "institution": u.Institution,
			"kind": u.Kind, "amount": string(u.Amount), "date": iso(u.Date), "daysLeft": u.DaysLeft, "isSoon": u.IsSoon})
	}
	var todayIDs []any
	for _, tx := range o.TodayTransactions {
		todayIDs = append(todayIDs, tx.ID)
	}
	dashboard := map[string]any{
		"budget": map[string]any{"month": o.Month, "lines": budgetLines, "limitTotal": string(o.BudgetTotals.Limit),
			"spentTotal": string(o.BudgetTotals.Spent), "remaining": string(o.BudgetTotals.Remaining),
			"progress": o.BudgetTotals.Progress, "state": string(o.BudgetTotals.State), "daysLeft": o.DaysLeftInMonth,
			"topAlert": map[string]any{"over": over, "warning": warning}, "suggestion": suggestion},
		"month": map[string]any{"month": o.Month, "income": string(o.Flows.Income), "expense": string(o.Flows.Expense),
			"net": string(o.Flows.Net), "savingsRate": o.Flows.SavingsRate, "expenseChange": o.ExpenseChangeVsLastMonth,
			"netWorth": string(o.NetWorth.Net)},
		"netWorth": map[string]any{"value": string(o.NetWorth.Net), "assets": string(o.NetWorth.Assets),
			"liabilities": string(o.NetWorth.Liabilities), "changeThisMonth": string(o.NetWorthChangeThisMonth)},
		"upcomingPayments": upcoming, "todayTransactionIDs": todayIDs, "todayTotal": string(o.TodayTotal),
		"unreadNotificationCount": o.UnreadNotifications,
	}
	diff(t, "dashboard", dashboard, fv["dashboard"])

	var spending []any
	for _, s := range b.Spending(clk.CurrentMonth()) {
		spending = append(spending, map[string]any{"category": s.Category, "amount": string(s.Amount),
			"previousAmount": string(s.Previous), "change": optF(s.Change), "share": s.Share})
	}
	diff(t, "spending", spending, fv["spending"])

	var stats []any
	for _, s := range b.AccountStats() {
		var tone any
		if s.DueTone != nil {
			tone = string(*s.DueTone)
		}
		stats = append(stats, map[string]any{"accountID": s.AccountID, "monthIn": string(s.MonthIn), "monthOut": string(s.MonthOut),
			"monthStartValue": optS(s.MonthStartValue), "monthChange": optS(s.MonthChange), "dueDaysLeft": optI(s.DueDaysLeft),
			"dueTone": tone, "assetShare": optF(s.AssetShare)})
	}
	diff(t, "accountStats", stats, fv["accountStats"])

	var groups []any
	for _, g := range AccountGroups(b.State.Accounts, nil) {
		groups = append(groups, map[string]any{"kind": g.Kind, "kinds": g.Kinds, "accountIDs": g.AccountIDs, "total": string(g.Total),
			"isLiability": g.IsLiability})
	}
	diff(t, "accountGroups", groups, fv["accountGroups"])

	gov := GoalsOverviewOf(b.State.Goals, clk)
	var goalItems []any
	for _, s := range gov.Items {
		goalItems = append(goalItems, map[string]any{"goalID": s.GoalID, "progress": s.Progress, "progressPercent": s.Percent,
			"remaining": string(s.Remaining), "savedThisMonth": string(s.SavedThisMonth), "isCompleted": s.IsCompleted,
			"monthsLeft": optI(s.MonthsLeft), "monthlyNeeded": optS(s.MonthlyNeeded), "deadlinePassed": s.DeadlinePassed})
	}
	var next any
	if gov.NextGoalID != "" {
		next = gov.NextGoalID
	}
	diff(t, "goalsOverview", map[string]any{"items": goalItems, "totalSaved": string(gov.TotalSaved),
		"savedThisMonth": string(gov.SavedThisMonth), "activeCount": gov.ActiveCount, "completedCount": gov.CompletedCount,
		"nextGoalID": next}, fv["goalsOverview"])

	plan := func(p DebtPlan) map[string]any {
		var order, payoffs, first, cum, tot []any
		for _, id := range p.Order {
			order = append(order, id)
			d, _ := p.PayoffDate(id, clk)
			payoffs = append(payoffs, map[string]any{"accountID": id, "month": p.PayoffMonth[id], "date": iso(d)})
		}
		for _, x := range p.FirstMonthList() {
			first = append(first, map[string]any{"accountID": x.ID, "amount": string(x.Amount)})
		}
		for _, v := range p.CumulativeInterest {
			cum = append(cum, string(v))
		}
		for _, v := range p.TotalBalance {
			tot = append(tot, string(v))
		}
		return map[string]any{"strategy": string(p.Strategy), "monthlyBudget": string(p.MonthlyBudget), "months": p.Months,
			"debtFreeDate": iso(p.DebtFreeDate(clk)), "totalInterest": string(p.TotalInterest), "isFeasible": p.IsFeasible,
			"order": order, "payoffs": payoffs, "firstMonthPayments": first, "cumulativeInterest": cum, "totalBalance": tot}
	}
	debts := b.Debts()
	var items []any
	for _, s := range debts.Items {
		var tone any
		if s.DueTone != nil {
			tone = string(*s.DueTone)
		}
		var payoff any
		if s.PayoffDate != nil {
			payoff = iso(*s.PayoffDate)
		}
		var inst []any
		for _, x := range s.NextInstallments {
			inst = append(inst, map[string]any{"number": x.Number, "date": iso(x.Date), "amount": string(x.Amount), "daysLeft": x.DaysLeft})
		}
		if inst == nil {
			inst = []any{}
		}
		var statement any
		if s.Statement != nil {
			statement = map[string]any{"cutDate": iso(s.Statement.CutDate), "isCut": s.Statement.IsCut, "amount": string(s.Statement.Amount)}
		}
		items = append(items, map[string]any{"accountID": s.AccountID, "isClosed": s.IsClosed, "owed": string(s.Owed),
			"paidRatio": optF(s.PaidRatio), "cardUtilization": optF(s.CardUtilization), "cardAvailable": optS(s.CardAvailable),
			"monthlyInterest": string(s.MonthlyInterest), "installmentsLeft": optI(s.InstallmentsLeft), "dueDaysLeft": optI(s.DueDaysLeft),
			"dueTone": tone, "plannedThisMonth": string(s.PlannedThisMonth), "payoffMonth": optI(s.PayoffMonth), "payoffDate": payoff,
			"order": optI(s.Order), "nextInstallments": inst, "statement": statement, "lastPaymentAmount": optS(s.LastPaymentAmount),
			"closedAmount": optS(s.ClosedAmount)})
	}
	var quick any
	if debts.QuickWinAccountID != "" {
		quick = debts.QuickWinAccountID
	}
	diff(t, "debts", map[string]any{"items": items, "liabilitiesTotal": string(debts.LiabilitiesTotal),
		"originalTotal": string(debts.OriginalTotal), "paidRatio": debts.PaidRatio, "minimumTotal": string(debts.MinimumTotal),
		"budgetMin": string(debts.BudgetMin), "budgetMax": string(debts.BudgetMax), "budgetStep": string(debts.BudgetStep),
		"closedCount": debts.ClosedCount, "plan": plan(debts.Plan), "avalanche": plan(debts.Avalanche), "snowball": plan(debts.Snowball),
		"interestDifference": string(debts.InterestDifference), "quickWinAccountID": quick}, fv["debts"])

	ro := RecurringOverviewOf(b.State.Recurring, b.State.Transactions, clk, nil)
	var ritems []any
	for _, s := range b.RecurringStatuses() {
		var paid, pc any
		if s.PaidTransactionID != "" {
			paid = s.PaidTransactionID
		}
		if s.PriceChange != nil {
			pc = map[string]any{"previousAmount": string(s.PriceChange.Previous), "newAmount": string(s.PriceChange.New),
				"difference": string(s.PriceChange.Difference), "yearlyDifference": string(s.PriceChange.YearlyDifference)}
		}
		ritems = append(ritems, map[string]any{"recurringID": s.RecurringID, "state": string(s.State), "paidTransactionID": paid,
			"daysLeft": s.DaysLeft, "dueTone": string(s.DueTone), "priceChange": pc})
	}
	diff(t, "recurringOverview", map[string]any{"monthlyTotal": string(ro.MonthlyTotal), "incomeSharePercent": optI(ro.IncomeShare),
		"activeCount": ro.ActiveCount, "paidTotal": string(ro.PaidTotal), "items": ritems}, fv["recurringOverview"])

	for key, period := range map[string]ReportPeriod{"reportWeek": ReportWeek, "reportMonth": ReportMonth, "reportYear": ReportYear} {
		r := b.Report(period)
		var bars, cats, series, merchants []any
		for _, x := range r.Bars {
			bars = append(bars, map[string]any{"key": x.Key, "income": string(x.Income), "expense": string(x.Expense), "isCurrent": x.IsCurrent})
		}
		for _, x := range r.Categories {
			var c any
			if x.Category != "" {
				c = x.Category
			}
			cats = append(cats, map[string]any{"category": c, "amount": string(x.Amount), "share": x.Share})
		}
		for _, s := range r.Series {
			var pts []any
			for _, p := range s.Points {
				pts = append(pts, map[string]any{"x": p.X, "key": p.Key, "value": string(p.Value)})
			}
			series = append(series, map[string]any{"id": s.ID, "points": pts})
		}
		for _, m := range r.Merchants {
			merchants = append(merchants, map[string]any{"title": m.Title, "category": m.Category, "count": m.Count,
				"total": string(m.Total), "latestTransactionID": m.LatestTransactionID})
		}
		got := map[string]any{"from": r.From, "to": r.To, "income": string(r.Income),
			"expense": string(r.Expense), "net": string(r.Net), "savingsRate": optF(r.SavingsRate), "bars": bars, "categories": cats,
			"categoryTotal": string(r.CategoryTotal), "series": series, "xMax": r.XMax, "merchants": merchants}
		diff(t, key, got, fv[key])
	}

	var days []any
	for _, d := range DayTotals(b.State.Transactions, clk, nil) {
		days = append(days, map[string]any{"day": d.Day, "total": string(d.Total), "count": d.Count})
	}
	diff(t, "dayTotals", days, fv["dayTotals"])

	var extras []any
	for _, tx := range b.State.Transactions {
		var total any
		if tx.InstallmentTotal != nil {
			total = string(Mul(tx.Amount, decimal.Decimal(fmt.Sprint(*tx.InstallmentTotal))))
		}
		extras = append(extras, map[string]any{"id": tx.ID, "installmentTotalAmount": total})
	}
	diff(t, "txExtras", extras, fv["txExtras"])

	// Önizlemeler.
	var garanti, maas store.Account
	for _, a := range b.State.Accounts {
		switch a.ID {
		case "0A000000-0000-0000-0000-000000000005":
			garanti = a
		case "0A000000-0000-0000-0000-000000000001":
			maas = a
		}
	}
	pp := PreviewPayment(garanti, "8742.30", &maas)
	diff(t, "paymentPreview", map[string]any{"debtRemaining": string(pp.DebtRemaining), "closesDebt": pp.ClosesDebt,
		"sourceRemaining": optS(pp.SourceRemaining), "insufficientFunds": pp.InsufficientFunds},
		golden.Previews["payment"].([]any)[0].(map[string]any)["result"])
	tp := PreviewTransaction(TransactionPreviewInput{Kind: KindExpense, Amount: "0.00", Account: &garanti,
		Date: time.Date(2026, 9, 26, 9, 41, 0, 0, clk.Location()), Installments: 1, Currency: "TRY"}, clk, nil)
	var sm any
	if tp.StatementMonth != "" {
		sm = tp.StatementMonth
	}
	diff(t, "transactionPreview", map[string]any{"installments": tp.Installments, "installmentAmount": string(tp.InstallmentAmount),
		"approxTRY": optS(tp.ApproxTRY), "fxRate": optS(tp.FXRate), "statementMonth": sm},
		golden.Previews["transaction"].([]any)[0].(map[string]any)["result"])
}

// diff got'u (Go değerleri) JSON'a çevirip beklenenle karşılaştırır; float'lar 1e-9 payla.
func diff(t *testing.T, name string, got, want any) {
	t.Helper()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var g any
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	var out []string
	compare(name, g, want, &out)
	sort.Strings(out)
	if len(out) > 40 {
		out = append(out[:40], fmt.Sprintf("… %d fark daha", len(out)-40))
	}
	for _, line := range out {
		t.Error(line)
	}
}

func compare(path string, got, want any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen nesne", path, got))
			return
		}
		for k, wv := range w {
			gv, ok := g[k]
			if !ok {
				*out = append(*out, fmt.Sprintf("%s.%s: yok (beklenen %v)", path, k, short(wv)))
				continue
			}
			compare(path+"."+k, gv, wv, out)
		}
		for k := range g {
			if _, ok := w[k]; !ok {
				*out = append(*out, fmt.Sprintf("%s.%s: fazla alan", path, k))
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			*out = append(*out, fmt.Sprintf("%s: %s, beklenen %s", path, short(got), short(want)))
			return
		}
		for i := range w {
			compare(fmt.Sprintf("%s[%d]", path, i), g[i], w[i], out)
		}
	case float64:
		g, ok := got.(float64)
		if !ok || math.Abs(g-w) > 1e-9 {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
		}
	case string:
		g, ok := got.(string)
		if ok && g == w {
			return
		}
		// Tarihler güne göre.
		if ok && len(w) >= 10 && strings.Contains(w, "T") && len(g) >= 10 && g[:10] == w[:10] {
			return
		}
		*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
	default:
		if fmt.Sprint(got) != fmt.Sprint(want) {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, want))
		}
	}
}

func short(v any) string {
	s := fmt.Sprint(v)
	if len(s) > 120 {
		return s[:120] + "…"
	}
	return s
}
