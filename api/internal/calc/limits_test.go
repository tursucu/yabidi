package calc

import (
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Ücretsiz planın hedef sınırı: yalnızca tamamlanmamış hedefler sayılır (tamamlanma tarihi ya da birikim ≥ hedef).
func TestGoalLimit(t *testing.T) {
	done := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	active := store.Goal{ID: "A", Target: "1000.00", Saved: "200.00"}
	reached := store.Goal{ID: "B", Target: "500.00", Saved: "500.00"}
	completed := store.Goal{ID: "C", Target: "900.00", Saved: "100.00", CompletedAt: &done}
	for _, c := range []struct {
		goals   []store.Goal
		active  int
		reached bool
	}{
		{nil, 0, false},
		{[]store.Goal{reached, completed}, 0, false},
		{[]store.Goal{active}, 1, true},
		{[]store.Goal{active, reached, completed, {ID: "D", Target: "10.00", Saved: "0.00"}}, 2, true},
	} {
		if n := ActiveGoalCount(c.goals); n != c.active || GoalLimitReached(c.goals) != c.reached {
			t.Errorf("%d hedef: açık %d (beklenen %d), sınır %v", len(c.goals), n, c.active, GoalLimitReached(c.goals))
		}
		b := NewBook(store.FinanceState{Goals: c.goals}, refClock(), nil)
		if !b.CanAddGoal() {
			t.Errorf("%d hedef: Premium'da (FreePlan false) yeni hedef her zaman açılır", len(c.goals))
		}
		b.FreePlan = true
		if b.CanAddGoal() == c.reached {
			t.Errorf("%d hedef: ücretsiz planda CanAddGoal %v", len(c.goals), b.CanAddGoal())
		}
	}
}

// Ücretsiz planda plana tek borç giriyorsa plan açık; iki ve daha çok borçta plan hesaplanmaz (Debts, Overview).
// Arşivdeki ve kapanmış borç plana girmez, sayılmaz.
func TestDebtPlanLock(t *testing.T) {
	debt := func(id, kind string, balance decimal.Decimal, archived bool) store.Account {
		return store.Account{ID: id, Name: id, Kind: kind, Balance: balance, Currency: "TRY", IsArchived: archived,
			MonthlyInterestPercent: ptr(decimal.Decimal("4.25")), MinimumPayment: ptr(decimal.Decimal("500.00"))}
	}
	one := []store.Account{
		{ID: "BANK", Name: "Banka", Kind: AccountBank, Balance: "10000.00", Currency: "TRY"},
		debt("CARD", AccountCreditCard, "8000.00", false),
		debt("OLD", AccountLoan, "5000.00", true),      // arşivde
		debt("DONE", AccountCreditCard, "0.00", false), // kapandı
	}
	two := append(append([]store.Account{}, one...), debt("LOAN", AccountLoan, "12000.00", false))
	profile := store.FinanceProfile{DebtStrategy: string(Avalanche), DebtMonthlyBudget: "3000.00"}

	b := NewBook(store.FinanceState{Profile: profile, Accounts: one}, refClock(), nil)
	b.FreePlan = true
	if b.DebtPlanLocked() {
		t.Fatal("tek borçlu plan ücretsiz planda açık olmalı")
	}
	if d := b.Debts(); d.PlanLocked || d.Plan.Months == 0 || len(d.Plan.Order) != 1 {
		t.Fatalf("tek borç: %+v", d.Plan)
	}
	if o := b.Overview(); o.DebtPlanLocked || o.DebtPlan == nil {
		t.Fatal("tek borç: anlık görüntünün planı olmalı")
	}

	b = NewBook(store.FinanceState{Profile: profile, Accounts: two}, refClock(), nil)
	full := b.Debts()
	if b.DebtPlanLocked() || full.PlanLocked || len(full.Plan.Order) != 2 {
		t.Fatalf("Premium'da iki borcun planı: %+v", full.Plan)
	}
	b.FreePlan = true
	if !b.DebtPlanLocked() {
		t.Fatal("ücretsiz planda iki borç kilitli olmalı")
	}
	d := b.Debts()
	if !d.PlanLocked || d.Plan.Months != 0 || len(d.Plan.Order) != 0 || d.Avalanche.Months != 0 || d.Snowball.Months != 0 ||
		d.InterestDifference != "0.00" || d.QuickWinAccountID != "" {
		t.Fatalf("kilitli plan hesaplanmamalı: %+v", d)
	}
	// Borç listesi, toplamlar ve takvim ücretsiz; plan alanları boş, açık borçlar hesap sırasıyla.
	if d.LiabilitiesTotal != full.LiabilitiesTotal || d.MinimumTotal != full.MinimumTotal || len(d.Items) != len(full.Items) {
		t.Fatalf("liste ve toplamlar: %+v, %+v", d, full)
	}
	if d.Items[0].AccountID != "CARD" || d.Items[1].AccountID != "LOAN" {
		t.Fatalf("açık borçlar hesap sırasıyla: %s %s", d.Items[0].AccountID, d.Items[1].AccountID)
	}
	for _, s := range d.Items {
		if s.PlannedThisMonth != "0.00" || s.PayoffMonth != nil || s.PayoffDate != nil || s.Order != nil {
			t.Errorf("%s: plan alanları boş olmalı: %+v", s.AccountID, s)
		}
	}
	if o := b.Overview(); !o.DebtPlanLocked || o.DebtPlan != nil {
		t.Fatal("kilitli planda anlık görüntünün planı olmamalı")
	}
}
