package calc

import (
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// countryProfile spec/countries/<ülke>.json'un pazar kurallarına giren alanları.
type countryProfile struct {
	Country   string `json:"country"`
	Currency  string `json:"currency"`
	WeekStart string `json:"weekStart"`
	Cards     struct {
		InterestBasis  string `json:"interestBasis"`
		MinimumPayment struct {
			DefaultPercent      string `json:"defaultPercent"`
			PlusInterestAndFees bool   `json:"plusInterestAndFees"`
			Floor               string `json:"floor"`
			FloorCurrency       string `json:"floorCurrency"`
			TierBasis           string `json:"tierBasis"`
			Tiers               []struct {
				UpTo    string `json:"upTo"`
				Percent string `json:"percent"`
			} `json:"tiers"`
		} `json:"minimumPayment"`
	} `json:"cards"`
}

// TestMarketsMatchCountryProfiles pazar tablosu (markets) ülke profilleriyle
// aynı: kural koda gömülmez, profil değişirse bu test kırılır.
func TestMarketsMatchCountryProfiles(t *testing.T) {
	for _, code := range []string{"us", "ca", "tr"} {
		var p countryProfile
		readJSON(t, specPath("countries/"+code+".json"), &p)
		m, ok := markets[p.Country]
		if !ok {
			t.Fatalf("%s: pazar tablosunda yok", p.Country)
		}
		basis := InterestAnnual
		if p.Cards.InterestBasis == "monthly" {
			basis = InterestMonthly
		}
		if m.Country != p.Country || m.InterestBasis != basis {
			t.Errorf("%s: faiz tabanı %s, profil %s", p.Country, m.InterestBasis, p.Cards.InterestBasis)
		}
		if strings.ToLower(m.WeekStart.String()) != p.WeekStart {
			t.Errorf("%s: hafta %s, profil %s", p.Country, m.WeekStart, p.WeekStart)
		}
		// Asgari ödeme: yüzde, faiz eklenmesi, taban ve para birimi, limit dilimleri.
		mp, r := p.Cards.MinimumPayment, m.Minimum
		currency := mp.FloorCurrency
		if currency == "" {
			currency = p.Currency
		}
		if Cmp(r.Percent, decimal.Decimal(mp.DefaultPercent)) != 0 || r.PlusInterest != mp.PlusInterestAndFees ||
			Cmp(r.Floor, decimal.Decimal(mp.Floor)) != 0 || r.Currency != currency {
			t.Errorf("%s: asgari kural %+v, profil %+v", p.Country, r, mp)
		}
		if len(mp.Tiers) > 0 && mp.TierBasis != "cardLimit" {
			t.Errorf("%s: dilim tabanı %s (motor kart limitine göre)", p.Country, mp.TierBasis)
		}
		if len(r.Tiers) != len(mp.Tiers) {
			t.Fatalf("%s: dilimler %v, profil %v", p.Country, r.Tiers, mp.Tiers)
		}
		for i, tier := range mp.Tiers {
			if Cmp(r.Tiers[i].Percent, decimal.Decimal(tier.Percent)) != 0 || (tier.UpTo == "") != (r.Tiers[i].UpTo == "") ||
				(tier.UpTo != "" && Cmp(r.Tiers[i].UpTo, decimal.Decimal(tier.UpTo)) != 0) {
				t.Errorf("%s: dilim %d %+v, profil %+v", p.Country, i, r.Tiers[i], tier)
			}
		}
	}
}

func TestMinimumPaymentRules(t *testing.T) {
	d := func(s string) *decimal.Decimal { v := decimal.Decimal(s); return &v }
	us, ca, tr := MarketFor(CountryUS).Minimum, MarketFor(CountryCA).Minimum, MarketFor(CountryTR).Minimum
	cases := []struct {
		name     string
		rule     MinimumPaymentRule
		balance  string
		rate     *decimal.Decimal
		limit    *decimal.Decimal
		currency string
		want     string
	}{
		{"ABD: %1 + faiz (28,60 + 64,92)", us, "2860.00", d("2.27"), d("6000"), "USD", "93.52"},
		{"ABD: %1 + faiz ayrı yuvarlanır (14,08 + 29,85)", us, "1408.06", d("2.12"), nil, "USD", "43.93"},
		{"ABD: 35 $ taban", us, "1000.00", d("1.8458"), d("5000"), "USD", "35.00"},
		{"ABD: borç tabandan küçükse tamamı", us, "20.00", d("1.8458"), d("5000"), "USD", "20.00"},
		{"ABD: faizsiz kart %1, taban 35", us, "5000.00", nil, d("9000"), "USD", "50.00"},
		{"ABD: başka para biriminde taban yok", us, "1000.00", d("1.5"), nil, "EUR", "25.00"},
		{"Kanada: %3", ca, "3677.17", d("1.7492"), d("7500"), "CAD", "110.32"},
		{"Kanada: 10 $ taban", ca, "200.00", nil, d("7500"), "CAD", "10.00"},
		{"Kanada: tabandan küçük borç", ca, "5.00", nil, d("7500"), "CAD", "5.00"},
		{"Türkiye: limit 50.000'e kadar %20", tr, "8742.30", d("4.25"), d("40000"), "TRY", "1748.46"},
		{"Türkiye: limit tam 50.000 %20", tr, "10000.00", nil, d("50000.00"), "TRY", "2000.00"},
		{"Türkiye: limit 50.000 üstü %40", tr, "8742.30", d("4.25"), d("60000"), "TRY", "3496.92"},
		{"Türkiye: limit yok %20", tr, "3180.00", nil, nil, "TRY", "636.00"},
		{"Türkiye: dövizli kartta dilim yok %20", tr, "1000.00", nil, d("60000"), "USD", "200.00"},
		{"borç yok", us, "-50.00", d("2.27"), nil, "USD", "0.00"},
		{"boş kural bugünkü varsayılan %20", MinimumPaymentRule{}, "100.00", nil, nil, "TRY", "20.00"},
	}
	for _, c := range cases {
		if got := c.rule.Amount(decimal.Decimal(c.balance), c.rate, c.limit, c.currency); string(got) != c.want {
			t.Errorf("%s: %s, beklenen %s", c.name, got, c.want)
		}
	}
	// Yazılan oran kuralın önüne geçer; oran yoksa pazarın kuralı.
	card := store.Account{Balance: "2860.00", MonthlyInterestPercent: d("2.27"), CardLimit: d("6000"), Currency: "USD"}
	if got := CardMinimumOf(card, MarketFor(CountryUS)).Amount(card.Balance); got != "93.52" {
		t.Errorf("kural: %s", got)
	}
	card.MinimumPaymentPercent = d("20")
	if got := CardMinimumOf(card, MarketFor(CountryUS)).Amount(card.Balance); got != "572.00" {
		t.Errorf("yazılan oran: %s", got)
	}
}

// TestWeekStart haftanın başı pazara göre: ABD ve Kanada Pazar, Türkiye ve
// profili bağlanmamış ülkeler Pazartesi.
func TestWeekStart(t *testing.T) {
	now := time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC) // Cumartesi
	for currency, want := range map[string]string{"USD": "2026-09-20", "CAD": "2026-09-20", "TRY": "2026-09-21", "": "2026-09-21"} {
		clk := ClockFor(now, store.FinanceProfile{BaseCurrency: currency, TimeZone: "America/New_York"})
		if got := clk.WeekStart(clk.Now()).Format("2006-01-02"); got != want {
			t.Errorf("%q: hafta %s, beklenen %s", currency, got, want)
		}
	}
	us := NewClock(now, time.UTC).WithWeekStart(time.Sunday)
	for day, want := range map[int]string{20: "2026-09-20", 26: "2026-09-20", 27: "2026-09-27"} {
		if got := us.WeekStart(time.Date(2026, 9, day, 23, 0, 0, 0, time.UTC)).Format("2006-01-02"); got != want {
			t.Errorf("Pazar başlayan hafta, %d Eylül: %s, beklenen %s", day, got, want)
		}
	}
	tr := NewClock(now, time.UTC)
	if tr.FirstWeekday() != time.Monday || tr.WeekStart(time.Date(2026, 9, 27, 23, 0, 0, 0, time.UTC)).Day() != 21 {
		t.Error("varsayılan hafta Pazartesi başlar")
	}
	if MarketFor("DE").WeekStart != time.Monday || MarketFor(CountryUS).WeekStart != time.Sunday {
		t.Error("pazarın haftası")
	}
}

