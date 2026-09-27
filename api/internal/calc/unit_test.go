package calc

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

func ptr[T any](v T) *T { return &v }

// Swift WireFormatTests (MockDataTests.swift) karşılığı.
func TestWireFormat(t *testing.T) {
	for in, want := range map[decimal.Decimal]string{
		"8742.3": "8742.30", "17080": "17080.00", "0": "0.00", "-640": "-640.00", "4.25": "4.25", "3.195": "3.195",
		"0.1": "0.10", "12345678901234567890.123456789": "12345678901234567890.12345679", "-0.000000001": "0.00",
		"1748.46": "1748.46", "-0": "0.00", "0.000000005": "0.00000001",
	} {
		if got := Canonical(in); string(got) != want {
			t.Errorf("Canonical(%s) = %s, beklenen %s", in, got, want)
		}
	}
	if got := Quo("1", "3", 8); got != "0.33333333" {
		t.Errorf("1/3 = %s", got)
	}
	if got := Canonical(wire(quo(fromInt(200), fromInt(3)))); got != "66.66666667" {
		t.Errorf("200/3 = %s", got)
	}
	// Swift bölmesi kesilir (38–39 basamak), yuvarlanmaz.
	for _, c := range [][3]string{{"2", "3", "0.66666666666666666666666666666666666666"}, {"1", "4", "0.25"},
		{"200", "3", "66.666666666666666666666666666666666666"}, {"10639.60", "42500.00", "0.250343529411764705882352941176470588235"}} {
		q := swiftQuo(num(decimal.Decimal(c[0])), num(decimal.Decimal(c[1])))
		q.Reduce(q)
		if got := q.Text('f'); got != c[2] {
			t.Errorf("%s/%s = %s, beklenen %s", c[0], c[1], got, c[2])
		}
	}
	for _, c := range []struct {
		in    decimal.Decimal
		scale int
		want  string
	}{{"2.5", 0, "3.00"}, {"-2.5", 0, "-3.00"}, {"0.125", 2, "0.13"}, {"-0.125", 2, "-0.13"}, {"1234.5", -2, "1200.00"}} {
		if got := Round(c.in, c.scale); string(got) != c.want {
			t.Errorf("Round(%s, %d) = %s, beklenen %s", c.in, c.scale, got, c.want)
		}
	}
	if Cmp("8742.3", "8742.30") != 0 || Sign("-0.01") != -1 || Sign("0.00") != 0 {
		t.Error("Cmp/Sign")
	}
	if Percent("2460", "3000") != 82 || Percent("1720", "1500") != 115 || Percent("145", "200") != 73 || Percent("1", "0") != 0 {
		t.Error("Percent")
	}
	if got := RoundUpToStep("3240", "500"); got != "3500.00" {
		t.Errorf("RoundUpToStep %s", got)
	}
	if got := RoundUpToStep("1720", "250"); got != "1750.00" {
		t.Errorf("RoundUpToStep 250 %s", got)
	}
	if got := RoundUpToStep("1500", "500"); got != "1500.00" {
		t.Errorf("RoundUpToStep tam %s", got)
	}
	if got := Num("abc"); got.Sign() != 0 {
		t.Errorf("geçersiz metin 0 olmalı")
	}
}

// Num testler için num'u dışa açar.
var Num = num

