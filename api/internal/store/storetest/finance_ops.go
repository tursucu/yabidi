package storetest

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// runFinanceOps işlem katmanının depo kurallarını iki uygulamada da dener.
func runFinanceOps(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("IslemTabaniVeEskiYazma", func(t *testing.T) { testLedgerBase(t, newStore(t)) })
	t.Run("IslemKullaniciYalitimi", func(t *testing.T) { testLedgerIsolation(t, newStore(t)) })
	t.Run("IslemHedefEklemeleri", func(t *testing.T) { testLedgerGoals(t, newStore(t)) })
	t.Run("IslemHareketVeTekrarlayanTabanlari", func(t *testing.T) { testLedgerTxAndRecurring(t, newStore(t)) })
}

// Hareketin saklanan etkileri, tekrarlayanın ve borç takviminin tabanı belgede
// durur; syncFinance kaydı değiştirince düşer.
func testLedgerTxAndRecurring(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "ledger-tx")
	acc := uuid("0A", 1)
	tx := store.LedgerTransaction{Transaction: sampleTransaction(uuid("0B", 1), acc),
		Effects: []store.TransactionEffect{{AccountID: "0a000000-0000-0000-0000-000000000001", Currency: "USD", Amount: dec("13.91")}}}
	if err := s.PutLedgerTransactions(ctx, u.ID, []store.LedgerTransaction{tx}, t0); err != nil {
		t.Fatal(err)
	}
	next := time.Date(2026, 10, 5, 12, 0, 0, 0, istanbul)
	rec := store.LedgerRecurring{
		RecurringPayment: store.RecurringPayment{ID: uuid("0E", 1), Title: "Kira", Amount: dec("12500.00"), Category: "home", Frequency: "monthly", NextDate: next},
		NextDateBase:     &next, Reflected: []string{"0b000000-0000-0000-0000-000000000001"},
	}
	if err := s.PutLedgerRecurring(ctx, u.ID, []store.LedgerRecurring{rec}, t0); err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 10, 12, 12, 0, 0, 0, istanbul)
	card := store.LedgerAccount{Account: sampleAccount(acc), BaseBalance: dec("1.00").Ptr(),
		Schedule: &store.DebtSchedule{InstallmentsPaid: ptr(2), NextPaymentDate: &day, NextPaymentAmount: dec("2190.00").Ptr(), DueDay: 31,
			Reflected: []string{"0b000000-0000-0000-0000-000000000001"}}}
	putAccounts(t, s, u.ID, card)

	st := ledgerState(t, s, u.ID)
	gotTx, gotRec, gotAcc := st.Transactions[0], st.Recurring[0], st.Accounts[0]
	if len(gotTx.Effects) != 1 || gotTx.Effects[0].AccountID != acc || gotTx.Effects[0].Amount != "13.91" || gotTx.ID != uuid("0B", 1) {
		t.Fatalf("hareket etkisi: %+v", gotTx)
	}
	if gotRec.NextDateBase == nil || !gotRec.NextDateBase.Equal(next) || gotRec.Reflected[0] != uuid("0B", 1) || !gotRec.NextDate.Equal(next) {
		t.Fatalf("tekrarlayan tabanı: %+v", gotRec)
	}
	sc := gotAcc.Schedule
	if sc == nil || *sc.InstallmentsPaid != 2 || !sc.NextPaymentDate.Equal(day) || *sc.NextPaymentAmount != "2190.00" || sc.DueDay != 31 || sc.Reflected[0] != uuid("0B", 1) {
		t.Fatalf("borç takvimi tabanı: %+v", sc)
	}
	// Eski okuma ek alanları görmez.
	if fin := state(t, s, u.ID); !reflect.DeepEqual(fin.Transactions[0], gotTx.Transaction) || !reflect.DeepEqual(fin.Recurring[0], gotRec.RecurringPayment) {
		t.Fatalf("eski okuma:\n%+v\n%+v", fin.Transactions[0], gotTx.Transaction)
	}
	// syncFinance kaydı tamamen değiştirir: etkiler ve taban düşer.
	apply(t, s, u.ID, store.FinanceChanges{UpsertTransactions: []store.Transaction{sampleTransaction(uuid("0B", 1), acc)}, UpsertRecurring: []store.RecurringPayment{rec.RecurringPayment}})
	st = ledgerState(t, s, u.ID)
	if len(st.Transactions[0].Effects) != 0 || st.Recurring[0].NextDateBase != nil || len(st.Recurring[0].Reflected) != 0 {
		t.Fatalf("eski yazma ek alanları düşürmeli: %+v %+v", st.Transactions[0], st.Recurring[0])
	}
}

