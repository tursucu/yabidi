package calc

import (
	"fmt"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// DefaultTimeZone kullanıcının saat dilimi bilinmiyorsa kullanılır (iOS AppClock).
const DefaultTimeZone = "Europe/Istanbul"

var istanbul = func() *time.Location {
	loc, err := time.LoadLocation(DefaultTimeZone)
	if err != nil {
		// tzdata yoksa: İstanbul 2016'dan beri yaz saati uygulamadan UTC+3.
		return time.FixedZone("+03", 3*60*60)
	}
	return loc
}()

// Istanbul Europe/Istanbul saat dilimidir.
func Istanbul() *time.Location { return istanbul }

// LoadLocation IANA adıyla saat dilimini yükler; ad boş ya da bilinmiyorsa Istanbul.
func LoadLocation(name string) *time.Location {
	if name == "" {
		return istanbul
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return istanbul
	}
	return loc
}

// Clock uygulamanın takvimidir (iOS AppClock): Gregoryen takvim, kullanıcının
// saat dilimi, haftanın ilk günü ve referans an ("şimdi"). Gün ve ay sınırları
// bu saat dilimine göredir. Sıfır değeri kullanılmaz; NewClock ile kurulur.
type Clock struct {
	now time.Time
	loc *time.Location
	// firstDay haftanın ilk günü (varsayılan Pazartesi; ülkeye göre WithWeekStart).
	firstDay time.Weekday
}

// NewClock referans an ve saat dilimiyle takvim kurar; loc nil ise Istanbul.
// Hafta Pazartesi başlar (WithWeekStart değiştirir).
func NewClock(now time.Time, loc *time.Location) Clock {
	if loc == nil {
		loc = istanbul
	}
	return Clock{now: now.In(loc), loc: loc, firstDay: time.Monday}
}

// WithWeekStart haftası verilen günle başlayan aynı takvimdir (ABD ve Kanada
// Pazar, diğerleri Pazartesi; Market.WeekStart).
func (c Clock) WithWeekStart(day time.Weekday) Clock {
	c.firstDay = day
	return c
}

// FirstWeekday haftanın ilk günüdür.
func (c Clock) FirstWeekday() time.Weekday { return c.firstDay }

// ClockFor kullanıcının takvimi: profildeki saat dilimi (boşsa İstanbul) ve
// pazarın haftası (MarketOf).
func ClockFor(now time.Time, p store.FinanceProfile) Clock {
	return NewClock(now, LoadLocation(p.TimeZone)).WithWeekStart(MarketOf(p).WeekStart)
}

// Now referans andır (saat diliminde).
func (c Clock) Now() time.Time { return c.now }

// Location takvimin saat dilimidir.
func (c Clock) Location() *time.Location { return c.loc }

// Today bugünün başlangıcıdır (AppClock.today).
func (c Clock) Today() time.Time { return c.StartOfDay(c.now) }

// CurrentMonth bu ayın başlangıcıdır (AppStore.currentMonth).
func (c Clock) CurrentMonth() time.Time { return c.StartOfMonth(c.now) }

// StartOfDay günün ilk anıdır.
func (c Clock) StartOfDay(t time.Time) time.Time {
	y, m, d := t.In(c.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, c.loc)
}

// StartOfMonth ayın ilk günüdür, 00:00 (AppClock.startOfMonth).
func (c Clock) StartOfMonth(t time.Time) time.Time {
	y, m, _ := t.In(c.loc).Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, c.loc)
}

// Date takvimde tarih kurar (AppClock.date; saat verilmezse çağıran 12:00 verir).
func (c Clock) Date(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, c.loc)
}

// AddMonths n ay ekler (eksi olabilir). Gün hedef ayın son gününe kırpılır,
// saat korunur: 31 Ocak + 1 ay = 28 Şubat (Calendar.date(byAdding: .month)).
func (c Clock) AddMonths(n int, t time.Time) time.Time {
	t = t.In(c.loc)
	y, m, d := t.Date()
	hh, mm, ss := t.Clock()
	total := int(m) - 1 + n
	year := y + floorDiv(total, 12)
	month := time.Month(total - floorDiv(total, 12)*12 + 1)
	if last := daysIn(year, month); d > last {
		d = last
	}
	return time.Date(year, month, d, hh, mm, ss, t.Nanosecond(), c.loc)
}

// AddDays n gün ekler, saat korunur (Calendar.date(byAdding: .day)).
func (c Clock) AddDays(n int, t time.Time) time.Time {
	t = t.In(c.loc)
	y, m, d := t.Date()
	hh, mm, ss := t.Clock()
	return time.Date(y, m, d+n, hh, mm, ss, t.Nanosecond(), c.loc)
}

