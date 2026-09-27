package calc

import (
	"strings"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Pazar kuralları: kullanıcının ülkesine göre varsayılanlar
// (docs/decisions/markets-and-localization.md §2). Ülkeye özgü kural koda
// gömülmez: değerler ülke profillerinden (spec/countries/<ülke>.json) alınır ve
// TestMarketsMatchCountryProfiles her değeri profille karşılaştırır; profil
// değişirse test kırılır, tablo profille birlikte güncellenir.

// Ülke kodları (ISO 3166-1 alfa-2): ilk yayının pazarları.
const (
	CountryUS = "US"
	CountryCA = "CA"
	CountryTR = "TR"
)

// InterestBasis kart ve kredi faizinin kullanıcıya sorulduğu ve gösterildiği
// taban. Hesap motoru her pazarda aylık oranla çalışır (monthlyInterestPercent).
type InterestBasis string

const (
	// InterestMonthly aylık oran (Türkiye: aylık akdi faiz).
	InterestMonthly InterestBasis = "monthly"
	// InterestAnnual yıllık nominal oran (ABD ve Kanada APR'si): aylık = yıllık ÷ 12
	// (MonthlyFromAnnual). Profilde "apr" ya da "annual".
	InterestAnnual InterestBasis = "annual"
)

// Market bir ülkenin uygulamadaki kuralları.
type Market struct {
	// Country ISO 3166-1 alfa-2 ("US").
	Country string
	// InterestBasis kart ve kredi faizinin tabanı (profil cards.interestBasis).
	InterestBasis InterestBasis
}

// markets profili bağlanmış ülkeler (spec/countries/us.json, ca.json, tr.json).
var markets = map[string]Market{
	CountryUS: {Country: CountryUS, InterestBasis: InterestAnnual},
	CountryCA: {Country: CountryCA, InterestBasis: InterestAnnual},
	CountryTR: {Country: CountryTR, InterestBasis: InterestMonthly},
}

// MarketFor ülkenin kuralları; kod büyük/küçük harf duyarsızdır, boş kod
// Türkiye'dir (bugünkü kullanıcılar). Profili bağlanmamış ülkede faiz yıllık
// sorulur (spec/countries/README.md › "Profili olmayan ülke"); diğer kurallar
// bugünkü varsayılanlardır.
func MarketFor(country string) Market {
	c := strings.ToUpper(strings.TrimSpace(country))
	if c == "" {
		c = CountryTR
	}
	if m, ok := markets[c]; ok {
		return m
	}
	return Market{Country: c, InterestBasis: InterestAnnual}
}

// currencyCountries taban para biriminden ülke (ProfileCountry).
var currencyCountries = map[string]string{"USD": CountryUS, "CAD": CountryCA}

// ProfileCountry kuralların ülkesi: profilden türetilir.
//
// Bağımlılık: FinanceProfile.country (ISO 3166-1 alfa-2) i18n-apply dalında
// ekleniyor; o alan main'e gelince önce o okunur (doluysa ülke odur) ve
// aşağıdaki kural yalnızca ülkesi yazılmamış profillerde kalır:
//
//	if c := strings.TrimSpace(p.Country); c != "" {
//		return strings.ToUpper(c)
//	}
//
// Ülke yazılmamışsa taban para biriminden gelir (USD → US, CAD → CA); diğerleri
// ve boş taban TR'dir (ülkesi yazılmamış eski kullanıcılar Türkiye'dendir,
// taban para birimleri de TRY'dir).
func ProfileCountry(p store.FinanceProfile) string {
	if c, ok := currencyCountries[CurrencyOf(p.BaseCurrency)]; ok {
		return c
	}
	return CountryTR
}

// MarketOf profilin pazarı (MarketFor(ProfileCountry(p))).
func MarketOf(p store.FinanceProfile) Market { return MarketFor(ProfileCountry(p)) }

// MaxAnnualInterestPercent yıllık faiz girişinin üst sınırı: aylık üst sınırın
// (20) 12 katı.
const MaxAnnualInterestPercent = 240

// MonthlyFromAnnual yıllık nominal orandan aylık oran: yıllık ÷ 12, 4 ondalığa
// yarım yukarı (%27,24 → 2.27, %20,99 → 1.7492; örnek setlerin kuralı).
func MonthlyFromAnnual(annual decimal.Decimal) decimal.Decimal {
	return wire(roundTo(quo(num(annual), fromInt(12)), 4))
}

// AnnualInterest hesabın gösterilecek yıllık faizi: pazarın tabanı yıllıksa
// kullanıcının yıllık girdiği oran (aylık oranla tutarlıysa: MonthlyFromAnnual
// aylığı verir), değilse aylık × 12, 2 ondalığa yarım yukarı (2 ondalıklı her
// APR geri gelir: 1.7492 × 12 → 20.99). Aylık tabanda ya da oran yoksa nil.
func (m Market) AnnualInterest(monthly, annual *decimal.Decimal) *decimal.Decimal {
	if m.InterestBasis != InterestAnnual || monthly == nil {
		return nil
	}
	if annual != nil && Cmp(MonthlyFromAnnual(*annual), *monthly) == 0 {
		v := Canonical(*annual)
		return &v
	}
	v := wire(roundTo(mul(num(*monthly), fromInt(12)), 2))
	return &v
}
