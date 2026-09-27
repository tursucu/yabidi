package calc

import (
	"errors"
	"fmt"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// MissingRateError hareketin para birimi hesabınkinden farklı ve aradaki kur
// bilinmiyor; bakiye değiştirilmez.
type MissingRateError struct {
	From, To string
}

func (e *MissingRateError) Error() string {
	return fmt.Sprintf("calc: %s → %s kuru yok", e.From, e.To)
}

// Balances hesap bakiyelerini bellekte tutar ve hareketlerin etkisini uygular
// (AppStore.applyBalanceEffect). Girdi dilimine dokunmaz. Hareket ile hesabın
// para birimi farklıysa tutar hesabın birimine çevrilir (TRY hesapta kayıtlı
// approxTRY önce gelir); iOS bu çevirmeyi yapmıyordu, TRY verisinde sonuç aynıdır.
type Balances struct {
	accounts []store.Account
	current  []*apd.Decimal
	rates    Rates
}

// NewBalances hesapların bugünkü bakiyeleriyle başlar. rates nil ise PhoneRates.
func NewBalances(accounts []store.Account, rates Rates) *Balances {
	b := &Balances{accounts: accounts, current: make([]*apd.Decimal, len(accounts)), rates: rates}
	for i, a := range accounts {
		b.current[i] = num(a.Balance)
	}
	return b
}

func (b *Balances) index(id string) int {
	for i, a := range b.accounts {
		if sameID(a.ID, id) {
			return i
		}
	}
	return -1
}

// Apply hareketin etkisini uygular: sign 1 ekler (ekleme, geri yükleme,
// düzenlemede yeni hâl), −1 geri alır (silme, düzenlemede eski hâl).
//   - Gider: hesap azalır; borç hesabında (kart, kredi, kişi) borç artar.
//   - Gelir: hesap artar; borç hesabında borç azalır.
//   - Transfer: kaynak gider gibi, hedef gelir gibi.
//
// Bulunmayan hesap ve bilinmeyen tür yok sayılır. Kur eksikse hiçbir bakiye
// değişmez ve *MissingRateError döner.
func (b *Balances) Apply(tx store.Transaction, sign int) error {
	type change struct {
		i     int
		delta *apd.Decimal
	}
	var changes []change
	step := func(id *string, outflow bool) error {
		if id == nil {
			return nil
		}
		i := b.index(*id)
		if i < 0 {
			return nil
		}
		acc := b.accounts[i]
		v, ok := b.amountFor(tx, acc.Currency)
		if !ok {
			return &MissingRateError{From: CurrencyOf(tx.Currency), To: CurrencyOf(acc.Currency)}
		}
		if outflow != IsLiability(acc.Kind) {
			v = neg(v)
		}
		if sign < 0 {
			v = neg(v)
		}
		changes = append(changes, change{i, v})
		return nil
	}
	var err error
	switch tx.Kind {
	case KindExpense:
		err = step(tx.AccountID, true)
	case KindIncome:
		err = step(tx.AccountID, false)
	case KindTransfer:
		if err = step(tx.AccountID, true); err == nil {
			err = step(tx.ToAccountID, false)
		}
	}
	if err != nil {
		return err
	}
	for _, c := range changes {
		b.current[c.i] = add(b.current[c.i], c.delta)
	}
	return nil
}

// amountFor hareket tutarını hesabın para birimine çevirir.
func (b *Balances) amountFor(tx store.Transaction, currency string) (*apd.Decimal, bool) {
	amount := num(tx.Amount)
	if CurrencyOf(tx.Currency) == CurrencyOf(currency) {
		return amount, true
	}
	if CurrencyOf(currency) == tableCurrency && tx.ApproxTRY != nil {
		return num(*tx.ApproxTRY), true
	}
	return b.rates.convert(amount, tx.Currency, currency)
}

// EffectAmount hareket tutarının hesabın para birimindeki karşılığıdır; Apply
// bunu kullanır. Aynı birimse tutar; TRY hesapta kayıtlı approxTRY; değilse
// kurla çevrilir (kuruşa). Kur yoksa false. Türetilmiş bakiyelerde kur
// değişince bakiye kaymasın diye yazarken saklanabilir.
func EffectAmount(tx store.Transaction, account store.Account, rates Rates) (decimal.Decimal, bool) {
	b := Balances{rates: rates}
	v, ok := b.amountFor(tx, account.Currency)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// Balance hesabın güncel bakiyesidir; hesap yoksa false.
func (b *Balances) Balance(id string) (decimal.Decimal, bool) {
	i := b.index(id)
	if i < 0 {
		return "", false
	}
	return wire(b.current[i]), true
}

// Accounts bütün hesaplar, güncel bakiyeleriyle (girdi sırasıyla; değişmeyen
// hesabın bakiye metni aynen kalır).
func (b *Balances) Accounts() []store.Account {
	out := make([]store.Account, len(b.accounts))
	for i, a := range b.accounts {
		if b.current[i].Cmp(num(a.Balance)) != 0 {
			a.Balance = wire(b.current[i])
		}
		out[i] = a
	}
	return out
}

// Changed bakiyesi değişen hesaplar, yeni bakiyeleriyle (girdi sırasıyla).
// Yazılacak olan yalnızca bunlardır.
func (b *Balances) Changed() []store.Account {
	var out []store.Account
	for i, a := range b.accounts {
		if b.current[i].Cmp(num(a.Balance)) != 0 {
			a.Balance = wire(b.current[i])
			out = append(out, a)
		}
	}
	return out
}

// AddTransaction yeni hareketin bakiye etkisi (AppStore.add): değişen hesaplar.
func AddTransaction(accounts []store.Account, tx store.Transaction, rates Rates) ([]store.Account, error) {
	b := NewBalances(accounts, rates)
	if err := b.Apply(tx, 1); err != nil {
		return nil, err
	}
	return b.Changed(), nil
}

// UpdateTransaction düzenlemenin bakiye etkisi (AppStore.update): eski hâl geri
// alınır, yeni hâl uygulanır.
func UpdateTransaction(accounts []store.Account, old, updated store.Transaction, rates Rates) ([]store.Account, error) {
	b := NewBalances(accounts, rates)
	if err := b.Apply(old, -1); err != nil {
		return nil, err
	}
	if err := b.Apply(updated, 1); err != nil {
		return nil, err
	}
	return b.Changed(), nil
}

// DeleteTransaction silmenin bakiye etkisi (AppStore.delete): etki geri alınır.
func DeleteTransaction(accounts []store.Account, tx store.Transaction, rates Rates) ([]store.Account, error) {
	b := NewBalances(accounts, rates)
	if err := b.Apply(tx, -1); err != nil {
		return nil, err
	}
	return b.Changed(), nil
}

// RestoreTransaction silinen hareketin geri yüklenmesi (AppStore.restore):
// etki yeniden uygulanır. Hareket zaten varsa çağrılmaz (iOS öyle yapar).
func RestoreTransaction(accounts []store.Account, tx store.Transaction, rates Rates) ([]store.Account, error) {
	return AddTransaction(accounts, tx, rates)
}

// SplitPart bölmede bir parça.
type SplitPart struct {
	Category string
	Amount   decimal.Decimal
}

// Split bölmenin sonucu.
type Split struct {
	// Updated ilk parça: özgün kayıt, kategori ve tutarı değişmiş. Diğer
	// alanları (approxTRY dahil) aynen kalır.
	Updated store.Transaction
	// Added diğer parçalar, yeni kimlikle. Özgünden yalnızca başlık, tür,
	// hesap, tarih, not ve kaynak kopyalanır; hedef hesap, para birimi
	// (kurların tabanı olur, nil kurlarda TRY), approxTRY, taksit, tekrarlayan
	// ve fiş bayrakları düşer.
	Added []store.Transaction
	// Accounts bakiyesi değişen hesaplar.
	Accounts []store.Account
}

// Bölme sınırları (SplitView).
const (
	MinSplitParts = 2
	MaxSplitParts = 6
)

// Bölme doğrulama hataları.
var (
	ErrSplitParts  = errors.New("calc: bölmede 2 ile 6 arası parça olmalı")
	ErrSplitAmount = errors.New("calc: her parça sıfırdan büyük olmalı")
	ErrSplitTotal  = errors.New("calc: parçaların toplamı hareketin tutarına eşit olmalı")
)

// ValidateSplit bölme parçalarını denetler (SplitView.isValid): 2–6 parça,
// her parça > 0, toplam tam olarak hareketin tutarı.
func ValidateSplit(original store.Transaction, parts []SplitPart) error {
	if len(parts) < MinSplitParts || len(parts) > MaxSplitParts {
		return ErrSplitParts
	}
	total := zero()
	for _, p := range parts {
		v := num(p.Amount)
		if v.Sign() <= 0 {
			return ErrSplitAmount
		}
		total = add(total, v)
	}
	if total.Cmp(num(original.Amount)) != 0 {
		return ErrSplitTotal
	}
	return nil
}

// SplitTransaction hareketi kategorilere böler (AppStore.split): ilk parça
// özgün kaydı günceller, diğerleri newID ile yeni kayıt olur. Parça yoksa
// sonuç boştur. Doğrulama ayrıdır (ValidateSplit).
func SplitTransaction(accounts []store.Account, original store.Transaction, parts []SplitPart, newID func() string, rates Rates) (Split, error) {
	if len(parts) == 0 {
		return Split{}, nil
	}
	b := NewBalances(accounts, rates)
	updated := original
	updated.Category = parts[0].Category
	updated.Amount = parts[0].Amount
	if err := b.Apply(original, -1); err != nil {
		return Split{}, err
	}
	if err := b.Apply(updated, 1); err != nil {
		return Split{}, err
	}
	out := Split{Updated: updated}
	for _, p := range parts[1:] {
		tx := store.Transaction{
			UserID:    original.UserID,
			ID:        newID(),
			Title:     original.Title,
			Amount:    p.Amount,
			Kind:      original.Kind,
			Category:  p.Category,
			AccountID: original.AccountID,
			Date:      original.Date,
			Note:      original.Note,
			Source:    original.Source,
			Currency:  rates.Base(),
		}
		if err := b.Apply(tx, 1); err != nil {
			return Split{}, err
		}
		out.Added = append(out.Added, tx)
	}
	out.Accounts = b.Changed()
	return out, nil
}

// DebtPaymentTransaction borç ödemesi hareketidir (AppStore.recordPayment):
// kaynak hesaptan borca transfer, kategori other, kaynak manual, para birimi
// currency (çağıran kullanıcının taban para birimini verir; boşsa TRY).
// Başlık boştur: gösterilen başlık kullanıcının dilinde "‹borç adı› ödemesi"dir
// (ledger.TransactionTitle); sunucu dile bağlı metin saklamaz. Bakiye etkisi
// AddTransaction ile uygulanır; borç kapandı mı IsPaidOff ile bakılır.
func DebtPaymentTransaction(debt store.Account, amount decimal.Decimal, sourceID *string, date time.Time, id, currency string) store.Transaction {
	to := debt.ID
	return store.Transaction{
		UserID:      debt.UserID,
		ID:          id,
		Title:       "",
		Amount:      amount,
		Kind:        KindTransfer,
		Category:    CategoryOther,
		AccountID:   sourceID,
		ToAccountID: &to,
		Date:        date,
		Source:      "manual",
		Currency:    CurrencyOf(currency),
	}
}

// IsPaidOff borç bakiyesi 0 ya da altındaysa true (recordPayment'ın dönüşü).
func IsPaidOff(balance decimal.Decimal) bool { return num(balance).Sign() <= 0 }

// InstallmentAmount taksitli alışverişte bir taksidin tutarıdır
// (AddTransactionView.save): count > 1 ise toplam / count kuruşa yuvarlanır,
// değilse toplam.
func InstallmentAmount(total decimal.Decimal, count int) decimal.Decimal {
	if count <= 1 {
		return Canonical(total)
	}
	return wire(roundTo(quo(num(total), fromInt(int64(count))), 2))
}

// TransactionCategory türün zorunlu kategorisidir (AddTransactionView.save):
// gelir → income, transfer → other, gider → seçilen ya da other.
func TransactionCategory(kind, category string) string {
	switch kind {
	case KindIncome:
		return CategoryIncome
	case KindTransfer:
		return CategoryOther
	}
	if category == "" {
		return CategoryOther
	}
	return category
}

// DefaultTransactionTitle eski sunucunun (ve eski uygulamanın) başlık boş
// bırakılınca sakladığı Türkçe başlıktır (AddTransactionView.finalTitle):
// gider → kategori adı; gelir → "Gelir"; transfer → hedef borçsa "‹hedef›
// ödemesi", değilse "‹hedef› transferi", hedef yoksa "Transfer". Artık
// saklanmaz; yalnızca eski kaydı tanımak için kullanılır: bu metinle aynı
// saklanan başlık boş sayılır ve kullanıcının dilinde gösterilir
// (ledger.TransactionTitle).
func DefaultTransactionTitle(kind, category string, destination *store.Account) string {
	switch kind {
	case KindIncome:
		return "Gelir"
	case KindTransfer:
		if destination == nil {
			return "Transfer"
		}
		if IsLiability(destination.Kind) {
			return destination.Name + " ödemesi"
		}
		return destination.Name + " transferi"
	}
	return CategoryTitle(TransactionCategory(kind, category))
}
