package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc/tr"
	"github.com/tursucu/yabidi/api/internal/decimal"
)

func TestParse(t *testing.T) {
	cases := map[string]Locale{
		"":             {Lang: EN},
		"tr":           {Lang: TR},
		"tr-TR":        {Lang: TR, Region: "TR"},
		"TR_tr":        {Lang: TR, Region: "TR"},
		"en-US":        {Lang: EN, Region: "US"},
		"en_CA":        {Lang: EN, Region: "CA"},
		"fr":           {Lang: FR},
		"fr-FR":        {Lang: FR, Region: "FR"},
		"fr-CA":        {Lang: FRCA, Region: "CA"},
		"fr_ca":        {Lang: FRCA, Region: "CA"},
		"fr-Latn-CA":   {Lang: FRCA, Region: "CA"},
		"de-DE":        {Lang: EN, Region: "DE"},
		"es-419":       {Lang: EN, Region: "419"},
		"trv":          {Lang: EN},
		"bozuk etiket": {Lang: EN},
	}
	for tag, want := range cases {
		if got := Parse(tag); got != want {
			t.Errorf("Parse(%q) = %+v, beklenen %+v", tag, got, want)
		}
	}
	if LangOf("tr-TR") != TR || LangOf("fr-CA") != FRCA || LangOf("fr-BE") != FR || LangOf("") != EN || LangOf("ja-JP") != EN {
		t.Error("LangOf")
	}
}

var tokenRE = regexp.MustCompile(`\{[a-zA-Z]+\}`)

func tokens(s string) string {
	found := tokenRE.FindAllString(s, -1)
	sort.Strings(found)
	return strings.Join(found, " ")
}

// Katalogdaki her metin: İngilizce ve Türkçe var; her dil ve her çoğul biçimi
// İngilizceyle aynı yer tutucuları taşır; çoğulda one ve other var.
func TestCatalogShape(t *testing.T) {
	if len(catalog) < 60 {
		t.Fatalf("katalog küçük: %d", len(catalog))
	}
	for id, langs := range catalog {
		en := langs[EN]
		want := tokens(en.pick(EN, 2))
		for _, lang := range []Lang{EN, TR, FR, FRCA} {
			f, ok := langs[lang]
			if !ok {
				t.Errorf("%s: %s yok", id, lang)
				continue
			}
			forms := []string{f.text}
			if f.plural != nil {
				if _, ok := f.plural["one"]; !ok {
					t.Errorf("%s %s: one biçimi yok", id, lang)
				}
				if _, ok := f.plural["other"]; !ok {
					t.Errorf("%s %s: other biçimi yok", id, lang)
				}
				forms = forms[:0]
				for _, v := range f.plural {
					forms = append(forms, v)
				}
			}
			for _, s := range forms {
				if s == "" {
					t.Errorf("%s %s: boş metin", id, lang)
				}
				if got := tokens(s); got != want {
					t.Errorf("%s %s: yer tutucular %q, beklenen %q (%q)", id, lang, got, want, s)
				}
			}
		}
	}
}

