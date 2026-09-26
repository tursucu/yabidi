// Package decimal kablodaki ondalık metni (GraphQL Decimal) taşır.
//
// Kabloda: "8742.30", "-640.00", "4.25" (nokta; gruplama ve üs yok).
// Mongo'da: Decimal128 (tam ondalık; kayan nokta yok). Değer yazıldığı gibi
// geri döner ("8742.30" "8742.3" olmaz); yalnızca baştaki fazla sıfırlar atılır
// ("007.5" → "7.5").
package decimal

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Decimal doğrulanmış ondalık metindir. Sıfır değeri ("") geçersizdir; Parse ile üretilir.
//
// IsZero yöntemi bilerek yoktur: BSON omitempty onu çağırır ve "0" tutarı yazılmaz olurdu.
type Decimal string

// MaxLen metnin en çok uzunluğudur.
const MaxLen = 40

var pattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

var (
	// ErrFormat metin ondalık biçiminde değil.
	ErrFormat = errors.New("decimal: ondalık metin olmalı")
	// ErrPrecision değer Decimal128'e tam sığmıyor (en çok 34 anlamlı basamak).
	ErrPrecision = errors.New("decimal: en çok 34 anlamlı basamak olabilir")
)

// Parse metni doğrular. Decimal128'e tam sığmayan değer yuvarlanmaz, reddedilir.
func Parse(s string) (Decimal, error) {
	d, err := toDecimal128(s)
	if err != nil {
		return "", err
	}
	return Decimal(format(d)), nil
}

// MustParse sabitler ve testler içindir; geçersiz metinde panikler.
func MustParse(s string) Decimal {
	d, err := Parse(s)
	if err != nil {
		panic(fmt.Sprintf("decimal.MustParse(%q): %v", s, err))
	}
	return d
}

// Ptr işaretçi döndürür (isteğe bağlı alanlar için).
func (d Decimal) Ptr() *Decimal { return &d }

// String metni döndürür.
func (d Decimal) String() string { return string(d) }

// MarshalGQL GraphQL çıktısıdır: JSON metni.
func (d Decimal) MarshalGQL(w io.Writer) {
	_, _ = io.WriteString(w, strconv.Quote(string(d)))
}

// UnmarshalGQL GraphQL girdisidir: yalnızca metin kabul edilir (sayı değil).
func (d *Decimal) UnmarshalGQL(v any) error {
	s, ok := v.(string)
	if !ok {
		return ErrFormat
	}
	p, err := Parse(s)
	if err != nil {
		return err
	}
	*d = p
	return nil
}

// MarshalBSONValue Decimal128 yazar.
func (d Decimal) MarshalBSONValue() (byte, []byte, error) {
	d128, err := toDecimal128(string(d))
	if err != nil {
		return 0, nil, fmt.Errorf("decimal %q: %w", string(d), err)
	}
	t, data, err := bson.MarshalValue(d128)
	return byte(t), data, err
}

// UnmarshalBSONValue yalnızca Decimal128 okur; double gibi başka tür hatadır.
func (d *Decimal) UnmarshalBSONValue(t byte, data []byte) error {
	if bson.Type(t) != bson.TypeDecimal128 {
		return fmt.Errorf("decimal: Decimal128 bekleniyordu, %v geldi", bson.Type(t))
	}
	var d128 bson.Decimal128
	if err := bson.UnmarshalValue(bson.TypeDecimal128, data, &d128); err != nil {
		return err
	}
	if d128.IsNaN() || d128.IsInf() != 0 {
		return fmt.Errorf("decimal: sayı değil: %s", d128)
	}
	*d = Decimal(format(d128))
	return nil
}

func toDecimal128(s string) (bson.Decimal128, error) {
	if len(s) > MaxLen || !pattern.MatchString(s) {
		return bson.Decimal128{}, ErrFormat
	}
	// ParseDecimal128 yuvarlamaz: 34 anlamlı basamağa sığmayan değerde hata verir.
	d, err := bson.ParseDecimal128(s)
	if err != nil {
		return bson.Decimal128{}, ErrPrecision
	}
	return d, nil
}

// format Decimal128'i düz yazar. Decimal128.String küçük ve büyük değerlerde
// üslü yazım kullanır ("1E-7"); kablo biçimi üs kabul etmez.
func format(d bson.Decimal128) string {
	coef, exp, err := d.BigInt()
	if err != nil {
		return d.String()
	}
	high, _ := d.GetBytes()
	var b strings.Builder
	if high>>63 == 1 { // işaret biti; big.Int "-0"ı taşımaz
		b.WriteByte('-')
	}
	digits := new(big.Int).Abs(coef).String()
	switch {
	case exp >= 0:
		b.WriteString(digits)
		if coef.Sign() != 0 {
			b.WriteString(strings.Repeat("0", exp))
		}
	default:
		frac := -exp
		if len(digits) <= frac {
			digits = strings.Repeat("0", frac-len(digits)+1) + digits
		}
		b.WriteString(digits[:len(digits)-frac])
		b.WriteByte('.')
		b.WriteString(digits[len(digits)-frac:])
	}
	return b.String()
}
