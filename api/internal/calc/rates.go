package calc

import (
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// BaseCurrency toplamların para birimidir.
const BaseCurrency = "TRY"

// Rates para birimi kodu → 1 birimin TRY karşılığıdır ("USD": "46.20"). TRY her
// zaman 1'dir, haritada olması gerekmez. Sıfır ya da eksi kur yok sayılır.
// nil Rates PhoneRates demektir.
type Rates map[string]decimal.Decimal

// PhoneRates telefondaki sabit kurlardır (TxComponents TxFX, 26 Eyl kuru:
// USD 46.20, EUR 50.10). Gerçek kur kaynağı gelene kadar varsayılan budur.
func PhoneRates() Rates { return Rates{"USD": "46.20", "EUR": "50.10"} }

func (r Rates) orDefault() Rates {
	if r == nil {
		return PhoneRates()
	}
	return r
}

// CurrencyOf para birimi kodunu düzenler; boş kod TRY'dir.
func CurrencyOf(code string) string {
	if code == "" {
		return BaseCurrency
	}
	return strings.ToUpper(code)
}

func (r Rates) rate(currency string) (*apd.Decimal, bool) {
	c := CurrencyOf(currency)
	if c == BaseCurrency {
		return fromInt(1), true
	}
	v, ok := r.orDefault()[c]
	if !ok {
		return nil, false
	}
	d := num(v)
	if d.Sign() <= 0 {
		return nil, false
	}
	return d, true
}

// toBase tutarı TRY'ye çevirir: TRY aynen, diğerleri tutar × kur, kuruşa
// yuvarlanır (TxFX.approxTRY kuralı).
func (r Rates) toBase(amount *apd.Decimal, currency string) (*apd.Decimal, bool) {
	if CurrencyOf(currency) == BaseCurrency {
		return amount, true
	}
	rate, ok := r.rate(currency)
	if !ok {
		return nil, false
	}
	return roundTo(mul(amount, rate), 2), true
}

// convert tutarı from biriminden to birimine çevirir: aynıysa aynen, değilse
// tutar × kur(from) / kur(to), kuruşa yuvarlanır.
func (r Rates) convert(amount *apd.Decimal, from, to string) (*apd.Decimal, bool) {
	from, to = CurrencyOf(from), CurrencyOf(to)
	if from == to {
		return amount, true
	}
	if to == BaseCurrency {
		return r.toBase(amount, from)
	}
	rf, ok := r.rate(from)
	if !ok {
		return nil, false
	}
	rt, ok := r.rate(to)
	if !ok {
		return nil, false
	}
	return roundTo(quo(mul(amount, rf), rt), 2), true
}

// txBase hareket tutarının TRY karşılığıdır: TRY hareket aynen; kayıtlı
// approxTRY varsa o; yoksa tutar × kur.
func (r Rates) txBase(tx store.Transaction) (*apd.Decimal, bool) {
	if CurrencyOf(tx.Currency) == BaseCurrency {
		return num(tx.Amount), true
	}
	if tx.ApproxTRY != nil {
		return num(*tx.ApproxTRY), true
	}
	return r.toBase(num(tx.Amount), tx.Currency)
}

// ToBase tutarı TRY'ye çevirir: TRY aynen, diğerleri tutar × kur, kuruşa
// yuvarlanır. Kur yoksa false.
func (r Rates) ToBase(amount decimal.Decimal, currency string) (decimal.Decimal, bool) {
	v, ok := r.toBase(num(amount), currency)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// Convert tutarı from biriminden to birimine çevirir (aynıysa aynen, değilse
// tutar × kur(from) / kur(to), kuruşa yuvarlanır). Kur yoksa false.
func (r Rates) Convert(amount decimal.Decimal, from, to string) (decimal.Decimal, bool) {
	v, ok := r.convert(num(amount), from, to)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// TransactionInBase hareketin TRY karşılığıdır: TRY hareket aynen, kayıtlı
// approxTRY varsa o, yoksa tutar × kur. Kur yoksa false.
func (r Rates) TransactionInBase(tx store.Transaction) (decimal.Decimal, bool) {
	v, ok := r.txBase(tx)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// ApproxTRY TRY dışı hareketin kaydedilecek TL karşılığıdır (TxFX.approxTRY:
// tutar × kur, kuruşa). TRY hareket ya da kuru bilinmeyen birim için false
// (alan boş kalır).
func ApproxTRY(amount decimal.Decimal, currency string, rates Rates) (decimal.Decimal, bool) {
	if CurrencyOf(currency) == BaseCurrency {
		return "", false
	}
	return rates.ToBase(amount, currency)
}
