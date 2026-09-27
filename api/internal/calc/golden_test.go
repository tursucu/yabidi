package calc

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Swift altın değerleri: testdata/swift-golden.json, iOS Shared/Model dosyaları
// olduğu gibi derlenip testdata/swiftgolden/main.swift ile üretildi (26 Eylül
// 2026, İstanbul). Go aynı girdiden aynı sonucu vermeli.

type goldenStatus struct {
	Category       string `json:"category"`
	Limit          string `json:"limit"`
	Spent          string `json:"spent"`
	Remaining      string `json:"remaining"`
	Progress       string `json:"progress"`
	State          string `json:"state"`
	IsFixed        bool   `json:"isFixed"`
	PercentRounded int    `json:"percentRounded"`
}

type goldenPlan struct {
	Strategy           string            `json:"strategy"`
	MonthlyBudget      string            `json:"monthlyBudget"`
	Order              []string          `json:"order"`
	PayoffMonth        map[string]int    `json:"payoffMonth"`
	Months             int               `json:"months"`
	TotalInterest      string            `json:"totalInterest"`
	CumulativeInterest []string          `json:"cumulativeInterest"`
	TotalBalance       []string          `json:"totalBalance"`
	FirstMonthPayments map[string]string `json:"firstMonthPayments"`
	IsFeasible         bool              `json:"isFeasible"`
	DebtFreeDate       string            `json:"debtFreeDate"`
	PayoffDates        map[string]string `json:"payoffDates"`
}

func names(accounts []store.Account) map[string]string {
	m := map[string]string{}
	for _, a := range accounts {
		m[a.ID] = a.Name
	}
	return m
}

func checkPlan(t *testing.T, what string, p DebtPlan, want goldenPlan, byName map[string]string, clk Clock) {
	t.Helper()
	var order []string
	for _, id := range p.Order {
		order = append(order, byName[id])
	}
	payoff := map[string]int{}
	dates := map[string]string{}
	for id, m := range p.PayoffMonth {
		payoff[byName[id]] = m
		d, _ := p.PayoffDate(id, clk)
		dates[byName[id]] = d.Format(timeISO)
	}
	first := map[string]string{}
	for id, v := range p.FirstMonthPayments {
		first[byName[id]] = string(v)
	}
	strs := func(v []decimal.Decimal) []string {
		out := make([]string, len(v))
		for i, x := range v {
			out[i] = string(x)
		}
		return out
	}
	got := goldenPlan{
		Strategy: string(p.Strategy), MonthlyBudget: string(p.MonthlyBudget), Order: order, PayoffMonth: payoff,
		Months: p.Months, TotalInterest: string(p.TotalInterest), CumulativeInterest: strs(p.CumulativeInterest),
		TotalBalance: strs(p.TotalBalance), FirstMonthPayments: first, IsFeasible: p.IsFeasible,
		DebtFreeDate: p.DebtFreeDate(clk).Format(timeISO), PayoffDates: dates,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got  %+v\n want %+v", what, got, want)
	}
}

