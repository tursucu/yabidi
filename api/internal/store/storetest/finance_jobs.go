package storetest

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// runJobs zamanlı işlerin ve sohbet kotasının hedefli yazmalarını iki
// uygulamada da dener (store.Jobs).
func runJobs(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("IsSohbetSayaci", func(t *testing.T) { testJobsAIMessages(t, newStore(t)) })
	t.Run("IsSohbetSayaciSifirlama", func(t *testing.T) { testJobsAIReset(t, newStore(t)) })
	t.Run("IsHedefAyBasi", func(t *testing.T) { testJobsGoals(t, newStore(t)) })
	t.Run("IsNetDegerKaydi", func(t *testing.T) { testJobsNetWorth(t, newStore(t)) })
	t.Run("IsTekrarlayanTaban", func(t *testing.T) { testJobsRecurringRebase(t, newStore(t)) })
}

func incAI(t *testing.T, s store.Store, userID store.ID, month string, limit int) (int, bool) {
	t.Helper()
	used, ok, err := s.IncrementAIMessages(context.Background(), userID, month, limit, t0)
	if err != nil {
		t.Fatal(err)
	}
	return used, ok
}

func aiUsed(t *testing.T, s store.Store, userID store.ID) int {
	t.Helper()
	return state(t, s, userID).Profile.AIMessagesUsed
}

// Sayaç ay ay tutulur: sınırda yazmaz, ay değişince 1'den başlar, geri alma
// yalnızca aynı ayda; profil ayarı yazmak sayacın ayını silmez.
func testJobsAIMessages(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "jobs-ai")
	other := mustUser(t, s, "jobs-ai-other")
	for i := 1; i <= 3; i++ {
		if used, ok := incAI(t, s, u.ID, "2026-09", 3); !ok || used != i {
			t.Fatalf("%d. mesaj: %d %v", i, used, ok)
		}
	}
	if used, ok := incAI(t, s, u.ID, "2026-09", 3); ok || used != 3 {
		t.Fatalf("sınırda yazılmamalı: %d %v", used, ok)
	}
	// Ayar değişikliği (syncFinance profil yaması) sayacın ayını korur.
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NotifyWeekly: ptr(true)}})
	if used, ok := incAI(t, s, u.ID, "2026-09", 3); ok || used != 3 || aiUsed(t, s, u.ID) != 3 {
		t.Fatalf("profil yaması sayacı sıfırlamamalı: %d %v", used, ok)
	}
	// Geri alma yalnızca sayacın ayında.
	if err := s.RefundAIMessage(ctx, u.ID, "2026-08", t0); err != nil {
		t.Fatal(err)
	}
	if aiUsed(t, s, u.ID) != 3 {
		t.Fatal("başka ayın geri alması sayaca dokunmamalı")
	}
	if err := s.RefundAIMessage(ctx, u.ID, "2026-09", t0); err != nil {
		t.Fatal(err)
	}
	if got := aiUsed(t, s, u.ID); got != 2 {
		t.Fatalf("geri alma: %d", got)
	}
	// Yeni ay: 1'den başlar; eski ayın geri alması etkisiz.
	if used, ok := incAI(t, s, u.ID, "2026-10", 3); !ok || used != 1 {
		t.Fatalf("yeni ay: %d %v", used, ok)
	}
	if err := s.RefundAIMessage(ctx, u.ID, "2026-09", t0); err != nil {
		t.Fatal(err)
	}
	if got := aiUsed(t, s, u.ID); got != 1 {
		t.Fatalf("eski ayın geri alması: %d", got)
	}
	// Sınır 0: hiç yazmaz, bu ayın değerini döndürür.
	if used, ok := incAI(t, s, u.ID, "2026-10", 0); ok || used != 1 || aiUsed(t, s, u.ID) != 1 {
		t.Fatalf("sınır 0: %d %v", used, ok)
	}
	// Başka kullanıcı ayrı sayılır; profil belgesi olmayan kullanıcıda açılır.
	if used, ok := incAI(t, s, other.ID, "2026-10", 3); !ok || used != 1 {
		t.Fatalf("diğer kullanıcı: %d %v", used, ok)
	}
	p := state(t, s, other.ID).Profile
	if p.AIMessagesUsed != 1 || p.DebtStrategy != store.DefaultDebtStrategy || p.TimeZone != store.DefaultTimeZone {
		t.Fatalf("yeni profil varsayılanlarla okunmalı: %+v", p)
	}
	if aiUsed(t, s, u.ID) != 1 {
		t.Fatal("diğer kullanıcının sayacı karışmamalı")
	}
	// Eski istemcinin yazdığı ayı olmayan sayaç yeni sayımda 1'den başlar.
	legacy := mustUser(t, s, "jobs-ai-legacy")
	apply(t, s, legacy.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{AIMessagesUsed: ptr(7)}})
	if used, ok := incAI(t, s, legacy.ID, "2026-10", 10); !ok || used != 1 {
		t.Fatalf("ayı olmayan sayaç: %d %v", used, ok)
	}
}

