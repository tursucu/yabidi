package tr

import (
	"fmt"
	"strconv"
	"time"
)

var monthNames = [...]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}

var monthShort = [...]string{"Oca", "Şub", "Mar", "Nis", "May", "Haz", "Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara"}

// Pazar = 0 (time.Weekday sırası).
var weekdayNames = [...]string{"Pazar", "Pazartesi", "Salı", "Çarşamba", "Perşembe", "Cuma", "Cumartesi"}

var weekdayShort = [...]string{"Paz", "Pzt", "Sal", "Çar", "Per", "Cum", "Cmt"}

func local(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		return t
	}
	return t.In(loc)
}

// Day ayın günü (Fmt.day): "26".
func Day(t time.Time, loc *time.Location) string { return strconv.Itoa(local(t, loc).Day()) }

// DayMonth gün ve kısa ay (Fmt.dayMonth): "26 Eyl".
func DayMonth(t time.Time, loc *time.Location) string {
	t = local(t, loc)
	return strconv.Itoa(t.Day()) + " " + monthShort[t.Month()-1]
}

// DayMonthYear (Fmt.dayMonthYear): "26 Eyl 2026".
func DayMonthYear(t time.Time, loc *time.Location) string {
	t = local(t, loc)
	return DayMonth(t, nil) + " " + strconv.Itoa(t.Year())
}

// MonthName ayın adı (Fmt.monthName): "Eylül".
func MonthName(t time.Time, loc *time.Location) string { return monthNames[local(t, loc).Month()-1] }

// MonthShort kısa ay (Fmt.monthShort): "Eyl".
func MonthShort(t time.Time, loc *time.Location) string { return monthShort[local(t, loc).Month()-1] }

// MonthYear (Fmt.monthYear): "Mayıs 2027".
func MonthYear(t time.Time, loc *time.Location) string {
	t = local(t, loc)
	return monthNames[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// MonthYearShort (Fmt.monthYearShort): "Haz 2027".
func MonthYearShort(t time.Time, loc *time.Location) string {
	t = local(t, loc)
	return monthShort[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// Weekday gün adı (Fmt.weekday): "Cumartesi".
func Weekday(t time.Time, loc *time.Location) string { return weekdayNames[local(t, loc).Weekday()] }

// WeekdayShort kısa gün adı (Fmt.weekdayShort): "Cmt".
func WeekdayShort(t time.Time, loc *time.Location) string {
	return weekdayShort[local(t, loc).Weekday()]
}

// Time saat (Fmt.time): "14:32".
func Time(t time.Time, loc *time.Location) string {
	t = local(t, loc)
	return fmt.Sprintf("%02d:%02d", t.Hour(), t.Minute())
}

// DayHeader liste gün başlığı (Fmt.dayHeader): "Bugün", "Dün", "24 Eyl, Perşembe".
// today bugünün herhangi bir anıdır; günler loc'a göre karşılaştırılır.
func DayHeader(t, today time.Time, loc *time.Location) string {
	t, today = local(t, loc), local(today, loc)
	y, m, d := t.Date()
	ty, tm, td := today.Date()
	if y == ty && m == tm && d == td {
		return "Bugün"
	}
	yy, ym, yd := time.Date(ty, tm, td-1, 12, 0, 0, 0, time.UTC).Date()
	if y == yy && m == ym && d == yd {
		return "Dün"
	}
	return DayMonth(t, nil) + ", " + Weekday(t, nil)
}
