package chat

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/store"
)

func runQuery(t *testing.T, e *env, input string) queryResult {
	t.Helper()
	normalized, errs := toolByName["query_transactions"].normalize(json.RawMessage(input), vctx{Currency: "TRY", Locale: "tr-TR"})
	if errs != nil {
		t.Fatal(errs)
	}
	raw, _ := json.Marshal(normalized)
	result, card := runDataTool(e.book(), "query_transactions", raw)
	if card != nil {
		t.Fatal("hareket sorgusunun kartı yok")
	}
	var out queryResult
	if err := json.Unmarshal([]byte(result), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Örnek veride Mahalle Market: 7 hareket, 1.940 ₺ (fikstürdeki en çok harcanan yerlerle aynı).
func TestQueryTransactionsRows(t *testing.T) {
	e := newEnv(t)
	q := runQuery(t, e, `{"text":"mahalle market","from":"2026-09-01","to":"2026-09-26"}`)
	if q.Count != 7 || q.ExpenseTotal != "1940.00" || q.IncomeTotal != "0.00" || q.TransferTotal != "" || q.GroupBy != "none" ||
		len(q.Rows) != 7 || q.Truncated {
		t.Fatalf("sorgu: %+v", q)
	}
	if r := q.Rows[0]; r.Date != "2026-09-26" || r.Amount != "642.50" || r.Title != "Mahalle Market" || r.Kind != "expense" || r.CategoryKey != "market" {
		t.Fatalf("en yeni satır önce: %+v", r)
	}
	if r := q.Rows[6]; r.Date != "2026-09-02" || r.Amount != "95.40" {
		t.Fatalf("en eski satır sonda: %+v", r)
	}
	// Limit satırları keser, toplamlar hepsinindir; tutar aralığı taban para biriminde.
	q = runQuery(t, e, `{"text":"MAHALLE","limit":2,"minAmount":"90","maxAmount":"700"}`)
	if q.Count != 4 || len(q.Rows) != 2 || !q.Truncated || q.ExpenseTotal != "959.10" {
		t.Fatalf("limit ve aralık: %+v", q)
	}
	// Gelir ve transfer: tür süzgeci ve not içinde arama.
	q = runQuery(t, e, `{"kind":"income"}`)
	if q.Count != 1 || q.IncomeTotal != "42500.00" || q.ExpenseTotal != "0.00" {
		t.Fatalf("gelir: %+v", q)
	}
	q = runQuery(t, e, `{"kind":"transfer","from":"2026-09-12","to":"2026-09-12"}`)
	if q.Count != 1 || q.TransferTotal != "3000.00" || q.Rows[0].Title != "Garanti Bonus ödemesi" {
		t.Fatalf("transfer: %+v", q)
	}
	q = runQuery(t, e, `{"text":"haftalık alışveriş"}`)
	if q.Count != 1 || q.Rows[0].Amount != "642.50" {
		t.Fatalf("not içinde arama: %+v", q)
	}
}

func TestQueryTransactionsGroups(t *testing.T) {
	e := newEnv(t)
	// Eylül giderleri kategoriye göre: bütçelerin harcamasıyla aynı sıra ve tutar.
	q := runQuery(t, e, `{"kind":"expense","from":"2026-09-01","to":"2026-09-30","groupBy":"category"}`)
	want := []string{"home 12500.00", "market 4210.00", "bills 3120.00", "shopping 3040.00", "food 2460.00", "other 2230.00",
		"entertainment 1720.00", "transport 1450.00", "health 1130.40"}
	var got []string
	for _, g := range q.Groups {
		got = append(got, g.Key+" "+g.Expense)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") || q.ExpenseTotal != "31860.40" || len(q.Rows) != 0 {
		t.Fatalf("kategoriler: %v", got)
	}
	q = runQuery(t, e, `{"kind":"expense","groupBy":"merchant","limit":3}`)
	if len(q.Groups) != 3 || !q.Truncated || q.Groups[0].Key != "Kira" || q.Groups[1].Key != "Mahalle Market" || q.Groups[1].Count != 7 {
		t.Fatalf("yerler: %+v", q.Groups)
	}
	q = runQuery(t, e, `{"groupBy":"week","from":"2026-09-14","to":"2026-09-27"}`)
	if len(q.Groups) != 2 || q.Groups[0].Key != "2026-09-14" || q.Groups[0].Expense != "4347.80" ||
		q.Groups[1].Key != "2026-09-21" || q.Groups[1].Expense != "6483.90" || q.Groups[1].Income != "42500.00" {
		t.Fatalf("haftalar (fikstürdeki haftalarla aynı): %+v", q.Groups)
	}
	q = runQuery(t, e, `{"groupBy":"day","limit":2}`)
	if len(q.Groups) != 2 || q.Groups[0].Key != "2026-09-25" || q.Groups[1].Key != "2026-09-26" || !q.Truncated {
		t.Fatalf("günler: en yeni iki gün, eskiden yeniye: %+v", q.Groups)
	}
	q = runQuery(t, e, `{"groupBy":"month"}`)
	if len(q.Groups) != 1 || q.Groups[0].Key != "2026-09" || q.Groups[0].Transfer != "5000.00" || q.Groups[0].Count != 42 {
		t.Fatalf("ay: %+v", q.Groups)
	}
}

func TestSimulateDebtExtraNoDebts(t *testing.T) {
	e := newEnv(t)
	empty := calc.NewBook(store.FinanceState{Profile: store.FinanceProfilePatch{}.Resolve("")}, e.book().Clock, nil)
	result, card := runDataTool(empty, "simulate_debt_extra", json.RawMessage(`{"extraMonthly":"1000.00","currency":"TRY"}`))
	if card != nil || !strings.Contains(result, `"status":"no_debts"`) {
		t.Fatalf("borç yok: %s", result)
	}
	if result, _ := runDataTool(nil, "query_transactions", json.RawMessage(`{}`)); result != resultNoData {
		t.Fatalf("veri yok: %s", result)
	}
}

// Kayıtlı borç bütçesi asgari ödemelere yetmezse plan uygulanamaz: ay ve tarih yazılmaz.
func TestSimulateDebtExtraInfeasible(t *testing.T) {
	e := newEnv(t)
	b := e.book()
	b.State.Profile.DebtMonthlyBudget = "0"
	sim := simulateDebtExtra(b, simulationInput{ExtraMonthly: "1000.00"})
	if sim.Current.IsFeasible || sim.Current.Months != nil || sim.Current.DebtFreeDate != "" || sim.MonthsSaved != nil ||
		sim.Proposed.IsFeasible || sim.Proposed.MonthlyBudget != "1000.00" {
		t.Fatalf("uygulanamayan plan: %+v %+v", sim.Current, sim.Proposed)
	}
	sim = simulateDebtExtra(b, simulationInput{ExtraMonthly: "9000.00", Strategy: "snowball"})
	if sim.Strategy != "snowball" || sim.Current.IsFeasible || !sim.Proposed.IsFeasible || sim.Proposed.Months == nil {
		t.Fatalf("kartopu, yalnızca ek ödemeyle: %+v", sim)
	}
}

// Hareket sorgusu uçtan uca: sonuç aynı istekte modele gider, istemciye olay gitmez.
func TestQueryTransactionsThroughHandler(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_q", "query_transactions", `{"text":"Mahalle Market"}`)),
		aitest.Message("end_turn", aitest.Text("Mahalle Market'e {{m:1940}} verdin.")),
	)
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Mahalle Market'e ne kadar verdim?"}})
	if len(res.ofType(EventTool)) != 0 || len(res.ofType(EventToolRequest)) != 0 || res.text() != "Mahalle Market'e ⟪1940|n|0⟫ verdin." {
		t.Fatalf("olaylar: %v", res.events)
	}
	msgs := aitest.Messages(e.ai.Requests()[1])
	c, _ := json.Marshal(aitest.Blocks(msgs[len(msgs)-1])[0]["content"])
	if !strings.Contains(string(c), `\"expenseTotal\":\"1940.00\"`) || !strings.Contains(string(c), `\"count\":7`) {
		t.Fatalf("sonuç: %s", c)
	}
}