// Ay başı sıfırlama yalnızca başka aya ait, sıfırdan büyük sayacı sıfırlar.
func testJobsAIReset(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "jobs-reset")
	incAI(t, s, u.ID, "2026-09", 10)
	incAI(t, s, u.ID, "2026-09", 10)
	reset := func(userID store.ID, month string) bool {
		t.Helper()
		ok, err := s.ResetAIMessages(ctx, userID, month, t0)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !reset(u.ID, "2026-10") || aiUsed(t, s, u.ID) != 0 {
		t.Fatalf("sıfırlanmalı: %d", aiUsed(t, s, u.ID))
	}
	if reset(u.ID, "2026-10") {
		t.Fatal("ikinci kez değişmemeli")
	}
	// Yeni ayda sayılan mesaj sıfırlanmaz (iş geç çalışsa da).
	if used, ok := incAI(t, s, u.ID, "2026-10", 10); !ok || used != 1 {
		t.Fatalf("sayım: %d %v", used, ok)
	}
	if reset(u.ID, "2026-10") || aiUsed(t, s, u.ID) != 1 {
		t.Fatal("bu ayın sayacı sıfırlanmamalı")
	}
	// Profili olmayan kullanıcıda bir şey açılmaz.
	empty := mustUser(t, s, "jobs-reset-empty")
	if reset(empty.ID, "2026-10") {
		t.Fatal("profil yokken değişmemeli")
	}
	legacy := mustUser(t, s, "jobs-reset-legacy")
	apply(t, s, legacy.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{AIMessagesUsed: ptr(7)}})
	if !reset(legacy.ID, "2026-10") || aiUsed(t, s, legacy.ID) != 0 {
		t.Fatal("ayı olmayan eski sayaç sıfırlanmalı")
	}
}

