// Package reminder otomatik hatırlatmalardır (docs/decisions/auth-and-notifications.md §3).
//
// Veri sunucuda olduğu için hatırlatmaları sunucu hesaplar ve gönderir;
// uygulamanın açık olması gerekmez. Her hatırlatma kullanıcının saat
// diliminde (profil timeZone) hesaplanır ve iki yerde görünür: bildirim
// listesine sunucunun yazdığı kayıt (finance.notifications) ve kayıtlı
// cihazlara anlık bildirim (APNs). Hesaplar sunucunun hesap motorundandır
// (internal/calc; uyarlaması calc.go'da); metinler kullanıcının dilinde
// (internal/i18n; text.go), tutarlar taban para biriminde.
//
// Kurallar (v1) ve anahtarlar; tür ve ton GraphQL NotificationKind ve BudgetState'tir:
//
//	kart son ödeme, kredi taksiti   payment:<hesap>:<YYYY-MM-DD>:d<n>   payment · warning     yabidi://debt/<hesap>
//	  ödemeden paymentReminderDays gün önce ve son gün, yerel 09:00
//	tekrarlayan gider               recurring:<kayıt>:<YYYY-MM-DD>:d1   payment · warning     yabidi://recurring
//	  nextDate'ten 1 gün önce 09:00
//	bütçe %80                       budget:<kategori>:<YYYY-MM>:80      budget · warning      yabidi://budget
//	bütçe aşımı                     budget:<kategori>:<YYYY-MM>:100     budget · over         yabidi://budget
//	  her turda denetlenir; her eşik ayda bir kez
//	haftalık özet                   weekly:<son gün YYYY-MM-DD>         assistant · normal    yabidi://report
//	  haftanın son günü 19:00 (Pazar; haftası Pazar başlayan ABD ve Kanada'da Cumartesi)
//
// Aynı hatırlatma bir kez gider (sentReminders'ta (userId, key) tekildir).
// Sunucu kapalı kaldıysa 24 saatten eski hatırlatma gönderilmez.
package reminder

