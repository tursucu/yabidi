package calc

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// spec/ fikstürleri: iOS, Android ve API aynı dosyaları geçer.

func TestSpecDebtPlan(t *testing.T) {
	var fx struct {
		ReferenceDay string `json:"referenceDay"`
		Cases        []struct {
			Name          string `json:"name"`
			Strategy      string `json:"strategy"`
			MonthlyBudget string `json:"monthlyBudget"`
			Debts         []struct {
				Key                string `json:"key"`
				Name               string `json:"name"`
				Balance            string `json:"balance"`
				MonthlyRatePercent string `json:"monthlyRatePercent"`
				MinimumPayment     string `json:"minimumPayment"`
			} `json:"debts"`
			Expected struct {
				IsFeasible         bool              `json:"isFeasible"`
				Months             int               `json:"months"`
				DebtFreeMonth      *string           `json:"debtFreeMonth"`
				TotalInterest      string            `json:"totalInterest"`
				Order              []string          `json:"order"`
				PayoffMonth        map[string]int    `json:"payoffMonth"`
				FirstMonthPayments map[string]string `json:"firstMonthPayments"`
			} `json:"expected"`
		} `json:"cases"`
	}
	readJSON(t, specPath("debt-plan.json"), &fx)
	clk := refClock()
	if got := clk.Today().Format("2006-01-02"); got != fx.ReferenceDay {
		t.Fatalf("referans gün %s, fikstür %s", got, fx.ReferenceDay)
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			var inputs []DebtInput
			for _, d := range c.Debts {
				inputs = append(inputs, DebtInput{ID: d.Key, Name: d.Name, Balance: decimal.Decimal(d.Balance),
					MonthlyRatePercent: decimal.Decimal(d.MonthlyRatePercent), MinimumPayment: decimal.Decimal(d.MinimumPayment)})
			}
			p := SimulateDebtPlan(inputs, decimal.Decimal(c.MonthlyBudget), PayoffStrategy(c.Strategy))
			e := c.Expected
			if p.IsFeasible != e.IsFeasible || p.Months != e.Months || string(p.TotalInterest) != e.TotalInterest {
				t.Errorf("feasible %v months %d interest %s; beklenen %v %d %s", p.IsFeasible, p.Months, p.TotalInterest,
					e.IsFeasible, e.Months, e.TotalInterest)
			}
			if !(len(p.Order) == 0 && len(e.Order) == 0) && !reflect.DeepEqual(p.Order, e.Order) {
				t.Errorf("sıra %v, beklenen %v", p.Order, e.Order)
			}
			if !reflect.DeepEqual(p.PayoffMonth, e.PayoffMonth) {
				t.Errorf("kapanış ayı %v, beklenen %v", p.PayoffMonth, e.PayoffMonth)
			}
			first := map[string]string{}
			for k, v := range p.FirstMonthPayments {
				first[k] = string(v)
			}
			if !reflect.DeepEqual(first, e.FirstMonthPayments) {
				t.Errorf("ilk ay %v, beklenen %v", first, e.FirstMonthPayments)
			}
			if e.DebtFreeMonth != nil {
				if got := clk.MonthKey(p.DebtFreeDate(clk)); got != *e.DebtFreeMonth {
					t.Errorf("borçsuz ay %s, beklenen %s", got, *e.DebtFreeMonth)
				}
			}
		})
	}
}

func TestSpecBudgetThresholds(t *testing.T) {
	var fx struct {
		WarningPercent int `json:"warningPercent"`
		Cases          []struct {
			Name     string `json:"name"`
			Spent    string `json:"spent"`
			Limit    string `json:"limit"`
			IsFixed  bool   `json:"isFixed"`
			Expected string `json:"expected"`
		} `json:"cases"`
		Progress []struct {
			Progress float64 `json:"progress"`
			Expected string  `json:"expected"`
		} `json:"progress"`
		Mock struct {
			Rows []struct {
				Category string `json:"category"`
				Spent    string `json:"spent"`
				Limit    string `json:"limit"`
				IsFixed  bool   `json:"isFixed"`
				Expected string `json:"expected"`
			} `json:"rows"`
		} `json:"mock"`
	}
	readJSON(t, specPath("budget-thresholds.json"), &fx)
	if fx.WarningPercent != WarningPercent {
		t.Fatalf("eşik %d, fikstür %d", WarningPercent, fx.WarningPercent)
	}
	for _, c := range fx.Cases {
		if got := ClassifyBudget(decimal.Decimal(c.Spent), decimal.Decimal(c.Limit), c.IsFixed); string(got) != c.Expected {
			t.Errorf("%s: %s, beklenen %s", c.Name, got, c.Expected)
		}
	}
	for _, c := range fx.Progress {
		if got := ClassifyProgress(c.Progress); string(got) != c.Expected {
			t.Errorf("progress %v: %s, beklenen %s", c.Progress, got, c.Expected)
		}
	}
	_, st := loadMock(t)
	clk := refClock()
	statuses, missing := BudgetStatuses(st.Budgets, st.Transactions, clk.CurrentMonth(), clk, nil)
	if len(missing) > 0 {
		t.Fatalf("eksik kur: %v", missing)
	}
	if len(statuses) != len(fx.Mock.Rows) {
		t.Fatalf("%d satır, beklenen %d", len(statuses), len(fx.Mock.Rows))
	}
	for i, r := range fx.Mock.Rows {
		s := statuses[i]
		if s.Category != r.Category || string(s.Spent) != r.Spent || string(s.Limit) != r.Limit || s.IsFixed != r.IsFixed || string(s.State) != r.Expected {
			t.Errorf("%s: %+v, beklenen %+v", r.Category, s, r)
		}
	}
}

