package reminder

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/calc/tr"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Metinler kullanıcının dilindedir (internal/i18n; i18n/strings.json'daki
// api.reminder.* ve api.category.* şablonları; tr, en, fr, fr-CA). Dil:
// profildeki locale, yoksa en son kaydolan cihazın dili, o da yoksa İngilizce
// (ülkesi de yazılmamış eski kullanıcıda Türkçe; i18n.UserLocale). Ses
// kuralları: kısa, rakamlı; ünlem ve emoji yok. Tutar, tarih ve yüzde
// kullanıcının yerel ayarıyla biçimlenir; Türkçe biçimler ve ekler
// uygulamanınkidir (calc/tr: iOS Fmt, TurkishSuffix) ve bugünkü metinlerle
// bayt bayt aynıdır. Yalnızca Türkçede: yüzdenin iyelik eki ("%82’si") ve
// aşım gövdesinde simgenin bir kez yazılması ("1.720 / 1.500 ₺").
//
// Kişinin adı varsa metin adla başlar (docs/decisions/auth-and-notifications.md
// §3): "Mehmet, Garanti Bonus son ödeme bugün". Ad selamlama adıdır
// (FinanceProfile.userName: ayrıca yazılmadıysa kullanıcı kaydındaki ad); ad
// yoksa metin adsız kalır. Ödeme ve bütçede başlık, haftalık özette (başlığı
// sabit etiket) gövde adla başlar. Her dilde "Ad, metin" biçimidir; şablon
// düz metinle başlıyorsa ilk harf küçülür ("Mehmet, bu hafta…", "Mehmet,
// you’ve used…"), hesap ya da kategori adıyla başlıyorsa olduğu gibi kalır.

// maxName metne giren hesap ve kayıt adının en çok uzunluğu: bildirim başlığı
// eşitlemedeki 200 karakter sınırını hiçbir zaman aşmaz.
const maxName = 60

// maxGreeting metnin başındaki kişi adının en çok uzunluğu (başlık 200 karakteri aşmaz).
const maxGreeting = 30

func clipName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxName {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:maxName-1])) + "…"
}

// greet metni kişinin adıyla başlatır: "Mehmet, " + text. Ad boşsa text olduğu gibi kalır.
func greet(name, text string) string {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return text
	}
	if r := []rune(name); len(r) > maxGreeting {
		name = strings.TrimSpace(string(r[:maxGreeting]))
	}
	return name + ", " + text
}

// texts bir kullanıcının hatırlatma metinleri: dil ve biçimler, taban para
// birimi (bütçe ve haftalık toplamlar bu birimdedir) ve selamlama adı.
type texts struct {
	l    i18n.Locale
	base string
	name string
}

// turkish ülkesi ve dili yazılmamış eski kullanıcının metinleri: Türkçe, TRY
// taban (store.DefaultBaseCurrency). Aşağıdaki Türkçe sarmalayıcılar
// (moneyText, debtReminder) bunu kullanır; spec fikstürleri ve eski testler
// bugünkü biçimi bunlarla dener.
func turkish(name string) texts {
	return texts{l: i18n.Parse(i18n.LegacyLocale), base: store.DefaultBaseCurrency, name: name}
}

// moneyText tutarı Türkçe yazar (tr.Money, iOS Fmt.money): "1.748,46 ₺",
// cents false ise "540 ₺"; simgeden önce bölünmez boşluk (U+00A0), eksi
// tutarda gerçek eksi (U+2212). Boş para birimi TRY'dir (spec/format.json).
func moneyText(d decimal.Decimal, currency string, cents bool) string {
	return turkish("").money(d, currency, cents)
}

// money tutar kullanıcının yerel ayarıyla (i18n.Locale.Money); boş para birimi tabandır.
func (x texts) money(d decimal.Decimal, currency string, cents bool) string {
	if currency == "" {
		currency = x.base
	}
	return x.l.Money(d, calc.CurrencyOf(currency), cents)
}