// Ek metinler üretilen katalogda olmamalı: strings.json'a eklenince ek dosyadan silinir.
func TestExtraNotInGenerated(t *testing.T) {
	gen, _ := files.ReadFile("messages.gen.json")
	extra, _ := files.ReadFile("messages.extra.json")
	var g, e map[string]json.RawMessage
	if err := json.Unmarshal(gen, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(extra, &e); err != nil {
		t.Fatal(err)
	}
	for id := range e {
		if _, ok := g[id]; ok {
			t.Errorf("%s strings.json'da var: messages.extra.json'dan sil", id)
		}
	}
}

func TestTextAndPlural(t *testing.T) {
	en, fr, frCA, trk := Parse("en-US"), Parse("fr-FR"), Parse("fr-CA"), Parse("tr-TR")
	args := func(days string) Args { return Args{"name": "Chase Freedom", "days": days} }
	cases := []struct {
		got, want string
	}{
		{en.Plural("api.reminder.debtDue.cardInDays", 1, args("1")), "Chase Freedom payment is due in 1 day"},
		{en.Plural("api.reminder.debtDue.cardInDays", 3, args("3")), "Chase Freedom payment is due in 3 days"},
		{fr.Plural("api.reminder.debtDue.cardInDays", 0, args("0")), "Chase Freedom\u00a0: à payer dans 0 jour"},
		{fr.Plural("api.reminder.debtDue.cardInDays", 1, args("1")), "Chase Freedom\u00a0: à payer dans 1 jour"},
		{fr.Plural("api.reminder.debtDue.cardInDays", 2, args("2")), "Chase Freedom\u00a0: à payer dans 2 jours"},
		{frCA.Plural("api.reminder.debtDue.loanInDays", 3, args("3")), "Chase Freedom\u00a0: versement à payer dans 3 jours"},
		{fr.Plural("api.reminder.debtDue.loanInDays", 3, args("3")), "Chase Freedom\u00a0: mensualité à payer dans 3 jours"},
		{trk.Plural("api.reminder.debtDue.cardInDays", 3, Args{"name": "Garanti Bonus", "days": "3"}), "Garanti Bonus son ödeme 3 gün sonra"},
		{trk.Text("api.reminder.weekly.title", nil), "Haftalık özet"},
		// fr-CA'da farkı olmayan metin fr'dir.
		{frCA.Text("api.reminder.weekly.title", nil), "Votre semaine en chiffres"},
		{frCA.Text("api.category.market", nil), "Épicerie"},
		{fr.Text("api.category.market", nil), "Courses"},
		// Bilinmeyen dil İngilizce; bilinmeyen kimlik kendisi; eksik değer yer tutucu kalır.
		{Parse("de-DE").Text("api.category.market", nil), "Groceries"},
		{en.Text("api.yok", nil), "api.yok"},
		{en.Text("api.tx.transferTitle", Args{"diger": "x"}), "Transfer to {name}"},
		// Konan değer yeniden taranmaz.
		{en.Text("api.tx.transferTitle", Args{"name": "{name}"}), "Transfer to {name}"},
	}
	for i, c := range cases {
		if c.got != c.want {
			t.Errorf("%d: %q, beklenen %q", i, c.got, c.want)
		}
	}
	if Has("api.yok") || !Has("api.email.change.subject") {
		t.Error("Has")
	}
	if en.Template("api.reminder.weekly.body", 0) != "You spent {total} this week, most of it on {category} ({topAmount})." {
		t.Error("Template")
	}
}

func TestLowerFirst(t *testing.T) {
	trk, en := Parse("tr"), Parse("en")
	if trk.LowerFirst("Bu hafta") != "bu hafta" || trk.LowerFirst("Işık") != "ışık" || trk.LowerFirst("İzmir") != "izmir" ||
		en.LowerFirst("You spent") != "you spent" || en.LowerFirst("") != "" || en.LowerFirst("€5") != "€5" {
		t.Error("LowerFirst")
	}
}

func TestMoney(t *testing.T) {
	d := decimal.Decimal("1748.46")
	neg := decimal.Decimal("-1748.46")
	cases := []struct {
		got, want string
	}{
		// Türkçe calc/tr'nin aynısı.
		{Parse("tr-TR").Money(d, "TRY", true), "1.748,46\u00a0₺"},
		{Parse("tr-TR").Money(neg, "TRY", true), "−1.748,46\u00a0₺"},
		{Parse("tr").Money("540", "try", false), "540\u00a0₺"},
		{Parse("tr").Money(d, "CAD", true), "1.748,46\u00a0CAD"},
		{Parse("en-US").Money(d, "USD", true), "$1,748.46"},
		{Parse("en-US").Money(d, "CAD", true), "CA$1,748.46"},
		{Parse("en-US").Money(d, "EUR", true), "€1,748.46"},
		{Parse("en-US").Money(d, "TRY", true), "₺1,748.46"},
		{Parse("en-US").Money(d, "CHF", true), "CHF\u00a01,748.46"},
		{Parse("en-US").Money(neg, "USD", true), "−$1,748.46"},
		{Parse("en").Money("540", "USD", false), "$540"},
		{Parse("en").Money("1720.5", "USD", false), "$1,720"},
		{Parse("en").Money("0.125", "USD", true), "$0.12"},
		{Parse("en").Money("1234567.891", "USD", true), "$1,234,567.89"},
		{Parse("en-CA").Money(d, "CAD", true), "$1,748.46"},
		{Parse("en-CA").Money(d, "USD", true), "US$1,748.46"},
		{Parse("fr-CA").Money(d, "CAD", true), "1\u00a0748,46\u00a0$"},
		{Parse("fr-CA").Money(d, "USD", true), "1\u00a0748,46\u00a0$\u00a0US"},
		{Parse("fr-CA").Money(d, "EUR", true), "1\u00a0748,46\u00a0€"},
		{Parse("fr-FR").Money(d, "EUR", true), "1\u202f748,46\u00a0€"},
		{Parse("fr").Money(d, "CAD", true), "1\u202f748,46\u00a0$CA"},
		{Parse("fr").Money(d, "TRY", true), "1\u202f748,46\u00a0₺"},
		{Parse("fr").Money(d, "CHF", true), "1\u202f748,46\u00a0CHF"},
		{Parse("fr-CA").Money(neg, "CAD", false), "−1\u00a0748\u00a0$"},
	}
	for i, c := range cases {
		if c.got != c.want {
			t.Errorf("%d: %q, beklenen %q", i, c.got, c.want)
		}
	}
	if got := Parse("tr").Money(d, "USD", true); got != tr.Money(d, "USD", tr.SignAuto, true) {
		t.Errorf("tr.Money ile aynı olmalı: %q", got)
	}
}

func TestPercentAndDate(t *testing.T) {
	if Parse("tr").Percent(82) != "%82" || Parse("en-US").Percent(82) != "82%" || Parse("fr-CA").Percent(82) != "82\u00a0%" ||
		Parse("fr").Percent(1250) != "1\u202f250\u00a0%" || Parse("en").Percent(1250) != "1,250%" || Parse("tr").Percent(1250) != "%1.250" {
		t.Error("Percent")
	}
	ist, _ := time.LoadLocation("Europe/Istanbul")
	ny, _ := time.LoadLocation("America/New_York")
	at := time.Date(2026, 10, 12, 2, 0, 0, 0, time.UTC) // İstanbul 12 Eki, New York 11 Eki
	cases := map[string]string{
		Parse("tr").DayMonth(at, ist):                                         "12 Eki",
		Parse("en-US").DayMonth(at, ny):                                       "Oct 11",
		Parse("en-CA").DayMonth(at, ist):                                      "Oct 12",
		Parse("fr").DayMonth(at, ist):                                         "12 oct.",
		Parse("fr-CA").DayMonth(time.Date(2026, 7, 1, 12, 0, 0, 0, ist), ist): "1 juill.",
		Parse("fr").DayMonth(time.Date(2026, 7, 1, 12, 0, 0, 0, ist), ist):    "1 juil.",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("%q, beklenen %q", got, want)
		}
	}
	if Parse("tr").DayMonth(at, ist) != tr.DayMonth(at, ist) {
		t.Error("tr.DayMonth ile aynı olmalı")
	}
}

