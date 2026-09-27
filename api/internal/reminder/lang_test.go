package reminder

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Hatırlatma metinleri kullanıcının dilinde (i18n): İngilizce (ABD, Kanada),
// Fransızca (Kanada, Fransa). Türkçe metinler rules_test.go'dadır (bugünküyle aynı).

// localProfile dili, ülkesi ve saat dilimi verilmiş profil; taban para birimi ülkeden
// (currency boş değilse kullanıcının seçimi).
func localProfile(locale, country, tz, currency string) store.FinanceProfile {
	patch := store.FinanceProfilePatch{Locale: &locale, Country: &country, TimeZone: &tz}
	if currency != "" {
		patch.BaseCurrency = &currency
	}
	return patch.Resolve("")
}

func byKey(rs []Reminder) map[string]Reminder {
	out := map[string]Reminder{}
	for _, r := range rs {
		out[r.Key] = r
	}
	return out
}

// check başlık ve gövdeyi karşılaştırır.
func check(t *testing.T, got map[string]Reminder, key, title, body string) {
	t.Helper()
	r, ok := got[key]
	if !ok {
		keys := make([]string, 0, len(got))
		for k := range got {
			keys = append(keys, k)
		}
		t.Fatalf("%s yok; olanlar: %s", key, strings.Join(keys, " "))
	}
	if r.Title != title || r.Body != body {
		t.Errorf("%s:\n  %q / %q\nbeklenen\n  %q / %q", key, r.Title, r.Body, title, body)
	}
}

const (
	loanID2   = "0A000000-0000-0000-0000-000000000021"
	loanID3   = "0A000000-0000-0000-0000-000000000022"
	cardID2   = "0A000000-0000-0000-0000-000000000023"
	cardID3   = "0A000000-0000-0000-0000-000000000024"
	cadCardID = "0A000000-0000-0000-0000-000000000025"
)

// debtAccounts kart ve kredi çeşitleri: asgarili, taksitli, tutarsız kredi, tutarsız kart, yalnızca sonraki ödemesi olan kart.
func debtAccounts(due time.Time, currency string) []store.Account {
	return []store.Account{
		{ID: cardID, Name: "Chase Freedom", Kind: "creditCard", Balance: dec("1250.00"), Currency: currency,
			MinimumPayment: dec("87.40").Ptr(), NextPaymentAmount: dec("300.00").Ptr(), NextPaymentDate: &due},
		{ID: loanID, Name: "Car loan", Kind: "loan", Balance: dec("9000.00"), Currency: currency,
			NextPaymentAmount: dec("450.00").Ptr(), NextPaymentDate: &due},
		{ID: loanID2, Name: "Student loan", Kind: "loan", Balance: dec("12000.00"), Currency: currency, NextPaymentDate: &due},
		{ID: cardID2, Name: "Amex", Kind: "creditCard", Balance: dec("640.00"), Currency: currency, NextPaymentDate: &due},
		{ID: cardID3, Name: "Discover", Kind: "creditCard", Balance: dec("900.00"), Currency: currency,
			NextPaymentAmount: dec("200.00").Ptr(), NextPaymentDate: &due},
	}
}

func recurringItems(next time.Time, cadAccount string) []store.RecurringPayment {
	return []store.RecurringPayment{
		{ID: "0E000000-0000-0000-0000-000000000011", Title: "Rent", Amount: dec("1250.00"), Category: "home", Frequency: "monthly", NextDate: next},
		{ID: "0E000000-0000-0000-0000-000000000012", Title: "Gym", Amount: dec("9.99"), Category: "health", Frequency: "weekly", IsSubscription: true, NextDate: next},
		{ID: "0E000000-0000-0000-0000-000000000013", Title: "Domain", Amount: dec("99.00"), Category: "bills", Frequency: "yearly", IsSubscription: true, NextDate: next},
		{ID: "0E000000-0000-0000-0000-000000000014", Title: "Misc", Amount: dec("5.00"), Category: "other", NextDate: next},
		{ID: "0E000000-0000-0000-0000-000000000015", Title: "Streaming", Amount: dec("15.00"), Category: "entertainment", Frequency: "monthly",
			IsSubscription: true, NextDate: next, AccountID: ptr(cadAccount)},
	}
}

