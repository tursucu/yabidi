// Package demoexport örnek veri modunun görünümlerini (spec/mock-view*.json)
// gerçek sunucudan üretir. Her pazarın seti ayrıdır (Sets): Türkiye
// (spec/mock-data.json → spec/mock-view.json, varsayılan), ABD
// (spec/mock-data.us.json → spec/mock-view.us.json) ve Kanada
// (spec/mock-data.ca.json → spec/mock-view.ca.json). Veri bellek deposuna
// yazılır, saat setin saat diliminde 26 Eylül 2026 12:00'ye sabitlenir, toplamlar
// setin para biriminde hesaplanır (calc.Rates.In), görünüm örnek modun sabit
// serileriyle (calc.DemoFixedFor) kurulur ve uygulamanın financeView sorgusu
// GraphQL üzerinden çalıştırılır. Dosya böylece gerçek uygulamanın alacağı
// yanıtın kendisidir; telefon örnek modda yalnızca bunu gösterir.
//
// Üretmek için: cd api && go test ./internal/calc/demoexport -update
package demoexport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Set bir pazarın örnek verisi ve üretilen görünüm dosyası.
type Set struct {
	// Market kısa ad: "tr", "us", "ca" (calc.DemoFixedFor, iOS DemoMarket).
	Market string
	// Data örnek veri, View üretilen görünüm (spec/ altındaki dosya adları).
	Data, View string
	// About görünüm dosyasının açıklaması.
	About string
	// DebtExtras borç planı önizlemelerinin "ayda X fazla" tutarları (asistanın simülasyon kartı).
	DebtExtras []string
}

// Sets örnek setler. Saat dilimi, para birimi, kullanıcı adı ve borç bütçesi
// veri dosyasından gelir (timeZone, profile.baseCurrency, userName, profile).
func Sets() []Set {
	return []Set{
		{Market: "tr", Data: "mock-data.json", View: "mock-view.json", About: aboutTR,
			DebtExtras: []string{"500.00", "1000.00", "2000.00"}},
		{Market: "us", Data: "mock-data.us.json", View: "mock-view.us.json", About: aboutFor("ABD", "mock-data.us.json", "America/New_York", "USD"),
			DebtExtras: []string{"250.00", "500.00", "1000.00"}},
		{Market: "ca", Data: "mock-data.ca.json", View: "mock-view.ca.json", About: aboutFor("Kanada", "mock-data.ca.json", "America/Toronto", "CAD"),
			DebtExtras: []string{"250.00", "500.00", "1000.00"}},
	}
}

// aboutTR Türkiye görünümünün açıklaması (dosya birebir korunur).
const aboutTR = "Örnek veri modunun görünümü: uygulamanın financeView sorgusunun yanıtı (spec/mock-data.json, 26 Eylül 2026, Europe/Istanbul) ve örnek sayfaların önizlemeleri. Telefon bu değerleri yalnızca gösterir."

func aboutFor(country, data, zone, currency string) string {
	return fmt.Sprintf("%s örnek veri modunun görünümü: uygulamanın financeView sorgusunun yanıtı (spec/%s, 26 Eylül 2026, %s; toplamlar %s) ve örnek sayfaların önizlemeleri. Telefon bu değerleri yalnızca gösterir.",
		country, data, zone, currency)
}

// Now örnek verinin anı: 26 Eylül 2026 Cumartesi 12:00, setin saat diliminde.
func Now(loc *time.Location) time.Time { return time.Date(2026, 9, 26, 12, 0, 0, 0, loc) }

// Önizlemelerin hesapları (ios/scripts/snap.sh ile aynı kimlikler): ödeme sayfası
// 0A…05 kartının tamamını ilk banka hesabından öder.
const paymentDebtID = "0A000000-0000-0000-0000-000000000005"

