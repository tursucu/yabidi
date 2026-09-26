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
	// MonthsLeft bugünden hedef tarihe tam ay sayısı, en az 1; tarih yoksa ya
	// da hedef tamamlandıysa nil.
	MonthsLeft *int
	// DeadlinePassed hedef tarihi bugünden önce ve hedef tamamlanmadıysa true
	// ("Tarih geçti").
	DeadlinePassed bool
	// SavedThisMonth bu ay eklenen (kayıttaki değer).
	SavedThisMonth decimal.Decimal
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
		GoalID:         g.ID,
		Progress:       GoalProgress(g),
		IsCompleted:    completed,
		Remaining:      wire(maxNum(zero(), sub(target, saved))),
		SavedThisMonth: Canonical(g.SavedThisMonth),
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
	if g.Deadline != nil && !completed {
		m := GoalMonthsLeft(*g.Deadline, clk)
		s.MonthsLeft = &m
		s.DeadlinePassed = g.Deadline.Before(clk.Today())
		if v, ok := GoalMonthlyNeeded(g, clk); ok {
			s.MonthlyNeeded = &v
		}
	}
	return s
}

// RemoveMoneyFromGoal hedefe eklenen parayı geri alır: birikim ve bu ayki
// birikim azalır (bu ayki 0'ın altına inmez); birikim hedefin altına düşerse
// tamamlanma tarihi silinir. (iOS geri almada tarihi silmiyordu; sunucu
// tutarlı olsun diye siler.)
func RemoveMoneyFromGoal(g store.Goal, amount decimal.Decimal) store.Goal {
	a := num(amount)
	g.Saved = wire(sub(num(g.Saved), a))
	g.SavedThisMonth = wire(maxNum(zero(), sub(num(g.SavedThisMonth), a)))
	if num(g.Saved).Cmp(num(g.Target)) < 0 {
		g.CompletedAt = nil
	}
	return g
}

// GoalPreview yeni hedef formunun önizlemesi (NewGoalView): kalan tam ay (en
// az 1) ve aylık gereken birikim (tam liraya yarım yukarı). Tarih yoksa ikisi
// de nil; hedef tutarı zaten birikmişse aylık nil.
type GoalPreview struct {
	Months        *int
	MonthlyNeeded *decimal.Decimal
}

// PreviewGoal hedef, birikim ve tarihle önizleme.
func PreviewGoal(target, saved decimal.Decimal, deadline *time.Time, clk Clock) GoalPreview {
	if deadline == nil {
		return GoalPreview{}
	}
	m := GoalMonthsLeft(*deadline, clk)
	p := GoalPreview{Months: &m}
	if v, ok := GoalMonthlyNeeded(store.Goal{Target: target, Saved: saved, Deadline: deadline}, clk); ok {
		p.MonthlyNeeded = &v
	}
	return p
}

// GoalsOverview Hedefler ekranının rakamları.
type GoalsOverview struct {
	// Items hedefler, girdi sırasıyla.
	Items          []GoalStatus
	TotalSaved     decimal.Decimal
	SavedThisMonth decimal.Decimal
	ActiveCount    int
	CompletedCount int
	// NextGoalID tamamlanmamış hedeflerden ilerlemesi en yüksek olan (kutlama
	// ekranındaki "sıradaki"; eşitse en yeni). Yoksa boş.
	NextGoalID string
}

// GoalsOverviewOf hedeflerin görünümü. goals depo sırasıyla (en eski önce);
// "sıradaki" iOS'taki gibi en yeniden eskiye bakılarak seçilir.
func GoalsOverviewOf(goals []store.Goal, clk Clock) GoalsOverview {
	t := GoalTotalsOf(goals)
	o := GoalsOverview{Items: GoalStatuses(goals, clk), TotalSaved: t.TotalSaved, SavedThisMonth: t.SavedThisMonth,
		ActiveCount: t.ActiveCount, CompletedCount: t.CompletedCount}
	best := -1.0
	for i := len(goals) - 1; i >= 0; i-- {
		g := goals[i]
		if GoalIsCompleted(g) {
			continue
		}
		if p := GoalProgress(g); o.NextGoalID == "" || best < p {
			best, o.NextGoalID = p, g.ID
		}
	}
	return o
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