// checkStore Swift AppStore'un hesaplarını Book ile karşılaştırır.
func checkStore(t *testing.T, g map[string]json.RawMessage, b *Book) {
	t.Helper()
	clk := b.Clock
	o := b.Overview()
	eqDec(t, "netWorth", o.NetWorth.Net, field[string](t, g, "netWorth"))
	eqDec(t, "assetsTotal", o.NetWorth.Assets, field[string](t, g, "assetsTotal"))
	eqDec(t, "liabilitiesTotal", o.NetWorth.Liabilities, field[string](t, g, "liabilitiesTotal"))
	eqDec(t, "netWorthChangeThisMonth", o.NetWorthChangeThisMonth, field[string](t, g, "netWorthChangeThisMonth"))
	eqDec(t, "monthIncome", o.Flows.Income, field[string](t, g, "monthIncome"))
	eqDec(t, "monthExpense", o.Flows.Expense, field[string](t, g, "monthExpense"))
	eqDec(t, "monthNet", o.Flows.Net, field[string](t, g, "monthNet"))
	eqFloat(t, "savingsRate", o.Flows.SavingsRate, field[string](t, g, "savingsRate"))
	eqFloat(t, "expenseChangeVsLastMonth", o.ExpenseChangeVsLastMonth, field[string](t, g, "expenseChangeVsLastMonth"))
	if want := field[int](t, g, "daysLeftInMonth"); o.DaysLeftInMonth != want {
		t.Errorf("daysLeftInMonth %d, beklenen %d", o.DaysLeftInMonth, want)
	}
	statuses := field[[]goldenStatus](t, g, "budgetStatuses")
	if len(statuses) != len(o.Budgets) {
		t.Fatalf("bütçe sayısı %d, beklenen %d", len(o.Budgets), len(statuses))
	}
	for i, w := range statuses {
		s := o.Budgets[i]
		got := goldenStatus{Category: s.Category, Limit: string(s.Limit), Spent: string(s.Spent), Remaining: string(s.Remaining),
			Progress: w.Progress, State: string(s.State), IsFixed: s.IsFixed, PercentRounded: s.Percent}
		if got != w {
			t.Errorf("bütçe %d: %+v, beklenen %+v", i, got, w)
		}
		eqFloat(t, "progress "+s.Category, s.Progress, w.Progress)
	}
	eqDec(t, "budgetLimitTotal", o.BudgetTotals.Limit, field[string](t, g, "budgetLimitTotal"))
	eqDec(t, "budgetSpentTotal", o.BudgetTotals.Spent, field[string](t, g, "budgetSpentTotal"))
	eqDec(t, "budgetRemaining", o.BudgetTotals.Remaining, field[string](t, g, "budgetRemaining"))
	eqFloat(t, "budgetProgress", o.BudgetTotals.Progress, field[string](t, g, "budgetProgress"))
	cat := func(s *BudgetStatus) *string {
		if s == nil {
			return nil
		}
		return &s.Category
	}
	if got, want := cat(o.Alert.Over), field[*string](t, g, "topAlertOver"); !reflect.DeepEqual(got, want) {
		t.Errorf("topAlertOver %v, beklenen %v", got, want)
	}
	if got, want := cat(o.Alert.Warning), field[*string](t, g, "topAlertWarning"); !reflect.DeepEqual(got, want) {
		t.Errorf("topAlertWarning %v, beklenen %v", got, want)
	}
	type upcoming struct {
		Title       string `json:"title"`
		Institution string `json:"institution"`
		Amount      string `json:"amount"`
		Date        string `json:"date"`
		DaysLeft    int    `json:"daysLeft"`
		IsSoon      bool   `json:"isSoon"`
	}
	var up []upcoming
	for _, u := range o.Upcoming {
		up = append(up, upcoming{u.Title, u.Institution, string(u.Amount), u.Date.In(clk.Location()).Format(timeISO), u.DaysLeft, u.IsSoon})
	}
	if want := field[[]upcoming](t, g, "upcomingPayments"); !reflect.DeepEqual(up, want) {
		t.Errorf("yaklaşan %+v, beklenen %+v", up, want)
	}
	type goal struct {
		Name          string  `json:"name"`
		Progress      string  `json:"progress"`
		IsCompleted   bool    `json:"isCompleted"`
		MonthlyNeeded *string `json:"monthlyNeeded"`
	}
	wantGoals := field[[]goal](t, g, "goals")
	// Swift mağazası hedefleri yeniden eskiye tutar (gerçek mod apply ters çevirir); ada göre eşle.
	for _, w := range wantGoals {
		found := false
		for i, st := range b.State.Goals {
			if st.Name != w.Name {
				continue
			}
			found = true
			s := o.Goals[i]
			eqFloat(t, "goal progress "+w.Name, s.Progress, w.Progress)
			var mn *string
			if s.MonthlyNeeded != nil {
				v := string(*s.MonthlyNeeded)
				mn = &v
			}
			if s.IsCompleted != w.IsCompleted || !reflect.DeepEqual(mn, w.MonthlyNeeded) {
				t.Errorf("hedef %s: %+v, beklenen %+v", w.Name, s, w)
			}
		}
		if !found {
			t.Errorf("hedef %s yok", w.Name)
		}
	}
	if o.GoalTotals.ActiveCount != field[int](t, g, "activeGoals") {
		t.Errorf("aktif hedef %d", o.GoalTotals.ActiveCount)
	}
	eqDec(t, "totalSaved", o.GoalTotals.TotalSaved, field[string](t, g, "totalSaved"))
	eqDec(t, "savedThisMonth", o.GoalTotals.SavedThisMonth, field[string](t, g, "savedThisMonth"))
	eqDec(t, "debtOriginalTotal", o.DebtOriginalTotal, field[string](t, g, "debtOriginalTotal"))
	eqFloat(t, "debtPaidRatio", o.DebtPaidRatio, field[string](t, g, "debtPaidRatio"))
	type input struct {
		Name               string `json:"name"`
		Balance            string `json:"balance"`
		MonthlyRatePercent string `json:"monthlyRatePercent"`
		MinimumPayment     string `json:"minimumPayment"`
	}
	var inputs []input
	for _, d := range b.DebtInputs() {
		inputs = append(inputs, input{d.Name, string(d.Balance), string(d.MonthlyRatePercent), string(d.MinimumPayment)})
	}
	if want := field[[]input](t, g, "debtPlanInputs"); !reflect.DeepEqual(inputs, want) {
		t.Errorf("borç girdileri %+v, beklenen %+v", inputs, want)
	}
	byName := names(b.State.Accounts)
	av, sn := Avalanche, Snowball
	checkPlan(t, "çığ", b.DebtPlan(&av, nil), field[goldenPlan](t, g, "debtPlanAvalanche"), byName, clk)
	checkPlan(t, "kartopu", b.DebtPlan(&sn, nil), field[goldenPlan](t, g, "debtPlanSnowball"), byName, clk)
	plus := Add(b.State.Profile.DebtMonthlyBudget, "1000")
	checkPlan(t, "çığ +1000", b.DebtPlan(&av, &plus), field[goldenPlan](t, g, "debtPlanAvalanchePlus1000"), byName, clk)
	three := decimal.Decimal("3000")
	checkPlan(t, "kartopu 3000", b.DebtPlan(&sn, &three), field[goldenPlan](t, g, "debtPlanSnowball3000"), byName, clk)
	eqDec(t, "recurringMonthlyTotal", o.RecurringMonthlyTotal, field[string](t, g, "recurringMonthlyTotal"))

	byCat := map[string]string{}
	for _, c := range o.LastMonthByCategory {
		byCat[c.Category] = string(c.Amount)
	}
	if want := field[map[string]string](t, g, "lastMonthByCategory"); !reflect.DeepEqual(byCat, want) {
		t.Errorf("geçen ay kategoriler %v, beklenen %v", byCat, want)
	}
	var cumulative []string
	for _, v := range o.LastMonthCumulative {
		cumulative = append(cumulative, string(v))
	}
	if want := field[[]string](t, g, "lastMonthCumulative"); !reflect.DeepEqual(cumulative, want) {
		t.Errorf("geçen ay birikimli %v, beklenen %v", cumulative, want)
	}
	type month struct {
		Month    string `json:"month"`
		Income   string `json:"income"`
		Expense  string `json:"expense"`
		NetWorth string `json:"netWorth"`
	}
	wantHistory := field[[]month](t, g, "history")
	if len(wantHistory) != len(o.History) {
		t.Fatalf("geçmiş %d ay, beklenen %d", len(o.History), len(wantHistory))
	}
	for i, w := range wantHistory {
		h := o.History[i]
		if !clk.StartOfMonth(isoTime(t, w.Month)).Equal(h.Month) || string(h.Income) != w.Income ||
			string(h.Expense) != w.Expense || string(h.NetWorth) != w.NetWorth {
			t.Errorf("geçmiş %d: %+v, beklenen %+v", i, h, w)
		}
	}
	var today []string
	for _, tx := range o.TodayTransactions {
		today = append(today, tx.Title)
	}
	if want := field[[]string](t, g, "todaysTransactions"); !reflect.DeepEqual(today, want) {
		t.Errorf("bugün %v, beklenen %v", today, want)
	}
	eqDec(t, "todaysTotal", o.TodayTotal, field[string](t, g, "todaysTotal"))
	if o.UnreadNotifications != field[int](t, g, "unreadNotificationCount") {
		t.Errorf("okunmamış %d", o.UnreadNotifications)
	}
	eqDec(t, "marketSpent", o.MarketInsight.Current, field[string](t, g, "marketSpent"))
	if len(o.MissingRates) > 0 {
		t.Errorf("eksik kur %v", o.MissingRates)
	}
}