import (
	"fmt"
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Zamanlar (yerel saat).
const (
	PaymentHour = 9  // ödeme hatırlatmaları 09:00
	WeeklyHour  = 19 // haftalık özet haftanın son günü 19:00
	// MaxAge bundan eski hatırlatma gönderilmez (sunucu kapalı kaldıysa).
	MaxAge = 24 * time.Hour
)

// Bildirim türleri ve tonları (GraphQL NotificationKind, BudgetState).
const (
	KindPayment   = "payment"
	KindBudget    = "budget"
	KindAssistant = "assistant"
	ToneNormal    = "normal"
	ToneWarning   = "warning"
	ToneOver      = "over"
)

// Reminder gitmesi gereken bir hatırlatmadır.
type Reminder struct {
	Key   string
	At    time.Time // planlanan an; bütçede eşiğin fark edildiği an
	Kind  string
	Tone  string
	Title string
	Body  string
	Link  string
}

// Input bir kullanıcının hatırlatma verisidir.
type Input struct {
	Profile      store.FinanceProfile
	Accounts     []store.Account
	Budgets      []store.Budget
	Recurring    []store.RecurringPayment
	Transactions []store.Transaction
	// DeviceLocale en son kaydolan cihazın dili (store.NewestLocale); profilde
	// dil yoksa metinler bununla yazılır (i18n.UserLocale).
	DeviceLocale string
	// Rates kur tablosu (nil: calc.PhoneRates); taban profile.baseCurrency'dir.
	Rates calc.Rates
}

// texts girdinin metinleri: kullanıcının dili, taban para birimi ve adı.
func (in Input) texts(rates calc.Rates) texts {
	locale := i18n.UserLocale(in.Profile.Locale, in.DeviceLocale, in.Profile.Country)
	return texts{l: i18n.Parse(locale), base: rates.Base(), name: in.Profile.UserName}
}

// Plan now anında gitmesi gereken hatırlatmalardır; tekilleştirme çağıranın
// işidir. Planlanan anı gelmemiş ya da 24 saatten eski olanlar yoktur. Sıra:
// planlanan an, sonra anahtar.
func Plan(in Input, now time.Time) []Reminder {
	clk := calc.NewClock(now, location(in.Profile.TimeZone)).WithWeekStart(calc.MarketOf(in.Profile).WeekStart)
	rates := in.Rates.In(in.Profile.BaseCurrency)
	x := in.texts(rates)
	var out []Reminder
	if in.Profile.NotifyPayments {
		out = append(out, paymentReminders(in, clk, now, x)...)
	}
	if in.Profile.NotifyBudget {
		out = append(out, budgetReminders(in, clk, now, x, rates)...)
	}
	if in.Profile.NotifyWeekly {
		if r, ok := weeklyReminder(in, clk, now, x, rates); ok {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].At.Equal(out[j].At) {
			return out[i].At.Before(out[j].At)
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// isDue planlanan an geldiyse ve 24 saatten eski değilse true.
func isDue(at, now time.Time) bool { return !at.After(now) && now.Sub(at) <= MaxAge }

// atHour day'in yerel gününde saat h:00.
func atHour(day time.Time, h int, clk calc.Clock) time.Time {
	y, m, d := day.In(clk.Location()).Date()
	return clk.Date(y, m, d, h, 0)
}

func paymentReminders(in Input, clk calc.Clock, now time.Time, x texts) []Reminder {
	loc := clk.Location()
	days := min(max(in.Profile.PaymentReminderDays, 0), store.MaxPaymentReminderDays)
	offsets := []int{days}
	if days != 0 {
		offsets = append(offsets, 0)
	}
	var out []Reminder
	for _, d := range debtDues(in.Accounts, loc) {
		for _, off := range offsets {
			at := atHour(clk.AddDays(-off, d.day), PaymentHour, clk)
			if isDue(at, now) {
				out = append(out, x.debt(d, off, at, loc))
			}
		}
	}
	for _, d := range recurringDues(in.Recurring, in.Accounts, loc) {
		at := atHour(clk.AddDays(-1, d.day), PaymentHour, clk)
		if isDue(at, now) {
			out = append(out, x.recurring(d, at))
		}
	}
	return out
}

// budgetReminders bu ayın eşiklerini denetler (taban para biriminde). Sabit
// giderler (kira) için bildirim gitmez: dolmaları ödendi demektir (done).
func budgetReminders(in Input, clk calc.Clock, now time.Time, x texts, rates calc.Rates) []Reminder {
	month := clk.MonthKey(now)
	var out []Reminder
	for _, st := range budgetStatusesIn(in.Budgets, in.Transactions, now, clk.Location(), rates) {
		if st.isFixed {
			continue
		}
		var threshold int
		switch st.state {
		case stateOver:
			threshold = 100
		case stateWarning:
			threshold = warningPercent
		default:
			continue
		}
		r := x.budget(st, calc.DaysLeftInMonth(clk))
		r.Key = fmt.Sprintf("budget:%s:%s:%d", st.category, month, threshold)
		r.At = now
		out = append(out, r)
	}
	return out
}

// weeklyReminder haftanın son günü 19:00'ın özetidir (taban para biriminde); hafta
// ülkeye göre başlar (calc.Market.WeekStart): Pazartesi başlayan haftada Pazar,
// Pazar başlayan haftada (ABD, Kanada) Cumartesi.
func weeklyReminder(in Input, clk calc.Clock, now time.Time, x texts, rates calc.Rates) (Reminder, bool) {
	today := clk.Today()
	last := clk.AddDays(6, clk.WeekStart(today))
	at := atHour(last, WeeklyHour, clk)
	if at.After(now) {
		at = atHour(clk.AddDays(-7, last), WeeklyHour, clk)
	}
	if !isDue(at, now) {
		return Reminder{}, false
	}
	r := x.weekly(weekSpendingIn(in.Transactions, at, clk.Location(), rates))
	r.Key = "weekly:" + at.Format("2006-01-02")
	r.At = at
	return r, true
}