func usdExpense(category, amount string, at time.Time, currency string) store.Transaction {
	return store.Transaction{Kind: "expense", Category: category, Amount: dec(amount), Date: at, Currency: currency}
}

func TestRemindersInEnglish(t *testing.T) {
	ny := loc(t, "America/New_York")
	p := localProfile("en-US", "US", "America/New_York", "")
	if p.BaseCurrency != "USD" {
		t.Fatalf("ABD'de taban USD olmalı: %s", p.BaseCurrency)
	}
	due := time.Date(2026, 10, 12, 12, 0, 0, 0, ny)
	cad := store.Account{ID: cadCardID, Name: "Tangerine", Kind: "bank", Balance: dec("10"), Currency: "CAD"}
	in := Input{Profile: p, Accounts: append(debtAccounts(due, "USD"), cad),
		Recurring: recurringItems(time.Date(2026, 10, 10, 12, 0, 0, 0, ny), cadCardID)}
	got := byKey(Plan(in, time.Date(2026, 10, 9, 9, 5, 0, 0, ny)))
	check(t, got, "payment:"+cardID+":2026-10-12:d3", "Chase Freedom payment is due in 3 days", "Minimum payment $87.40 · due Oct 12")
	check(t, got, "payment:"+loanID+":2026-10-12:d3", "Car loan payment is due in 3 days", "Loan payment $450.00 · due Oct 12")
	check(t, got, "payment:"+loanID2+":2026-10-12:d3", "Student loan payment is due in 3 days", "Remaining balance $12,000.00 · due Oct 12")
	check(t, got, "payment:"+cardID2+":2026-10-12:d3", "Amex payment is due in 3 days", "Balance $640.00 · due Oct 12")
	check(t, got, "payment:"+cardID3+":2026-10-12:d3", "Discover payment is due in 3 days", "Payment $200.00 · due Oct 12")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000011:2026-10-10:d1", "Rent is due tomorrow", "$1,250.00 · monthly payment")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000012:2026-10-10:d1", "Gym is due tomorrow", "$9.99 · weekly subscription")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000013:2026-10-10:d1", "Domain is due tomorrow", "$99.00 · yearly subscription")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000014:2026-10-10:d1", "Misc is due tomorrow", "$5.00 · payment")
	// İki haftada bir ve ayda iki kez (ABD maaş ve fatura sıklıkları).
	extra := Input{Profile: p, Recurring: []store.RecurringPayment{
		{ID: "0E000000-0000-0000-0000-000000000016", Title: "Paycheck", Amount: dec("2000.00"), Category: "other", Frequency: "biweekly",
			NextDate: time.Date(2026, 10, 10, 12, 0, 0, 0, ny)},
		{ID: "0E000000-0000-0000-0000-000000000017", Title: "Cloud", Amount: dec("2.99"), Category: "bills", Frequency: "semimonthly",
			IsSubscription: true, NextDate: time.Date(2026, 10, 10, 12, 0, 0, 0, ny)},
	}}
	gotExtra := byKey(Plan(extra, time.Date(2026, 10, 9, 9, 5, 0, 0, ny)))
	check(t, gotExtra, "recurring:0E000000-0000-0000-0000-000000000016:2026-10-10:d1", "Paycheck is due tomorrow", "$2,000.00 · biweekly payment")
	check(t, gotExtra, "recurring:0E000000-0000-0000-0000-000000000017:2026-10-10:d1", "Cloud is due tomorrow", "$2.99 · twice-monthly subscription")
	// Hesabın para birimiyle: ABD İngilizcesinde CAD "CA$".
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000015:2026-10-10:d1", "Streaming is due tomorrow", "CA$15.00 · monthly subscription")

	// Yarın ve bugün (paymentReminderDays 1).
	in.Profile.PaymentReminderDays = 1
	check(t, byKey(Plan(in, time.Date(2026, 10, 11, 9, 0, 0, 0, ny))), "payment:"+cardID+":2026-10-12:d1",
		"Chase Freedom payment is due tomorrow", "Minimum payment $87.40 · due Oct 12")
	check(t, byKey(Plan(in, time.Date(2026, 10, 12, 9, 0, 0, 0, ny))), "payment:"+loanID+":2026-10-12:d0",
		"Car loan payment is due today", "Loan payment $450.00 · due Oct 12")
	check(t, byKey(Plan(in, time.Date(2026, 10, 11, 9, 0, 0, 0, ny))), "payment:"+loanID+":2026-10-12:d1",
		"Car loan payment is due tomorrow", "Loan payment $450.00 · due Oct 12")
	check(t, byKey(Plan(in, time.Date(2026, 10, 12, 9, 0, 0, 0, ny))), "payment:"+cardID+":2026-10-12:d0",
		"Chase Freedom payment is due today", "Minimum payment $87.40 · due Oct 12")

	// Bütçe: uyarı, aşım, doldu, ayın son günü, tekil gün.
	sep := func(d int) time.Time { return time.Date(2026, 9, d, 12, 0, 0, 0, ny) }
	budgets := []store.Budget{
		{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("3000.00")},
		{ID: "0D000000-0000-0000-0000-000000000007", Category: "entertainment", Limit: dec("1500.00")},
	}
	b := Input{Profile: p, Budgets: budgets, Transactions: []store.Transaction{
		usdExpense("food", "2460.00", sep(5), "USD"), usdExpense("entertainment", "1720.00", sep(12), "USD")}}
	now := time.Date(2026, 9, 26, 10, 12, 0, 0, ny)
	got = byKey(Plan(b, now))
	check(t, got, "budget:food:2026-09:80", "You’ve used 82% of your Food & dining budget", "$540 left, with 4 days to go this month.")
	check(t, got, "budget:entertainment:2026-09:100", "Entertainment is over budget", "$1,720 of $1,500 spent")
	b.Transactions = []store.Transaction{usdExpense("food", "3000.00", sep(3), "USD")}
	check(t, byKey(Plan(b, now)), "budget:food:2026-09:80", "You’ve used 100% of your Food & dining budget",
		"You’ve used the whole budget, with 4 days to go this month.")
	check(t, byKey(Plan(b, time.Date(2026, 9, 30, 20, 0, 0, 0, ny))), "budget:food:2026-09:80",
		"You’ve used 100% of your Food & dining budget", "Last day of the month. You’ve used the whole budget.")
	b.Transactions = []store.Transaction{usdExpense("food", "2500.50", sep(3), "USD")}
	check(t, byKey(Plan(b, time.Date(2026, 9, 30, 20, 0, 0, 0, ny))), "budget:food:2026-09:80",
		"You’ve used 83% of your Food & dining budget", "Last day of the month. $499.50 left.")
	b.Transactions = []store.Transaction{usdExpense("food", "2460.00", sep(3), "USD")}
	check(t, byKey(Plan(b, time.Date(2026, 9, 29, 20, 0, 0, 0, ny))), "budget:food:2026-09:80",
		"You’ve used 82% of your Food & dining budget", "$540 left, with 1 day to go this month.")

	// Haftalık özet: ABD'de hafta Pazar başlar, özet Cumartesi 19:00'da.
	w := Input{Profile: p, Transactions: []store.Transaction{
		usdExpense("market", "642.50", time.Date(2026, 9, 26, 14, 32, 0, 0, ny), "USD"),
		usdExpense("market", "1200.00", time.Date(2026, 9, 21, 0, 0, 0, 0, ny), "USD"),
		usdExpense("food", "400.00", time.Date(2026, 9, 26, 18, 0, 0, 0, ny), "USD"),
	}}
	w.Profile.NotifyWeekly = true
	saturday := time.Date(2026, 9, 26, 19, 0, 0, 0, ny)
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Weekly summary",
		"You spent $2,242.50 this week, most of it on Groceries ($1,842.50).")
	w.Transactions = nil
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Weekly summary", "No spending recorded this week.")

	// Adla: "Ad, metin"; düz metinle başlayan şablonda ilk harf küçülür.
	named := Input{Profile: p, Accounts: debtAccounts(due, "USD")[:1], Recurring: recurringItems(time.Date(2026, 10, 10, 12, 0, 0, 0, ny), "")[:1]}
	named.Profile.UserName = "Mehmet"
	got = byKey(Plan(named, time.Date(2026, 10, 9, 9, 0, 0, 0, ny)))
	check(t, got, "payment:"+cardID+":2026-10-12:d3", "Mehmet, Chase Freedom payment is due in 3 days", "Minimum payment $87.40 · due Oct 12")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000011:2026-10-10:d1", "Mehmet, Rent is due tomorrow", "$1,250.00 · monthly payment")
	b.Profile.UserName = "Mehmet"
	b.Transactions = []store.Transaction{usdExpense("food", "2460.00", sep(5), "USD"), usdExpense("entertainment", "1720.00", sep(12), "USD")}
	got = byKey(Plan(b, now))
	check(t, got, "budget:food:2026-09:80", "Mehmet, you’ve used 82% of your Food & dining budget", "$540 left, with 4 days to go this month.")
	check(t, got, "budget:entertainment:2026-09:100", "Mehmet, Entertainment is over budget", "$1,720 of $1,500 spent")
	w.Profile.UserName = "Mehmet"
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Weekly summary", "Mehmet, no spending recorded this week.")
	w.Transactions = []store.Transaction{usdExpense("market", "642.50", time.Date(2026, 9, 26, 14, 32, 0, 0, ny), "USD")}
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Weekly summary",
		"Mehmet, you spent $642.50 this week, most of it on Groceries ($642.50).")
}

