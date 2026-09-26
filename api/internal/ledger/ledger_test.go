package ledger

import (
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

var (
	istanbul = time.FixedZone("Europe/Istanbul", 3*3600)
	now      = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)
)

func ptr[T any](v T) *T { return &v }

func dec(s string) decimal.Decimal { return decimal.Decimal(s) }

const (
	bank = "0A000000-0000-0000-0000-000000000001"
	loan = "0A000000-0000-0000-0000-000000000002"
)

func tx(id, kind, amount string, from, to *string, day int, title string) store.LedgerTransaction {
	return store.LedgerTransaction{Transaction: store.Transaction{ID: id, Title: title, Amount: dec(amount), Kind: kind, Category: "home",
		AccountID: from, ToAccountID: to, Date: time.Date(2026, 9, day, 10, 0, 0, 0, istanbul), Currency: "TRY"}}
}

// Taban yoksa saklanan değer esastır (eski syncFinance); taban varsa bakiye =
// taban + hareketler, takvim ve sonraki tarih yansımamış kayıtlarla ilerler.
func TestDerive(t *testing.T) {
	next := time.Date(2026, 10, 5, 12, 0, 0, 0, istanbul)
	due := time.Date(2026, 10, 1, 12, 0, 0, 0, istanbul)
	raw := store.LedgerState{
		Profile: store.FinanceProfile{TimeZone: "Europe/Istanbul"},
		Accounts: []store.LedgerAccount{
			{Account: store.Account{ID: bank, Kind: "bank", Balance: dec("1000.00"), Currency: "TRY"}}, // eski: taban yok
			{Account: store.Account{ID: loan, Kind: "loan", Balance: dec("6000.00"), Currency: "TRY", InstallmentsPaid: ptr(0),
				InstallmentsTotal: ptr(3), NextPaymentDate: &due, NextPaymentAmount: ptr(dec("2000.00")), MinimumPayment: ptr(dec("2000.00"))},
				BaseBalance: ptr(dec("8000.00")),
				Schedule: &store.DebtSchedule{InstallmentsPaid: ptr(0), NextPaymentDate: &due, NextPaymentAmount: ptr(dec("2000.00")),
					MinimumPayment: ptr(dec("2000.00")), DueDay: 1}},
		},
		Transactions: []store.LedgerTransaction{
			tx("0B000000-0000-0000-0000-000000000001", "transfer", "2000.00", ptr(bank), ptr(loan), 20, "Kredi ödemesi"),
			tx("0B000000-0000-0000-0000-000000000002", "expense", "12500.00", ptr(bank), nil, 26, "Kira"),
		},
		Recurring: []store.LedgerRecurring{{
			RecurringPayment: store.RecurringPayment{ID: "0E000000-0000-0000-0000-000000000001", Title: "Kira", Amount: dec("12500.00"),
				Category: "home", Frequency: "monthly", NextDate: next},
			NextDateBase: &next,
		}},
		Goals: []store.LedgerGoal{{Goal: store.Goal{ID: "0C000000-0000-0000-0000-000000000001", SavedThisMonth: dec("50.00")}, SavedMonth: "2026-08"}},
	}
	b := Derive(store.ID{}, raw, now, nil)

	// Banka: taban yok, saklanan 1.000 hareketler dahil sayılır.
	if got := b.State.Accounts[0].Balance; got != "1000.00" || b.Bases[0] != "15500.00" {
		t.Fatalf("banka: bakiye %s taban %s", got, b.Bases[0])
	}
	// Kredi: taban 8.000 − ödeme 2.000; ödeme taksit kadar → 1 taksit, sonraki ay.
	l := b.State.Accounts[1]
	if l.Balance != "6000.00" || *l.InstallmentsPaid != 1 || !l.NextPaymentDate.Equal(time.Date(2026, 11, 1, 12, 0, 0, 0, istanbul)) {
		t.Fatalf("kredi: %+v", l)
	}
	// Tekrarlayan: kira 26 Eylül'de (5 Eylül'den sonra, 5 Ekim'e kadar) → 5 Kasım.
	if got := b.State.Recurring[0].NextDate; !got.Equal(time.Date(2026, 11, 5, 12, 0, 0, 0, istanbul)) {
		t.Fatalf("sonraki tarih: %v", got)
	}
	// Hedef: Ağustos'un birikimi Eylül'de 0.
	if got := b.State.Goals[0].SavedThisMonth; got != "0.00" {
		t.Fatalf("bu ayki birikim: %s", got)
	}
	// Depoya işlenecekler: tabanı olmayan banka ve seri; saklanan değeri eski olan kredi.
	accounts, recurring := b.MissingBases()
	if len(accounts) != 1 || accounts[0].ID != bank || *accounts[0].BaseBalance != "15500.00" || len(recurring) != 0 {
		t.Fatalf("eksik tabanlar: %+v %+v", accounts, recurring)
	}
	stale, staleRec := b.Stale()
	if len(stale) != 2 || len(staleRec) != 1 {
		t.Fatalf("işlenecekler: %d hesap %d seri", len(stale), len(staleRec))
	}
	// Ödeme silinince takvim geri döner.
	raw.Transactions = raw.Transactions[1:]
	raw.Accounts[1].Balance = dec("8000.00")
	b = Derive(store.ID{}, raw, now, nil)
	if l := b.State.Accounts[1]; *l.InstallmentsPaid != 0 || !l.NextPaymentDate.Equal(due) || l.Balance != "8000.00" {
		t.Fatalf("geri alınan ödeme: %+v", l)
	}
}
