package calc

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// DemoFixed Türkiye örnek setinin sabit serileridir (iOS MockData): Nisan–
// Ağustos 2026 geçmişi (spec/mock-data.json "history"), Ağustos kategori
// harcamaları ve Ağustos'un günlük birikimli harcaması (34.200 × (gün/31)^0,9,
// tam sayıya yuvarlanmış; değerler Swift'in ürettiğiyle birebir, testte
// denetlenir). Örnek görünümü (spec/mock-view.json) üretirken Book.Fixed'e
// verilir; gerçek kullanıcıda kullanılmaz. DemoFixedFor("tr", clk) ile aynıdır.
func DemoFixed(clk Clock) *Fixed { return demoSets["tr"].fixed(clk) }

// DemoFixedFor örnek setin sabit serileridir: "tr" (spec/mock-data.json), "us"
// (spec/mock-data.us.json) ve "ca" (spec/mock-data.ca.json); bilinmeyen set
// için nil. Saat setin saat dilimindedir (ayların başı o takvimle kurulur).
//
// ABD ve Kanada setlerinde birikimli seri aynı eğridir (Ağustos gideri ×
// (gün/31)^0,9), kuruşa yuvarlanır; son gün Ağustos giderinin kendisidir.
// Bütçe önerisinin ortalaması bu setlerde yoktur: öneri adımı (SuggestionStep,
// 500) TL'ye göredir ve dolar tutarlarında anlamsız bir öneri üretirdi.
func DemoFixedFor(market string, clk Clock) *Fixed {
	s, ok := demoSets[market]
	if !ok {
		return nil
	}
	return s.fixed(clk)
}

// demoMonth örnek setin geçmiş ayı (mock-data "history").
type demoMonth struct {
	month                     time.Month
	income, expense, netWorth decimal.Decimal
}

// demoSet bir örnek setin sabit serileri.
type demoSet struct {
	// history Nisan–Ağustos 2026.
	history []demoMonth
	// lastMonth Ağustos'un kategori harcamaları (toplamı Ağustos gideri).
	lastMonth []CategoryAmount
	// cumulative Ağustos'un günlük birikimli harcaması (31 gün).
	cumulative []decimal.Decimal
	// averages bütçe önerisinin kategori ortalamaları.
	averages []CategoryAverage
	// previous tekrarlayan ödemenin önceki tutarı, RecurringKey(başlık) → tutar.
	previous map[string]decimal.Decimal
}

// fixed seriyi setin takvimiyle kurar; dönen değer paylaşılmaz (dilimler ve harita kopyadır).
func (s demoSet) fixed(clk Clock) *Fixed {
	month := func(m time.Month) time.Time { return clk.StartOfMonth(clk.Date(2026, m, 1, 12, 0)) }
	f := &Fixed{
		LastMonthByCategory: append([]CategoryAmount(nil), s.lastMonth...),
		CategoryAverages:    append([]CategoryAverage(nil), s.averages...),
	}
	if s.previous != nil {
		f.RecurringPreviousAmounts = map[string]decimal.Decimal{}
		for k, v := range s.previous {
			f.RecurringPreviousAmounts[k] = v
		}
	}
	for _, h := range s.history {
		start := month(h.month)
		f.History = append(f.History, MonthSummary{Month: start, Key: clk.MonthKey(start), Income: h.income, Expense: h.expense, NetWorth: h.netWorth})
	}
	for _, v := range s.cumulative {
		f.LastMonthCumulative = append(f.LastMonthCumulative, Canonical(v))
	}
	return f
}