// Kanada Fransızcası: fr-CA farkları (versement, Épicerie), iki noktadan ve
// simgeden önce bölünmez boşluk, binlik ayırıcı U+00A0, CAD "$".
func TestRemindersInCanadianFrench(t *testing.T) {
	to := loc(t, "America/Toronto")
	p := localProfile("fr-CA", "CA", "America/Toronto", "")
	if p.BaseCurrency != "CAD" {
		t.Fatalf("Kanada'da taban CAD olmalı: %s", p.BaseCurrency)
	}
	due := time.Date(2026, 10, 12, 12, 0, 0, 0, to)
	in := Input{Profile: p, Accounts: debtAccounts(due, "CAD"), Recurring: recurringItems(time.Date(2026, 10, 10, 12, 0, 0, 0, to), "")[:4]}
	in.Accounts[0].Name, in.Accounts[1].Name = "Visa Desjardins", "Auto"
	in.Recurring[0].Title = "Loyer"
	got := byKey(Plan(in, time.Date(2026, 10, 9, 9, 5, 0, 0, to)))
	check(t, got, "payment:"+cardID+":2026-10-12:d3", "Visa Desjardins\u00a0: à payer dans 3 jours",
		"Paiement minimum\u00a0: 87,40\u00a0$ · échéance le 12 oct.")
	check(t, got, "payment:"+loanID+":2026-10-12:d3", "Auto\u00a0: versement à payer dans 3 jours",
		"Versement mensuel\u00a0: 450,00\u00a0$ · échéance le 12 oct.")
	check(t, got, "payment:"+loanID2+":2026-10-12:d3", "Student loan\u00a0: versement à payer dans 3 jours",
		"Reste à rembourser\u00a0: 12\u00a0000,00\u00a0$ · échéance le 12 oct.")
	check(t, got, "payment:"+cardID2+":2026-10-12:d3", "Amex\u00a0: à payer dans 3 jours", "Solde\u00a0: 640,00\u00a0$ · échéance le 12 oct.")
	check(t, got, "payment:"+cardID3+":2026-10-12:d3", "Discover\u00a0: à payer dans 3 jours", "Paiement\u00a0: 200,00\u00a0$ · échéance le 12 oct.")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000011:2026-10-10:d1", "Loyer\u00a0: à payer demain", "1\u00a0250,00\u00a0$ · paiement mensuel")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000012:2026-10-10:d1", "Gym\u00a0: à payer demain", "9,99\u00a0$ · abonnement hebdomadaire")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000013:2026-10-10:d1", "Domain\u00a0: à payer demain", "99,00\u00a0$ · abonnement annuel")
	check(t, got, "recurring:0E000000-0000-0000-0000-000000000014:2026-10-10:d1", "Misc\u00a0: à payer demain", "5,00\u00a0$ · paiement")
	in.Profile.PaymentReminderDays = 1
	check(t, byKey(Plan(in, time.Date(2026, 10, 11, 9, 0, 0, 0, to))), "payment:"+loanID+":2026-10-12:d1",
		"Auto\u00a0: versement à payer demain", "Versement mensuel\u00a0: 450,00\u00a0$ · échéance le 12 oct.")
	check(t, byKey(Plan(in, time.Date(2026, 10, 12, 9, 0, 0, 0, to))), "payment:"+cardID+":2026-10-12:d0",
		"Visa Desjardins\u00a0: à payer aujourd’hui", "Paiement minimum\u00a0: 87,40\u00a0$ · échéance le 12 oct.")

	sep := func(d int) time.Time { return time.Date(2026, 9, d, 12, 0, 0, 0, to) }
	b := Input{Profile: p, Budgets: []store.Budget{
		{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("3000.00")},
		{ID: "0D000000-0000-0000-0000-000000000007", Category: "entertainment", Limit: dec("1500.00")},
	}, Transactions: []store.Transaction{usdExpense("food", "2460.00", sep(5), "CAD"), usdExpense("entertainment", "1720.00", sep(12), "CAD")}}
	now := time.Date(2026, 9, 26, 10, 12, 0, 0, to)
	got = byKey(Plan(b, now))
	check(t, got, "budget:food:2026-09:80", "Vous avez utilisé 82\u00a0% de votre budget Restaurants",
		"Il reste 540\u00a0$ et 4 jours avant la fin du mois.")
	check(t, got, "budget:entertainment:2026-09:100", "Budget Loisirs dépassé", "Dépenses\u00a0: 1\u00a0720\u00a0$ sur 1\u00a0500\u00a0$")
	check(t, byKey(Plan(b, time.Date(2026, 9, 29, 20, 0, 0, 0, to))), "budget:food:2026-09:80",
		"Vous avez utilisé 82\u00a0% de votre budget Restaurants", "Il reste 540\u00a0$ et 1 jour avant la fin du mois.")
	b.Transactions = []store.Transaction{usdExpense("food", "3000.00", sep(3), "CAD")}
	check(t, byKey(Plan(b, now)), "budget:food:2026-09:80", "Vous avez utilisé 100\u00a0% de votre budget Restaurants",
		"Vous avez utilisé tout le budget, à 4 jours de la fin du mois.")
	check(t, byKey(Plan(b, time.Date(2026, 9, 30, 20, 0, 0, 0, to))), "budget:food:2026-09:80",
		"Vous avez utilisé 100\u00a0% de votre budget Restaurants", "Dernier jour du mois. Vous avez utilisé tout le budget.")
	b.Transactions = []store.Transaction{usdExpense("food", "2500.50", sep(3), "CAD")}
	check(t, byKey(Plan(b, time.Date(2026, 9, 30, 20, 0, 0, 0, to))), "budget:food:2026-09:80",
		"Vous avez utilisé 83\u00a0% de votre budget Restaurants", "Dernier jour du mois. Il reste 499,50\u00a0$.")
	b.Profile.UserName = "Mehmet"
	b.Transactions = []store.Transaction{usdExpense("entertainment", "1720.00", sep(12), "CAD"), usdExpense("food", "2460.00", sep(5), "CAD")}
	got = byKey(Plan(b, now))
	check(t, got, "budget:food:2026-09:80", "Mehmet, vous avez utilisé 82\u00a0% de votre budget Restaurants",
		"Il reste 540\u00a0$ et 4 jours avant la fin du mois.")
	check(t, got, "budget:entertainment:2026-09:100", "Mehmet, budget Loisirs dépassé", "Dépenses\u00a0: 1\u00a0720\u00a0$ sur 1\u00a0500\u00a0$")

	// Kanada'da hafta Pazar başlar, özet Cumartesi 19:00'da.
	w := Input{Profile: p, Transactions: []store.Transaction{
		usdExpense("market", "642.50", time.Date(2026, 9, 26, 14, 32, 0, 0, to), "CAD"),
		usdExpense("market", "1200.00", time.Date(2026, 9, 21, 0, 0, 0, 0, to), "CAD"),
		usdExpense("food", "400.00", time.Date(2026, 9, 26, 18, 0, 0, 0, to), "CAD"),
	}}
	w.Profile.NotifyWeekly = true
	saturday := time.Date(2026, 9, 26, 19, 0, 0, 0, to)
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Votre semaine en chiffres",
		"Vous avez dépensé 2\u00a0242,50\u00a0$ cette semaine, principalement dans la catégorie Épicerie (1\u00a0842,50\u00a0$).")
	w.Profile.UserName = "Mehmet"
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Votre semaine en chiffres",
		"Mehmet, vous avez dépensé 2\u00a0242,50\u00a0$ cette semaine, principalement dans la catégorie Épicerie (1\u00a0842,50\u00a0$).")
	w.Transactions = nil
	check(t, byKey(Plan(w, saturday)), "weekly:2026-09-26", "Votre semaine en chiffres", "Mehmet, aucune dépense enregistrée cette semaine.")
}

