package graph

// Sunucuda hesaplanan finans görünümü ve işlem mutasyonları
// (graph/schema/finance_views.graphqls, docs/decisions/server-calculations.md).
//
// Akış: kullanıcının kayıtları okunur (store.LedgerState), bakiyeler türetilir
// (hesap tabanı + hareketlerin etkisi, calc.Balances), işlem yalnızca
// değişen kayıtları yazar, sonra hâl yeniden okunur, türetilen bakiyeler ve
// bu ayın net değer kaydı depoya işlenir ve görünüm döner. Hesapların hepsi
// internal/calc'tadır; burada seçim, doğrulama ve dönüştürme vardır.

import (
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// fxRates TRY dışı tutarların kuru; nil telefondaki sabit kurlardır
// (calc.PhoneRates: USD 46.20, EUR 50.10). Günlük kur işi gelince buradan beslenir.
var fxRates calc.Rates

// Bir partide en çok kayıt (addTransactions, deleteTransactions).
const maxOpBatch = 200

// previewQueries argüman hatası INVALID_INPUT'a çevrilen önizleme sorguları.
var previewQueries = map[string]bool{"debtPlan": true, "goalPreview": true, "paymentPreview": true, "transactionPreview": true}

// opArgumentError işlem mutasyonlarında ve önizlemelerde argüman çözülürken
// skalerde (Decimal, Time) çıkan hatayı INVALID_INPUT'a çevirir. Alan adı
// argümanla başlar: "input.amount", "amount". syncFinance için nil döner
// (finance.go kendi yolunu yazar).
func opArgumentError(ctx context.Context, err error) *gqlerror.Error {
	fc := graphql.GetFieldContext(ctx)
	if fc == nil || fc.Field.Field == nil || fc.Field.Definition == nil {
		return nil
	}
	switch {
	case fc.Object == "Mutation" && fc.Field.Definition.Type.Name() == "FinanceView":
	case fc.Object == "Query" && previewQueries[fc.Field.Name]:
	default:
		return nil
	}
	var gqlErr *gqlerror.Error
	if !errors.As(err, &gqlErr) || gqlErr.Extensions["code"] != nil {
		return nil
	}
	base := len(fc.Path())
	if len(gqlErr.Path) <= base {
		return nil
	}
	field := inputPath(gqlErr.Path[base:])
	msg := "geçersiz değer"
	switch {
	case errors.Is(err, decimal.ErrFormat):
		msg = `ondalık metin olmalı ("8742.30")`
	case errors.Is(err, decimal.ErrPrecision):
		msg = "en çok 34 anlamlı basamak olabilir"
	}
	return &gqlerror.Error{Path: gqlErr.Path, Locations: gqlErr.Locations, Message: field + ": " + msg,
		Extensions: map[string]any{"code": "INVALID_INPUT", "field": field}}
}

// notFoundField kayıt yok (ya da başka kullanıcının); alan extensions'ta.
func notFoundField(ctx context.Context, field string) error {
	return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: field + ": kayıt bulunamadı",
		Extensions: map[string]any{"code": "NOT_FOUND", "field": field}}
}

// checkErr checker'ın ilk hatasını INVALID_INPUT'a çevirir.
func checkErr(ctx context.Context, c *checker) error {
	if c.err == nil {
		return nil
	}
	return invalidInput(ctx, c.err.field, c.err.msg)
}

// derivedID sunucunun ürettiği kayıt kimliği: parçalardan türetilen UUID
// (aynı girdi aynı kimliği verir; tekrarlanan işlem aynı kaydı yazar).
func derivedID(parts ...string) string {
	sum := sha1.Sum([]byte("yabidi:" + strings.Join(parts, ":")))
	sum[6] = sum[6]&0x0f | 0x50 // sürüm 5
	sum[8] = sum[8]&0x3f | 0x80 // RFC 4122
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16]))
}

// ---- Hâl ----

