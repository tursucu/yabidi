package chat

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

// Sunucunun kurduğu anlık görüntü: spec/mock-data.json depoya eşitleme
// yoluyla yazılır, 26 Eylül 2026 (Europe/Istanbul) anında depodan okunup
// kurulur ve spec/fixtures/snapshot.json'la alan alan karşılaştırılır.

// testStores bellek deposu ve (ulaşılabilirse) Mongo: MONGO_TEST_URI, varsayılan
// mongodb://127.0.0.1:27017; her test rastgele bir veritabanı açar ve siler.
func testStores(t *testing.T) map[string]store.Store {
	t.Helper()
	out := map[string]store.Store{"bellek": memstore.New()}
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s, err := mongostore.Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Logf("MongoDB'ye ulaşılamadı (%s), yalnızca bellek deposu: %v", uri, err)
		return out
	}
	if err := s.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = s.DropDatabase(context.Background())
		_ = s.Close(context.Background())
	})
	out["mongo"] = s
	return out
}

func newUser(t *testing.T, st store.Store, sub string) store.ID {
	t.Helper()
	u, err := st.UpsertUser(context.Background(), store.ProviderDev, sub, store.Profile{}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// mockHistory örnek modun sabit geçmişi (spec/mock-data.json history, MockData.history).
func mockHistory(t *testing.T, clk calc.Clock) []calc.MonthSummary {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", "mock-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		History []struct {
			Month                     time.Time
			Income, Expense, NetWorth decimal.Decimal
		} `json:"history"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	var out []calc.MonthSummary
	for _, h := range m.History {
		start := clk.StartOfMonth(h.Month)
		out = append(out, calc.MonthSummary{Month: start, Key: clk.MonthKey(start), Income: h.Income, Expense: h.Expense, NetWorth: h.NetWorth})
	}
	return out
}

func toJSONMap(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// jsonDiff iki JSON değerini alan alan karşılaştırır: "yol: beklenen ≠ gelen".
func jsonDiff(path string, want, got any) []string {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return []string{fmt.Sprintf("%s: nesne bekleniyordu, gelen %v", path, got)}
		}
		keys := map[string]bool{}
		for k := range w {
			keys[k] = true
		}
		for k := range g {
			keys[k] = true
		}
		var sorted []string
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		var out []string
		for _, k := range sorted {
			child := strings.TrimPrefix(path+"."+k, ".")
			wv, wok := w[k]
			gv, gok := g[k]
			switch {
			case !gok:
				out = append(out, fmt.Sprintf("%s: %v ≠ (yok)", child, wv))
			case !wok:
				out = append(out, fmt.Sprintf("%s: (yok) ≠ %v", child, gv))
			default:
				out = append(out, jsonDiff(child, wv, gv)...)
			}
		}
		return out
	case []any:
		g, ok := got.([]any)
		if !ok {
			return []string{fmt.Sprintf("%s: dizi bekleniyordu, gelen %v", path, got)}
		}
		var out []string
		if len(w) != len(g) {
			out = append(out, fmt.Sprintf("%s: %d öğe ≠ %d öğe", path, len(w), len(g)))
		}
		for i := 0; i < min(len(w), len(g)); i++ {
			out = append(out, jsonDiff(fmt.Sprintf("%s[%d]", path, i), w[i], g[i])...)
		}
		return out
	default:
		if !reflect.DeepEqual(want, got) {
			return []string{fmt.Sprintf("%s: %v ≠ %v", path, want, got)}
		}
		return nil
	}
}

// fixtureWithoutHistory fikstürün gerçek kullanıcı yolundaki hâli: geçen ayın
// toplamları örnek modun sabit geçmişinden gelir; örnek veride Ağustos hareketi
// olmadığı için sunucunun gerçek yolunda bu iki alan yoktur.
func fixtureWithoutHistory(t *testing.T) map[string]any {
	f := fixture(t)
	totals := f["totals"].(map[string]any)
	delete(totals, "lastMonthIncome")
	delete(totals, "lastMonthExpense")
	return f
}

func TestSnapshotGolden(t *testing.T) {
	for name, st := range testStores(t) {
		t.Run(name, func(t *testing.T) {
			userID := newUser(t, st, "golden")
			seedMock(t, st, userID, "Europe/Istanbul")
			h := &Handler{Store: st}
			book, err := h.loadBook(context.Background(), userID, fixedNow)
			if err != nil {
				t.Fatal(err)
			}
			if book.Clock.Location().String() != "Europe/Istanbul" {
				t.Fatalf("saat dilimi: %v", book.Clock.Location())
			}
			// Gerçek yol: her şey depodaki kayıtlardan.
			if diffs := jsonDiff("", fixtureWithoutHistory(t), toJSONMap(t, BuildSnapshot(book))); len(diffs) > 0 {
				t.Fatalf("spec/fixtures/snapshot.json'dan farklı:\n%s", strings.Join(diffs, "\n"))
			}
			// Örnek modun sabit geçmişiyle fikstürün tamamı (geçen ay 42.500 / 34.200).
			book.Fixed = &calc.Fixed{History: mockHistory(t, book.Clock)}
			if diffs := jsonDiff("", fixture(t), toJSONMap(t, BuildSnapshot(book))); len(diffs) > 0 {
				t.Fatalf("spec/fixtures/snapshot.json'dan farklı (geçmişle):\n%s", strings.Join(diffs, "\n"))
			}
		})
	}
}

// Sohbet ucu modele depodan kurulan anlık görüntüyü yollar.
func TestHandlerSendsServerSnapshot(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "özet"}})
	userText := aitest.AllText(aitest.Messages(e.ai.Requests()[0])[0])
	start, end := strings.Index(userText, "<finance_snapshot>\n"), strings.Index(userText, "\n</finance_snapshot>")
	if start < 0 || end < start {
		t.Fatalf("bağlam bloğu yok: %q", userText)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(userText[start+len("<finance_snapshot>\n"):end]), &got); err != nil {
		t.Fatal(err)
	}
	if diffs := jsonDiff("", fixtureWithoutHistory(t), got); len(diffs) > 0 {
		t.Fatalf("modele giden anlık görüntü:\n%s", strings.Join(diffs, "\n"))
	}
}

// Gün ve ay kullanıcının saat dilimindedir: aynı an İstanbul'da 1 Ekim, New
// York'ta 30 Eylül.
func TestSnapshotUsesUserTimeZone(t *testing.T) {
	now := time.Date(2026, 10, 1, 1, 0, 0, 0, time.UTC)
	for tz, want := range map[string]struct {
		today, month, expense string
		daysLeft              int
	}{
		"Europe/Istanbul":  {"2026-10-01", "2026-10", "0.00", 30},
		"America/New_York": {"2026-09-30", "2026-09", "31860.40", 0},
	} {
		st := memstore.New()
		userID := newUser(t, st, "tz")
		seedMock(t, st, userID, tz)
		book, err := (&Handler{Store: st}).loadBook(context.Background(), userID, now)
		if err != nil {
			t.Fatal(err)
		}
		s := BuildSnapshot(book)
		if s.Today != want.today || s.Month != want.month || s.Totals.MonthExpense != want.expense || s.Totals.DaysLeftInMonth != want.daysLeft {
			t.Errorf("%s: %s %s %s %d", tz, s.Today, s.Month, s.Totals.MonthExpense, s.Totals.DaysLeftInMonth)
		}
	}
}

// Başka aya ait "bu ay biriktirilen" 0 sayılır (işlem katmanının kuralı).
func TestSnapshotSavedThisMonthFollowsMonth(t *testing.T) {
	st := memstore.New()
	userID := newUser(t, st, "saved")
	goals := []store.LedgerGoal{
		{Goal: store.Goal{ID: "0C000000-0000-0000-0000-000000000001", Name: "Eski ay", Symbol: "star", Target: "1000.00", Saved: "500.00", SavedThisMonth: "500.00"}, SavedMonth: "2026-08"},
		{Goal: store.Goal{ID: "0C000000-0000-0000-0000-000000000002", Name: "Bu ay", Symbol: "star", Target: "1000.00", Saved: "300.00", SavedThisMonth: "300.00"}, SavedMonth: "2026-09"},
	}
	if err := st.PutLedgerGoals(context.Background(), userID, goals, fixedNow); err != nil {
		t.Fatal(err)
	}
	book, err := (&Handler{Store: st}).loadBook(context.Background(), userID, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	s := BuildSnapshot(book)
	if len(s.Goals) != 2 || s.Goals[0].SavedThisMonth != "" || s.Goals[1].SavedThisMonth != "300.00" {
		t.Fatalf("hedefler: %+v", s.Goals)
	}
}

// Sınırlar, TRY dışı satırlar ve boş kullanıcı.
func TestSnapshotLimitsAndCurrencies(t *testing.T) {
	clk := calc.NewClock(fixedNow, calc.Istanbul())
	var st store.FinanceState
	st.Profile = store.FinanceProfilePatch{}.Resolve("")
	for i := 0; i < 25; i++ {
		st.Budgets = append(st.Budgets, store.Budget{ID: fmt.Sprintf("B%d", i), Category: calc.CategoryMarket, Limit: "100.00"})
	}
	st.Budgets = append([]store.Budget{{ID: "BI", Category: calc.CategoryIncome, Limit: "1.00"}}, st.Budgets...)
	for i := 0; i < 45; i++ {
		st.Recurring = append(st.Recurring, store.RecurringPayment{ID: fmt.Sprintf("R%d", i), Title: " ", Amount: "10.005",
			Category: calc.CategoryBills, Frequency: calc.FrequencyMonthly, NextDate: fixedNow.AddDate(0, 0, 45-i), AccountID: ptrTo("USD1")})
	}
	for i := 0; i < 35; i++ {
		st.Accounts = append(st.Accounts, store.Account{ID: fmt.Sprintf("A%d", i), Name: fmt.Sprintf("Hesap %d", i), Kind: calc.AccountCash, Balance: "1.00", Currency: "TRY", Institution: "Nakit"})
	}
	rate, pct := decimal.Decimal("4.2500"), 2.4
	st.Accounts = append([]store.Account{
		{ID: "USD1", Name: "<Dolar>", Kind: calc.AccountBank, Balance: "100.00", Currency: "USD", Institution: "Banka", LastFour: ptrTo("12a4"), MonthChangePercent: &pct},
		{ID: "C1", Name: "", Kind: calc.AccountCreditCard, Balance: "50.00", Currency: "EUR", MonthlyInterestPercent: &rate},
	}, st.Accounts...)
	s := BuildSnapshot(calc.NewBook(st, clk, nil))
	if len(s.Budgets) != 20 || s.Budgets[0].CategoryKey != calc.CategoryMarket {
		t.Fatalf("bütçe: en çok 20, gelir kategorisi yok: %d %+v", len(s.Budgets), s.Budgets[0])
	}
	if len(s.Recurring) != 40 || s.Recurring[0].NextDate > s.Recurring[39].NextDate || s.Recurring[0].Title != "Faturalar" ||
		s.Recurring[0].Amount != "10.01" || s.Recurring[0].Currency != "USD" {
		t.Fatalf("tekrarlayan: %d %+v", len(s.Recurring), s.Recurring[0])
	}
	if len(s.Accounts) != 30 {
		t.Fatalf("hesap: en çok 30: %d", len(s.Accounts))
	}
	usd, card := s.Accounts[0], s.Accounts[1]
	if usd.Name != "Dolar" || usd.Currency != "USD" || usd.Balance != "100.00" || usd.LastFour != "" || usd.MonthChangePercent != "2.4" {
		t.Fatalf("dolar hesabı: %+v", usd)
	}
	if card.Name != "Kredi kartı" || card.Currency != "EUR" || s.Accounts[2].Institution != "" {
		t.Fatalf("kart ve nakit: %+v %+v", card, s.Accounts[2])
	}
	if len(s.Debts) != 1 || s.Debts[0].MonthlyRatePercent != "4.25" || s.Debts[0].Currency != "EUR" {
		t.Fatalf("borç: %+v", s.Debts)
	}
	// Toplamlar TRY'ye çevrilir (telefondaki kurlar: USD 46,20, EUR 50,10).
	if s.Totals.Assets != "4655.00" || s.Totals.Liabilities != "2505.00" || s.Currency != "TRY" {
		t.Fatalf("toplamlar: %+v", s.Totals)
	}
	// Veri yoksa diziler boş (null değil); ısteğe bağlı listeler yazılmaz.
	empty := toJSONMap(t, BuildSnapshot(calc.NewBook(store.FinanceState{Profile: st.Profile}, clk, nil)))
	for _, key := range []string{"budgets", "goals", "debts", "upcomingPayments"} {
		if list, ok := empty[key].([]any); !ok || len(list) != 0 {
			t.Errorf("%s: %v", key, empty[key])
		}
	}
	for _, key := range []string{"recurring", "accounts", "debtPlan"} {
		if _, ok := empty[key]; ok {
			t.Errorf("%s yazılmamalı", key)
		}
	}
	if w := empty["last30Days"].(map[string]any); w["total"] != "0.00" || len(w["spendByCategory"].([]any)) != 0 {
		t.Errorf("boş pencere: %v", w)
	}
}

func ptrTo[T any](v T) *T { return &v }

func TestPercentFormats(t *testing.T) {
	for in, want := range map[string]string{"20.00": "20", "4.25": "4.25", "4.2500": "4.25", "0.00001": "0", "-5.50": "-5.5",
		"999999.99999": "1000000", "1000000": "", "-1000000.5": "", "12.34567": "12.3457"} {
		d := decimal.Decimal(in)
		if got := plainPercent(&d); got != want {
			t.Errorf("plainPercent(%s) = %q, beklenen %q", in, got, want)
		}
	}
	if plainPercent(nil) != "" {
		t.Error("nil")
	}
	for in, want := range map[float64]string{2.4: "2.4", -0.5: "-0.5", 1e-5: "0", 1e20: ""} {
		v := in
		if got := doublePercent(&v); got != want {
			t.Errorf("doublePercent(%v) = %q, beklenen %q", in, got, want)
		}
	}
}
