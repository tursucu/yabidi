package reminder

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/calc/tr"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Takvim ve bütçe yardımcıları: hatırlatmaların kullandığı calc hesaplarına
// bağlanır (calc.Clock kullanıcının saat dilimiyle); fikstürler aynı kalır.
func classify(spent, limit decimal.Decimal, isFixed bool) string {
	return string(calc.ClassifyBudget(spent, limit, isFixed))
}

func daysBetween(a, b time.Time, loc *time.Location) int {
	return calc.NewClock(a, loc).DaysBetween(a, b)
}

func startOfMonth(t time.Time, loc *time.Location) time.Time {
	return calc.NewClock(t, loc).StartOfMonth(t)
}

func addDays(t time.Time, n int, loc *time.Location) time.Time {
	return calc.NewClock(t, loc).AddDays(n, t)
}

func startOfWeek(t time.Time, loc *time.Location) time.Time {
	return calc.NewClock(t, loc).WeekStart(t)
}

func daysLeftInMonth(today time.Time, loc *time.Location) int {
	return calc.DaysLeftInMonth(calc.NewClock(today, loc))
}

// Ortak fikstürler (spec/): hesapların uygulamayla aynı olduğunu denetler.

func readSpec(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", name))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func rfc(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// mockData spec/mock-data.json (iOS MockData); JSON alan adları modellerle aynı.
type mockData struct {
	Accounts     []store.Account
	Transactions []store.Transaction
	Budgets      []store.Budget
	Recurring    []store.RecurringPayment
}

func TestBudgetThresholdsFixture(t *testing.T) {
	var fx struct {
		Cases []struct {
			Name, Spent, Limit, Expected string
			IsFixed                      bool
		}
		Mock struct {
			Rows []struct {
				Category, Spent, Limit, Expected string
				IsFixed                          bool
			}
		}
	}
	readSpec(t, "budget-thresholds.json", &fx)
	for _, c := range fx.Cases {
		if got := classify(decimal.MustParse(c.Spent), decimal.MustParse(c.Limit), c.IsFixed); got != c.Expected {
			t.Errorf("%s: %s, beklenen %s", c.Name, got, c.Expected)
		}
	}
	// MockData Eylül bütçeleri: harcama ve durum uygulamanınkiyle aynı olmalı.
	var m mockData
	readSpec(t, "mock-data.json", &m)
	ist := loc(t, "Europe/Istanbul")
	byCat := map[string]budgetStatus{}
	for _, s := range budgetStatuses(m.Budgets, m.Transactions, time.Date(2026, 9, 26, 12, 0, 0, 0, ist), ist) {
		byCat[s.category] = s
	}
	if len(fx.Mock.Rows) == 0 {
		t.Fatal("mock satırı yok")
	}
	for _, row := range fx.Mock.Rows {
		s := byCat[row.Category]
		if calc.Cmp(s.spent, decimal.MustParse(row.Spent)) != 0 || s.state != row.Expected || s.isFixed != row.IsFixed {
			t.Errorf("%s: harcama %s durum %s, beklenen %s / %s", row.Category, s.spent, s.state, row.Spent, row.Expected)
		}
	}
}

func TestDueBadgesFixture(t *testing.T) {
	var fx struct {
		Mock struct {
			Today string
			Rows  []struct {
				Name, Date string
				DaysLeft   int
			}
		}
	}
	readSpec(t, "due-badges.json", &fx)
	var m mockData
	readSpec(t, "mock-data.json", &m)
	ist := loc(t, "Europe/Istanbul")
	today := rfc(t, fx.Mock.Today)
	days := map[string]int{}
	for _, d := range append(debtDues(m.Accounts, ist), recurringDues(m.Recurring, m.Accounts, ist)...) {
		days[d.title] = daysBetween(today, d.day, ist)
	}
	for _, row := range fx.Mock.Rows {
		if got := daysBetween(today, rfc(t, row.Date), ist); got != row.DaysLeft {
			t.Errorf("%s: %d gün, beklenen %d", row.Name, got, row.DaysLeft)
		}
		if d, ok := days[row.Name]; !ok || d != row.DaysLeft {
			t.Errorf("%s: ödeme listesinde %d gün (%v), beklenen %d", row.Name, d, ok, row.DaysLeft)
		}
	}
}

func TestTurkishSuffixFixture(t *testing.T) {
	var fx struct {
		PossessiveNumber []struct {
			Input    int64
			Expected string
		}
		Possessive []struct{ Input, Expected string }
	}
	readSpec(t, "turkish-suffix.json", &fx)
	for _, c := range fx.PossessiveNumber {
		if got := tr.PossessiveNumber(c.Input); got != c.Expected {
			t.Errorf("%d: %q, beklenen %q", c.Input, got, c.Expected)
		}
	}
	n := 0
	for _, c := range fx.Possessive {
		if p, err := strconv.Atoi(c.Input[1:]); c.Input[0] == '%' && err == nil {
			if got := possessivePercent(p); got != c.Expected {
				t.Errorf("%s: %q, beklenen %q", c.Input, got, c.Expected)
			}
			n++
		}
	}
	if len(fx.PossessiveNumber) < 40 || n < 5 {
		t.Fatalf("durum sayısı: %d %d", len(fx.PossessiveNumber), n)
	}
}

func TestFormatFixtureDatesAndMoney(t *testing.T) {
	var fx struct {
		Money []struct {
			Locale, Value, Currency, Sign, Expected string
			Decimals                                *bool
			Pending                                 bool
		}
		Date []struct {
			Locale, Style, Date, Expected string
			Pending                       bool
		}
		Clock []struct {
			Op, Date, From, To string
			Expected           json.RawMessage
		}
	}
	readSpec(t, "format.json", &fx)
	ist := loc(t, "Europe/Istanbul")
	for _, c := range fx.Date {
		if c.Locale == "tr" && !c.Pending && c.Style == "dayMonth" {
			if got := tr.DayMonth(rfc(t, c.Date), ist); got != c.Expected {
				t.Errorf("dayMonth(%s): %q, beklenen %q", c.Date, got, c.Expected)
			}
		}
		if c.Locale == "tr" && !c.Pending && c.Style == "monthShort" {
			if got := tr.MonthShort(rfc(t, c.Date), ist); got != c.Expected {
				t.Errorf("monthShort(%s): %q, beklenen %q", c.Date, got, c.Expected)
			}
		}
	}
	// Para: işaretsiz Türkçe durumlar (bildirimler hep işaretsiz ve kuruşlu ya da kuruşsuz).
	checked := 0
	for _, c := range fx.Money {
		if c.Locale != "tr" || c.Pending || c.Sign != "" {
			continue
		}
		cur := c.Currency
		if cur == "" {
			cur = "TRY"
		}
		if got := moneyText(decimal.MustParse(c.Value), cur, c.Decimals == nil || *c.Decimals); got != c.Expected {
			t.Errorf("moneyText(%s %s): %q, beklenen %q", c.Value, cur, got, c.Expected)
		}
		checked++
	}
	for _, c := range fx.Clock {
		switch c.Op {
		case "daysBetween":
			var want int
			_ = json.Unmarshal(c.Expected, &want)
			if got := daysBetween(rfc(t, c.From), rfc(t, c.To), ist); got != want {
				t.Errorf("daysBetween(%s, %s): %d, beklenen %d", c.From, c.To, got, want)
			}
		case "startOfMonth":
			var want string
			_ = json.Unmarshal(c.Expected, &want)
			if got := startOfMonth(rfc(t, c.Date), ist); !got.Equal(rfc(t, want)) {
				t.Errorf("startOfMonth(%s): %v, beklenen %s", c.Date, got, want)
			}
		}
	}
	if checked < 8 {
		t.Fatalf("para durumu: %d", checked)
	}
}

func expenseAt(category, amount string, at time.Time) store.Transaction {
	return store.Transaction{Kind: "expense", Category: category, Amount: decimal.MustParse(amount), Date: at, Currency: "TRY"}
}

func TestWeekSpendingAndCalendar(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	day := func(d, h int) time.Time { return time.Date(2026, 9, d, h, 0, 0, 0, ist) }
	txs := []store.Transaction{
		expenseAt("market", "642.50", day(26, 14)),
		expenseAt("food", "642.50", day(21, 0)),    // Pazartesi 00:00: haftanın ilk anı
		expenseAt("market", "100.00", day(20, 23)), // önceki Pazar
		{Kind: "income", Category: "income", Amount: decimal.MustParse("42500.00"), Date: day(25, 9)},
		{Kind: "transfer", Category: "other", Amount: decimal.MustParse("2190.00"), Date: day(24, 9)},
		expenseAt("income", "5.00", day(24, 9)),    // gelir kategorisi sayılmaz (iOS kuralı)
		expenseAt("bills", "486.205", day(27, 23)), // Pazar 23:00: içeride, 3 basamak korunur
		expenseAt("market", "1.00", day(28, 0)),    // sonraki Pazartesi
		expenseAt("entertainment", "642.50", day(23, 12)),
	}
	s := weekSpending(txs, day(27, 19), ist)
	// Eşitlikte kategori sırası: market, food, …, entertainment.
	if s.total != "2413.705" || s.top != "market" || s.topAmount != "642.50" {
		t.Fatalf("hafta: %+v", s)
	}
	if empty := weekSpending(nil, day(27, 19), ist); empty.total != "0.00" || empty.top != "" {
		t.Fatalf("boş hafta: %+v", empty)
	}
	// New York'ta yaz saatine geçiş günü 23 saattir; gün yine takvimle sayılır.
	ny := loc(t, "America/New_York")
	before := time.Date(2026, 3, 7, 12, 0, 0, 0, ny)
	if after := addDays(before, 1, ny); after.Hour() != 12 || after.Sub(before) != 23*time.Hour {
		t.Fatalf("takvim günü: %v", after)
	}
	if w := startOfWeek(time.Date(2026, 9, 27, 19, 0, 0, 0, ist), ist); !w.Equal(time.Date(2026, 9, 21, 0, 0, 0, 0, ist)) {
		t.Fatalf("Pazar'ın haftası Pazartesi başlar: %v", w)
	}
	for d, want := range map[int]int{26: 4, 30: 0, 1: 29} {
		if got := daysLeftInMonth(time.Date(2026, 9, d, 10, 0, 0, 0, ist), ist); got != want {
			t.Errorf("%d Eylül: %d, beklenen %d", d, got, want)
		}
	}
	if location("Mars/Olympus") != location(defaultTimeZone) || location("").String() != defaultTimeZone {
		t.Fatal("geçersiz saat dilimi İstanbul'a düşmeli")
	}
	for _, c := range []struct {
		part, whole string
		want        int
	}{{"2460.00", "3000.00", 82}, {"725", "1000", 73}, {"724.99", "1000", 72}, {"5", "0", 0}, {"-5", "100", 0}, {"1000000", "1", 10000}} {
		if got := usedPercent(decimal.MustParse(c.part), decimal.MustParse(c.whole)); got != c.want {
			t.Errorf("%s/%s: %d, beklenen %d", c.part, c.whole, got, c.want)
		}
	}
}