// Fransa Fransızcası: "mensualité", "Courses", binlik ayırıcı U+202F, euro.
func TestRemindersInFrench(t *testing.T) {
	paris := loc(t, "Europe/Paris")
	p := localProfile("fr-FR", "FR", "Europe/Paris", "EUR")
	due := time.Date(2026, 10, 12, 12, 0, 0, 0, paris)
	in := Input{Profile: p, Accounts: debtAccounts(due, "EUR")[:2]}
	got := byKey(Plan(in, time.Date(2026, 10, 9, 9, 5, 0, 0, paris)))
	check(t, got, "payment:"+cardID+":2026-10-12:d3", "Chase Freedom\u00a0: à payer dans 3 jours",
		"Paiement minimum\u00a0: 87,40\u00a0€ · échéance le 12 oct.")
	check(t, got, "payment:"+loanID+":2026-10-12:d3", "Car loan\u00a0: mensualité à payer dans 3 jours",
		"Mensualité\u00a0: 450,00\u00a0€ · échéance le 12 oct.")
	w := Input{Profile: p, Transactions: []store.Transaction{
		usdExpense("market", "1842.50", time.Date(2026, 9, 26, 14, 32, 0, 0, paris), "EUR"),
		usdExpense("food", "400.00", time.Date(2026, 9, 27, 18, 0, 0, 0, paris), "EUR"),
	}}
	w.Profile.NotifyWeekly = true
	check(t, byKey(Plan(w, time.Date(2026, 9, 27, 19, 0, 0, 0, paris))), "weekly:2026-09-27", "Votre semaine en chiffres",
		"Vous avez dépensé 2\u202f242,50\u00a0€ cette semaine, principalement dans la catégorie Courses (1\u202f842,50\u00a0€).")
}