func TestSpecDueBadges(t *testing.T) {
	var fx struct {
		Windows struct{ Debt, Soon int } `json:"windows"`
		Cases   []struct {
			DaysLeft int    `json:"daysLeft"`
			Window   int    `json:"window"`
			Tone     string `json:"tone"`
			Text     string `json:"text"`
			Symbol   string `json:"symbol"`
		} `json:"cases"`
		Mock struct {
			Today string `json:"today"`
			Rows  []struct {
				Name     string `json:"name"`
				Kind     string `json:"kind"`
				Date     string `json:"date"`
				Window   string `json:"window"`
				DaysLeft int    `json:"daysLeft"`
				Tone     string `json:"tone"`
			} `json:"rows"`
		} `json:"mock"`
	}
	readJSON(t, specPath("due-badges.json"), &fx)
	if fx.Windows.Debt != DebtWindow || fx.Windows.Soon != SoonWindow {
		t.Fatalf("pencereler %d/%d, fikstür %+v", DebtWindow, SoonWindow, fx.Windows)
	}
	for _, c := range fx.Cases {
		if got := DueToneFor(c.DaysLeft, c.Window); string(got) != c.Tone {
			t.Errorf("%d/%d ton %s, beklenen %s", c.DaysLeft, c.Window, got, c.Tone)
		}
		if got := DueText(c.DaysLeft); got != c.Text {
			t.Errorf("%d metin %q, beklenen %q", c.DaysLeft, got, c.Text)
		}
		if got := DueSymbol(c.DaysLeft); got != c.Symbol {
			t.Errorf("%d sembol %q, beklenen %q", c.DaysLeft, got, c.Symbol)
		}
	}
	clk := refClock()
	if !clk.Today().Equal(isoTime(t, fx.Mock.Today)) {
		t.Fatalf("bugün %v, fikstür %s", clk.Today(), fx.Mock.Today)
	}
	_, st := loadMock(t)
	for _, r := range fx.Mock.Rows {
		var date *string
		for _, a := range st.Accounts {
			if r.Kind == "account" && a.Name == r.Name && a.NextPaymentDate != nil {
				s := a.NextPaymentDate.Format(timeISO)
				date = &s
			}
		}
		for _, p := range st.Recurring {
			if r.Kind == "recurring" && p.Title == r.Name {
				s := p.NextDate.Format(timeISO)
				date = &s
			}
		}
		if date == nil {
			t.Fatalf("%s örnek veride yok", r.Name)
		}
		d := isoTime(t, *date)
		if !d.Equal(isoTime(t, r.Date)) {
			t.Errorf("%s tarih %s, beklenen %s", r.Name, *date, r.Date)
		}
		days := DueDaysLeft(d, clk)
		window := SoonWindow
		if r.Window == "debt" {
			window = DebtWindow
		}
		if days != r.DaysLeft || string(DueToneFor(days, window)) != r.Tone {
			t.Errorf("%s: %d gün %s, beklenen %d %s", r.Name, days, DueToneFor(days, window), r.DaysLeft, r.Tone)
		}
	}
}

const timeISO = "2006-01-02T15:04:05Z07:00"

