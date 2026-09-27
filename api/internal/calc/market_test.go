package calc

import (
	"testing"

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