// Taban para birimi: toplamlar ve bütçe kullanıcının tabanında; başka birimdeki
// hareket kurla çevrilir, kuru bilinmeyen sayılmaz (çökme ya da yanlış çevrim yok).
func TestRemindersUseBaseCurrency(t *testing.T) {
	to := loc(t, "America/Toronto")
	p := localProfile("en-CA", "CA", "America/Toronto", "")
	sep := func(d int) time.Time { return time.Date(2026, 9, d, 12, 0, 0, 0, to) }
	b := Input{Profile: p, Budgets: []store.Budget{{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("500.00")}},
		Transactions: []store.Transaction{
			usdExpense("food", "100.00", sep(5), "USD"), // 100 × 46,20 / 33,48 = 137,99 CA$
			usdExpense("food", "300.00", sep(6), "CAD"),
			usdExpense("food", "1000", sep(7), "JPY"), // kur yok: sayılmaz
		}}
	check(t, byKey(Plan(b, time.Date(2026, 9, 26, 10, 0, 0, 0, to))), "budget:food:2026-09:80",
		"You’ve used 88% of your Food & dining budget", "$62.01 left, with 4 days to go this month.")
	// Aynı kullanıcı ABD doları seçtiyse: 300 CA$ = 217,40 $; 100 + 217,40 = 317,40 → %63, bildirim yok.
	b.Profile.BaseCurrency = "USD"
	if got := Plan(b, time.Date(2026, 9, 26, 10, 0, 0, 0, to)); len(got) != 0 {
		t.Fatalf("USD tabanda eşik aşılmamalı: %+v", got)
	}
	b.Budgets[0].Limit = dec("350.00")
	check(t, byKey(Plan(b, time.Date(2026, 9, 26, 10, 0, 0, 0, to))), "budget:food:2026-09:80",
		"You’ve used 91% of your Food & dining budget", "US$32.60 left, with 4 days to go this month.")
	// Haftalık özet tabanda (CAD, en-CA'da "$"); Kanada'da Cumartesi 19:00.
	w := Input{Profile: p, Transactions: []store.Transaction{usdExpense("market", "10.00", sep(26), "USD"), usdExpense("market", "5.00", sep(25), "CAD")}}
	w.Profile.NotifyWeekly = true
	check(t, byKey(Plan(w, time.Date(2026, 9, 26, 19, 0, 0, 0, to))), "weekly:2026-09-26", "Weekly summary",
		"You spent $18.80 this week, most of it on Groceries ($18.80).")
}

