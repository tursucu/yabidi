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
	"log/slog"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Bir partide en çok kayıt (addTransactions, deleteTransactions).
const maxOpBatch = 200

// approxCurrency approxTRY'nin birimi (calc.ApproxTRY): TL karşılığı yalnızca
// taban para birimi TRY olan kullanıcıda yazılır ve gösterilir.
const approxCurrency = "TRY"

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

// transaction saklanan hareket (başlığı kullanıcının yazdığı gibi; boş olabilir).
// Yazmalar bundan kurulur; gösterilen başlık State'tedir.
func (b *book) transaction(id string) *store.Transaction {
	for _, t := range b.Raw.Transactions {
		if t.ID == id {
			tx := t.Transaction
			return &tx
		}
	}
	return nil
}

func (b *book) goalIndex(id string) int {
	for i, g := range b.Raw.Goals {
		if g.ID == id {
			return i
		}
	}
	return -1
}

func (b *book) recurring(id string) *store.RecurringPayment {
	for _, r := range b.State.Recurring {
		if r.ID == id {
			return &r
		}
	}
	return nil
}

func (b *book) budgetFor(category string) *store.Budget {
	for _, x := range b.State.Budgets {
		if x.Category == category {
			return &x
		}
	}
	return nil
}

func (b *book) notification(id string) *store.Notification {
	for _, n := range b.State.Notifications {
		if n.ID == id {
			return &n
		}
	}
	return nil
}

// ---- Değişiklik ----

// change bir işlemin yazacakları.
type change struct {
	accounts  []store.LedgerAccount
	txs       []store.LedgerTransaction
	recurring []store.LedgerRecurring
	goals     []store.LedgerGoal
	// fin silmeler, bütçeler, bildirimler ve profil.
	fin store.FinanceChanges
}

func (c *change) empty() bool {
	return c == nil || (len(c.accounts) == 0 && len(c.txs) == 0 && len(c.recurring) == 0 && len(c.goals) == 0 && finEmpty(c.fin))
}

func finEmpty(f store.FinanceChanges) bool {
	return (f.Profile == nil || f.Profile.Empty()) && f.Upserts() == 0 && len(f.DeleteAccounts) == 0 &&
		len(f.DeleteTransactions) == 0 && len(f.DeleteBudgets) == 0 && len(f.DeleteGoals) == 0 &&
		len(f.DeleteRecurring) == 0 && len(f.DeleteNotifications) == 0
}

// book kullanıcının türetilmiş hâli (ledger.Book) ve işlemlerin yardımcıları.
type book struct {
	*ledger.Book
	// FreePlan kullanıcı ücretsiz planda: Premium sınırları uygulanır (calc/limits.go; Resolver.freePlan).
	FreePlan bool
}

// debtPlanLocked borç planı Premium kapısında: ücretsiz planda plana birden çok borç giriyor.
func (b *book) debtPlanLocked() bool {
	inputs, _ := calc.DebtPlanInputs(b.State.Accounts, b.Rates)
	return b.FreePlan && calc.DebtPlanNeedsPremium(inputs)
}

// loadBook kayıtları okur ve türetir: toplamlar profildeki taban para
// biriminde, gösterilen metinler kullanıcının dilinde (userLocale).
func (r *Resolver) loadBook(ctx context.Context, userID store.ID, now time.Time) (*book, error) {
	raw, err := r.Store.LedgerState(ctx, userID)
	if err != nil {
		return nil, err
	}
	b := ledger.DeriveIn(userID, raw, now, r.Rates, r.userLocale(ctx, userID, raw.Profile))
	// Toplamlar (net değer, ay özeti, bütçe, borç planı, rapor) kullanıcının taban
	// para biriminde (profile.baseCurrency; boşsa TRY), sohbetle aynı
	// (internal/chat/handler.go). Bakiyeler hesabın kendi biriminde kalır.
	b.Rates = r.Rates.In(raw.Profile.BaseCurrency)
	return &book{Book: b}, nil
}

