package ledger

import (
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Türkçe varsayılan başlık eski sunucunun sakladığıyla birebir aynı: Türk
// kullanıcı bugünkü başlıkları görür.
func TestDefaultTitleTurkishMatchesLegacy(t *testing.T) {
	trk := i18n.Parse("tr-TR")
	card := store.Account{ID: "C", Name: "Garanti Bonus", Kind: calc.AccountCreditCard}
	bank := store.Account{ID: "B", Name: "Birikim", Kind: calc.AccountBank}
	person := store.Account{ID: "P", Name: "Ablam", Kind: calc.AccountPerson}
	for _, kind := range []string{calc.KindExpense, calc.KindIncome, calc.KindTransfer} {
		for _, category := range append(calc.Categories(), "", "bilinmeyen") {
			for _, dest := range []*store.Account{nil, &card, &bank, &person} {
				if got, want := DefaultTitle(kind, category, dest, trk), calc.DefaultTransactionTitle(kind, category, dest); got != want {
					t.Errorf("%s %q %v: %q, beklenen %q", kind, category, dest, got, want)
				}
			}
		}
	}
}

func TestTransactionTitle(t *testing.T) {
	card := store.Account{ID: "0A000000-0000-0000-0000-000000000005", Name: "Chase", Kind: calc.AccountCreditCard}
	savings := store.Account{ID: "0A000000-0000-0000-0000-000000000002", Name: "Savings", Kind: calc.AccountBank}
	accounts := []store.Account{card, savings}
	to := func(id string) *string { return &id }
	tx := func(title, kind, category string, dest *string) store.Transaction {
		return store.Transaction{Title: title, Kind: kind, Category: category, ToAccountID: dest}
	}
	en, fr, frCA, trk := i18n.Parse("en-US"), i18n.Parse("fr-FR"), i18n.Parse("fr-CA"), i18n.Parse("tr")
	cases := []struct {
		tx   store.Transaction
		l    i18n.Locale
		want string
	}{
		{tx("", "expense", "market", nil), en, "Groceries"},
		{tx("", "expense", "market", nil), frCA, "Épicerie"},
		{tx("", "expense", "market", nil), fr, "Courses"},
		{tx("", "expense", "market", nil), trk, "Market"},
		{tx("", "expense", "", nil), en, "Other"},
		{tx("", "income", "income", nil), en, "Income"},
		{tx("", "income", "income", nil), fr, "Revenu"},
		{tx("", "transfer", "other", to(card.ID)), en, "Chase payment"},
		{tx("", "transfer", "other", to(card.ID)), fr, "Paiement Chase"},
		{tx("", "transfer", "other", to(card.ID)), trk, "Chase ödemesi"},
		// Kimlik harf büyüklüğüne bakmadan eşleşir; hedef bulunmazsa hedefsiz transfer.
		{tx("", "transfer", "other", to("0a000000-0000-0000-0000-000000000002")), en, "Transfer to Savings"},
		{tx("", "transfer", "other", to("0A000000-0000-0000-0000-00000000FFFF")), en, "Transfer"},
		{tx("", "transfer", "other", nil), fr, "Virement"},
		// Eski Türkçe varsayılan boş sayılır.
		{tx("Chase ödemesi", "transfer", "other", to(card.ID)), en, "Chase payment"},
		{tx("Savings transferi", "transfer", "other", to(savings.ID)), fr, "Virement vers Savings"},
		{tx("Market", "expense", "market", nil), en, "Groceries"},
		{tx("Gelir", "income", "income", nil), en, "Income"},
		{tx("Transfer", "transfer", "other", nil), fr, "Virement"},
		// Kullanıcının yazdığı kalır (kategori değişmiş eski başlık dahil).
		{tx("Market", "expense", "food", nil), en, "Market"},
		{tx("Kahve", "expense", "food", nil), en, "Kahve"},
		{tx("Garanti ödemesi", "transfer", "other", to(card.ID)), en, "Garanti ödemesi"},
		{tx(" ", "expense", "food", nil), en, " "},
	}
	for i, c := range cases {
		if got := TransactionTitle(c.tx, accounts, c.l); got != c.want {
			t.Errorf("%d %+v: %q, beklenen %q", i, c.tx, got, c.want)
		}
	}
	// Kullanıcının dilindeki varsayılan da (uygulamanın geri gönderdiği) varsayılan sayılır.
	if !IsDefaultTitle("Groceries", tx("", "expense", "market", nil), nil, en) || IsDefaultTitle("Groceries", tx("", "expense", "food", nil), nil, en) ||
		!IsDefaultTitle("", tx("", "expense", "food", nil), nil, en) || IsDefaultTitle("Kahve", tx("", "expense", "food", nil), nil, en) {
		t.Error("IsDefaultTitle")
	}
	shown := ShowTitles([]store.Transaction{tx("", "income", "income", nil), tx("Kahve", "expense", "food", nil)}, accounts, en)
	if shown[0].Title != "Income" || shown[1].Title != "Kahve" {
		t.Errorf("ShowTitles: %+v", shown)
	}
}

func TestStripLegacyDefaults(t *testing.T) {
	note := func(s string) *string { return &s }
	cases := []struct {
		in                store.Account
		institution, note string // note "-" nil demek
	}{
		{store.Account{Kind: "cash", Institution: "Nakit", Note: note("Elle güncelleniyor")}, "", "-"},
		{store.Account{Kind: "cash", Institution: "Cüzdan", Note: note("Ev için")}, "Cüzdan", "Ev için"},
		{store.Account{Kind: "investment", Institution: "Aracı kurum", Note: note("Fon ve hisse")}, "", "Fon ve hisse"},
		{store.Account{Kind: "investment", Institution: "Midas"}, "Midas", "-"},
		{store.Account{Kind: "person", Institution: "Kişisel", Note: note("Faizsiz · tarih yok")}, "", "-"},
		{store.Account{Kind: "person", Institution: "Kişisel", Note: note("tarih yok")}, "", "-"},
		{store.Account{Kind: "person", Institution: "Kişisel", Note: note("Faizsiz · 15 Aralık")}, "", "15 Aralık"},
		{store.Account{Kind: "person", Institution: "Kişisel", Note: note("Faizsiz · ")}, "", "-"},
		{store.Account{Kind: "person", Note: note("Ekim sonu")}, "", "Ekim sonu"},
		// Başka türde aynı metinler kullanıcınındır.
		{store.Account{Kind: "bank", Institution: "Nakit", Note: note("Elle güncelleniyor")}, "Nakit", "Elle güncelleniyor"},
		{store.Account{Kind: "loan", Institution: "Kişisel", Note: note("Faizsiz · tarih yok")}, "Kişisel", "Faizsiz · tarih yok"},
		{store.Account{Kind: "creditCard", Institution: "Aracı kurum"}, "Aracı kurum", "-"},
	}
	for i, c := range cases {
		original := c.in
		if c.in.Note != nil {
			n := *c.in.Note
			original.Note = &n
		}
		got := StripLegacyDefaults(c.in)
		gotNote := "-"
		if got.Note != nil {
			gotNote = *got.Note
		}
		if got.Institution != c.institution || gotNote != c.note {
			t.Errorf("%d: %q %q, beklenen %q %q", i, got.Institution, gotNote, c.institution, c.note)
		}
		if c.in.Note != nil && *c.in.Note != *original.Note {
			t.Errorf("%d: girdi değişmemeli", i)
		}
	}
}

// Derive toplamları profildeki taban para biriminde kurar ve gösterilen
// başlıkları State'e yazar; saklanan başlık Raw'da kalır.
func TestDeriveBaseCurrencyAndTitles(t *testing.T) {
	now := time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)
	usd, locale := "USD", "en-US"
	raw := store.LedgerState{
		Profile: store.FinanceProfilePatch{BaseCurrency: &usd, Locale: &locale}.Resolve(""),
		Transactions: []store.LedgerTransaction{
			{Transaction: store.Transaction{ID: "T1", Kind: "expense", Category: "market", Amount: "5.00", Currency: "USD", Date: now}},
			{Transaction: store.Transaction{ID: "T2", Title: "Market", Kind: "expense", Category: "market", Amount: "5.00", Currency: "USD", Date: now}},
		},
	}
	b := Derive(store.NewID(), raw, now, nil)
	if b.Rates.Base() != "USD" || b.Locale.Lang != i18n.EN {
		t.Fatalf("taban ve dil: %s %v", b.Rates.Base(), b.Locale)
	}
	if b.State.Transactions[0].Title != "Groceries" || b.State.Transactions[1].Title != "Groceries" ||
		b.Raw.Transactions[0].Title != "" || b.Raw.Transactions[1].Title != "Market" {
		t.Fatalf("başlıklar: %+v / %+v", b.State.Transactions, b.Raw.Transactions)
	}
	// Profilde dil ve ülke yoksa (eski kullanıcı) Türkçe; DeriveIn cihaz dilini alır.
	raw.Profile = store.FinanceProfilePatch{}.Resolve("")
	if b := Derive(store.NewID(), raw, now, nil); b.Rates.Base() != "TRY" || b.State.Transactions[0].Title != "Market" {
		t.Fatalf("eski kullanıcı: %s %q", b.Rates.Base(), b.State.Transactions[0].Title)
	}
	if b := DeriveIn(store.NewID(), raw, now, nil, "fr-CA"); b.State.Transactions[0].Title != "Épicerie" {
		t.Fatalf("DeriveIn: %q", b.State.Transactions[0].Title)
	}
}