// TestGoldenDemo örnek veri (spec/mock-data.json) + MockData'nın sabit
// serileri: uygulamanın bugün gösterdiği bütün rakamlar.
func TestGoldenDemo(t *testing.T) {
	g := loadGolden(t)
	j, st := loadMock(t)
	clk := refClock()
	b := NewBook(st, clk, nil)
	b.Fixed = DemoFixed(clk)
	if want := j.mockHistory(t, clk); !reflect.DeepEqual(b.Fixed.History, want) {
		t.Fatalf("DemoFixed geçmişi mock-data.json'dan farklı:\n%+v\n%+v", b.Fixed.History, want)
	}
	checkStore(t, g.Demo, b)

	// Uygulamanın bugün gösterdiği başlıca rakamlar (tasarımla birebir).
	o := b.Overview()
	for _, c := range []struct{ what, got, want string }{
		{"net değer", string(o.NetWorth.Net), "23397.70"},
		{"varlık", string(o.NetWorth.Assets), "76320.00"},
		{"borç", string(o.NetWorth.Liabilities), "52922.30"},
		{"gelir", string(o.Flows.Income), "42500.00"},
		{"gider", string(o.Flows.Expense), "31860.40"},
		{"bütçe harcanan", string(o.BudgetTotals.Spent), "31860.40"},
		{"bütçe limit", string(o.BudgetTotals.Limit), "37500.00"},
		{"eğlence aşım", string(o.Alert.Over.Spent) + "/" + string(o.Alert.Over.Limit), "1720.00/1500.00"},
		{"yeme-içme uyarı", fmt.Sprint(o.Alert.Warning.Category, " ", o.Alert.Warning.Percent), "food 82"},
		{"bütçe yüzdesi", fmt.Sprint(o.BudgetTotals.Percent), "85"},
		{"bu ay net değer değişimi", string(o.NetWorthChangeThisMonth), "1237.70"},
		{"market içgörüsü", fmt.Sprintf("%s %s %.4f %d", o.MarketInsight.Current, o.MarketInsight.Previous, o.MarketInsight.Change, o.MarketInsight.Trend), "4210.00 4784.00 -0.1200 -1"},
	} {
		if c.got != c.want {
			t.Errorf("%s: %s, beklenen %s", c.what, c.got, c.want)
		}
	}
}