func TestClockRules(t *testing.T) {
	clk := refClock()
	loc := clk.Location()
	// acctNextDate: bugün dahil ilk; kısa ayda son gün, 12:00.
	for day, want := range map[int]string{26: "2026-09-26", 25: "2026-10-25", 31: "2026-09-30", 1: "2026-10-01", 30: "2026-09-30", 0: "2026-10-01"} {
		got := clk.NextDateForDay(day)
		if got.Format("2006-01-02") != want || got.Hour() != 12 {
			t.Errorf("NextDateForDay(%d) = %v, beklenen %s", day, got, want)
		}
	}
	feb := NewClock(time.Date(2027, 2, 20, 9, 0, 0, 0, loc), loc)
	if got := feb.NextDateForDay(31).Format("2006-01-02"); got != "2027-02-28" {
		t.Errorf("Şubat 31 → %s", got)
	}
	if got := clk.StatementDate(31, clk.Date(2026, 2, 10, 0, 0)).Format(timeISO); got != "2026-02-28T12:00:00+03:00" {
		t.Errorf("StatementDate %s", got)
	}
	// Ekstre ayı: gün ≤ kesim günü → bu ayın kesimi, ekstre gelecek ay.
	for _, c := range []struct {
		day, statement int
		want           string
	}{{24, 30, "2026-10"}, {30, 30, "2026-10"}, {26, 25, "2026-11"}, {1, 1, "2026-10"}} {
		got := clk.MonthKey(clk.StatementMonth(clk.Date(2026, 9, c.day, 12, 0), c.statement))
		if got != c.want {
			t.Errorf("StatementMonth(%d, %d) = %s, beklenen %s", c.day, c.statement, got, c.want)
		}
	}
	if got := clk.WeekStart(clk.Now()).Format("2006-01-02"); got != "2026-09-21" {
		t.Errorf("WeekStart %s", got)
	}
	if m, err := clk.ParseMonth("2026-02"); err != nil || clk.MonthKey(m) != "2026-02" || clk.DaysInMonth(m) != 28 {
		t.Errorf("ParseMonth %v %v", m, err)
	}
	if _, err := clk.ParseMonth("2026/02"); err == nil {
		t.Error("ParseMonth geçersiz")
	}
	if DaysLeftInMonth(clk) != 4 || DaysLeftInMonth(NewClock(time.Date(2026, 9, 30, 23, 0, 0, 0, loc), loc)) != 0 {
		t.Error("DaysLeftInMonth")
	}
	if !PaymentDate(clk.Date(2026, 9, 26, 0, 0), clk).Equal(clk.Now()) ||
		PaymentDate(clk.Date(2026, 9, 20, 8, 0), clk).Hour() != 12 {
		t.Error("PaymentDate")
	}
	if NewClock(refNow, nil).Location() != Istanbul() || LoadLocation("Yok/Böyle") != Istanbul() {
		t.Error("varsayılan saat dilimi")
	}
}

func TestCurrencies(t *testing.T) {
	rates := NewRates(map[string]decimal.Decimal{"USD": "46.20", "EUR": "50.10"})
	accounts := []store.Account{
		{ID: "TRY", Kind: AccountBank, Balance: "1000.00", Currency: "TRY"},
		{ID: "USD", Kind: AccountBank, Balance: "100.00", Currency: "USD"},
		{ID: "CHF", Kind: AccountBank, Balance: "50.00", Currency: "CHF"},
		{ID: "CARD", Kind: AccountCreditCard, Balance: "10.00", Currency: "EUR"},
	}
	nw := NetWorthOf(accounts, rates)
	if nw.Assets != "5620.00" || nw.Liabilities != "501.00" || nw.Net != "5119.00" || !reflect.DeepEqual([]string(nw.MissingRates), []string{"CHF"}) {
		t.Errorf("net değer %+v", nw)
	}
	// Kayıtlı approxTRY önce gelir; kur yoksa hareket sayılmaz.
	clk := refClock()
	day := clk.Date(2026, 9, 10, 12, 0)
	txs := []store.Transaction{
		{ID: "a", Kind: KindExpense, Category: CategoryFood, Amount: "10.00", Currency: "USD", ApproxTRY: ptr(decimal.Decimal("470.00")), Date: day},
		{ID: "b", Kind: KindExpense, Category: CategoryFood, Amount: "10.00", Currency: "EUR", Date: day},
		{ID: "c", Kind: KindExpense, Category: CategoryFood, Amount: "10.00", Currency: "JPY", Date: day},
		{ID: "d", Kind: KindIncome, Category: CategoryIncome, Amount: "100.00", Date: day},
	}
	f := MonthFlowsOf(txs, day, clk, rates)
	if f.Expense != "971.00" || f.Income != "100.00" || !reflect.DeepEqual([]string(f.MissingRates), []string{"JPY"}) {
		t.Errorf("ay %+v", f)
	}
	if v, ok := ApproxTRY("12.34", "USD", rates); !ok || v != "570.11" {
		t.Errorf("approxTRY %s %v", v, ok)
	}
	if _, ok := ApproxTRY("12.34", "TRY", rates); ok {
		t.Error("TRY'de approxTRY olmaz")
	}
	if v, ok := rates.Convert("100", "USD", "EUR"); !ok || v != "92.22" {
		t.Errorf("USD→EUR %s", v)
	}
	// Bakiye: aynı birim aynen; TRY hesapta approxTRY; kur yoksa hata ve değişiklik yok.
	card := store.Account{ID: "K", Kind: AccountCreditCard, Balance: "0.00", Currency: "TRY"}
	usd := store.Account{ID: "U", Kind: AccountBank, Balance: "100.00", Currency: "USD"}
	changed, err := AddTransaction([]store.Account{card, usd}, withAccount(txs[0], "K"), rates)
	if err != nil || len(changed) != 1 || changed[0].Balance != "470.00" {
		t.Errorf("kart %v %v", changed, err)
	}
	changed, err = AddTransaction([]store.Account{card, usd}, withAccount(txs[0], "U"), rates)
	if err != nil || changed[0].Balance != "90.00" {
		t.Errorf("USD hesap %v %v", changed, err)
	}
	var missing *MissingRateError
	if _, err := AddTransaction([]store.Account{card}, withAccount(txs[2], "K"), rates); !errors.As(err, &missing) || missing.From != "JPY" {
		t.Errorf("kur hatası %v", err)
	}
	if v, ok := EffectAmount(withAccount(txs[1], "K"), card, rates); !ok || v != "501.00" {
		t.Errorf("EffectAmount %s %v", v, ok)
	}
	if v, _ := PhoneRates().ToBase("1", "USD"); v != "46.20" || CurrencyOf("") != "TRY" || CurrencyOf("usd") != "USD" {
		t.Error("kurlar")
	}
}

