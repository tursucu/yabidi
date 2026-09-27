package tr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

func specPath(name string) string { return filepath.Join("..", "..", "..", "..", "spec", name) }

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

var istanbul = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return time.FixedZone("+03", 3*60*60)
	}
	return loc
}()

func parseTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// enforced spec'te bugün denetlenen durum: Türkçe ve bekleyen değil.
func enforced(locale string, pending bool) bool { return locale == "tr" && !pending }

func TestSpecFormat(t *testing.T) {
	var fx struct {
		Constants struct{ Minus, Nbsp, Hidden string } `json:"constants"`
		Money     []struct {
			Locale, Value, Expected string
			Currency, Sign          *string
			Decimals                *bool
			Pending                 bool
		} `json:"money"`
		Number []struct {
			Locale, Value, Expected string
			Fraction                *int
			Pending                 bool
		} `json:"number"`
		Percent []struct {
			Locale   string
			Value    float64
			Fraction *int
			Expected string
			Pending  bool
		} `json:"percent"`
		Date []struct {
			Locale, Style, Date, Expected string
			Pending                       bool
		} `json:"date"`
		DayHeader []struct {
			Locale, Date, Expected string
			Pending                bool
		} `json:"dayHeader"`
	}
	readJSON(t, specPath("format.json"), &fx)
	if fx.Constants.Minus != Minus || fx.Constants.Nbsp != NBSP || fx.Constants.Hidden != Hidden {
		t.Fatalf("sabitler %+v", fx.Constants)
	}
	n := 0
	for _, c := range fx.Money {
		if !enforced(c.Locale, c.Pending) {
			continue
		}
		n++
		currency := "TRY"
		if c.Currency != nil {
			currency = *c.Currency
		}
		sign := SignAuto
		if c.Sign != nil {
			switch *c.Sign {
			case "always":
				sign = SignAlways
			case "never":
				sign = SignNever
			}
		}
		decimals := c.Decimals == nil || *c.Decimals
		if got := Money(decimal.Decimal(c.Value), currency, sign, decimals); got != c.Expected {
			t.Errorf("money %s %s: %q, beklenen %q", c.Value, currency, got, c.Expected)
		}
	}
	for _, c := range fx.Number {
		if !enforced(c.Locale, c.Pending) {
			continue
		}
		n++
		fraction := 2
		if c.Fraction != nil {
			fraction = *c.Fraction
		}
		if got := Number(decimal.Decimal(c.Value), fraction); got != c.Expected {
			t.Errorf("number %s/%d: %q, beklenen %q", c.Value, fraction, got, c.Expected)
		}
	}
	for _, c := range fx.Percent {
		if !enforced(c.Locale, c.Pending) {
			continue
		}
		n++
		fraction := 0
		if c.Fraction != nil {
			fraction = *c.Fraction
		}
		if got := Percent(c.Value, fraction); got != c.Expected {
			t.Errorf("percent %v: %q, beklenen %q", c.Value, got, c.Expected)
		}
	}
	styles := map[string]func(time.Time, *time.Location) string{
		"day": Day, "dayMonth": DayMonth, "dayMonthYear": DayMonthYear, "monthName": MonthName, "monthShort": MonthShort,
		"monthYear": MonthYear, "monthYearShort": MonthYearShort, "weekday": Weekday, "weekdayShort": WeekdayShort, "time": Time,
	}
	for _, c := range fx.Date {
		if !enforced(c.Locale, c.Pending) {
			continue
		}
		n++
		fn, ok := styles[c.Style]
		if !ok {
			t.Fatalf("bilinmeyen biçim %s", c.Style)
		}
		if got := fn(parseTime(t, c.Date), istanbul); got != c.Expected {
			t.Errorf("%s %s: %q, beklenen %q", c.Style, c.Date, got, c.Expected)
		}
	}
	today := time.Date(2026, 9, 26, 12, 0, 0, 0, istanbul)
	for _, c := range fx.DayHeader {
		if !enforced(c.Locale, c.Pending) {
			continue
		}
		n++
		if got := DayHeader(parseTime(t, c.Date), today, istanbul); got != c.Expected {
			t.Errorf("dayHeader %s: %q, beklenen %q", c.Date, got, c.Expected)
		}
	}
	if n < 60 {
		t.Fatalf("yalnızca %d durum denetlendi", n)
	}
}

