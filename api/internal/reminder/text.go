package reminder

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/calc/tr"
	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Türkçe metinler. Ses kuralları: kısa, rakamlı; ünlem ve emoji yok. Tutar,
// tarih ve ekler uygulamanın biçimleridir (calc/tr: iOS Fmt, TurkishSuffix).
//
// Kişinin adı varsa metin adla başlar (docs/decisions/auth-and-notifications.md
// §3): "Mehmet, Garanti Bonus son ödeme bugün". Ad selamlama adıdır
// (FinanceProfile.userName: ayrıca yazılmadıysa kullanıcı kaydındaki ad); ad
// yoksa metin adsız kalır. Ödeme ve bütçede başlık, haftalık özette (başlığı
// sabit etiket) gövde adla başlar.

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

// moneyText tutarı Türkçe yazar (tr.Money, iOS Fmt.money): "1.748,46 ₺",
// cents false ise "540 ₺"; simgeden önce bölünmez boşluk (U+00A0), eksi
// tutarda gerçek eksi (U+2212). Boş para birimi TRY'dir.
func moneyText(d decimal.Decimal, currency string, cents bool) string {
	return tr.Money(d, calc.CurrencyOf(currency), tr.SignAuto, cents)
}

// roundMoney kuruşu sıfırsa kuruşsuz: "540 ₺", "1.720,50 ₺" (bütçeler TRY'dir).
func roundMoney(d decimal.Decimal) string {
	return moneyText(d, calc.BaseCurrency, calc.Cmp(calc.Round(d, 0), d) != 0)
}

// roundNumber roundMoney'nin simgesiz hâli: "1.720".
func roundNumber(d decimal.Decimal) string {
	return strings.TrimSuffix(roundMoney(d), tr.NBSP+tr.Symbol(calc.BaseCurrency))
}

// possessivePercent "%82’si", "%100’ü" (tr.Possessive).
func possessivePercent(p int) string { return tr.Possessive("%" + tr.NumberInt(int64(p))) }

// inDays "bugün", "yarın", "3 gün sonra".
func inDays(n int) string {
	switch n {
	case 0:
		return "bugün"
	case 1:
		return "yarın"
	default:
		return fmt.Sprintf("%d gün sonra", n)
	}
}

// debtReminder: "Garanti Bonus son ödeme 3 gün sonra" / "Asgari 1.748,46 ₺ · son gün 12 Eki";
// adla: "Mehmet, Garanti Bonus son ödeme 3 gün sonra".
func debtReminder(d due, off int, at time.Time, loc *time.Location, name string) Reminder {
	title := clipName(d.title) + " son ödeme " + inDays(off)
	if d.kind == dueLoan {
		title = clipName(d.title) + " taksiti " + inDays(off)
	}
	title = greet(name, title)
	label := "Borç"
	switch d.amountKind {
	case amountMinimum:
		label = "Asgari"
	case amountNext:
		label = "Ödeme"
	case amountInstallment:
		label = "Taksit"
	case amountBalance:
		if d.kind == dueLoan {
			label = "Kalan borç"
		}
	}
	return Reminder{
		Key:   fmt.Sprintf("payment:%s:%s:d%d", d.id, d.day.Format("2006-01-02"), off),
		At:    at,
		Kind:  KindPayment,
		Tone:  ToneWarning,
		Title: title,
		Body:  label + " " + moneyText(d.amount, d.currency, true) + " · son gün " + tr.DayMonth(d.day, loc),
		Link:  "yabidi://debt/" + d.id,
	}
}

var frequencies = map[string]string{calc.FrequencyWeekly: "haftalık", calc.FrequencyMonthly: "aylık", calc.FrequencyYearly: "yıllık"}

// recurringReminder: "Kira ödemesi yarın" / "12.500,00 ₺ · aylık ödeme"; adla: "Mehmet, Kira ödemesi yarın".
func recurringReminder(d due, at time.Time, name string) Reminder {
	what := "ödeme"
	if d.isSubscription {
		what = "abonelik"
	}
	if f, ok := frequencies[d.frequency]; ok {
		what = f + " " + what
	}
	return Reminder{
		Key:   fmt.Sprintf("recurring:%s:%s:d1", d.id, d.day.Format("2006-01-02")),
		At:    at,
		Kind:  KindPayment,
		Tone:  ToneWarning,
		Title: greet(name, clipName(d.title)+" ödemesi yarın"),
		Body:  moneyText(d.amount, d.currency, true) + " · " + what,
		Link:  "yabidi://recurring",
	}
}

// budgetReminder: "Yeme-içme bütçesinin %82’si doldu" / "Ay sonuna 4 gün var, 540 ₺ kaldı."
// ya da "Eğlence bütçesi aşıldı" / "1.720 / 1.500 ₺"; adla başlık "Mehmet, Eğlence bütçesi aşıldı".
func budgetReminder(st budgetStatus, daysLeft int, name string) Reminder {
	category := calc.CategoryTitle(st.category)
	if st.state == stateOver {
		return Reminder{Kind: KindBudget, Tone: ToneOver, Link: "yabidi://budget",
			Title: greet(name, category+" bütçesi aşıldı"),
			Body:  roundNumber(st.spent) + " / " + roundMoney(st.limit)}
	}
	lead := fmt.Sprintf("Ay sonuna %d gün var", daysLeft)
	if daysLeft == 0 {
		lead = "Ayın son günü"
	}
	body := lead + ", bütçe doldu."
	if calc.Sign(st.remaining) > 0 {
		body = lead + ", " + roundMoney(st.remaining) + " kaldı."
	}
	return Reminder{Kind: KindBudget, Tone: ToneWarning, Link: "yabidi://budget",
		Title: greet(name, category+" bütçesinin "+possessivePercent(st.usedPercent)+" doldu"),
		Body:  body}
}

// weeklySummary: "Haftalık özet" / "Bu hafta 3.240 ₺ harcadın; en çok Market (1.200 ₺).";
// adla gövde "Mehmet, bu hafta 3.240 ₺ harcadın; …".
func weeklySummary(s spending, name string) Reminder {
	lead := "Bu hafta"
	if n := greet(name, "bu hafta"); n != "bu hafta" {
		lead = n
	}
	body := lead + " harcama kaydın yok."
	if s.top != "" && calc.Sign(s.total) > 0 {
		body = lead + " " + roundMoney(s.total) + " harcadın; en çok " + calc.CategoryTitle(s.top) +
			" (" + roundMoney(s.topAmount) + ")."
	}
	return Reminder{Kind: KindAssistant, Tone: ToneNormal, Link: "yabidi://report", Title: "Haftalık özet", Body: body}
}
