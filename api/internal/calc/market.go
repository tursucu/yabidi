package calc

import (
	"strings"
	"time"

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
	// Minimum kullanıcı oran yazmadığında kartın asgari ödemesi (profil cards.minimumPayment).
	Minimum MinimumPaymentRule
	// WeekStart haftanın ilk günü (profil weekStart, CLDR): haftalık özet ve haftalık pencereler.
	WeekStart time.Weekday
}

// markets profili bağlanmış ülkeler (spec/countries/us.json, ca.json, tr.json).
var markets = map[string]Market{
	// ABD: en az 35 $ ya da bakiyenin %1'i + o ayın faizi, hangisi büyükse (Chase, Bank of America).
	CountryUS: {Country: CountryUS, InterestBasis: InterestAnnual, WeekStart: time.Sunday,
		Minimum: MinimumPaymentRule{Percent: "1", PlusInterest: true, Floor: "35", Currency: "USD"}},
	// Kanada: en az 10 $ ya da bakiyenin %3'ü (FCAC; Québec'in %5'i bölge bilgisi gelince).
	CountryCA: {Country: CountryCA, InterestBasis: InterestAnnual, WeekStart: time.Sunday,
		Minimum: MinimumPaymentRule{Percent: "3", Floor: "10", Currency: "CAD"}},
	// Türkiye: kart limiti 50.000 TL'ye kadar %20, üstü %40 (BDDK 10970).
	CountryTR: {Country: CountryTR, InterestBasis: InterestMonthly, WeekStart: time.Monday,
		Minimum: MinimumPaymentRule{Percent: DefaultMinimumPaymentPercent, Currency: "TRY",
			Tiers: []MinimumTier{{UpTo: "50000", Percent: "20"}, {Percent: "40"}}}},
}

// MarketFor ülkenin kuralları; kod büyük/küçük harf duyarsızdır, boş kod
// Türkiye'dir (bugünkü kullanıcılar). Profili bağlanmamış ülkede faiz yıllık
// sorulur (spec/countries/README.md › "Profili olmayan ülke"); asgari ödeme
// bugünkü varsayılandır (%20), hafta Pazartesi başlar.
func MarketFor(country string) Market {
	c := strings.ToUpper(strings.TrimSpace(country))
	if c == "" {
		c = CountryTR
	}
	if m, ok := markets[c]; ok {
		return m
	}
	return Market{Country: c, InterestBasis: InterestAnnual, WeekStart: time.Monday,
		Minimum: MinimumPaymentRule{Percent: DefaultMinimumPaymentPercent}}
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

// MinimumPaymentRule kart asgari ödemesinin ülke kuralı (profil
// cards.minimumPayment). Kullanıcı kartın oranını yazmadıysa kullanılır;
// yazdıysa asgari borç × oran / 100'dür (MinimumPayment). Tutarlar kartın
// para birimindedir; taban ve dilim sınırları Currency birimindedir ve kart
// başka birimdeyse uygulanmaz (yalnızca Percent).
type MinimumPaymentRule struct {
	// Percent borcun yüzdesi (dilim yoksa ya da uygulanamıyorsa).
	Percent decimal.Decimal
	// PlusInterest doluysa o ayın faizi eklenir (ABD: %1 + faiz).
	PlusInterest bool
	// Floor taban tutar (boş ya da 0: yok): asgari en az bu kadardır; borç
	// tabandan küçükse borcun tamamı.
	Floor decimal.Decimal
	// Tiers kart limitine göre yüzde (Türkiye); doluysa Percent'in yerine geçer.
	Tiers []MinimumTier
	// Currency tabanın ve dilim sınırlarının para birimi.
	Currency string
}

// MinimumTier limit dilimi: limit UpTo'ya kadar (dahil; boşsa sınırsız) Percent.
type MinimumTier struct {
	UpTo    decimal.Decimal
	Percent decimal.Decimal
}

// Amount kuralla asgari ödeme: borç ≤ 0 ise 0. Yüzde (limit dilimine göre) ×
// borç / 100 ve kuralda varsa o ayın faizi (borç × aylık oran / 100), her biri
// kuruşa yarım yukarı; taban varsa en az taban (borç tabandan küçükse borcun
// tamamı); borcu aşmaz. Boş kural bugünkü varsayılandır (%20).
func (r MinimumPaymentRule) Amount(balance decimal.Decimal, monthlyRate, limit *decimal.Decimal, currency string) decimal.Decimal {
	owed := maxNum(num(balance), zero())
	if owed.Sign() == 0 {
		return wire(zero())
	}
	same := r.Currency != "" && CurrencyOf(currency) == r.Currency
	percent := r.Percent
	if percent == "" {
		percent = DefaultMinimumPaymentPercent
	}
	if same && limit != nil {
		for _, t := range r.Tiers {
			if t.UpTo == "" || num(*limit).Cmp(num(t.UpTo)) <= 0 {
				percent = t.Percent
				break
			}
		}
	}
	hundred := fromInt(100)
	amount := roundTo(quo(mul(owed, num(percent)), hundred), 2)
	if r.PlusInterest {
		amount = add(amount, roundTo(quo(mul(owed, numPtr(monthlyRate)), hundred), 2))
	}
	if floor := num(r.Floor); same && floor.Sign() > 0 {
		amount = maxNum(amount, minNum(floor, owed))
	}
	return wire(minNum(amount, owed))
}

// CardMinimum kartın asgari ödemesinin girdileri: kullanıcının oranı, yoksa
// pazarın kuralı ve kuralın kullandığı kart alanları.
type CardMinimum struct {
	// Percent kullanıcının yazdığı oran; nil ise Rule.
	Percent     *decimal.Decimal
	Rule        MinimumPaymentRule
	MonthlyRate *decimal.Decimal
	Limit       *decimal.Decimal
	Currency    string
}

// CardMinimumOf hesabın asgari ödeme girdileri (pazarın kuralıyla).
func CardMinimumOf(a store.Account, m Market) CardMinimum {
	return CardMinimum{Percent: a.MinimumPaymentPercent, Rule: m.Minimum, MonthlyRate: a.MonthlyInterestPercent,
		Limit: a.CardLimit, Currency: a.Currency}
}

// Amount borç için asgari ödeme: oran yazılmışsa MinimumPayment(borç, oran),
// değilse pazarın kuralı (MinimumPaymentRule.Amount).
func (c CardMinimum) Amount(balance decimal.Decimal) decimal.Decimal {
	if c.Percent != nil {
		return MinimumPayment(balance, *c.Percent)
	}
	return c.Rule.Amount(balance, c.MonthlyRate, c.Limit, c.Currency)
}
