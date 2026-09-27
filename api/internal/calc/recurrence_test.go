package calc

import (
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// recurrenceFixture spec/fixtures/recurrence.json: tekrarlayan ödemenin takvimi
// (iki haftalık ve ayda iki kez dahil).
type recurrenceFixture struct {
	Today string `json:"today"`
	Steps []struct {
		Frequency string `json:"frequency"`
		Base      string `json:"base"`
		K         int    `json:"k"`
		Expected  string `json:"expected"`
	} `json:"steps"`
	Advance []struct {
		Frequency string   `json:"frequency"`
		Base      string   `json:"base"`
		Dates     []string `json:"dates"`
		Expected  string   `json:"expected"`
	} `json:"advance"`
	MonthlyTotal []struct {
		Frequency string `json:"frequency"`
		Amount    string `json:"amount"`
		Expected  string `json:"expected"`
	} `json:"monthlyTotal"`
	NextDate []struct {
		Frequency string `json:"frequency"`
		After     string `json:"after"`
		Expected  string `json:"expected"`
	} `json:"nextDate"`
}

func TestRecurrenceFixture(t *testing.T) {
	var fx recurrenceFixture
	readJSON(t, specPath("fixtures/recurrence.json"), &fx)
	clk := refClock()
	if got := clk.Today().Format("2006-01-02"); got != fx.Today {
		t.Fatalf("bugün %s, fikstür %s", got, fx.Today)
	}
	at := func(s string) time.Time { return isoTime(t, s) }
	iso := func(tm time.Time) string { return tm.In(clk.Location()).Format(timeISO) }
	for _, c := range fx.Steps {
		if got := iso(RecurringStep(c.Frequency, at(c.Base), c.K, clk)); got != c.Expected {
			t.Errorf("adım %s %s k=%d: %s, beklenen %s", c.Frequency, c.Base, c.K, got, c.Expected)
		}
	}
	for _, c := range fx.Advance {
		var dates []time.Time
		for _, d := range c.Dates {
			dates = append(dates, at(d))
		}
		if got := iso(AdvanceRecurring(c.Frequency, at(c.Base), false, dates, clk)); got != c.Expected {
			t.Errorf("ilerleme %s %s %v: %s, beklenen %s", c.Frequency, c.Base, c.Dates, got, c.Expected)
		}
	}
	for _, c := range fx.MonthlyTotal {
		items := []store.RecurringPayment{{Amount: decimal.Decimal(c.Amount), Frequency: c.Frequency}}
		if got := RecurringMonthlyTotal(items); string(got) != c.Expected {
			t.Errorf("aylık %s %s: %s, beklenen %s", c.Frequency, c.Amount, got, c.Expected)
		}
	}
	for _, c := range fx.NextDate {
		if got := iso(NextRecurringDate(c.Frequency, at(c.After), clk)); got != c.Expected {
			t.Errorf("ilk tarih %s %s: %s, beklenen %s", c.Frequency, c.After, got, c.Expected)
		}
	}
	if len(fx.Steps) == 0 || len(fx.Advance) == 0 || len(fx.MonthlyTotal) == 0 || len(fx.NextDate) == 0 {
		t.Fatal("fikstür boş")
	}
}

// TestRecurrenceDST iki haftalık ve ayda iki kez adımları yerel saati korur:
// New York'ta yaz saatinden çıkış (1 Kasım 2026) saati kaydırmaz.
func TestRecurrenceDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("tzdata yok")
	}
	clk := NewClock(time.Date(2026, 9, 26, 12, 0, 0, 0, ny), ny)
	base := time.Date(2026, 10, 23, 9, 0, 0, 0, ny) // EDT
	next := RecurringStep(FrequencyBiweekly, base, 1, clk)
	if next.Format(timeISO) != "2026-11-06T09:00:00-05:00" {
		t.Errorf("iki haftalık yaz saati sonrası: %s", next.Format(timeISO))
	}
	half := RecurringStep(FrequencySemimonthly, time.Date(2026, 10, 15, 9, 0, 0, 0, ny), 2, clk)
	if half.Format(timeISO) != "2026-11-15T09:00:00-05:00" {
		t.Errorf("ayda iki kez yaz saati sonrası: %s", half.Format(timeISO))
	}
}

func TestSemimonthlyDays(t *testing.T) {
	clk := refClock()
	cases := []struct {
		date   time.Time
		d      int
		second bool
	}{
		{clk.Date(2026, 9, 1, 12, 0), 1, false},
		{clk.Date(2026, 9, 15, 12, 0), 15, false},
		{clk.Date(2026, 9, 16, 12, 0), 1, true},
		{clk.Date(2026, 9, 29, 12, 0), 14, true},
		{clk.Date(2026, 9, 30, 12, 0), 15, true},  // ayın son günü
		{clk.Date(2026, 10, 30, 12, 0), 15, true}, // 30 − 15
		{clk.Date(2026, 10, 31, 12, 0), 15, true},
		{clk.Date(2026, 2, 28, 12, 0), 15, true}, // Şubat'ın son günü
		{clk.Date(2028, 2, 28, 12, 0), 13, true}, // artık yılda 28 son gün değil
	}
	for _, c := range cases {
		if d, second := SemimonthlyDays(c.date, clk); d != c.d || second != c.second {
			t.Errorf("%s: %d %t, beklenen %d %t", c.date.Format("2006-01-02"), d, second, c.d, c.second)
		}
	}
}

func TestSyncRecurringFrequency(t *testing.T) {
	clk := refClock()
	pay := store.Transaction{ID: "P", Title: "Paycheck", Kind: KindIncome, Category: CategoryIncome, IsRecurring: true,
		Date: clk.Date(2026, 9, 25, 9, 0), Amount: "3146.20"}
	s := SyncRecurring(nil, pay, nil, FrequencyBiweekly, clk, "S")
	if s.Add == nil || s.Add.Frequency != FrequencyBiweekly || !s.Add.IsIncome ||
		s.Add.NextDate.Format(timeISO) != "2026-10-09T09:00:00+03:00" {
		t.Fatalf("iki haftalık seri %+v", s.Add)
	}
	s = SyncRecurring(nil, pay, nil, FrequencySemimonthly, clk, "S")
	if s.Add == nil || s.Add.Frequency != FrequencySemimonthly || s.Add.NextDate.Format("2006-01-02") != "2026-10-10" {
		t.Fatalf("ayda iki kez seri (25 → 10 ve 25) %+v", s.Add)
	}
	s = SyncRecurring(nil, pay, nil, "daily", clk, "S")
	if s.Add == nil || s.Add.Frequency != FrequencyMonthly || s.Add.NextDate.Format("2006-01-02") != "2026-10-25" {
		t.Fatalf("bilinmeyen sıklık aylık açılır %+v", s.Add)
	}
	// Var olan serinin sıklığı değişmez.
	items := []store.RecurringPayment{{ID: "R", Title: "Paycheck", IsIncome: true, Category: CategoryIncome, Frequency: FrequencyMonthly}}
	if s := SyncRecurring(items, pay, nil, FrequencyBiweekly, clk, "S"); s.Add != nil || s.RemoveID != "" {
		t.Fatalf("eşleşen seri varken %+v", s)
	}
	for _, f := range []string{FrequencyWeekly, FrequencyBiweekly, FrequencySemimonthly, FrequencyMonthly, FrequencyYearly} {
		if !KnownFrequency(f) {
			t.Errorf("%s bilinmeli", f)
		}
	}
	if KnownFrequency("daily") || KnownFrequency("") {
		t.Error("bilinmeyen sıklık")
	}
}
