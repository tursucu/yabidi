package i18n

import (
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/calc/tr"
	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Tutar, yüzde ve tarih biçimleri: uygulamanın biçimleriyle aynı (iOS Fmt:
// Türkçe dışında Foundation/CLDR; ortak fikstür spec/format.json). Türkçe
// calc/tr'dir: bugünkü metinlerle bayt bayt aynı ("1.748,46 ₺", simgeden önce
// U+00A0; "%82"; "12 Eki").
//
//	en      $1,748.46   CA$ (CAD)   €   £   ₺   82%     Oct 12
//	en-CA   $1,748.46   US$ (USD)   €   £   ₺   82%     Oct 12
//	fr      1 748,46 €  $US  $CA    £GB     ₺   82 %    12 oct.
//	fr-CA   1 748,46 $  $ US (USD)  €   £   ₺   82 %    12 oct.
//
// fr'de binlik ayırıcı U+202F, fr-CA'da U+00A0; simgeden ve yüzdeden önce
// U+00A0. TRY'nin yerel ayarda simgesi olmadığı için uygulama gibi dar simge
// (₺) yazılır; tabloda olmayan para birimi ISO koduyla (en: "CHF 1,748.46",
// fr: "1 748,46 CHF"). Eksi her dilde gerçek eksidir (U+2212), simgenin de
// önünde ("−$1,732.40"). Fazla ondalık yarım çifte yuvarlanır (ICU
// varsayılanı, calc/tr ile aynı).

// Özel boşluklar.
const (
	nbsp       = "\u00a0" // bölünmez boşluk
	narrowNBSP = "\u202f" // dar bölünmez boşluk (fr binlik)
)

// currencySymbols dil ve bölgeye göre simgeler (CLDR).
var (
	enSymbols   = map[string]string{"USD": "$", "CAD": "CA$", "EUR": "€", "GBP": "£", "TRY": "₺"}
	enCASymbols = map[string]string{"USD": "US$", "CAD": "$", "EUR": "€", "GBP": "£", "TRY": "₺"}
	frSymbols   = map[string]string{"USD": "$US", "CAD": "$CA", "EUR": "€", "GBP": "£GB", "TRY": "₺"}
	frCASymbols = map[string]string{"USD": "$" + nbsp + "US", "CAD": "$", "EUR": "€", "GBP": "£", "TRY": "₺"}
)

var (
	enMonths   = [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	frMonths   = [...]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."}
	frCAMonths = [...]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juill.", "août", "sept.", "oct.", "nov.", "déc."}
)

// numberStyle sayı ayırıcıları.
type numberStyle struct{ group, decimal string }

func (l Locale) numberStyle() numberStyle {
	switch l.lang() {
	case FR:
		return numberStyle{narrowNBSP, ","}
	case FRCA:
		return numberStyle{nbsp, ","}
	}
	return numberStyle{",", "."}
}

func (l Locale) symbol(currency string) string {
	var table map[string]string
	switch {
	case l.lang() == FRCA:
		table = frCASymbols
	case l.lang() == FR:
		table = frSymbols
	case l.Region == "CA":
		table = enCASymbols
	default:
		table = enSymbols
	}
	if s, ok := table[currency]; ok {
		return s
	}
	return currency
}

// Money tutarı yazar: cents false ise kuruşsuz (yuvarlanır). Para birimi ISO
// 4217 kodudur (küçük harf büyütülür); boş kod Türkçede ₺'dir (tr.Money),
// diğer dillerde çağıran doldurur (calc.CurrencyOf).
func (l Locale) Money(d decimal.Decimal, currency string, cents bool) string {
	currency = strings.ToUpper(currency)
	if l.lang() == TR {
		return tr.Money(d, currency, tr.SignAuto, cents)
	}
	fraction := 0
	if cents {
		fraction = 2
	}
	v := parse(d)
	number := formatNumber(v, fraction, l.numberStyle())
	sign := ""
	if v.Sign() < 0 {
		sign = tr.Minus
	}
	symbol := l.symbol(currency)
	if l.lang() == FR || l.lang() == FRCA {
		return sign + number + nbsp + symbol
	}
	if symbol == currency && currency != "" { // ISO kodu: "TRY 1,748.46"
		return sign + symbol + nbsp + number
	}
	return sign + symbol + number
}

// Percent tam sayı yüzdeyi yazar: tr "%82", en "82%", fr "82 %".
func (l Locale) Percent(p int) string {
	switch l.lang() {
	case TR:
		return "%" + tr.NumberInt(int64(p))
	case FR, FRCA:
		return formatNumber(apd.New(int64(p), 0), 0, l.numberStyle()) + nbsp + "%"
	}
	return formatNumber(apd.New(int64(p), 0), 0, l.numberStyle()) + "%"
}

// DayMonth gün ve kısa ay (loc saat diliminde): tr "12 Eki" (tr.DayMonth), en "Oct 12", fr "12 oct.".
func (l Locale) DayMonth(t time.Time, loc *time.Location) string {
	if l.lang() == TR {
		return tr.DayMonth(t, loc)
	}
	if loc != nil {
		t = t.In(loc)
	}
	day := strconv.Itoa(t.Day())
	switch l.lang() {
	case FR:
		return day + " " + frMonths[t.Month()-1]
	case FRCA:
		return day + " " + frCAMonths[t.Month()-1]
	}
	return enMonths[t.Month()-1] + " " + day
}

// ---- Sayı ----

var halfEven = apd.Context{
	Precision:   120,
	MaxExponent: apd.MaxExponent,
	MinExponent: apd.MinExponent,
	Traps:       apd.DefaultTraps,
	Rounding:    apd.RoundHalfEven,
}

func parse(s decimal.Decimal) *apd.Decimal {
	d, _, err := apd.NewFromString(string(s))
	if err != nil || d.Form != apd.Finite {
		return new(apd.Decimal)
	}
	return d
}

// formatNumber mutlak değeri fraction ondalığa yarım çifte yuvarlar ve
// ayırıcılarla yazar (işaretsiz; işaret çağıranındır).
func formatNumber(d *apd.Decimal, fraction int, style numberStyle) string {
	abs := new(apd.Decimal).Abs(d)
	var r apd.Decimal
	if _, err := halfEven.Quantize(&r, abs, int32(-fraction)); err != nil {
		return "0"
	}
	intPart, frac, _ := strings.Cut(r.Text('f'), ".")
	out := group(intPart, style.group)
	if fraction > 0 {
		out += style.decimal + frac
	}
	return out
}

func group(digits, sep string) string {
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
			b.WriteString(sep)
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}
