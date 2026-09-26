package calc

import (
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Precision Swift Decimal'ın mantis sınırıdır: en çok 38 anlamlı basamak.
const Precision = 38

// WireScale kablodaki en çok ondalık basamaktır (Swift WireFormat.maxFractionDigits).
const WireScale = 8

// arith toplama, çıkarma ve çarpma bağlamıdır: 38 basamak, yarım sıfırdan uzağa
// (NSDecimalAdd/NSDecimalMultiply ile .plain).
var arith = apd.Context{
	Precision:   Precision,
	MaxExponent: apd.MaxExponent,
	MinExponent: apd.MinExponent,
	Traps:       apd.DefaultTraps,
	Rounding:    apd.RoundHalfUp,
}

// scaling ondalık basamağa yuvarlama bağlamıdır (NSDecimalRound). Hassasiyet
// geniş tutulur: yuvarlanan sayı 38 basamağı aşsa da sonuç NaN olmaz.
var scaling = apd.Context{
	Precision:   120,
	MaxExponent: apd.MaxExponent,
	MinExponent: apd.MinExponent,
	Traps:       apd.DefaultTraps,
	Rounding:    apd.RoundHalfUp,
}

func zero() *apd.Decimal { return new(apd.Decimal) }

func fromInt(n int64) *apd.Decimal { return apd.New(n, 0) }

// num kablodaki ondalık metni çözer; geçersiz metin 0'dır.
func num(s decimal.Decimal) *apd.Decimal {
	d, _, err := apd.NewFromString(string(s))
	if err != nil || d.Form != apd.Finite {
		return zero()
	}
	return d
}

// numPtr isteğe bağlı tutarı çözer; nil 0'dır.
func numPtr(s *decimal.Decimal) *apd.Decimal {
	if s == nil {
		return zero()
	}
	return num(*s)
}

func add(a, b *apd.Decimal) *apd.Decimal {
	d := new(apd.Decimal)
	if _, err := arith.Add(d, a, b); err != nil {
		return zero()
	}
	return d
}

func sub(a, b *apd.Decimal) *apd.Decimal {
	d := new(apd.Decimal)
	if _, err := arith.Sub(d, a, b); err != nil {
		return zero()
	}
	return d
}

func mul(a, b *apd.Decimal) *apd.Decimal {
	d := new(apd.Decimal)
	if _, err := arith.Mul(d, a, b); err != nil {
		return zero()
	}
	return d
}

// quo a / b, Swift Decimal bölmesiyle aynı (swiftQuo); b sıfırsa 0
// (çağıranlar sıfıra bölmeden önce denetler).
func quo(a, b *apd.Decimal) *apd.Decimal { return swiftQuo(a, b) }

func neg(a *apd.Decimal) *apd.Decimal { return new(apd.Decimal).Neg(a) }

// roundTo NSDecimalRound(scale, .plain): yarım sıfırdan uzağa.
func roundTo(a *apd.Decimal, scale int32) *apd.Decimal {
	return roundWith(a, scale, apd.RoundHalfUp)
}

func roundWith(a *apd.Decimal, scale int32, mode apd.Rounder) *apd.Decimal {
	ctx := scaling
	ctx.Rounding = mode
	d := new(apd.Decimal)
	if _, err := ctx.Quantize(d, a, -scale); err != nil {
		return zero()
	}
	return d
}

func maxNum(a, b *apd.Decimal) *apd.Decimal {
	if a.Cmp(b) >= 0 {
		return a
	}
	return b
}

func minNum(a, b *apd.Decimal) *apd.Decimal {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

// toFloat Swift doubleValue karşılığı (swiftDouble).
func toFloat(a *apd.Decimal) float64 { return swiftDouble(a) }

// ratio part/whole float64 olarak; whole ≤ 0 ise 0 (Swift: limit > 0 ? … : 0).
func ratio(part, whole *apd.Decimal) float64 {
	if whole.Sign() <= 0 {
		return 0
	}
	return toFloat(quo(part, whole))
}

// wire Swift WireFormat.decimalString: en çok 8 ondalığa yarım yukarı
// yuvarlanır, sondaki sıfırlar atılır, en az 2 ondalık yazılır.
func wire(a *apd.Decimal) decimal.Decimal {
	r := roundTo(a, WireScale)
	if r.IsZero() {
		return "0.00"
	}
	var reduced apd.Decimal
	reduced.Reduce(r)
	s := reduced.Text('f')
	dot := strings.IndexByte(s, '.')
	switch {
	case dot < 0:
		s += ".00"
	case len(s)-dot-1 < 2:
		s += strings.Repeat("0", 2-(len(s)-dot-1))
	}
	return decimal.Decimal(s)
}

func wirePtr(a *apd.Decimal) *decimal.Decimal {
	w := wire(a)
	return &w
}

// Add a + b.
func Add(a, b decimal.Decimal) decimal.Decimal { return wire(add(num(a), num(b))) }

// Sub a − b.
func Sub(a, b decimal.Decimal) decimal.Decimal { return wire(sub(num(a), num(b))) }

// Mul a × b, kesin (38 basamak): 30.00 × 12 = 360.00.
func Mul(a, b decimal.Decimal) decimal.Decimal { return wire(mul(num(a), num(b))) }

// Quo a / b, scale ondalığa yarım yukarı yuvarlanır (Swift: (a / b).rounded(scale)).
// b sıfırsa 0.00.
func Quo(a, b decimal.Decimal, scale int) decimal.Decimal {
	return wire(roundTo(quo(num(a), num(b)), int32(scale)))
}

// Neg −a.
func Neg(a decimal.Decimal) decimal.Decimal { return wire(neg(num(a))) }

// Max iki tutarın büyüğü; Min küçüğü.
func Max(a, b decimal.Decimal) decimal.Decimal { return wire(maxNum(num(a), num(b))) }

// Min iki tutarın küçüğü.
func Min(a, b decimal.Decimal) decimal.Decimal { return wire(minNum(num(a), num(b))) }

// Sum tutarların toplamı; boş liste 0.00.
func Sum(values ...decimal.Decimal) decimal.Decimal {
	total := zero()
	for _, v := range values {
		total = add(total, num(v))
	}
	return wire(total)
}

// Cmp a < b ise −1, eşitse 0, büyükse 1 (sayısal: "8742.3" = "8742.30").
func Cmp(a, b decimal.Decimal) int { return num(a).Cmp(num(b)) }

// Sign tutar eksiyse −1, sıfırsa 0, artıysa 1.
func Sign(a decimal.Decimal) int { return num(a).Sign() }

// Round tutarı scale ondalığa yuvarlar, yarımı sıfırdan uzağa (Swift
// Decimal.rounded(scale), NSDecimalRound .plain): 2.5 → 3, −0.125 → −0.13.
func Round(a decimal.Decimal, scale int) decimal.Decimal {
	return wire(roundTo(num(a), int32(scale)))
}

// Canonical tutarı kablo biçimine getirir (WireFormat.decimalString):
// "8742.3" → "8742.30", "20" → "20.00", "0.333333333" → "0.33333333".
func Canonical(a decimal.Decimal) decimal.Decimal { return wire(num(a)) }

// Percent part'ın whole'a oranını tam sayı yüzde olarak verir: kesin
// ondalıkla part × 100 / whole, yarım yukarı (72,5 → 73). whole ≤ 0 ise 0.
// Özet'teki uyarı (HomeView: Int((progress × 100).rounded())) ve sohbet
// özetinin usedPercent'i bu kuraldır.
func Percent(part, whole decimal.Decimal) int { return percentOf(num(part), num(whole)) }

func percentOf(part, whole *apd.Decimal) int {
	if whole.Sign() <= 0 {
		return 0
	}
	r := roundTo(quo(mul(part, fromInt(100)), whole), 0)
	n, err := r.Int64()
	if err != nil {
		return 0
	}
	return int(n)
}

// Ratio part / whole float64 olarak; whole ≤ 0 ise 0.
func Ratio(part, whole decimal.Decimal) float64 { return ratio(num(part), num(whole)) }

// RoundUpToStep değeri adımın katına yukarı yuvarlar (PlanSupport.roundUp,
// NSDecimalRound .up): 3.240, adım 500 → 3.500. Adım ≤ 0 ise değer aynen döner.
func RoundUpToStep(value, step decimal.Decimal) decimal.Decimal {
	v, s := num(value), num(step)
	if s.Sign() <= 0 {
		return wire(v)
	}
	return wire(mul(roundWith(quo(v, s), 0, apd.RoundUp), s))
}
