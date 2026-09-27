package calc

import (
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// BaseCurrency varsayılan taban para birimidir: kurlarda taban verilmemişse
// (nil Rates dahil) toplamlar TRY'dir. Boş para birimi kodu da TRY sayılır
// (CurrencyOf).
const BaseCurrency = "TRY"

// tableCurrency kur tablosunun ve approxTRY'nin birimidir: tablodaki değerler
// 1 birimin TRY karşılığıdır (telefondaki TxFX).
const tableCurrency = "TRY"

// Rates hesapların kullandığı kurlar ve taban para birimidir (*RateTable).
// nil Rates TRY taban ve telefondaki sabit kurlardır (PhoneRates); bütün
// hesaplar nil kabul eder. Kullanıcının tabanıyla:
// PhoneRates().In(profile.baseCurrency).
type Rates = *RateTable

// RateTable kur tablosu ve taban para birimi.
//
// Taban toplamların (net değer, ay özeti, bütçe, borç planı, rapor) para
// birimidir: kullanıcının profile.baseCurrency'si. Tablo TRY üzerindendir:
// para birimi kodu → 1 birimin TRY karşılığı ("USD": "46.20"). TRY her zaman
// 1'dir, tabloda olması gerekmez; sıfır ya da eksi kur yok sayılır. Taban
// dışındaki tutar tabana tutar × kur(birim) / kur(taban) ile çevrilir ve
// kuruşa yuvarlanır; taban TRY iken bu tutar × kur'dur. Tabanla aynı birimdeki
// tutara kur gerekmez (yalnızca USD olan bir kullanıcıda tablo kullanılmaz).
//
// Değer değişmez: In yeni tablo döndürür, alanlar paket dışından yazılmaz;
// paylaşılan kurlar istekler arasında güvenle kullanılır.
type RateTable struct {
	// base CurrencyOf ile düzenlenmiş taban; boşsa TRY.
	base string
	// try kod → 1 birimin TRY karşılığı; nil ise PhoneRates tablosu. Yalnızca okunur.
	try map[string]decimal.Decimal
}

// phoneTable telefondaki sabit kurlardır (TxComponents TxFX, 26 Eyl kuru) ve
// CAD. Yalnızca okunur.
//
// CAD telefonda yok; Kanada için sunucuda eklendi (27 Eyl 2026): TCMB 25 Eyl
// 2026 gösterge kurları (bülten 2026/181) çapraz kuru 1 USD = 1,4145 CAD,
// tablodaki USD kuruna uygulandı: 46,20 / 1,4145 = 32,66. Böylece USD ↔ CAD
// çevrimi o günün kuruyla aynıdır (CAD ↔ TRY tablonun USD kuruna bağlı kalır).
var phoneTable = map[string]decimal.Decimal{"USD": "46.20", "EUR": "50.10", "CAD": "32.66"}

// PhoneRates telefondaki sabit kurlardır (TxComponents TxFX, 26 Eyl kuru:
// USD 46.20, EUR 50.10; sunucuda ayrıca CAD 32.66, phoneTable), TRY tabanla.
// Gerçek kur kaynağı gelene kadar varsayılan budur.
func PhoneRates() Rates { return &RateTable{try: phoneTable} }

// NewRates TRY üzerinden verilen tabloyla (kod → 1 birimin TRY karşılığı)
// TRY tabanlı kurlardır; tablo nil ise PhoneRates'in tablosu. Tablo verildikten
// sonra değiştirilmemelidir. Başka taban için: NewRates(tablo).In("USD").
func NewRates(try map[string]decimal.Decimal) Rates { return &RateTable{try: try} }

// In aynı kur tablosuyla tabanı base olan kurlardır; boş base TRY'dir. Alıcı
// değişmez; nil alıcı PhoneRates'tir.
func (t *RateTable) In(base string) Rates {
	return &RateTable{base: CurrencyOf(base), try: t.table()}
}

// Base toplamların para birimidir (nil ya da taban verilmemişse TRY).
func (t *RateTable) Base() string {
	if t == nil || t.base == "" {
		return BaseCurrency
	}
	return t.base
}

func (t *RateTable) table() map[string]decimal.Decimal {
	if t == nil || t.try == nil {
		return phoneTable
	}
	return t.try
}

// CurrencyOf para birimi kodunu düzenler; boş kod TRY'dir.
func CurrencyOf(code string) string {
	if code == "" {
		return BaseCurrency
	}
	return strings.ToUpper(code)
}

// tryRate 1 birimin TRY karşılığıdır (TRY için 1); kur yoksa false.
func (t *RateTable) tryRate(currency string) (*apd.Decimal, bool) {
	c := CurrencyOf(currency)
	if c == tableCurrency {
		return fromInt(1), true
	}
	v, ok := t.table()[c]
	if !ok {
		return nil, false
	}
	d := num(v)
	if d.Sign() <= 0 {
		return nil, false
	}
	return d, true
}

// rate 1 birimin taban karşılığıdır: kur(birim) / kur(taban); taban TRY iken
// tablodaki değer, tabanın kendisi için 1.
func (t *RateTable) rate(currency string) (*apd.Decimal, bool) {
	c, base := CurrencyOf(currency), t.Base()
	if c == base {
		return fromInt(1), true
	}
	rc, ok := t.tryRate(c)
	if !ok {
		return nil, false
	}
	if base == tableCurrency {
		return rc, true
	}
	rb, ok := t.tryRate(base)
	if !ok {
		return nil, false
	}
	return quo(rc, rb), true
}

// toBase tutarı tabana çevirir: taban birimindeyse aynen, değilse kurla
// (convert), kuruşa yuvarlanır (TxFX.approxTRY kuralı).
func (t *RateTable) toBase(amount *apd.Decimal, currency string) (*apd.Decimal, bool) {
	return t.convert(amount, currency, t.Base())
}

// convert tutarı from biriminden to birimine çevirir: aynıysa aynen, değilse
// tutar × kur(from) / kur(to), kuruşa yuvarlanır (to TRY ise tutar × kur(from)).
// Tabandan bağımsızdır.
func (t *RateTable) convert(amount *apd.Decimal, from, to string) (*apd.Decimal, bool) {
	from, to = CurrencyOf(from), CurrencyOf(to)
	if from == to {
		return amount, true
	}
	rf, ok := t.tryRate(from)
	if !ok {
		return nil, false
	}
	if to == tableCurrency {
		return roundTo(mul(amount, rf), 2), true
	}
	rt, ok := t.tryRate(to)
	if !ok {
		return nil, false
	}
	return roundTo(quo(mul(amount, rf), rt), 2), true
}

// txBase hareket tutarının taban karşılığıdır: taban birimindeyse aynen; taban
// TRY iken kayıtlı approxTRY varsa o; yoksa kurla (toBase).
func (t *RateTable) txBase(tx store.Transaction) (*apd.Decimal, bool) {
	base := t.Base()
	if CurrencyOf(tx.Currency) == base {
		return num(tx.Amount), true
	}
	if tx.ApproxTRY != nil && base == tableCurrency {
		return num(*tx.ApproxTRY), true
	}
	return t.toBase(num(tx.Amount), tx.Currency)
}

// ToBase tutarı tabana çevirir: taban birimindeyse aynen, değilse kurla, kuruşa
// yuvarlanır. Kur yoksa false.
func (t *RateTable) ToBase(amount decimal.Decimal, currency string) (decimal.Decimal, bool) {
	v, ok := t.toBase(num(amount), currency)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// Convert tutarı from biriminden to birimine çevirir (aynıysa aynen, değilse
// tutar × kur(from) / kur(to), kuruşa yuvarlanır); tabandan bağımsızdır. Kur
// yoksa false.
func (t *RateTable) Convert(amount decimal.Decimal, from, to string) (decimal.Decimal, bool) {
	v, ok := t.convert(num(amount), from, to)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// TransactionInBase hareketin taban karşılığıdır: taban birimindeyse aynen,
// taban TRY iken kayıtlı approxTRY varsa o, yoksa kurla. Kur yoksa false.
func (t *RateTable) TransactionInBase(tx store.Transaction) (decimal.Decimal, bool) {
	v, ok := t.txBase(tx)
	if !ok {
		return "", false
	}
	return wire(v), true
}

// ApproxTRY TRY dışı hareketin kaydedilecek TL karşılığıdır (TxFX.approxTRY:
// tutar × kur, kuruşa); tabandan bağımsızdır. TRY hareket ya da kuru
// bilinmeyen birim için false (alan boş kalır).
func ApproxTRY(amount decimal.Decimal, currency string, rates Rates) (decimal.Decimal, bool) {
	if CurrencyOf(currency) == tableCurrency {
		return "", false
	}
	return rates.Convert(amount, currency, tableCurrency)
}
