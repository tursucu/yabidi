package calc

import (
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Düzenli kurallar (docs/decisions/server-calculations.md, "Düzenli
// kurallar"): borç takvimi ödemeyle ilerler, tekrarlayan ödemenin sonraki
// tarihi eşleşen hareketle ilerler. İkisi de türetilir: saklanan bir taban
// ve ona henüz yansımamış hareketlerden hesaplanır; hareket silinince
// (geri alma) sonuç kendiliğinden geri döner.

// DebtSchedule kart ve kredinin ödeme takvimi: tabanı ya da ilerletilmiş hâli.
type DebtSchedule struct {
	InstallmentsPaid  *int
	NextPaymentDate   *time.Time
	NextPaymentAmount *decimal.Decimal
	MinimumPayment    *decimal.Decimal
	// DueDay son ödeme ya da taksit günü (1–31); 0 ise tabandaki tarihin günü.
	DueDay int
}

// SchedulePayment borca yapılan bir ödeme (borca gelen transfer).
type SchedulePayment struct {
	Date time.Time
	// Amount ödemenin hesabın para birimindeki karşılığı (EffectAmount ya da
	// yazıldığında saklanan etki).
	Amount decimal.Decimal
	// BalanceAfter hesabın ödemeden hemen sonraki bakiyesi.
	BalanceAfter decimal.Decimal
}

// DueDateAt takvim tabanından k ay sonraki son ödeme günü: tabandaki tarihe k
// ay eklenir, gün DueDay'dir (0 ise tabandaki günü) ve kısa ayda ayın son
// gününe çekilir; saat tabandaki gibi. Gün her ay yeniden kurulur: 31 Ocak
// tabanıyla 28 Şubat, sonra 31 Mart. NextPaymentDate nil ise sıfır zaman.
func (s DebtSchedule) DueDateAt(k int, clk Clock) time.Time {
	if s.NextPaymentDate == nil {
		return time.Time{}
	}
	first := clk.AddMonths(k, *s.NextPaymentDate)
	day := s.DueDay
	if day <= 0 {
		day = clk.Day(*s.NextPaymentDate)
	}
	y, m, _ := first.Date()
	if last := clk.DaysInMonth(first); day > last {
		day = last
	}
	hh, mm, ss := first.Clock()
	return time.Date(y, m, day, hh, mm, ss, first.Nanosecond(), first.Location())
}

// AdvanceDebtSchedule borç takvimini tabana yansımamış ödemelerle ilerletir
// (tarih sırasıyla; eşit tarihte verilen sıra). Yalnızca kart ve kredi;
// diğer türlerde taban aynen döner.
//   - Kredi: ödeme sıradaki taksit tutarına eşit ya da büyükse ödenen taksit
//     bir artar (taban + ilerleme), son ödeme günü bir ay ilerler (DueDateAt),
//     tutar tabandaki taksittir (MinimumPayment, yoksa o anki tutar). Borç
//     kapandıysa (balance ≤ 0) ya da taksitler bittiyse tarih ve tutar
//     boşalır; bu kural ödeme olmasa da uygulanır.
//   - Kart: yalnızca bir önceki son ödeme gününden sonraki (takvim günü)
//     ödemeler sayılır; daha öncekiler önceki döneme aittir. Dönemdeki
//     ödemeler dönem borcuna ulaşınca son ödeme günü bir ay ilerler, dönem
//     sıfırlanır, yeni dönem borcu ödemeden sonraki bakiyedir (0 ya da eksiyse
//     boş; sonraki ödemeler takvimi ilerletmez), asgari ödeme bakiye × oran /
//     100 (oran yoksa 20).
//
// Sonraki ödeme tarihi ya da tutarı boşsa ödemeler takvimi ilerletmez.
func AdvanceDebtSchedule(kind string, base DebtSchedule, payments []SchedulePayment, balance decimal.Decimal,
	installmentsTotal *int, minimumPaymentPercent *decimal.Decimal, clk Clock) DebtSchedule {
	if kind != AccountLoan && kind != AccountCreditCard {
		return base
	}
	s := base
	if s.NextPaymentDate != nil {
		ordered := append([]SchedulePayment(nil), payments...)
		sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Date.Before(ordered[j].Date) })
		k := 0
		cycle := zero()
		for _, p := range ordered {
			if s.NextPaymentAmount == nil {
				continue
			}
			if kind == AccountCreditCard && clk.DaysBetween(base.DueDateAt(k-1, clk), p.Date) <= 0 {
				continue // önceki döneme ait
			}
			amount := num(p.Amount)
			switch kind {
			case AccountLoan:
				if amount.Cmp(num(*s.NextPaymentAmount)) < 0 {
					continue
				}
				k++
				paid := k
				if base.InstallmentsPaid != nil {
					paid += *base.InstallmentsPaid
				}
				installment := s.NextPaymentAmount
				if base.MinimumPayment != nil {
					installment = base.MinimumPayment
				}
				s.InstallmentsPaid, s.NextPaymentAmount = &paid, installment
			case AccountCreditCard:
				cycle = add(cycle, amount)
				if cycle.Cmp(num(*s.NextPaymentAmount)) < 0 {
					continue
				}
				k++
				cycle = zero()
				after := Canonical(p.BalanceAfter)
				s.NextPaymentAmount = nil
				if Sign(after) > 0 {
					s.NextPaymentAmount = &after
				}
				percent := decimal.Decimal(DefaultMinimumPaymentPercent)
				if minimumPaymentPercent != nil {
					percent = *minimumPaymentPercent
				}
				mp := MinimumPayment(after, percent)
				s.MinimumPayment = &mp
			}
			next := base.DueDateAt(k, clk)
			s.NextPaymentDate = &next
		}
	}
	if kind == AccountLoan {
		done := installmentsTotal != nil && s.InstallmentsPaid != nil && *s.InstallmentsPaid >= *installmentsTotal
		if Sign(balance) <= 0 || done {
			s.NextPaymentDate, s.NextPaymentAmount = nil, nil
		}
	}
	return s
}