// Ay başında başka aya ait "bu ay biriktirilen" sıfırlanır; bu aya ait olan,
// sıfır olan ve başka kullanıcınınki değişmez; eklemeler korunur.
func testJobsGoals(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "jobs-goals")
	other := mustUser(t, s, "jobs-goals-other")
	goal := func(n int, savedThisMonth string) store.Goal {
		return store.Goal{ID: uuid("0C", n), Name: fmt.Sprintf("Hedef %d", n), Symbol: "star", Target: dec("1000.00"),
			Saved: dec("500.00"), SavedThisMonth: dec(savedThisMonth)}
	}
	// t0 (26 Eylül) yazılan eski kayıtlar: savedMonth yok.
	apply(t, s, u.ID, store.FinanceChanges{UpsertGoals: []store.Goal{goal(1, "2000.00"), goal(2, "0.00")}})
	apply(t, s, other.ID, store.FinanceChanges{UpsertGoals: []store.Goal{goal(1, "500.00")}})
	day := time.Date(2026, 9, 20, 10, 0, 0, 0, istanbul)
	withContributions := store.LedgerGoal{Goal: goal(3, "600.00"), SavedMonth: "2026-09",
		Contributions: []store.GoalContribution{{ID: uuid("0F", 1), Amount: dec("600.00"), Month: "2026-09", Date: day}}}
	current := store.LedgerGoal{Goal: goal(4, "300.00"), SavedMonth: "2026-10"}
	if err := s.PutLedgerGoals(ctx, u.ID, []store.LedgerGoal{withContributions, current}, t0); err != nil {
		t.Fatal(err)
	}
	monthStart := time.Date(2026, 10, 1, 0, 0, 0, 0, istanbul)
	now := monthStart.Add(5 * time.Minute)
	n, err := s.ResetGoalsSavedThisMonth(ctx, u.ID, "2026-10", monthStart, now)
	if err != nil || n != 2 {
		t.Fatalf("iki hedef sıfırlanmalı: %d %v", n, err)
	}
	st := ledgerState(t, s, u.ID)
	byID := map[string]store.LedgerGoal{}
	for _, g := range st.Goals {
		byID[g.ID] = g
	}
	g1, g2, g3, g4 := byID[uuid("0C", 1)], byID[uuid("0C", 2)], byID[uuid("0C", 3)], byID[uuid("0C", 4)]
	if g1.SavedThisMonth != "0.00" || g1.SavedMonth != "2026-10" || !g1.UpdatedAt.Equal(now.Truncate(time.Millisecond)) ||
		g1.Name != "Hedef 1" || g1.Saved != "500.00" || g1.Target != "1000.00" {
		t.Fatalf("eski kayıt sıfırlanmalı, diğer alanlar kalmalı: %+v", g1)
	}
	if g2.SavedThisMonth != "0.00" || g2.SavedMonth != "" || !g2.UpdatedAt.Equal(t0) {
		t.Fatalf("sıfır olan hedefe dokunulmamalı: %+v", g2)
	}
	if g3.SavedThisMonth != "0.00" || g3.SavedMonth != "2026-10" || len(g3.Contributions) != 1 || g3.Contributions[0].Amount != "600.00" {
		t.Fatalf("geçen ayın birikimi sıfırlanmalı, eklemeler kalmalı: %+v", g3)
	}
	if g4.SavedThisMonth != "300.00" || g4.SavedMonth != "2026-10" {
		t.Fatalf("bu ayın birikimi kalmalı: %+v", g4)
	}
	if g := state(t, s, other.ID).Goals[0]; g.SavedThisMonth != "500.00" {
		t.Fatalf("başka kullanıcının hedefi değişmemeli: %+v", g)
	}
	if n, err := s.ResetGoalsSavedThisMonth(ctx, u.ID, "2026-10", monthStart, now); err != nil || n != 0 {
		t.Fatalf("ikinci çağrı değiştirmemeli: %d %v", n, err)
	}
	// Ay başından sonra eski yolla yazılan birikim bu aya aittir.
	late := goal(5, "100.00")
	if _, _, err := s.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{UpsertGoals: []store.Goal{late}}, now); err != nil {
		t.Fatal(err)
	}
	if n, err := s.ResetGoalsSavedThisMonth(ctx, u.ID, "2026-10", monthStart, now.Add(time.Minute)); err != nil || n != 0 {
		t.Fatalf("bu ay yazılan eski kayıt sıfırlanmamalı: %d %v", n, err)
	}
}

// Ayın net değer kaydı yoksa eklenir: sıralı, en yeni 120; profil yoksa açılır.
func testJobsNetWorth(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "jobs-networth")
	other := mustUser(t, s, "jobs-networth-other")
	add := func(userID store.ID, month, value string) bool {
		t.Helper()
		ok, err := s.AddNetWorthSnapshot(ctx, userID, store.NetWorthSnapshot{Month: month, Value: dec(value)}, t0)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !add(u.ID, "2026-09", "23397.70") {
		t.Fatal("ilk kayıt eklenmeli")
	}
	p := state(t, s, u.ID).Profile
	if !reflect.DeepEqual(p.NetWorthSnapshots, []store.NetWorthSnapshot{{Month: "2026-09", Value: "23397.70"}}) ||
		p.DebtStrategy != store.DefaultDebtStrategy {
		t.Fatalf("kayıt: %+v", p)
	}
	if add(u.ID, "2026-09", "1.00") {
		t.Fatal("ayın kaydı varken eklenmemeli")
	}
	if !add(u.ID, "2026-08", "22160.00") {
		t.Fatal("başka ay eklenmeli")
	}
	want := []store.NetWorthSnapshot{{Month: "2026-08", Value: "22160.00"}, {Month: "2026-09", Value: "23397.70"}}
	if got := state(t, s, u.ID).Profile.NetWorthSnapshots; !reflect.DeepEqual(got, want) {
		t.Fatalf("aya göre sıralı olmalı: %+v", got)
	}
	if got := state(t, s, other.ID).Profile.NetWorthSnapshots; len(got) != 0 {
		t.Fatalf("başka kullanıcı: %+v", got)
	}
	// En yeni 120 kayıt kalır.
	full := make([]store.NetWorthSnapshot, 0, store.MaxNetWorthSnapshots)
	start := time.Date(2016, 10, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < store.MaxNetWorthSnapshots; i++ {
		full = append(full, store.NetWorthSnapshot{Month: start.AddDate(0, i, 0).Format("2006-01"), Value: dec("1.00")})
	}
	apply(t, s, other.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &full}})
	if !add(other.ID, "2026-10", "2.00") {
		t.Fatal("yeni ay eklenmeli")
	}
	got := state(t, s, other.ID).Profile.NetWorthSnapshots
	if len(got) != store.MaxNetWorthSnapshots || got[0].Month != "2016-11" || got[len(got)-1] != (store.NetWorthSnapshot{Month: "2026-10", Value: "2.00"}) {
		t.Fatalf("en yeni 120: %d %+v … %+v", len(got), got[0], got[len(got)-1])
	}
}