// TestBaseCurrency toplamlar kurların tabanında (profile.baseCurrency): tabanla
// aynı birimdeki tutara kur gerekmez, diğerleri TRY üzerinden çapraz kurla
// çevrilir; approxTRY yalnızca TRY tabanında kullanılır; nil ve TRY taban
// bugünkü sonucu verir.
func TestBaseCurrency(t *testing.T) {
	var none Rates
	if none.Base() != "TRY" || PhoneRates().Base() != "TRY" || none.In("usd").Base() != "USD" || none.In("").Base() != "TRY" {
		t.Error("taban")
	}
	phone := PhoneRates()
	usd := phone.In("USD")
	if phone.Base() != "TRY" {
		t.Error("In alıcıyı değiştirmemeli")
	}
	accounts := []store.Account{
		{ID: "USD", Kind: AccountBank, Balance: "100.00", Currency: "USD"},
		{ID: "TRY", Kind: AccountBank, Balance: "4620.00", Currency: "TRY"},
		{ID: "EUR", Kind: AccountBank, Balance: "10.00", Currency: "EUR"},
		{ID: "CARD", Kind: AccountCreditCard, Balance: "25.50", Currency: "USD"},
	}
	// 10 EUR = 10 × 50,10 / 46,20 = 10,84 $.
	if nw := NetWorthOf(accounts, usd); nw.Assets != "210.84" || nw.Liabilities != "25.50" || nw.Net != "185.34" || len(nw.MissingRates) > 0 {
		t.Errorf("USD net değer %+v", nw)
	}
	// Aynı hesaplar TRY tabanda bugünkü gibi.
	if nw := NetWorthOf(accounts, nil); nw.Assets != "9741.00" || nw.Liabilities != "1178.10" {
		t.Errorf("TRY net değer %+v", nw)
	}
	clk := refClock()
	day := clk.Date(2026, 9, 10, 12, 0)
	txs := []store.Transaction{
		{ID: "a", Kind: KindExpense, Category: CategoryFood, Amount: "12.50", Currency: "USD", ApproxTRY: ptr(decimal.Decimal("600.00")), Date: day},
		{ID: "b", Kind: KindExpense, Category: CategoryFood, Amount: "462.00", Currency: "TRY", Date: day},
		{ID: "c", Kind: KindIncome, Category: CategoryIncome, Amount: "2500.00", Currency: "USD", Date: day},
	}
	// USD tabanda approxTRY kullanılmaz: 12,50 + 462 / 46,20 = 22,50 $.
	if f := MonthFlowsOf(txs, day, clk, usd); f.Expense != "22.50" || f.Income != "2500.00" || f.Net != "2477.50" {
		t.Errorf("USD ay %+v", f)
	}
	// TRY tabanda kayıtlı approxTRY önce gelir.
	if f := MonthFlowsOf(txs, day, clk, nil); f.Expense != "1062.00" || f.Income != "115500.00" {
		t.Errorf("TRY ay %+v", f)
	}
	// Tablo tabanı içermiyorsa yalnızca tabanla aynı birimdeki tutarlar toplanır.
	gbp := phone.In("GBP")
	gbpTxs := []store.Transaction{
		{ID: "a", Kind: KindExpense, Category: CategoryFood, Amount: "8.40", Currency: "GBP", Date: day},
		{ID: "b", Kind: KindExpense, Category: CategoryFood, Amount: "10.00", Currency: "USD", Date: day},
	}
	if f := MonthFlowsOf(gbpTxs, day, clk, gbp); f.Expense != "8.40" || !reflect.DeepEqual([]string(f.MissingRates), []string{"USD"}) {
		t.Errorf("GBP ay %+v", f)
	}
	// CAD tabloda (yaklaşık 33,48): 8,40 CAD + 10 $ × 46,20 / 33,48 (13,80) = 22,20 CAD.
	cadTxs := []store.Transaction{
		{ID: "a", Kind: KindExpense, Category: CategoryFood, Amount: "8.40", Currency: "CAD", Date: day},
		{ID: "b", Kind: KindExpense, Category: CategoryFood, Amount: "10.00", Currency: "USD", Date: day},
	}
	if f := MonthFlowsOf(cadTxs, day, clk, phone.In("CAD")); f.Expense != "22.20" || len(f.MissingRates) != 0 {
		t.Errorf("CAD ay %+v", f)
	}
	// 10 CA$ = 10 × 33,48 / 46,20 = 7,25 $.
	if v, ok := usd.Convert("10", "CAD", "USD"); !ok || v != "7.25" {
		t.Errorf("CAD→USD %s %v", v, ok)
	}
	// Bölmenin yeni parçaları ve borç ödemesi tabanın biriminde (nil kurlarda TRY).
	orig := store.Transaction{ID: "S", Kind: KindExpense, Category: CategoryFood, Amount: "30.00", Currency: "USD", Date: day}
	parts := []SplitPart{{CategoryFood, "10.00"}, {CategoryMarket, "20.00"}}
	if s, err := SplitTransaction(nil, orig, parts, func() string { return "S2" }, usd); err != nil || len(s.Added) != 1 || s.Added[0].Currency != "USD" {
		t.Errorf("USD bölme %+v %v", s, err)
	}
	if s, _ := SplitTransaction(nil, orig, parts, func() string { return "S2" }, nil); s.Added[0].Currency != "TRY" {
		t.Errorf("TRY bölme %+v", s)
	}
	if p := DebtPaymentTransaction(store.Account{ID: "D", Name: "Chase"}, "5.00", nil, day, "P", "cad"); p.Currency != "CAD" || p.Title != "" {
		t.Errorf("borç ödemesi %+v", p)
	}
	// Önizleme: taban birimi çevrilmez; diğerinde taban karşılığı ve 1 birimin taban karşılığı.
	if p := PreviewTransaction(TransactionPreviewInput{Kind: KindExpense, Amount: "40.00", Currency: "USD", Installments: 1}, clk, usd); p.ApproxTRY != nil || p.FXRate != nil {
		t.Errorf("USD önizleme %+v", p)
	}
	p := PreviewTransaction(TransactionPreviewInput{Kind: KindExpense, Amount: "40.00", Currency: "EUR", Installments: 1}, clk, usd)
	if p.ApproxTRY == nil || *p.ApproxTRY != "43.38" || p.FXRate == nil || *p.FXRate != "1.08441558" {
		t.Errorf("EUR önizleme %+v", p)
	}
	// approxTRY ve Convert tabandan bağımsız.
	if v, ok := ApproxTRY("12.34", "USD", usd); !ok || v != "570.11" {
		t.Errorf("approxTRY %s %v", v, ok)
	}
	if v, ok := usd.Convert("100", "USD", "EUR"); !ok || v != "92.22" {
		t.Errorf("USD→EUR %s", v)
	}
	// Borç planı ve ay toplamı hesap defterinde aynı tabanla.
	state := store.FinanceState{Accounts: accounts, Transactions: txs}
	if o := NewBook(state, clk, usd).Overview(); o.NetWorth.Net != "185.34" || o.Flows.Expense != "22.50" || len(o.MissingRates) > 0 {
		t.Errorf("hesap defteri %+v %+v", o.NetWorth, o.Flows)
	}
}

