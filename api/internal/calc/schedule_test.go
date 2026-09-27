package calc

import (
	"strconv"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

func day(clk Clock, y int, m time.Month, d, h int) time.Time { return clk.Date(y, m, d, h, 0) }

func pay(clk Clock, y int, m time.Month, d int, amount, after decimal.Decimal) SchedulePayment {
	return SchedulePayment{Date: day(clk, y, m, d, 12), Amount: amount, BalanceAfter: after}
}

// trMinimum Türkiye kuralıyla kartın asgari ödeme girdileri (limit yok: %20); pct verilirse o.
func trMinimum(pct *decimal.Decimal) CardMinimum {
	return CardMinimum{Percent: pct, Rule: MarketFor(CountryTR).Minimum}
}

func fmtSchedule(s DebtSchedule) string {
	out := ""
	if s.InstallmentsPaid != nil {
		out += "paid " + strconv.Itoa(*s.InstallmentsPaid) + " "
	}
	if s.NextPaymentDate != nil {
		out += "date " + s.NextPaymentDate.Format("2006-01-02 15:04") + " "
	} else {
		out += "date - "
	}
	if s.NextPaymentAmount != nil {
		out += "amount " + string(*s.NextPaymentAmount) + " "
	} else {
		out += "amount - "
	}
	if s.MinimumPayment != nil {
		out += "min " + string(*s.MinimumPayment)
	} else {
		out += "min -"
	}
	return out
}

func TestDueDateAt(t *testing.T) {
	clk := refClock()
	base := DebtSchedule{NextPaymentDate: ptr(day(clk, 2026, time.January, 31, 12))}
	for k, want := range map[int]string{-1: "2025-12-31", 0: "2026-01-31", 1: "2026-02-28", 2: "2026-03-31", 3: "2026-04-30", 13: "2027-02-28"} {
		if got := base.DueDateAt(k, clk).Format("2006-01-02"); got != want {
			t.Errorf("DueDateAt(%d) = %s, beklenen %s", k, got, want)
		}
	}
	// DueDay tabandaki günden farklı olabilir (form: son ödeme günü 5, taban 12 Eki).
	base = DebtSchedule{NextPaymentDate: ptr(day(clk, 2026, time.October, 12, 12)), DueDay: 31}
	if got := base.DueDateAt(1, clk).Format(timeISO); got != "2026-11-30T12:00:00+03:00" {
		t.Errorf("DueDay 31 → %s", got)
	}
	if got := (DebtSchedule{}).DueDateAt(1, clk); !got.IsZero() {
		t.Errorf("tarihsiz taban %v", got)
	}
}

func TestAdvanceDebtScheduleLoan(t *testing.T) {
	clk := refClock()
	total := 36
	base := DebtSchedule{InstallmentsPaid: ptr(18), NextPaymentDate: ptr(day(clk, 2026, time.October, 1, 12)),
		NextPaymentAmount: ptr(decimal.Decimal("2130.00")), MinimumPayment: ptr(decimal.Decimal("2130.00"))}
	cases := []struct {
		name     string
		payments []SchedulePayment
		balance  decimal.Decimal
		want     string
	}{
		{"ödeme yok", nil, "38200", "paid 18 date 2026-10-01 12:00 amount 2130.00 min 2130.00"},
		{"eksik ödeme ilerletmez", []SchedulePayment{pay(clk, 2026, time.September, 30, "1000.00", "37200")}, "37200",
			"paid 18 date 2026-10-01 12:00 amount 2130.00 min 2130.00"},
		{"taksit ödendi", []SchedulePayment{pay(clk, 2026, time.September, 30, "2130.00", "36070")}, "36070",
			"paid 19 date 2026-11-01 12:00 amount 2130.00 min 2130.00"},
		{"fazla ödeme de bir taksit", []SchedulePayment{pay(clk, 2026, time.September, 30, "5000.00", "33200")}, "33200",
			"paid 19 date 2026-11-01 12:00 amount 2130.00 min 2130.00"},
		{"iki taksit, sıra tarihe göre", []SchedulePayment{pay(clk, 2026, time.November, 1, "2130", "33940"),
			pay(clk, 2026, time.October, 1, "2130", "36070")}, "33940", "paid 20 date 2026-12-01 12:00 amount 2130.00 min 2130.00"},
		{"borç kapandı", []SchedulePayment{pay(clk, 2026, time.September, 30, "38200", "0")}, "0.00",
			"paid 19 date - amount - min 2130.00"},
	}
	for _, c := range cases {
		got := AdvanceDebtSchedule(AccountLoan, base, c.payments, c.balance, &total, trMinimum(nil), clk)
		if s := fmtSchedule(got); s != c.want {
			t.Errorf("%s: %s, beklenen %s", c.name, s, c.want)
		}
	}
	// Son taksit: ödenen ≥ toplam ise takvim boşalır (ödeme olmasa da).
	last := base
	last.InstallmentsPaid = ptr(35)
	got := AdvanceDebtSchedule(AccountLoan, last, []SchedulePayment{pay(clk, 2026, time.September, 30, "2130", "100")}, "100", &total, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "paid 36 date - amount - min 2130.00" {
		t.Errorf("son taksit: %s", s)
	}
	done := base
	done.InstallmentsPaid = ptr(36)
	if s := fmtSchedule(AdvanceDebtSchedule(AccountLoan, done, nil, "100", &total, trMinimum(nil), clk)); s != "paid 36 date - amount - min 2130.00" {
		t.Errorf("biten taksitler: %s", s)
	}
	// Taksit tutarı tabandaki asgari (taksit); yoksa o anki tutar.
	noMin := base
	noMin.MinimumPayment = nil
	noMin.NextPaymentAmount = ptr(decimal.Decimal("2500.00"))
	got = AdvanceDebtSchedule(AccountLoan, noMin, []SchedulePayment{pay(clk, 2026, time.September, 30, "2500", "35700")}, "35700", nil, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "paid 19 date 2026-11-01 12:00 amount 2500.00 min -" {
		t.Errorf("asgarisiz: %s", s)
	}
	// 31'inde taksit: kısa ayda ayın sonu, sonra yine 31.
	jan := DebtSchedule{InstallmentsPaid: ptr(0), NextPaymentDate: ptr(day(clk, 2026, time.January, 31, 9)),
		NextPaymentAmount: ptr(decimal.Decimal("1000")), MinimumPayment: ptr(decimal.Decimal("1000"))}
	got = AdvanceDebtSchedule(AccountLoan, jan, []SchedulePayment{pay(clk, 2026, time.January, 31, "1000", "9000")}, "9000", nil, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "paid 1 date 2026-02-28 09:00 amount 1000 min 1000" {
		t.Errorf("31 → Şubat: %s", s)
	}
	got = AdvanceDebtSchedule(AccountLoan, jan, []SchedulePayment{pay(clk, 2026, time.January, 31, "1000", "9000"),
		pay(clk, 2026, time.February, 28, "1000", "8000")}, "8000", nil, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "paid 2 date 2026-03-31 09:00 amount 1000 min 1000" {
		t.Errorf("31 → Mart: %s", s)
	}
	// Tarihi ya da tutarı olmayan taban ilerlemez; kapanmış kredide yine boşalır.
	noDate := base
	noDate.NextPaymentDate = nil
	if s := fmtSchedule(AdvanceDebtSchedule(AccountLoan, noDate, []SchedulePayment{pay(clk, 2026, time.September, 30, "2130", "0")}, "0", &total, trMinimum(nil), clk)); s != "paid 18 date - amount - min 2130.00" {
		t.Errorf("tarihsiz: %s", s)
	}
	noAmount := base
	noAmount.NextPaymentAmount = nil
	if s := fmtSchedule(AdvanceDebtSchedule(AccountLoan, noAmount, []SchedulePayment{pay(clk, 2026, time.September, 30, "2130", "36070")}, "36070", &total, trMinimum(nil), clk)); s != "paid 18 date 2026-10-01 12:00 amount - min 2130.00" {
		t.Errorf("tutarsız: %s", s)
	}
	// Diğer türlerde taban aynen.
	if got := AdvanceDebtSchedule(AccountPerson, base, []SchedulePayment{pay(clk, 2026, time.September, 30, "2130", "0")}, "0", &total, trMinimum(nil), clk); fmtSchedule(got) != fmtSchedule(base) {
		t.Errorf("kişi borcu değişti: %s", fmtSchedule(got))
	}
}

func TestAdvanceDebtScheduleCard(t *testing.T) {
	clk := refClock()
	pct := decimal.Decimal("25")
	base := DebtSchedule{NextPaymentDate: ptr(day(clk, 2026, time.October, 12, 12)),
		NextPaymentAmount: ptr(decimal.Decimal("2190.00")), MinimumPayment: ptr(decimal.Decimal("1748.46")), DueDay: 12}
	cases := []struct {
		name     string
		payments []SchedulePayment
		pct      *decimal.Decimal
		want     string
	}{
		{"dönem borcuna ulaşmadı", []SchedulePayment{pay(clk, 2026, time.September, 20, "1000", "7742.30")}, nil,
			"date 2026-10-12 12:00 amount 2190.00 min 1748.46"},
		{"iki ödemeyle dönem kapandı", []SchedulePayment{pay(clk, 2026, time.September, 20, "1000", "7742.30"),
			pay(clk, 2026, time.September, 25, "1190", "6552.30")}, nil,
			"date 2026-11-12 12:00 amount 6552.30 min 1310.46"},
		{"oran verilirse o", []SchedulePayment{pay(clk, 2026, time.September, 25, "2190", "6552.30")}, &pct,
			"date 2026-11-12 12:00 amount 6552.30 min 1638.08"},
		{"önceki son ödeme günü ve öncesi sayılmaz", []SchedulePayment{pay(clk, 2026, time.September, 12, "2190", "6552.30"),
			pay(clk, 2026, time.September, 1, "2190", "6552.30")}, nil,
			"date 2026-10-12 12:00 amount 2190.00 min 1748.46"},
		{"ertesi gün sayılır", []SchedulePayment{pay(clk, 2026, time.September, 13, "2190", "6552.30")}, nil,
			"date 2026-11-12 12:00 amount 6552.30 min 1310.46"},
		{"borç bitti: tutar boş, asgari 0", []SchedulePayment{pay(clk, 2026, time.September, 25, "8742.30", "0.00")}, nil,
			"date 2026-11-12 12:00 amount - min 0.00"},
		{"tutar boşalınca sonraki ödemeler ilerletmez", []SchedulePayment{pay(clk, 2026, time.September, 25, "8742.30", "0.00"),
			pay(clk, 2026, time.October, 20, "100", "-100")}, nil,
			"date 2026-11-12 12:00 amount - min 0.00"},
	}
	for _, c := range cases {
		got := AdvanceDebtSchedule(AccountCreditCard, base, c.payments, "0", nil, trMinimum(c.pct), clk)
		if s := fmtSchedule(got); s != c.want {
			t.Errorf("%s: %s, beklenen %s", c.name, s, c.want)
		}
	}
	// İlerleyen dönemde ödeme yeni dönemin içinde olmalı (bir önceki son ödeme günü = 12 Eki).
	got := AdvanceDebtSchedule(AccountCreditCard, base, []SchedulePayment{
		pay(clk, 2026, time.September, 25, "2190", "6552.30"),
		pay(clk, 2026, time.October, 5, "6552.30", "0"), // hâlâ eski döneme ait (12 Eki ve öncesi)
	}, "0", nil, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "date 2026-11-12 12:00 amount 6552.30 min 1310.46" {
		t.Errorf("yeni dönem: %s", s)
	}
	got = AdvanceDebtSchedule(AccountCreditCard, base, []SchedulePayment{
		pay(clk, 2026, time.September, 25, "2190", "6552.30"),
		pay(clk, 2026, time.October, 13, "6552.30", "1000"),
	}, "1000", nil, trMinimum(nil), clk)
	if s := fmtSchedule(got); s != "date 2026-12-12 12:00 amount 1000.00 min 200.00" {
		t.Errorf("iki dönem: %s", s)
	}
	// Kartta borç kapansa da takvim boşalmaz (kural yalnızca kredide).
	if s := fmtSchedule(AdvanceDebtSchedule(AccountCreditCard, base, nil, "0", nil, trMinimum(nil), clk)); s != "date 2026-10-12 12:00 amount 2190.00 min 1748.46" {
		t.Errorf("kapanmış kart: %s", s)
	}
}

func TestAdvanceRecurring(t *testing.T) {
	clk := refClock()
	at := func(m time.Month, d int) time.Time { return day(clk, 2026, m, d, 9) }
	cases := []struct {
		name      string
		frequency string
		base      time.Time
		paused    bool
		dates     []time.Time
		want      string
	}{
		{"eşleşme yok", FrequencyMonthly, at(time.October, 5), false, nil, "2026-10-05"},
		{"dönem içinde ödendi", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.September, 20)}, "2026-11-05"},
		{"önceki tarihin günü sayılmaz", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.September, 5)}, "2026-10-05"},
		{"tarih günü sayılır", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.October, 5)}, "2026-11-05"},
		{"sonraki tarihten sonrası sayılmaz", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.October, 6)}, "2026-10-05"},
		{"aynı dönemde iki hareket bir kez", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.September, 25), at(time.September, 20)}, "2026-11-05"},
		{"iki dönem", FrequencyMonthly, at(time.October, 5), false, []time.Time{at(time.October, 20), at(time.September, 20)}, "2026-12-05"},
		{"duraklatılmış", FrequencyMonthly, at(time.October, 5), true, []time.Time{at(time.September, 20)}, "2026-10-05"},
		{"haftalık", FrequencyWeekly, at(time.October, 1), false, []time.Time{at(time.September, 28)}, "2026-10-08"},
		{"haftalık dönem dışı", FrequencyWeekly, at(time.October, 1), false, []time.Time{at(time.September, 24)}, "2026-10-01"},
		{"yıllık", FrequencyYearly, day(clk, 2027, time.January, 15, 9), false, []time.Time{at(time.June, 1)}, "2028-01-15"},
		{"bilinmeyen sıklık", "daily", at(time.October, 5), false, []time.Time{at(time.October, 1)}, "2026-10-05"},
		{"ay sonu: 31 → 28 Şub → 31 Mar", FrequencyMonthly, day(clk, 2026, time.January, 31, 9), false,
			[]time.Time{day(clk, 2026, time.January, 20, 9), day(clk, 2026, time.February, 20, 9)}, "2026-03-31"},
	}
	for _, c := range cases {
		got := AdvanceRecurring(c.frequency, c.base, c.paused, c.dates, clk)
		if got.Format("2006-01-02") != c.want || got.Hour() != c.base.Hour() {
			t.Errorf("%s: %s, beklenen %s", c.name, got.Format(timeISO), c.want)
		}
	}
	if got := RecurringStep(FrequencyMonthly, day(clk, 2026, time.January, 31, 9), -1, clk).Format("2006-01-02"); got != "2025-12-31" {
		t.Errorf("RecurringStep(-1) %s", got)
	}
}
