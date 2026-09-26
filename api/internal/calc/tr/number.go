// Package tr sunucunun ürettiği Türkçe metinlerin biçimleridir: tutar, sayı,
// yüzde, tarih, grafik ekseni etiketi ve Türkçe ekler. iOS Fmt, ChartAxis ve
// TurkishSuffix ile birebir aynıdır; spec/format.json, spec/chart-axis.json ve
// spec/turkish-suffix.json ile sınanır.
//
// Sayı biçimi ICU tr_TR'dir: binlik ".", ondalık ","; fazla ondalık yarım
// çifte yuvarlanır (0,125 → "0,12", 2,5 → "2"; ICU varsayılanı). Tutar ile
// simge arasında bölünmez boşluk (U+00A0), tutar eksisi gerçek eksidir (U+2212).
package tr

import (
	"math"
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Görünmeyen ve özel karakterler.
const (
	// Minus tutarlardaki eksi (U+2212).
	Minus = "−"
	// NBSP sayı, birim ve simge arasındaki bölünmez boşluk (U+00A0).
	NBSP = " "
	// Hidden gizli moddaki tutar.
	Hidden = "••••"
)

// Sign tutarın işaret gösterimi (iOS SignDisplay).
type Sign int

// İşaret gösterimleri.
const (
	// SignAuto yalnızca eksi değerde "−".
	SignAuto Sign = iota
	// SignAlways artıda "+", ekside "−".
	SignAlways
	// SignNever işaretsiz (mutlak değer).
	SignNever
)

// Symbol para biriminin simgesi (Fmt.symbol): TRY ₺, USD $, EUR €, GBP £;
// diğerleri kodun kendisi. Boş kod TRY sayılır.
func Symbol(currency string) string {
	switch currency {
	case "TRY", "":
		return "₺"
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	}
	return currency
}

var halfEven = apd.Context{
	Precision:   120,
	MaxExponent: apd.MaxExponent,
	MinExponent: apd.MinExponent,
	Traps:       apd.DefaultTraps,
	Rounding:    apd.RoundHalfEven,
}

var halfUp = func() apd.Context {
	c := halfEven
	c.Rounding = apd.RoundHalfUp
	return c
}()

func parse(s decimal.Decimal) *apd.Decimal {
	d, _, err := apd.NewFromString(string(s))
	if err != nil || d.Form != apd.Finite {
		return new(apd.Decimal)
	}
	return d
}

// Number sayıyı Türkçe yazar (Fmt.number): "1.250,50", fraction 0 ile "42.500".
// Eksi değer ICU gibi ASCII "-" alır ("-5"); yuvarlanınca sıfır olan eksi
// değer "-0,00" yazılır.
func Number(v decimal.Decimal, fraction int) string { return formatNumber(parse(v), fraction) }

// NumberInt tam sayıyı Türkçe gruplar: 1000 → "1.000".
func NumberInt(n int64) string { return formatNumber(apd.New(n, 0), 0) }

func formatNumber(d *apd.Decimal, fraction int) string {
	if fraction < 0 {
		fraction = 0
	}
	negative := d.Sign() < 0
	abs := new(apd.Decimal).Abs(d)
	var r apd.Decimal
	if _, err := halfEven.Quantize(&r, abs, int32(-fraction)); err != nil {
		return "0"
	}
	s := r.Text('f')
	intPart, frac, _ := strings.Cut(s, ".")
	out := group(intPart)
	if fraction > 0 {
		out += "," + frac
	}
	if negative {
		out = "-" + out
	}
	return out
}

func group(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	head := len(digits) % 3
	if head > 0 {
		b.WriteString(digits[:head])
	}
	for i := head; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// Money tutarı Türkçe yazar (Fmt.money): "1.250,50 ₺", decimals false ile
// "42.500 ₺", SignAlways ile "+42.500,00 ₺", eksi "−1.732,40 ₺". Tutar ile
// simge arasında U+00A0 vardır.
func Money(v decimal.Decimal, currency string, sign Sign, decimals bool) string {
	d := parse(v)
	fraction := 0
	if decimals {
		fraction = 2
	}
	body := formatNumber(new(apd.Decimal).Abs(d), fraction) + NBSP + Symbol(currency)
	switch sign {
	case SignNever:
		return body
	case SignAlways:
		if d.Sign() > 0 {
			return "+" + body
		}
	}
	if d.Sign() < 0 {
		return Minus + body
	}
	return body
}

// Percent yüzdeyi Türkçe yazar (Fmt.percent): "%82", fraction 1 ile "%2,4".
// Değer Swift'teki gibi önce Decimal(Double) ile ondalığa çevrilir, sonra
// yarım çifte yuvarlanır (82,5 → "%82").
func Percent(value float64, fraction int) string {
	return "%" + formatNumber(DecimalFromDouble(value), fraction)
}

// DecimalFromDouble Swift Decimal(_: Double) dönüşümüdür: değer UInt64 sınırına
// yaklaşana kadar 10 ile çarpılır, tam kısmı mantis olur (en çok 20 anlamlı
// basamak; 0,1 → 0,1, 2,4 → 2,4, 1555,25133070191882… → 1555,2513307019188224).
// NaN ve sonsuz 0 sayılır.
func DecimalFromDouble(value float64) *apd.Decimal {
	if value == 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return new(apd.Decimal)
	}
	negative := value < 0
	val := math.Abs(value)
	limit := float64(math.MaxUint64) // Double(UInt64.max) = 2^64
	exponent := 0
	for val < limit {
		if exponent <= -128 {
			return new(apd.Decimal)
		}
		val *= 10
		exponent--
	}
	for limit <= val {
		if exponent >= 127 {
			return new(apd.Decimal)
		}
		val /= 10
		exponent++
	}
	maxMantissa := math.Nextafter(limit, 0)
	if val > maxMantissa {
		val = maxMantissa
	}
	d := apd.New(0, int32(exponent))
	d.Coeff.SetUint64(uint64(val))
	d.Negative = negative
	var reduced apd.Decimal
	reduced.Reduce(d)
	return &reduced
}

// roundHalfUp NSDecimalRound(.plain): yarım sıfırdan uzağa.
func roundHalfUp(d *apd.Decimal, scale int32) *apd.Decimal {
	var r apd.Decimal
	if _, err := halfUp.Quantize(&r, d, -scale); err != nil {
		return new(apd.Decimal)
	}
	return &r
}