// Dil: profildeki locale; yoksa en son kaydolan cihazın dili; o da yoksa ülke
// yazılmışsa İngilizce, ülke de yoksa (eski kullanıcı) Türkçe.
func TestSchedulerLanguage(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	s := &Scheduler{Store: st}
	run := func(sub string, patch *store.FinanceProfilePatch, deviceLocale string) Reminder {
		t.Helper()
		u := seed(t, st, sub)
		if patch != nil {
			if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{Profile: patch}, runAt); err != nil {
				t.Fatal(err)
			}
		}
		if deviceLocale != "" {
			if err := st.RegisterDevice(ctx, u.ID, store.Device{Token: strings.Repeat("ab", 32) + sub, Platform: store.PlatformIOS,
				Environment: store.PushSandbox, Locale: deviceLocale}, runAt); err != nil {
				t.Fatal(err)
			}
		}
		res, err := s.RunUser(ctx, u.ID, runAt)
		if err != nil || len(res) != 2 {
			t.Fatalf("%s: %+v %v", sub, res, err)
		}
		return res[0].Reminder
	}
	str := func(v string) *string { return &v }
	// Cihaz dili (profil boş): TRY kart İngilizcede dar simgeyle (uygulama gibi "₺1,748.46").
	if r := run("cihaz", nil, "en-US"); r.Title != "Garanti Bonus payment is due in 3 days" || r.Body != "Minimum payment ₺1,748.46 · due Oct 2" {
		t.Fatalf("cihaz dili: %+v", r)
	}
	// Profil dili cihazdan önce gelir.
	if r := run("profil", &store.FinanceProfilePatch{Locale: str("fr-CA")}, "en-US"); r.Title != "Garanti Bonus\u00a0: à payer dans 3 jours" {
		t.Fatalf("profil dili: %+v", r)
	}
	// Ülkesi yazılmış, dili ve cihazı olmayan: İngilizce.
	if r := run("ulke", &store.FinanceProfilePatch{Country: str("US"), BaseCurrency: str("TRY")}, ""); r.Title != "Garanti Bonus payment is due in 3 days" {
		t.Fatalf("ülke: %+v", r)
	}
	// Eski kullanıcı (ülke ve dil yok, cihaz yok): bugünkü Türkçe.
	if r := run("eski", nil, ""); r.Title != "Garanti Bonus son ödeme 3 gün sonra" || r.Body != "Asgari 1.748,46\u00a0₺ · son gün 2 Eki" {
		t.Fatalf("eski kullanıcı: %+v", r)
	}
}