// TestGoldenLive gerçek mod: aynı veri + önceki aylara kaydırılmış hareketler,
// ay sonu kaydı ve gelecek tarihli gelir (geçmiş hareketlerden hesaplanır).
func TestGoldenLive(t *testing.T) {
	g := loadGolden(t)
	var j jsonState
	if err := json.Unmarshal(g.LiveInput, &j); err != nil {
		t.Fatal(err)
	}
	st := j.toState(t)
	clk := refClock()
	checkStore(t, g.Live, NewBook(st, clk, nil))

	// Eşitlemenin yan etkisi: bu ayın net değeri ay sonu kayıtlarına yazılır.
	nw := NetWorthOf(st.Accounts, nil)
	snaps, changed := RecordNetWorthSnapshot(st.Profile.NetWorthSnapshots, clk, nw.Net)
	var got []map[string]string
	for _, s := range snaps {
		got = append(got, map[string]string{"month": s.Month, "value": string(Canonical(s.Value))})
	}
	if !changed || !reflect.DeepEqual(got, g.LiveSnapshotsAfterSync) {
		t.Errorf("kayıtlar %v (changed %v), beklenen %v", got, changed, g.LiveSnapshotsAfterSync)
	}
	if again, changed := RecordNetWorthSnapshot(snaps, clk, nw.Net); changed || !reflect.DeepEqual(again, snaps) {
		t.Errorf("değişmeyen değer yeniden yazıldı")
	}
}

