package graph

import (
	"context"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Ülke, dil ve taban para birimi (docs/decisions/markets-and-localization.md):
// profilde country ve locale; taban para birimi seçilmediyse ülkeden;
// toplamlar, yeni hareket ve hesabın para birimi tabanda; kullanıcı verisine
// dile bağlı metin yazılmaz, gösterilen başlıklar kullanıcının dilinde.

const profileFields = `{ financeView { profile { country locale baseCurrency } } }`

func (o *opsUser) profile() map[string]any {
	o.t.Helper()
	res := query(o.t, o.h, o.id, profileFields, nil)
	if len(res.Errors) > 0 {
		o.t.Fatalf("profil: %+v", res.Errors)
	}
	return get(res.Data, "financeView", "profile").(map[string]any)
}

func (o *opsUser) stored() store.FinanceState {
	o.t.Helper()
	st, err := o.st.FinanceState(context.Background(), o.id)
	if err != nil {
		o.t.Fatal(err)
	}
	return st
}

func storedTx(t *testing.T, st store.FinanceState, id string) store.Transaction {
	t.Helper()
	for _, tx := range st.Transactions {
		if tx.ID == id {
			return tx
		}
	}
	t.Fatalf("saklanan hareket yok: %s", id)
	return store.Transaction{}
}

func TestProfileCountryAndLocale(t *testing.T) {
	o := newOpsUser(t)
	p := o.profile()
	if p["country"] != "" || p["locale"] != "" || p["baseCurrency"] != "TRY" {
		t.Fatalf("varsayılan (eski kullanıcı): %v", p)
	}
	// Ülke yazılınca taban ülkeden; ülke büyük harfe, dil "-" ile.
	o.do(`updateProfile(input: {country: "us", locale: "en_us"})`)
	if p := o.profile(); p["country"] != "US" || p["locale"] != "en-US" || p["baseCurrency"] != "USD" {
		t.Fatalf("ABD: %v", p)
	}
	o.do(`updateProfile(input: {country: "CA", locale: "fr-CA"})`)
	if p := o.profile(); p["country"] != "CA" || p["locale"] != "fr-CA" || p["baseCurrency"] != "CAD" {
		t.Fatalf("Kanada: %v", p)
	}
	o.do(`updateProfile(input: {country: "DE"})`)
	if p := o.profile(); p["country"] != "DE" || p["locale"] != "fr-CA" || p["baseCurrency"] != "USD" {
		t.Fatalf("tabloda olmayan ülke USD: %v", p)
	}
	// Seçilen taban para birimi ülke değişince kalır.
	o.do(`updateProfile(input: {baseCurrency: "EUR"})`)
	o.do(`updateProfile(input: {country: "TR", locale: "tr-TR"})`)
	if p := o.profile(); p["country"] != "TR" || p["locale"] != "tr-TR" || p["baseCurrency"] != "EUR" {
		t.Fatalf("seçilen taban: %v", p)
	}
	// Geçersiz değer INVALID_INPUT; hiçbir şey yazılmaz.
	for input, field := range map[string]string{
		`{country: "USA"}`:    "input.country",
		`{country: "1A"}`:     "input.country",
		`{country: ""}`:       "input.country",
		`{country: "Üs"}`:     "input.country",
		`{locale: "english"}`: "input.locale",
		`{locale: "en--US"}`:  "input.locale",
		`{locale: ""}`:        "input.locale",
		`{locale: "tr-` + strings.Repeat("a", 8) + `-` + strings.Repeat("b", 8) + `-` + strings.Repeat("c", 8) + `-dddddddd"}`: "input.locale",
	} {
		if code, f := o.fails(`updateProfile(input: ` + input + `)`); code != "INVALID_INPUT" || f != field {
			t.Errorf("%s: %s %s, beklenen %s", input, code, f, field)
		}
	}
	if p := o.profile(); p["country"] != "TR" || p["locale"] != "tr-TR" {
		t.Fatalf("reddedilen istek yazmamalı: %v", p)
	}
	// Eşitleme (eski yol) aynı kurallarla.
	res := sync(t, o.h, o.id, map[string]any{"profile": map[string]any{"country": "ca", "locale": "EN_ca"}})
	if len(res.Errors) > 0 {
		t.Fatalf("syncFinance: %+v", res.Errors)
	}
	if p := o.profile(); p["country"] != "CA" || p["locale"] != "en-CA" {
		t.Fatalf("eşitlenen profil: %v", p)
	}
	res = sync(t, o.h, o.id, map[string]any{"profile": map[string]any{"locale": "en-US", "country": "C4"}})
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "INVALID_INPUT" || res.Errors[0].Extensions["field"] != "profile.country" {
		t.Fatalf("geçersiz eşitleme: %+v", res)
	}
	res = query(t, o.h, o.id, `{ finance { profile { country locale baseCurrency } } }`, nil)
	if p := get(res.Data, "finance", "profile"); get(p, "country") != "CA" || get(p, "locale") != "en-CA" || get(p, "baseCurrency") != "EUR" {
		t.Fatalf("finance profili: %v", p)
	}
}

// Taban para birimi USD ve CAD olan kullanıcı: yeni hesap ve hareket tabanda,
// toplamlar tabanda, TL karşılığı (approxTRY) ne yazılır ne gösterilir; başka
// birimdeki tutar sunucu kuruyla (USD 46,20, EUR 50,10, yaklaşık CAD 33,48 TRY) çevrilir.
func TestBaseCurrencyProfiles(t *testing.T) {
	for _, c := range []struct {
		country, base, balance, total, fxRate string
	}{
		// 10 € = 10 × 50,10 / 46,20 = 10,84 $; 1000 − 100 − 10,84 = 889,16; nakitle 909,16.
		{"US", "USD", "889.16", "909.16", "1.08441558"},
		// 10 € = 10 × 50,10 / 33,48 = 14,96 CA$; 1000 − 100 − 14,96 = 885,04; nakitle 905,04.
		{"CA", "CAD", "885.04", "905.04", "1.49641577"},
	} {
		t.Run(c.base, func(t *testing.T) {
			o := newOpsUser(t)
			o.do(`updateProfile(input: {country: $c, locale: "en-US"})`, "$c: String!", c.country)
			bank, card, cash := uid(1), uid(2), uid(3)
			v := o.bank(bank, "Checking", "1000.00")
			expect(t, find(v["accounts"], "id", bank), c.base, "currency")
			o.card(card, "Chase", "0.00")
			v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": cash, "kind": "cash", "name": "Wallet", "balance": "20.00"})
			expect(t, find(v["accounts"], "id", cash), c.base, "currency")
			expect(t, find(v["accounts"], "id", card), c.base, "currency")

			v = o.addTx(txIn(uid(11), "expense", "100.00", bank, nil))
			expect(t, find(v["transactions"], "id", uid(11)), c.base, "currency")
			v = o.addTx(txIn(uid(12), "expense", "10.00", bank, map[string]any{"currency": "EUR"}))
			tx := find(v["transactions"], "id", uid(12))
			expect(t, tx, "EUR", "currency")
			expect(t, tx, nil, "approxTRY")
			if st := storedTx(t, o.stored(), uid(12)); st.ApproxTRY != nil {
				t.Fatalf("TL karşılığı saklanmamalı: %v", *st.ApproxTRY)
			}
			expect(t, balanceOf(t, v, bank), c.balance)
			// Toplamlar tabanda: banka, nakit 20, kart 0.
			expect(t, v, c.total, "dashboard", "netWorth", "value")

			// Önizleme: tabanın biriminde kur yok; başka birimde kur tabana göre, TL karşılığı yok.
			res := query(t, o.h, o.id, `{ transactionPreview(input: {kind: expense, amount: "40.00", date: "2026-09-20T10:00:00Z"}) { approxTRY fxRate } }`, nil)
			if get(res.Data, "transactionPreview", "approxTRY") != nil || get(res.Data, "transactionPreview", "fxRate") != nil {
				t.Fatalf("tabanda önizleme: %v %v", res.Data, res.Errors)
			}
			res = query(t, o.h, o.id, `{ transactionPreview(input: {kind: expense, amount: "40.00", date: "2026-09-20T10:00:00Z", currency: "EUR"}) { approxTRY fxRate } }`, nil)
			if get(res.Data, "transactionPreview", "approxTRY") != nil || get(res.Data, "transactionPreview", "fxRate") != c.fxRate {
				t.Fatalf("EUR önizleme: %v %v", res.Data, res.Errors)
			}

			// Borç ödemesi tabanda, başlıksız saklanır; görünümde kullanıcının dilinde.
			v = o.do(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", map[string]any{"id": uid(13), "debtID": card, "amount": "50.00", "fromAccountID": bank})
			pay := find(v["transactions"], "id", uid(13))
			expect(t, pay, c.base, "currency")
			expect(t, pay, "Chase payment", "title")
			if st := storedTx(t, o.stored(), uid(13)); st.Title != "" || st.Currency != c.base {
				t.Fatalf("saklanan ödeme: %+v", st)
			}
		})
	}
	// Kur tablosunda olmayan birim: hesaba etkisi hesaplanamaz, işlem reddedilir (kayıt yazılmaz).
	o := newOpsUser(t)
	o.do(`updateProfile(input: {country: "CA"})`)
	o.bank(uid(1), "Chequing", "100.00")
	if code, field := o.fails(`addTransaction(input: $in)`, "$in: TransactionFormInput!", txIn(uid(11), "expense", "10.00", uid(1), map[string]any{"currency": "JPY"})); code != "INVALID_INPUT" || field != "input.currency" {
		t.Fatalf("kuru olmayan birim: %s %s", code, field)
	}
}

// Hareket başlıkları: boş başlık boş saklanır, kullanıcının dilinde gösterilir;
// eski kaydın Türkçe varsayılanı boş sayılır; kullanıcının yazdığı kalır.
func TestTransactionTitlesFollowLanguage(t *testing.T) {
	o := newOpsUser(t)
	bank, card, savings := uid(1), uid(2), uid(3)
	o.bank(bank, "Maaş", "5000.00")
	o.card(card, "Chase", "0.00")
	o.bank(savings, "Savings", "0.00")
	o.addTx(txIn(uid(11), "expense", "10.00", bank, map[string]any{"title": "", "category": "market"}))
	o.addTx(txIn(uid(12), "income", "10.00", bank, map[string]any{"title": " "}))
	o.addTx(txIn(uid(13), "transfer", "10.00", bank, map[string]any{"title": "", "toAccountID": card}))
	o.addTx(txIn(uid(14), "transfer", "10.00", bank, map[string]any{"title": "", "toAccountID": savings}))
	o.addTx(txIn(uid(15), "expense", "10.00", bank, map[string]any{"title": "Kahve", "category": "food"}))
	// Uygulamanın gösterip geri gönderdiği varsayılan (Türkçe) de boş saklanır.
	o.addTx(txIn(uid(16), "expense", "10.00", bank, map[string]any{"title": "Yeme-içme", "category": "food"}))
	st := o.stored()
	for _, id := range []string{uid(11), uid(12), uid(13), uid(14), uid(16)} {
		if tx := storedTx(t, st, id); tx.Title != "" {
			t.Errorf("%s: saklanan başlık boş olmalı: %q", id, tx.Title)
		}
	}
	if tx := storedTx(t, st, uid(15)); tx.Title != "Kahve" {
		t.Fatalf("kullanıcı başlığı: %q", tx.Title)
	}
	// Eski sunucunun yazdığı kayıtlar: Türkçe varsayılanlar ve kullanıcının yazdığı.
	legacy := []store.Transaction{
		{ID: uid(21), Title: "Chase ödemesi", Kind: "transfer", Category: "other", AccountID: &bank, ToAccountID: &card, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		{ID: uid(22), Title: "Savings transferi", Kind: "transfer", Category: "other", AccountID: &bank, ToAccountID: &savings, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		{ID: uid(23), Title: "Gelir", Kind: "income", Category: "income", AccountID: &bank, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		{ID: uid(24), Title: "Market", Kind: "expense", Category: "market", AccountID: &bank, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		{ID: uid(25), Title: "Transfer", Kind: "transfer", Category: "other", AccountID: &bank, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		// Kategori sonradan değişmiş: "Market" artık varsayılan değil, kullanıcının metni sayılır.
		{ID: uid(26), Title: "Market", Kind: "expense", Category: "food", AccountID: &bank, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
		{ID: uid(27), Title: "Garanti ödemesi", Kind: "transfer", Category: "other", AccountID: &bank, ToAccountID: &card, Amount: "5.00", Currency: "TRY", Date: now, Source: "manual"},
	}
	if _, _, err := o.st.ApplyFinanceChanges(context.Background(), o.id, store.FinanceChanges{UpsertTransactions: legacy}, now); err != nil {
		t.Fatal(err)
	}
	titles := func() map[string]any {
		t.Helper()
		v := o.view()
		out := map[string]any{}
		for i := 11; i <= 27; i++ {
			if tx := find(v["transactions"], "id", uid(i)); tx != nil {
				out[uid(i)] = tx["title"]
			}
		}
		return out
	}
	want := func(lang string, w map[int]string) {
		t.Helper()
		got := titles()
		for i, title := range w {
			if got[uid(i)] != title {
				t.Errorf("%s %d: %v, beklenen %q", lang, i, got[uid(i)], title)
			}
		}
	}
	// Eski kullanıcı (ülke ve dil yok): bugünkü Türkçe başlıklar.
	want("tr", map[int]string{11: "Market", 12: "Gelir", 13: "Chase ödemesi", 14: "Savings transferi", 15: "Kahve", 16: "Yeme-içme",
		21: "Chase ödemesi", 22: "Savings transferi", 23: "Gelir", 24: "Market", 25: "Transfer", 26: "Market", 27: "Garanti ödemesi"})
	o.do(`updateProfile(input: {locale: "en-US"})`)
	want("en", map[int]string{11: "Groceries", 12: "Income", 13: "Chase payment", 14: "Transfer to Savings", 15: "Kahve", 16: "Food & dining",
		21: "Chase payment", 22: "Transfer to Savings", 23: "Income", 24: "Groceries", 25: "Transfer", 26: "Market", 27: "Garanti ödemesi"})
	o.do(`updateProfile(input: {locale: "fr-CA"})`)
	want("fr-CA", map[int]string{11: "Épicerie", 12: "Revenu", 13: "Paiement Chase", 14: "Virement vers Savings", 16: "Restaurants", 25: "Virement"})

	// Eski yol (finance) aynı başlıkları gösterir.
	res := query(t, o.h, o.id, `{ finance { transactions { id title } } }`, nil)
	if tx := find(get(res.Data, "finance", "transactions"), "id", uid(21)); tx == nil || tx["title"] != "Paiement Chase" {
		t.Fatalf("finance başlığı: %v", tx)
	}

	// Düzenleme: gösterilen varsayılanı geri göndermek başlığı kullanıcı metnine çevirmez.
	o.do(`updateProfile(input: {locale: "en-US"})`)
	in := txIn(uid(11), "expense", "12.00", bank, map[string]any{"title": "Groceries", "category": "market"})
	o.do(`updateTransaction(input: $in)`, "$in: TransactionFormInput!", in)
	if tx := storedTx(t, o.stored(), uid(11)); tx.Title != "" || tx.Amount != "12.00" {
		t.Fatalf("düzenlenen varsayılan başlık: %+v", tx)
	}
	// Kategori değişince eski varsayılan da boş sayılır (başlık yeni kategoriyi izler).
	in = txIn(uid(11), "expense", "12.00", bank, map[string]any{"title": "Groceries", "category": "food"})
	v := o.do(`updateTransaction(input: $in)`, "$in: TransactionFormInput!", in)
	expect(t, find(v["transactions"], "id", uid(11)), "Food & dining", "title")
	// Geri alma (restore) görünümdeki varsayılan başlıkla gelir; boş saklanır.
	raw := rawTx(t, v, uid(13))
	o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(13))
	v = o.do(`restoreTransaction(transaction: $tx)`, "$tx: TransactionInput!", raw)
	expect(t, find(v["transactions"], "id", uid(13)), "Chase payment", "title")
	if tx := storedTx(t, o.stored(), uid(13)); tx.Title != "" {
		t.Fatalf("geri alınan başlık: %q", tx.Title)
	}

	// Rapor: yer listesi gösterilen başlıkla.
	r := report(t, o.h, o.id, "month")
	if find(r["merchants"], "title", "Food & dining") == nil || find(r["merchants"], "title", "Groceries") == nil {
		t.Fatalf("rapor yerleri: %v", r["merchants"])
	}
}

// Boş başlıklı tekrarlayan hareketin açtığı seri kullanıcının dilinde varsayılan adı alır ve sonraki boş başlıklı hareketle eşleşir.
func TestRecurringFromUntitledTransaction(t *testing.T) {
	o := newOpsUser(t)
	o.do(`updateProfile(input: {locale: "en-US", country: "US"})`)
	bank := uid(1)
	o.bank(bank, "Checking", "5000.00")
	v := o.addTx(txIn(uid(11), "expense", "80.00", bank, map[string]any{"title": "", "category": "bills", "isRecurring": true,
		"recurringID": uid(31), "date": "2026-09-05T10:00:00Z"}))
	r := find(v["recurring"], "id", uid(31))
	if r == nil || r["title"] != "Bills & utilities" || r["nextDate"] != "2026-10-05T10:00:00Z" {
		t.Fatalf("seri: %v", r)
	}
	// Sonraki ayın boş başlıklı faturası seriyi ilerletir (gösterilen başlıkla eşleşir).
	o.now = now.AddDate(0, 0, 14) // 10 Ekim
	v = o.addTx(txIn(uid(12), "expense", "80.00", bank, map[string]any{"title": "", "category": "bills", "date": "2026-10-05T10:00:00Z"}))
	if r := find(v["recurring"], "id", uid(31)); r == nil || r["nextDate"] != "2026-11-05T10:00:00Z" {
		t.Fatalf("eşleşen hareket seriyi ilerletmeli: %v", r)
	}
}

// Eski kaydın Türkçe hesap varsayılanları API'de temizlenir; kullanıcının
// yazdığı kalır; formla düzenlenen eski kayıt yeni biçimde saklanır.
func TestLegacyAccountDefaults(t *testing.T) {
	o := newOpsUser(t)
	note := func(s string) *string { return &s }
	legacy := []store.Account{
		{ID: uid(1), Name: "Cüzdan", Institution: "Nakit", Kind: "cash", Balance: "100.00", Currency: "TRY", Note: note("Elle güncelleniyor"), IsManual: true},
		{ID: uid(2), Name: "Fon", Institution: "Aracı kurum", Kind: "investment", Balance: "100.00", Currency: "TRY", Note: note("Fon ve hisse"), IsManual: true},
		{ID: uid(3), Name: "Ablam", Institution: "Kişisel", Kind: "person", Balance: "100.00", Currency: "TRY", Note: note("Faizsiz · tarih yok")},
		{ID: uid(4), Name: "Annem", Institution: "Kişisel", Kind: "person", Balance: "100.00", Currency: "TRY", Note: note("Faizsiz · Aralık sonu")},
		// Başka türde aynı metinler kullanıcınındır.
		{ID: uid(5), Name: "Kasa", Institution: "Nakit", Kind: "bank", Balance: "100.00", Currency: "TRY", Note: note("Elle güncelleniyor")},
		{ID: uid(6), Name: "Borç", Institution: "Kişisel", Kind: "loan", Balance: "100.00", Currency: "TRY", Note: note("Faizsiz · tarih yok")},
	}
	if _, _, err := o.st.ApplyFinanceChanges(context.Background(), o.id, store.FinanceChanges{UpsertAccounts: legacy}, now); err != nil {
		t.Fatal(err)
	}
	check := func(accounts any, id, institution string, note any) {
		t.Helper()
		a := find(accounts, "id", id)
		if a["institution"] != institution || a["note"] != note {
			t.Errorf("%s: %q %v, beklenen %q %v", id, a["institution"], a["note"], institution, note)
		}
	}
	for name, accounts := range map[string]any{
		"financeView": o.view()["accounts"],
		"finance":     get(query(t, o.h, o.id, `{ finance { accounts { id institution note } } }`, nil).Data, "finance", "accounts"),
	} {
		t.Run(name, func(t *testing.T) {
			check(accounts, uid(1), "", nil)
			check(accounts, uid(2), "", "Fon ve hisse")
			check(accounts, uid(3), "", nil)
			check(accounts, uid(4), "", "Aralık sonu")
			check(accounts, uid(5), "Nakit", "Elle güncelleniyor")
			check(accounts, uid(6), "Kişisel", "Faizsiz · tarih yok")
		})
	}
	// Formla düzenlenen eski nakit hesabı yeni biçimde saklanır.
	o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": uid(1), "kind": "cash", "name": "Cüzdan", "balance": "90.00"})
	for _, a := range o.stored().Accounts {
		if a.ID == uid(1) && (a.Institution != "" || a.Note != nil) {
			t.Fatalf("düzenlenen eski hesap: %+v", a)
		}
	}
	// Kişi borcunun notu yazıldığı gibi.
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": uid(7), "kind": "person", "name": "Ali", "balance": "50.00", "note": " Ekim sonu "})
	check(v["accounts"], uid(7), "", "Ekim sonu")
	// Yatırımda kurum yazılmadıysa boş kalır.
	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": uid(8), "kind": "investment", "name": "ETF", "balance": "50.00"})
	check(v["accounts"], uid(8), "", nil)
}
