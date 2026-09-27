package graph

// İşlem mutasyonlarının kuralları: doğrulama ve yazılacak kayıtlar. Her işlem
// yalnızca değişikliği (change) kurar; yazma, bakiyelerin türetilmesi ve
// görünüm finance_views.go'dadır. Bir alan geçersizse hiçbir şey yazılmaz.

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Sınırlar (iOS formları).
const (
	maxInstallments     = 36  // kart taksidi
	maxLoanInstallments = 480 // kredinin kalan taksidi
	maxInterestPercent  = 20  // aylık faiz yüzdesi
)

func (c *checker) positive(field string, d decimal.Decimal) {
	if calc.Sign(d) <= 0 {
		c.fail(field, "sıfırdan büyük olmalı")
	}
}

func (c *checker) notNegative(field string, d decimal.Decimal) {
	if calc.Sign(d) < 0 {
		c.fail(field, "eksi olamaz")
	}
}

func (c *checker) dayOfMonth(field string, v *int) {
	if v != nil && (*v < 1 || *v > 31) {
		c.fail(field, "1 ile 31 arasında olmalı")
	}
}

// sameDecimal iki isteğe bağlı ondalık aynı mı (ikisi de boş ya da değerleri eşit).
func sameDecimal(a, b *decimal.Decimal) bool {
	return (a == nil) == (b == nil) && (a == nil || calc.Cmp(*a, *b) == 0)
}

// trimmedText boşlukları atar ve uzunluğu denetler; required ise boş olamaz.
func (c *checker) trimmedText(field, v string, max int, required bool) string {
	v = strings.TrimSpace(v)
	if required && v == "" {
		c.fail(field, "boş olamaz")
	}
	c.text(field, v, max)
	return v
}

// ---- Hareketler ----