// userLocale kullanıcının dili (i18n.UserLocale): profildeki locale; yoksa en
// son kaydolan cihazın locale'i (yalnızca o zaman cihazlar okunur; okunamazsa
// günlüğe yazılır, istek sürer); o da yoksa ülkesiz eski kullanıcıda Türkçe,
// diğerlerinde İngilizce.
func (r *Resolver) userLocale(ctx context.Context, userID store.ID, p store.FinanceProfile) string {
	device := ""
	if p.Locale == "" {
		devices, err := r.Store.ListDevices(ctx, userID)
		if err != nil {
			slog.Warn("graphql: cihazlar okunamadı, dil profilden", "err", err, "requestId", httpx.GetRequestID(ctx))
		}
		device = store.NewestLocale(devices)
	}
	return i18n.UserLocale(p.Locale, device, p.Country)
}

// presented API'ye verilecek hâlin kopyasıdır: hesapların eski Türkçe
// varsayılanları temizlenir (ledger.StripLegacyDefaults; örnek görünümde
// değil: örnek set kendi dilinde yazılır, spec/mock-data.json), taban para
// birimi TRY değilse hareketlerin TL karşılığı (approxTRY) verilmez.
func (r *Resolver) presented(st store.FinanceState, base string) store.FinanceState {
	if r.DemoFixed == nil {
		accounts := make([]store.Account, len(st.Accounts))
		for i, a := range st.Accounts {
			accounts[i] = ledger.StripLegacyDefaults(a)
		}
		st.Accounts = accounts
	}
	if calc.CurrencyOf(base) != approxCurrency {
		txs := make([]store.Transaction, len(st.Transactions))
		for i, tx := range st.Transactions {
			tx.ApproxTRY = nil
			txs[i] = tx
		}
		st.Transactions = txs
	}
	return st
}

// write değişikliği yazar: önce bu okumada kurulan tabanlar (değişiklikten önce;
// yoksa yeni hareket tabana karışırdı), sonra hesaplar, hareketler, silmeler ve
// diğer kayıtlar, tekrarlayanlar, hedefler. Her adım tekrarlanabilir.
func (r *Resolver) write(ctx context.Context, b *book, ch *change) error {
	accounts, recurring := b.MissingBases()
	if err := r.Store.PutLedgerAccounts(ctx, b.UserID, accounts, b.Now); err != nil {
		return err
	}
	if err := r.Store.PutLedgerRecurring(ctx, b.UserID, recurring, b.Now); err != nil {
		return err
	}
	if err := r.Store.PutLedgerAccounts(ctx, b.UserID, ch.accounts, b.Now); err != nil {
		return err
	}
	if err := r.Store.PutLedgerTransactions(ctx, b.UserID, ch.txs, b.Now); err != nil {
		return err
	}
	if !finEmpty(ch.fin) {
		if _, _, err := r.Store.ApplyFinanceChanges(ctx, b.UserID, ch.fin, b.Now); err != nil {
			return err
		}
	}
	if err := r.Store.PutLedgerRecurring(ctx, b.UserID, ch.recurring, b.Now); err != nil {
		return err
	}
	return r.Store.PutLedgerGoals(ctx, b.UserID, ch.goals, b.Now)
}

// settle türetilen hâli depoya işler: tabanı olmayan ya da saklanan değeri
// (bakiye, borç takvimi, sonraki tarih) farklı kayıtlar (eski okuyucular ve
// hatırlatmalar için) ve bu ayın net değer kaydı.
func (r *Resolver) settle(ctx context.Context, b *book) error {
	accounts, recurring := b.Stale()
	if err := r.Store.PutLedgerAccounts(ctx, b.UserID, accounts, b.Now); err != nil {
		return err
	}
	if err := r.Store.PutLedgerRecurring(ctx, b.UserID, recurring, b.Now); err != nil {
		return err
	}
	if len(b.State.Accounts) == 0 {
		return nil
	}
	net := calc.NetWorthOf(b.State.Accounts, b.Rates).Net
	snaps, changed := calc.RecordNetWorthSnapshot(b.State.Profile.NetWorthSnapshots, b.Clock, net)
	if !changed {
		return nil
	}
	patch := store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &snaps}}
	if _, _, err := r.Store.ApplyFinanceChanges(ctx, b.UserID, patch, b.Now); err != nil {
		return err
	}
	b.State.Profile.NetWorthSnapshots = snaps
	return nil
}