func withAccount(tx store.Transaction, id string) store.Transaction {
	tx.AccountID = &id
	return tx
}

func TestTransactionRules(t *testing.T) {
	orig := store.Transaction{ID: "T", Amount: "100.00", Kind: KindExpense}
	for _, c := range []struct {
		parts []SplitPart
		err   error
	}{
		{[]SplitPart{{CategoryFood, "100"}}, ErrSplitParts},
		{[]SplitPart{{CategoryFood, "50"}, {CategoryHome, "0"}, {CategoryBills, "50"}}, ErrSplitAmount},
		{[]SplitPart{{CategoryFood, "50"}, {CategoryHome, "49.99"}}, ErrSplitTotal},
		{[]SplitPart{{CategoryFood, "50"}, {CategoryHome, "50.00"}}, nil},
	} {
		if err := ValidateSplit(orig, c.parts); !errors.Is(err, c.err) {
			t.Errorf("%v: %v, beklenen %v", c.parts, err, c.err)
		}
	}
	if InstallmentAmount("1000", 3) != "333.33" || InstallmentAmount("100", 1) != "100.00" || InstallmentAmount("2499.78", 6) != "416.63" {
		t.Error("InstallmentAmount")
	}
	if TransactionCategory(KindIncome, CategoryFood) != CategoryIncome || TransactionCategory(KindTransfer, "") != CategoryOther ||
		TransactionCategory(KindExpense, "") != CategoryOther {
		t.Error("TransactionCategory")
	}
	loan := store.Account{Name: "Kredi", Kind: AccountLoan}
	bank := store.Account{Name: "Birikim", Kind: AccountBank}
	for _, c := range [][2]string{
		{DefaultTransactionTitle(KindExpense, CategoryFood, nil), "Yeme-içme"},
		{DefaultTransactionTitle(KindIncome, "", nil), "Gelir"},
		{DefaultTransactionTitle(KindTransfer, "", &loan), "Kredi ödemesi"},
		{DefaultTransactionTitle(KindTransfer, "", &bank), "Birikim transferi"},
		{DefaultTransactionTitle(KindTransfer, "", nil), "Transfer"},
	} {
		if c[0] != c[1] {
			t.Errorf("başlık %q, beklenen %q", c[0], c[1])
		}
	}
	now := refNow
	d := DuplicateTransaction(store.Transaction{ID: "X", Title: "Kahve", Amount: "85", Kind: KindExpense, Source: "ai",
		IsRecurring: true, InstallmentTotal: ptr(3), ReceiptMatched: true, Currency: "TRY"}, "Y", now)
	if d.ID != "Y" || d.Source != "manual" || d.IsRecurring || d.InstallmentTotal != nil || d.ReceiptMatched || !d.Date.Equal(now) {
		t.Errorf("kopya %+v", d)
	}
}

