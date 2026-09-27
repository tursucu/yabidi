package reminder

import (
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

func loc(t *testing.T, name string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func ptr[T any](v T) *T { return &v }

func dec(s string) decimal.Decimal { return decimal.MustParse(s) }

func profile(tz string) store.FinanceProfile {
	p := store.FinanceProfilePatch{}.Resolve("")
	p.TimeZone = tz
	return p
}

const (
	cardID = "0A000000-0000-0000-0000-000000000005"
	loanID = "0A000000-0000-0000-0000-000000000007"
)

func card(due time.Time) store.Account {
	return store.Account{ID: cardID, Name: "Garanti Bonus", Institution: "Garanti BBVA", Kind: "creditCard",
		Balance: dec("8742.30"), Currency: "TRY", MinimumPayment: dec("1748.46").Ptr(), NextPaymentAmount: dec("2190.00").Ptr(),
		NextPaymentDate: &due}
}

func keys(rs []Reminder) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Key)
	}
	return strings.Join(out, " ")
}

func TestPaymentRemindersInUserTimeZone(t *testing.T) {
	ist, ny := loc(t, "Europe/Istanbul"), loc(t, "America/New_York")
	due := time.Date(2026, 10, 12, 12, 0, 0, 0, ist) // 09:00Z
	in := Input{Profile: profile("Europe/Istanbul"), Accounts: []store.Account{card(due)}}
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }

	if got := Plan(in, at("2026-10-09T05:59:59Z")); len(got) != 0 {
		t.Fatalf("09:00'dan önce gitmemeli: %s", keys(got))
	}
	got := Plan(in, at("2026-10-09T06:05:00Z")) // İstanbul 09:05
	if len(got) != 1 {
		t.Fatalf("üç gün önce 09:00: %s", keys(got))
	}
	r := got[0]
	want := Reminder{
		Key: "payment:" + cardID + ":2026-10-12:d3", At: time.Date(2026, 10, 9, 9, 0, 0, 0, ist),
		Kind: "payment", Tone: "warning",
		Title: "Garanti Bonus son ödeme 3 gün sonra",
		Body:  "Asgari 1.748,46\u00a0₺ · son gün 12 Eki",
		Link:  "yabidi://debt/" + cardID,
	}
	if r.Key != want.Key || !r.At.Equal(want.At) || r.Kind != want.Kind || r.Tone != want.Tone || r.Title != want.Title ||
		r.Body != want.Body || r.Link != want.Link {
		t.Fatalf("hatırlatma:\n%+v\n%+v", r, want)
	}
	// 24 saatten eski gönderilmez; son gün 09:00'da ikincisi.
	if got := Plan(in, at("2026-10-10T06:00:01Z")); len(got) != 0 {
		t.Fatalf("24 saatten eski: %s", keys(got))
	}
	if got := Plan(in, at("2026-10-10T06:00:00Z")); len(got) != 1 {
		t.Fatalf("tam 24 saat: %s", keys(got))
	}
	got = Plan(in, at("2026-10-12T06:00:00Z"))
	if len(got) != 1 || got[0].Key != "payment:"+cardID+":2026-10-12:d0" || got[0].Title != "Garanti Bonus son ödeme bugün" {
		t.Fatalf("son gün: %+v", got)
	}

	// New York: aynı an yerelde 09:00 olunca (13:00Z).
	in.Profile = profile("America/New_York")
	if got := Plan(in, at("2026-10-09T06:05:00Z")); len(got) != 0 {
		t.Fatalf("New York'ta henüz 02:05: %s", keys(got))
	}
	got = Plan(in, at("2026-10-09T13:00:00Z"))
	if len(got) != 1 || !got[0].At.Equal(time.Date(2026, 10, 9, 9, 0, 0, 0, ny)) || got[0].Key != "payment:"+cardID+":2026-10-12:d3" {
		t.Fatalf("New York: %+v", got)
	}
	// Son gün yerel takvime göre: 12 Eki 02:00Z İstanbul'da 12'si, New York'ta 11'i.
	in.Accounts = []store.Account{card(time.Date(2026, 10, 12, 2, 0, 0, 0, time.UTC))}
	if got := Plan(in, at("2026-10-08T13:00:00Z")); len(got) != 1 || got[0].Key != "payment:"+cardID+":2026-10-11:d3" ||
		!strings.HasSuffix(got[0].Body, "son gün 11 Eki") {
		t.Fatalf("New York'ta son gün 11 Ekim: %+v", got)
	}
	in.Profile = profile("Europe/Istanbul")
	if got := Plan(in, at("2026-10-09T06:00:00Z")); len(got) != 1 || got[0].Key != "payment:"+cardID+":2026-10-12:d3" {
		t.Fatalf("İstanbul'da son gün 12 Ekim: %+v", got)
	}
}