func TestProfileCountry(t *testing.T) {
	cases := map[string]string{"USD": CountryUS, "usd": CountryUS, "CAD": CountryCA, "TRY": CountryTR, "": CountryTR, "EUR": CountryTR}
	for currency, want := range cases {
		if got := ProfileCountry(store.FinanceProfile{BaseCurrency: currency}); got != want {
			t.Errorf("taban %q: %s, beklenen %s", currency, got, want)
		}
	}
	if m := MarketOf(store.FinanceProfile{BaseCurrency: "USD"}); m.Country != CountryUS || m.InterestBasis != InterestAnnual {
		t.Errorf("ABD pazarı %+v", m)
	}
	// Profilde ülke yazılıysa o geçer (taban para birimi ne olursa olsun).
	for _, c := range []struct{ country, currency, want string }{
		{"ca", "USD", CountryCA}, {"TR", "USD", CountryTR}, {"US", "TRY", CountryUS}, {" de ", "EUR", "DE"}, {"", "CAD", CountryCA},
	} {
		if got := ProfileCountry(store.FinanceProfile{Country: c.country, BaseCurrency: c.currency}); got != c.want {
			t.Errorf("ülke %q, taban %q: %s, beklenen %s", c.country, c.currency, got, c.want)
		}
	}
	if m := MarketOf(store.FinanceProfile{Country: "CA", BaseCurrency: "USD"}); m.Country != CountryCA || m.WeekStart != time.Sunday {
		t.Errorf("Kanada pazarı (USD taban) %+v", m)
	}
	if m := MarketFor(""); m.Country != CountryTR || m.InterestBasis != InterestMonthly {
		t.Errorf("boş ülke Türkiye olmalı %+v", m)
	}
	if m := MarketFor("de"); m.Country != "DE" || m.InterestBasis != InterestAnnual {
		t.Errorf("profili bağlanmamış ülke yıllık sorulur %+v", m)
	}
}