func TestRecurringSync(t *testing.T) {
	clk := refClock()
	items := []store.RecurringPayment{{ID: "R1", Title: "Elektrik", Category: CategoryBills, Frequency: FrequencyMonthly}}
	tx := store.Transaction{ID: "T", Title: "Elektrik faturası", Kind: KindExpense, Category: CategoryBills, IsRecurring: true,
		Date: clk.Date(2026, 9, 26, 11, 5), Amount: "486.20"}
	if s := SyncRecurring(items, tx, nil, "", clk, "NEW"); s.Add != nil || s.RemoveID != "" {
		t.Errorf("eşleşen varken ekleme %+v", s)
	}
	fresh := tx
	fresh.Title = "Su"
	s := SyncRecurring(items, fresh, nil, "", clk, "NEW")
	if s.Add == nil || s.Add.ID != "NEW" || s.Add.Frequency != FrequencyMonthly || s.Add.NextDate.Format("2006-01-02") != "2026-10-26" {
		t.Errorf("yeni seri %+v", s.Add)
	}
	off := tx
	off.IsRecurring = false
	if s := SyncRecurring(items, off, &tx, "", clk, "NEW"); s.RemoveID != "R1" {
		t.Errorf("kaldırma %+v", s)
	}
	// Kısa başlık tam eşit olmalı; gelir/gider türü aynı olmalı.
	if RecurringMatches(store.RecurringPayment{Title: "Su", Category: CategoryBills}, store.Transaction{Title: "Sut", Kind: KindExpense, Category: CategoryBills}) {
		t.Error("kısa başlık")
	}
	if RecurringMatches(store.RecurringPayment{Title: "Maaş", IsIncome: true}, store.Transaction{Title: "Maaş", Kind: KindExpense}) {
		t.Error("tür")
	}
	if got := NextMonthlyDate(clk.Date(2026, 1, 31, 9, 0), clk).Format("2006-01-02"); got != "2026-09-28" {
		t.Errorf("NextMonthlyDate %s", got)
	}
	total := RecurringMonthlyTotal([]store.RecurringPayment{{Amount: "10", Frequency: "daily"}})
	if total != "0.00" {
		t.Errorf("bilinmeyen sıklık %s", total)
	}
}

