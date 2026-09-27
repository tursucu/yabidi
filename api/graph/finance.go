package graph

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Eşitleme sınırları (docs/decisions/data-on-server.md).
const (
	maxSyncChanges = 500  // bir partide upsert + delete; profil sayılmaz
	maxNameLen     = 200  // ad, başlık, kurum, sembol
	maxNoteLen     = 1000 // not, bildirim metni
	maxSnapshots   = 120
)

var (
	uuidRE     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	lastFourRE = regexp.MustCompile(`^[0-9]{4}$`)
	currencyRE = regexp.MustCompile(`^[A-Z]{3}$`)
	monthRE    = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`) // RE2'de \d yalnızca ASCII
)

func invalidInput(ctx context.Context, field, msg string) error {
	return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: field + ": " + msg,
		Extensions: map[string]any{"code": "INVALID_INPUT", "field": field}}
}

func tooManyChanges(ctx context.Context, n int) error {
	return &gqlerror.Error{Path: graphql.GetPath(ctx),
		Message:    fmt.Sprintf("Bir partide en çok %d kayıt olabilir (upsert + delete); bu partide %d var.", maxSyncChanges, n),
		Extensions: map[string]any{"code": "TOO_MANY_CHANGES"}}
}

// serverTime istemciye dönen zaman: UTC, milisaniye.
func serverTime(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }

// argumentError syncFinance argümanı çözülürken skalerde (Decimal, Time) çıkan
// hatayı INVALID_INPUT'a çevirir ve alanı mesajda yazar. Şema doğrulama hataları
// (eksik alan, bilinmeyen enum) yürütmeden önce döner, buraya gelmez.
func argumentError(ctx context.Context, err error) *gqlerror.Error {
	if e := opArgumentError(ctx, err); e != nil { // finance_views.go: işlem mutasyonları ve önizlemeler
		return e
	}
	fc := graphql.GetFieldContext(ctx)
	if fc == nil || fc.Object != "Mutation" || fc.Field.Name != "syncFinance" {
		return nil
	}
	var gqlErr *gqlerror.Error
	if !errors.As(err, &gqlErr) || gqlErr.Extensions["code"] != nil {
		return nil
	}
	// Yol: alan, argüman (changes), sonra girdi alanları. Daha kısaysa çözücünün kendi hatasıdır.
	base := len(fc.Path())
	if len(gqlErr.Path) <= base+1 {
		return nil
	}
	field := inputPath(gqlErr.Path[base+1:])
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

// inputPath yolu "upsertAccounts[2].balance" biçiminde yazar.
func inputPath(p ast.Path) string {
	var b strings.Builder
	for _, el := range p {
		switch v := el.(type) {
		case ast.PathIndex:
			fmt.Fprintf(&b, "[%d]", int(v))
		case ast.PathName:
			if b.Len() > 0 {
				b.WriteByte('.')
			}
			b.WriteString(string(v))
		}
	}
	return b.String()
}

// checkSyncGoals ücretsiz planda partinin hedef sınırının üstünde yeni hedef açmadığını denetler; açıyorsa
// PREMIUM_REQUIRED (feature "goals") döner ve partiden hiçbir şey yazılmaz.
func (r *Resolver) checkSyncGoals(ctx context.Context, userID store.ID, ch store.FinanceChanges) error {
	free, err := r.freePlan(ctx, userID)
	if err != nil {
		return internal(ctx, err)
	}
	if !free {
		return nil
	}
	st, err := r.Store.FinanceState(ctx, userID)
	if err != nil {
		return internal(ctx, err)
	}
	if syncCreatesGoalsOverLimit(st.Goals, ch) {
		return premiumRequired(ctx, featureGoals)
	}
	return nil
}

// syncCreatesGoalsOverLimit parti ücretsiz planın sınırının üstünde yeni hedef açıyor mu: partiden sonra
// tamamlanmamış hedef sayısı sınırı aşıyor ve parti en az bir yeni (kimliği kayıtlı olmayan) tamamlanmamış hedef
// getiriyor. Var olan hedefi düzenlemek (tamamlanmışı yeniden açmak dahil) ve silmek serbesttir; sınırı aşan eski
// hedefler kalır (Premium'u biten kullanıcı).
func syncCreatesGoalsOverLimit(existing []store.Goal, ch store.FinanceChanges) bool {
	after := make(map[string]store.Goal, len(existing))
	for _, g := range existing {
		after[g.ID] = g
	}
	created := false
	for _, g := range ch.UpsertGoals {
		if _, ok := after[g.ID]; !ok && !calc.GoalIsCompleted(g) {
			created = true
		}
		after[g.ID] = g
	}
	for _, id := range ch.DeleteGoals {
		delete(after, id)
	}
	if !created {
		return false
	}
	goals := make([]store.Goal, 0, len(after))
	for _, g := range after {
		goals = append(goals, g)
	}
	return calc.ActiveGoalCount(goals) > calc.FreeActiveGoals
}

// changeCount partideki kayıt sayısıdır (upsert + delete, profil hariç).
func changeCount(c model.FinanceChanges) int {
	return len(c.UpsertAccounts) + len(c.DeleteAccounts) + len(c.UpsertTransactions) + len(c.DeleteTransactions) +
		len(c.UpsertBudgets) + len(c.DeleteBudgets) + len(c.UpsertGoals) + len(c.DeleteGoals) +
		len(c.UpsertRecurring) + len(c.DeleteRecurring) + len(c.UpsertNotifications) + len(c.DeleteNotifications)
}

// fieldError partideki ilk geçersiz alandır.
type fieldError struct{ field, msg string }

// checker partiyi doğrular ve depo biçimine çevirir. Yalnızca ilk hatayı tutar;
// hatadan sonra da çevirir ama sonuç kullanılmaz. Kimlikler büyük harfe çevrilir.
type checker struct{ err *fieldError }

// toStoreChanges partinin tamamını şema sırasıyla doğrular: profil, sonra her
// tür için upsert ve delete; her kayıtta alanlar şemadaki sırayla.
func toStoreChanges(in model.FinanceChanges) (store.FinanceChanges, *fieldError) {
	c := &checker{}
	var out store.FinanceChanges
	if in.Profile != nil {
		p := c.profile(*in.Profile)
		out.Profile = &p
	}
	var ids map[string]bool
	out.UpsertAccounts, ids = convertAll(c, "upsertAccounts", in.UpsertAccounts, c.account, func(a store.Account) string { return a.ID })
	out.DeleteAccounts = c.deletes("deleteAccounts", in.DeleteAccounts, ids)
	out.UpsertTransactions, ids = convertAll(c, "upsertTransactions", in.UpsertTransactions, c.transaction, func(t store.Transaction) string { return t.ID })
	out.DeleteTransactions = c.deletes("deleteTransactions", in.DeleteTransactions, ids)
	out.UpsertBudgets, ids = convertAll(c, "upsertBudgets", in.UpsertBudgets, c.budget, func(b store.Budget) string { return b.ID })
	out.DeleteBudgets = c.deletes("deleteBudgets", in.DeleteBudgets, ids)
	out.UpsertGoals, ids = convertAll(c, "upsertGoals", in.UpsertGoals, c.goal, func(g store.Goal) string { return g.ID })
	out.DeleteGoals = c.deletes("deleteGoals", in.DeleteGoals, ids)
	out.UpsertRecurring, ids = convertAll(c, "upsertRecurring", in.UpsertRecurring, c.recurring, func(r store.RecurringPayment) string { return r.ID })
	out.DeleteRecurring = c.deletes("deleteRecurring", in.DeleteRecurring, ids)
	out.UpsertNotifications, ids = convertAll(c, "upsertNotifications", in.UpsertNotifications, c.notification, func(n store.Notification) string { return n.ID })
	out.DeleteNotifications = c.deletes("deleteNotifications", in.DeleteNotifications, ids)
	return out, c.err
}

// convertAll bir upsert listesini çevirir; aynı kimlik listede iki kez olamaz.
func convertAll[I, O any](c *checker, list string, in []I, conv func(string, I) O, id func(O) string) ([]O, map[string]bool) {
	out := make([]O, 0, len(in))
	seen := make(map[string]bool, len(in))
	for i, v := range in {
		f := fmt.Sprintf("%s[%d]", list, i)
		o := conv(f, v)
		if key := id(o); seen[key] {
			c.fail(f+".id", "aynı kimlik partide iki kez var")
		} else {
			seen[key] = true
		}
		out = append(out, o)
	}
	return out, seen
}

func (c *checker) fail(field, msg string) {
	if c.err == nil {
		c.err = &fieldError{field, msg}
	}
}

func (c *checker) id(field, v string) string {
	if !uuidRE.MatchString(v) {
		c.fail(field, "UUID olmalı")
	}
	return strings.ToUpper(v)
}

func (c *checker) optID(field string, v *string) *string {
	if v == nil {
		return nil
	}
	id := c.id(field, *v)
	return &id
}

func (c *checker) text(field, v string, max int) {
	if utf8.RuneCountInString(v) > max {
		c.fail(field, fmt.Sprintf("en çok %d karakter olabilir", max))
	}
}

func (c *checker) optText(field string, v *string, max int) {
	if v != nil {
		c.text(field, *v, max)
	}
}

func (c *checker) currency(field, v string) {
	if !currencyRE.MatchString(v) {
		c.fail(field, "3 büyük harf olmalı (ör. TRY)")
	}
}

func (c *checker) nonNegative(field string, v *int) {
	if v != nil && *v < 0 {
		c.fail(field, "negatif olamaz")
	}
}

// timestamp boş zamanı reddeder: gqlgen "" metnini sıfır zaman diye çözer, çıktıda null olur.
func (c *checker) timestamp(field string, v time.Time) {
	if v.IsZero() {
		c.fail(field, "RFC 3339 zaman olmalı")
	}
}

func (c *checker) optTimestamp(field string, v *time.Time) {
	if v != nil {
		c.timestamp(field, *v)
	}
}

func (c *checker) deletes(list string, ids []string, upserted map[string]bool) []string {
	out := make([]string, 0, len(ids))
	for i, raw := range ids {
		f := fmt.Sprintf("%s[%d]", list, i)
		id := c.id(f, raw)
		if upserted[id] {
			c.fail(f, "aynı kimlik aynı partide hem upsert hem delete olamaz")
		}
		out = append(out, id)
	}
	return out
}

func (c *checker) profile(in model.FinanceProfileInput) store.FinanceProfilePatch {
	c.optText("profile.userName", in.UserName, maxNameLen)
	c.nonNegative("profile.aiMessagesUsed", in.AiMessagesUsed)
	// aiMessagesUsed yazılmaz: kotayı sunucu (sohbet) sayar, istemci sıfırlayamaz.
	p := store.FinanceProfilePatch{
		UserName: in.UserName, Onboarded: in.Onboarded, DebtMonthlyBudget: in.DebtMonthlyBudget,
		AmountsHidden:  in.AmountsHidden,
		NotifyPayments: in.NotifyPayments, PaymentReminderDays: in.PaymentReminderDays,
		NotifyBudget: in.NotifyBudget, NotifyWeekly: in.NotifyWeekly, TimeZone: in.TimeZone,
		BaseCurrency: in.BaseCurrency,
	}
	if in.DebtStrategy != nil {
		s := string(*in.DebtStrategy)
		p.DebtStrategy = &s
	}
	if in.NetWorthSnapshots != nil {
		if len(in.NetWorthSnapshots) > maxSnapshots {
			c.fail("profile.netWorthSnapshots", fmt.Sprintf("en çok %d kayıt olabilir", maxSnapshots))
		}
		snaps := make([]store.NetWorthSnapshot, 0, len(in.NetWorthSnapshots))
		seen := map[string]bool{}
		for i, s := range in.NetWorthSnapshots {
			f := fmt.Sprintf("profile.netWorthSnapshots[%d].month", i)
			switch {
			case !monthRE.MatchString(s.Month):
				c.fail(f, "YYYY-MM biçiminde olmalı")
			case seen[s.Month]:
				c.fail(f, s.Month+" iki kez var")
			}
			seen[s.Month] = true
			snaps = append(snaps, store.NetWorthSnapshot{Month: s.Month, Value: s.Value})
		}
		p.NetWorthSnapshots = &snaps
	}
	if d := in.PaymentReminderDays; d != nil && (*d < 0 || *d > store.MaxPaymentReminderDays) {
		c.fail("profile.paymentReminderDays", fmt.Sprintf("0 ile %d arasında olmalı", store.MaxPaymentReminderDays))
	}
	if tz := in.TimeZone; tz != nil && !validTimeZone(*tz) {
		c.fail("profile.timeZone", "IANA saat dilimi olmalı (ör. Europe/Istanbul)")
	}
	if cur := in.BaseCurrency; cur != nil {
		c.currency("profile.baseCurrency", *cur)
	}
	if v := in.Country; v != nil {
		country, ok := countryCode(*v)
		if !ok {
			c.fail("profile.country", "2 harf olmalı (ISO 3166-1, ör. US)")
		}
		p.Country = &country
	}
	if v := in.Locale; v != nil {
		tag, ok := i18n.NormalizeTag(*v)
		if !ok {
			c.fail("profile.locale", "BCP 47 dil etiketi olmalı (ör. en-US)")
		}
		p.Locale = &tag
	}
	return p
}

// countryCode ülke kodunu denetler: tam 2 ASCII harf, büyük harfe çevrilir ("us" → "US").
func countryCode(v string) (string, bool) {
	if len(v) != 2 {
		return "", false
	}
	for i := 0; i < 2; i++ {
		if c := v[i] | 0x20; c < 'a' || c > 'z' {
			return "", false
		}
	}
	return strings.ToUpper(v), true
}

// validTimeZone adı tanınan bir IANA saat dilimiyse true. Boş ad ve "Local"
// (sunucunun saati) kabul edilmez.
func validTimeZone(name string) bool {
	if name == "" || name == "Local" || len(name) > 64 {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

func (c *checker) account(f string, in model.AccountInput) store.Account {
	id := c.id(f+".id", in.ID)
	c.text(f+".name", in.Name, maxNameLen)
	c.text(f+".institution", in.Institution, maxNameLen)
	if in.LastFour != nil && !lastFourRE.MatchString(*in.LastFour) {
		c.fail(f+".lastFour", "4 rakam olmalı")
	}
	c.currency(f+".currency", in.Currency)
	c.optText(f+".note", in.Note, maxNoteLen)
	if in.StatementDay != nil && (*in.StatementDay < 1 || *in.StatementDay > 31) {
		c.fail(f+".statementDay", "1 ile 31 arasında olmalı")
	}
	c.optTimestamp(f+".nextPaymentDate", in.NextPaymentDate)
	c.nonNegative(f+".installmentsPaid", in.InstallmentsPaid)
	c.nonNegative(f+".installmentsTotal", in.InstallmentsTotal)
	// Yalnızca yıllık oran verilmişse aylık oran ondan türetilir (hesaplar aylıktır).
	monthly := in.MonthlyInterestPercent
	if monthly == nil && in.AnnualInterestPercent != nil {
		m := calc.MonthlyFromAnnual(*in.AnnualInterestPercent)
		monthly = &m
	}
	return store.Account{
		ID: id, Name: in.Name, Institution: in.Institution, LastFour: in.LastFour, Kind: string(in.Kind),
		Balance: in.Balance, Currency: in.Currency, Note: in.Note, MonthChangePercent: in.MonthChangePercent,
		ConnectionBroken: in.ConnectionBroken, IsManual: in.IsManual, IsArchived: in.IsArchived,
		CardLimit: in.CardLimit, StatementDay: in.StatementDay, MonthlyInterestPercent: monthly,
		AnnualInterestPercent: in.AnnualInterestPercent, MinimumPayment: in.MinimumPayment, MinimumPaymentPercent: in.MinimumPaymentPercent,
		NextPaymentAmount: in.NextPaymentAmount, NextPaymentDate: in.NextPaymentDate, OriginalBalance: in.OriginalBalance,
		InstallmentsPaid: in.InstallmentsPaid, InstallmentsTotal: in.InstallmentsTotal,
	}
}

func (c *checker) transaction(f string, in model.TransactionInput) store.Transaction {
	id := c.id(f+".id", in.ID)
	c.text(f+".title", in.Title, maxNameLen)
	accountID := c.optID(f+".accountID", in.AccountID)
	toAccountID := c.optID(f+".toAccountID", in.ToAccountID)
	c.timestamp(f+".date", in.Date)
	c.optText(f+".note", in.Note, maxNoteLen)
	c.nonNegative(f+".installmentCurrent", in.InstallmentCurrent)
	c.nonNegative(f+".installmentTotal", in.InstallmentTotal)
	c.currency(f+".currency", in.Currency)
	return store.Transaction{
		ID: id, Title: in.Title, Amount: in.Amount, Kind: string(in.Kind), Category: string(in.Category),
		AccountID: accountID, ToAccountID: toAccountID, Date: in.Date, Note: in.Note, Source: string(in.Source),
		IsRecurring: in.IsRecurring, InstallmentCurrent: in.InstallmentCurrent, InstallmentTotal: in.InstallmentTotal,
		NeedsReview: in.NeedsReview, ReceiptMatched: in.ReceiptMatched, Currency: in.Currency, ApproxTRY: in.ApproxTry,
	}
}

func (c *checker) budget(f string, in model.BudgetInput) store.Budget {
	return store.Budget{ID: c.id(f+".id", in.ID), Category: string(in.Category), Limit: in.Limit, IsFixed: in.IsFixed}
}

func (c *checker) goal(f string, in model.GoalInput) store.Goal {
	id := c.id(f+".id", in.ID)
	c.text(f+".name", in.Name, maxNameLen)
	c.text(f+".symbol", in.Symbol, maxNameLen)
	c.optTimestamp(f+".deadline", in.Deadline)
	c.optTimestamp(f+".completedAt", in.CompletedAt)
	accountID := c.optID(f+".accountID", in.AccountID)
	return store.Goal{
		ID: id, Name: in.Name, Symbol: in.Symbol, Target: in.Target, Saved: in.Saved, Deadline: in.Deadline,
		SavedThisMonth: in.SavedThisMonth, CompletedAt: in.CompletedAt, AccountID: accountID,
	}
}

func (c *checker) recurring(f string, in model.RecurringPaymentInput) store.RecurringPayment {
	id := c.id(f+".id", in.ID)
	c.text(f+".title", in.Title, maxNameLen)
	accountID := c.optID(f+".accountID", in.AccountID)
	c.timestamp(f+".nextDate", in.NextDate)
	return store.RecurringPayment{
		ID: id, Title: in.Title, Amount: in.Amount, Category: string(in.Category), AccountID: accountID,
		Frequency: string(in.Frequency), NextDate: in.NextDate, IsSubscription: in.IsSubscription,
		IsIncome: in.IsIncome, IsPaused: in.IsPaused,
	}
}

func (c *checker) notification(f string, in model.NotificationInput) store.Notification {
	id := c.id(f+".id", in.ID)
	c.text(f+".title", in.Title, maxNameLen)
	c.text(f+".body", in.Body, maxNoteLen)
	c.timestamp(f+".date", in.Date)
	c.optText(f+".link", in.Link, maxNoteLen)
	return store.Notification{
		ID: id, Title: in.Title, Body: in.Body, Date: in.Date, Kind: string(in.Kind),
		IsRead: in.IsRead, Tone: string(in.Tone), Link: in.Link,
	}
}

// ---- Depodan GraphQL'e ----

func toFinanceState(st store.FinanceState, now time.Time) *model.FinanceState {
	out := &model.FinanceState{
		Profile:       toFinanceProfile(st.Profile),
		Accounts:      make([]model.Account, 0, len(st.Accounts)),
		Transactions:  make([]model.Transaction, 0, len(st.Transactions)),
		Budgets:       make([]model.Budget, 0, len(st.Budgets)),
		Goals:         make([]model.Goal, 0, len(st.Goals)),
		Recurring:     make([]model.RecurringPayment, 0, len(st.Recurring)),
		Notifications: make([]model.Notification, 0, len(st.Notifications)),
		ServerTime:    serverTime(now),
	}
	for _, a := range st.Accounts {
		out.Accounts = append(out.Accounts, model.Account{
			ID: a.ID, Name: a.Name, Institution: a.Institution, LastFour: a.LastFour, Kind: model.AccountKind(a.Kind),
			Balance: a.Balance, Currency: a.Currency, Note: a.Note, MonthChangePercent: a.MonthChangePercent,
			ConnectionBroken: a.ConnectionBroken, IsManual: a.IsManual, IsArchived: a.IsArchived,
			CardLimit: a.CardLimit, StatementDay: a.StatementDay, MonthlyInterestPercent: a.MonthlyInterestPercent,
			AnnualInterestPercent: a.AnnualInterestPercent, MinimumPayment: a.MinimumPayment, MinimumPaymentPercent: a.MinimumPaymentPercent,
			NextPaymentAmount: a.NextPaymentAmount, NextPaymentDate: utcPtr(a.NextPaymentDate),
			OriginalBalance: a.OriginalBalance, InstallmentsPaid: a.InstallmentsPaid, InstallmentsTotal: a.InstallmentsTotal,
		})
	}
	for _, t := range st.Transactions {
		out.Transactions = append(out.Transactions, model.Transaction{
			ID: t.ID, Title: t.Title, Amount: t.Amount, Kind: model.TransactionKind(t.Kind), Category: model.CategoryKey(t.Category),
			AccountID: t.AccountID, ToAccountID: t.ToAccountID, Date: t.Date.UTC(), Note: t.Note,
			Source: model.TransactionSource(t.Source), IsRecurring: t.IsRecurring,
			InstallmentCurrent: t.InstallmentCurrent, InstallmentTotal: t.InstallmentTotal,
			NeedsReview: t.NeedsReview, ReceiptMatched: t.ReceiptMatched, Currency: t.Currency, ApproxTry: t.ApproxTRY,
		})
	}
	for _, b := range st.Budgets {
		out.Budgets = append(out.Budgets, model.Budget{ID: b.ID, Category: model.CategoryKey(b.Category), Limit: b.Limit, IsFixed: b.IsFixed})
	}
	for _, g := range st.Goals {
		out.Goals = append(out.Goals, model.Goal{
			ID: g.ID, Name: g.Name, Symbol: g.Symbol, Target: g.Target, Saved: g.Saved, Deadline: utcPtr(g.Deadline),
			SavedThisMonth: g.SavedThisMonth, CompletedAt: utcPtr(g.CompletedAt), AccountID: g.AccountID,
		})
	}
	for _, r := range st.Recurring {
		out.Recurring = append(out.Recurring, model.RecurringPayment{
			ID: r.ID, Title: r.Title, Amount: r.Amount, Category: model.CategoryKey(r.Category), AccountID: r.AccountID,
			Frequency: model.RecurrenceFrequency(r.Frequency), NextDate: r.NextDate.UTC(),
			IsSubscription: r.IsSubscription, IsIncome: r.IsIncome, IsPaused: r.IsPaused,
		})
	}
	for _, n := range st.Notifications {
		out.Notifications = append(out.Notifications, model.Notification{
			ID: n.ID, Title: n.Title, Body: n.Body, Date: n.Date.UTC(), Kind: model.NotificationKind(n.Kind),
			IsRead: n.IsRead, Tone: model.BudgetState(n.Tone), Link: n.Link,
		})
	}
	return out
}

func toFinanceProfile(p store.FinanceProfile) *model.FinanceProfile {
	snaps := make([]model.NetWorthSnapshot, 0, len(p.NetWorthSnapshots))
	for _, s := range p.NetWorthSnapshots {
		snaps = append(snaps, model.NetWorthSnapshot{Month: s.Month, Value: s.Value})
	}
	return &model.FinanceProfile{
		UserName: p.UserName, Onboarded: p.Onboarded, DebtStrategy: model.PayoffStrategy(p.DebtStrategy),
		DebtMonthlyBudget: p.DebtMonthlyBudget, AiMessagesUsed: p.AIMessagesUsed, AmountsHidden: p.AmountsHidden,
		NetWorthSnapshots: snaps, NotifyPayments: p.NotifyPayments, PaymentReminderDays: p.PaymentReminderDays,
		NotifyBudget: p.NotifyBudget, NotifyWeekly: p.NotifyWeekly, TimeZone: p.TimeZone,
		BaseCurrency: p.BaseCurrency, Country: p.Country, Locale: p.Locale,
	}
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}