func TestNormalizeTag(t *testing.T) {
	ok := map[string]string{
		"en-US":              "en-US",
		"EN_us":              "en-US",
		"tr":                 "tr",
		"fr_CA":              "fr-CA",
		"zh-hant-tw":         "zh-Hant-TW",
		"es-419":             "es-419",
		"de-DE-u-co-phonebk": "de-DE-u-co-phonebk",
		" tr-TR ":            "tr-TR",
	}
	for in, want := range ok {
		if got, valid := NormalizeTag(in); !valid || got != want {
			t.Errorf("NormalizeTag(%q) = %q %v, beklenen %q", in, got, valid, want)
		}
	}
	for _, bad := range []string{"", "e", "english", "12-US", "en--US", "en-", "en US", "en-ÜS", "en-toolongsubtag",
		"tr-" + strings.Repeat("a", 40)} {
		if got, valid := NormalizeTag(bad); valid {
			t.Errorf("NormalizeTag(%q) geçersiz olmalı: %q", bad, got)
		}
	}
}

func TestUserLocale(t *testing.T) {
	cases := []struct {
		profile, device, country, want string
	}{
		{"fr-CA", "tr-TR", "CA", "fr-CA"},
		{"", "en-US", "", "en-US"},
		{"", "", "", LegacyLocale},
		{"", "", "US", "en-US"},
		{"", "", "CA", "en-CA"},
		{"", "", "TR", "en-TR"},
	}
	for _, c := range cases {
		if got := UserLocale(c.profile, c.device, c.country); got != c.want {
			t.Errorf("UserLocale(%q, %q, %q) = %q, beklenen %q", c.profile, c.device, c.country, got, c.want)
		}
	}
}

