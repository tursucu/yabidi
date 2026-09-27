package reminder

import (
	"sync"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Hatırlatmaların hesapları sunucunun hesap motorundan gelir (internal/calc):
// takvim (calc.Clock: kullanıcının saat dilimi, hafta ülkeye göre başlar, gün
// farkı takvim günüdür), bütçe harcaması ve durumu (calc.BudgetStatuses),
// borç hesapları (calc.DebtAccounts) ve haftalık harcama (calc.SpendWindowOf).
// Bu dosya yalnızca saat dilimini kurar ve calc sonuçlarını hatırlatma
// kurallarına uyarlar. Toplamlar kullanıcının taban para birimindedir
// (calc.Rates.In(profile.baseCurrency)); başka birimdeki hareketler kurla
// çevrilir, kuru bilinmeyen toplama girmez (calc.MissingRates; nil kurlar:
// telefondaki sabit kurlar, GraphQL görünümleriyle aynı).

// defaultTimeZone profilde saat dilimi yoksa ya da tanınmıyorsa.
const defaultTimeZone = calc.DefaultTimeZone

var locations sync.Map // ad → *time.Location

// location IANA saat dilimini yükler (önbellekli); boş, "Local" ya da
// tanınmayan ad İstanbul'dur (calc.LoadLocation).
func location(name string) *time.Location {
	if name == "" || name == "Local" || name == defaultTimeZone {
		return calc.Istanbul()
	}
	if l, ok := locations.Load(name); ok {
		return l.(*time.Location)
	}
	l := calc.LoadLocation(name)
	locations.Store(name, l)
	return l
}

// ---- Bütçe (calc.BudgetStatuses, BudgetState.classify) ----

// Bütçe durumları; değerler GraphQL BudgetState ile aynıdır.
const (
	stateWarning = string(calc.BudgetWarning)
	stateOver    = string(calc.BudgetOver)
)

// warningPercent uyarı eşiği: harcama limitin %80'ine ulaşınca.
const warningPercent = calc.WarningPercent

// budgetStatus bir kategori bütçesinin ay içindeki durumu.
type budgetStatus struct {
	category    string
	limit       decimal.Decimal
	spent       decimal.Decimal
	remaining   decimal.Decimal // aşımda eksi
	state       string
	isFixed     bool
	usedPercent int // harcama / limit, yarım yukarı (72,5 → 73), 0…10000
}

// budgetStatuses now'un yerel ayındaki bütçe durumları, bütçe sırasıyla (TRY taban).
func budgetStatuses(budgets []store.Budget, txs []store.Transaction, now time.Time, loc *time.Location) []budgetStatus {
	return budgetStatusesIn(budgets, txs, now, loc, nil)
}

// budgetStatusesIn budgetStatuses'tır; harcama rates'in tabanında (kullanıcının taban para birimi).
func budgetStatusesIn(budgets []store.Budget, txs []store.Transaction, now time.Time, loc *time.Location, rates calc.Rates) []budgetStatus {
	clk := calc.NewClock(now, loc)
	statuses, _ := calc.BudgetStatuses(budgets, txs, clk.CurrentMonth(), clk, rates)
	out := make([]budgetStatus, 0, len(statuses))
	for _, s := range statuses {
		out = append(out, budgetStatus{
			category: s.Category, limit: s.Limit, spent: s.Spent, remaining: s.Remaining,
			state: string(s.State), isFixed: s.IsFixed, usedPercent: usedPercent(s.Spent, s.Limit),
		})
	}
	return out
}

// usedPercent part / whole × 100, yarım yukarı (calc.Percent), 0…10000; whole ≤ 0 ise 0.
func usedPercent(part, whole decimal.Decimal) int {
	return min(10_000, max(0, calc.Percent(part, whole)))
}

// ---- Sıradaki ödemeler ----

// Ödeme türleri ve tutarın ne olduğu.
const (
	dueCard      = calc.AccountCreditCard
	dueLoan      = calc.AccountLoan
	dueRecurring = "recurring"

	amountMinimum     = "minimum"     // kart asgari ödemesi
	amountNext        = "next"        // sıradaki ödeme tutarı
	amountInstallment = "installment" // kredi taksiti
	amountBalance     = "balance"     // tutar bilinmiyorsa kalan borç
	amountRecurring   = "recurring"   // tekrarlayan kaydın tutarı
)

// due kart, kredi ya da tekrarlayan giderin sıradaki ödemesi.
type due struct {
	kind           string
	id             string
	title          string
	day            time.Time // son gün, yerel 00:00
	amount         decimal.Decimal
	amountKind     string
	currency       string
	frequency      string // tekrarlayanda
	isSubscription bool
}

// dayOf t'nin yerel günü, 00:00 (calc.Clock.StartOfDay).
func dayOf(t time.Time, loc *time.Location) time.Time { return calc.NewClock(t, loc).StartOfDay(t) }

// debtDues kart son ödemeleri ve kredi taksitleri: arşivlenmemiş (calc.DebtAccounts),
// borcu sıfırdan büyük, sıradaki ödeme tarihi dolu kart ve krediler. Tutar
// kartta asgari (yoksa sıradaki ödeme, o da yoksa borç), kredide taksittir.
func debtDues(accounts []store.Account, loc *time.Location) []due {
	var out []due
	for _, a := range calc.DebtAccounts(accounts) {
		if (a.Kind != dueCard && a.Kind != dueLoan) || a.NextPaymentDate == nil || calc.Sign(a.Balance) <= 0 {
			continue
		}
		d := due{kind: a.Kind, id: a.ID, title: a.Name, day: dayOf(*a.NextPaymentDate, loc), currency: calc.CurrencyOf(a.Currency),
			amount: a.Balance, amountKind: amountBalance}
		switch {
		case a.Kind == dueCard && a.MinimumPayment != nil:
			d.amount, d.amountKind = *a.MinimumPayment, amountMinimum
		case a.Kind == dueCard && a.NextPaymentAmount != nil:
			d.amount, d.amountKind = *a.NextPaymentAmount, amountNext
		case a.Kind == dueLoan && a.NextPaymentAmount != nil:
			d.amount, d.amountKind = *a.NextPaymentAmount, amountInstallment
		case a.Kind == dueLoan && a.MinimumPayment != nil:
			d.amount, d.amountKind = *a.MinimumPayment, amountInstallment
		}
		out = append(out, d)
	}
	return out
}

// recurringDues duraklatılmamış tekrarlayan giderler (gelir hariç). Para
// birimi bağlı hesabınkidir; hesap yoksa boştur (metinde kullanıcının taban
// para birimi, texts.money).
func recurringDues(recurring []store.RecurringPayment, accounts []store.Account, loc *time.Location) []due {
	currency := map[string]string{}
	for _, a := range accounts {
		currency[a.ID] = a.Currency
	}
	var out []due
	for _, r := range recurring {
		if r.IsPaused || r.IsIncome {
			continue
		}
		cur := ""
		if r.AccountID != nil && currency[*r.AccountID] != "" {
			cur = calc.CurrencyOf(currency[*r.AccountID])
		}
		out = append(out, due{kind: dueRecurring, id: r.ID, title: r.Title, day: dayOf(r.NextDate, loc),
			amount: r.Amount, amountKind: amountRecurring, currency: cur, frequency: r.Frequency, isSubscription: r.IsSubscription})
	}
	return out
}

// ---- Haftalık harcama ----

// spending bir haftanın gider özeti; top en çok harcanan kategori.
type spending struct {
	total     decimal.Decimal
	top       string
	topAmount decimal.Decimal
}

// weekSpending at'ın gününde biten haftanın (yerel, 7 takvim günü; at
// haftanın son günüdür: Pazar ya da ABD ve Kanada'da Cumartesi) giderleri
// (calc.SpendWindowOf: türü expense, kategorisi income olmayan hareketler; TRY
// taban). En çok harcanan kategori tutara göre, eşitse kategori sırasıyla.
func weekSpending(txs []store.Transaction, at time.Time, loc *time.Location) spending {
	return weekSpendingIn(txs, at, loc, nil)
}

// weekSpendingIn weekSpending'dir; toplamlar rates'in tabanında.
func weekSpendingIn(txs []store.Transaction, at time.Time, loc *time.Location, rates calc.Rates) spending {
	clk := calc.NewClock(at, loc)
	from := clk.AddDays(-6, clk.StartOfDay(at))
	w := calc.SpendWindowOf(txs, from, clk.AddDays(6, from), 0, clk, rates)
	out := spending{total: w.Total}
	if len(w.ByCategory) > 0 {
		out.top, out.topAmount = w.ByCategory[0].Category, w.ByCategory[0].Amount
	}
	return out
}