// TestGoldenMutations bakiye etkisi: ekle, düzenle, sil, geri yükle, gelir,
// transfer, böl, borç ödemesi (AppStore işlemleri sırayla).
func TestGoldenMutations(t *testing.T) {
	g := loadGolden(t)
	_, st := loadMock(t)
	clk := refClock()
	id := func(name string) *string {
		for _, a := range st.Accounts {
			if a.Name == name {
				v := a.ID
				return &v
			}
		}
		t.Fatalf("hesap %s yok", name)
		return nil
	}
	accounts := st.Accounts
	txs := st.Transactions
	seq := 0
	newID := func() string { seq++; return fmt.Sprintf("NEW-%d", seq) }
	apply := func(changed []store.Account, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range changed {
			for i := range accounts {
				if accounts[i].ID == c.ID {
					accounts[i] = c
				}
			}
		}
	}
	type step struct {
		Op           string            `json:"op"`
		Balances     map[string]string `json:"balances"`
		Closed       *bool             `json:"closed"`
		Transactions []struct {
			Category       string  `json:"category"`
			Amount         string  `json:"amount"`
			Source         string  `json:"source"`
			Note           *string `json:"note"`
			ReceiptMatched bool    `json:"receiptMatched"`
		} `json:"transactions"`
	}
	var steps []step
	for _, raw := range g.Mutations {
		var s step
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		steps = append(steps, s)
	}
	check := func(i int, closed *bool) {
		t.Helper()
		got := map[string]string{}
		for _, a := range accounts {
			got[a.Name] = string(Canonical(a.Balance))
		}
		if !reflect.DeepEqual(got, steps[i].Balances) {
			t.Errorf("%s:\n got  %v\n want %v", steps[i].Op, got, steps[i].Balances)
		}
		if closed != nil && (steps[i].Closed == nil || *steps[i].Closed != *closed) {
			t.Errorf("%s: kapandı %v, beklenen %v", steps[i].Op, *closed, steps[i].Closed)
		}
	}
	at := func(h, m int) time.Time { return clk.Date(2026, 9, 26, h, m) }

	tx := store.Transaction{ID: newID(), Title: "Test gider", Amount: "100.10", Kind: KindExpense, Category: CategoryFood,
		AccountID: id("Garanti Bonus"), Date: at(15, 0), Source: "manual", Currency: "TRY"}
	apply(AddTransaction(accounts, tx, nil))
	check(0, nil)
	edited := tx
	edited.Amount, edited.AccountID = "250.00", id("Maaş hesabı")
	apply(UpdateTransaction(accounts, tx, edited, nil))
	check(1, nil)
	apply(DeleteTransaction(accounts, edited, nil))
	check(2, nil)
	apply(RestoreTransaction(accounts, edited, nil))
	check(3, nil)
	income := store.Transaction{ID: newID(), Title: "İade", Amount: "75.25", Kind: KindIncome, Category: CategoryIncome,
		AccountID: id("Yapı Kredi World"), Date: at(16, 0), Currency: "TRY"}
	apply(AddTransaction(accounts, income, nil))
	check(4, nil)
	transfer := store.Transaction{ID: newID(), Title: "Kredi ödemesi", Amount: "2130.00", Kind: KindTransfer, Category: CategoryOther,
		AccountID: id("Birikim hesabı"), ToAccountID: id("İhtiyaç kredisi"), Date: at(17, 0), Currency: "TRY"}
	apply(AddTransaction(accounts, transfer, nil))
	check(5, nil)
	t2 := store.Transaction{ID: newID(), Title: "Karttan nakit", Amount: "300.00", Kind: KindTransfer, Category: CategoryOther,
		AccountID: id("Garanti Bonus"), ToAccountID: id("Cüzdan"), Date: at(18, 0), Currency: "TRY"}
	apply(AddTransaction(accounts, t2, nil))
	check(6, nil)

	var original store.Transaction
	for _, x := range txs {
		if x.ID == "0B000000-0000-0000-0000-000000000001" {
			original = x
		}
	}
	parts := []SplitPart{{CategoryMarket, "400.00"}, {CategoryHome, "142.50"}, {CategoryFood, "100.00"}}
	if err := ValidateSplit(original, parts); err != nil {
		t.Fatal(err)
	}
	split, err := SplitTransaction(accounts, original, parts, newID, nil)
	apply(split.Accounts, err)
	check(7, nil)
	gotParts := append([]store.Transaction{split.Updated}, split.Added...)
	if len(gotParts) != len(steps[7].Transactions) {
		t.Fatalf("parça %d", len(gotParts))
	}
	for i, w := range steps[7].Transactions {
		p := gotParts[i]
		if p.Category != w.Category || string(p.Amount) != w.Amount || p.Source != w.Source ||
			!reflect.DeepEqual(p.Note, w.Note) || p.ReceiptMatched != w.ReceiptMatched || p.Title != "Mahalle Market" ||
			!p.Date.Equal(original.Date) || !reflect.DeepEqual(p.AccountID, original.AccountID) {
			t.Errorf("parça %d: %+v, beklenen %+v", i, p, w)
		}
	}

	var ablam, akbank store.Account
	for _, a := range accounts {
		switch a.Name {
		case "Ablam":
			ablam = a
		case "İhtiyaç kredisi":
			akbank = a
		}
	}
	pay := DebtPaymentTransaction(ablam, "2800.00", id("Maaş hesabı"), at(19, 0), newID(), "")
	// Başlık saklanmaz (gösterilen başlık kullanıcının dilinde, ledger.TransactionTitle).
	if pay.Title != "" || pay.Kind != KindTransfer || pay.Category != CategoryOther || pay.Currency != "TRY" {
		t.Errorf("ödeme hareketi %+v", pay)
	}
	apply(AddTransaction(accounts, pay, nil))
	closed := false
	for _, a := range accounts {
		if a.Name == "Ablam" {
			closed = IsPaidOff(a.Balance)
		}
	}
	check(8, &closed)
	apply(AddTransaction(accounts, DebtPaymentTransaction(akbank, "1000.00", id("Maaş hesabı"), at(19, 30), newID(), "TRY"), nil))
	closed = true
	for _, a := range accounts {
		if a.Name == "İhtiyaç kredisi" {
			closed = IsPaidOff(a.Balance)
		}
	}
	check(9, &closed)

	// Hedefe para ekleme.
	var goal store.Goal
	for _, x := range st.Goals {
		if x.Name == "Yaz tatili" {
			goal = x
		}
	}
	for _, w := range g.GoalOps {
		var done bool
		goal, done = AddMoneyToGoal(goal, decimal.Decimal(w["amount"].(string)), refNow)
		if done != w["completed"].(bool) || string(goal.Saved) != w["saved"] || string(goal.SavedThisMonth) != w["savedThisMonth"] ||
			(goal.CompletedAt != nil) != w["hasCompletedAt"].(bool) {
			t.Errorf("hedefe %v: %+v done %v, beklenen %v", w["amount"], goal, done, w)
		}
	}
}