func TestFromAcceptLanguage(t *testing.T) {
	cases := map[string]string{
		"":                             "en",
		"tr-TR,tr;q=0.9":               "tr-TR",
		"de-DE, fr-CA;q=0.8, en;q=0.5": "fr-CA",
		"en-US;q=0.5, tr;q=0.9":        "tr",
		"de-DE":                        "en",
		"*":                            "en",
		"fr-ca;q=0, en_GB":             "en-GB",
		"es-ES, pt-BR;q=0.9, fr;q=0.1": "fr",
		"bozuk;;;, tr-TR;q=abc":        "tr-TR",
	}
	for header, want := range cases {
		if got := FromAcceptLanguage(header); got != want {
			t.Errorf("FromAcceptLanguage(%q) = %q, beklenen %q", header, got, want)
		}
	}
}

// Ortak fikstür (spec/format.json): uygulamanın en ve fr biçimleriyle aynı.
// Sunucunun desteklemediği yerel ayarlar (de; Türkçe dil + başka bölge tr_US:
// sunucuda Türkçe hep calc/tr) ve "+" işaretli durumlar atlanır.
func TestSpecFormatParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", "format.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Money []struct {
			Locale, Value, Currency, Sign, Expected string
			Decimals                                *bool
			Pending                                 bool
		}
		Percent []struct {
			Locale   string
			Value    float64
			Fraction int
			Expected string
			Pending  bool
		}
		Date []struct {
			Locale, Style, Date, Expected string
			Pending                       bool
		}
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	supported := map[string]bool{"tr": true, "en": true, "fr": true, "en_US": true, "en_CA": true, "fr_CA": true}
	ist, _ := time.LoadLocation("Europe/Istanbul")
	checked := 0
	for _, c := range fx.Money {
		if !supported[c.Locale] || c.Pending || c.Sign != "" {
			continue
		}
		cur := c.Currency
		if cur == "" {
			cur = "TRY"
		}
		if got := Parse(c.Locale).Money(decimal.Decimal(c.Value), cur, c.Decimals == nil || *c.Decimals); got != c.Expected {
			t.Errorf("money %s %s %s: %q, beklenen %q", c.Locale, c.Value, cur, got, c.Expected)
		}
		checked++
	}
	for _, c := range fx.Percent {
		if !supported[c.Locale] || c.Pending || c.Fraction != 0 || c.Value != float64(int(c.Value)) {
			continue
		}
		if got := Parse(c.Locale).Percent(int(c.Value)); got != c.Expected {
			t.Errorf("percent %s %v: %q, beklenen %q", c.Locale, c.Value, got, c.Expected)
		}
		checked++
	}
	for _, c := range fx.Date {
		if !supported[c.Locale] || c.Pending || c.Style != "dayMonth" {
			continue
		}
		at, err := time.Parse(time.RFC3339, c.Date)
		if err != nil {
			t.Fatal(err)
		}
		if got := Parse(c.Locale).DayMonth(at, ist); got != c.Expected {
			t.Errorf("dayMonth %s %s: %q, beklenen %q", c.Locale, c.Date, got, c.Expected)
		}
		checked++
	}
	if checked < 20 {
		t.Fatalf("denetlenen durum az: %d", checked)
	}
}