// Örnek sayfaların önizlemeleri (uygulamanın örnek modda gösterdiği ödeme ve hareket formları).
const (
	paymentPreviewQuery = `query PaymentPreview($debtID: ID!, $amount: Decimal!, $fromAccountID: ID) {
  paymentPreview(debtID: $debtID, amount: $amount, fromAccountID: $fromAccountID) {
    debtRemaining closesDebt sourceRemaining insufficientFunds
  }
}`
	transactionPreviewQuery = `query TransactionPreview($input: TransactionPreviewInput!) {
  transactionPreview(input: $input) { installments installmentAmount approxTRY fxRate statementMonth }
}`
	// Asistanın "Borçlarıma X fazla ayırsam?" kartı: profildeki yöntem ve bütçe + X.
	debtPlanQuery = `query DebtPlan($extraMonthly: Decimal) {
  debtPlan(extraMonthly: $extraMonthly) {
    strategy monthlyBudget months debtFreeDate totalInterest isFeasible order
    payoffs { accountID month date } firstMonthPayments { accountID amount } cumulativeInterest totalBalance
  }
}`
	syncMutation = `mutation($c: FinanceChanges!) { syncFinance(changes: $c) { upserted } }`
)

var entityLists = [][2]string{
	{"accounts", "upsertAccounts"}, {"transactions", "upsertTransactions"}, {"budgets", "upsertBudgets"},
	{"goals", "upsertGoals"}, {"recurring", "upsertRecurring"}, {"notifications", "upsertNotifications"},
}