func TestGoldenBudgetDistribution(t *testing.T) {
	g := loadGolden(t)
	for _, c := range g.DefaultBudgets {
		var total string
		if err := json.Unmarshal(c.Total, &total); err != nil {
			t.Fatal(err)
		}
		got := DefaultBudgets(decimal.Decimal(total), StepsFor("TRY", nil))
		if len(got) != len(c.Result) {
			t.Errorf("varsayılan %s: %+v, beklenen %+v", total, got, c.Result)
			continue
		}
		for i, w := range c.Result {
			if got[i].Category != w.Category || string(got[i].Limit) != w.Limit {
				t.Errorf("varsayılan %s[%d]: %+v, beklenen %+v", total, i, got[i], w)
			}
		}
	}
	_, st := loadMock(t)
	for _, c := range g.RescaleBudgets {
		var total int
		if err := json.Unmarshal(c.Total, &total); err != nil {
			t.Fatal(err)
		}
		budgets := st.Budgets
		if c.Input != "" {
			budgets = []store.Budget{{ID: "a", Category: CategoryFood, Limit: "300"}, {ID: "b", Category: CategoryMarket, Limit: "300"},
				{ID: "c", Category: CategoryBills, Limit: "100"}}
		}
		// setBudget: kategori başına yeni limit; dokunulmayan bütçe aynen kalır.
		after := map[string]string{}
		for _, b := range budgets {
			after[b.Category] = string(Canonical(b.Limit))
		}
		for _, l := range RescaleBudgets(budgets, decimal.Decimal(fmt.Sprint(total)), StepsFor("TRY", nil)) {
			after[l.Category] = string(l.Limit)
		}
		want := map[string]string{}
		for _, w := range c.Result {
			want[w.Category] = w.Limit
		}
		if !reflect.DeepEqual(after, want) {
			t.Errorf("ölçek %d (%s):\n got  %v\n want %v", total, c.Input, after, want)
		}
	}
}