func TestAnnualInterest(t *testing.T) {
	for annual, monthly := range map[string]string{"27.24": "2.27", "20.99": "1.7492", "6.99": "0.5825", "4.53": "0.3775",
		"22.15": "1.8458", "0": "0.00", "240": "20.00"} {
		if got := MonthlyFromAnnual(decimal.Decimal(annual)); string(got) != monthly {
			t.Errorf("%s ÷ 12 = %s, beklenen %s", annual, got, monthly)
		}
	}
	us, tr := MarketFor(CountryUS), MarketFor(CountryTR)
	d := func(s string) *decimal.Decimal { v := decimal.Decimal(s); return &v }
	str := func(v *decimal.Decimal) string {
		if v == nil {
			return "nil"
		}
		return string(*v)
	}
	cases := []struct {
		name            string
		market          Market
		monthly, annual *decimal.Decimal
		want            string
	}{
		{"girilen yıllık oran aynen", us, d("1.7492"), d("20.99"), "20.99"},
		{"yıllık yoksa aylık × 12, 2 ondalık", us, d("1.7492"), nil, "20.99"},
		{"3 ondalıklı yıllık oran saklandığı gibi", us, d("0.5104"), d("6.125"), "6.125"},
		{"aylık sonradan değiştiyse aylıktan", us, d("2.00"), d("20.99"), "24.00"},
		{"faiz yok", us, nil, nil, "nil"},
		{"aylık tabanda gösterilmez", tr, d("4.25"), nil, "nil"},
		{"aylık tabanda saklanan yıllık da gösterilmez", tr, d("1.7492"), d("20.99"), "nil"},
	}
	for _, c := range cases {
		if got := str(c.market.AnnualInterest(c.monthly, c.annual)); got != c.want {
			t.Errorf("%s: %s, beklenen %s", c.name, got, c.want)
		}
	}
}