// roundMoney kuruşu sıfırsa kuruşsuz, taban para biriminde: "540 ₺",
// "1.720,50 ₺", "$540".
func (x texts) roundMoney(d decimal.Decimal) string {
	return x.money(d, x.base, calc.Cmp(calc.Round(d, 0), d) != 0)
}

// roundNumber roundMoney'nin simgesiz hâli, yalnızca Türkçe: "1.720" (aşım
// gövdesinde simge bir kez yazılır: "1.720 / 1.500 ₺").
func (x texts) roundNumber(d decimal.Decimal) string {
	return strings.TrimSuffix(x.roundMoney(d), tr.NBSP+tr.Symbol(calc.CurrencyOf(x.base)))
}

// possessivePercent "%82’si", "%100’ü" (tr.Possessive).
func possessivePercent(p int) string { return tr.Possessive("%" + tr.NumberInt(int64(p))) }

// usagePercent bütçe uyarısındaki yüzde: Türkçede iyelik ekli ("%82’si"),
// diğer dillerde yerel yüzde ("82%", "82 %").
func (x texts) usagePercent(p int) string {
	if x.l.Lang == i18n.TR {
		return possessivePercent(p)
	}
	return x.l.Percent(p)
}

// greeted şablonun metni, ad varsa adla başlar (greet). Şablon düz metinle
// başlıyorsa (yer tutucuyla değil) ilk harf dilin kuralıyla küçülür.
func (x texts) greeted(id string, n int, args i18n.Args) string {
	text := x.l.Plural(id, n, args)
	if strings.TrimSpace(x.name) == "" {
		return text
	}
	if !strings.HasPrefix(x.l.Template(id, n), "{") {
		text = x.l.LowerFirst(text)
	}
	return greet(x.name, text)
}

// debtReminder Türkçe ödeme hatırlatması (texts.debt; eski imza).
func debtReminder(d due, off int, at time.Time, loc *time.Location, name string) Reminder {
	return turkish(name).debt(d, off, at, loc)
}

// debt: "Garanti Bonus son ödeme 3 gün sonra" / "Asgari 1.748,46 ₺ · son gün 12 Eki";
// "Chase Freedom payment is due in 3 days" / "Minimum payment $87.40 · due Oct 12";
// adla: "Mehmet, Garanti Bonus son ödeme 3 gün sonra".
func (x texts) debt(d due, off int, at time.Time, loc *time.Location) Reminder {
	kind := "card"
	if d.kind == dueLoan {
		kind = "loan"
	}
	when := "InDays"
	switch off {
	case 0:
		when = "Today"
	case 1:
		when = "Tomorrow"
	}
	label := "balance"
	switch d.amountKind {
	case amountMinimum:
		label = "minimum"
	case amountNext:
		label = "payment"
	case amountInstallment:
		label = "installment"
	case amountBalance:
		if d.kind == dueLoan {
			label = "loanBalance"
		}
	}
	return Reminder{
		Key:   "payment:" + d.id + ":" + d.day.Format("2006-01-02") + ":d" + strconv.Itoa(off),
		At:    at,
		Kind:  KindPayment,
		Tone:  ToneWarning,
		Title: x.greeted("api.reminder.debtDue."+kind+when, off, i18n.Args{"name": clipName(d.title), "days": strconv.Itoa(off)}),
		Body: x.l.Text("api.reminder.debtBody."+label, i18n.Args{
			"amount": x.money(d.amount, d.currency, true), "date": x.l.DayMonth(d.day, loc)}),
		Link: "yabidi://debt/" + d.id,
	}
}

// recurringKinds tekrarlayan ödemenin gövdesi: sıklık + tür (sıfat isimle uyuşsun diye her ikili ayrı metin).
var recurringKinds = map[string]string{calc.FrequencyWeekly: "weekly", calc.FrequencyBiweekly: "biweekly",
	calc.FrequencySemimonthly: "semimonthly", calc.FrequencyMonthly: "monthly", calc.FrequencyYearly: "yearly"}

