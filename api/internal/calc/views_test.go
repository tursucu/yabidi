package calc

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Ekran hesapları: Swift'teki satır içi hesapların kopyasıyla üretilmiş altın
// değerler (testdata/swiftgolden/views.swift).

type goldenViews struct {
	DemoReports   map[string]goldenReport `json:"demoReports"`
	LiveReports   map[string]goldenReport `json:"liveReports"`
	DemoDebts     []map[string]any        `json:"demoDebts"`
	LiveDebts     []map[string]any        `json:"liveDebts"`
	DemoAccounts  []map[string]any        `json:"demoAccounts"`
	DemoRecurring []map[string]any        `json:"demoRecurring"`
	DemoNextGoal  string                  `json:"demoNextGoal"`
	Division      []map[string]string     `json:"division"`
	LiveInput     json.RawMessage         `json:"liveInput"`
}

type goldenReport struct {
	Income        string  `json:"income"`
	Expense       string  `json:"expense"`
	Net           string  `json:"net"`
	SavingsRate   *string `json:"savingsRate"`
	CategoryTotal string  `json:"categoryTotal"`
	XMax          int     `json:"xMax"`
	Bars          []struct {
		Key       string `json:"key"`
		Income    string `json:"income"`
		Expense   string `json:"expense"`
		IsCurrent bool   `json:"isCurrent"`
	} `json:"bars"`
	Categories []struct {
		Category string `json:"category"`
		Amount   string `json:"amount"`
		Share    string `json:"share"`
	} `json:"categories"`
	Series []struct {
		ID     string `json:"id"`
		Points []struct {
			X     int    `json:"x"`
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"points"`
	} `json:"series"`
	Merchants []struct {
		Title               string `json:"title"`
		Category            string `json:"category"`
		Count               int    `json:"count"`
		Total               string `json:"total"`
		LatestTransactionID string `json:"latestTransactionID"`
	} `json:"merchants"`
}

func loadViews(t *testing.T) goldenViews {
	var g goldenViews
	readJSON(t, "testdata/swift-golden.json", &g)
	return g
}

func demoBook(t *testing.T) *Book {
	_, st := loadMock(t)
	clk := refClock()
	b := NewBook(st, clk, nil)
	b.Fixed = DemoFixed(clk)
	return b
}

func liveBook(t *testing.T, raw json.RawMessage) *Book {
	var j jsonState
	if err := json.Unmarshal(raw, &j); err != nil {
		t.Fatal(err)
	}
	return NewBook(j.toState(t), refClock(), nil)
}

func checkReport(t *testing.T, what string, r Report, w goldenReport, checkIDs bool) {
	t.Helper()
	if string(r.Income) != w.Income || string(r.Expense) != w.Expense || string(r.Net) != w.Net ||
		string(r.CategoryTotal) != w.CategoryTotal || r.XMax != w.XMax {
		t.Errorf("%s toplamlar: %s %s %s %s x%d; beklenen %+v", what, r.Income, r.Expense, r.Net, r.CategoryTotal, r.XMax, w)
	}
	if (r.SavingsRate == nil) != (w.SavingsRate == nil) {
		t.Errorf("%s birikim oranı %v, beklenen %v", what, r.SavingsRate, w.SavingsRate)
	} else if r.SavingsRate != nil {
		eqFloat(t, what+" birikim oranı", *r.SavingsRate, *w.SavingsRate)
	}
	if len(r.Bars) != len(w.Bars) {
		t.Fatalf("%s çubuk %d, beklenen %d", what, len(r.Bars), len(w.Bars))
	}
	for i, b := range w.Bars {
		g := r.Bars[i]
		if g.Key != b.Key || string(g.Income) != b.Income || string(g.Expense) != b.Expense || g.IsCurrent != b.IsCurrent {
			t.Errorf("%s çubuk %d: %+v, beklenen %+v", what, i, g, b)
		}
	}
	if len(r.Categories) != len(w.Categories) {
		t.Fatalf("%s dilim %+v, beklenen %+v", what, r.Categories, w.Categories)
	}
	for i, c := range w.Categories {
		g := r.Categories[i]
		if g.Category != c.Category || string(g.Amount) != c.Amount {
			t.Errorf("%s dilim %d: %+v, beklenen %+v", what, i, g, c)
		}
		eqFloat(t, what+" pay "+c.Category, g.Share, c.Share)
	}
	if len(r.Series) != len(w.Series) {
		t.Fatalf("%s çizgi %d, beklenen %d", what, len(r.Series), len(w.Series))
	}
	for i, s := range w.Series {
		g := r.Series[i]
		if g.ID != s.ID || len(g.Points) != len(s.Points) {
			t.Fatalf("%s çizgi %s: %d nokta, beklenen %s %d", what, g.ID, len(g.Points), s.ID, len(s.Points))
		}
		for k, p := range s.Points {
			q := g.Points[k]
			if q.X != p.X || q.Key != p.Key || string(q.Value) != p.Value {
				t.Errorf("%s çizgi %s nokta %d: %+v, beklenen %+v", what, s.ID, k, q, p)
			}
		}
	}
	if len(r.Merchants) != len(w.Merchants) {
		t.Fatalf("%s yerler %+v", what, r.Merchants)
	}
	for i, m := range w.Merchants {
		g := r.Merchants[i]
		if g.Title != m.Title || g.Category != m.Category || g.Count != m.Count || string(g.Total) != m.Total ||
			(checkIDs && g.LatestTransactionID != m.LatestTransactionID) {
			t.Errorf("%s yer %d: %+v, beklenen %+v", what, i, g, m)
		}
	}
}

func TestGoldenReports(t *testing.T) {
	g := loadViews(t)
	demo := demoBook(t)
	live := liveBook(t, g.LiveInput)
	for _, p := range []ReportPeriod{ReportWeek, ReportMonth, ReportYear} {
		// Örnek verinin iOS kimlikleri her açılışta rastgele üretildiği için yer kimliği yalnızca gerçek modda karşılaştırılır.
		checkReport(t, "örnek "+string(p), demo.Report(p), g.DemoReports[string(p)], false)
		if p == ReportYear {
			// Gerçek modda iOS yılı 6 aylık geçmişle sınırlar; sunucu 1 Ocak'tan (ilk hareketin ayından) alır.
			// Sentetik veri Haziran'da başladığı için ikisi aynıdır.
			if first, _ := firstTransactionMonth(live.State.Transactions, live.Clock); first.Month() != 6 {
				t.Fatalf("sentetik verinin ilk ayı %v", first)
			}
		}
		checkReport(t, "gerçek "+string(p), live.Report(p), g.LiveReports[string(p)], true)
	}
	r := demo.Report(ReportWeek)
	if r.From != "2026-09-20" || r.To != "2026-09-26" {
		t.Errorf("hafta %s–%s", r.From, r.To)
	}
	if m := demo.Report(ReportMonth); m.From != "2026-09-01" || m.To != "2026-09-26" {
		t.Errorf("ay %s–%s", m.From, m.To)
	}
	if y := demo.Report(ReportYear); y.From != "2026-01-01" || y.To != "2026-09-26" {
		t.Errorf("yıl %s–%s", y.From, y.To)
	}
}

func optDec(v *decimal.Decimal) any {
	if v == nil {
		return nil
	}
	return string(*v)
}

func optFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return strconv.FormatFloat(*v, 'g', -1, 64)
}

func checkDebts(t *testing.T, what string, b *Book, want []map[string]any) {
	t.Helper()
	plan := b.DebtPlan(nil, nil)
	byName := map[string]store.Account{}
	for _, a := range b.State.Accounts {
		byName[a.Name] = a
	}
	for _, w := range want {
		name := w["name"].(string)
		a := byName[name]
		s := DebtStatusOf(a, plan, b.State.Transactions, b.Clock)
		floatEq := func(key string, got *float64) {
			v, ok := w[key]
			if !ok {
				if got != nil {
					t.Errorf("%s %s %s: %v, beklenen yok", what, name, key, *got)
				}
				return
			}
			if got == nil {
				t.Errorf("%s %s %s: yok, beklenen %v", what, name, key, v)
				return
			}
			eqFloat(t, what+" "+name+" "+key, *got, v.(string))
		}
		floatEq("cardUtilization", s.CardUtilization)
		floatEq("paidRatio", s.PaidRatio)
		if v, ok := w["cardAvailable"]; ok && optDec(s.CardAvailable) != v {
			t.Errorf("%s %s kullanılabilir %v, beklenen %v", what, name, optDec(s.CardAvailable), v)
		}
		if string(s.MonthlyInterest) != w["monthlyInterest"] {
			t.Errorf("%s %s faiz %s, beklenen %v", what, name, s.MonthlyInterest, w["monthlyInterest"])
		}
		planned := "0.00"
		if v, ok := w["planned"].(string); ok {
			planned = v
		}
		if string(s.PlannedThisMonth) != planned {
			t.Errorf("%s %s planlı %s, beklenen %s", what, name, s.PlannedThisMonth, planned)
		}
		var payoff any
		if s.PayoffDate != nil {
			payoff = s.PayoffDate.Format(timeISO)
		}
		if !reflect.DeepEqual(payoff, w["payoffDate"]) {
			t.Errorf("%s %s kapanış %v, beklenen %v", what, name, payoff, w["payoffDate"])
		}
		if v, ok := w["installmentsLeft"]; ok {
			if s.InstallmentsLeft == nil || float64(*s.InstallmentsLeft) != v.(float64) {
				t.Errorf("%s %s kalan taksit %v, beklenen %v", what, name, s.InstallmentsLeft, v)
			}
			wantInst := w["installments"].([]any)
			if len(wantInst) != len(s.NextInstallments) {
				t.Fatalf("%s %s taksit %d, beklenen %d", what, name, len(s.NextInstallments), len(wantInst))
			}
			for i, x := range wantInst {
				m := x.(map[string]any)
				got := s.NextInstallments[i]
				if float64(got.Number) != m["number"].(float64) || got.Date.Format(dayKey) != m["date"] ||
					string(got.Amount) != m["amount"] || float64(got.DaysLeft) != m["daysLeft"].(float64) {
					t.Errorf("%s %s taksit %d: %+v, beklenen %v", what, name, i, got, m)
				}
			}
		}
		if v, ok := w["statement"]; ok {
			m := v.(map[string]any)
			st := s.Statement
			if st == nil || st.CutDate.Format(dayKey) != m["cutDate"] || st.IsCut != m["isCut"].(bool) || string(st.Amount) != m["amount"] {
				t.Errorf("%s %s ekstre %+v, beklenen %v", what, name, st, m)
			}
		} else if s.Statement != nil {
			t.Errorf("%s %s beklenmeyen ekstre %+v", what, name, s.Statement)
		}
		if v, ok := w["dueDaysLeft"]; ok {
			if s.DueDaysLeft == nil || float64(*s.DueDaysLeft) != v.(float64) {
				t.Errorf("%s %s kalan gün %v, beklenen %v", what, name, s.DueDaysLeft, v)
			}
		}
		if optDec(s.LastPaymentAmount) != w["lastPayment"] {
			t.Errorf("%s %s son ödeme %v, beklenen %v", what, name, optDec(s.LastPaymentAmount), w["lastPayment"])
		}
		if v, ok := w["closedAmount"]; ok != (s.ClosedAmount != nil) || (ok && optDec(s.ClosedAmount) != v) {
			t.Errorf("%s %s kapanan %v, beklenen %v", what, name, optDec(s.ClosedAmount), v)
		}
		var options []any
		for _, o := range PaymentOptions(a, plan) {
			options = append(options, map[string]any{"id": o.ID, "amount": string(o.Amount)})
		}
		if !reflect.DeepEqual(options, w["paymentOptions"]) {
			t.Errorf("%s %s seçenekler %v, beklenen %v", what, name, options, w["paymentOptions"])
		}
	}
}

func TestGoldenDebtDetails(t *testing.T) {
	g := loadViews(t)
	checkDebts(t, "örnek", demoBook(t), g.DemoDebts)
	checkDebts(t, "gerçek", liveBook(t, g.LiveInput), g.LiveDebts)
}

func TestGoldenAccountDetails(t *testing.T) {
	g := loadViews(t)
	b := demoBook(t)
	stats := b.AccountStats()
	for i, w := range g.DemoAccounts {
		a := b.State.Accounts[i]
		s := stats[i]
		if a.Name != w["name"] || string(s.MonthIn) != w["monthIn"] || string(s.MonthOut) != w["monthOut"] {
			t.Errorf("%s akış %s/%s, beklenen %v", a.Name, s.MonthIn, s.MonthOut, w)
		}
		if optDec(s.MonthStartValue) != w["monthStartValue"] || optDec(s.MonthChange) != w["monthChange"] {
			t.Errorf("%s ay başı %v %v, beklenen %v", a.Name, optDec(s.MonthStartValue), optDec(s.MonthChange), w)
		}
		if v, ok := w["percentAfterUpdate"]; ok {
			p := InvestmentPercentAfterUpdate(a, Add(a.Balance, "1234.56"))
			if p == nil {
				t.Fatalf("%s yüzde yok", a.Name)
			}
			eqFloat(t, a.Name+" yeni yüzde", *p, v.(string))
		}
	}
	// Varlık payları: arşivsiz varlıklarda toplam 1.
	total := 0.0
	for _, s := range stats {
		if s.AssetShare != nil {
			total += *s.AssetShare
		}
	}
	if total < 0.999999 || total > 1.000001 {
		t.Errorf("paylar toplamı %v", total)
	}
	groups := AccountGroups(b.State.Accounts, nil)
	var summary []string
	for _, gr := range groups {
		summary = append(summary, fmt.Sprintf("%s:%d:%s:%v", gr.Kind, len(gr.AccountIDs), gr.Total, gr.IsLiability))
	}
	want := []string{"bank:2:42480.00:false", "cash:1:1240.00:false", "investment:1:32600.00:false",
		"creditCard:3:50122.30:true", "person:1:2800.00:true"}
	if !reflect.DeepEqual(summary, want) {
		t.Errorf("gruplar %v, beklenen %v", summary, want)
	}
}

func TestGoldenRecurringAndGoals(t *testing.T) {
	g := loadViews(t)
	b := demoBook(t)
	statuses := b.RecurringStatuses()
	byID := map[string]store.Transaction{}
	for _, tx := range b.State.Transactions {
		byID[tx.ID] = tx
	}
	for i, w := range g.DemoRecurring {
		s := statuses[i]
		var title, amount any
		if s.PaidTransactionID != "" {
			tx := byID[s.PaidTransactionID]
			title, amount = tx.Title, string(Canonical(tx.Amount))
		}
		if b.State.Recurring[i].Title != w["title"] || title != w["paidTitle"] || amount != w["paidAmount"] ||
			float64(s.DaysLeft) != w["daysLeft"].(float64) {
			t.Errorf("tekrarlayan %v: %+v (%v %v)", w, s, title, amount)
		}
		wantState := RecurringUpcomingState
		if w["paidTitle"] != nil {
			wantState = RecurringPaidState
		}
		if s.State != wantState {
			t.Errorf("%v durum %s", w["title"], s.State)
		}
		if w["title"] == "Video aboneliği" {
			pc := s.PriceChange
			if pc == nil || pc.Previous != "199.99" || pc.New != "229.99" || pc.Difference != "30.00" || pc.YearlyDifference != "360.00" {
				t.Errorf("fiyat artışı %+v", pc)
			}
		} else if s.PriceChange != nil {
			t.Errorf("%v beklenmeyen fiyat artışı %+v", w["title"], s.PriceChange)
		}
	}
	o := GoalsOverviewOf(b.State.Goals, b.Clock)
	var next string
	for _, x := range b.State.Goals {
		if x.ID == o.NextGoalID {
			next = x.Name
		}
	}
	if next != g.DemoNextGoal || o.ActiveCount != 2 || o.CompletedCount != 1 {
		t.Errorf("sıradaki hedef %q, beklenen %q (%+v)", next, g.DemoNextGoal, o)
	}
	s := b.BudgetSuggestion()
	if s == nil || *s != (BudgetSuggestion{Category: CategoryFood, Months: 3, Average: "3240.00", Limit: "3000.00", SuggestedLimit: "3500.00"}) {
		t.Errorf("bütçe önerisi %+v", s)
	}
}

// TestGoldenDivision NSDecimalDivide ve doubleValue: rastgele tutar çiftleri.
func TestGoldenDivision(t *testing.T) {
	g := loadViews(t)
	if len(g.Division) < 300 {
		t.Fatalf("vektör az: %d", len(g.Division))
	}
	for _, c := range g.Division {
		a, b := num(decimal.Decimal(c["a"])), num(decimal.Decimal(c["b"]))
		q := swiftQuo(a, b)
		var reduced apd.Decimal
		reduced.Reduce(q)
		if got := reduced.Text('f'); got != c["q"] {
			t.Errorf("%s / %s = %s, beklenen %s", c["a"], c["b"], got, c["q"])
			continue
		}
		bits, _ := strconv.ParseUint(c["dbl"], 16, 64)
		if got := swiftDouble(q); got != math.Float64frombits(bits) {
			t.Errorf("%s / %s double %v, beklenen %v", c["a"], c["b"], got, math.Float64frombits(bits))
		}
		if got := Quo(decimal.Decimal(c["a"]), decimal.Decimal(c["b"]), 2); string(got) != c["round2"] {
			t.Errorf("%s / %s (2) = %s, beklenen %s", c["a"], c["b"], got, c["round2"])
		}
		if got := Quo(decimal.Decimal(c["a"]), decimal.Decimal(c["b"]), 0); string(got) != c["round0"] {
			t.Errorf("%s / %s (0) = %s, beklenen %s", c["a"], c["b"], got, c["round0"])
		}
	}
}