// book kullanıcının işlem hâlidir: depodaki kayıtlar ve türetilmiş hâl.
type book struct {
	userID store.ID
	now    time.Time
	clk    calc.Clock
	raw    store.LedgerState
	// bases hesap tabanları (raw.Accounts sırasıyla): bakiye = taban + hareketlerin etkisi.
	bases []decimal.Decimal
	// state bakiyeleri türetilmiş, hedeflerin bu ayki birikimi aya göre düzeltilmiş hâl.
	state store.FinanceState
}

func newBook(userID store.ID, raw store.LedgerState, now time.Time) *book {
	clk := calc.NewClock(now, calc.LoadLocation(raw.Profile.TimeZone))
	state := raw.Finance()
	effects := accountEffects(state.Accounts, state.Transactions)
	b := &book{userID: userID, now: now, clk: clk, raw: raw, bases: make([]decimal.Decimal, len(raw.Accounts))}
	for i, a := range raw.Accounts {
		base := calc.Sub(a.Balance, effects[i]) // taban yoksa saklanan bakiye esastır
		if a.BaseBalance != nil {
			base = calc.Canonical(*a.BaseBalance)
		}
		b.bases[i] = base
		state.Accounts[i].Balance = calc.Add(base, effects[i])
	}
	month := clk.MonthKey(now)
	for i, g := range raw.Goals {
		if g.SavedMonth != "" && g.SavedMonth != month {
			state.Goals[i].SavedThisMonth = "0.00"
		}
	}
	b.state = state
	return b
}

// accountEffects hareketlerin hesaplara toplam etkisi, hesap sırasıyla. Kuru
// bilinmeyen hareket hiçbir bakiyeye girmez (tabanı kurarken de).
func accountEffects(accounts []store.Account, txs []store.Transaction) []decimal.Decimal {
	zeroed := make([]store.Account, len(accounts))
	for i, a := range accounts {
		a.Balance = "0"
		zeroed[i] = a
	}
	ledger := calc.NewBalances(zeroed, fxRates)
	for _, tx := range txs {
		_ = ledger.Apply(tx, 1)
	}
	out := make([]decimal.Decimal, len(accounts))
	for i, a := range accounts {
		out[i], _ = ledger.Balance(a.ID)
	}
	return out
}

// ledgerAccount hesabı verilen bakiyeyle yazılacak biçime getirir: taban,
// bugünkü hareketlerin etkisi çıkarılarak bulunur.
func (b *book) ledgerAccount(a store.Account, balance decimal.Decimal) store.LedgerAccount {
	a.Balance = calc.Canonical(balance)
	base := calc.Sub(a.Balance, accountEffects([]store.Account{a}, b.state.Transactions)[0])
	return store.LedgerAccount{Account: a, BaseBalance: &base}
}

func (b *book) accountIndex(id string) int {
	for i, a := range b.state.Accounts {
		if a.ID == id {
			return i
		}
	}
	return -1
}

func (b *book) account(id string) *store.Account {
	if i := b.accountIndex(id); i >= 0 {
		a := b.state.Accounts[i]
		return &a
	}
	return nil
}

func (b *book) transaction(id string) *store.Transaction {
	for _, t := range b.state.Transactions {
		if t.ID == id {
			return &t
		}
	}
	return nil
}

func (b *book) goalIndex(id string) int {
	for i, g := range b.raw.Goals {
		if g.ID == id {
			return i
		}
	}
	return -1
}

func (b *book) recurring(id string) *store.RecurringPayment {
	for _, r := range b.state.Recurring {
		if r.ID == id {
			return &r
		}
	}
	return nil
}

func (b *book) budgetFor(category string) *store.Budget {
	for _, x := range b.state.Budgets {
		if x.Category == category {
			return &x
		}
	}
	return nil
}

func (b *book) notification(id string) *store.Notification {
	for _, n := range b.state.Notifications {
		if n.ID == id {
			return &n
		}
	}
	return nil
}

