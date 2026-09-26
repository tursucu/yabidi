package tr

import (
	"math"
	"strconv"

	"github.com/cockroachdb/apd/v3"
)

// AxisMoney grafik ekseni etiketi (ChartAxis.money): "0", "500 ₺", "15 bin ₺",
// "7,5 bin ₺", "1,2 mn ₺", "−15 bin ₺". Bin ve milyon en çok 1 ondalıkla
// yazılır (yarım yukarı; ",0" yazılmaz). Yuvarlama bir üst birime taşarsa o
// birim kullanılır (999.960 → "1 mn ₺"). Sayı, birim ve simge arasında U+00A0.
func AxisMoney(value float64, currency string) string {
	if math.IsNaN(value) || math.IsInf(value, 0) || value == 0 {
		return "0"
	}
	symbol := NBSP + Symbol(currency)
	sign := ""
	if value < 0 {
		sign = Minus
	}
	amount := swiftDoubleDecimal(math.Abs(value))
	thousands := roundHalfUp(quo(amount, 1_000), 1)
	millions := roundHalfUp(quo(amount, 1_000_000), 1)
	short := func(x *apd.Decimal) string {
		if roundHalfUp(x, 0).Cmp(x) == 0 {
			return formatNumber(x, 0)
		}
		return formatNumber(x, 1)
	}
	thousand, million := apd.New(1_000, 0), apd.New(1_000_000, 0)
	if amount.Cmp(million) >= 0 || thousands.Cmp(thousand) >= 0 {
		return sign + short(millions) + NBSP + "mn" + symbol
	}
	if amount.Cmp(thousand) >= 0 || roundHalfUp(amount, 0).Cmp(thousand) >= 0 {
		return sign + short(thousands) + NBSP + "bin" + symbol
	}
	return sign + formatNumber(roundHalfUp(amount, 0), 0) + symbol
}

// swiftDoubleDecimal Swift'te Decimal(string: String(value)) karşılığıdır:
// Double'ın en kısa ondalık yazımı ("1150.0"); Swift üslü yazdığı değerlerde
// (≥ 1e16 ya da < 1e-4) Decimal(Double) kullanılır.
func swiftDoubleDecimal(v float64) *apd.Decimal {
	if v >= 1e16 || v < 1e-4 {
		return DecimalFromDouble(v)
	}
	d, _, err := apd.NewFromString(strconv.FormatFloat(v, 'f', -1, 64))
	if err != nil {
		return DecimalFromDouble(v)
	}
	return d
}

func quo(a *apd.Decimal, by int64) *apd.Decimal {
	var r apd.Decimal
	if _, err := halfEven.Quo(&r, a, apd.New(by, 0)); err != nil {
		return new(apd.Decimal)
	}
	return &r
}