var demoSets = map[string]demoSet{
	"tr": {
		history: []demoMonth{
			{time.April, "40000.00", "34600.00", "15200.00"},
			{time.May, "40000.00", "33900.00", "17050.00"},
			{time.June, "41200.00", "35300.00", "18900.00"},
			{time.July, "42500.00", "36100.00", "20400.00"},
			{time.August, "42500.00", "34200.00", "22160.00"},
		},
		lastMonth: []CategoryAmount{
			{CategoryHome, "12500.00"}, {CategoryMarket, "4784.00"}, {CategoryShopping, "3600.00"},
			{CategoryFood, "3320.00"}, {CategoryOther, "3056.00"}, {CategoryBills, "3050.00"},
			{CategoryTransport, "1610.00"}, {CategoryEntertainment, "1380.00"}, {CategoryHealth, "900.00"},
		},
		cumulative: []decimal.Decimal{"1555", "2902", "4180", "5416", "6620", "7801", "8962", "10106", "11236", "12354", "13460",
			"14557", "15644", "16723", "17794", "18859", "19916", "20967", "22013", "23053", "24088", "25118", "26143", "27164",
			"28180", "29193", "30201", "31206", "32208", "33205", "34200"},
		// PlanBudgetSection: yeme-içmede son 3 ayın ortalaması 3.240 ₺ (öneri 3.500 ₺).
		averages: []CategoryAverage{{Category: CategoryFood, Months: 3, Average: "3240.00"}},
		// RecurringView: video aboneliği önceki fiyatı 199,99 ₺ (bu ay 229,99 ₺).
		previous: map[string]decimal.Decimal{"video aboneliği": "199.99"},
	},
	// ABD (USD, America/New_York): Temmuz'da üç maaş (iki haftalık ödeme).
	"us": {
		history: []demoMonth{
			{time.April, "6292.40", "4312.85", "17840.00"},
			{time.May, "6292.40", "4187.30", "18950.00"},
			{time.June, "6292.40", "4405.66", "20110.00"},
			{time.July, "9438.60", "4538.12", "22070.00"},
			{time.August, "6292.40", "4378.90", "22630.00"},
		},
		lastMonth: []CategoryAmount{
			{CategoryHome, "2150.00"}, {CategoryMarket, "548.20"}, {CategoryFood, "512.35"},
			{CategoryShopping, "312.47"}, {CategoryBills, "279.88"}, {CategoryTransport, "268.40"},
			{CategoryOther, "125.00"}, {CategoryEntertainment, "98.60"}, {CategoryHealth, "84.00"},
		},
		cumulative: []decimal.Decimal{"199.13", "371.59", "535.24", "693.42", "847.64", "998.79", "1147.43", "1293.96", "1438.66",
			"1581.76", "1723.43", "1863.81", "2003.03", "2141.19", "2278.36", "2414.61", "2550.02", "2684.63", "2818.50",
			"2951.66", "3084.16", "3216.03", "3347.30", "3478.00", "3608.16", "3737.80", "3866.94", "3995.60", "4123.80",
			"4251.56", "4378.90"},
		// Netflix Standard: 15,49 $ → 17,99 $.
		previous: map[string]decimal.Decimal{"netflix": "15.49"},
	},
	// Kanada (CAD, America/Toronto): Temmuz'da üç maaş (iki haftalık ödeme).
	"ca": {
		history: []demoMonth{
			{time.April, "5092.60", "3612.40", "5920.00"},
			{time.May, "5092.60", "3548.95", "6850.00"},
			{time.June, "5092.60", "3690.10", "7780.00"},
			{time.July, "7638.90", "3745.80", "9040.00"},
			{time.August, "5092.60", "3652.18", "9450.00"},
		},
		lastMonth: []CategoryAmount{
			{CategoryHome, "1850.00"}, {CategoryMarket, "512.30"}, {CategoryFood, "336.85"},
			{CategoryBills, "276.63"}, {CategoryTransport, "231.40"}, {CategoryShopping, "208.51"},
			{CategoryOther, "90.00"}, {CategoryEntertainment, "74.50"}, {CategoryHealth, "71.99"},
		},
		cumulative: []decimal.Decimal{"166.08", "309.92", "446.41", "578.34", "706.97", "833.03", "957.01", "1079.21", "1199.90",
			"1319.25", "1437.41", "1554.50", "1670.61", "1785.84", "1900.24", "2013.88", "2126.82", "2239.09", "2350.74",
			"2461.80", "2572.31", "2682.30", "2791.78", "2900.79", "3009.35", "3117.47", "3225.18", "3332.49", "3439.42",
			"3545.98", "3652.18"},
		// Netflix Standard: 16,49 $ → 18,99 $.
		previous: map[string]decimal.Decimal{"netflix": "16.49"},
	},
}