// recurring: "Kira ödemesi yarın" / "12.500,00 ₺ · aylık ödeme"; "Rent is due
// tomorrow" / "$1,250.00 · monthly payment"; adla: "Mehmet, Kira ödemesi yarın".
func (x texts) recurring(d due, at time.Time) Reminder {
	what := "Payment"
	if d.isSubscription {
		what = "Subscription"
	}
	id := "api.reminder.recurring.body." + strings.ToLower(what)
	if f, ok := recurringKinds[d.frequency]; ok {
		id = "api.reminder.recurring.body." + f + what
	}
	return Reminder{
		Key:   "recurring:" + d.id + ":" + d.day.Format("2006-01-02") + ":d1",
		At:    at,
		Kind:  KindPayment,
		Tone:  ToneWarning,
		Title: x.greeted("api.reminder.recurring.title", 1, i18n.Args{"name": clipName(d.title)}),
		Body:  x.l.Text(id, i18n.Args{"amount": x.money(d.amount, d.currency, true)}),
		Link:  "yabidi://recurring",
	}
}

// budget: "Yeme-içme bütçesinin %82’si doldu" / "Ay sonuna 4 gün var, 540 ₺ kaldı."
// ya da "Eğlence bütçesi aşıldı" / "1.720 / 1.500 ₺"; "You’ve used 82% of your
// Food & dining budget" / "$540 left, with 4 days to go this month."; adla
// başlık "Mehmet, Eğlence bütçesi aşıldı".
func (x texts) budget(st budgetStatus, daysLeft int) Reminder {
	category := x.l.Category(st.category)
	if st.state == stateOver {
		spent := x.roundMoney(st.spent)
		if x.l.Lang == i18n.TR {
			spent = x.roundNumber(st.spent)
		}
		return Reminder{Kind: KindBudget, Tone: ToneOver, Link: "yabidi://budget",
			Title: x.greeted("api.reminder.budget.overTitle", 0, i18n.Args{"category": category}),
			Body:  x.l.Text("api.reminder.budget.overBody", i18n.Args{"spent": spent, "limit": x.roundMoney(st.limit)})}
	}
	args := i18n.Args{"days": strconv.Itoa(daysLeft), "amount": x.roundMoney(st.remaining)}
	var body string
	switch left := calc.Sign(st.remaining) > 0; {
	case daysLeft == 0 && left:
		body = x.l.Text("api.reminder.budget.bodyLastDay", args)
	case daysLeft == 0:
		body = x.l.Text("api.reminder.budget.bodyLastDayUsedUp", args)
	case left:
		body = x.l.Plural("api.reminder.budget.bodyDaysLeft", daysLeft, args)
	default:
		body = x.l.Plural("api.reminder.budget.bodyDaysLeftUsedUp", daysLeft, args)
	}
	return Reminder{Kind: KindBudget, Tone: ToneWarning, Link: "yabidi://budget",
		Title: x.greeted("api.reminder.budget.warningTitle", 0, i18n.Args{"category": category, "percent": x.usagePercent(st.usedPercent)}),
		Body:  body}
}

// weekly: "Haftalık özet" / "Bu hafta 3.240 ₺ harcadın; en çok Market (1.200 ₺).";
// "Weekly summary" / "You spent $324 this week, most of it on Groceries ($120).";
// adla gövde "Mehmet, bu hafta 3.240 ₺ harcadın; …".
func (x texts) weekly(s spending) Reminder {
	body := x.greeted("api.reminder.weekly.bodyEmpty", 0, nil)
	if s.top != "" && calc.Sign(s.total) > 0 {
		body = x.greeted("api.reminder.weekly.body", 0, i18n.Args{"total": x.roundMoney(s.total),
			"category": x.l.Category(s.top), "topAmount": x.roundMoney(s.topAmount)})
	}
	return Reminder{Kind: KindAssistant, Tone: ToneNormal, Link: "yabidi://report",
		Title: x.l.Text("api.reminder.weekly.title", nil), Body: body}
}
