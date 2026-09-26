// Package demoexport örnek veri modunun görünümünü (spec/mock-view.json)
// gerçek sunucudan üretir: spec/mock-data.json bellek deposuna yazılır, saat
// 26 Eylül 2026 12:00'ye (Europe/Istanbul) sabitlenir, görünüm örnek modun
// sabit serileriyle (calc.DemoFixed) kurulur ve uygulamanın financeView
// sorgusu GraphQL üzerinden çalıştırılır. Dosya böylece gerçek uygulamanın
// alacağı yanıtın kendisidir; telefon örnek modda yalnızca bunu gösterir.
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

// About dosyanın açıklaması.
const About = "Örnek veri modunun görünümü: uygulamanın financeView sorgusunun yanıtı (spec/mock-data.json, 26 Eylül 2026, Europe/Istanbul) ve örnek sayfaların önizlemeleri. Telefon bu değerleri yalnızca gösterir."

// Now örnek verinin anı: 26 Eylül 2026 Cumartesi 12:00, İstanbul.
func Now() time.Time { return time.Date(2026, 9, 26, 12, 0, 0, 0, calc.Istanbul()) }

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
	// Asistanın "Borçlarıma X ₺ fazla ayırsam?" kartı: profildeki yöntem ve bütçe + X.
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

// Build örnek görünümü üretir: mockData spec/mock-data.json, viewQuery
// uygulamanın financeView belgesi (ios FinanceDocuments.financeViewQuery).
// Sonuç {"about", "financeView", "previews"} biçimindedir.
func Build(mockData []byte, viewQuery string) (map[string]any, error) {
	var fx map[string]any
	if err := json.Unmarshal(mockData, &fx); err != nil {
		return nil, fmt.Errorf("mock-data: %w", err)
	}
	now := Now()
	clk := calc.NewClock(now, calc.Istanbul())
	st := memstore.New()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderDev, "demo", store.Profile{DisplayName: "Ayşe"}, now)
	if err != nil {
		return nil, err
	}
	h := graph.NewHandler(&graph.Resolver{Store: st, Now: func() time.Time { return now }, DemoFixed: calc.DemoFixed(clk)}, false)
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
		"userName": fx["userName"], "onboarded": true, "debtStrategy": "avalanche",
		"debtMonthlyBudget": "7500.00",
	}
	if _, err := run(syncMutation, map[string]any{"c": changes}); err != nil {
		return nil, fmt.Errorf("syncFinance: %w", err)
	}
	// Sohbet kotası sunucunun sayacıdır (istemci yazamaz); örnek modun 7'si depoya doğrudan.
	used := 7
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{AIMessagesUsed: &used}}, now); err != nil {
		return nil, fmt.Errorf("aiMessagesUsed: %w", err)
	}

	view, err := run(viewQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("financeView: %w", err)
	}
	payment := map[string]any{"debtID": "0A000000-0000-0000-0000-000000000005", "amount": "8742.30",
		"fromAccountID": "0A000000-0000-0000-0000-000000000001"}
	pp, err := run(paymentPreviewQuery, payment)
	if err != nil {
		return nil, fmt.Errorf("paymentPreview: %w", err)
	}
	input := map[string]any{"kind": "expense", "amount": "0.00", "accountID": "0A000000-0000-0000-0000-000000000005",
		"date": "2026-09-26T09:41:00+03:00", "installments": 1, "currency": "TRY"}
	tp, err := run(transactionPreviewQuery, map[string]any{"input": input})
	if err != nil {
		return nil, fmt.Errorf("transactionPreview: %w", err)
	}
	payment["result"] = pp["paymentPreview"]
	var plans []any
	for _, extra := range []string{"500.00", "1000.00", "2000.00"} {
		dp, err := run(debtPlanQuery, map[string]any{"extraMonthly": extra})
		if err != nil {
			return nil, fmt.Errorf("debtPlan(%s): %w", extra, err)
		}
		plans = append(plans, map[string]any{"extraMonthly": extra, "result": dp["debtPlan"]})
	}
	return map[string]any{
		"about":       About,
		"financeView": view["financeView"],
		"previews": map[string]any{
			"payment":     []any{payment},
			"transaction": []any{map[string]any{"input": input, "result": tp["transactionPreview"]}},
			"debtPlan":    plans,
		},
	}, nil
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
	for _, r := range []struct{ char, escape string }{{" ", ` `}, {" ", ` `}, {"−", `−`}} {
		text = strings.ReplaceAll(text, r.char, r.escape)
	}
	return []byte(text), nil
}
