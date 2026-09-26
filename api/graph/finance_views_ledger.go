package graph

// Türetilen hâl: depodaki kayıtlardan bakiyeler, borç takvimleri, tekrarlayan
// ödemelerin sonraki tarihi ve hedeflerin bu ayki birikimi. Kurallar
// store/finance_ops.go'da anlatılır; tutar hesapları calc'tadır.

import (
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// book kullanıcının işlem hâlidir: depodaki kayıtlar ve türetilmiş hâl.
type book struct {
	userID store.ID
	now    time.Time
	clk    calc.Clock
	rates  calc.Rates
	raw    store.LedgerState
	// bases hesap tabanları (raw.Accounts sırasıyla): bakiye = taban + hareketlerin etkisi.
	bases []decimal.Decimal
	// schedules kart ve kredinin takvim tabanı (raw.Accounts sırasıyla; diğerlerinde nil).
	schedules []*store.DebtSchedule
	// recurringBases tekrarlayanların sonraki tarih tabanı (raw.Recurring sırasıyla).
	recurringBases []store.LedgerRecurring
	// state bakiyeleri, takvimleri ve sonraki tarihleri türetilmiş hâl.
	state store.FinanceState
}

func hasSchedule(kind string) bool { return kind == calc.AccountCreditCard || kind == calc.AccountLoan }

func newBook(userID store.ID, raw store.LedgerState, now time.Time, rates calc.Rates) *book {
	clk := calc.NewClock(now, calc.LoadLocation(raw.Profile.TimeZone))
	b := &book{userID: userID, now: now, clk: clk, rates: rates, raw: raw, state: raw.Finance(),
		bases: make([]decimal.Decimal, len(raw.Accounts)), schedules: make([]*store.DebtSchedule, len(raw.Accounts)),
		recurringBases: make([]store.LedgerRecurring, len(raw.Recurring))}

	// Bakiyeler: taban + hareketlerin etkisi (taban yoksa saklanan bakiye esastır).
	effects := b.effects(b.state.Accounts, raw.Transactions)
	for i, a := range raw.Accounts {
		base := calc.Sub(a.Balance, effects[i])
		if a.BaseBalance != nil {
			base = calc.Canonical(*a.BaseBalance)
		}
		b.bases[i] = base
		b.state.Accounts[i].Balance = calc.Add(base, effects[i])
	}
	// Borç takvimleri bakiyelerden sonra (kartta ilerleyen tutar o anki bakiyedir).
	for i, a := range raw.Accounts {
		if !hasSchedule(a.Kind) {
			continue
		}
		s := a.Schedule
		if s == nil {
			anchored := scheduleOf(a.Account, b.paymentIDs(a.ID), 0)
			s = &anchored
		}
		b.schedules[i] = s
		b.applySchedule(&b.state.Accounts[i], *s)
	}
	// Tekrarlayanların sonraki tarihi.
	for i, r := range raw.Recurring {
		base := r
		if base.NextDateBase == nil {
			next := r.NextDate
			base.NextDateBase, base.Reflected = &next, b.matchingIDs(r.RecurringPayment)
		}
		b.recurringBases[i] = base
		b.state.Recurring[i].NextDate = b.nextDate(base)
	}
	// Hedefler: başka ayın birikimi bu ay 0 sayılır.
	month := clk.MonthKey(now)
	for i, g := range raw.Goals {
		if g.SavedMonth != "" && g.SavedMonth != month {
			b.state.Goals[i].SavedThisMonth = "0.00"
		}
	}
	return b
}

// ---- Bakiye ----

// legs hareketin hesaplara dokunan bacakları: gider ve gelirde tek, transferde
// kaynak (gider gibi) ve hedef (gelir gibi). Her bacak calc.Balances'a ayrı uygulanır.
func legs(tx store.Transaction) []store.Transaction {
	if tx.Kind != calc.KindTransfer {
		return []store.Transaction{tx}
	}
	out := tx
	out.ToAccountID = nil
	in := tx
	in.AccountID = nil
	return []store.Transaction{out, in}
}

// legAccount bacağın hesabı.
func legAccount(leg store.Transaction) *string {
	if leg.AccountID != nil {
		return leg.AccountID
	}
	return leg.ToAccountID
}

// effects hareketlerin hesaplara toplam etkisi, hesap sırasıyla. Yazıldığı anda
// saklanan etki varsa o kullanılır (kur değişse de kaymaz); yoksa calc kuralı.
// Kuru bilinmeyen bacak hiçbir bakiyeye girmez (tabanı kurarken de).
func (b *book) effects(accounts []store.Account, txs []store.LedgerTransaction) []decimal.Decimal {
	zeroed := make([]store.Account, len(accounts))
	currency := map[string]string{}
	for i, a := range accounts {
		a.Balance = "0"
		zeroed[i] = a
		currency[a.ID] = calc.CurrencyOf(a.Currency)
	}
	ledger := calc.NewBalances(zeroed, b.rates)
	for _, tx := range txs {
		for _, leg := range legs(tx.Transaction) {
			id := legAccount(leg)
			if id == nil {
				continue
			}
			for _, e := range tx.Effects {
				if e.AccountID == *id && calc.CurrencyOf(e.Currency) == currency[*id] {
					leg.Amount, leg.Currency, leg.ApproxTRY = e.Amount, e.Currency, nil
					break
				}
			}
			_ = ledger.Apply(leg, 1)
		}
	}
	out := make([]decimal.Decimal, len(accounts))
	for i, a := range accounts {
		out[i], _ = ledger.Balance(a.ID)
	}
	return out
}

// ledgerTx hareketi yazılacak biçime getirir: para birimi hesabınkinden farklı
// her bacağın bugünkü etkisi saklanır.
func (b *book) ledgerTx(tx store.Transaction) store.LedgerTransaction {
	out := store.LedgerTransaction{Transaction: tx}
	for _, leg := range legs(tx) {
		id := legAccount(leg)
		if id == nil {
			continue
		}
		a := b.account(*id)
		if a == nil || calc.CurrencyOf(a.Currency) == calc.CurrencyOf(tx.Currency) {
			continue
		}
		if v, ok := calc.EffectAmount(tx, *a, b.rates); ok {
			out.Effects = append(out.Effects, store.TransactionEffect{AccountID: a.ID, Currency: calc.CurrencyOf(a.Currency), Amount: v})
		}
	}
	return out
}

// effectOn hareketin hesaba etkisinin büyüklüğü (hesabın para biriminde):
// saklanan etki, yoksa calc kuralı.
func (b *book) effectOn(tx store.LedgerTransaction, a store.Account) (decimal.Decimal, bool) {
	for _, e := range tx.Effects {
		if e.AccountID == a.ID && calc.CurrencyOf(e.Currency) == calc.CurrencyOf(a.Currency) {
			return e.Amount, true
		}
	}
	return calc.EffectAmount(tx.Transaction, a, b.rates)
}

// ledgerAccount hesabı verilen bakiyeyle yazılacak biçime getirir: taban
// bugünkü hareketlerin etkisi çıkarılarak bulunur. resetSchedule doluysa (form)
// takvim tabanı hesabın alanlarından (son ödeme günü dueDay; 0 ise tarihin
// günü) yeniden kurulur ve bugünkü ödemeler ona yansımış sayılır; değilse var
// olan taban korunur.
func (b *book) ledgerAccount(a store.Account, balance decimal.Decimal, resetSchedule bool, dueDay int) store.LedgerAccount {
	a.Balance = calc.Canonical(balance)
	base := calc.Sub(a.Balance, b.effects([]store.Account{a}, b.raw.Transactions)[0])
	out := store.LedgerAccount{Account: a, BaseBalance: &base}
	if !hasSchedule(a.Kind) {
		return out
	}
	if i := b.accountIndex(a.ID); i >= 0 && !resetSchedule && b.schedules[i] != nil {
		s := *b.schedules[i]
		out.Schedule = &s
		b.applySchedule(&out.Account, s) // takvim alanları türetilmiş değerde kalır
		return out
	}
	s := scheduleOf(a, b.paymentIDs(a.ID), dueDay)
	out.Schedule = &s
	return out
}

// ---- Borç takvimi ----

func scheduleOf(a store.Account, reflected []string, dueDay int) store.DebtSchedule {
	return store.DebtSchedule{InstallmentsPaid: a.InstallmentsPaid, NextPaymentDate: a.NextPaymentDate,
		NextPaymentAmount: a.NextPaymentAmount, MinimumPayment: a.MinimumPayment, DueDay: dueDay, Reflected: reflected}
}

// dueDate takvim tabanından k ay sonraki son ödeme günü: ayın son ödeme günü
// (kısa ayda ayın son günü), saat tabandaki gibi.
func (b *book) dueDate(s store.DebtSchedule, k int) time.Time {
	first := b.clk.AddMonths(k, *s.NextPaymentDate)
	day := s.DueDay
	if day <= 0 {
		day = b.clk.Day(*s.NextPaymentDate)
	}
	y, m, _ := first.Date()
	if last := b.clk.DaysInMonth(first); day > last {
		day = last
	}
	hh, mm, ss := first.Clock()
	return time.Date(y, m, day, hh, mm, ss, first.Nanosecond(), first.Location())
}

// payments borca gelen ödemeler (transferler), tarih sırasıyla (eşitse kimlik).
func (b *book) payments(accountID string) []store.LedgerTransaction {
	var out []store.LedgerTransaction
	for _, tx := range b.raw.Transactions {
		if tx.Kind == calc.KindTransfer && tx.ToAccountID != nil && *tx.ToAccountID == accountID {
			out = append(out, tx)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.Before(out[j].Date)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (b *book) paymentIDs(accountID string) []string {
	var ids []string
	for _, tx := range b.payments(accountID) {
		ids = append(ids, tx.ID)
	}
	return ids
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// balanceAt hesabın ödemeden hemen sonraki bakiyesi: bugünkü bakiyeden ödemeden
// sonra tarihli hareketlerin etkisi çıkarılır.
func (b *book) balanceAt(a store.Account, p store.LedgerTransaction) decimal.Decimal {
	var after []store.LedgerTransaction
	for _, tx := range b.raw.Transactions {
		if tx.Date.After(p.Date) {
			after = append(after, tx)
		}
	}
	return calc.Sub(a.Balance, b.effects([]store.Account{a}, after)[0])
}

// applySchedule tabanı, ona yansımamış ödemelerle (tarih sırasıyla) ilerletip
// hesabın takvim alanlarına yazar (kurucu kararı). a.Balance türetilmiş olmalı.
//   - Kredi: ödeme ≥ sıradaki taksit tutarıysa taksit sayısı 1 artar, son ödeme
//     günü bir ay ilerler (gün korunur, kısa ayda ayın sonu), tutar taksittir.
//     Borç kapandıysa ya da taksitler bittiyse tarih ve tutar boşalır.
//   - Kart: bir önceki son ödeme gününden sonra yapılan ödemeler dönem borcuna
//     ulaşınca son ödeme günü bir ay ilerler; dönem borcu ödeme anındaki bakiye
//     (0 ise boş), asgari ödeme bakiye × oran / 100. Daha önce tarihli ödeme
//     önceki döneme aittir, sayılmaz.
func (b *book) applySchedule(a *store.Account, base store.DebtSchedule) {
	s := base
	if s.NextPaymentDate != nil {
		k := 0
		cycle := decimal.Decimal("0.00")
		for _, p := range b.payments(a.ID) {
			if contains(base.Reflected, p.ID) || s.NextPaymentAmount == nil {
				continue
			}
			if a.Kind == calc.AccountCreditCard && b.clk.DaysBetween(b.dueDate(base, k-1), p.Date) <= 0 {
				continue // önceki döneme ait
			}
			amount, ok := b.effectOn(p, *a)
			if !ok {
				continue
			}
			switch a.Kind {
			case calc.AccountLoan:
				if calc.Cmp(amount, *s.NextPaymentAmount) < 0 {
					continue
				}
				k++
				paid := intOr(base.InstallmentsPaid, 0) + k
				installment := s.NextPaymentAmount
				if base.MinimumPayment != nil {
					installment = base.MinimumPayment
				}
				s.InstallmentsPaid, s.NextPaymentAmount = &paid, installment
			case calc.AccountCreditCard:
				cycle = calc.Add(cycle, amount)
				if calc.Cmp(cycle, *s.NextPaymentAmount) < 0 {
					continue
				}
				k++
				cycle = "0.00"
				balance := b.balanceAt(*a, p)
				s.NextPaymentAmount = nil
				if calc.Sign(balance) > 0 {
					s.NextPaymentAmount = &balance
				}
				percent := decimal.Decimal(calc.DefaultMinimumPaymentPercent)
				if a.MinimumPaymentPercent != nil {
					percent = *a.MinimumPaymentPercent
				}
				mp := calc.MinimumPayment(balance, percent)
				s.MinimumPayment = &mp
			}
			next := b.dueDate(base, k)
			s.NextPaymentDate = &next
		}
	}
	if a.Kind == calc.AccountLoan {
		done := a.InstallmentsTotal != nil && s.InstallmentsPaid != nil && *s.InstallmentsPaid >= *a.InstallmentsTotal
		if calc.Sign(a.Balance) <= 0 || done {
			s.NextPaymentDate, s.NextPaymentAmount = nil, nil
		}
	}
	a.InstallmentsPaid, a.NextPaymentDate, a.NextPaymentAmount, a.MinimumPayment = s.InstallmentsPaid, s.NextPaymentDate, s.NextPaymentAmount, s.MinimumPayment
}

// ---- Tekrarlayan ödeme ----

// matching seriyle eşleşen hareketler (calc.RecurringMatches), tarih sırasıyla.
func (b *book) matching(r store.RecurringPayment) []store.LedgerTransaction {
	var out []store.LedgerTransaction
	for _, tx := range b.raw.Transactions {
		if calc.RecurringMatches(r, tx.Transaction) {
			out = append(out, tx)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.Before(out[j].Date)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (b *book) matchingIDs(r store.RecurringPayment) []string {
	var ids []string
	for _, tx := range b.matching(r) {
		ids = append(ids, tx.ID)
	}
	return ids
}

// recurringStep tabandan k dönem sonrası (haftalık 7 gün, aylık 1 ay, yıllık 12
// ay; gün korunur, kısa ayda ayın sonu).
func (b *book) recurringStep(frequency string, base time.Time, k int) time.Time {
	switch frequency {
	case calc.FrequencyWeekly:
		return b.clk.AddDays(7*k, base)
	case calc.FrequencyYearly:
		return b.clk.AddMonths(12*k, base)
	case calc.FrequencyMonthly:
		return b.clk.AddMonths(k, base)
	}
	return base
}

// nextDate tabana yansımamış eşleşen hareketlerle ilerletilmiş sonraki tarih:
// tarihi o anki dönemin içinde (önceki tarihten sonra, sonraki tarihe kadar,
// gün olarak) olan her hareket tarihi bir dönem ilerletir. Duraklatılmış seri
// ilerlemez.
func (b *book) nextDate(r store.LedgerRecurring) time.Time {
	base := *r.NextDateBase
	if r.IsPaused {
		return base
	}
	k := 0
	for _, tx := range b.matching(r.RecurringPayment) {
		if contains(r.Reflected, tx.ID) {
			continue
		}
		if b.clk.DaysBetween(b.recurringStep(r.Frequency, base, k-1), tx.Date) > 0 &&
			b.clk.DaysBetween(tx.Date, b.recurringStep(r.Frequency, base, k)) >= 0 {
			k++
		}
	}
	return b.recurringStep(r.Frequency, base, k)
}

// ledgerRecurring seriyi yazılacak biçime getirir. reset doluysa (form, yeni
// seri) sonraki tarih tabanı r.NextDate olur ve bugünkü eşleşen hareketler ona
// yansımış sayılır; değilse var olan taban korunur.
func (b *book) ledgerRecurring(r store.RecurringPayment, reset bool) store.LedgerRecurring {
	if !reset {
		for i, x := range b.raw.Recurring {
			if x.ID == r.ID {
				base := b.recurringBases[i]
				base.RecurringPayment = r
				base.NextDate = b.nextDate(base)
				return base
			}
		}
	}
	next := r.NextDate
	return store.LedgerRecurring{RecurringPayment: r, NextDateBase: &next, Reflected: b.matchingIDs(r)}
}

// ---- Tabanların yazılması ----

// missingBases tabanı depoda olmayan hesap ve seriler, bu okumada kurulan tabanla.
// Değişiklikten önce yazılır; yoksa yeni hareket tabana karışırdı.
func (b *book) missingBases() ([]store.LedgerAccount, []store.LedgerRecurring) {
	var accounts []store.LedgerAccount
	for i, a := range b.raw.Accounts {
		if a.BaseBalance == nil || (hasSchedule(a.Kind) && a.Schedule == nil) {
			accounts = append(accounts, b.materialAccount(i))
		}
	}
	var recurring []store.LedgerRecurring
	for i, r := range b.raw.Recurring {
		if r.NextDateBase == nil {
			recurring = append(recurring, b.materialRecurring(i))
		}
	}
	return accounts, recurring
}

// materialAccount hesabın türetilmiş hâli ve tabanları (yazmaya hazır).
func (b *book) materialAccount(i int) store.LedgerAccount {
	base := b.bases[i]
	return store.LedgerAccount{Account: b.state.Accounts[i], BaseBalance: &base, Schedule: b.schedules[i]}
}

func (b *book) materialRecurring(i int) store.LedgerRecurring {
	r := b.recurringBases[i]
	r.RecurringPayment = b.state.Recurring[i]
	return r
}

// stale saklanan belge türetilmiş hâlden farklı mı (ya da tabanı yok mu).
func (b *book) staleAccount(i int) bool {
	raw, got := b.raw.Accounts[i], b.state.Accounts[i]
	if raw.BaseBalance == nil || (hasSchedule(raw.Kind) && raw.Schedule == nil) || calc.Cmp(raw.Balance, got.Balance) != 0 {
		return true
	}
	return !equalIntPtr(raw.InstallmentsPaid, got.InstallmentsPaid) || !equalTimePtr(raw.NextPaymentDate, got.NextPaymentDate) ||
		!equalDecPtr(raw.NextPaymentAmount, got.NextPaymentAmount) || !equalDecPtr(raw.MinimumPayment, got.MinimumPayment)
}

func (b *book) staleRecurring(i int) bool {
	raw := b.raw.Recurring[i]
	return raw.NextDateBase == nil || !raw.NextDate.Equal(b.state.Recurring[i].NextDate)
}

func equalIntPtr(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func equalTimePtr(a, b *time.Time) bool { return (a == nil) == (b == nil) && (a == nil || a.Equal(*b)) }

func equalDecPtr(a, b *decimal.Decimal) bool {
	return (a == nil) == (b == nil) && (a == nil || calc.Cmp(*a, *b) == 0)
}