func TestPaymentReminderRules(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	now := time.Date(2026, 9, 28, 9, 5, 0, 0, ist)
	due := time.Date(2026, 10, 1, 12, 0, 0, 0, ist) // 3 gün sonra
	loan := store.Account{ID: loanID, Name: "İhtiyaç kredisi", Institution: "Akbank", Kind: "loan", Balance: dec("38200.00"),
		Currency: "TRY", MinimumPayment: dec("2130.00").Ptr(), NextPaymentAmount: dec("2130.00").Ptr(), NextPaymentDate: &due}
	archived := card(due)
	archived.ID, archived.IsArchived = "0A000000-0000-0000-0000-00000000000A", true
	paid := card(due)
	paid.ID, paid.Balance = "0A000000-0000-0000-0000-00000000000B", dec("0.00")
	noDate := card(due)
	noDate.ID, noDate.NextPaymentDate = "0A000000-0000-0000-0000-00000000000C", nil
	bank := store.Account{ID: "0A000000-0000-0000-0000-00000000000D", Name: "Maaş", Kind: "bank", Balance: dec("100"), Currency: "TRY", NextPaymentDate: &due}
	person := store.Account{ID: "0A000000-0000-0000-0000-00000000000E", Name: "Annem", Kind: "person", Balance: dec("500"), Currency: "TRY", NextPaymentDate: &due}
	bare := card(due)
	bare.ID, bare.Name, bare.MinimumPayment, bare.NextPaymentAmount = "0A000000-0000-0000-0000-00000000000F", "Kart", nil, nil
	usd := card(due)
	usd.ID, usd.Name, usd.Currency, usd.MinimumPayment = "0A000000-0000-0000-0000-000000000010", "Dolar kart", "USD", nil

	in := Input{Profile: profile("Europe/Istanbul"), Accounts: []store.Account{loan, archived, paid, noDate, bank, person, bare, usd}}
	got := Plan(in, now)
	if len(got) != 3 {
		t.Fatalf("yalnızca kredi ve iki kart: %s", keys(got))
	}
	byKey := map[string]Reminder{}
	for _, r := range got {
		byKey[r.Key] = r
	}
	l := byKey["payment:"+loanID+":2026-10-01:d3"]
	if l.Title != "İhtiyaç kredisi taksiti 3 gün sonra" || l.Body != "Taksit 2.130,00\u00a0₺ · son gün 1 Eki" {
		t.Fatalf("kredi: %+v", l)
	}
	if b := byKey["payment:"+bare.ID+":2026-10-01:d3"]; b.Body != "Borç 8.742,30\u00a0₺ · son gün 1 Eki" {
		t.Fatalf("tutarsız kart borcu göstermeli: %+v", b)
	}
	if u := byKey["payment:"+usd.ID+":2026-10-01:d3"]; u.Body != "Ödeme 2.190,00\u00a0$ · son gün 1 Eki" {
		t.Fatalf("dolar kart: %+v", u)
	}

	// paymentReminderDays 0: yalnızca son gün; 1: bir gün önce ve son gün.
	in.Accounts = []store.Account{loan}
	in.Profile.PaymentReminderDays = 0
	if got := Plan(in, now); len(got) != 0 {
		t.Fatalf("0 gün: yalnızca son gün: %s", keys(got))
	}
	if got := Plan(in, time.Date(2026, 10, 1, 9, 0, 0, 0, ist)); keys(got) != "payment:"+loanID+":2026-10-01:d0" {
		t.Fatalf("son gün: %s", keys(got))
	}
	in.Profile.PaymentReminderDays = 1
	if got := Plan(in, time.Date(2026, 9, 30, 9, 30, 0, 0, ist)); keys(got) != "payment:"+loanID+":2026-10-01:d1" || got[0].Title != "İhtiyaç kredisi taksiti yarın" {
		t.Fatalf("1 gün: %+v", got)
	}
	in.Profile.NotifyPayments = false
	if got := Plan(in, time.Date(2026, 10, 1, 9, 0, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("notifyPayments kapalı: %s", keys(got))
	}
}

func TestRecurringReminders(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	rent := store.RecurringPayment{ID: "0E000000-0000-0000-0000-000000000002", Title: "Kira", Amount: dec("12500.00"),
		Category: "home", Frequency: "monthly", NextDate: time.Date(2026, 10, 5, 12, 0, 0, 0, ist)}
	music := store.RecurringPayment{ID: "0E000000-0000-0000-0000-000000000004", Title: "Müzik aboneliği", Amount: dec("59.99"),
		Category: "entertainment", Frequency: "monthly", IsSubscription: true, NextDate: rent.NextDate,
		AccountID: ptr("0A000000-0000-0000-0000-000000000009")}
	paused := rent
	paused.ID, paused.IsPaused = "0E000000-0000-0000-0000-000000000005", true
	salary := rent
	salary.ID, salary.IsIncome, salary.Title = "0E000000-0000-0000-0000-000000000006", true, "Maaş"
	eur := store.Account{ID: "0A000000-0000-0000-0000-000000000009", Name: "Euro hesabı", Kind: "bank", Balance: dec("10"), Currency: "EUR"}
	in := Input{Profile: profile("Europe/Istanbul"), Recurring: []store.RecurringPayment{rent, music, paused, salary},
		Accounts: []store.Account{eur}}
	if got := Plan(in, time.Date(2026, 10, 4, 8, 59, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("09:00'dan önce: %s", keys(got))
	}
	got := Plan(in, time.Date(2026, 10, 4, 9, 0, 0, 0, ist))
	if keys(got) != "recurring:0E000000-0000-0000-0000-000000000002:2026-10-05:d1 recurring:0E000000-0000-0000-0000-000000000004:2026-10-05:d1" {
		t.Fatalf("anahtarlar: %s", keys(got))
	}
	if r := got[0]; r.Title != "Kira ödemesi yarın" || r.Body != "12.500,00\u00a0₺ · aylık ödeme" || r.Kind != "payment" ||
		r.Tone != "warning" || r.Link != "yabidi://recurring" {
		t.Fatalf("kira: %+v", r)
	}
	if r := got[1]; r.Title != "Müzik aboneliği ödemesi yarın" || r.Body != "59,99\u00a0€ · aylık abonelik" {
		t.Fatalf("abonelik (hesabın para birimiyle): %+v", r)
	}
}

// Ad varsa her hatırlatma adla başlar: ödeme ve bütçede başlık, haftalık özette gövde.
func TestRemindersStartWithName(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	due := time.Date(2026, 10, 12, 12, 0, 0, 0, ist)
	rent := store.RecurringPayment{ID: "0E000000-0000-0000-0000-000000000002", Title: "Kira", Amount: dec("12500.00"),
		Category: "home", Frequency: "monthly", NextDate: time.Date(2026, 10, 10, 12, 0, 0, 0, ist)}
	budgets := []store.Budget{
		{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("3000.00")},
		{ID: "0D000000-0000-0000-0000-000000000007", Category: "entertainment", Limit: dec("1500.00")},
	}
	txs := []store.Transaction{
		expense("food", "2460.00", time.Date(2026, 10, 5, 12, 0, 0, 0, ist)),
		expense("entertainment", "1720.00", time.Date(2026, 10, 6, 12, 0, 0, 0, ist)),
	}
	in := Input{Profile: profile("Europe/Istanbul"), Accounts: []store.Account{card(due)},
		Recurring: []store.RecurringPayment{rent}, Budgets: budgets, Transactions: txs}
	in.Profile.UserName = "Mehmet"
	in.Profile.NotifyWeekly = true
	byKey := map[string]Reminder{}
	for _, r := range Plan(in, time.Date(2026, 10, 9, 9, 0, 0, 0, ist)) {
		byKey[r.Key] = r
	}
	want := map[string]string{
		"payment:" + cardID + ":2026-10-12:d3":    "Mehmet, Garanti Bonus son ödeme 3 gün sonra",
		"recurring:" + rent.ID + ":2026-10-10:d1": "Mehmet, Kira ödemesi yarın",
		"budget:food:2026-10:80":                  "Mehmet, Yeme-içme bütçesinin %82’si doldu",
		"budget:entertainment:2026-10:100":        "Mehmet, Eğlence bütçesi aşıldı",
	}
	for key, title := range want {
		if r, ok := byKey[key]; !ok || r.Title != title {
			t.Errorf("%s: %q, beklenen %q", key, r.Title, title)
		}
	}
	// Gövdeler adsız kalır.
	if b := byKey["payment:"+cardID+":2026-10-12:d3"].Body; b != "Asgari 1.748,46 ₺ · son gün 12 Eki" {
		t.Errorf("ödeme gövdesi: %q", b)
	}
	week := Plan(Input{Profile: in.Profile, Transactions: []store.Transaction{
		expense("market", "642.50", time.Date(2026, 10, 6, 12, 0, 0, 0, ist))}}, time.Date(2026, 10, 11, 19, 0, 0, 0, ist))
	if len(week) != 1 || week[0].Title != "Haftalık özet" ||
		week[0].Body != "Mehmet, bu hafta 642,50 ₺ harcadın; en çok Market (642,50 ₺)." {
		t.Fatalf("haftalık özet: %+v", week)
	}
	empty := Plan(Input{Profile: in.Profile}, time.Date(2026, 10, 11, 19, 0, 0, 0, ist))
	if len(empty) != 1 || empty[0].Body != "Mehmet, bu hafta harcama kaydın yok." {
		t.Fatalf("boş hafta: %+v", empty)
	}
}

func budgetInput(tz string, budgets []store.Budget, txs []store.Transaction) Input {
	return Input{Profile: profile(tz), Budgets: budgets, Transactions: txs}
}

func expense(category, amount string, at time.Time) store.Transaction {
	return store.Transaction{Kind: "expense", Category: category, Amount: dec(amount), Date: at, Currency: "TRY"}
}

// withCurrency hareketlerin verilen birimdeki kopyasıdır.
func withCurrency(txs []store.Transaction, currency string) []store.Transaction {
	out := make([]store.Transaction, len(txs))
	for i, tx := range txs {
		tx.Currency = currency
		out[i] = tx
	}
	return out
}

func TestBudgetThresholds(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	sep := func(d int) time.Time { return time.Date(2026, 9, d, 12, 0, 0, 0, ist) }
	budgets := []store.Budget{
		{ID: "0D000000-0000-0000-0000-000000000001", Category: "home", Limit: dec("12500.00"), IsFixed: true},
		{ID: "0D000000-0000-0000-0000-000000000002", Category: "market", Limit: dec("6000.00")},
		{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("3000.00")},
		{ID: "0D000000-0000-0000-0000-000000000007", Category: "entertainment", Limit: dec("1500.00")},
		{ID: "0D000000-0000-0000-0000-000000000009", Category: "education", Limit: dec("0.00")},
	}
	txs := []store.Transaction{
		expense("home", "12500.00", sep(1)),
		expense("market", "4210.00", sep(10)),
		expense("food", "2000.00", sep(5)),
		expense("food", "460.00", sep(25)),
		expense("food", "900.00", time.Date(2026, 8, 31, 12, 0, 0, 0, ist)), // geçen ay
		{Kind: "transfer", Category: "food", Amount: dec("900.00"), Date: sep(20)},
		{Kind: "income", Category: "food", Amount: dec("900.00"), Date: sep(20)},
		expense("entertainment", "1720.00", sep(12)),
		expense("education", "10.00", sep(12)),
	}
	now := time.Date(2026, 9, 26, 10, 12, 0, 0, ist)
	got := Plan(budgetInput("Europe/Istanbul", budgets, txs), now)
	if keys(got) != "budget:entertainment:2026-09:100 budget:food:2026-09:80" {
		t.Fatalf("eşikler: %s", keys(got))
	}
	over, warn := got[0], got[1]
	// Metinler MockData bildirimleriyle aynı (tutarın önünde bölünmez boşluk).
	if over.Title != "Eğlence bütçesi aşıldı" || over.Body != "1.720 / 1.500\u00a0₺" || over.Kind != "budget" || over.Tone != "over" ||
		over.Link != "yabidi://budget" || !over.At.Equal(now) {
		t.Fatalf("aşım: %+v", over)
	}
	if warn.Title != "Yeme-içme bütçesinin %82’si doldu" || warn.Body != "Ay sonuna 4 gün var, 540\u00a0₺ kaldı." || warn.Tone != "warning" {
		t.Fatalf("uyarı: %+v", warn)
	}
	// Tam %80 uyarıdır, 1 kuruş altı değil; limit tam dolunca bütçe doldu der.
	cases := map[string]string{"2399.99": "", "2400.00": "budget:food:2026-09:80", "3000.00": "budget:food:2026-09:80", "3000.01": "budget:food:2026-09:100"}
	for spent, want := range cases {
		got := Plan(budgetInput("Europe/Istanbul", budgets[2:3], []store.Transaction{expense("food", spent, sep(3))}), now)
		if keys(got) != want {
			t.Errorf("%s: %q, beklenen %q", spent, keys(got), want)
		}
	}
	full := Plan(budgetInput("Europe/Istanbul", budgets[2:3], []store.Transaction{expense("food", "3000.00", sep(3))}), now)
	if full[0].Title != "Yeme-içme bütçesinin %100’ü doldu" || full[0].Body != "Ay sonuna 4 gün var, bütçe doldu." {
		t.Fatalf("tam dolu: %+v", full[0])
	}
	last := Plan(budgetInput("Europe/Istanbul", budgets[2:3], []store.Transaction{expense("food", "2500.50", sep(3))}),
		time.Date(2026, 9, 30, 20, 0, 0, 0, ist))
	if last[0].Body != "Ayın son günü, 499,50\u00a0₺ kaldı." || last[0].Title != "Yeme-içme bütçesinin %83’ü doldu" {
		t.Fatalf("ayın son günü: %+v", last[0])
	}
	in := budgetInput("Europe/Istanbul", budgets, txs)
	in.Profile.NotifyBudget = false
	if got := Plan(in, now); len(got) != 0 {
		t.Fatalf("notifyBudget kapalı: %s", keys(got))
	}
}

func TestBudgetMonthFollowsTimeZone(t *testing.T) {
	budgets := []store.Budget{{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("1000.00")}}
	txs := []store.Transaction{
		expense("food", "850.00", time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)),
		expense("food", "200.00", time.Date(2026, 9, 30, 22, 30, 0, 0, time.UTC)), // İstanbul'da 1 Ekim, New York'ta 30 Eylül
	}
	now := time.Date(2026, 10, 1, 2, 0, 0, 0, time.UTC) // İstanbul 1 Ekim 05:00, New York 30 Eylül 22:00
	if got := Plan(budgetInput("Europe/Istanbul", budgets, txs), now); len(got) != 0 {
		t.Fatalf("İstanbul'da Ekim: %%20 harcandı, bildirim yok: %s", keys(got))
	}
	got := Plan(budgetInput("America/New_York", budgets, txs), now)
	if keys(got) != "budget:food:2026-09:100" || got[0].Body != "1.050 / 1.000\u00a0₺" {
		t.Fatalf("New York'ta Eylül aşıldı: %+v", got)
	}
}

func TestWeeklySummary(t *testing.T) {
	ist := loc(t, "Europe/Istanbul")
	txs := []store.Transaction{
		expense("market", "642.50", time.Date(2026, 9, 26, 14, 32, 0, 0, ist)),
		expense("market", "1200.00", time.Date(2026, 9, 21, 0, 0, 0, 0, ist)), // Pazartesi: haftanın ilk anı
		expense("food", "400.00", time.Date(2026, 9, 27, 18, 0, 0, 0, ist)),
		expense("food", "999.00", time.Date(2026, 9, 20, 23, 59, 0, 0, ist)), // önceki hafta
		{Kind: "transfer", Category: "other", Amount: dec("5000"), Date: time.Date(2026, 9, 23, 9, 0, 0, 0, ist)},
	}
	in := Input{Profile: profile("Europe/Istanbul"), Transactions: txs}
	in.Profile.NotifyWeekly = true
	if got := Plan(in, time.Date(2026, 9, 27, 18, 59, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("Pazar 19:00'dan önce: %s", keys(got))
	}
	got := Plan(in, time.Date(2026, 9, 27, 19, 0, 0, 0, ist))
	if len(got) != 1 {
		t.Fatalf("Pazar 19:00: %s", keys(got))
	}
	r := got[0]
	if r.Key != "weekly:2026-09-27" || r.Kind != "assistant" || r.Tone != "normal" || r.Link != "yabidi://report" ||
		r.Title != "Haftalık özet" || r.Body != "Bu hafta 2.242,50\u00a0₺ harcadın; en çok Market (1.842,50\u00a0₺)." {
		t.Fatalf("özet: %+v", r)
	}
	// Pazartesi 18:59 hâlâ 24 saat içinde; 19:01 değil.
	if got := Plan(in, time.Date(2026, 9, 28, 18, 59, 0, 0, ist)); keys(got) != "weekly:2026-09-27" {
		t.Fatalf("24 saat içinde: %s", keys(got))
	}
	if got := Plan(in, time.Date(2026, 9, 28, 19, 1, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("24 saatten eski: %s", keys(got))
	}
	// New York'ta Pazar 19:00 = 23:00Z.
	in.Profile.TimeZone = "America/New_York"
	if got := Plan(in, time.Date(2026, 9, 27, 19, 0, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("New York'ta henüz Pazar 12:00: %s", keys(got))
	}
	in.Profile.TimeZone = "Europe/Istanbul"
	in.Transactions = nil
	if got := Plan(in, time.Date(2026, 9, 27, 20, 0, 0, 0, ist)); len(got) != 1 || got[0].Body != "Bu hafta harcama kaydın yok." {
		t.Fatalf("boş hafta: %+v", got)
	}
	in.Profile.NotifyWeekly = false
	if got := Plan(in, time.Date(2026, 9, 27, 20, 0, 0, 0, ist)); len(got) != 0 {
		t.Fatalf("notifyWeekly kapalı (varsayılan): %s", keys(got))
	}
}

// TestWeeklySummaryWeekStart hafta ülkeye göre başlar: ABD ve Kanada'da hafta
// Pazar başlar, özet Cumartesi 19:00'da Pazar–Cumartesi haftasınındır.
func TestWeeklySummaryWeekStart(t *testing.T) {
	ny := loc(t, "America/New_York")
	at := func(d, h int) time.Time { return time.Date(2026, 9, d, h, 0, 0, 0, ny) }
	txs := []store.Transaction{
		expense("market", "100.00", at(20, 0)), // Pazar 00:00: haftanın ilk anı
		expense("food", "50.00", at(26, 12)),   // Cumartesi
		expense("food", "777.00", at(19, 23)),  // önceki Cumartesi: önceki hafta
		expense("market", "999.00", at(27, 9)), // sonraki Pazar: sonraki hafta
	}
	for _, currency := range []string{"USD", "CAD"} {
		// Hareketler kullanıcının biriminde (toplamlar taban para birimine çevrilir).
		in := Input{Profile: profile("America/New_York"), Transactions: withCurrency(txs, currency)}
		in.Profile.NotifyWeekly, in.Profile.BaseCurrency = true, currency
		if got := Plan(in, at(26, 18).Add(59*time.Minute)); len(got) != 0 {
			t.Fatalf("%s: Cumartesi 19:00'dan önce: %s", currency, keys(got))
		}
		got := Plan(in, at(26, 19))
		if keys(got) != "weekly:2026-09-26" || !strings.HasPrefix(got[0].Body, "Bu hafta 150") {
			t.Fatalf("%s: Cumartesi 19:00 özeti: %+v", currency, got)
		}
		// Pazar 19:01: yeni hafta başladı, Cumartesi özeti 24 saatten eski; Pazar özeti yok.
		if got := Plan(in, at(27, 19).Add(time.Minute)); len(got) != 0 {
			t.Fatalf("%s: Pazar 19:01: %s", currency, keys(got))
		}
	}
	// Türkiye (taban TRY) aynı saat diliminde de Pazartesi başlar: özet Pazar 19:00.
	in := Input{Profile: profile("America/New_York"), Transactions: txs}
	in.Profile.NotifyWeekly = true
	if got := Plan(in, at(26, 19)); len(got) != 0 {
		t.Fatalf("TR Cumartesi: %s", keys(got))
	}
	if got := Plan(in, at(27, 19)); keys(got) != "weekly:2026-09-27" || !strings.HasPrefix(got[0].Body, "Bu hafta 1.049") { // 50 + 999
		t.Fatalf("TR Pazar 19:00: %+v", got)
	}
}

func TestTextHelpers(t *testing.T) {
	long := strings.Repeat("ş", 70)
	if got := clipName(long); len([]rune(got)) != maxName || !strings.HasSuffix(got, "…") {
		t.Fatalf("kırpma: %q", got)
	}
	if clipName("  Garanti   Bonus ") != "Garanti Bonus" {
		t.Fatal("boşluklar tekleşmeli")
	}
	d := due{kind: dueCard, id: cardID, title: long, day: time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC),
		amount: dec("1"), amountKind: amountMinimum, currency: "TRY"}
	// Uzun hesap adı ve uzun kişi adıyla da başlık eşitlemedeki 200 karakteri aşmaz.
	if r := debtReminder(d, 3, d.day, time.UTC, strings.Repeat("ç", 200)); len([]rune(r.Title)) > 200 {
		t.Fatalf("başlık eşitleme sınırını aşmamalı: %d", len([]rune(r.Title)))
	}
	if greet("  Ayşe   Nur ", "Kira ödemesi yarın") != "Ayşe Nur, Kira ödemesi yarın" || greet(" ", "x") != "x" {
		t.Fatal("ad boşlukları tekleşmeli; boş ad metne eklenmez")
	}
	if !uuidOK(newUUID()) {
		t.Fatal("bildirim kimliği UUID olmalı")
	}
}

func uuidOK(s string) bool {
	if len(s) != 36 || strings.ToUpper(s) != s {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789ABCDEF", c) {
				return false
			}
		}
	}
	return s[14] == '4'
}
