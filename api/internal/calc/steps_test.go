package calc

import (
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

func TestStepsFor(t *testing.T) {
	try := Steps{Unit: "10.00", DebtBudget: "500.00", DebtBudgetMax: "100000.00", Suggestion: "500.00", OverBudget: "250.00",
		Preset: "5000.00", DefaultBudget: "50.00", Rescale: "10.00", Average: "100.00"}
	usd := Steps{Unit: "1.00", DebtBudget: "50.00", DebtBudgetMax: "10000.00", Suggestion: "50.00", OverBudget: "25.00",
		Preset: "500.00", DefaultBudget: "5.00", Rescale: "1.00", Average: "10.00"}
	for currency, want := range map[string]Steps{"TRY": try, "": try, "USD": usd, "usd": usd, "CAD": usd, "EUR": usd, "GBP": usd} {
		if got := StepsFor(currency, nil); got != want {
			t.Errorf("%q: %+v, beklenen %+v", currency, got, want)
		}
	}
	// Diğer para birimleri kurla: 1 USD'nin karşılığı 1, 2, 5 × 10ⁿ'e (logaritmik en yakın).
	rates := NewRates(map[string]decimal.Decimal{"USD": "46.20", "SEK": "4.36", "PLN": "11.60", "HUF": "0.1283", "CZK": "1.90",
		"JPY": "0.3100", "KWD": "150.00"})
	for currency, want := range map[string]string{"SEK": "10.00", "PLN": "5.00", "HUF": "500.00", "CZK": "20.00", "JPY": "200.00",
		"KWD": "1.00", "NOK": "1.00"} {
		if got := StepsFor(currency, rates).Unit; string(got) != want {
			t.Errorf("%s birimi %s, beklenen %s", currency, got, want)
		}
	}
	if got := StepsFor("HUF", rates.In("HUF")).DebtBudget; got != "25000.00" {
		t.Errorf("HUF borç adımı %s", got)
	}
}

func TestStepsInCalculations(t *testing.T) {
	usd := StepsFor("USD", nil)
	debts := []DebtInput{{MinimumPayment: "43.93"}, {MinimumPayment: "93.52"}, {MinimumPayment: "483.28"}}
	if lo, hi, step := DebtBudgetRange(debts, usd); lo != "650.00" || hi != "10000.00" || step != "50.00" {
		t.Errorf("USD borç bütçesi %s %s %s", lo, hi, step)
	}
	if lo, hi, step := DebtBudgetRange(nil, usd); lo != "50.00" || hi != "10000.00" || step != "50.00" {
		t.Errorf("USD borçsuz %s %s %s", lo, hi, step)
	}
	if lo, hi, step := DebtBudgetRange(debts, tryStep); lo != "1000.00" || hi != "100000.00" || step != "500.00" {
		t.Errorf("TRY borç bütçesi %s %s %s", lo, hi, step)
	}

	// Varsayılan bütçeler 5 $'a yuvarlanır (TRY 50 ₺).
	got := DefaultBudgets("4000", usd)
	want := map[string]string{CategoryHome: "1200.00", CategoryMarket: "720.00", CategoryFood: "400.00", CategoryBills: "400.00",
		CategoryTransport: "320.00", CategoryShopping: "320.00", CategoryEntertainment: "200.00", CategoryHealth: "160.00",
		CategoryOther: "160.00", CategoryEducation: "120.00"}
	if len(got) != len(want) {
		t.Fatalf("varsayılan bütçeler %+v", got)
	}
	for _, l := range got {
		if want[l.Category] != string(l.Limit) {
			t.Errorf("%s: %s, beklenen %s", l.Category, l.Limit, want[l.Category])
		}
	}
	scaled := RescaleBudgets([]store.Budget{{Category: CategoryHome, Limit: "1200"}, {Category: CategoryFood, Limit: "400"}}, "2000", usd)
	if len(scaled) != 2 || scaled[0].Limit != "1500.00" || scaled[1].Limit != "500.00" {
		t.Errorf("ölçekleme %+v", scaled)
	}

	// Aşılan bütçenin önerisi 25 $'a, kurulumun hazır tutarları 500 $'a göre.
	clk := NewClock(time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC), time.UTC)
	txs := []store.Transaction{{Kind: KindExpense, Category: CategoryFood, Amount: "512.35", Currency: "USD", Date: clk.Date(2026, 9, 20, 12, 0)}}
	budgets := []store.Budget{{ID: "B1", Category: CategoryFood, Limit: "500"}, {ID: "B2", Category: CategoryHome, Limit: "3250"}}
	rates := PhoneRates().In("USD")
	st, _ := BudgetStatuses(budgets, txs, clk.CurrentMonth(), clk, rates)
	if st[0].SuggestedLimit == nil || *st[0].SuggestedLimit != "525.00" {
		t.Errorf("aşım önerisi %v", st[0].SuggestedLimit)
	}
	start := NewBook(store.FinanceState{Budgets: budgets, Transactions: txs}, clk, rates).BudgetStart()
	if start.SuggestedTotal != "3750.00" || len(start.Presets) != 3 || start.Presets[0] != "3000.00" || start.Presets[1] != "3500.00" ||
		start.Presets[2] != "3750.00" {
		t.Errorf("hazır tutarlar %+v", start)
	}
	// TRY'de aynı toplam 5.000'e göre: 3.750 tek seçenek.
	trStart := NewBook(store.FinanceState{Budgets: budgets}, clk, nil).BudgetStart()
	if len(trStart.Presets) != 1 || trStart.Presets[0] != "3750.00" {
		t.Errorf("TRY hazır tutarlar %+v", trStart.Presets)
	}
}