func TestSpecFormatClock(t *testing.T) {
	var fx struct {
		TimeZone     string `json:"timeZone"`
		ReferenceDay string `json:"referenceDay"`
		Clock        []struct {
			Op       string          `json:"op"`
			Args     []int           `json:"args"`
			Date     string          `json:"date"`
			Months   int             `json:"months"`
			From     string          `json:"from"`
			To       string          `json:"to"`
			Expected json.RawMessage `json:"expected"`
		} `json:"clock"`
	}
	readJSON(t, specPath("format.json"), &fx)
	if fx.TimeZone != DefaultTimeZone {
		t.Fatalf("saat dilimi %s, fikstür %s", DefaultTimeZone, fx.TimeZone)
	}
	clk := refClock()
	if clk.Today().Format("2006-01-02") != fx.ReferenceDay {
		t.Fatalf("referans gün")
	}
	for _, c := range fx.Clock {
		t.Run(c.Op, func(t *testing.T) {
			var wantDate string
			var wantDays int
			if err := json.Unmarshal(c.Expected, &wantDate); err != nil {
				if err := json.Unmarshal(c.Expected, &wantDays); err != nil {
					t.Fatalf("beklenen: %s", c.Expected)
				}
			}
			check := func(got string) {
				if !isoTime(t, got).Equal(isoTime(t, wantDate)) || got != wantDate {
					t.Errorf("%s: %s, beklenen %s", c.Op, got, wantDate)
				}
			}
			switch c.Op {
			case "today":
				check(clk.Today().Format(timeISO))
			case "date":
				a := c.Args
				h, m := 12, 0
				if len(a) >= 5 {
					h, m = a[3], a[4]
				}
				check(clk.Date(a[0], time.Month(a[1]), a[2], h, m).Format(timeISO))
			case "startOfMonth":
				check(clk.StartOfMonth(isoTime(t, c.Date)).Format(timeISO))
			case "addMonths":
				check(clk.AddMonths(c.Months, isoTime(t, c.Date)).Format(timeISO))
			case "daysBetween":
				if got := clk.DaysBetween(isoTime(t, c.From), isoTime(t, c.To)); got != wantDays {
					t.Errorf("gün farkı %d, beklenen %d", got, wantDays)
				}
			default:
				t.Fatalf("bilinmeyen işlem %s", c.Op)
			}
		})
	}
}

func TestSpecChartAxisNiceStep(t *testing.T) {
	var fx struct {
		NiceStep []struct {
			Raw      float64 `json:"raw"`
			Expected float64 `json:"expected"`
		} `json:"niceStep"`
	}
	readJSON(t, specPath("chart-axis.json"), &fx)
	for _, c := range fx.NiceStep {
		got := NiceStep(c.Raw)
		if math.Abs(got-c.Expected) > 1e-9*math.Max(1, math.Abs(c.Expected)) {
			t.Errorf("niceStep(%v) = %v, beklenen %v", c.Raw, got, c.Expected)
		}
		if c.Raw > 0 && got < c.Raw {
			t.Errorf("niceStep(%v) = %v < raw", c.Raw, got)
		}
	}
}