// mutate bir işlemi çalıştırır: oturum ve telefon denetimi, okuma, işlem
// (doğrulama ya da Premium hatasında hiçbir şey yazılmaz), yazma, yeniden okuma ve görünüm.
func (r *Resolver) mutate(ctx context.Context, op func(b *book) (*change, error)) (*model.FinanceView, error) {
	p, err := principal(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.requireUser(ctx, p); err != nil {
		return nil, err
	}
	free, err := r.freePlan(ctx, p.UserID)
	if err != nil {
		return nil, internal(ctx, err)
	}
	now := r.now()
	b, err := r.loadBook(ctx, p.UserID, now)
	if err != nil {
		return nil, internal(ctx, err)
	}
	b.FreePlan = free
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
		b.FreePlan = free
	}
	if err := r.settle(ctx, b); err != nil {
		return nil, internal(ctx, err)
	}
	return r.financeView(b), nil
}

// query okuma sorguları için kullanıcının hâlini açar (yazmaz); ücretsiz planın sınırları hâldedir (FreePlan).
func (r *Resolver) query(ctx context.Context) (*book, error) {
	p, err := principal(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.requireUser(ctx, p); err != nil {
		return nil, err
	}
	free, err := r.freePlan(ctx, p.UserID)
	if err != nil {
		return nil, internal(ctx, err)
	}
	b, err := r.loadBook(ctx, p.UserID, r.now())
	if err != nil {
		return nil, internal(ctx, err)
	}
	b.FreePlan = free
	return b, nil
}

// ---- Görünüm ----

func (r *Resolver) financeView(b *book) *model.FinanceView {
	state := r.presented(b.State, b.Rates.Base())
	fs := toFinanceState(state, b.Now)
	for i, t := range state.Transactions {
		if t.InstallmentTotal != nil && *t.InstallmentTotal > 1 {
			v := mulInt(t.Amount, *t.InstallmentTotal)
			fs.Transactions[i].InstallmentTotalAmount = &v
		}
	}
	// Yıllık faiz pazarın tabanında gösterilir (aylık tabanda null).
	for i, a := range state.Accounts {
		fs.Accounts[i].AnnualInterestPercent = b.Market.AnnualInterest(a.MonthlyInterestPercent, a.AnnualInterestPercent)
	}
	return &model.FinanceView{
		ServerTime:      fs.ServerTime,
		TimeZone:        b.Clock.Location().String(),
		Today:           dayKey(b.Clock, b.Clock.Today()),
		CurrentMonth:    b.Clock.MonthKey(b.Now),
		DaysLeftInMonth: calc.DaysLeftInMonth(b.Clock),
		MarketRules:     marketRulesBlock(b.Market, calc.StepsFor(b.Rates.Base(), b.Rates).Unit),
		Profile:         fs.Profile,
		Accounts:        fs.Accounts,
		Transactions:    fs.Transactions,
		Budgets:         fs.Budgets,
		Goals:           fs.Goals,
		Recurring:       fs.Recurring,
		Notifications:   fs.Notifications,
		State:           &state,
		Now:             b.Now,
		Fixed:           r.DemoFixed,
		Rates:           b.Rates,
		FreePlan:        b.FreePlan,
	}
}

// marketRulesBlock pazarın kuralları (MarketRules); unit taban para biriminin tutar adımı birimi.
func marketRulesBlock(m calc.Market, unit decimal.Decimal) *model.MarketRules {
	return &model.MarketRules{Country: m.Country, InterestBasis: model.InterestBasis(m.InterestBasis),
		WeekStart: model.Weekday(strings.ToLower(m.WeekStart.String())), AmountUnit: unit}
}

// viewBook görünümün hesap defteri (alan çözücüleri için).
func viewBook(obj *model.FinanceView) *calc.Book {
	clk := calc.ClockFor(obj.Now, obj.State.Profile)
	bk := calc.NewBook(*obj.State, clk, obj.Rates)
	bk.Fixed = obj.Fixed
	bk.FreePlan = obj.FreePlan
	return bk
}

func dayKey(clk calc.Clock, t time.Time) string { return t.In(clk.Location()).Format("2006-01-02") }

// mulInt tutar × n.
func mulInt(d decimal.Decimal, n int) decimal.Decimal {
	return calc.Mul(d, decimal.Decimal(fmt.Sprint(n)))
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