// Tekrarlayan ödemenin tabanı belge okunduğu gibiyse yazılır; diğer alanlar
// ve başka kullanıcının aynı kimlikli kaydı değişmez.
func testJobsRecurringRebase(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "jobs-recurring")
	other := mustUser(t, s, "jobs-recurring-other")
	sep5 := time.Date(2026, 9, 5, 12, 0, 0, 0, istanbul)
	oct5, nov5 := sep5.AddDate(0, 1, 0), sep5.AddDate(0, 2, 0)
	rent := store.RecurringPayment{ID: uuid("0E", 1), Title: "Kira", Amount: dec("12500.00"), Category: "home",
		AccountID: ptr(uuid("0A", 1)), Frequency: "monthly", NextDate: sep5}
	apply(t, s, u.ID, store.FinanceChanges{UpsertRecurring: []store.RecurringPayment{rent}})
	apply(t, s, other.ID, store.FinanceChanges{UpsertRecurring: []store.RecurringPayment{rent}})
	rebase := func(userID store.ID, r store.RecurringRebase, now time.Time) bool {
		t.Helper()
		ok, err := s.RebaseRecurring(ctx, userID, r, now)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	now := time.Date(2026, 9, 6, 0, 5, 0, 0, istanbul)
	// Eski kayıt (tabansız): küçük harfli kimlikler büyük harfe çevrilir.
	first := store.RecurringRebase{ID: "0e000000-0000-0000-0000-000000000001", ExpectNextDate: sep5, NextDate: oct5,
		Reflected: []string{"0b000000-0000-0000-0000-000000000001"}}
	if !rebase(u.ID, first, now) {
		t.Fatal("tabansız kayıt yazılmalı")
	}
	got := ledgerState(t, s, u.ID).Recurring[0]
	if got.NextDateBase == nil || !got.NextDateBase.Equal(oct5) || !got.NextDate.Equal(oct5) ||
		!reflect.DeepEqual(got.Reflected, []string{uuid("0B", 1)}) || !got.UpdatedAt.Equal(now.Truncate(time.Millisecond)) {
		t.Fatalf("taban: %+v", got)
	}
	if got.Title != "Kira" || got.Amount != "12500.00" || got.Frequency != "monthly" || got.AccountID == nil || *got.AccountID != uuid("0A", 1) {
		t.Fatalf("diğer alanlar korunmalı: %+v", got.RecurringPayment)
	}
	// Aynı okuma ikinci kez yazamaz (artık tabanı var); eski tarih de tutmaz.
	if rebase(u.ID, first, now) {
		t.Fatal("belge değiştiyse yazılmamalı")
	}
	if rebase(u.ID, store.RecurringRebase{ID: rent.ID, ExpectNextDate: sep5, ExpectBase: &oct5, NextDate: nov5}, now) {
		t.Fatal("sonraki tarih tutmuyorsa yazılmamalı")
	}
	// Tabanlı kayıt: taban ve tarih tutunca yazılır; boş liste yansımış hareketi temizler.
	if !rebase(u.ID, store.RecurringRebase{ID: rent.ID, ExpectNextDate: oct5, ExpectBase: &oct5, NextDate: nov5}, now) {
		t.Fatal("tabanlı kayıt yazılmalı")
	}
	got = ledgerState(t, s, u.ID).Recurring[0]
	if !got.NextDateBase.Equal(nov5) || !got.NextDate.Equal(nov5) || len(got.Reflected) != 0 {
		t.Fatalf("ikinci taban: %+v", got)
	}
	if fin := state(t, s, u.ID).Recurring[0]; !fin.NextDate.Equal(nov5) {
		t.Fatalf("eski okuma yeni tarihi görmeli: %+v", fin)
	}
	if r := state(t, s, other.ID).Recurring[0]; !r.NextDate.Equal(sep5) {
		t.Fatalf("başka kullanıcının kaydı değişmemeli: %+v", r)
	}
	if rebase(u.ID, store.RecurringRebase{ID: uuid("0E", 9), ExpectNextDate: sep5, NextDate: oct5}, now) {
		t.Fatal("olmayan kayıt yazılmamalı")
	}
}