// TestSpecSnapshotFixture spec/fixtures/snapshot.json: örnek verinin sohbet
// özeti (uygulamanın bugün gösterdiği rakamlar).
func TestSpecSnapshotFixture(t *testing.T) {
	var fx struct {
		Today  string `json:"today"`
		Month  string `json:"month"`
		Totals struct {
			NetWorth, Assets, Liabilities, MonthIncome, MonthExpense, MonthNet string
			LastMonthIncome, LastMonthExpense, BudgetLimit, BudgetSpent        string
			BudgetRemaining                                                    string
			DaysLeftInMonth                                                    int
		} `json:"totals"`
		Budgets []struct {
			CategoryKey, Limit, Spent, Remaining, State string
			UsedPercent                                 int
			IsFixed                                     bool
		} `json:"budgets"`
		Goals []struct {
			Name, Target, Saved, SavedThisMonth, Deadline, MonthlyNeeded string
			ProgressPercent                                              int
			IsCompleted                                                  bool
		} `json:"goals"`
		DebtPlan struct {
			MonthlyBudget, Strategy, DebtFreeDate, TotalInterest string
			Months                                               int
			IsFeasible                                           bool
		} `json:"debtPlan"`
		UpcomingPayments []struct{ Title, Amount, Date, Kind string } `json:"upcomingPayments"`
		Last30Days       struct {
			From, To, Total string
			SpendByCategory []struct{ CategoryKey, Amount string } `json:"spendByCategory"`
		} `json:"last30Days"`
	}
	readJSON(t, specPath("fixtures/snapshot.json"), &fx)
	j, st := loadMock(t)
	clk := refClock()
	b := NewBook(st, clk, nil)
	b.Fixed = &Fixed{History: j.mockHistory(t, clk)}
	o := b.Overview()

	if o.Today.Format("2006-01-02") != fx.Today || o.Month != fx.Month {
		t.Fatalf("gün/ay %s %s", o.Today.Format("2006-01-02"), o.Month)
	}
	tt := fx.Totals
	eqDec(t, "netWorth", o.NetWorth.Net, tt.NetWorth)
	eqDec(t, "assets", o.NetWorth.Assets, tt.Assets)
	eqDec(t, "liabilities", o.NetWorth.Liabilities, tt.Liabilities)
	eqDec(t, "monthIncome", o.Flows.Income, tt.MonthIncome)
	eqDec(t, "monthExpense", o.Flows.Expense, tt.MonthExpense)
	eqDec(t, "monthNet", o.Flows.Net, tt.MonthNet)
	last := o.History[len(o.History)-1]
	eqDec(t, "lastMonthIncome", last.Income, tt.LastMonthIncome)
	eqDec(t, "lastMonthExpense", last.Expense, tt.LastMonthExpense)
	eqDec(t, "budgetLimit", o.BudgetTotals.Limit, tt.BudgetLimit)
	eqDec(t, "budgetSpent", o.BudgetTotals.Spent, tt.BudgetSpent)
	eqDec(t, "budgetRemaining", o.BudgetTotals.Remaining, tt.BudgetRemaining)
	if o.DaysLeftInMonth != tt.DaysLeftInMonth {
		t.Errorf("daysLeft %d", o.DaysLeftInMonth)
	}
	for i, w := range fx.Budgets {
		s := o.Budgets[i]
		pct := s.Percent
		if pct > 10_000 {
			pct = 10_000
		}
		if s.Category != w.CategoryKey || string(s.Limit) != w.Limit || string(s.Spent) != w.Spent ||
			string(s.Remaining) != w.Remaining || pct != w.UsedPercent || string(s.State) != w.State || s.IsFixed != w.IsFixed {
			t.Errorf("bütçe %s: %+v, beklenen %+v", w.CategoryKey, s, w)
		}
	}
	for i, w := range fx.Goals {
		g, s := st.Goals[i], o.Goals[i]
		if g.Name != w.Name || s.Percent != w.ProgressPercent || s.IsCompleted != w.IsCompleted {
			t.Errorf("hedef %s: %+v", w.Name, s)
		}
		got := ""
		if s.MonthlyNeeded != nil {
			got = string(*s.MonthlyNeeded)
		}
		if got != w.MonthlyNeeded {
			t.Errorf("hedef %s aylık %q, beklenen %q", w.Name, got, w.MonthlyNeeded)
		}
	}
	p := o.DebtPlan
	if p == nil || string(p.MonthlyBudget) != fx.DebtPlan.MonthlyBudget || string(p.Strategy) != fx.DebtPlan.Strategy ||
		p.Months != fx.DebtPlan.Months || p.DebtFreeDate(clk).Format("2006-01-02") != fx.DebtPlan.DebtFreeDate ||
		string(p.TotalInterest) != fx.DebtPlan.TotalInterest || p.IsFeasible != fx.DebtPlan.IsFeasible {
		t.Errorf("borç planı %+v", p)
	}
	if len(o.Upcoming) != len(fx.UpcomingPayments) {
		t.Fatalf("yaklaşan %d", len(o.Upcoming))
	}
	for i, w := range fx.UpcomingPayments {
		u := o.Upcoming[i]
		if u.Title != w.Title || string(u.Amount) != w.Amount || u.Date.In(clk.Location()).Format("2006-01-02") != w.Date || u.Kind != w.Kind {
			t.Errorf("yaklaşan %+v, beklenen %+v", u, w)
		}
	}
	// Son 30 gün (bugün dahil): kategori dağılımı.
	from := clk.AddDays(-29, clk.Today())
	window := TransactionsBetween(st.Transactions, from, clk.AddDays(1, clk.Today()))
	cats, _ := ExpenseByCategory(window, nil)
	var total []decimal.Decimal
	for _, c := range cats {
		total = append(total, c.Amount)
	}
	eqDec(t, "last30 total", Sum(total...), fx.Last30Days.Total)
	if from.Format("2006-01-02") != fx.Last30Days.From {
		t.Errorf("last30 from %s", from.Format("2006-01-02"))
	}
	for i, w := range fx.Last30Days.SpendByCategory {
		if cats[i].Category != w.CategoryKey || string(cats[i].Amount) != w.Amount {
			t.Errorf("last30 %d: %+v, beklenen %+v", i, cats[i], w)
		}
	}
}

func TestFixturesDecode(t *testing.T) {
	// Dosya adları değişirse testler sessizce boş geçmesin.
	for _, name := range []string{"debt-plan.json", "budget-thresholds.json", "due-badges.json", "format.json",
		"turkish-suffix.json", "chart-axis.json", "mock-data.json", "fixtures/snapshot.json"} {
		var v map[string]any
		readJSON(t, specPath(name), &v)
		if len(v) == 0 {
			t.Errorf("%s boş", name)
		}
	}
}
