package calc

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// GoalStatus birikim hedefinin hesaplanan değerleri.
type GoalStatus struct {
	GoalID string
	// Progress = min(1, Saved / Target); hedef ≤ 0 ise 0 (Goal.progress).
	Progress float64
	// Percent sohbet özetindeki progressPercent: hedef > 0 ise kesin ondalıkla
	// yarım yukarı, 0…100; hedef yoksa tamamlandıysa 100, değilse 0.
	Percent int
	// IsCompleted tamamlanma tarihi varsa ya da birikim ≥ hedef (Goal.isCompleted).
	IsCompleted bool
	// Remaining = max(Target − Saved, 0) (hedefe kalan).
	Remaining decimal.Decimal
	// MonthlyNeeded hedef tarihe kadar gereken aylık birikim; tarih yoksa ya da
	// hedef tamamlandıysa nil (Goal.monthlyNeeded).
	MonthlyNeeded *decimal.Decimal
	// MonthsLeft bugünden hedef tarihe tam ay sayısı, en az 1; tarih yoksa 0.
	MonthsLeft int
	// DeadlinePassed hedef tarihi bugünden önceyse true ("Tarih geçti").
	DeadlinePassed bool
}

// GoalProgress min(1, saved / target); hedef ≤ 0 ise 0.
func GoalProgress(g store.Goal) float64 {
	p := ratio(num(g.Saved), num(g.Target))
	if p > 1 {
		return 1
	}
	return p
}

// GoalIsCompleted tamamlanma tarihi varsa ya da birikim ≥ hedefse true.
func GoalIsCompleted(g store.Goal) bool {
	return g.CompletedAt != nil || num(g.Saved).Cmp(num(g.Target)) >= 0
}

// GoalMonthsLeft bugünden hedef tarihe tam ay sayısı, en az 1 (Calendar .month farkı).
func GoalMonthsLeft(deadline time.Time, clk Clock) int {
	months := clk.MonthsBetween(clk.Today(), deadline)
	if months < 1 {
		return 1
	}
	return months
}

// GoalMonthlyNeeded hedef tarihe kadar gereken aylık birikim: (hedef − birikim)
// / max(1, kalan tam ay), tam sayıya yarım yukarı (Goal.monthlyNeeded). Tarih
// yoksa ya da hedef tamamlandıysa false. Tarih geçtiyse ay 1 sayılır.
func GoalMonthlyNeeded(g store.Goal, clk Clock) (decimal.Decimal, bool) {
	if g.Deadline == nil || GoalIsCompleted(g) {
		return "", false
	}
	months := GoalMonthsLeft(*g.Deadline, clk)
	return wire(roundTo(quo(sub(num(g.Target), num(g.Saved)), fromInt(int64(months))), 0)), true
}

// GoalStatusOf hedefin hesaplanan değerleri.
func GoalStatusOf(g store.Goal, clk Clock) GoalStatus {
	target, saved := num(g.Target), num(g.Saved)
	completed := GoalIsCompleted(g)
	s := GoalStatus{
		GoalID:      g.ID,
		Progress:    GoalProgress(g),
		IsCompleted: completed,
		Remaining:   wire(maxNum(zero(), sub(target, saved))),
	}
	switch {
	case target.Sign() > 0:
		p := percentOf(saved, target)
		if p > 100 {
			p = 100
		}
		if p < 0 {
			p = 0
		}
		s.Percent = p
	case completed:
		s.Percent = 100
	}
	if g.Deadline != nil {
		s.MonthsLeft = GoalMonthsLeft(*g.Deadline, clk)
		s.DeadlinePassed = g.Deadline.Before(clk.Today())
		if v, ok := GoalMonthlyNeeded(g, clk); ok {
			s.MonthlyNeeded = &v
		}
	}
	return s
}

// GoalStatuses hedeflerin hesaplanan değerleri, girdi sırasıyla.
func GoalStatuses(goals []store.Goal, clk Clock) []GoalStatus {
	out := make([]GoalStatus, 0, len(goals))
	for _, g := range goals {
		out = append(out, GoalStatusOf(g, clk))
	}
	return out
}

// GoalTotals tamamlanmamış hedeflerin toplamı (AppStore.activeGoals, totalSaved, savedThisMonth).
type GoalTotals struct {
	ActiveCount    int
	CompletedCount int
	TotalSaved     decimal.Decimal
	SavedThisMonth decimal.Decimal
}

// GoalTotalsOf hedef toplamları.
func GoalTotalsOf(goals []store.Goal) GoalTotals {
	saved, month := zero(), zero()
	var t GoalTotals
	for _, g := range goals {
		if GoalIsCompleted(g) {
			t.CompletedCount++
			continue
		}
		t.ActiveCount++
		saved = add(saved, num(g.Saved))
		month = add(month, num(g.SavedThisMonth))
	}
	t.TotalSaved, t.SavedThisMonth = wire(saved), wire(month)
	return t
}

// AddMoneyToGoal hedefe para ekler (AppStore.addMoney): birikim ve bu ayki
// birikim artar; birikim ilk kez hedefe ulaşınca tamamlanma tarihi now olur.
// completedNow yalnızca hedef bu eklemeyle tamamlandıysa true. Hesaplar
// arasında para taşınmaz.
func AddMoneyToGoal(g store.Goal, amount decimal.Decimal, now time.Time) (updated store.Goal, completedNow bool) {
	wasDone := GoalIsCompleted(g)
	a := num(amount)
	g.Saved = wire(add(num(g.Saved), a))
	g.SavedThisMonth = wire(add(num(g.SavedThisMonth), a))
	if num(g.Saved).Cmp(num(g.Target)) >= 0 && g.CompletedAt == nil {
		t := now
		g.CompletedAt = &t
	}
	return g, !wasDone && GoalIsCompleted(g)
}
