package widget

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Örnek verinin günü: 26 Eylül 2026 Cumartesi, 15:00 İstanbul (graph testleriyle aynı an).
var now = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

var update = flag.Bool("update", false, "spec/widget-summary.json dosyasını yeniden yaz")

func specPath(name string) string { return filepath.Join("..", "..", "..", "spec", name) }

// fixture spec/mock-data.json'u syncFinance ile yazar; widget özeti ve GraphQL görünümü aynı depodan, aynı anda okunur.
type fixture struct {
	st      *memstore.Store
	user    store.User
	graphql http.Handler
	widget  http.Handler
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	st := memstore.New()
	u, err := st.UpsertUser(context.Background(), store.ProviderApple, "widget-sub", store.Profile{}, now)
	if err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return now }
	// Örnek verinin tamamı (iki açık hedef, dört borç) yazılır: ücretsiz planın sınırları kapalı (widget'ta yok).
	return &fixture{st: st, user: u,
		graphql: graph.NewHandler(&graph.Resolver{Store: st, Now: clock, AllFeatures: true}, false),
		widget:  &Handler{Store: st, Now: clock}}
}

func (f *fixture) gql(t *testing.T, query string, vars map[string]any) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: f.user.ID}))
	rec := httptest.NewRecorder()
	f.graphql.ServeHTTP(rec, req)
	var out struct {
		Data   map[string]any `json:"data"`
		Errors []any          `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.Errors) > 0 {
		t.Fatalf("graphql: %d %s", rec.Code, rec.Body)
	}
	return out.Data
}

func (f *fixture) summary(t *testing.T) (Summary, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/widget/summary", nil)
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: f.user.ID}))
	rec := httptest.NewRecorder()
	f.widget.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("özet: %d %s", rec.Code, rec.Body)
	}
	var s Summary
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	return s, raw
}

// loadMockData spec/mock-data.json'un tamamını tek partide yazar (graph testlerindeki mockChanges gibi).
func (f *fixture) loadMockData(t *testing.T) {
	t.Helper()
	raw, err := os.ReadFile(specPath("mock-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]any
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	changes := map[string]any{}
	for _, l := range [][2]string{{"accounts", "upsertAccounts"}, {"transactions", "upsertTransactions"},
		{"budgets", "upsertBudgets"}, {"goals", "upsertGoals"}, {"recurring", "upsertRecurring"},
		{"notifications", "upsertNotifications"}} {
		changes[l[1]] = fx[l[0]]
	}
	var snaps []any
	for _, h := range fx["history"].([]any) {
		m := h.(map[string]any)
		snaps = append(snaps, map[string]any{"month": m["month"].(string)[:7], "value": m["netWorth"]})
	}
	changes["profile"] = map[string]any{"userName": fx["userName"], "netWorthSnapshots": snaps}
	f.gql(t, `mutation($c: FinanceChanges!) { syncFinance(changes: $c) { upserted } }`, map[string]any{"c": changes})
}

const dashboardQuery = `{ financeView {
	daysLeftInMonth
	profile { amountsHidden }
	dashboard {
		netWorth { value changeThisMonth }
		budget { month limitTotal spentTotal remaining progress state daysLeft lines { category limit spent progress state } }
		upcomingPayments { accountID title kind amount date daysLeft }
		todayTransactionIDs todayTotal
	}
} }`

func str(v any) string {
	if v == nil {
		return "<nil>"
	}
	return fmt.Sprint(v)
}

func dec(p *decimal.Decimal) string {
	if p == nil {
		return "<nil>"
	}
	return string(*p)
}

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: %v, financeView %v", what, got, want)
	}
}

// Özetin her rakamı aynı veride financeView.dashboard'la aynı olmalı.
func TestSummaryMatchesFinanceView(t *testing.T) {
	f := newFixture(t)
	f.loadMockData(t)
	view := f.gql(t, dashboardQuery, nil)["financeView"].(map[string]any)
	d := view["dashboard"].(map[string]any)
	b := d["budget"].(map[string]any)
	s, raw := f.summary(t)

	eq(t, "amountsHidden", s.AmountsHidden, false)
	eq(t, "currency", s.Currency, "TRY")
	eq(t, "today", s.Today, "2026-09-26")
	eq(t, "todayTotal", dec(s.TodayTotal), d["todayTotal"])
	eq(t, "todayCount", s.TodayCount, len(d["todayTransactionIDs"].([]any)))

	eq(t, "budget.month", s.Budget.Month, b["month"])
	eq(t, "budget.count", s.Budget.Count, len(b["lines"].([]any)))
	eq(t, "budget.limit", dec(s.Budget.Limit), b["limitTotal"])
	eq(t, "budget.spent", dec(s.Budget.Spent), b["spentTotal"])
	eq(t, "budget.remaining", dec(s.Budget.Remaining), b["remaining"])
	eq(t, "budget.progress", s.Budget.Progress, b["progress"])
	eq(t, "budget.state", s.Budget.State, b["state"])
	eq(t, "budget.daysLeft", s.Budget.DaysLeft, b["daysLeft"])
	eq(t, "daysLeftInMonth", s.Budget.DaysLeft, view["daysLeftInMonth"])

	// Dikkat isteyenler: financeView'un bütçe satırlarından aşılan ve uyarıdakiler, doluluğa göre, en çok 2.
	var want []map[string]any
	for _, x := range b["lines"].([]any) {
		l := x.(map[string]any)
		if l["state"] == "over" || l["state"] == "warning" {
			want = append(want, l)
		}
	}
	sort.SliceStable(want, func(i, j int) bool { return want[i]["progress"].(float64) > want[j]["progress"].(float64) })
	if len(want) > MaxCritical {
		want = want[:MaxCritical]
	}
	if len(s.Budget.Critical) != len(want) {
		t.Fatalf("critical: %d satır, financeView'dan %d", len(s.Budget.Critical), len(want))
	}
	for i, l := range s.Budget.Critical {
		w := want[i]
		eq(t, "critical.category", l.Category, w["category"])
		eq(t, "critical.spent", dec(l.Spent), w["spent"])
		eq(t, "critical.limit", dec(l.Limit), w["limit"])
		eq(t, "critical.progress", l.Progress, w["progress"])
		eq(t, "critical.state", l.State, w["state"])
	}

	nw := d["netWorth"].(map[string]any)
	eq(t, "netWorth.value", dec(s.NetWorth.Value), nw["value"])
	eq(t, "netWorth.changeThisMonth", dec(s.NetWorth.ChangeThisMonth), nw["changeThisMonth"])

	up := d["upcomingPayments"].([]any)
	if len(up) == 0 || s.NextPayment == nil {
		t.Fatalf("yaklaşan ödeme: özet %v, financeView %d", s.NextPayment, len(up))
	}
	first := up[0].(map[string]any)
	eq(t, "nextPayment.accountId", s.NextPayment.AccountID, first["accountID"])
	eq(t, "nextPayment.title", s.NextPayment.Title, first["title"])
	eq(t, "nextPayment.kind", s.NextPayment.Kind, first["kind"])
	eq(t, "nextPayment.amount", dec(s.NextPayment.Amount), first["amount"])
	eq(t, "nextPayment.daysLeft", s.NextPayment.DaysLeft, first["daysLeft"])
	date, err := time.Parse(time.RFC3339, first["date"].(string))
	if err != nil || !date.Equal(s.NextPayment.Date) {
		t.Errorf("nextPayment.date: %v, financeView %v", s.NextPayment.Date, first["date"])
	}

	// Örnek verinin bilinen rakamları (spec/mock-view.json ile aynı): sınama boş veriyle geçmesin.
	eq(t, "örnek todayTotal", dec(s.TodayTotal), "-1732.40")
	eq(t, "örnek todayCount", s.TodayCount, 5)
	eq(t, "örnek bütçe", []string{dec(s.Budget.Limit), dec(s.Budget.Spent), dec(s.Budget.Remaining), s.Budget.State},
		[]string{"37500.00", "31860.40", "5639.60", "warning"})
	eq(t, "örnek critical", []string{s.Budget.Critical[0].Category, s.Budget.Critical[1].Category}, []string{"entertainment", "food"})
	eq(t, "örnek ödeme", []string{s.NextPayment.Title, s.NextPayment.Kind, s.NextPayment.Currency, dec(s.NextPayment.Amount)},
		[]string{"İhtiyaç kredisi", "loan", "TRY", "2130.00"})
	eq(t, "örnek daysLeft", []int{s.Budget.DaysLeft, s.NextPayment.DaysLeft}, []int{4, 5})
	// Kablo biçimi: tutarlar metin, alan adları iOS'un beklediği gibi.
	eq(t, "kablo todayTotal", str(raw["todayTotal"]), "-1732.40")
	eq(t, "kablo nextPayment.accountId", str(raw["nextPayment"].(map[string]any)["accountId"]), "0A000000-0000-0000-0000-000000000007")
}

// Gizli modda tutarlar hiç gönderilmez; sayılar, oranlar ve durumlar aynı kalır.
func TestSummaryHidesAmounts(t *testing.T) {
	f := newFixture(t)
	f.loadMockData(t)
	shown, _ := f.summary(t)
	f.gql(t, `mutation { updateProfile(input: {amountsHidden: true}) { profile { amountsHidden } } }`, nil)
	s, raw := f.summary(t)
	if !s.AmountsHidden {
		t.Fatal("amountsHidden true olmalı")
	}
	for name, p := range map[string]any{
		"todayTotal": s.TodayTotal, "budget.limit": s.Budget.Limit, "budget.spent": s.Budget.Spent,
		"budget.remaining": s.Budget.Remaining, "netWorth.value": s.NetWorth.Value,
		"netWorth.changeThisMonth": s.NetWorth.ChangeThisMonth, "nextPayment.amount": s.NextPayment.Amount,
		"critical[0].spent": s.Budget.Critical[0].Spent, "critical[0].limit": s.Budget.Critical[0].Limit,
	} {
		if fmt.Sprint(p) != "<nil>" {
			t.Errorf("%s gizli modda gönderilmemeli: %v", name, p)
		}
	}
	if _, ok := raw["todayTotal"]; !ok || raw["todayTotal"] != nil {
		t.Errorf("todayTotal null olarak gelmeli: %v", raw["todayTotal"])
	}
	eq(t, "todayCount", s.TodayCount, shown.TodayCount)
	eq(t, "budget.progress", s.Budget.Progress, shown.Budget.Progress)
	eq(t, "budget.state", s.Budget.State, shown.Budget.State)
	eq(t, "critical.category", s.Budget.Critical[0].Category, shown.Budget.Critical[0].Category)
	eq(t, "nextPayment.title", s.NextPayment.Title, shown.NextPayment.Title)
	eq(t, "nextPayment.daysLeft", s.NextPayment.DaysLeft, shown.NextPayment.DaysLeft)
}

// Taban para birimi TRY olmayan kullanıcı ve döviz hareketi: özet yine financeView'la aynı kurlarla hesaplanır.
// financeView'un kurları değişirse (ör. profilin tabanına geçerse) widget.Handler da aynı kurlarla kurulmalı;
// bu test o zaman kırılır.
func TestSummaryMatchesFinanceViewForeignCurrency(t *testing.T) {
	f := newFixture(t)
	f.gql(t, `mutation { updateProfile(input: {baseCurrency: "USD"}) { profile { baseCurrency } } }`, nil)
	f.gql(t, `mutation($in: AccountFormInput!) { addAccount(input: $in) { profile { baseCurrency } } }`, map[string]any{"in": map[string]any{
		"id": "0A000000-0000-4000-8000-0000000000AA", "kind": "bank", "name": "Chase", "institution": "Chase",
		"balance": "1000.00", "currency": "USD"}})
	f.gql(t, `mutation($in: TransactionFormInput!) { addTransaction(input: $in) { profile { baseCurrency } } }`, map[string]any{"in": map[string]any{
		"id": "0B000000-0000-4000-8000-0000000000AA", "title": "Coffee", "amount": "25.50", "kind": "expense", "category": "food",
		"accountID": "0A000000-0000-4000-8000-0000000000AA", "date": now.Format(time.RFC3339), "currency": "USD"}})
	view := f.gql(t, dashboardQuery, nil)["financeView"].(map[string]any)
	d := view["dashboard"].(map[string]any)
	s, _ := f.summary(t)
	eq(t, "todayTotal", dec(s.TodayTotal), d["todayTotal"])
	eq(t, "todayCount", s.TodayCount, len(d["todayTransactionIDs"].([]any)))
	eq(t, "netWorth.value", dec(s.NetWorth.Value), d["netWorth"].(map[string]any)["value"])
	eq(t, "netWorth.changeThisMonth", dec(s.NetWorth.ChangeThisMonth), d["netWorth"].(map[string]any)["changeThisMonth"])
	if s.TodayCount != 1 || dec(s.TodayTotal) == "0.00" {
		t.Fatalf("döviz hareketi özete girmeli: %+v", s)
	}
}

// Verisi olmayan kullanıcı: sıfırlar, bütçe yok, ödeme yok; listeler null değil boş.
func TestSummaryEmpty(t *testing.T) {
	f := newFixture(t)
	s, raw := f.summary(t)
	eq(t, "todayTotal", dec(s.TodayTotal), "0.00")
	eq(t, "todayCount", s.TodayCount, 0)
	eq(t, "budget.count", s.Budget.Count, 0)
	eq(t, "budget.state", s.Budget.State, "normal")
	if s.NextPayment != nil || raw["nextPayment"] != nil {
		t.Errorf("ödeme yok: %v", s.NextPayment)
	}
	if c, ok := raw["budget"].(map[string]any)["critical"].([]any); !ok || len(c) != 0 {
		t.Errorf("critical boş liste olmalı: %v", raw["budget"])
	}
}

// spec/widget-summary.json iOS'la ortak sözleşmedir: örnek verinin özeti, tutarlar açık ve gizli; iOS WidgetSummary
// bu dosyayı çözer. Güncellemek için -update bayrağıyla çalıştır (go test ./internal/widget -update).
func TestSummarySpecFixture(t *testing.T) {
	f := newFixture(t)
	f.loadMockData(t)
	shown, _ := f.summary(t)
	f.gql(t, `mutation { updateProfile(input: {amountsHidden: true}) { profile { amountsHidden } } }`, nil)
	hidden, _ := f.summary(t)
	file := struct {
		About  string  `json:"about"`
		Shown  Summary `json:"shown"`
		Hidden Summary `json:"hidden"`
	}{
		About: "GET /v1/widget/summary yanıtı (api/internal/widget): spec/mock-data.json, 26 Eylül 2026 15:00 İstanbul. " +
			"shown: tutarlar açık; hidden: amountsHidden açık, tutarlar null. iOS WidgetSummary bu dosyayı çözer. " +
			"Üretim: api klasöründe go test ./internal/widget -update",
		Shown: shown, Hidden: hidden,
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(file); err != nil {
		t.Fatal(err)
	}
	path := specPath("widget-summary.json")
	if *update {
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("yazıldı: %s", path)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s yok: go test ./internal/widget -update", path)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("spec/widget-summary.json güncel değil: go test ./internal/widget -update")
	}
}
