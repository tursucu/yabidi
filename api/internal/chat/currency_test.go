package chat

import (
	"context"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/store"
)

// setBaseCurrency kullanıcının profilindeki taban para birimini değiştirir.
func setBaseCurrency(t *testing.T, e *env, code string) {
	t.Helper()
	if _, _, err := e.store.ApplyFinanceChanges(context.Background(), e.user.ID,
		store.FinanceChanges{Profile: &store.FinanceProfilePatch{BaseCurrency: &code}}, fixedNow); err != nil {
		t.Fatal(err)
	}
}

func near(t *testing.T, got, want string, tolerance float64) bool {
	t.Helper()
	g, err1 := strconv.ParseFloat(got, 64)
	w, err2 := strconv.ParseFloat(want, 64)
	return err1 == nil && err2 == nil && math.Abs(g-w) <= tolerance
}

// Toplamlar, anlık görüntü ve satır para birimleri kullanıcının taban para
// biriminde (profile.baseCurrency): TRY hesaplar USD kullanıcıda kendi
// birimini taşır, toplamlar telefondaki kurla (USD 46,20) çevrilir.
func TestSnapshotFollowsProfileBaseCurrency(t *testing.T) {
	e := newEnv(t)
	try := BuildSnapshot(e.book())
	setBaseCurrency(t, e, "USD")
	b := e.book()
	if b.Rates.Base() != "USD" {
		t.Fatalf("taban: %s", b.Rates.Base())
	}
	usd := BuildSnapshot(b)
	if try.Currency != "TRY" || usd.Currency != "USD" {
		t.Fatalf("para birimi: %s %s", try.Currency, usd.Currency)
	}
	for i, a := range usd.Accounts {
		if try.Accounts[i].Currency != "" || a.Currency != "TRY" || a.Balance != try.Accounts[i].Balance {
			t.Fatalf("hesap satırı kendi biriminde kalır: %+v / %+v", try.Accounts[i], a)
		}
	}
	// Hareket başına kuruşa yuvarlanır; toplam birkaç sent kayabilir.
	want := strconv.FormatFloat(mustFloat(t, try.Totals.MonthExpense)/46.20, 'f', 2, 64)
	if !near(t, usd.Totals.MonthExpense, want, 0.10) {
		t.Fatalf("bu ayki gider USD'ye çevrilmeli: %s (≈%s)", usd.Totals.MonthExpense, want)
	}
}

func mustFloat(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// Veri araçlarının sonucu da tabanın biriminde; başka birimdeki hareket kendi
// tutarını ve birimini taşır.
func TestDataToolsFollowProfileBaseCurrency(t *testing.T) {
	e := newEnv(t)
	setBaseCurrency(t, e, "USD")
	b := e.book()
	q := queryTransactions(b, queryInput{Text: "mahalle market", From: "2026-09-01", To: "2026-09-26"})
	if q.Currency != "USD" || q.Count != 7 {
		t.Fatalf("sorgu: %+v", q)
	}
	if r := q.Rows[0]; r.Currency != "TRY" || r.OriginalAmount != "642.50" || r.Amount != "13.91" {
		t.Fatalf("satır: %+v", r)
	}
	if sim := simulateDebtExtra(b, simulationInput{ExtraMonthly: "100.00"}); sim.Currency != "USD" {
		t.Fatalf("simülasyon: %+v", sim)
	}
}

// Modele giden anlık görüntü ve tutar belirteçleri aynı tabanla.
func TestHandlerSnapshotInBaseCurrency(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("You spent {{m:689.61}} this month.")))
	setBaseCurrency(t, e, "CAD")
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "spending?"}, "locale": "en-CA"})
	if res.text() != "You spent ⟪689.61|n|1|CAD⟫ this month." {
		t.Fatalf("metin: %q", res.text())
	}
	userText := aitest.AllText(aitest.Messages(e.ai.Requests()[0])[0])
	start, end := strings.Index(userText, "<finance_snapshot>\n"), strings.Index(userText, "\n</finance_snapshot>")
	if start < 0 || end < start {
		t.Fatalf("bağlam bloğu yok: %q", userText)
	}
	var snap Snapshot
	if err := json.Unmarshal([]byte(userText[start+len("<finance_snapshot>\n"):end]), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Currency != "CAD" {
		t.Fatalf("anlık görüntü CAD olmalı: %s", snap.Currency)
	}
}
