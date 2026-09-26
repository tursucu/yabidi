package calc

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// DemoFixed örnek veri modunun sabit serileridir (iOS MockData): Nisan–Ağustos
// 2026 geçmişi (spec/mock-data.json "history"), Ağustos kategori harcamaları ve
// Ağustos'un günlük birikimli harcaması (34.200 × (gün/31)^0,9, tam sayıya
// yuvarlanmış; değerler Swift'in ürettiğiyle birebir, testte denetlenir).
// Örnek görünümü (spec/mock-view.json) üretirken Book.Fixed'e verilir; gerçek
// kullanıcıda kullanılmaz.
func DemoFixed(clk Clock) *Fixed {
	month := func(m time.Month) time.Time { return clk.StartOfMonth(clk.Date(2026, m, 1, 12, 0)) }
	history := []struct {
		m                         time.Month
		income, expense, netWorth decimal.Decimal
	}{
		{time.April, "40000.00", "34600.00", "15200.00"},
		{time.May, "40000.00", "33900.00", "17050.00"},
		{time.June, "41200.00", "35300.00", "18900.00"},
		{time.July, "42500.00", "36100.00", "20400.00"},
		{time.August, "42500.00", "34200.00", "22160.00"},
	}
	f := &Fixed{}
	for _, h := range history {
		start := month(h.m)
		f.History = append(f.History, MonthSummary{Month: start, Key: clk.MonthKey(start), Income: h.income, Expense: h.expense, NetWorth: h.netWorth})
	}
	f.LastMonthByCategory = []CategoryAmount{
		{CategoryHome, "12500.00"}, {CategoryMarket, "4784.00"}, {CategoryShopping, "3600.00"},
		{CategoryFood, "3320.00"}, {CategoryOther, "3056.00"}, {CategoryBills, "3050.00"},
		{CategoryTransport, "1610.00"}, {CategoryEntertainment, "1380.00"}, {CategoryHealth, "900.00"},
	}
	for _, v := range []string{"1555", "2902", "4180", "5416", "6620", "7801", "8962", "10106", "11236", "12354", "13460",
		"14557", "15644", "16723", "17794", "18859", "19916", "20967", "22013", "23053", "24088", "25118", "26143", "27164",
		"28180", "29193", "30201", "31206", "32208", "33205", "34200"} {
		f.LastMonthCumulative = append(f.LastMonthCumulative, Canonical(decimal.Decimal(v)))
	}
	// PlanBudgetSection: yeme-içmede son 3 ayın ortalaması 3.240 ₺ (öneri 3.500 ₺).
	f.CategoryAverages = []CategoryAverage{{Category: CategoryFood, Months: 3, Average: "3240.00"}}
	// RecurringView: video aboneliği önceki fiyatı 199,99 ₺ (bu ay 229,99 ₺).
	f.RecurringPreviousAmounts = map[string]decimal.Decimal{"video aboneliği": "199.99"}
	return f
}