func TestGoldenSmallRules(t *testing.T) {
	g := loadGolden(t)
	for _, c := range g.MinimumPayment {
		if got := MinimumPayment(decimal.Decimal(c["balance"]), decimal.Decimal(c["percent"])); string(got) != c["expected"] {
			t.Errorf("asgari %v: %s", c, got)
		}
	}
	today := refClock().Today()
	items := []store.RecurringPayment{
		{Title: "Haftalık", Amount: "125.35", Category: CategoryMarket, Frequency: FrequencyWeekly, NextDate: today},
		{Title: "Yıllık", Amount: "1000.00", Category: CategoryBills, Frequency: FrequencyYearly, NextDate: today},
		{Title: "Yıllık 2", Amount: "99.99", Category: CategoryBills, Frequency: FrequencyYearly, NextDate: today},
		{Title: "Yıllık 3", Amount: "1.50", Category: CategoryBills, Frequency: FrequencyYearly, NextDate: today},
		{Title: "Aylık", Amount: "59.99", Category: CategoryEntertainment, Frequency: FrequencyMonthly, NextDate: today},
		{Title: "Duraklatılmış", Amount: "500", Category: CategoryHealth, Frequency: FrequencyMonthly, NextDate: today, IsPaused: true},
		{Title: "Gelir", Amount: "40000", Category: CategoryIncome, Frequency: FrequencyMonthly, NextDate: today, IsIncome: true},
	}
	eqDec(t, "tekrarlayan toplam", RecurringMonthlyTotal(items), g.RecurringTotal)

	clk := refClock()
	for _, c := range g.GoalCases {
		d := isoTime(t, c.Deadline)
		goal := store.Goal{Target: decimal.Decimal(c.Target), Saved: decimal.Decimal(c.Saved), Deadline: &d}
		s := GoalStatusOf(goal, clk)
		var mn *string
		if s.MonthlyNeeded != nil {
			v := string(*s.MonthlyNeeded)
			mn = &v
		}
		if !reflect.DeepEqual(mn, c.MonthlyNeeded) || s.IsCompleted != c.IsCompleted {
			t.Errorf("hedef %+v: aylık %v tamam %v", c, strOrNil(mn), s.IsCompleted)
		}
		eqFloat(t, "goal progress", s.Progress, c.Progress)
	}
}

func strOrNil(s *string) string {
	if s == nil {
		return "nil"
	}
	return *s
}

// TestGoldenCalendar Foundation Calendar ile ay farkı, gün farkı ve ay ekleme.
func TestGoldenCalendar(t *testing.T) {
	g := loadGolden(t)
	clk := refClock()
	for _, c := range g.Calendar {
		from, to := isoTime(t, c.From), isoTime(t, c.To)
		if got := clk.MonthsBetween(from, to); got != c.Months {
			t.Errorf("ay farkı %s → %s: %d, beklenen %d", c.From, c.To, got, c.Months)
		}
		if got := clk.DaysBetween(from, to); got != c.Days {
			t.Errorf("gün farkı %s → %s: %d, beklenen %d", c.From, c.To, got, c.Days)
		}
	}
	for _, c := range g.AddMonths {
		if got := clk.AddMonths(c.N, isoTime(t, c.From)).Format(timeISO); got != c.Expected {
			t.Errorf("addMonths(%d, %s) = %s, beklenen %s", c.N, c.From, got, c.Expected)
		}
	}
	if len(g.Calendar) < 1000 || len(g.AddMonths) < 400 {
		t.Fatalf("altın değer az: %d %d", len(g.Calendar), len(g.AddMonths))
	}
}

func TestGoldenNiceStep(t *testing.T) {
	g := loadGolden(t)
	for _, c := range g.Axis {
		var v, want float64
		if err := json.Unmarshal([]byte(c["value"]), &v); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(c["niceStep"]), &want); err != nil {
			t.Fatal(err)
		}
		if got := NiceStep(v); got != want && !(math.IsNaN(got) && math.IsNaN(want)) {
			t.Errorf("niceStep(%v) = %v, beklenen %v", v, got, want)
		}
	}
}

func TestDemoFixedCumulativeMatchesSwift(t *testing.T) {
	g := loadGolden(t)
	var got []string
	for _, v := range DemoFixed(refClock()).LastMonthCumulative {
		got = append(got, string(v))
	}
	if strings.Join(got, ",") != strings.Join(g.MockLastMonthCumulative, ",") {
		t.Errorf("örnek birikimli seri %v, beklenen %v", got, g.MockLastMonthCumulative)
	}
}