// ---- Değişiklik ----

// change bir işlemin yazacakları.
type change struct {
	accounts []store.LedgerAccount
	goals    []store.LedgerGoal
	fin      store.FinanceChanges
}

func (c *change) empty() bool {
	return c == nil || (len(c.accounts) == 0 && len(c.goals) == 0 && finEmpty(c.fin))
}

func finEmpty(f store.FinanceChanges) bool {
	return (f.Profile == nil || f.Profile.Empty()) && f.Upserts() == 0 && len(f.DeleteAccounts) == 0 &&
		len(f.DeleteTransactions) == 0 && len(f.DeleteBudgets) == 0 && len(f.DeleteGoals) == 0 &&
		len(f.DeleteRecurring) == 0 && len(f.DeleteNotifications) == 0
}

func (r *Resolver) loadBook(ctx context.Context, userID store.ID, now time.Time) (*book, error) {
	raw, err := r.Store.LedgerState(ctx, userID)
	if err != nil {
		return nil, err
	}
	return newBook(userID, raw, now), nil
}

// write değişikliği yazar: önce bu okumada kurulan tabanlar (hareket yazılmadan
// önce; yoksa yeni hareketin etkisi tabana karışırdı), sonra hesaplar, diğer
// kayıtlar ve hedefler. Her adım tekrarlanabilir.
func (r *Resolver) write(ctx context.Context, b *book, ch *change) error {
	if anchors := b.missingBases(); len(anchors) > 0 {
		if err := r.Store.PutLedgerAccounts(ctx, b.userID, anchors, b.now); err != nil {
			return err
		}
	}
	if err := r.Store.PutLedgerAccounts(ctx, b.userID, ch.accounts, b.now); err != nil {
		return err
	}
	if !finEmpty(ch.fin) {
		if _, _, err := r.Store.ApplyFinanceChanges(ctx, b.userID, ch.fin, b.now); err != nil {
			return err
		}
	}
	return r.Store.PutLedgerGoals(ctx, b.userID, ch.goals, b.now)
}

// missingBases tabanı depoda olmayan hesaplar, bu okumada bulunan tabanla.
func (b *book) missingBases() []store.LedgerAccount {
	var out []store.LedgerAccount
	for i, a := range b.raw.Accounts {
		if a.BaseBalance == nil {
			base := b.bases[i]
			out = append(out, store.LedgerAccount{Account: b.state.Accounts[i], BaseBalance: &base})
		}
	}
	return out
}

// settle türetilen hâli depoya işler: tabanı olmayan ya da saklanan bakiyesi
// farklı hesaplar (eski okuyucular için) ve bu ayın net değer kaydı.
func (r *Resolver) settle(ctx context.Context, b *book) error {
	var puts []store.LedgerAccount
	for i, a := range b.raw.Accounts {
		if a.BaseBalance == nil || calc.Cmp(a.Balance, b.state.Accounts[i].Balance) != 0 {
			base := b.bases[i]
			puts = append(puts, store.LedgerAccount{Account: b.state.Accounts[i], BaseBalance: &base})
		}
	}
	if err := r.Store.PutLedgerAccounts(ctx, b.userID, puts, b.now); err != nil {
		return err
	}
	if len(b.state.Accounts) == 0 {
		return nil
	}
	net := calc.NetWorthOf(b.state.Accounts, fxRates).Net
	snaps, changed := calc.RecordNetWorthSnapshot(b.state.Profile.NetWorthSnapshots, b.clk, net)
	if !changed {
		return nil
	}
	patch := store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &snaps}}
	if _, _, err := r.Store.ApplyFinanceChanges(ctx, b.userID, patch, b.now); err != nil {
		return err
	}
	b.state.Profile.NetWorthSnapshots = snaps
	return nil
}