// tryStep TRY'nin (uygulamanın bugünkü) adımları.
var tryStep = StepsFor("TRY", nil)

func TestBudgetEdges(t *testing.T) {
	if RescaleBudgets(nil, "1000", tryStep) == nil {
		t.Error("bütçe yoksa varsayılan dağılım")
	}
	budgets := []store.Budget{{Category: CategoryHome, Limit: "12500", IsFixed: true}, {Category: CategoryFood, Limit: "2500"}}
	if RescaleBudgets(budgets, "15000", tryStep) != nil || RescaleBudgets(budgets, "0", tryStep) != nil {
		t.Error("değişiklik yok beklenirdi")
	}
	got := RescaleBudgets(budgets, "20000", tryStep)
	if len(got) != 1 || got[0] != (BudgetLimit{CategoryFood, "7500.00"}) {
		t.Errorf("sabit korunur %+v", got)
	}
	got = RescaleBudgets(budgets, "10000", tryStep)
	if len(got) != 2 || got[0].Limit != "8330.00" || got[1].Limit != "1670.00" {
		t.Errorf("hepsi ölçeklenir %+v", got)
	}
	st := []BudgetStatus{{Category: "a", State: BudgetOver, Progress: 1.2}, {Category: "b", State: BudgetOver, Progress: 1.2},
		{Category: "c", State: BudgetWarning, Progress: 0.9}}
	if a := TopBudgetAlert(st); a.Over.Category != "a" || a.Warning.Category != "c" {
		t.Errorf("uyarı %+v", a)
	}
	if a := TopBudgetAlert(nil); a.Over != nil || a.Warning != nil {
		t.Error("boş uyarı")
	}
}

// OnbBudgetStep: son 3 ayın ortalaması 100'e yuvarlanır; hazır tutarlar 5.000 katları.
func TestBudgetStart(t *testing.T) {
	b := demoBook(t)
	s := b.BudgetStart()
	var presets []string
	for _, p := range s.Presets {
		presets = append(presets, string(p))
	}
	if s.AverageExpense == nil || *s.AverageExpense != "35200.00" || s.AverageMonths != 3 || s.SuggestedTotal != "37500.00" ||
		!reflect.DeepEqual(presets, []string{"30000.00", "35000.00", "37500.00"}) {
		t.Errorf("örnek %+v %v", s, presets)
	}
	empty := NewBook(store.FinanceState{}, refClock(), nil).BudgetStart()
	if empty.AverageExpense != nil || empty.SuggestedTotal != "0.00" || empty.Presets != nil {
		t.Errorf("boş %+v", empty)
	}
	small := NewBook(store.FinanceState{Budgets: []store.Budget{{Limit: "5000.49"}}}, refClock(), nil).BudgetStart()
	if small.SuggestedTotal != "5000.00" || len(small.Presets) != 1 || small.Presets[0] != "5000.00" {
		t.Errorf("küçük %+v", small)
	}
	// Tek ay: (34.249 / 1 / 100) yarım yukarı → 34.200; 34.250 → 34.300.
	st := store.FinanceState{Transactions: []store.Transaction{{Kind: KindExpense, Amount: "34250", Date: refClock().Date(2026, 8, 5, 12, 0)}}}
	if one := NewBook(st, refClock(), nil).BudgetStart(); one.AverageMonths != 1 || *one.AverageExpense != "34300.00" {
		t.Errorf("tek ay %+v", one)
	}
}