func TestSpecTurkishSuffix(t *testing.T) {
	type textCase struct{ Input, Expected string }
	var fx struct {
		PossessiveNumber []struct {
			Input    int64
			Expected string
		} `json:"possessiveNumber"`
		Possessive   []textCase `json:"possessive"`
		Locative     []textCase `json:"locative"`
		Ablative     []textCase `json:"ablative"`
		Dative       []textCase `json:"dative"`
		LocativeKi   []textCase `json:"locativeKi"`
		AblativeNoun []textCase `json:"ablativeNoun"`
		Conjunction  []textCase `json:"conjunction"`
	}
	readJSON(t, specPath("turkish-suffix.json"), &fx)
	for _, c := range fx.PossessiveNumber {
		if got := PossessiveNumber(c.Input); got != c.Expected {
			t.Errorf("possessiveNumber %d: %q, beklenen %q", c.Input, got, c.Expected)
		}
		if got := NumberInt(c.Input) + Apostrophe + PossessiveNumberSuffix(c.Input); got != c.Expected {
			t.Errorf("possessiveNumberSuffix %d: %q", c.Input, got)
		}
	}
	check := func(name string, cases []textCase, full, suffix func(string) string) {
		for _, c := range cases {
			if got := full(c.Input); got != c.Expected {
				t.Errorf("%s %q: %q, beklenen %q", name, c.Input, got, c.Expected)
			}
			if suffix != nil {
				if got := c.Input + Apostrophe + suffix(c.Input); got != c.Expected {
					t.Errorf("%sSuffix %q: %q, beklenen %q", name, c.Input, got, c.Expected)
				}
			}
		}
	}
	check("possessive", fx.Possessive, Possessive, PossessiveSuffix)
	check("locative", fx.Locative, Locative, LocativeSuffix)
	check("ablative", fx.Ablative, Ablative, AblativeSuffix)
	check("dative", fx.Dative, Dative, DativeSuffix)
	check("locativeKi", fx.LocativeKi, LocativeKi, nil)
	check("ablativeNoun", fx.AblativeNoun, AblativeNoun, nil)
	check("conjunction", fx.Conjunction, Conjunction, nil)
}

func TestSpecChartAxisMoney(t *testing.T) {
	var fx struct {
		Money []struct {
			Locale   string
			Value    float64
			Currency *string
			Expected string
		} `json:"money"`
	}
	readJSON(t, specPath("chart-axis.json"), &fx)
	for _, c := range fx.Money {
		if c.Locale != "" && c.Locale != "tr" {
			continue // Türkçe dışındaki yerel ayar durumları uygulamanındır (CLDR kısa biçim)
		}
		currency := "TRY"
		if c.Currency != nil {
			currency = *c.Currency
		}
		if got := AxisMoney(c.Value, currency); got != c.Expected {
			t.Errorf("axis %v %s: %q, beklenen %q", c.Value, currency, got, c.Expected)
		}
	}
}

// Swift altın değerleri (../testdata/swift-golden.json): Decimal(Double),
// Fmt.percent, Fmt.number, Fmt.money ve ChartAxis.money.
type golden struct {
	DecimalFromDouble []map[string]string `json:"decimalFromDouble"`
	Numbers           []map[string]any    `json:"numbers"`
	Axis              []map[string]string `json:"axis"`
}

func loadGolden(t *testing.T) golden {
	var g golden
	readJSON(t, filepath.Join("..", "testdata", "swift-golden.json"), &g)
	return g
}

func float(t *testing.T, s string) float64 {
	t.Helper()
	var v float64
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("%q: %v", s, err)
	}
	return v
}

func TestGoldenDecimalFromDoubleAndPercent(t *testing.T) {
	g := loadGolden(t)
	if len(g.DecimalFromDouble) < 200 {
		t.Fatalf("altın değer az: %d", len(g.DecimalFromDouble))
	}
	for _, c := range g.DecimalFromDouble {
		v := float(t, c["value"])
		if got := DecimalFromDouble(v).Text('f'); got != c["decimal"] {
			t.Errorf("Decimal(%v) = %s, beklenen %s", v, got, c["decimal"])
		}
		if got := Percent(v, 0); got != c["percent0"] {
			t.Errorf("percent(%v) = %q, beklenen %q", v, got, c["percent0"])
		}
		if got := Percent(v, 1); got != c["percent1"] {
			t.Errorf("percent(%v, 1) = %q, beklenen %q", v, got, c["percent1"])
		}
	}
}

func TestGoldenNumbersAndMoney(t *testing.T) {
	g := loadGolden(t)
	for _, c := range g.Numbers {
		v := decimal.Decimal(c["value"].(string))
		if frac, ok := c["fraction"]; ok {
			f := int(frac.(float64))
			if got := Number(v, f); got != c["expected"] {
				t.Errorf("number(%s, %d) = %q, beklenen %q", v, f, got, c["expected"])
			}
			continue
		}
		for key, got := range map[string]string{
			"money":           Money(v, "TRY", SignAuto, true),
			"moneyNoDecimals": Money(v, "TRY", SignAuto, false),
			"moneyAlways":     Money(v, "TRY", SignAlways, true),
			"moneyNever":      Money(v, "TRY", SignNever, true),
		} {
			if got != c[key] {
				t.Errorf("%s(%s) = %q, beklenen %q", key, v, got, c[key])
			}
		}
	}
}

func TestGoldenAxisMoney(t *testing.T) {
	g := loadGolden(t)
	for _, c := range g.Axis {
		v := float(t, c["value"])
		if got := AxisMoney(v, "TRY"); got != c["money"] {
			t.Errorf("axis(%v) = %q, beklenen %q", v, got, c["money"])
		}
		if got := AxisMoney(v, "USD"); got != c["usd"] {
			t.Errorf("axis(%v, USD) = %q, beklenen %q", v, got, c["usd"])
		}
	}
}
