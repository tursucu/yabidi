// Package ledger kullanıcının finans kayıtlarından sunucunun hesapladığı hâli
// türetir: bakiyeler, borç takvimleri, tekrarlayan ödemelerin sonraki tarihi
// ve hedeflerin bu ayki birikimi. GraphQL görünümü ve işlem mutasyonları
// (graph/finance_views*.go), zamanlanmış işler ve sohbet özeti aynı türetmeyi
// buradan alır. Kurallar store/finance_ops.go'da anlatılır; tutar ve tarih
// hesapları internal/calc'tadır. Paket saftır: depoya yazmaz.
package ledger

import (
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Book bir kullanıcının depodaki kayıtları ve türetilmiş hâlidir.
type Book struct {
	UserID store.ID
	Now    time.Time
	Clock  calc.Clock
	// Rates TRY dışı tutarların kurları; nil ise calc.PhoneRates. Toplamlar
	// kullanıcının taban para biriminde olsun diye çağıran Rates.In(profile.baseCurrency)
	// kurar (graph loadBook, widget, sohbet, ay sonu net değer işi).
	Rates calc.Rates
	// Locale kullanıcıya gösterilen metinlerin dili (boş başlıklı hareketin başlığı).
	Locale i18n.Locale
	// Market kullanıcının pazarının kuralları (calc.MarketOf(profil)).
	Market calc.Market
	// Raw depodan okunan kayıtlar (işlem katmanı alanlarıyla).
	Raw store.LedgerState
	// Bases hesap tabanları (Raw.Accounts sırasıyla): bakiye = taban + hareketlerin etkisi.
	Bases []decimal.Decimal
	// Schedules kart ve kredinin takvim tabanı (Raw.Accounts sırasıyla; diğerlerinde nil).
	Schedules []*store.DebtSchedule
	// RecurringBases tekrarlayanların sonraki tarih tabanı (Raw.Recurring sırasıyla).
	RecurringBases []store.LedgerRecurring
	// State türetilmiş hâl: bakiyeler, takvimler, sonraki tarihler ve bu ayki
	// birikimler hesaplanmış; hareket başlıkları gösterilen başlıktır
	// (TransactionTitle: boş başlık Locale dilinde doldurulur). Yazılacak
	// hareket Raw'dan alınır (saklanan başlıkla).
	State store.FinanceState
}

// HasSchedule hesap türünün ödeme takvimi var mı (kart ve kredi).
func HasSchedule(kind string) bool { return kind == calc.AccountCreditCard || kind == calc.AccountLoan }

// Derive kayıtlardan hâli türetir. Takvim profildeki saat dilimiyle ve
// pazarın haftasıyla kurulur (calc.ClockFor). Türetme yalnızca kayıtlara ve
// saat dilimine bağlıdır; now yalnızca bu ayki birikimi (hedefler) belirler.
// Gösterilen başlıkların dili profilden gelir (i18n.UserLocale: profildeki
// dil, yoksa ülke boşsa Türkçe, değilse İngilizce); cihaz dilini de hesaba
// katan çağıran DeriveIn'i kullanır.
func Derive(userID store.ID, raw store.LedgerState, now time.Time, rates calc.Rates) *Book {
	return DeriveIn(userID, raw, now, rates, i18n.UserLocale(raw.Profile.Locale, "", raw.Profile.Country))
}

// DeriveIn Derive'dır; gösterilen metinlerin dili locale'dir (BCP 47).
func DeriveIn(userID store.ID, raw store.LedgerState, now time.Time, rates calc.Rates, locale string) *Book {
	clk := calc.ClockFor(now, raw.Profile)
	b := &Book{UserID: userID, Now: now, Clock: clk, Rates: rates, Locale: i18n.Parse(locale), Market: calc.MarketOf(raw.Profile),
		Raw: raw, State: raw.Finance(),
		Bases: make([]decimal.Decimal, len(raw.Accounts)), Schedules: make([]*store.DebtSchedule, len(raw.Accounts)),
		RecurringBases: make([]store.LedgerRecurring, len(raw.Recurring))}

	// Bakiyeler: taban + hareketlerin etkisi (taban yoksa saklanan bakiye esastır).
	effects := b.Effects(b.State.Accounts, raw.Transactions)
	for i, a := range raw.Accounts {
		base := calc.Sub(a.Balance, effects[i])
		if a.BaseBalance != nil {
			base = calc.Canonical(*a.BaseBalance)
		}
		b.Bases[i] = base
		b.State.Accounts[i].Balance = calc.Add(base, effects[i])
	}
	// Borç takvimleri bakiyelerden sonra (kartta yeni dönem borcu ödeme anındaki bakiyedir).
	for i, a := range raw.Accounts {
		if !HasSchedule(a.Kind) {
			continue
		}
		s := a.Schedule
		if s == nil {
			anchored := ScheduleOf(a.Account, b.PaymentIDs(a.ID), 0)
			s = &anchored
		}
		b.Schedules[i] = s
		b.ApplySchedule(&b.State.Accounts[i], *s)
	}
	// Gösterilen başlıklar (tekrarlayan eşleşmesi de bunlarla yapılır).
	for i := range b.State.Transactions {
		b.State.Transactions[i].Title = TransactionTitle(b.State.Transactions[i], b.State.Accounts, b.Locale)
	}
	// Tekrarlayanların sonraki tarihi.
	for i, r := range raw.Recurring {
		base := r
		if base.NextDateBase == nil {
			next := r.NextDate
			base.NextDateBase, base.Reflected = &next, b.MatchingIDs(r.RecurringPayment)
		}
		b.RecurringBases[i] = base
		b.State.Recurring[i].NextDate = b.NextDate(base)
	}
	// Hedefler: başka ayın birikimi bu ay 0 sayılır.
	month := clk.MonthKey(now)
	for i, g := range raw.Goals {
		if g.SavedMonth != "" && g.SavedMonth != month {
			b.State.Goals[i].SavedThisMonth = "0.00"
		}
	}
	return b
}

// AccountIndex hesabın State.Accounts (ve Raw.Accounts) içindeki sırası; yoksa −1.
func (b *Book) AccountIndex(id string) int {
	for i, a := range b.State.Accounts {
		if a.ID == id {
			return i
		}
	}
	return -1
}

// Account türetilmiş hesabın kopyası; yoksa nil.
func (b *Book) Account(id string) *store.Account {
	if i := b.AccountIndex(id); i >= 0 {
		a := b.State.Accounts[i]
		return &a
	}
	return nil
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

func legAccount(leg store.Transaction) *string {
	if leg.AccountID != nil {
		return leg.AccountID
	}
	return leg.ToAccountID
}

// Effects hareketlerin hesaplara toplam etkisi, hesap sırasıyla. Yazıldığı anda
// saklanan etki varsa o kullanılır (kur değişse de kaymaz); yoksa calc kuralı.
// Kuru bilinmeyen bacak hiçbir bakiyeye girmez (tabanı kurarken de).
func (b *Book) Effects(accounts []store.Account, txs []store.LedgerTransaction) []decimal.Decimal {
	zeroed := make([]store.Account, len(accounts))
	currency := map[string]string{}
	for i, a := range accounts {
		a.Balance = "0"
		zeroed[i] = a
		currency[a.ID] = calc.CurrencyOf(a.Currency)
	}
	ledger := calc.NewBalances(zeroed, b.Rates)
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

// LedgerTx hareketi yazılacak biçime getirir: para birimi hesabınkinden farklı
// her bacağın bugünkü etkisi (calc.EffectAmount) saklanır.
func (b *Book) LedgerTx(tx store.Transaction) store.LedgerTransaction {
	out := store.LedgerTransaction{Transaction: tx}
	for _, leg := range legs(tx) {
		id := legAccount(leg)
		if id == nil {
			continue
		}
		a := b.Account(*id)
		if a == nil || calc.CurrencyOf(a.Currency) == calc.CurrencyOf(tx.Currency) {
			continue
		}
		if v, ok := calc.EffectAmount(tx, *a, b.Rates); ok {
			out.Effects = append(out.Effects, store.TransactionEffect{AccountID: a.ID, Currency: calc.CurrencyOf(a.Currency), Amount: v})
		}
	}
	return out
}

// effectOn hareketin hesaba etkisinin büyüklüğü (hesabın para biriminde):
// saklanan etki, yoksa calc kuralı.
func (b *Book) effectOn(tx store.LedgerTransaction, a store.Account) (decimal.Decimal, bool) {
	for _, e := range tx.Effects {
		if e.AccountID == a.ID && calc.CurrencyOf(e.Currency) == calc.CurrencyOf(a.Currency) {
			return e.Amount, true
		}
	}
	return calc.EffectAmount(tx.Transaction, a, b.Rates)
}

// LedgerAccount hesabı verilen bakiyeyle yazılacak biçime getirir: taban bugünkü
// hareketlerin etkisi çıkarılarak bulunur. resetSchedule doluysa (form) takvim
// tabanı hesabın alanlarından (son ödeme günü dueDay; 0 ise tarihin günü)
// yeniden kurulur ve bugünkü ödemeler ona yansımış sayılır; değilse var olan
// taban korunur ve takvim alanları türetilmiş değerde kalır.
func (b *Book) LedgerAccount(a store.Account, balance decimal.Decimal, resetSchedule bool, dueDay int) store.LedgerAccount {
	a.Balance = calc.Canonical(balance)
	base := calc.Sub(a.Balance, b.Effects([]store.Account{a}, b.Raw.Transactions)[0])
	out := store.LedgerAccount{Account: a, BaseBalance: &base}
	if !HasSchedule(a.Kind) {
		return out
	}
	if i := b.AccountIndex(a.ID); i >= 0 && !resetSchedule && b.Schedules[i] != nil {
		s := *b.Schedules[i]
		out.Schedule = &s
		b.ApplySchedule(&out.Account, s)
		return out
	}
	s := ScheduleOf(a, b.PaymentIDs(a.ID), dueDay)
	out.Schedule = &s
	return out
}

// ---- Borç takvimi ----

// ScheduleOf hesabın takvim alanlarından taban.
func ScheduleOf(a store.Account, reflected []string, dueDay int) store.DebtSchedule {
	return store.DebtSchedule{InstallmentsPaid: a.InstallmentsPaid, NextPaymentDate: a.NextPaymentDate,
		NextPaymentAmount: a.NextPaymentAmount, MinimumPayment: a.MinimumPayment, DueDay: dueDay, Reflected: reflected}
}

// Payments borca gelen ödemeler (transferler), tarih sırasıyla (eşitse kimlik).
func (b *Book) Payments(accountID string) []store.LedgerTransaction {
	var out []store.LedgerTransaction
	for _, tx := range b.Raw.Transactions {
		if tx.Kind == calc.KindTransfer && tx.ToAccountID != nil && *tx.ToAccountID == accountID {
			out = append(out, tx)
		}
	}
	sortByDate(out)
	return out
}

// PaymentIDs borca gelen ödemelerin kimlikleri.
func (b *Book) PaymentIDs(accountID string) []string {
	return ids(b.Payments(accountID))
}

func sortByDate(txs []store.LedgerTransaction) {
	sort.SliceStable(txs, func(i, j int) bool {
		if !txs[i].Date.Equal(txs[j].Date) {
			return txs[i].Date.Before(txs[j].Date)
		}
		return txs[i].ID < txs[j].ID
	})
}

func ids(txs []store.LedgerTransaction) []string {
	var out []string
	for _, tx := range txs {
		out = append(out, tx.ID)
	}
	return out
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
func (b *Book) balanceAt(a store.Account, p store.LedgerTransaction) decimal.Decimal {
	var after []store.LedgerTransaction
	for _, tx := range b.Raw.Transactions {
		if tx.Date.After(p.Date) {
			after = append(after, tx)
		}
	}
	return calc.Sub(a.Balance, b.Effects([]store.Account{a}, after)[0])
}

// ApplySchedule tabanı ona yansımamış ödemelerle ilerletip (calc.AdvanceDebtSchedule)
// hesabın takvim alanlarına yazar. a.Balance türetilmiş olmalı.
func (b *Book) ApplySchedule(a *store.Account, base store.DebtSchedule) {
	var payments []calc.SchedulePayment
	for _, p := range b.Payments(a.ID) {
		if contains(base.Reflected, p.ID) {
			continue
		}
		amount, ok := b.effectOn(p, *a)
		if !ok {
			continue
		}
		payments = append(payments, calc.SchedulePayment{Date: p.Date, Amount: amount, BalanceAfter: b.balanceAt(*a, p)})
	}
	s := calc.AdvanceDebtSchedule(a.Kind, calc.DebtSchedule{InstallmentsPaid: base.InstallmentsPaid, NextPaymentDate: base.NextPaymentDate,
		NextPaymentAmount: base.NextPaymentAmount, MinimumPayment: base.MinimumPayment, DueDay: base.DueDay},
		payments, a.Balance, a.InstallmentsTotal, calc.CardMinimumOf(*a, b.Market), b.Clock)
	a.InstallmentsPaid, a.NextPaymentDate, a.NextPaymentAmount, a.MinimumPayment = s.InstallmentsPaid, s.NextPaymentDate, s.NextPaymentAmount, s.MinimumPayment
}

// DueDay hesabın son ödeme günü: takvim tabanındaki gün, yoksa kayıtlı sonraki
// ödeme tarihinin günü, o da yoksa def.
func (b *Book) DueDay(a *store.Account, def int) int {
	if a == nil {
		return def
	}
	if i := b.AccountIndex(a.ID); i >= 0 && b.Schedules[i] != nil && b.Schedules[i].DueDay > 0 {
		return b.Schedules[i].DueDay
	}
	if a.NextPaymentDate == nil {
		return def
	}
	return b.Clock.Day(*a.NextPaymentDate)
}

// ---- Tekrarlayan ödeme ----

// Matching seriyle eşleşen hareketler (calc.RecurringMatches, gösterilen
// başlıkla: boş başlıklı hareket kullanıcının dilindeki varsayılan başlığıyla
// eşleşir), tarih sırasıyla.
func (b *Book) Matching(r store.RecurringPayment) []store.LedgerTransaction {
	var out []store.LedgerTransaction
	for i, tx := range b.Raw.Transactions {
		shown := tx.Transaction
		if i < len(b.State.Transactions) && b.State.Transactions[i].ID == tx.ID {
			shown.Title = b.State.Transactions[i].Title
		}
		if calc.RecurringMatches(r, shown) {
			out = append(out, tx)
		}
	}
	sortByDate(out)
	return out
}

// Shown hareketin gösterilen başlıklı kopyası (TransactionTitle, Locale dilinde).
func (b *Book) Shown(tx store.Transaction) store.Transaction {
	tx.Title = TransactionTitle(tx, b.State.Accounts, b.Locale)
	return tx
}

// MatchingIDs seriyle eşleşen hareketlerin kimlikleri.
func (b *Book) MatchingIDs(r store.RecurringPayment) []string {
	return ids(b.Matching(r))
}

// NextDate tabana yansımamış eşleşen hareketlerle ilerletilmiş sonraki tarih (calc.AdvanceRecurring).
func (b *Book) NextDate(r store.LedgerRecurring) time.Time {
	var dates []time.Time
	for _, tx := range b.Matching(r.RecurringPayment) {
		if !contains(r.Reflected, tx.ID) {
			dates = append(dates, tx.Date)
		}
	}
	return calc.AdvanceRecurring(r.Frequency, *r.NextDateBase, r.IsPaused, dates, b.Clock)
}

// LedgerRecurring seriyi yazılacak biçime getirir. reset doluysa (form, yeni
// seri) sonraki tarih tabanı r.NextDate olur ve bugünkü eşleşen hareketler ona
// yansımış sayılır; değilse var olan taban korunur.
func (b *Book) LedgerRecurring(r store.RecurringPayment, reset bool) store.LedgerRecurring {
	if !reset {
		for i, x := range b.Raw.Recurring {
			if x.ID == r.ID {
				base := b.RecurringBases[i]
				base.RecurringPayment = r
				base.NextDate = b.NextDate(base)
				return base
			}
		}
	}
	next := r.NextDate
	return store.LedgerRecurring{RecurringPayment: r, NextDateBase: &next, Reflected: b.MatchingIDs(r)}
}

// ---- Depoya işlenecekler ----

// MissingBases tabanı depoda olmayan hesap ve seriler, bu türetmede kurulan
// tabanla. Değişiklikten önce yazılır; yoksa yeni hareket tabana karışırdı.
func (b *Book) MissingBases() ([]store.LedgerAccount, []store.LedgerRecurring) {
	var accounts []store.LedgerAccount
	for i, a := range b.Raw.Accounts {
		if a.BaseBalance == nil || (HasSchedule(a.Kind) && a.Schedule == nil) {
			accounts = append(accounts, b.materialAccount(i))
		}
	}
	var recurring []store.LedgerRecurring
	for i, r := range b.Raw.Recurring {
		if r.NextDateBase == nil {
			recurring = append(recurring, b.materialRecurring(i))
		}
	}
	return accounts, recurring
}

// Stale saklanan değeri türetilmiş hâlden farklı (ya da tabanı olmayan) hesap ve
// seriler, türetilmiş değer ve tabanlarıyla: eski okuyucular ve hatırlatmalar
// için depoya işlenir.
func (b *Book) Stale() ([]store.LedgerAccount, []store.LedgerRecurring) {
	var accounts []store.LedgerAccount
	for i := range b.Raw.Accounts {
		if b.staleAccount(i) {
			accounts = append(accounts, b.materialAccount(i))
		}
	}
	var recurring []store.LedgerRecurring
	for i := range b.Raw.Recurring {
		if b.staleRecurring(i) {
			recurring = append(recurring, b.materialRecurring(i))
		}
	}
	return accounts, recurring
}

func (b *Book) materialAccount(i int) store.LedgerAccount {
	base := b.Bases[i]
	return store.LedgerAccount{Account: b.State.Accounts[i], BaseBalance: &base, Schedule: b.Schedules[i]}
}

func (b *Book) materialRecurring(i int) store.LedgerRecurring {
	r := b.RecurringBases[i]
	r.RecurringPayment = b.State.Recurring[i]
	return r
}

func (b *Book) staleAccount(i int) bool {
	raw, got := b.Raw.Accounts[i], b.State.Accounts[i]
	if raw.BaseBalance == nil || (HasSchedule(raw.Kind) && raw.Schedule == nil) || calc.Cmp(raw.Balance, got.Balance) != 0 {
		return true
	}
	return !equalIntPtr(raw.InstallmentsPaid, got.InstallmentsPaid) || !equalTimePtr(raw.NextPaymentDate, got.NextPaymentDate) ||
		!equalDecPtr(raw.NextPaymentAmount, got.NextPaymentAmount) || !equalDecPtr(raw.MinimumPayment, got.MinimumPayment)
}

func (b *Book) staleRecurring(i int) bool {
	raw := b.Raw.Recurring[i]
	return raw.NextDateBase == nil || !raw.NextDate.Equal(b.State.Recurring[i].NextDate)
}

func equalIntPtr(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func equalTimePtr(a, b *time.Time) bool { return (a == nil) == (b == nil) && (a == nil || a.Equal(*b)) }

func equalDecPtr(a, b *decimal.Decimal) bool {
	return (a == nil) == (b == nil) && (a == nil || calc.Cmp(*a, *b) == 0)
}