// Build setin görünümünü üretir: mockData setin veri dosyası, viewQuery
// uygulamanın financeView belgesi (ios FinanceDocuments.financeViewQuery).
// Sonuç {"about", "financeView", "previews"} biçimindedir.
func Build(set Set, mockData []byte, viewQuery string) (map[string]any, error) {
	var fx map[string]any
	if err := json.Unmarshal(mockData, &fx); err != nil {
		return nil, fmt.Errorf("%s: %w", set.Data, err)
	}
	profile, _ := fx["profile"].(map[string]any)
	zone, _ := fx["timeZone"].(string)
	currency, _ := profile["baseCurrency"].(string)
	userName, _ := fx["userName"].(string)
	loc, err := time.LoadLocation(zone)
	if err != nil || currency == "" || userName == "" {
		return nil, fmt.Errorf("%s: timeZone %q, profile.baseCurrency %q, userName %q", set.Data, zone, currency, userName)
	}
	now := Now(loc)
	clk := calc.NewClock(now, loc)
	fixed := calc.DemoFixedFor(set.Market, clk)
	if fixed == nil {
		return nil, fmt.Errorf("%s: sabit seri yok (calc.DemoFixedFor)", set.Market)
	}
	st := memstore.New()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderDev, "demo", store.Profile{DisplayName: userName}, now)
	if err != nil {
		return nil, err
	}
	// Toplamlar setin para biriminde (gerçek sunucu kullanıcının profile.baseCurrency'siyle aynısını yapar).
	// Örnek görünüm her özelliği gösterir (ekran görüntüleri): ücretsiz planın sınırları uygulanmaz.
	resolver := &graph.Resolver{Store: st, Now: func() time.Time { return now }, DemoFixed: fixed, Rates: calc.PhoneRates().In(currency),
		AllFeatures: true}
	h := graph.NewHandler(resolver, false)
	run := func(q string, vars map[string]any) (map[string]any, error) {
		body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
		req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: u.ID}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out struct {
			Data   map[string]any `json:"data"`
			Errors []any          `json:"errors"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			return nil, fmt.Errorf("yanıt çözülemedi: %d %s", rec.Code, rec.Body)
		}
		if len(out.Errors) > 0 {
			return nil, fmt.Errorf("graphql: %v", out.Errors)
		}
		return out.Data, nil
	}

	// Kayıtlar olduğu gibi; profil örnek modun ayarlarıyla (AppStore(mode: .demo)).
	changes := map[string]any{}
	for _, l := range entityLists {
		changes[l[1]] = fx[l[0]]
	}
	changes["profile"] = map[string]any{
		"userName": userName, "onboarded": true, "debtStrategy": profile["debtStrategy"],
		"debtMonthlyBudget": profile["debtMonthlyBudget"], "timeZone": zone, "baseCurrency": currency,
	}
	if _, err := run(syncMutation, map[string]any{"c": changes}); err != nil {
		return nil, fmt.Errorf("syncFinance: %w", err)
	}
	// Sohbet kotası sunucunun sayacıdır (istemci yazamaz); örnek modun değeri depoya doğrudan.
	used := 7
	if v, ok := profile["aiMessagesUsed"].(float64); ok {
		used = int(v)
	}
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{AIMessagesUsed: &used}}, now); err != nil {
		return nil, fmt.Errorf("aiMessagesUsed: %w", err)
	}

	view, err := run(viewQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("financeView: %w", err)
	}
	fv, _ := view["financeView"].(map[string]any)
	// Ödeme sayfası: kartın tamamı, ilk banka hesabından (PaymentView'un varsayılanı).
	debtBalance, source := "", ""
	for _, a := range list(fv["accounts"]) {
		if a["id"] == paymentDebtID {
			debtBalance, _ = a["balance"].(string)
		}
		if source == "" && a["kind"] == "bank" {
			source, _ = a["id"].(string)
		}
	}
	if debtBalance == "" || source == "" {
		return nil, fmt.Errorf("%s: ödeme önizlemesi için %s kartı ya da banka hesabı yok", set.Data, paymentDebtID)
	}
	payment := map[string]any{"debtID": paymentDebtID, "amount": debtBalance, "fromAccountID": source}
	pp, err := run(paymentPreviewQuery, payment)
	if err != nil {
		return nil, fmt.Errorf("paymentPreview: %w", err)
	}
	// Hareket formu: en son giderin hesabı (AddRules.defaultAccount), bugün 09:41, setin para birimi.
	account, err := latestExpenseAccount(list(fv["transactions"]))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", set.Data, err)
	}
	input := map[string]any{"kind": "expense", "amount": "0.00", "accountID": account,
		"date": clk.Date(2026, time.September, 26, 9, 41).Format(time.RFC3339), "installments": 1, "currency": currency}
	tp, err := run(transactionPreviewQuery, map[string]any{"input": input})
	if err != nil {
		return nil, fmt.Errorf("transactionPreview: %w", err)
	}
	payment["result"] = pp["paymentPreview"]
	var plans []any
	for _, extra := range set.DebtExtras {
		dp, err := run(debtPlanQuery, map[string]any{"extraMonthly": extra})
		if err != nil {
			return nil, fmt.Errorf("debtPlan(%s): %w", extra, err)
		}
		plans = append(plans, map[string]any{"extraMonthly": extra, "result": dp["debtPlan"]})
	}
	return map[string]any{
		"about":       set.About,
		"financeView": view["financeView"],
		"previews": map[string]any{
			"payment":     []any{payment},
			"transaction": []any{map[string]any{"input": input, "result": tp["transactionPreview"]}},
			"debtPlan":    plans,
		},
	}, nil
}

// latestExpenseAccount en son giderin hesabı (tarih eşitse listedeki ilk).
func latestExpenseAccount(txs []map[string]any) (string, error) {
	var best time.Time
	account := ""
	for _, tx := range txs {
		id, _ := tx["accountID"].(string)
		if tx["kind"] != "expense" || id == "" {
			continue
		}
		date, err := time.Parse(time.RFC3339Nano, fmt.Sprint(tx["date"]))
		if err != nil {
			return "", fmt.Errorf("hareket tarihi: %w", err)
		}
		if account == "" || date.After(best) {
			best, account = date, id
		}
	}
	if account == "" {
		return "", fmt.Errorf("gider yok")
	}
	return account, nil
}

func list(v any) []map[string]any {
	items, _ := v.([]any)
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// Encode spec dosyalarının yazımı: sıralı anahtarlar, 2 boşluk girinti; U+00A0,
// U+202F ve U+2212 kaçışlı (spec/README.md).
func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	text := buf.String()
	for _, r := range []struct{ char, escape string }{{"\u00a0", `\u00a0`}, {"\u202f", `\u202f`}, {"\u2212", `\u2212`}} {
		text = strings.ReplaceAll(text, r.char, r.escape)
	}
	return []byte(text), nil
}
