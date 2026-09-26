package reminder

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/money"
)

// Türkçe metinler. Ses kuralları: kısa, rakamlı; ünlem ve emoji yok.

// maxName metne giren hesap ve kayıt adının en çok uzunluğu: bildirim başlığı
// eşitlemedeki 200 karakter sınırını hiçbir zaman aşmaz.
const maxName = 60

func clipName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxName {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:maxName-1])) + "…"
}

// moneyText tutarı Türkçe yazar: "1.748,46 ₺", cents false ise "540 ₺";
// simgeden önce uygulamadaki gibi bölünmez boşluk (U+00A0) vardır.
// textfmt.RenderPlain'in kullandığı money.Format'tır; ondalık metin gevşek
// ayrıştırılmaz (RenderPlain "1.234"ü binlik sanardı), en küçük birime tam çevrilir.
func moneyText(d decimal.Decimal, currency string, cents bool) string {
	if !money.ValidCurrency(currency) {
		currency = "TRY"
	}
	a, ok := toAmount(d, currency)
	if !ok {
		return string(d) + " " + money.Symbol(currency)
	}
	return money.Format(a, "tr", cents, false)
}

// toAmount ondalığı para biriminin en küçük birimine yarım sıfırdan uzağa yuvarlar.
func toAmount(d decimal.Decimal, currency string) (money.Amount, bool) {
	pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(money.Exponent(currency))), nil)
	r := new(big.Rat).Mul(rat(d), new(big.Rat).SetInt(pow))
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if new(big.Int).Lsh(new(big.Int).Abs(rem), 1).Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	if !q.IsInt64() || q.Int64() > 1e15 || q.Int64() < -1e15 {
		return money.Amount{}, false
	}
	return money.Amount{Minor: q.Int64(), Currency: currency}, true
}

// roundMoney kuruşu sıfırsa kuruşsuz: "540 ₺", "1.720,50 ₺" (bütçeler TRY'dir).
func roundMoney(d decimal.Decimal) string { return moneyText(d, "TRY", !rat(d).IsInt()) }

// roundNumber roundMoney'nin simgesiz hâli: "1.720".
func roundNumber(d decimal.Decimal) string {
	return strings.TrimSuffix(roundMoney(d), " "+money.Symbol("TRY"))
}

var categoryTitles = map[string]string{
	"market": "Market", "food": "Yeme-içme", "transport": "Ulaşım", "home": "Ev ve kira", "bills": "Faturalar",
	"health": "Sağlık", "shopping": "Alışveriş", "entertainment": "Eğlence", "education": "Eğitim", "other": "Diğer",
	"income": "Gelir",
}

// categoryTitle iOS Category.title; bilinmeyen anahtar aynen döner.
func categoryTitle(key string) string {
	if t, ok := categoryTitles[key]; ok {
		return t
	}
	return key
}

var monthShorts = [...]string{"Oca", "Şub", "Mar", "Nis", "May", "Haz", "Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara"}

// dayMonth "12 Eki" (iOS Fmt.dayMonth).
func dayMonth(t time.Time, loc *time.Location) string {
	_, m, d := t.In(loc).Date()
	return fmt.Sprintf("%d %s", d, monthShorts[m-1])
}

var (
	// Birler: bir, iki, üç, dört, beş, altı, yedi, sekiz, dokuz.
	onesSuffix = [...]string{"", "i", "si", "ü", "ü", "i", "sı", "si", "i", "u"}
	// Onlar: on, yirmi, otuz, kırk, elli, altmış, yetmiş, seksen, doksan.
	tensSuffix = [...]string{"", "u", "si", "u", "ı", "si", "ı", "i", "i", "ı"}
)

// possessiveSuffix sayının iyelik eki; okunuşun son kelimesine göre (iOS
// TurkishSuffix): 82 → iki → "si", 40 → kırk → "ı", 100 → yüz → "ü".
func possessiveSuffix(n int64) string {
	if n < 0 {
		n = -n
	}
	switch {
	case n == 0:
		return "ı"
	case n%10 != 0:
		return onesSuffix[n%10]
	case n%100 != 0:
		return tensSuffix[(n/10)%10]
	case n%1000 != 0:
		return "ü" // yüz
	case n%1_000_000 != 0:
		return "i" // bin
	case n%1_000_000_000 != 0:
		return "u" // milyon
	default:
		return "ı" // milyar
	}
}

// groupThousands "1.000" gibi Türkçe gruplama.
func groupThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// possessivePercent "%82’si".
func possessivePercent(p int) string {
	return "%" + groupThousands(int64(p)) + "’" + possessiveSuffix(int64(p))
}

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

// debtReminder: "Garanti Bonus son ödeme 3 gün sonra" / "Asgari 1.748,46 ₺ · son gün 12 Eki".
func debtReminder(d due, off int, at time.Time, loc *time.Location) Reminder {
	title := clipName(d.title) + " son ödeme " + inDays(off)
	if d.kind == dueLoan {
		title = clipName(d.title) + " taksiti " + inDays(off)
	}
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
		Body:  label + " " + moneyText(d.amount, d.currency, true) + " · son gün " + dayMonth(d.day, loc),
		Link:  "yabidi://debt/" + d.id,
	}
}

var frequencies = map[string]string{"weekly": "haftalık", "monthly": "aylık", "yearly": "yıllık"}

// recurringReminder: "Kira ödemesi yarın" / "12.500,00 ₺ · aylık ödeme".
func recurringReminder(d due, at time.Time) Reminder {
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
		Title: clipName(d.title) + " ödemesi yarın",
		Body:  moneyText(d.amount, d.currency, true) + " · " + what,
		Link:  "yabidi://recurring",
	}
}

// budgetReminder: "Yeme-içme bütçesinin %82’si doldu" / "Ay sonuna 4 gün var, 540 ₺ kaldı."
// ya da "Eğlence bütçesi aşıldı" / "1.720 / 1.500 ₺".
func budgetReminder(st budgetStatus, daysLeft int) Reminder {
	category := categoryTitle(st.category)
	if st.state == stateOver {
		return Reminder{Kind: KindBudget, Tone: ToneOver, Link: "yabidi://budget",
			Title: category + " bütçesi aşıldı",
			Body:  roundNumber(st.spent) + " / " + roundMoney(st.limit)}
	}
	lead := fmt.Sprintf("Ay sonuna %d gün var", daysLeft)
	if daysLeft == 0 {
		lead = "Ayın son günü"
	}
	body := lead + ", bütçe doldu."
	if rat(st.remaining).Sign() > 0 {
		body = lead + ", " + roundMoney(st.remaining) + " kaldı."
	}
	return Reminder{Kind: KindBudget, Tone: ToneWarning, Link: "yabidi://budget",
		Title: category + " bütçesinin " + possessivePercent(st.usedPercent) + " doldu",
		Body:  body}
}

// weeklySummary: "Haftalık özet" / "Bu hafta 3.240 ₺ harcadın; en çok Market (1.200 ₺)."
func weeklySummary(s spending) Reminder {
	body := "Bu hafta harcama kaydın yok."
	if s.top != "" && rat(s.total).Sign() > 0 {
		body = "Bu hafta " + roundMoney(s.total) + " harcadın; en çok " + categoryTitle(s.top) +
			" (" + roundMoney(s.topAmount) + ")."
	}
	return Reminder{Kind: KindAssistant, Tone: ToneNormal, Link: "yabidi://report", Title: "Haftalık özet", Body: body}
}
