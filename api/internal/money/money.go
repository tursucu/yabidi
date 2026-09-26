// Package money tutarları kayan nokta kullanmadan taşır (sohbet anlık
// görüntüsü, araç girdileri, metin biçimi).
//
// Amount en küçük birim (kuruş) cinsinden int64 ve ISO 4217 para birimi
// koduyla tutulur. Kabloda (JSON, GraphQL) ondalık metin olarak gider:
// "1748.46". Hiçbir yerde float kullanılmaz. Kalıcı finans kayıtlarının
// tutarları internal/decimal ile Mongo'da Decimal128 olarak durur.
package money

import (
	"errors"
	"fmt"
	"strings"
)

// Amount en küçük birim cinsinden tutar ve para birimidir.
type Amount struct {
	Minor    int64  `bson:"minor" json:"-"`
	Currency string `bson:"currency" json:"-"`
}

// Sınır: 10^15 en küçük birim (TRY için 10 trilyon lira). Taşmayı önler.
const maxMinor = int64(1_000_000_000_000_000)

var (
	ErrFormat    = errors.New("money: geçersiz tutar biçimi")
	ErrPrecision = errors.New("money: para biriminin izin verdiğinden fazla ondalık")
	ErrRange     = errors.New("money: tutar sınır dışında")
	ErrCurrency  = errors.New("money: geçersiz para birimi")
)

// Exponent para biriminin ondalık basamak sayısıdır (ISO 4217).
func Exponent(currency string) int {
	switch currency {
	case "JPY", "KRW", "CLP", "ISK", "VND", "XAF", "XOF", "UGX", "PYG":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	default:
		return 2
	}
}

// ValidCurrency üç büyük harfli ISO 4217 kodunu kabul eder.
func ValidCurrency(code string) bool {
	if len(code) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if code[i] < 'A' || code[i] > 'Z' {
			return false
		}
	}
	return true
}

// Parse kablodaki ondalık metni çözer: "1748.46", "-640", "85.5".
// Binlik ayırıcı, üslü gösterim ve boşluk kabul edilmez.
func Parse(s, currency string) (Amount, error) {
	if !ValidCurrency(currency) {
		return Amount{}, ErrCurrency
	}
	neg, intPart, frac, err := split(s)
	if err != nil {
		return Amount{}, err
	}
	return build(neg, intPart, frac, currency)
}

// ParseLoose model ya da kullanıcı metnindeki gevşek biçimleri de çözer:
// "1.748,46", "1,748.46", "1748,46", "+42500". Ondalık basamak yazılıp
// yazılmadığını da döndürür (gösterimde kuruşun görünüp görünmeyeceği için).
func ParseLoose(s, currency string) (Amount, bool, error) {
	if !ValidCurrency(currency) {
		return Amount{}, false, ErrCurrency
	}
	s = strings.TrimSpace(s)
	neg := false
	switch {
	case strings.HasPrefix(s, "-"), strings.HasPrefix(s, "−"):
		neg = true
		s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "−")
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	}
	normalized, err := normalizeSeparators(s)
	if err != nil {
		return Amount{}, false, err
	}
	_, intPart, frac, err := split(normalized)
	if err != nil {
		return Amount{}, false, err
	}
	a, err := build(neg, intPart, frac, currency)
	return a, frac != "", err
}

// normalizeSeparators "1.748,46" → "1748.46". Tek ayırıcı ve ardından tam
// üç basamak varsa binlik sayılır ("1.000" → "1000").
func normalizeSeparators(s string) (string, error) {
	dots := strings.Count(s, ".")
	commas := strings.Count(s, ",")
	switch {
	case dots > 0 && commas > 0:
		lastDot := strings.LastIndex(s, ".")
		lastComma := strings.LastIndex(s, ",")
		if lastComma > lastDot {
			return strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", "."), nil
		}
		return strings.ReplaceAll(s, ",", ""), nil
	case dots > 0 || commas > 0:
		sep := "."
		if commas > 0 {
			sep = ","
		}
		groups := strings.Split(s, sep)
		grouped := len(groups) > 2 || len(groups[len(groups)-1]) == 3
		if grouped {
			for _, g := range groups[1:] {
				if len(g) != 3 {
					return "", ErrFormat
				}
			}
			return strings.Join(groups, ""), nil
		}
		return strings.ReplaceAll(s, sep, "."), nil
	default:
		return s, nil
	}
}