// RecurringStep tekrarlayan ödemenin tabandan k dönem sonrası: haftalık 7k
// gün, iki haftalık 14k gün, ayda iki kez k yarım ay (SemimonthlyDays), aylık
// k ay, yıllık 12k ay (her zaman tabandan; kısa ayda ayın sonu, saat
// korunur). k = 0 tabanın kendisidir. Bilinmeyen sıklıkta taban.
func RecurringStep(frequency string, base time.Time, k int, clk Clock) time.Time {
	switch frequency {
	case FrequencyWeekly:
		return clk.AddDays(7*k, base)
	case FrequencyBiweekly:
		return clk.AddDays(14*k, base)
	case FrequencySemimonthly:
		return semimonthlyStep(base, k, clk)
	case FrequencyMonthly:
		return clk.AddMonths(k, base)
	case FrequencyYearly:
		return clk.AddMonths(12*k, base)
	}
	return base
}

// SemimonthlyDays ayda iki kez tekrarlayan serinin günleri, tabanın (sonraki
// tarihin) gününden: seri her ay D ve D + 15. gündedir.
//   - Gün 1–15 ise D o gündür: 1 → 1 ve 16, 11 → 11 ve 26.
//   - Gün 16–31 ise D = gün − 15: 20 → 5 ve 20, 29 → 14 ve 29.
//   - Ayın son günü (Şubat'ta 28 ya da 29 dahil) D = 15 sayılır.
//
// D = 15'in eşi her zaman ayın son günüdür: ABD'de yaygın "15'i ve ay sonu"
// bordrosu (15, 30 ya da 31 → 15 ve 30, 31 ya da Şubat'ın son günü).
// Diğerlerinde D + 15 ayı aşarsa (yalnızca Şubat) ayın son günü alınır. İkinci
// dönüş tabanın ayın ikinci yarısında olup olmadığıdır (taban D + 15 günü).
func SemimonthlyDays(base time.Time, clk Clock) (d int, second bool) {
	y, m, day := base.In(clk.loc).Date()
	switch {
	case day <= 15:
		return day, false
	case day == daysIn(y, m):
		return 15, true
	}
	return day - 15, true
}

// semimonthlyStep tabandan k yarım ay sonrası (SemimonthlyDays): ilk yarıda D,
// ikinci yarıda D + 15 (D = 15'te ayın son günü), ay kısaysa son güne
// çekilir; saat korunur. Günler her adımda tabandan yeniden kurulur, kısa ayda
// çekilen gün sonraki ayları kaydırmaz.
func semimonthlyStep(base time.Time, k int, clk Clock) time.Time {
	if k == 0 {
		return base
	}
	t := base.In(clk.loc)
	y, m, _ := t.Date()
	d, second := SemimonthlyDays(t, clk)
	half := 0
	if second {
		half = 1
	}
	index := (y*12+int(m)-1)*2 + half + k
	months := floorDiv(index, 2)
	year, month := floorDiv(months, 12), time.Month(months-floorDiv(months, 12)*12+1)
	last := daysIn(year, month)
	day := d
	if index-months*2 == 1 {
		day = d + 15
		if d == 15 {
			day = last
		}
	}
	if day > last {
		day = last
	}
	hh, mm, ss := t.Clock()
	return time.Date(year, month, day, hh, mm, ss, t.Nanosecond(), clk.loc)
}

// AdvanceRecurring tekrarlayan ödemenin sonraki tarihi: tabana yansımamış
// eşleşen hareketlerin (RecurringMatches) tarihleri, eskiden yeniye; tarihi o
// anki dönemin içinde olan (önceki tarihten sonra, sonraki tarih dahil, takvim
// günüyle) her hareket bir dönem ilerletir. Duraklatılmış seri ilerlemez.
func AdvanceRecurring(frequency string, base time.Time, paused bool, dates []time.Time, clk Clock) time.Time {
	if paused {
		return base
	}
	ordered := append([]time.Time(nil), dates...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Before(ordered[j]) })
	k := 0
	for _, d := range ordered {
		if clk.DaysBetween(RecurringStep(frequency, base, k-1, clk), d) > 0 &&
			clk.DaysBetween(d, RecurringStep(frequency, base, k, clk)) >= 0 {
			k++
		}
	}
	return RecurringStep(frequency, base, k, clk)
}
