package calc

import (
	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Steps taban para biriminin tutar adımları: borç bütçesi seçicisi, bütçe
// önerileri, kurulumun hazır tutarları ve bütçe dağıtımının yuvarlaması. Hepsi
// para biriminin adım biriminin (StepUnit) sabit katıdır: TRY'nin adımları
// uygulamanın bugünkü lira adımlarıdır (birim 10), USD ve CAD'nin onda biri
// (birim 1).
type Steps struct {
	// Unit adım birimi (TRY 10, USD ve CAD 1).
	Unit decimal.Decimal
	// DebtBudget aylık borç bütçesi seçicisinin adımı ve alt sınırı: 50 birim (TRY 500, USD 50).
	DebtBudget decimal.Decimal
	// DebtBudgetMax seçicinin üst sınırı: 10.000 birim (TRY 100.000, USD 10.000).
	DebtBudgetMax decimal.Decimal
	// Suggestion bütçe önerisinin yuvarlama adımı: 50 birim (TRY 500, USD 50).
	Suggestion decimal.Decimal
	// OverBudget aşılan bütçe önerisinin adımı: 25 birim (TRY 250, USD 25).
	OverBudget decimal.Decimal
	// Preset kurulumdaki hazır tutarların adımı: 500 birim (TRY 5.000, USD 500).
	Preset decimal.Decimal
	// DefaultBudget varsayılan bütçe paylarının yuvarlaması: 5 birim (TRY 50, USD 5).
	DefaultBudget decimal.Decimal
	// Rescale ölçeklenen bütçelerin yuvarlaması: 1 birim (TRY 10, USD 1).
	Rescale decimal.Decimal
	// Average kurulumdaki ortalama giderin yuvarlaması: 10 birim (TRY 100, USD 10).
	Average decimal.Decimal
}

// stepUnits bilinen para birimlerinin adım birimi: TRY bugünkü lira adımları,
// USD ve CAD ondan küçük (ilk yayının pazarları; docs/decisions/markets-and-localization.md).
var stepUnits = map[string]int64{"TRY": 10, "USD": 1, "CAD": 1}

// StepsFor para biriminin adımları (boş kod TRY).
func StepsFor(currency string, rates Rates) Steps {
	u := StepUnit(currency, rates)
	times := func(n int64) decimal.Decimal { return wire(mul(u, fromInt(n))) }
	return Steps{
		Unit: wire(u), DebtBudget: times(50), DebtBudgetMax: times(10_000), Suggestion: times(50), OverBudget: times(25),
		Preset: times(500), DefaultBudget: times(5), Rescale: times(1), Average: times(10),
	}
}

// StepUnit para biriminin adım birimi. TRY 10, USD ve CAD 1. Diğer para
// birimlerinde 1 USD'nin karşılığıdır (kur tablosundan), 1, 2 ya da 5 × 10ⁿ'in
// en yakınına (logaritmik) yuvarlanır, en az 1: EUR 1, SEK 10, HUF 500. Kuru
// bilinmeyen para birimi 1.
func StepUnit(currency string, rates Rates) *apd.Decimal {
	c := CurrencyOf(currency)
	if n, ok := stepUnits[c]; ok {
		return fromInt(n)
	}
	usd, ok1 := rates.tryRate("USD")
	rc, ok2 := rates.tryRate(c)
	if !ok1 || !ok2 {
		return fromInt(1)
	}
	return niceUnit(quo(usd, rc))
}

// niceUnit x'in logaritmik olarak en yakın 1, 2, 5 × 10ⁿ değeri (en az 1).
// Sınırlar √2, √10 ve √50'dir (her aralığın geometrik ortası).
func niceUnit(x *apd.Decimal) *apd.Decimal {
	one := fromInt(1)
	if x.Cmp(one) <= 0 {
		return one
	}
	scale := fromInt(1)
	ten := fromInt(10)
	for mul(scale, ten).Cmp(x) <= 0 {
		scale = mul(scale, ten)
	}
	m := quo(x, scale) // 1 ≤ m < 10
	switch {
	case m.Cmp(num("1.41421356")) < 0:
		return scale
	case m.Cmp(num("3.16227766")) < 0:
		return mul(scale, fromInt(2))
	case m.Cmp(num("7.07106781")) < 0:
		return mul(scale, fromInt(5))
	}
	return mul(scale, ten)
}