func split(s string) (neg bool, intPart, frac string, err error) {
	if s == "" {
		return false, "", "", ErrFormat
	}
	if s[0] == '-' {
		neg = true
		s = s[1:]
	}
	intPart, frac, hasDot := strings.Cut(s, ".")
	if intPart == "" || (hasDot && frac == "") {
		return false, "", "", ErrFormat
	}
	for _, part := range []string{intPart, frac} {
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false, "", "", ErrFormat
			}
		}
	}
	if len(intPart) > 1 && intPart[0] == '0' {
		intPart = strings.TrimLeft(intPart, "0")
		if intPart == "" {
			intPart = "0"
		}
	}
	return neg, intPart, frac, nil
}

func build(neg bool, intPart, frac, currency string) (Amount, error) {
	exp := Exponent(currency)
	// Fazla ondalık yalnızca sıfırsa kabul edilir ("1.500" TRY'de değil ama "1.50" evet).
	if len(frac) > exp {
		extra := frac[exp:]
		if strings.Trim(extra, "0") != "" {
			return Amount{}, ErrPrecision
		}
		frac = frac[:exp]
	}
	for len(frac) < exp {
		frac += "0"
	}
	if len(intPart) > 16 {
		return Amount{}, ErrRange
	}
	var v int64
	for _, c := range intPart + frac {
		v = v*10 + int64(c-'0')
		if v > maxMinor {
			return Amount{}, ErrRange
		}
	}
	if neg {
		v = -v
	}
	return Amount{Minor: v, Currency: currency}, nil
}

// String kablo biçimidir: "1748.46", "-640.00", JPY için "1500".
func (a Amount) String() string {
	exp := Exponent(a.Currency)
	v := a.Minor
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	if exp == 0 {
		return fmt.Sprintf("%s%d", sign, v)
	}
	pow := int64(1)
	for i := 0; i < exp; i++ {
		pow *= 10
	}
	return fmt.Sprintf("%s%d.%0*d", sign, v/pow, exp, v%pow)
}

// IsNegative tutar sıfırdan küçükse true.
func (a Amount) IsNegative() bool { return a.Minor < 0 }

// IsZero tutar sıfırsa true.
func (a Amount) IsZero() bool { return a.Minor == 0 }

// Format tutarı okunur metne çevirir. tr: "1.748,46 ₺", en: "₺1,748.46".
// decimals false ise kuruş gösterilmez ("42.500 ₺"). signed true ise artıya
// "+", eksiye gerçek eksi (U+2212) konur; false ise eksi yine gösterilir.
func Format(a Amount, locale string, decimals, signed bool) string {
	exp := Exponent(a.Currency)
	v := a.Minor
	negative := v < 0
	if negative {
		v = -v
	}
	pow := int64(1)
	for i := 0; i < exp; i++ {
		pow *= 10
	}
	whole := v / pow
	frac := v % pow
	en := strings.HasPrefix(strings.ToLower(locale), "en")
	thousands, decimal := ".", ","
	if en {
		thousands, decimal = ",", "."
	}
	body := group(whole, thousands)
	if decimals && exp > 0 {
		body += decimal + fmt.Sprintf("%0*d", exp, frac)
	} else if !decimals && exp > 0 && frac*2 >= pow {
		// Kuruş gizlenince en yakına yuvarla (yarım yukarı).
		body = group(whole+1, thousands)
	}
	symbol := Symbol(a.Currency)
	var out string
	if en {
		out = symbol + body
	} else {
		out = body + " " + symbol
	}
	switch {
	case negative:
		out = "−" + out
	case signed && a.Minor > 0:
		out = "+" + out
	}
	return out
}

// Symbol iOS'taki Fmt.symbol ile aynıdır.
func Symbol(currency string) string {
	switch currency {
	case "TRY":
		return "₺"
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	default:
		return currency
	}
}

func group(v int64, sep string) string {
	s := fmt.Sprintf("%d", v)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	head := len(s) % 3
	if head > 0 {
		b.WriteString(s[:head])
	}
	for i := head; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteString(sep)
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