// mutate bir işlemi çalıştırır: oturum ve telefon denetimi, okuma, işlem
// (doğrulama hatasında hiçbir şey yazılmaz), yazma, yeniden okuma ve görünüm.
func (r *Resolver) mutate(ctx context.Context, op func(b *book) (*change, error)) (*model.FinanceView, error) {
	p, err := principal(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.requirePhone(ctx, p); err != nil {
		return nil, err
	}
	now := r.now()
	b, err := r.loadBook(ctx, p.UserID, now)
	if err != nil {
		return nil, internal(ctx, err)
	}
	ch, err := op(b)
	if err != nil {
		return nil, err
	}
	if !ch.empty() {
		if err := r.write(ctx, b, ch); err != nil {
			return nil, internal(ctx, err)
		}
		if b, err = r.loadBook(ctx, p.UserID, now); err != nil {
			return nil, internal(ctx, err)
		}
	}
	if err := r.settle(ctx, b); err != nil {
		return nil, internal(ctx, err)
	}
	return r.financeView(b), nil
}

// query okuma sorguları için kullanıcının hâlini açar (yazmaz).
func (r *Resolver) query(ctx context.Context) (*book, error) {
	p, err := principal(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.requirePhone(ctx, p); err != nil {
		return nil, err
	}
	b, err := r.loadBook(ctx, p.UserID, r.now())
	if err != nil {
		return nil, internal(ctx, err)
	}
	return b, nil
}

// ---- Görünüm ----

func (r *Resolver) financeView(b *book) *model.FinanceView {
	fs := toFinanceState(b.state, b.now)
	for i, t := range b.state.Transactions {
		if t.InstallmentTotal != nil && *t.InstallmentTotal > 1 {
			v := mulInt(t.Amount, *t.InstallmentTotal)
			fs.Transactions[i].InstallmentTotalAmount = &v
		}
	}
	state := b.state
	return &model.FinanceView{
		ServerTime:      fs.ServerTime,
		TimeZone:        b.clk.Location().String(),
		Today:           dayKey(b.clk, b.clk.Today()),
		CurrentMonth:    b.clk.MonthKey(b.now),
		DaysLeftInMonth: calc.DaysLeftInMonth(b.clk),
		Profile:         fs.Profile,
		Accounts:        fs.Accounts,
		Transactions:    fs.Transactions,
		Budgets:         fs.Budgets,
		Goals:           fs.Goals,
		Recurring:       fs.Recurring,
		Notifications:   fs.Notifications,
		State:           &state,
		Now:             b.now,
		Fixed:           r.DemoFixed,
	}
}

// viewBook görünümün hesap defteri (alan çözücüleri için).
func viewBook(obj *model.FinanceView) *calc.Book {
	clk := calc.NewClock(obj.Now, calc.LoadLocation(obj.State.Profile.TimeZone))
	bk := calc.NewBook(*obj.State, clk, fxRates)
	bk.Fixed = obj.Fixed
	return bk
}

func dayKey(clk calc.Clock, t time.Time) string { return t.In(clk.Location()).Format("2006-01-02") }

// mulInt tutar × n (kesin; n küçük).
func mulInt(d decimal.Decimal, n int) decimal.Decimal {
	parts := make([]decimal.Decimal, 0, max(n, 0))
	for range max(n, 0) {
		parts = append(parts, d)
	}
	return calc.Sum(parts...)
}

// month argümanını ayın başlangıcına çevirir; boşsa bu ay.
func parseMonthArg(ctx context.Context, clk calc.Clock, month *string) (time.Time, error) {
	if month == nil || *month == "" {
		return clk.CurrentMonth(), nil
	}
	if !monthRE.MatchString(*month) {
		return time.Time{}, invalidInput(ctx, "month", "YYYY-MM biçiminde olmalı")
	}
	t, err := clk.ParseMonth(*month)
	if err != nil {
		return time.Time{}, invalidInput(ctx, "month", "YYYY-MM biçiminde olmalı")
	}
	return t, nil
}