// txAccountKinds hareket türüne göre seçilebilen hesaplar (AddTransactionView.AddRules);
// transfer hedefi için nil (arşivsiz her hesap).
func txAccountKinds(kind string, destination bool) []string {
	switch {
	case destination:
		return nil
	case kind == calc.KindExpense:
		return []string{calc.AccountBank, calc.AccountCash, calc.AccountCreditCard}
	default: // gelir ve transfer kaynağı
		return []string{calc.AccountBank, calc.AccountCash, calc.AccountInvestment}
	}
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// txAccount hareketin hesabını denetler. Düzenlemede hesap değişmediyse uygunluk
// aranmaz (eski hareketin hesabı sonradan arşivlenmiş olabilir).
func (b *book) txAccount(c *checker, field string, id *string, kind string, destination bool, previous *string) *store.Account {
	if id == nil {
		return nil
	}
	a := b.Account(*id)
	switch {
	case a == nil:
		c.fail(field, "hesap bulunamadı")
	case previous != nil && *previous == *id:
	case a.IsArchived:
		c.fail(field, "arşivdeki hesap seçilemez")
	case txAccountKinds(kind, destination) != nil && !containsStr(txAccountKinds(kind, destination), a.Kind):
		c.fail(field, "bu hareket için uygun hesap değil")
	}
	return a
}

// transactionFromForm formu doğrular ve kaydedilecek hareketi kurar
// (AddTransactionView.save). original düzenlemede eski hâldir. İkinci dönüş,
// açılacak tekrarlayan serinin kimliğidir.
func (b *book) transactionFromForm(c *checker, f string, in model.TransactionFormInput, original *store.Transaction) (store.Transaction, string) {
	id := c.id(f+".id", in.ID)
	title := c.trimmedText(f+".title", in.Title, maxNameLen, false)
	c.positive(f+".amount", in.Amount)
	kind := string(in.Kind)
	category := ""
	if in.Category != nil {
		category = string(*in.Category)
	}
	if kind == calc.KindExpense {
		switch category {
		case "":
			c.fail(f+".category", "giderde kategori seçilmeli")
		case calc.CategoryIncome:
			c.fail(f+".category", "gider kategorisi olmalı")
		}
	}
	category = calc.TransactionCategory(kind, category)
	accountID := c.optID(f+".accountID", in.AccountID)
	var toAccountID *string
	if kind == calc.KindTransfer {
		toAccountID = c.optID(f+".toAccountID", in.ToAccountID)
		switch {
		case accountID == nil:
			c.fail(f+".accountID", "transferde kaynak hesap seçilmeli")
		case toAccountID == nil:
			c.fail(f+".toAccountID", "transferde hedef hesap seçilmeli")
		case *accountID == *toAccountID:
			c.fail(f+".toAccountID", "kaynak hesaptan farklı olmalı")
		}
	} else if in.ToAccountID != nil {
		c.fail(f+".toAccountID", "yalnızca transferde verilir")
	}
	var prevAccount, prevTo *string
	if original != nil {
		prevAccount, prevTo = original.AccountID, original.ToAccountID
	}
	source := b.txAccount(c, f+".accountID", accountID, kind, false, prevAccount)
	destination := b.txAccount(c, f+".toAccountID", toAccountID, kind, true, prevTo)
	c.timestamp(f+".date", in.Date)
	var note *string
	if in.Note != nil {
		if n := c.trimmedText(f+".note", *in.Note, maxNoteLen, false); n != "" {
			note = &n
		}
	}
	// Düzenlemede verilmeyen para birimi ve tekrarlayan işareti eski değerinde
	// kalır; yeni harekette para birimi kullanıcının tabanıdır.
	currency := b.Rates.Base()
	isRecurring := false
	if original != nil {
		currency, isRecurring = calc.CurrencyOf(original.Currency), original.IsRecurring
	}
	if in.Currency != nil {
		c.currency(f+".currency", *in.Currency)
		currency = *in.Currency
	}
	if in.IsRecurring != nil {
		isRecurring = *in.IsRecurring
	}

	amount := calc.Canonical(in.Amount)
	var current, total *int
	cardExpense := kind == calc.KindExpense && source != nil && source.Kind == calc.AccountCreditCard
	switch {
	case in.InstallmentCurrent != nil || in.InstallmentTotal != nil:
		switch {
		case in.Installments != nil && *in.Installments != 1:
			c.fail(f+".installments", "installmentTotal ile birlikte verilmez")
		case in.InstallmentCurrent == nil || in.InstallmentTotal == nil:
			c.fail(f+".installmentTotal", "installmentCurrent ile birlikte verilmeli")
		case *in.InstallmentTotal < 1 || *in.InstallmentTotal > maxInstallments:
			c.fail(f+".installmentTotal", fmt.Sprintf("1 ile %d arasında olmalı", maxInstallments))
		case *in.InstallmentCurrent < 1 || *in.InstallmentCurrent > *in.InstallmentTotal:
			c.fail(f+".installmentCurrent", "1 ile installmentTotal arasında olmalı")
		default:
			cur, tot := *in.InstallmentCurrent, *in.InstallmentTotal
			current, total = &cur, &tot
		}
	case in.Installments != nil && *in.Installments != 1:
		n := *in.Installments
		switch {
		case n < 1 || n > maxInstallments:
			c.fail(f+".installments", fmt.Sprintf("1 ile %d arasında olmalı", maxInstallments))
		case !cardExpense:
			c.fail(f+".installments", "taksit yalnızca kredi kartı giderinde olur")
		default:
			amount = calc.InstallmentAmount(in.Amount, n)
			cur := 1
			if original != nil && original.InstallmentCurrent != nil {
				cur = min(*original.InstallmentCurrent, n)
			}
			current, total = &cur, &n
		}
	}
	// Boş başlık boş saklanır; gösterilen başlık kullanıcının dilinde doldurulur
	// (ledger.TransactionTitle). Uygulamanın gösterip geri gönderdiği varsayılan
	// başlık (yeni ya da eski hâlin, kullanıcının dilinde ya da eski Türkçe) de
	// kullanıcı metni değildir.
	shape := store.Transaction{Kind: kind, Category: category}
	if ledger.IsDefaultTitle(title, shape, destination, b.Locale) ||
		(original != nil && ledger.IsDefaultTitle(title, *original, ledger.Destination(*original, b.State.Accounts), b.Locale)) {
		title = ""
	}
	src := "manual"
	switch {
	case original != nil:
		src = original.Source
	case in.Source != nil:
		src = string(*in.Source)
	}
	tx := store.Transaction{
		ID: id, Title: title, Amount: amount, Kind: kind, Category: category, AccountID: accountID,
		ToAccountID: toAccountID, Date: in.Date, Note: note, Source: src,
		IsRecurring: isRecurring, InstallmentCurrent: current, InstallmentTotal: total,
		Currency: currency,
	}
	if original != nil {
		tx.ReceiptMatched = original.ReceiptMatched
	}
	// TL karşılığı yalnızca TRY tabanında saklanır (başka tabanda anlamsız).
	if b.Rates.Base() == approxCurrency {
		if v, ok := calc.ApproxTRY(amount, currency, b.Rates); ok {
			tx.ApproxTRY = &v
		}
	}
	recurringID := derivedID("recurring", id)
	if in.RecurringID != nil {
		recurringID = c.id(f+".recurringID", *in.RecurringID)
	}
	return tx, recurringID
}

// checkRates hareketin bakiye etkisi hesaplanabiliyor mu (hesabın para birimine kur).
func (b *book) checkRates(c *checker, field string, tx store.Transaction) {
	var missing *calc.MissingRateError
	if _, err := calc.AddTransaction(b.State.Accounts, tx, b.Rates); errors.As(err, &missing) {
		c.fail(field, fmt.Sprintf("%s → %s kuru bilinmiyor", missing.From, missing.To))
	}
}

// syncRecurring hareketin tekrarlayan işaretine göre seriyi açar ya da siler
// (TxComponents TxRecurring.sync); items partide güncel tutulur. Açılan serinin
// sıklığı frequency'dir (boşsa aylık). Eşleşme ve açılan serinin adı hareketin
// gösterilen başlığıyladır (boş başlıkta kullanıcının dilinde varsayılan başlık).
func (b *book) syncRecurring(ch *change, items *[]store.RecurringPayment, tx store.Transaction, original *store.Transaction, recurringID, frequency string) {
	var shownOriginal *store.Transaction
	if original != nil {
		o := b.Shown(*original)
		shownOriginal = &o
	}
	s := calc.SyncRecurring(*items, b.Shown(tx), shownOriginal, frequency, b.Clock, recurringID)
	if s.Add != nil {
		lr := b.LedgerRecurring(*s.Add, true)
		lr.Reflected = append(lr.Reflected, tx.ID) // seriyi açan hareket tarihi ilerletmez
		ch.recurring = append(ch.recurring, lr)
		*items = append(*items, *s.Add)
	}
	if s.RemoveID != "" {
		ch.fin.DeleteRecurring = append(ch.fin.DeleteRecurring, s.RemoveID)
		kept := (*items)[:0:0]
		for _, r := range *items {
			if r.ID != s.RemoveID {
				kept = append(kept, r)
			}
		}
		*items = kept
	}
}

// addTransactions yeni hareketleri ekler; kimliği zaten olan hareket atlanır.
func (b *book) addTransactions(ctx context.Context, f string, inputs []model.TransactionFormInput, batch bool) (*change, error) {
	if batch && len(inputs) > maxOpBatch {
		return nil, invalidInput(ctx, f, fmt.Sprintf("en çok %d hareket olabilir", maxOpBatch))
	}
	c := &checker{}
	ch := &change{}
	items := append([]store.RecurringPayment{}, b.State.Recurring...)
	seen := map[string]bool{}
	for i, in := range inputs {
		field := f
		if batch {
			field = fmt.Sprintf("%s[%d]", f, i)
		}
		id := c.id(field+".id", in.ID)
		if b.transaction(id) != nil {
			continue
		}
		if seen[id] {
			c.fail(field+".id", "aynı kimlik iki kez var")
		}
		seen[id] = true
		tx, recurringID := b.transactionFromForm(c, field, in, nil)
		if c.err != nil {
			break
		}
		b.checkRates(c, field+".currency", tx)
		ch.txs = append(ch.txs, b.LedgerTx(tx))
		b.syncRecurring(ch, &items, tx, nil, recurringID, seriesFrequency(in))
	}
	return ch, checkErr(ctx, c)
}

func (b *book) updateTransaction(ctx context.Context, in model.TransactionFormInput) (*change, error) {
	c := &checker{}
	id := c.id("input.id", in.ID)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	original := b.transaction(id)
	if original == nil {
		return nil, notFoundField(ctx, "input.id")
	}
	tx, recurringID := b.transactionFromForm(c, "input", in, original)
	if c.err == nil {
		b.checkRates(c, "input.currency", tx)
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	ch := &change{}
	ch.txs = []store.LedgerTransaction{b.LedgerTx(tx)}
	items := append([]store.RecurringPayment{}, b.State.Recurring...)
	b.syncRecurring(ch, &items, tx, original, recurringID, seriesFrequency(in))
	return ch, nil
}

// seriesFrequency formdan açılacak tekrarlayan serinin sıklığı (boşsa aylık).
func seriesFrequency(in model.TransactionFormInput) string {
	if in.RecurrenceFrequency == nil {
		return ""
	}
	return string(*in.RecurrenceFrequency)
}

func (b *book) deleteTransactions(ctx context.Context, f string, ids []string, batch bool) (*change, error) {
	if batch && len(ids) > maxOpBatch {
		return nil, invalidInput(ctx, f, fmt.Sprintf("en çok %d kimlik olabilir", maxOpBatch))
	}
	c := &checker{}
	ch := &change{}
	for i, raw := range ids {
		field := f
		if batch {
			field = fmt.Sprintf("%s[%d]", f, i)
		}
		ch.fin.DeleteTransactions = append(ch.fin.DeleteTransactions, c.id(field, raw))
	}
	return ch, checkErr(ctx, c)
}

// storedTitle saklanacak başlık: varsayılan başlık (uygulamanın gösterip geri
// gönderdiği, ledger.IsDefaultTitle) boş saklanır.
func (b *book) storedTitle(tx store.Transaction) string {
	if ledger.IsDefaultTitle(tx.Title, tx, ledger.Destination(tx, b.State.Accounts), b.Locale) {
		return ""
	}
	return tx.Title
}

func (b *book) restoreTransaction(ctx context.Context, in model.TransactionInput) (*change, error) {
	c := &checker{}
	tx := c.transaction("transaction", in)
	tx.Title = b.storedTitle(tx)
	if c.err == nil {
		b.checkRates(c, "transaction.currency", tx)
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{txs: []store.LedgerTransaction{b.LedgerTx(tx)}}, nil
}

// existing hareketi bulur; kimlik geçersizse INVALID_INPUT, yoksa NOT_FOUND.
func (b *book) existing(ctx context.Context, field, raw string) (*store.Transaction, error) {
	c := &checker{}
	id := c.id(field, raw)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	tx := b.transaction(id)
	if tx == nil {
		return nil, notFoundField(ctx, field)
	}
	return tx, nil
}

func (b *book) splitTransaction(ctx context.Context, rawID string, parts []model.SplitPartInput) (*change, error) {
	original, err := b.existing(ctx, "id", rawID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	if original.Kind != calc.KindExpense {
		c.fail("id", "yalnızca gider bölünür")
	}
	if len(parts) < calc.MinSplitParts || len(parts) > calc.MaxSplitParts {
		c.fail("parts", fmt.Sprintf("%d ile %d arası parça olmalı", calc.MinSplitParts, calc.MaxSplitParts))
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	ids := make([]string, len(parts))
	calcParts := make([]calc.SplitPart, len(parts))
	existingParts := 0
	seen := map[string]bool{}
	for i, p := range parts {
		f := fmt.Sprintf("parts[%d]", i)
		ids[i] = c.id(f+".id", p.ID)
		if p.Category == model.CategoryKeyIncome {
			c.fail(f+".category", "gider kategorisi olmalı")
		}
		switch {
		case i == 0 && ids[i] != original.ID:
			c.fail(f+".id", "ilk parça bölünen hareketin kimliği olmalı")
		case i > 0 && (ids[i] == original.ID || seen[ids[i]]):
			c.fail(f+".id", "her parçanın kimliği farklı olmalı")
		case i > 0 && b.transaction(ids[i]) != nil:
			existingParts++
		}
		seen[ids[i]] = true
		calcParts[i] = calc.SplitPart{Category: string(p.Category), Amount: calc.Canonical(p.Amount)}
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	// Tekrar gelen bölme: parçalar zaten yazılmış ve hareket ilk parçaya dönmüş.
	if existingParts == len(parts)-1 && calc.Cmp(original.Amount, calcParts[0].Amount) == 0 && original.Category == calcParts[0].Category {
		return nil, nil
	}
	if existingParts > 0 {
		return nil, invalidInput(ctx, "parts", "parça kimliklerinden biri başka bir harekete ait")
	}
	switch err := calc.ValidateSplit(*original, calcParts); {
	case errors.Is(err, calc.ErrSplitParts):
		return nil, invalidInput(ctx, "parts", "2 ile 6 arası parça olmalı")
	case errors.Is(err, calc.ErrSplitAmount):
		return nil, invalidInput(ctx, "parts", "her parça sıfırdan büyük olmalı")
	case errors.Is(err, calc.ErrSplitTotal):
		return nil, invalidInput(ctx, "parts", "parçaların toplamı hareketin tutarına eşit olmalı")
	case err != nil:
		return nil, invalidInput(ctx, "parts", err.Error())
	}
	next := 1
	split, err := calc.SplitTransaction(b.State.Accounts, *original, calcParts, func() string {
		id := ids[next]
		next++
		return id
	}, b.Rates)
	if err != nil {
		return nil, invalidInput(ctx, "id", err.Error())
	}
	ch := &change{}
	for _, tx := range append([]store.Transaction{split.Updated}, split.Added...) {
		ch.txs = append(ch.txs, b.LedgerTx(tx))
	}
	return ch, nil
}

func (b *book) revertSplit(ctx context.Context, in model.TransactionInput, partIDs []string) (*change, error) {
	if len(partIDs) > maxOpBatch {
		return nil, invalidInput(ctx, "partIDs", fmt.Sprintf("en çok %d kimlik olabilir", maxOpBatch))
	}
	c := &checker{}
	tx := c.transaction("original", in)
	tx.Title = b.storedTitle(tx)
	ch := &change{txs: []store.LedgerTransaction{b.LedgerTx(tx)}}
	for i, raw := range partIDs {
		if id := c.id(fmt.Sprintf("partIDs[%d]", i), raw); id != tx.ID {
			ch.fin.DeleteTransactions = append(ch.fin.DeleteTransactions, id)
		}
	}
	if c.err == nil {
		b.checkRates(c, "original.currency", tx)
	}
	return ch, checkErr(ctx, c)
}

func (b *book) duplicateTransaction(ctx context.Context, rawID, rawNewID string) (*change, error) {
	c := &checker{}
	newID := c.id("newID", rawNewID)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	if b.transaction(newID) != nil {
		return nil, nil
	}
	original, err := b.existing(ctx, "id", rawID)
	if err != nil {
		return nil, err
	}
	dup := calc.DuplicateTransaction(*original, newID, b.Now)
	b.checkRates(c, "id", dup)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{txs: []store.LedgerTransaction{b.LedgerTx(dup)}}, nil
}

// editTransaction var olan hareketi fn ile değiştirir; fn false dönerse değişiklik yok.
func (b *book) editTransaction(ctx context.Context, rawID string, fn func(tx *store.Transaction) (bool, error)) (*change, error) {
	original, err := b.existing(ctx, "id", rawID)
	if err != nil {
		return nil, err
	}
	tx := *original
	changed, err := fn(&tx)
	if err != nil || !changed {
		return nil, err
	}
	return &change{txs: []store.LedgerTransaction{b.LedgerTx(tx)}}, nil
}

func (b *book) setTransactionCategory(ctx context.Context, rawID string, category model.CategoryKey) (*change, error) {
	return b.editTransaction(ctx, rawID, func(tx *store.Transaction) (bool, error) {
		switch {
		case tx.Kind != calc.KindExpense:
			return false, invalidInput(ctx, "id", "yalnızca giderin kategorisi değişir")
		case category == model.CategoryKeyIncome:
			return false, invalidInput(ctx, "category", "gider kategorisi olmalı")
		case tx.Category == string(category):
			return false, nil
		}
		tx.Category = string(category)
		return true, nil
	})
}

func (b *book) setTransactionRecurring(ctx context.Context, rawID string, isRecurring bool, rawRecurringID *string) (*change, error) {
	original, err := b.existing(ctx, "id", rawID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	recurringID := derivedID("recurring", original.ID)
	if rawRecurringID != nil {
		recurringID = c.id("recurringID", *rawRecurringID)
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	if original.IsRecurring == isRecurring {
		return nil, nil
	}
	tx := *original
	tx.IsRecurring = isRecurring
	ch := &change{txs: []store.LedgerTransaction{b.LedgerTx(tx)}}
	items := append([]store.RecurringPayment{}, b.State.Recurring...)
	b.syncRecurring(ch, &items, tx, original, recurringID, "")
	return ch, nil
}

// ---- Hesaplar ----

// existingAccount hesabı bulur; kimlik geçersizse INVALID_INPUT, yoksa NOT_FOUND.
func (b *book) existingAccount(ctx context.Context, field, raw string) (*store.Account, error) {
	c := &checker{}
	id := c.id(field, raw)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	a := b.Account(id)
	if a == nil {
		return nil, notFoundField(ctx, field)
	}
	return a, nil
}

// accountFromForm formu doğrular ve kaydedilecek hesabı kurar
// (AddAccountView.errors ve buildAccount). existing düzenlemede bugünkü hâldir.
// İkinci dönüş kart ve kredinin son ödeme günüdür (diğerlerinde 0). Dile
// bağlı varsayılan metin saklanmaz (nakit ve kişide kurum boş, notlar
// yazıldığı gibi); uygulama türe göre kendi dilinde gösterir. Eski kaydın
// Türkçe varsayılanları düzenlemede temizlenir (ledger.StripLegacyDefaults).
func (b *book) accountFromForm(c *checker, in model.AccountFormInput, existing *store.Account) (store.Account, int) {
	const f = "input"
	kind := string(in.Kind)
	a := store.Account{ID: c.id(f+".id", in.ID), Kind: kind, Currency: b.Rates.Base()}
	if existing != nil {
		a = ledger.StripLegacyDefaults(*existing)
	}
	a.Name = c.trimmedText(f+".name", in.Name, maxNameLen, true)
	institution := ""
	if in.Institution != nil {
		institution = c.trimmedText(f+".institution", *in.Institution, maxNameLen, false)
	}
	if institution == "" && (kind == calc.AccountBank || kind == calc.AccountCreditCard || kind == calc.AccountLoan) {
		c.fail(f+".institution", "kurum adı boş olamaz")
	}
	var lastFour *string
	if in.LastFour != nil {
		if v := strings.TrimSpace(*in.LastFour); v != "" {
			if !lastFourRE.MatchString(v) {
				c.fail(f+".lastFour", "4 rakam olmalı")
			}
			lastFour = &v
		}
	}
	if in.Currency != nil {
		c.currency(f+".currency", *in.Currency)
		a.Currency = *in.Currency
	}
	note := ""
	if in.Note != nil {
		note = c.trimmedText(f+".note", *in.Note, maxNoteLen, false)
	}
	// Faiz aylık ya da yıllık (APR) girilir; hesaplar aylık orandır (yıllık ÷ 12).
	var rate, annual *decimal.Decimal
	debt := kind == calc.AccountCreditCard || kind == calc.AccountLoan
	switch {
	case !debt:
	case in.AnnualInterestPercent != nil && in.MonthlyInterestPercent != nil:
		c.fail(f+".annualInterestPercent", "monthlyInterestPercent ile birlikte verilmez")
	case in.AnnualInterestPercent != nil:
		y := calc.Canonical(*in.AnnualInterestPercent)
		if calc.Sign(y) < 0 || calc.Cmp(y, decimal.Decimal(fmt.Sprint(calc.MaxAnnualInterestPercent))) > 0 {
			c.fail(f+".annualInterestPercent", fmt.Sprintf("0 ile %d arasında olmalı", calc.MaxAnnualInterestPercent))
		}
		r := calc.MonthlyFromAnnual(y)
		rate, annual = &r, &y
	case in.MonthlyInterestPercent != nil:
		r := calc.Canonical(*in.MonthlyInterestPercent)
		if calc.Sign(r) < 0 || calc.Cmp(r, decimal.Decimal(fmt.Sprint(maxInterestPercent))) > 0 {
			c.fail(f+".monthlyInterestPercent", fmt.Sprintf("0 ile %d arasında olmalı", maxInterestPercent))
		}
		rate = &r
	}
	c.dayOfMonth(f+".statementDay", in.StatementDay)
	c.dayOfMonth(f+".dueDay", in.DueDay)
	balance := calc.Canonical(in.Balance)
	isNew := existing == nil
	// originalBalance: max(eski başlangıç ya da bakiye, yeni bakiye).
	original := func() *decimal.Decimal {
		v := calc.OriginalBalanceAfterEdit(a.OriginalBalance, balance)
		return &v
	}
	// nextDate yeni kayıtta ya da gün değiştiyse sonraki tarih; yoksa eski tarih kalır.
	dueDay := 0
	nextDate := func(def int) {
		dueDay = b.DueDay(existing, def)
		if in.DueDay != nil {
			dueDay = *in.DueDay
		}
		if isNew || dueDay != b.DueDay(existing, def) {
			d := b.Clock.NextDateForDay(dueDay)
			a.NextPaymentDate = &d
		}
	}

	switch kind {
	case calc.AccountBank:
		a.Institution, a.LastFour, a.Balance = institution, lastFour, balance
	case calc.AccountCash:
		c.notNegative(f+".balance", balance)
		a.Institution, a.Balance, a.IsManual = "", balance, true
	case calc.AccountInvestment:
		c.notNegative(f+".balance", balance)
		a.Institution, a.Balance, a.IsManual, a.Note = institution, balance, true, nil
		if note != "" {
			a.Note = &note
		}
	case calc.AccountCreditCard:
		var limit decimal.Decimal
		switch {
		case in.CardLimit == nil || calc.Sign(*in.CardLimit) <= 0:
			c.fail(f+".cardLimit", "kart limiti sıfırdan büyük olmalı")
		default:
			limit = calc.Canonical(*in.CardLimit)
			if calc.Sign(balance) < 0 || calc.Cmp(balance, limit) > 0 {
				c.fail(f+".balance", "borç 0 ile kart limiti arasında olmalı")
			}
		}
		// Kullanıcının yazdığı asgari ödeme oranı saklanır; yazılmadıysa boş kalır
		// ve asgari ödeme ülkenin kuralıyla hesaplanır (calc.CardMinimum).
		var percent *decimal.Decimal
		if in.MinimumPaymentPercent != nil {
			p := calc.Canonical(*in.MinimumPaymentPercent)
			if calc.Cmp(p, "1") < 0 || calc.Cmp(p, "100") > 0 {
				c.fail(f+".minimumPaymentPercent", "1 ile 100 arasında olmalı")
			}
			percent = &p
		}
		statementDay := 1
		switch {
		case in.StatementDay != nil:
			statementDay = *in.StatementDay
		case a.StatementDay != nil:
			statementDay = *a.StatementDay
		}
		balanceChanged := isNew || calc.Cmp(balance, a.Balance) != 0
		// Asgari tutar girdileri değişince yeniden hesaplanır: oran; kuralla
		// hesaplanıyorsa limit (dilim) ve faiz de. Değilse ödemeyle ilerlemiş tutar kalır.
		minimumChanged := !sameDecimal(percent, a.MinimumPaymentPercent) ||
			(percent == nil && (!sameDecimal(&limit, a.CardLimit) || !sameDecimal(rate, a.MonthlyInterestPercent)))
		a.Institution, a.LastFour, a.CardLimit, a.StatementDay = institution, lastFour, &limit, &statementDay
		a.MonthlyInterestPercent, a.MinimumPaymentPercent = rate, percent
		if balanceChanged {
			a.Balance = balance
			a.NextPaymentAmount = &balance
		}
		if balanceChanged || minimumChanged || a.MinimumPayment == nil {
			mp := calc.CardMinimumOf(a, b.Market).Amount(a.Balance)
			a.MinimumPayment = &mp
		}
		nextDate(11)
		a.OriginalBalance = original()
	case calc.AccountLoan:
		if calc.Sign(balance) <= 0 {
			c.fail(f+".balance", "kalan borç sıfırdan büyük olmalı")
		}
		remaining := 0
		switch {
		case in.RemainingInstallments == nil || *in.RemainingInstallments < 1 || *in.RemainingInstallments > maxLoanInstallments:
			c.fail(f+".remainingInstallments", fmt.Sprintf("1 ile %d arasında olmalı", maxLoanInstallments))
		default:
			remaining = *in.RemainingInstallments
		}
		var installment decimal.Decimal
		switch {
		case in.InstallmentAmount == nil || calc.Sign(*in.InstallmentAmount) <= 0:
			c.fail(f+".installmentAmount", "taksit tutarı sıfırdan büyük olmalı")
		default:
			installment = calc.Canonical(*in.InstallmentAmount)
		}
		paid := intOr(a.InstallmentsPaid, 0)
		total := paid + remaining
		a.Institution, a.Balance, a.InstallmentsPaid, a.InstallmentsTotal = institution, balance, &paid, &total
		a.MinimumPayment, a.NextPaymentAmount, a.MonthlyInterestPercent = &installment, &installment, rate
		nextDate(1)
		a.OriginalBalance = original()
	case calc.AccountPerson:
		if calc.Sign(balance) <= 0 {
			c.fail(f+".balance", "borç sıfırdan büyük olmalı")
		}
		a.Institution, a.Balance, a.MonthlyInterestPercent, a.Note = "", balance, nil, nil
		if note != "" {
			a.Note = &note
		}
		a.OriginalBalance = original()
	}
	// Yıllık girilen oran saklanır (aylık girildiyse ya da faiz yoksa boş).
	if debt || kind == calc.AccountPerson {
		a.AnnualInterestPercent = annual
	}
	return a, dueDay
}

func (b *book) addAccount(ctx context.Context, in model.AccountFormInput) (*change, error) {
	c := &checker{}
	if b.Account(c.id("input.id", in.ID)) != nil {
		return nil, checkErr(ctx, c)
	}
	a, dueDay := b.accountFromForm(c, in, nil)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{accounts: []store.LedgerAccount{b.LedgerAccount(a, a.Balance, true, dueDay)}}, nil
}

func (b *book) updateAccount(ctx context.Context, in model.AccountFormInput) (*change, error) {
	existing, err := b.existingAccount(ctx, "input.id", in.ID)
	if err != nil {
		return nil, err
	}
	if existing.Kind != string(in.Kind) {
		return nil, invalidInput(ctx, "input.kind", "hesap türü değiştirilemez")
	}
	c := &checker{}
	a, dueDay := b.accountFromForm(c, in, existing)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{accounts: []store.LedgerAccount{b.LedgerAccount(a, a.Balance, true, dueDay)}}, nil
}

func (b *book) restoreAccount(ctx context.Context, in model.AccountInput) (*change, error) {
	c := &checker{}
	a := c.account("account", in)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{accounts: []store.LedgerAccount{b.LedgerAccount(a, a.Balance, true, 0)}}, nil
}

func (b *book) deleteAccount(ctx context.Context, raw string) (*change, error) {
	c := &checker{}
	id := c.id("id", raw)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	for _, tx := range b.State.Transactions {
		if (tx.AccountID != nil && *tx.AccountID == id) || (tx.ToAccountID != nil && *tx.ToAccountID == id) {
			return nil, invalidInput(ctx, "id", "hareketi olan hesap silinemez; arşivlenebilir")
		}
	}
	if b.Account(id) == nil {
		return nil, nil
	}
	return &change{fin: store.FinanceChanges{DeleteAccounts: []string{id}}}, nil
}

// editAccount var olan hesabı fn ile değiştirir; fn false dönerse değişiklik yok.
func (b *book) editAccount(ctx context.Context, raw string, fn func(a *store.Account) (bool, error)) (*change, error) {
	existing, err := b.existingAccount(ctx, "id", raw)
	if err != nil {
		return nil, err
	}
	a := *existing
	changed, err := fn(&a)
	if err != nil || !changed {
		return nil, err
	}
	return &change{accounts: []store.LedgerAccount{b.LedgerAccount(a, a.Balance, false, 0)}}, nil
}

func (b *book) adjustBalance(ctx context.Context, raw string, balance decimal.Decimal) (*change, error) {
	return b.editAccount(ctx, raw, func(a *store.Account) (bool, error) {
		if calc.Sign(balance) < 0 {
			return false, invalidInput(ctx, "balance", "eksi olamaz")
		}
		if calc.Cmp(balance, a.Balance) == 0 {
			return false, nil
		}
		if a.Kind == calc.AccountInvestment {
			// Bu ayki değişim ay başı değerine göre yeniden hesaplanır (AccountDetailView.apply).
			if pct := calc.InvestmentPercentAfterUpdate(*a, balance); pct != nil {
				a.MonthChangePercent = pct
			}
		}
		a.Balance = calc.Canonical(balance)
		return true, nil
	})
}

// ---- Bütçeler ----

func (c *checker) expenseCategory(field string, category model.CategoryKey) {
	if category == model.CategoryKeyIncome {
		c.fail(field, "gider kategorisi olmalı")
	}
}

// newBudget yeni kategori bütçesi; kimlik kullanıcı ve kategoriden türetilir.
func (b *book) newBudget(category string, limit decimal.Decimal, isFixed bool) store.Budget {
	return store.Budget{ID: derivedID(b.UserID.Hex(), "budget", category), Category: category, Limit: calc.Canonical(limit), IsFixed: isFixed}
}

func (b *book) setBudget(ctx context.Context, category model.CategoryKey, limit decimal.Decimal, isFixed *bool) (*change, error) {
	c := &checker{}
	c.expenseCategory("category", category)
	c.positive("limit", limit)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	existing := b.budgetFor(string(category))
	if existing == nil {
		fixed := isFixed != nil && *isFixed
		return &change{fin: store.FinanceChanges{UpsertBudgets: []store.Budget{b.newBudget(string(category), limit, fixed)}}}, nil
	}
	updated := *existing
	updated.Limit = calc.Canonical(limit)
	if isFixed != nil {
		updated.IsFixed = *isFixed
	}
	if calc.Cmp(updated.Limit, existing.Limit) == 0 && updated.IsFixed == existing.IsFixed {
		return nil, nil
	}
	return &change{fin: store.FinanceChanges{UpsertBudgets: []store.Budget{updated}}}, nil
}

func (b *book) deleteBudget(category model.CategoryKey) *change {
	ch := &change{}
	for _, x := range b.State.Budgets {
		if x.Category == string(category) {
			ch.fin.DeleteBudgets = append(ch.fin.DeleteBudgets, x.ID)
		}
	}
	return ch
}

func (b *book) createDefaultBudgets(ctx context.Context, total decimal.Decimal) (*change, error) {
	c := &checker{}
	c.positive("total", total)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	if len(b.State.Budgets) > 0 {
		return nil, nil
	}
	ch := &change{}
	for _, l := range calc.DefaultBudgets(total, calc.StepsFor(b.Rates.Base(), b.Rates)) {
		ch.fin.UpsertBudgets = append(ch.fin.UpsertBudgets, b.newBudget(l.Category, l.Limit, false))
	}
	return ch, nil
}

func (b *book) rescaleBudgets(ctx context.Context, total decimal.Decimal) (*change, error) {
	c := &checker{}
	c.positive("total", total)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	if len(b.State.Budgets) == 0 {
		return nil, nil
	}
	ch := &change{}
	for _, l := range calc.RescaleBudgets(b.State.Budgets, total, calc.StepsFor(b.Rates.Base(), b.Rates)) {
		if x := b.budgetFor(l.Category); x != nil && calc.Cmp(x.Limit, l.Limit) != 0 {
			updated := *x
			updated.Limit = l.Limit
			ch.fin.UpsertBudgets = append(ch.fin.UpsertBudgets, updated)
		}
	}
	return ch, nil
}

// ---- Hedefler ----

// goalFromForm formu doğrular (NewGoalView). Yeni hedefte tarih en erken yarındır.
func (b *book) goalFromForm(c *checker, in model.GoalFormInput, isNew bool) (name, symbol string) {
	name = c.trimmedText("input.name", in.Name, maxNameLen, true)
	symbol = c.trimmedText("input.symbol", in.Symbol, maxNameLen, true)
	c.positive("input.target", in.Target)
	c.optTimestamp("input.deadline", in.Deadline)
	if isNew && in.Deadline != nil && !in.Deadline.IsZero() && b.Clock.DaysBetween(b.Clock.Today(), *in.Deadline) < 1 {
		c.fail("input.deadline", "en erken yarın olabilir")
	}
	if id := c.optID("input.accountID", in.AccountID); id != nil {
		a := b.Account(*id)
		switch {
		case a == nil:
			c.fail("input.accountID", "hesap bulunamadı")
		case a.IsArchived:
			c.fail("input.accountID", "arşivdeki hesap seçilemez")
		case a.Kind != calc.AccountBank && a.Kind != calc.AccountCash:
			c.fail("input.accountID", "birikim hesabı banka ya da nakit olmalı")
		}
	}
	return name, symbol
}

// addGoal hedef açar. Ücretsiz planda tamamlanmamış hedef sınırı doluysa (calc.GoalLimitReached) PREMIUM_REQUIRED;
// aynı kimlik tekrar gelirse (ağ hatasında yeniden gönderme) sınırdan önce değişiklik yok döner.
func (b *book) addGoal(ctx context.Context, in model.GoalFormInput) (*change, error) {
	c := &checker{}
	id := c.id("input.id", in.ID)
	if b.goalIndex(id) >= 0 {
		return nil, checkErr(ctx, c)
	}
	if b.FreePlan && calc.GoalLimitReached(b.State.Goals) {
		return nil, premiumRequired(ctx, featureGoals)
	}
	name, symbol := b.goalFromForm(c, in, true)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	g := store.Goal{ID: id, Name: name, Symbol: symbol, Target: calc.Canonical(in.Target), Saved: zeroAmount,
		Deadline: in.Deadline, SavedThisMonth: zeroAmount, AccountID: upperOpt(in.AccountID)}
	return &change{goals: []store.LedgerGoal{{Goal: g, SavedMonth: b.Clock.MonthKey(b.Now)}}}, nil
}

func upperOpt(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.ToUpper(*s)
	return &v
}

// ledgerGoal hedefin yazılacak hâli: bugünkü birikimle (bu ayki birikim bu aya ait).
func (b *book) ledgerGoal(i int, g store.Goal) store.LedgerGoal {
	lg := b.Raw.Goals[i]
	lg.Goal = g
	lg.SavedMonth = b.Clock.MonthKey(b.Now)
	lg.Contributions = append([]store.GoalContribution{}, lg.Contributions...)
	return lg
}

func (b *book) existingGoal(ctx context.Context, field, raw string) (int, error) {
	c := &checker{}
	id := c.id(field, raw)
	if err := checkErr(ctx, c); err != nil {
		return -1, err
	}
	i := b.goalIndex(id)
	if i < 0 {
		return -1, notFoundField(ctx, field)
	}
	return i, nil
}

func (b *book) updateGoal(ctx context.Context, in model.GoalFormInput) (*change, error) {
	i, err := b.existingGoal(ctx, "input.id", in.ID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	name, symbol := b.goalFromForm(c, in, false)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	g := b.State.Goals[i]
	g.Name, g.Symbol, g.Target, g.Deadline, g.AccountID = name, symbol, calc.Canonical(in.Target), in.Deadline, upperOpt(in.AccountID)
	reached := calc.Cmp(g.Saved, g.Target) >= 0
	switch {
	case reached && g.CompletedAt == nil:
		now := b.Now
		g.CompletedAt = &now
	case !reached:
		g.CompletedAt = nil
	}
	return &change{goals: []store.LedgerGoal{b.ledgerGoal(i, g)}}, nil
}

func (b *book) deleteGoal(ctx context.Context, raw string) (*change, error) {
	c := &checker{}
	id := c.id("id", raw)
	return &change{fin: store.FinanceChanges{DeleteGoals: []string{id}}}, checkErr(ctx, c)
}

func (b *book) addMoneyToGoal(ctx context.Context, rawGoalID, rawContributionID string, amount decimal.Decimal) (*change, error) {
	i, err := b.existingGoal(ctx, "goalID", rawGoalID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	contributionID := c.id("contributionID", rawContributionID)
	c.positive("amount", amount)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	for _, x := range b.Raw.Goals[i].Contributions {
		if x.ID == contributionID {
			return nil, nil
		}
	}
	g, _ := calc.AddMoneyToGoal(b.State.Goals[i], calc.Canonical(amount), b.Now)
	lg := b.ledgerGoal(i, g)
	lg.Contributions = append(lg.Contributions, store.GoalContribution{
		ID: contributionID, Amount: calc.Canonical(amount), Month: b.Clock.MonthKey(b.Now), Date: b.Now,
	})
	return &change{goals: []store.LedgerGoal{lg}}, nil
}

func (b *book) removeGoalContribution(ctx context.Context, rawGoalID, rawContributionID string) (*change, error) {
	c := &checker{}
	goalID := c.id("goalID", rawGoalID)
	contributionID := c.id("contributionID", rawContributionID)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	i := b.goalIndex(goalID)
	if i < 0 {
		return nil, nil
	}
	lg := b.ledgerGoal(i, b.State.Goals[i])
	for j, x := range lg.Contributions {
		if x.ID != contributionID {
			continue
		}
		g := calc.RemoveMoneyFromGoal(lg.Goal, x.Amount)
		if x.Month != b.Clock.MonthKey(b.Now) {
			g.SavedThisMonth = lg.Goal.SavedThisMonth // önceki ayın eklemesi bu ayın birikimini değiştirmez
		}
		lg.Goal = g
		lg.Contributions = append(lg.Contributions[:j], lg.Contributions[j+1:]...)
		return &change{goals: []store.LedgerGoal{lg}}, nil
	}
	return nil, nil
}

// ---- Borçlar ----

func (b *book) recordDebtPayment(ctx context.Context, in model.DebtPaymentInput) (*change, error) {
	c := &checker{}
	id := c.id("input.id", in.ID)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	if b.transaction(id) != nil {
		return nil, nil
	}
	debt, err := b.existingAccount(ctx, "input.debtID", in.DebtID)
	if err != nil {
		return nil, err
	}
	switch {
	case !calc.IsLiability(debt.Kind):
		c.fail("input.debtID", "borç hesabı (kart, kredi, kişi) olmalı")
	case debt.IsArchived:
		c.fail("input.debtID", "arşivdeki borca ödeme yapılamaz")
	}
	c.positive("input.amount", in.Amount)
	from := c.optID("input.fromAccountID", in.FromAccountID)
	if from != nil {
		a := b.Account(*from)
		switch {
		case a == nil:
			c.fail("input.fromAccountID", "hesap bulunamadı")
		case a.IsArchived:
			c.fail("input.fromAccountID", "arşivdeki hesap seçilemez")
		case a.Kind != calc.AccountBank && a.Kind != calc.AccountCash:
			c.fail("input.fromAccountID", "ödeme banka ya da nakitten yapılır")
		}
	}
	date := b.Now
	if in.Date != nil {
		c.timestamp("input.date", *in.Date)
		date = *in.Date
	}
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	tx := calc.DebtPaymentTransaction(*debt, calc.Canonical(in.Amount), from, date, id, b.Rates.Base())
	b.checkRates(c, "input.amount", tx)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{txs: []store.LedgerTransaction{b.LedgerTx(tx)}}, nil
}

// setDebtStrategy planın yöntemini ve aylık bütçesini yazar. Plan kilitliyse (ücretsiz planda plana birden çok borç
// giriyor) PREMIUM_REQUIRED; kayıtlı ayarlar kalır, Premium'da plan onlarla açılır.
func (b *book) setDebtStrategy(ctx context.Context, strategy *model.PayoffStrategy, monthlyBudget *decimal.Decimal) (*change, error) {
	if strategy == nil && monthlyBudget == nil {
		return nil, invalidInput(ctx, "strategy", "strategy ya da monthlyBudget verilmeli")
	}
	if b.debtPlanLocked() {
		return nil, premiumRequired(ctx, featureDebtPlan)
	}
	patch := store.FinanceProfilePatch{}
	p := b.State.Profile
	if strategy != nil && string(*strategy) != p.DebtStrategy {
		s := string(*strategy)
		patch.DebtStrategy = &s
	}
	if monthlyBudget != nil {
		v := calc.Canonical(*monthlyBudget)
		switch {
		case calc.Sign(v) < 0:
			return nil, invalidInput(ctx, "monthlyBudget", "eksi olamaz")
		case calc.Cmp(calc.Round(v, 0), v) != 0:
			return nil, invalidInput(ctx, "monthlyBudget", "tam lira olmalı")
		case calc.Cmp(v, p.DebtMonthlyBudget) != 0:
			patch.DebtMonthlyBudget = &v
		}
	}
	if patch.Empty() {
		return nil, nil
	}
	return &change{fin: store.FinanceChanges{Profile: &patch}}, nil
}

// ---- Tekrarlayan ----

func (b *book) recurringFromForm(c *checker, in model.RecurringFormInput, existing *store.RecurringPayment) store.RecurringPayment {
	r := store.RecurringPayment{ID: c.id("input.id", in.ID)}
	if existing != nil {
		r = *existing
	}
	r.Title = c.trimmedText("input.title", in.Title, maxNameLen, true)
	c.positive("input.amount", in.Amount)
	r.Amount = calc.Canonical(in.Amount)
	if in.IsIncome != nil {
		r.IsIncome = *in.IsIncome
	}
	if in.IsSubscription != nil {
		r.IsSubscription = *in.IsSubscription
	}
	switch {
	case r.IsIncome && in.Category != model.CategoryKeyIncome:
		c.fail("input.category", "gelirde income olmalı")
	case !r.IsIncome && in.Category == model.CategoryKeyIncome:
		c.fail("input.category", "gider kategorisi olmalı")
	}
	r.Category = string(in.Category)
	r.AccountID = c.optID("input.accountID", in.AccountID)
	if r.AccountID != nil && b.Account(*r.AccountID) == nil {
		c.fail("input.accountID", "hesap bulunamadı")
	}
	r.Frequency = string(in.Frequency)
	c.timestamp("input.nextDate", in.NextDate)
	r.NextDate = in.NextDate
	return r
}

func (b *book) addRecurring(ctx context.Context, in model.RecurringFormInput) (*change, error) {
	c := &checker{}
	if b.recurring(c.id("input.id", in.ID)) != nil {
		return nil, checkErr(ctx, c)
	}
	r := b.recurringFromForm(c, in, nil)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{recurring: []store.LedgerRecurring{b.LedgerRecurring(r, true)}}, nil
}

func (b *book) existingRecurring(ctx context.Context, field, raw string) (*store.RecurringPayment, error) {
	c := &checker{}
	id := c.id(field, raw)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	r := b.recurring(id)
	if r == nil {
		return nil, notFoundField(ctx, field)
	}
	return r, nil
}

func (b *book) updateRecurring(ctx context.Context, in model.RecurringFormInput) (*change, error) {
	existing, err := b.existingRecurring(ctx, "input.id", in.ID)
	if err != nil {
		return nil, err
	}
	c := &checker{}
	r := b.recurringFromForm(c, in, existing)
	if err := checkErr(ctx, c); err != nil {
		return nil, err
	}
	return &change{recurring: []store.LedgerRecurring{b.LedgerRecurring(r, true)}}, nil
}

func (b *book) setRecurringPaused(ctx context.Context, raw string, paused bool) (*change, error) {
	existing, err := b.existingRecurring(ctx, "id", raw)
	if err != nil || existing.IsPaused == paused {
		return nil, err
	}
	r := *existing
	r.IsPaused = paused
	return &change{recurring: []store.LedgerRecurring{b.LedgerRecurring(r, false)}}, nil
}

func (b *book) restoreRecurring(ctx context.Context, in model.RecurringPaymentInput) (*change, error) {
	c := &checker{}
	r := c.recurring("recurring", in)
	return &change{recurring: []store.LedgerRecurring{b.LedgerRecurring(r, true)}}, checkErr(ctx, c)
}

// ---- Bildirimler ----

func (b *book) markNotificationsRead(ctx context.Context, raw *string) (*change, error) {
	ch := &change{}
	if raw != nil {
		c := &checker{}
		id := c.id("id", *raw)
		if err := checkErr(ctx, c); err != nil {
			return nil, err
		}
		if n := b.notification(id); n != nil && !n.IsRead {
			n.IsRead = true
			ch.fin.UpsertNotifications = append(ch.fin.UpsertNotifications, *n)
		}
		return ch, nil
	}
	for _, n := range b.State.Notifications {
		if !n.IsRead {
			n.IsRead = true
			ch.fin.UpsertNotifications = append(ch.fin.UpsertNotifications, n)
		}
	}
	return ch, nil
}

// ---- Profil ----

func (b *book) updateProfile(ctx context.Context, in model.ProfileUpdateInput) (*change, error) {
	c := &checker{}
	var name *string
	if in.UserName != nil {
		v := c.trimmedText("input.userName", *in.UserName, maxNameLen, false)
		name = &v
	}
	// Bildirim tercihleri ve saat dilimi syncFinance'teki kurallarla denetlenir.
	p := c.profile(model.FinanceProfileInput{
		UserName: name, Onboarded: in.Onboarded, AmountsHidden: in.AmountsHidden, BaseCurrency: in.BaseCurrency,
		NotifyPayments: in.NotifyPayments, PaymentReminderDays: in.PaymentReminderDays, NotifyBudget: in.NotifyBudget,
		NotifyWeekly: in.NotifyWeekly, TimeZone: in.TimeZone, Country: in.Country, Locale: in.Locale,
	})
	if c.err != nil {
		c.err.field = strings.Replace(c.err.field, "profile.", "input.", 1)
		return nil, checkErr(ctx, c)
	}
	if p.Empty() {
		return nil, nil
	}
	return &change{fin: store.FinanceChanges{Profile: &p}}, nil
}