func ledgerState(t *testing.T, s store.Store, userID store.ID) store.LedgerState {
	t.Helper()
	st, err := s.LedgerState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func putAccounts(t *testing.T, s store.Store, userID store.ID, accounts ...store.LedgerAccount) {
	t.Helper()
	if err := s.PutLedgerAccounts(context.Background(), userID, accounts, t0); err != nil {
		t.Fatal(err)
	}
}

// Taban belgede durur, eski okuma (FinanceState) onu görmez; syncFinance hesabı
// değiştirince taban düşer. Yeni hesap sona eklenir, var olanın yeri korunur.
func testLedgerBase(t *testing.T, s store.Store) {
	u := mustUser(t, s, "ledger-base")
	first, second := uuid("0A", 1), uuid("0A", 2)
	a := sampleAccount(first)
	a.ID = "0a000000-0000-0000-0000-000000000001" // küçük harf gelir, büyük harf saklanır
	putAccounts(t, s, u.ID, store.LedgerAccount{Account: a, BaseBalance: dec("100.50").Ptr()},
		store.LedgerAccount{Account: sampleAccount(second), BaseBalance: dec("-7.00").Ptr()})
	st := ledgerState(t, s, u.ID)
	if len(st.Accounts) != 2 || st.Accounts[0].ID != first || *st.Accounts[0].BaseBalance != "100.50" || *st.Accounts[1].BaseBalance != "-7.00" {
		t.Fatalf("taban: %+v", st.Accounts)
	}
	if st.Accounts[0].UserID != u.ID || !st.Accounts[0].UpdatedAt.Equal(t0) || st.Accounts[0].Balance != "8742.30" {
		t.Fatalf("hesap alanları: %+v", st.Accounts[0].Account)
	}
	if st.Profile.DebtStrategy != "avalanche" || st.Profile.BaseCurrency != "TRY" {
		t.Fatalf("profil varsayılanları: %+v", st.Profile)
	}
	// Eski okuma aynı hesabı taban olmadan görür.
	fin := state(t, s, u.ID)
	if len(fin.Accounts) != 2 || !reflect.DeepEqual(fin.Accounts[0], st.Accounts[0].Account) {
		t.Fatalf("eski okuma:\n%+v\n%+v", fin.Accounts[0], st.Accounts[0].Account)
	}
	// Var olanı yeniden yazmak yerini korur; taban değişir.
	updated := st.Accounts[0]
	updated.Balance, updated.BaseBalance = dec("9000.00"), dec("200.00").Ptr()
	putAccounts(t, s, u.ID, updated)
	st = ledgerState(t, s, u.ID)
	if st.Accounts[0].ID != first || st.Accounts[0].Balance != "9000.00" || *st.Accounts[0].BaseBalance != "200.00" {
		t.Fatalf("yeniden yazma: %+v", st.Accounts[0])
	}
	// syncFinance (eski telefon) hesabı tamamen değiştirir: taban düşer.
	legacy := sampleAccount(first)
	legacy.Balance = dec("1.00")
	apply(t, s, u.ID, store.FinanceChanges{UpsertAccounts: []store.Account{legacy}})
	st = ledgerState(t, s, u.ID)
	if st.Accounts[0].BaseBalance != nil || st.Accounts[0].Balance != "1.00" || *st.Accounts[1].BaseBalance != "-7.00" {
		t.Fatalf("eski yazma tabanı düşürmeli, diğerine dokunmamalı: %+v %+v", st.Accounts[0], st.Accounts[1])
	}
	// Boş liste hiçbir şey yazmaz.
	if err := s.PutLedgerAccounts(context.Background(), u.ID, nil, t0); err != nil {
		t.Fatal(err)
	}
	// Kullanıcının verisini silmek işlem alanlarını da siler.
	if err := s.DeleteUserData(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}
	if st := ledgerState(t, s, u.ID); len(st.Accounts) != 0 {
		t.Fatalf("silinmeli: %+v", st.Accounts)
	}
}

func testLedgerIsolation(t *testing.T, s store.Store) {
	a := mustUser(t, s, "ledger-a")
	b := mustUser(t, s, "ledger-b")
	id := uuid("0A", 1)
	putAccounts(t, s, a.ID, store.LedgerAccount{Account: sampleAccount(id), BaseBalance: dec("1.00").Ptr()})
	if st := ledgerState(t, s, b.ID); len(st.Accounts) != 0 {
		t.Fatalf("B, A'nın hesabını görmemeli: %+v", st.Accounts)
	}
	other := sampleAccount(id)
	other.Name = "B'nin hesabı"
	putAccounts(t, s, b.ID, store.LedgerAccount{Account: other, BaseBalance: dec("2.00").Ptr()})
	goal := store.LedgerGoal{Goal: store.Goal{ID: uuid("0C", 1), Name: "B", Symbol: "star", Target: dec("10.00"), Saved: dec("0.00"), SavedThisMonth: dec("0.00")}}
	if err := s.PutLedgerGoals(context.Background(), b.ID, []store.LedgerGoal{goal}, t0); err != nil {
		t.Fatal(err)
	}
	stA, stB := ledgerState(t, s, a.ID), ledgerState(t, s, b.ID)
	if stA.Accounts[0].Name != "Garanti Bonus" || *stA.Accounts[0].BaseBalance != "1.00" || len(stA.Goals) != 0 {
		t.Fatalf("A değişmemeli: %+v", stA)
	}
	if stB.Accounts[0].Name != "B'nin hesabı" || stB.Accounts[0].UserID != b.ID || len(stB.Goals) != 1 {
		t.Fatalf("B'nin kaydı ayrı olmalı: %+v", stB)
	}
}

// Hedef eklemeleri belgede durur: kimlik büyük harf, zaman milisaniye, en çok
// MaxGoalContributions (eskisi düşer).
func testLedgerGoals(t *testing.T, s store.Store) {
	u := mustUser(t, s, "ledger-goals")
	day := time.Date(2026, 9, 26, 14, 32, 5, 123456789, istanbul)
	g := store.LedgerGoal{
		Goal:       store.Goal{ID: uuid("0C", 1), Name: "Tatil", Symbol: "sun.max", Target: dec("20000.00"), Saved: dec("600.00"), SavedThisMonth: dec("600.00")},
		SavedMonth: "2026-09",
	}
	for i := 0; i < store.MaxGoalContributions+1; i++ {
		g.Contributions = append(g.Contributions, store.GoalContribution{
			ID: fmt.Sprintf("0c%06d-0000-0000-0000-000000000000", i), Amount: dec("1.00"), Month: "2026-09", Date: day,
		})
	}
	if err := s.PutLedgerGoals(context.Background(), u.ID, []store.LedgerGoal{g}, t0); err != nil {
		t.Fatal(err)
	}
	st := ledgerState(t, s, u.ID)
	if len(st.Goals) != 1 {
		t.Fatalf("hedef: %+v", st.Goals)
	}
	got := st.Goals[0]
	if got.SavedMonth != "2026-09" || len(got.Contributions) != store.MaxGoalContributions {
		t.Fatalf("eklemeler: %d %s", len(got.Contributions), got.SavedMonth)
	}
	c := got.Contributions[0]
	if c.ID != "0C000001-0000-0000-0000-000000000000" || c.Amount != "1.00" || !c.Date.Equal(day.Truncate(time.Millisecond)) || c.Date.Location() != time.UTC {
		t.Fatalf("ilk kalan ekleme: %+v", c)
	}
	// Eski okuma hedefi ek alanlar olmadan görür.
	if fin := state(t, s, u.ID); len(fin.Goals) != 1 || fin.Goals[0].Saved != "600.00" || !reflect.DeepEqual(fin.Goals[0], got.Goal) {
		t.Fatalf("eski okuma: %+v", fin.Goals)
	}
	// Eklemesiz yazma listeyi boşaltır.
	got.Contributions = nil
	if err := s.PutLedgerGoals(context.Background(), u.ID, []store.LedgerGoal{got}, t0); err != nil {
		t.Fatal(err)
	}
	if st := ledgerState(t, s, u.ID); len(st.Goals[0].Contributions) != 0 {
		t.Fatalf("eklemeler boşalmalı: %+v", st.Goals[0].Contributions)
	}
}