func TestNetWorthSnapshotLimit(t *testing.T) {
	clk := refClock()
	var snaps []store.NetWorthSnapshot
	for i := 0; i < 130; i++ {
		m := clk.AddMonths(-(i + 1), clk.CurrentMonth())
		snaps = append(snaps, store.NetWorthSnapshot{Month: clk.MonthKey(m), Value: decimal.Decimal(fmt.Sprint(i))})
	}
	out, changed := RecordNetWorthSnapshot(snaps, clk, "23397.7")
	if !changed || len(out) != NetWorthSnapshotLimit || out[len(out)-1] != (store.NetWorthSnapshot{Month: "2026-09", Value: "23397.70"}) {
		t.Errorf("son kayıt %+v (%d)", out[len(out)-1], len(out))
	}
	if out[0].Month >= out[1].Month {
		t.Error("sıralı değil")
	}
	if _, changed := RecordNetWorthSnapshot(out, clk, "23397.70"); changed {
		t.Error("aynı değer değişiklik sayıldı")
	}
}

func TestGoalAndDebtEdges(t *testing.T) {
	clk := refClock()
	g := store.Goal{Target: "100", Saved: "100", SavedThisMonth: "30", CompletedAt: ptr(refNow)}
	g = RemoveMoneyFromGoal(g, "40")
	if g.Saved != "60.00" || g.SavedThisMonth != "0.00" || g.CompletedAt != nil {
		t.Errorf("geri alma %+v", g)
	}
	p := PreviewGoal("12000", "0", ptr(clk.Date(2027, 3, 31, 12, 0)), clk)
	if p.Months == nil || *p.Months != 6 || p.MonthlyNeeded == nil || *p.MonthlyNeeded != "2000.00" {
		t.Errorf("hedef önizleme %+v", p)
	}
	if p := PreviewGoal("100", "0", nil, clk); p.Months != nil || p.MonthlyNeeded != nil {
		t.Error("tarihsiz önizleme")
	}
	debt := store.Account{ID: "D", Kind: AccountLoan, Balance: "1000"}
	src := store.Account{ID: "S", Kind: AccountBank, Balance: "500"}
	pp := PreviewPayment(debt, "600", &src)
	if pp.DebtRemaining != "400.00" || pp.ClosesDebt || *pp.SourceRemaining != "-100.00" || !pp.InsufficientFunds {
		t.Errorf("ödeme önizleme %+v", pp)
	}
	if pp := PreviewPayment(debt, "1000", nil); !pp.ClosesDebt || pp.DebtRemaining != "0.00" || pp.SourceRemaining != nil {
		t.Errorf("kapanış %+v", pp)
	}
	if MinimumPayment("-50", "20") != "0.00" || MinimumPayment("8742.30", "20") != "1748.46" {
		t.Error("asgari")
	}
	if got := OriginalBalanceAfterEdit(ptr(decimal.Decimal("12000")), "8742.30"); got != "12000.00" {
		t.Errorf("başlangıç %s", got)
	}
	if got := OriginalBalanceAfterEdit(nil, "8742.30"); got != "8742.30" {
		t.Errorf("başlangıç yok %s", got)
	}
	// Yetersiz bütçe: plan durur, fizibil değil.
	plan := SimulateDebtPlan([]DebtInput{{ID: "a", Balance: "1000", MonthlyRatePercent: "10", MinimumPayment: "200"}}, "50", "bilinmeyen")
	if plan.IsFeasible || plan.Months != 2 || plan.Strategy != Avalanche {
		t.Errorf("yetersiz plan %+v", plan)
	}
	if _, ok := plan.PayoffDate("a", clk); ok {
		t.Error("kapanmayan borcun tarihi olmaz")
	}
	tp := PreviewTransaction(TransactionPreviewInput{Kind: KindExpense, Amount: "1000", Account: &store.Account{Kind: AccountCreditCard, StatementDay: ptr(25)},
		Date: clk.Date(2026, 9, 26, 9, 0), Installments: 3, Currency: "USD"}, clk, nil)
	if tp.Installments != 3 || tp.InstallmentAmount != "333.33" || *tp.ApproxTRY != "15399.85" || *tp.FXRate != "46.20" || tp.StatementMonth != "2026-11" {
		t.Errorf("hareket önizleme %+v", tp)
	}
	tp = PreviewTransaction(TransactionPreviewInput{Kind: KindIncome, Amount: "", Account: &src, Installments: 6}, clk, nil)
	if tp.Installments != 1 || tp.InstallmentAmount != "0.00" || tp.ApproxTRY != nil || tp.StatementMonth != "" {
		t.Errorf("gelir önizleme %+v", tp)
	}
}