// DaysBetween a'dan b'ye takvim günü farkıdır; saat sayılmaz, geçmişse eksi
// (AppClock.daysBetween): 26 Eyl → 12 Eki = 16, 23:59 → ertesi 00:01 = 1.
func (c Clock) DaysBetween(a, b time.Time) int {
	ay, am, ad := a.In(c.loc).Date()
	by, bm, bd := b.In(c.loc).Date()
	ua := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	ub := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int((ub.Unix() - ua.Unix()) / 86400)
}

// MonthsBetween Calendar.dateComponents([.month], from:to:).month karşılığıdır:
// from'a eklenince to'yu geçmeyen en büyük tam ay sayısı (to önceyse sıfıra
// doğru eksi). Ay eklemek son güne kırptığı için 31 Oca → 28 Şub = 1 ay.
func (c Clock) MonthsBetween(from, to time.Time) int {
	fy, fm, _ := from.In(c.loc).Date()
	ty, tm, _ := to.In(c.loc).Date()
	n := (ty-fy)*12 + int(tm) - int(fm)
	if !to.Before(from) {
		for n > 0 && c.AddMonths(n, from).After(to) {
			n--
		}
		return n
	}
	for n < 0 && c.AddMonths(n, from).Before(to) {
		n++
	}
	return n
}

// DaysInMonth t'nin ayındaki gün sayısıdır.
func (c Clock) DaysInMonth(t time.Time) int {
	y, m, _ := t.In(c.loc).Date()
	return daysIn(y, m)
}

// Day ayın günüdür (Calendar.component(.day)).
func (c Clock) Day(t time.Time) int { return t.In(c.loc).Day() }

// SameDay iki an aynı takvim günündeyse true (Calendar.isDate(_:inSameDayAs:)).
func (c Clock) SameDay(a, b time.Time) bool {
	ay, am, ad := a.In(c.loc).Date()
	by, bm, bd := b.In(c.loc).Date()
	return ay == by && am == bm && ad == bd
}

// MonthKey "2026-09" biçiminde ay anahtarıdır (AppStore.monthKey).
func (c Clock) MonthKey(t time.Time) string {
	y, m, _ := t.In(c.loc).Date()
	return fmt.Sprintf("%04d-%02d", y, int(m))
}

// ParseMonth "2026-09" anahtarını ayın başlangıcına çevirir.
func (c Clock) ParseMonth(key string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01", key, c.loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("calc: ay YYYY-MM olmalı: %q", key)
	}
	return c.StartOfMonth(t), nil
}

// NextDateForDay ayın verilen gününün bugün ya da sonraki ilk tarihidir, 12:00;
// kısa ayda ayın son günü (AccountsShared acctNextDate: kart son ödeme günü,
// kredi taksit günü). Gün 1'den küçükse 1 sayılır.
func (c Clock) NextDateForDay(day int) time.Time {
	today := c.Today()
	if day < 1 {
		day = 1
	}
	for offset := 0; offset < 3; offset++ {
		start := c.AddMonths(offset, c.StartOfMonth(today))
		y, m, _ := start.Date()
		d := day
		if last := daysIn(y, m); d > last {
			d = last
		}
		date := c.Date(y, m, d, 12, 0)
		if !c.StartOfDay(date).Before(today) {
			return date
		}
	}
	return c.AddMonths(1, today)
}

// StatementDate ayın hesap kesim günüdür, 12:00; gün ayın son gününü aşarsa
// son güne çekilir (PlanSupport.statementDate).
func (c Clock) StatementDate(day int, month time.Time) time.Time {
	start := c.StartOfMonth(month)
	y, m, _ := start.Date()
	if day < 1 {
		day = 1
	}
	if last := daysIn(y, m); day > last {
		day = last
	}
	return c.Date(y, m, day, 12, 0)
}

// StatementMonth kartla yapılan harcamanın gireceği ekstrenin ayıdır
// (AddTransactionView.statementLabel, "Eki ekstresinde"): gün ≤ kesim günü ise
// kesim bu ay, değilse gelecek ay; ekstre kesimden sonraki aydır.
func (c Clock) StatementMonth(date time.Time, statementDay int) time.Time {
	start := c.StartOfMonth(date)
	cut := start
	if c.Day(date) > statementDay {
		cut = c.AddMonths(1, start)
	}
	return c.AddMonths(1, cut)
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
