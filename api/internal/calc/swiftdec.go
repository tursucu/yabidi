package calc

import (
	"math"
	"math/big"

	"github.com/cockroachdb/apd/v3"
)

// Swift Decimal'ın bölme ve Double'a çevirme davranışı. Oranlar (ilerleme,
// birikim oranı) telefona float64 gider ve telefon onları biçimler; yuvarlama
// sınırındaki değerlerde görüntü aynı kalsın diye son bitine kadar Swift'le
// aynı hesaplanır.

var (
	two128 = new(big.Int).Lsh(big.NewInt(1), 128)
	ten    = big.NewInt(10)
	e38    = new(big.Int).Exp(ten, big.NewInt(38), nil)
)

// compactParts sayının mutlak katsayısı ve üssü, sondaki sıfırlar atılmış
// (NSDecimalCompact): 12500.00 → (125, 2).
func compactParts(d *apd.Decimal) (*big.Int, int32) {
	m := new(big.Int).Set(d.Coeff.MathBigInt())
	m.Abs(m)
	e := d.Exponent
	if m.Sign() == 0 {
		return m, 0
	}
	q, r := new(big.Int), new(big.Int)
	for {
		q.QuoRem(m, ten, r)
		if r.Sign() != 0 {
			break
		}
		m.Set(q)
		e++
	}
	return m, e
}

func fromParts(m *big.Int, e int32, negative bool) *apd.Decimal {
	d := apd.NewWithBigInt(new(apd.BigInt).SetMathBigInt(m), e)
	d.Negative = negative && m.Sign() != 0
	return d
}

// swiftQuo Swift Decimal bölmesi (a / b): katsayılar sıkıştırılır (12500.00 →
// 125e2), bölünen 10^38 ile çarpılıp tam sayı bölmesi yapılır; bölüm 128
// bitlik mantise sığmıyorsa sığana kadar 10'a bölünür. Hep kesilir, hiç
// yuvarlanmaz; sondaki sıfırlar atılır. Böylece 2/3 = 0.666…66 (38 basamak),
// 10639.6/42500 = 0.2503…235 (39 basamak), 1/4 = 0.25. testdata'daki 400
// rastgele bölmede Swift'le basamak basamak aynıdır. (Üsleri 19 ve daha çok
// farklı sayılarda Swift önce NSDecimalNormalize yapar; tutarlarda bu fark
// oluşmadığı için taşınmadı.)
func swiftQuo(a, b *apd.Decimal) *apd.Decimal {
	if b.IsZero() || a.IsZero() {
		return zero()
	}
	am, ae := compactParts(a)
	bm, be := compactParts(b)
	q := new(big.Int).Mul(am, e38)
	q.Quo(q, bm)
	e := ae - be - 38
	for q.Cmp(two128) >= 0 {
		q.Quo(q, ten)
		e++
	}
	r, next := new(big.Int), new(big.Int)
	for q.Sign() != 0 {
		next.QuoRem(q, ten, r)
		if r.Sign() != 0 {
			break
		}
		q.Set(next)
		e++
	}
	return fromParts(q, e, a.Negative != b.Negative)
}

// swiftDouble NSDecimalNumber.doubleValue: mantis 16 bitlik sözcüklerden
// büyükten küçüğe Double'da toplanır, sonra üs kadar 10'a bölünür (ya da
// 10'la çarpılır); her adımda Double yuvarlaması olur. Sonuç en yakın
// float64'ten birkaç ulp sapabilir (0.7536 → 0.7535999999999999); Swift de
// aynısını verir.
func swiftDouble(d *apd.Decimal) float64 {
	m, e := compactParts(d)
	if m.Sign() == 0 {
		return 0
	}
	words := m.Bits()
	// big.Word 64 ya da 32 bit; 16 bitlik sözcüklere büyükten küçüğe böl.
	var parts []uint16
	for _, w := range words {
		x := uint64(w)
		for i := 0; i < wordBits/16; i++ {
			parts = append(parts, uint16(x&0xffff))
			x >>= 16
		}
	}
	for len(parts) > 0 && parts[len(parts)-1] == 0 {
		parts = parts[:len(parts)-1]
	}
	v := 0.0
	for i := len(parts) - 1; i >= 0; i-- {
		v = v*65536 + float64(parts[i])
	}
	for ; e < 0; e++ {
		v /= 10
	}
	for ; e > 0; e-- {
		v *= 10
	}
	if d.Negative {
		v = -v
	}
	return v
}

const wordBits = 32 << (^uint(0) >> 63)

// decimalFromDouble Swift Decimal(_: Double): değer 2^64'e yaklaşana kadar
// 10'la çarpılır, tam kısmı mantis olur (en çok 20 anlamlı basamak). calc/tr
// DecimalFromDouble ile aynıdır.
func decimalFromDouble(value float64) *apd.Decimal {
	if value == 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return zero()
	}
	negative := value < 0
	val := math.Abs(value)
	limit := float64(math.MaxUint64)
	exponent := 0
	for val < limit {
		if exponent <= -128 {
			return zero()
		}
		val *= 10
		exponent--
	}
	for limit <= val {
		if exponent >= 127 {
			return zero()
		}
		val /= 10
		exponent++
	}
	if maxMantissa := math.Nextafter(limit, 0); val > maxMantissa {
		val = maxMantissa
	}
	d := apd.New(0, int32(exponent))
	d.Coeff.SetUint64(uint64(val))
	d.Negative = negative
	var reduced apd.Decimal
	reduced.Reduce(d)
	return &reduced
}
