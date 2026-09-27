package calc

import (
	"sort"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Ekranların hesapları: harcama dağılımı, bütçe önerisi, hesap istatistikleri
// ve grupları, tekrarlayan ödeme durumu, borç durumu ve borçlar görünümü,
// önizlemeler.

// --- Harcama ---

// CategorySpend bir gider kategorisinin ayki tutarı ve önceki ayla karşılaştırması.
type CategorySpend struct {
	Category string
	Amount   decimal.Decimal
	// Previous önceki ayın gideri (örnek modda sabit geçen ay).
	Previous decimal.Decimal
	// Change (Amount − Previous) / Previous; önceki ay 0 ise nil.
	Change *float64
	// Share ayın toplam giderindeki payı (0…1); gider yoksa 0.
	Share float64
}

// Spending ayın 10 gider kategorisi, ExpenseCategories sırasıyla, sıfırlar
// dahil (Özet içgörüsü, asistan kartları). Bu ayda örnek modun sabit geçen ayı
// kullanılır.
func (b *Book) Spending(month time.Time) []CategorySpend {
	clk, rates, txs := b.Clock, b.Rates, b.State.Transactions
	month = clk.StartOfMonth(month)
	current, _ := expenseSums(TransactionsInMonth(txs, month, clk), rates)
	var previous map[string]*apd.Decimal
	if b.Fixed != nil && month.Equal(clk.CurrentMonth()) {
		previous = map[string]*apd.Decimal{}
		for _, c := range b.Fixed.LastMonthByCategory {
			previous[c.Category] = num(c.Amount)
		}
	} else {
		previous, _ = expenseSums(TransactionsInMonth(txs, clk.AddMonths(-1, month), clk), rates)
	}
	total := num(MonthFlowsOf(txs, month, clk, rates).Expense)
	out := make([]CategorySpend, 0, 10)
	for _, c := range ExpenseCategories() {
		cur, prev := zero(), zero()
		if v, ok := current[c]; ok {
			cur = v
		}
		if v, ok := previous[c]; ok {
			prev = v
		}
		s := CategorySpend{Category: c, Amount: wire(cur), Previous: wire(prev), Share: ratio(cur, total)}
		if prev.Sign() > 0 {
			v := toFloat(quo(sub(cur, prev), prev))
			s.Change = &v
		}
		out = append(out, s)
	}
	return out
}

// --- Bütçe önerisi ---

// BudgetSuggestion sabit olmayan bir bütçe için öneri.
type BudgetSuggestion struct {
	Category string
	// Months ortalamaya giren ay sayısı (1–3).
	Months         int
	Average        decimal.Decimal
	Limit          decimal.Decimal
	SuggestedLimit decimal.Decimal
}

// BudgetSuggestion asistanın bütçe önerisi (PlanBudgetSection): sabit olmayan
// her bütçe için son 3 ayın (ilk hareketin ayından öncesi sayılmaz) kategori
// gideri ortalaması öneri adımının (Steps.Suggestion: TRY 500, USD ve CAD 50)
// katına yukarı yuvarlanır; limit bundan düşükse adaydır. En çok aşan (öneri −
// limit) seçilir, eşitse bütçe sırası. Önceki ay yoksa nil. Örnek modda
// ortalamalar sabittir (yeme-içme 3.240 ₺).
func (b *Book) BudgetSuggestion() *BudgetSuggestion {
	averages := b.categoryAverages()
	var best *BudgetSuggestion
	var bestGap *apd.Decimal
	step := StepsFor(b.Rates.Base(), b.Rates).Suggestion
	for _, bud := range b.State.Budgets {
		if bud.IsFixed {
			continue
		}
		avg, ok := averages[bud.Category]
		if !ok {
			continue
		}
		suggested := num(RoundUpToStep(avg.Average, step))
		limit := num(bud.Limit)
		if limit.Cmp(suggested) >= 0 {
			continue
		}
		if gap := sub(suggested, limit); best == nil || gap.Cmp(bestGap) > 0 {
			bestGap = gap
			best = &BudgetSuggestion{Category: bud.Category, Months: avg.Months, Average: avg.Average,
				Limit: wire(limit), SuggestedLimit: wire(suggested)}
		}
	}
	return best
}

func (b *Book) categoryAverages() map[string]CategoryAverage {
	out := map[string]CategoryAverage{}
	if b.Fixed != nil {
		for _, a := range b.Fixed.CategoryAverages {
			out[a.Category] = a
		}
		return out
	}
	clk := b.Clock
	first, ok := firstTransactionMonth(b.State.Transactions, clk)
	if !ok {
		return out
	}
	var months []time.Time
	for back := 3; back >= 1; back-- {
		if m := clk.AddMonths(-back, clk.CurrentMonth()); !m.Before(first) {
			months = append(months, m)
		}
	}
	if len(months) == 0 {
		return out
	}
	totals := map[string]*apd.Decimal{}
	for _, m := range months {
		sums, _ := expenseSums(TransactionsInMonth(b.State.Transactions, m, clk), b.Rates)
		for k, v := range sums {
			if cur, ok := totals[k]; ok {
				totals[k] = add(cur, v)
			} else {
				totals[k] = v
			}
		}
	}
	for k, v := range totals {
		out[k] = CategoryAverage{Category: k, Months: len(months), Average: wire(roundTo(quo(v, fromInt(int64(len(months)))), 2))}
	}
	return out
}

// BudgetStart kurulumdaki bütçe adımının rakamları (OnbBudgetStep, OnboardingFlow.seed).
type BudgetStart struct {
	// AverageExpense geçmişin son en çok 3 ayının ortalama gideri, ortalama
	// adımına (Steps.Average: TRY 100, USD ve CAD 10) yarım yukarı yuvarlanmış;
	// geçmiş yoksa nil.
	AverageExpense *decimal.Decimal
	// AverageMonths ortalamaya giren ay sayısı (0–3).
	AverageMonths int
	// SuggestedTotal bütçe limitlerinin toplamı, tam liraya yuvarlanmış (başlangıç değeri).
	SuggestedTotal decimal.Decimal
	// Presets hazır tutarlar: önerinin altındaki iki hazır tutar adımı katı
	// (Steps.Preset: TRY 5.000, USD ve CAD 500) ve önerinin kendisi, artan,
	// tekil, pozitif; öneri 0 ise boş.
	Presets []decimal.Decimal
}

// BudgetStart kurulumdaki bütçe adımı (örnek modda sabit geçmişle): 35.200 ₺
// ortalama (3 ay), öneri 37.500 ₺, hazır tutarlar 30.000 · 35.000 · 37.500.
// Adımlar taban para birimindendir (StepsFor).
func (b *Book) BudgetStart() BudgetStart {
	var s BudgetStart
	steps := StepsFor(b.Rates.Base(), b.Rates)
	history := b.History()
	if len(history) > 3 {
		history = history[len(history)-3:]
	}
	if len(history) > 0 {
		sum := zero()
		for _, h := range history {
			sum = add(sum, num(h.Expense))
		}
		unit := num(steps.Average)
		avg := wire(mul(roundTo(quo(quo(sum, fromInt(int64(len(history)))), unit), 0), unit))
		s.AverageExpense, s.AverageMonths = &avg, len(history)
	}
	total := zero()
	for _, bud := range b.State.Budgets {
		total = add(total, num(bud.Limit))
	}
	rounded := roundTo(total, 0)
	s.SuggestedTotal = wire(rounded)
	suggested, err := rounded.Int64()
	preset, err2 := num(steps.Preset).Int64()
	if err != nil || err2 != nil || suggested <= 0 || preset <= 0 {
		return s
	}
	below := (suggested - 1) / preset * preset
	seen := map[int64]bool{}
	var values []int64
	for _, v := range []int64{below - preset, below, suggested} {
		if v > 0 && !seen[v] {
			seen[v] = true
			values = append(values, v)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	for _, v := range values {
		s.Presets = append(s.Presets, wire(fromInt(v)))
	}
	return s
}

// --- Hesaplar ---

// InvestmentMonthStart yatırımın ay başı değeri: bakiye / (1 + yüzde / 100),
// kuruşa yuvarlanır (AccountDetailView.monthStartValue; bölen Swift'teki gibi
// Double'dan ondalığa çevrilir). Yüzde yoksa ya da ≤ −100 ise false.
func InvestmentMonthStart(balance decimal.Decimal, pct *float64) (decimal.Decimal, bool) {
	if pct == nil || *pct <= -100 {
		return "", false
	}
	return wire(roundTo(quo(num(balance), decimalFromDouble(1+*pct/100)), 2)), true
}

// InvestmentChangePercent yatırım değeri güncellenince bu ayki değişim
// yüzdesi: (değer / ay başı − 1) × 100. Ay başı ≤ 0 ise false.
func InvestmentChangePercent(value, base decimal.Decimal) (float64, bool) {
	b := num(base)
	if b.Sign() <= 0 {
		return 0, false
	}
	return toFloat(sub(quo(num(value), b), fromInt(1))) * 100, true
}

// InvestmentPercentAfterUpdate değer güncellemesinden sonra monthChangePercent
// (AccountDetailView.apply): ay başı değeri (yüzde yoksa bugünkü bakiye) > 0
// ise yeni yüzde, değilse eski yüzde aynen kalır.
func InvestmentPercentAfterUpdate(a store.Account, value decimal.Decimal) *float64 {
	base, ok := InvestmentMonthStart(a.Balance, a.MonthChangePercent)
	if !ok {
		base = a.Balance
	}
	if p, ok := InvestmentChangePercent(value, base); ok {
		return &p
	}
	return a.MonthChangePercent
}

// AccountFlow hesabın ayki giren ve çıkan tutarı (AccountDetailView.monthFlow):
// giren = gelir + gelen transfer, çıkan = gider + giden transfer; hesabın
// para biriminde (EffectAmount), kuru bilinmeyen hareket sayılmaz.
func AccountFlow(txs []store.Transaction, account store.Account, month time.Time, clk Clock, rates Rates) (in, out decimal.Decimal) {
	i, o := zero(), zero()
	for _, tx := range TransactionsInMonth(txs, month, clk) {
		v, ok := EffectAmount(tx, account, rates)
		if !ok {
			continue
		}
		switch tx.Kind {
		case KindIncome:
			if idEq(tx.AccountID, account.ID) {
				i = add(i, num(v))
			}
		case KindExpense:
			if idEq(tx.AccountID, account.ID) {
				o = add(o, num(v))
			}
		case KindTransfer:
			if idEq(tx.ToAccountID, account.ID) {
				i = add(i, num(v))
			}
			if idEq(tx.AccountID, account.ID) {
				o = add(o, num(v))
			}
		}
	}
	return wire(i), wire(o)
}

// AccountStat hesap başına rakamlar.
type AccountStat struct {
	AccountID string
	// MonthIn ve MonthOut bu ayın akışı (AccountFlow).
	MonthIn  decimal.Decimal
	MonthOut decimal.Decimal
	// MonthStartValue ve MonthChange yatırımda, yüzde varsa: ay başı değeri ve
	// bakiye − ay başı.
	MonthStartValue *decimal.Decimal
	MonthChange     *decimal.Decimal
	// DueDaysLeft borçta nextPaymentDate'e kalan gün (geçtiyse eksi).
	DueDaysLeft *int
	// DueTone borçta 30 günlük pencereyle ton; kapandıysa ya da tarih yoksa nil.
	DueTone *DueTone
	// AssetShare arşivsiz varlık hesabının varlıklar toplamındaki payı (TRY; 0…1).
	AssetShare *float64
}

// AccountStats bütün hesaplar için (arşivdekiler dahil, hesap sırasıyla).
func (b *Book) AccountStats() []AccountStat {
	clk, rates := b.Clock, b.Rates
	assets, _, _ := netWorthParts(b.State.Accounts, rates)
	out := make([]AccountStat, 0, len(b.State.Accounts))
	for _, a := range b.State.Accounts {
		s := AccountStat{AccountID: a.ID}
		s.MonthIn, s.MonthOut = AccountFlow(b.State.Transactions, a, clk.CurrentMonth(), clk, rates)
		if a.Kind == AccountInvestment {
			if start, ok := InvestmentMonthStart(a.Balance, a.MonthChangePercent); ok {
				change := Sub(a.Balance, start)
				s.MonthStartValue, s.MonthChange = &start, &change
			}
		}
		if IsLiability(a.Kind) && a.NextPaymentDate != nil {
			d := DueDaysLeft(*a.NextPaymentDate, clk)
			s.DueDaysLeft = &d
			if num(a.Balance).Sign() > 0 {
				t := DueToneFor(d, DebtWindow)
				s.DueTone = &t
			}
		}
		if !a.IsArchived && !IsLiability(a.Kind) {
			share := 0.0
			if v, ok := rates.toBase(num(a.Balance), a.Currency); ok {
				share = ratio(v, assets)
			}
			s.AssetShare = &share
		}
		out = append(out, s)
	}
	return out
}

// AccountGroup Hesaplar ekranında bir grup (AccountsView.groups).
type AccountGroup struct {
	// Kind grubun ilk türü (kimlik): bank, cash, investment, creditCard, person.
	Kind  string
	Kinds []string
	// AccountIDs hesap sırasıyla.
	AccountIDs []string
	// Total bakiyeler toplamı (TRY; borçta kalan borç).
	Total       decimal.Decimal
	IsLiability bool
}

// AccountGroups arşivsiz hesapların grupları: banka, nakit, yatırım, kart ve
// kredi, kişi; boş grup yoktur.
func AccountGroups(accounts []store.Account, rates Rates) []AccountGroup {
	order := [][]string{{AccountBank}, {AccountCash}, {AccountInvestment}, {AccountCreditCard, AccountLoan}, {AccountPerson}}
	var out []AccountGroup
	for _, kinds := range order {
		g := AccountGroup{Kind: kinds[0], Kinds: kinds, IsLiability: IsLiability(kinds[0])}
		total := zero()
		for _, a := range ActiveAccounts(accounts) {
			if !contains(kinds, a.Kind) {
				continue
			}
			g.AccountIDs = append(g.AccountIDs, a.ID)
			if v, ok := rates.toBase(num(a.Balance), a.Currency); ok {
				total = add(total, v)
			}
		}
		if len(g.AccountIDs) == 0 {
			continue
		}
		g.Total = wire(total)
		out = append(out, g)
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// --- Tekrarlayan ---

// RecurringState tekrarlayan ödemenin bu ayki durumu.
type RecurringState string

// Tekrarlayan durumları.
const (
	RecurringPaidState     RecurringState = "paid"
	RecurringUpcomingState RecurringState = "upcoming"
	RecurringPausedState   RecurringState = "paused"
)

// PriceChange tekrarlayan ödemenin tutarındaki artış.
type PriceChange struct {
	Previous         decimal.Decimal
	New              decimal.Decimal
	Difference       decimal.Decimal
	YearlyDifference decimal.Decimal
}

// RecurringStatus bir tekrarlayan ödemenin durumu.
type RecurringStatus struct {
	RecurringID string
	State       RecurringState
	// PaidTransactionID bu ay eşleşen en son hareket; yoksa boş.
	PaidTransactionID string
	// DaysLeft nextDate'e kalan gün (geçtiyse eksi); DueTone 7 günlük pencereyle.
	DaysLeft    int
	DueTone     DueTone
	PriceChange *PriceChange
}

// RecurringStatuses tekrarlayan ödemelerin durumu, liste sırasıyla. Fiyat
// artışı: bu ay eşleşen hareketin tutarı, geçen ay eşleşen son hareketten (örnek
// modda sabit önceki tutardan) büyükse; fark × 12 yıllık fark.
func (b *Book) RecurringStatuses() []RecurringStatus {
	clk := b.Clock
	month := clk.CurrentMonth()
	inMonth := TransactionsInMonth(b.State.Transactions, month, clk)
	lastMonth := TransactionsInMonth(b.State.Transactions, clk.AddMonths(-1, month), clk)
	var out []RecurringStatus
	for _, r := range b.State.Recurring {
		days := DueDaysLeft(r.NextDate, clk)
		s := RecurringStatus{RecurringID: r.ID, State: RecurringUpcomingState, DaysLeft: days, DueTone: DueToneFor(days, SoonWindow)}
		paid, isPaid := LatestRecurringTransaction(r, inMonth, nil, clk)
		switch {
		case r.IsPaused:
			s.State = RecurringPausedState
		case isPaid:
			s.State = RecurringPaidState
		}
		if isPaid {
			s.PaidTransactionID = paid.ID
			var previous *apd.Decimal
			if b.Fixed != nil {
				if v, ok := b.Fixed.RecurringPreviousAmounts[RecurringKey(r.Title)]; ok {
					previous = num(v)
				}
			}
			if previous == nil {
				if tx, ok := LatestRecurringTransaction(r, lastMonth, nil, clk); ok {
					previous = num(tx.Amount)
				}
			}
			if cur := num(paid.Amount); previous != nil && cur.Cmp(previous) > 0 {
				diff := sub(cur, previous)
				s.PriceChange = &PriceChange{Previous: wire(previous), New: wire(cur), Difference: wire(diff),
					YearlyDifference: wire(mul(diff, fromInt(12)))}
			}
		}
		out = append(out, s)
	}
	return out
}

// --- Borçlar ---

// Installment kredinin sıradaki taksidi.
type Installment struct {
	// Number taksit numarası (ödenen + 1 + k).
	Number int
	// Date taksit günü (00:00).
	Date     time.Time
	Amount   decimal.Decimal
	DaysLeft int
}

// CardStatement kartın bu ayki ekstresi.
type CardStatement struct {
	// CutDate bu ayın kesim günü (00:00; kısa ayda ayın son günü).
	CutDate time.Time
	// IsCut kesim günü geçti mi (kesim günü bugünse henüz kesilmedi).
	IsCut bool
	// Amount kesildiyse sonraki ödeme tutarı (yoksa bakiye), açık dönemde bakiye; en az 0.
	Amount decimal.Decimal
}

// DebtStatus bir borç hesabının rakamları (DebtDetailView, PlanDebtsSection, PaidOffView).
type DebtStatus struct {
	AccountID string
	IsClosed  bool
	// Owed max(bakiye, 0).
	Owed decimal.Decimal
	// PaidRatio başlangıç borcuna göre ödenen (0…1); başlangıç yoksa ya da ≤ 0 ise nil.
	PaidRatio *float64
	// CardUtilization kartta min(1, borç / limit); CardAvailable max(limit − borç, 0). Limit yoksa nil.
	CardUtilization *float64
	CardAvailable   *decimal.Decimal
	MonthlyInterest decimal.Decimal
	// InstallmentsLeft kredide max(toplam − ödenen, 0).
	InstallmentsLeft *int
	DueDaysLeft      *int
	// DueTone 30 günlük pencereyle; kapandıysa ya da tarih yoksa nil.
	DueTone *DueTone
	// PlannedThisMonth kayıtlı planın ilk ayında bu borca ödenecek; yoksa 0.
	PlannedThisMonth decimal.Decimal
	PayoffMonth      *int
	PayoffDate       *time.Time
	// Order kayıtlı plandaki kapanış sırası (1'den).
	Order *int
	// NextInstallments kredide sıradaki en çok 6 taksit; kapandıysa boş.
	NextInstallments []Installment
	// Statement kartta kesim günü varsa bu ayın ekstresi.
	Statement *CardStatement
	// LastPaymentAmount bu borca gelen son transfer (liste sırasıyla son).
	LastPaymentAmount *decimal.Decimal
	// ClosedAmount kapandıysa kapanan tutar: max(bakiye + son ödeme, 0).
	ClosedAmount *decimal.Decimal
}

// DebtStatusOf borcun rakamları; plan kayıtlı yöntem ve bütçeyle simülasyondur.
func DebtStatusOf(a store.Account, plan DebtPlan, txs []store.Transaction, clk Clock) DebtStatus {
	balance := num(a.Balance)
	owed := maxNum(balance, zero())
	s := DebtStatus{
		AccountID: a.ID, IsClosed: balance.Sign() <= 0, Owed: wire(owed),
		MonthlyInterest: MonthlyInterest(a), PlannedThisMonth: "0.00",
	}
	if a.OriginalBalance != nil {
		if orig := num(*a.OriginalBalance); orig.Sign() > 0 {
			p := toFloat(quo(sub(orig, owed), orig))
			if p < 0 {
				p = 0
			}
			if p > 1 {
				p = 1
			}
			s.PaidRatio = &p
		}
	}
	if a.Kind == AccountCreditCard && a.CardLimit != nil {
		if limit := num(*a.CardLimit); limit.Sign() > 0 {
			u := toFloat(quo(owed, limit))
			if u > 1 {
				u = 1
			}
			avail := wire(maxNum(sub(limit, owed), zero()))
			s.CardUtilization, s.CardAvailable = &u, &avail
		}
	}
	if a.Kind == AccountLoan && a.InstallmentsTotal != nil {
		paid := 0
		if a.InstallmentsPaid != nil {
			paid = *a.InstallmentsPaid
		}
		left := *a.InstallmentsTotal - paid
		if left < 0 {
			left = 0
		}
		s.InstallmentsLeft = &left
		if !s.IsClosed {
			amount := zero()
			switch {
			case a.NextPaymentAmount != nil:
				amount = num(*a.NextPaymentAmount)
			case a.MinimumPayment != nil:
				amount = num(*a.MinimumPayment)
			}
			start := clk.Today()
			if a.NextPaymentDate != nil {
				start = *a.NextPaymentDate
			}
			for k := 0; k < left && k < 6; k++ {
				date := clk.AddMonths(k, start)
				s.NextInstallments = append(s.NextInstallments, Installment{
					Number: paid + 1 + k, Date: clk.StartOfDay(date), Amount: wire(amount), DaysLeft: DueDaysLeft(date, clk),
				})
			}
		}
	}
	if a.NextPaymentDate != nil {
		d := DueDaysLeft(*a.NextPaymentDate, clk)
		s.DueDaysLeft = &d
		if !s.IsClosed {
			t := DueToneFor(d, DebtWindow)
			s.DueTone = &t
		}
	}
	if v, ok := plan.FirstMonthPayments[a.ID]; ok {
		s.PlannedThisMonth = v
	}
	if m, ok := plan.PayoffMonth[a.ID]; ok {
		d, _ := plan.PayoffDate(a.ID, clk)
		s.PayoffMonth, s.PayoffDate = &m, &d
	}
	for i, id := range plan.Order {
		if sameID(id, a.ID) {
			n := i + 1
			s.Order = &n
		}
	}
	if a.Kind == AccountCreditCard && a.StatementDay != nil {
		cut := clk.StatementDate(*a.StatementDay, clk.CurrentMonth())
		isCut := cut.Before(clk.Today())
		amount := balance
		if isCut && a.NextPaymentAmount != nil {
			amount = num(*a.NextPaymentAmount)
		}
		s.Statement = &CardStatement{CutDate: clk.StartOfDay(cut), IsCut: isCut, Amount: wire(maxNum(amount, zero()))}
	}
	for i := len(txs) - 1; i >= 0; i-- {
		if idEq(txs[i].ToAccountID, a.ID) {
			v := Canonical(txs[i].Amount)
			s.LastPaymentAmount = &v
			break
		}
	}
	if s.IsClosed && s.LastPaymentAmount != nil {
		v := wire(maxNum(add(balance, num(*s.LastPaymentAmount)), zero()))
		s.ClosedAmount = &v
	}
	return s
}

// DebtsOverview Borçlar ekranının rakamları.
type DebtsOverview struct {
	// Items önce kayıtlı plandaki sırayla açık ve arşivsiz borçlar, sonra
	// kalan açıklar, sonra kapananlar, en sonda arşivdekiler.
	Items            []DebtStatus
	LiabilitiesTotal decimal.Decimal
	OriginalTotal    decimal.Decimal
	PaidRatio        float64
	// MinimumTotal plana giren borçların asgari ödemeleri toplamı.
	MinimumTotal decimal.Decimal
	// BudgetMin, BudgetMax, BudgetStep aylık borç bütçesi seçicisi.
	BudgetMin  decimal.Decimal
	BudgetMax  decimal.Decimal
	BudgetStep decimal.Decimal
	// ClosedCount arşivsiz, kapanmış borç sayısı.
	ClosedCount int
	// PlanLocked ücretsiz planda plana birden çok borç giriyor (limits.go): Plan, Avalanche ve Snowball
	// hesaplanmaz (sıfır değer), borçlarda plan alanları boştur, açık borçlar hesap sırasıyladır.
	PlanLocked bool
	// Plan kayıtlı yöntem ve bütçeyle; Avalanche ve Snowball aynı bütçeyle.
	Plan      DebtPlan
	Avalanche DebtPlan
	Snowball  DebtPlan
	// InterestDifference Snowball − Avalanche toplam faizi.
	InterestDifference decimal.Decimal
	// QuickWinAccountID kartopunda çığdan önce kapanan ilk borç ("hızlı kazanım"); yoksa boş.
	QuickWinAccountID string
}

// Debts borçlar görünümü (profildeki yöntem ve aylık bütçeyle). Plan Premium kapısındaysa (DebtPlanLocked)
// simülasyon çalışmaz; borç listesi ve toplamlar yine hesaplanır.
func (b *Book) Debts() DebtsOverview {
	clk, rates, st := b.Clock, b.Rates, b.State
	inputs := b.DebtInputs()
	budget := st.Profile.DebtMonthlyBudget
	o := DebtsOverview{PlanLocked: b.FreePlan && DebtPlanNeedsPremium(inputs), InterestDifference: "0.00"}
	if !o.PlanLocked {
		o.Plan = SimulateDebtPlan(inputs, budget, PayoffStrategy(st.Profile.DebtStrategy))
		o.Avalanche = SimulateDebtPlan(inputs, budget, Avalanche)
		o.Snowball = SimulateDebtPlan(inputs, budget, Snowball)
		o.InterestDifference = Sub(o.Snowball.TotalInterest, o.Avalanche.TotalInterest)
	}
	_, liabilities, _ := netWorthParts(st.Accounts, rates)
	o.LiabilitiesTotal = wire(liabilities)
	o.OriginalTotal = DebtOriginalTotal(st.Accounts, rates)
	o.PaidRatio = DebtPaidRatio(st.Accounts, rates)
	o.MinimumTotal = MinimumPaymentTotal(inputs)
	o.BudgetMin, o.BudgetMax, o.BudgetStep = DebtBudgetRange(inputs, StepsFor(rates.Base(), rates))
	for _, id := range o.Snowball.Order {
		s := o.Snowball.PayoffMonth[id]
		if a, ok := o.Avalanche.PayoffMonth[id]; !ok || s < a {
			o.QuickWinAccountID = id
			break
		}
	}
	var open, closed, archived []store.Account
	for _, a := range st.Accounts {
		switch {
		case !IsLiability(a.Kind):
		case a.IsArchived:
			archived = append(archived, a)
		case num(a.Balance).Sign() <= 0:
			closed = append(closed, a)
			o.ClosedCount++
		default:
			open = append(open, a)
		}
	}
	rank := map[string]int{}
	for i, id := range o.Plan.Order {
		rank[id] = i
	}
	sort.SliceStable(open, func(i, j int) bool {
		ri, oki := rank[open[i].ID]
		rj, okj := rank[open[j].ID]
		if oki != okj {
			return oki
		}
		return oki && ri < rj
	})
	for _, group := range [][]store.Account{open, closed, archived} {
		for _, a := range group {
			o.Items = append(o.Items, DebtStatusOf(a, o.Plan, st.Transactions, clk))
		}
	}
	return o
}

// --- Önizlemeler ---

// PaymentPreview borç ödeme formunun önizlemesi (PaymentView).
type PaymentPreview struct {
	// DebtRemaining max(borç − tutar, 0).
	DebtRemaining decimal.Decimal
	// ClosesDebt tutar ≥ borç.
	ClosesDebt bool
	// SourceRemaining kaynak hesabın ödeme sonrası bakiyesi; kaynak yoksa nil.
	SourceRemaining *decimal.Decimal
	// InsufficientFunds tutar > 0 ve kaynak bakiyesi yetmiyor.
	InsufficientFunds bool
}

// PreviewPayment ödeme önizlemesi.
func PreviewPayment(debt store.Account, amount decimal.Decimal, source *store.Account) PaymentPreview {
	a, balance := num(amount), num(debt.Balance)
	p := PaymentPreview{DebtRemaining: wire(maxNum(sub(balance, a), zero())), ClosesDebt: a.Cmp(balance) >= 0}
	if source != nil {
		after := sub(num(source.Balance), a)
		v := wire(after)
		p.SourceRemaining = &v
		p.InsufficientFunds = a.Sign() > 0 && after.Sign() < 0
	}
	return p
}

// PaymentOption ödeme formundaki hazır seçenek.
type PaymentOption struct {
	// ID planned (planın bu ayki ödemesi), minimum (asgari ya da taksit) ya da full (tamamı).
	ID     string
	Amount decimal.Decimal
}

// PaymentOptions hazır ödeme seçenekleri (PaymentView.options): plan ödemesi
// 0 ile borç arasındaysa ve asgariden farklıysa; asgari 0 ile borç arasındaysa;
// her zaman tamamı.
func PaymentOptions(debt store.Account, plan DebtPlan) []PaymentOption {
	balance := num(debt.Balance)
	var out []PaymentOption
	if v, ok := plan.FirstMonthPayments[debt.ID]; ok {
		p := num(v)
		sameAsMinimum := debt.MinimumPayment != nil && p.Cmp(num(*debt.MinimumPayment)) == 0
		if p.Sign() > 0 && p.Cmp(balance) < 0 && !sameAsMinimum {
			out = append(out, PaymentOption{ID: "planned", Amount: wire(p)})
		}
	}
	if debt.MinimumPayment != nil {
		if m := num(*debt.MinimumPayment); m.Sign() > 0 && m.Cmp(balance) < 0 {
			out = append(out, PaymentOption{ID: "minimum", Amount: wire(m)})
		}
	}
	return append(out, PaymentOption{ID: "full", Amount: wire(balance)})
}

// PaymentDate ödeme tarihi (PaymentView): seçilen gün bugünse şimdiki an,
// değilse o günün 12:00'si.
func PaymentDate(day time.Time, clk Clock) time.Time {
	if clk.SameDay(day, clk.Today()) {
		return clk.Now()
	}
	y, m, d := day.In(clk.Location()).Date()
	return clk.Date(y, m, d, 12, 0)
}

// TransactionPreviewInput hareket formunun önizleme girdisi.
type TransactionPreviewInput struct {
	Kind string
	// Amount toplam tutar (boş ya da 0 olabilir).
	Amount decimal.Decimal
	// Account seçilen hesap; yoksa nil.
	Account      *store.Account
	Date         time.Time
	Installments int
	Currency     string
}

// TransactionPreview hareket formunun önizlemesi (AddTransactionView).
type TransactionPreview struct {
	// Installments geçerli taksit sayısı: yalnızca kredi kartı giderinde, en az 1.
	Installments int
	// InstallmentAmount taksit başına tutar: toplam / taksit, kuruşa.
	InstallmentAmount decimal.Decimal
	// ApproxTRY taban dışı birimde taksit başına taban karşılığı (taban TRY iken
	// TL karşılığı; ad tarihsel); FXRate 1 birimin taban karşılığı.
	ApproxTRY *decimal.Decimal
	FXRate    *decimal.Decimal
	// StatementMonth kartta harcamanın gireceği ekstre ayı (YYYY-MM); kart değilse boş.
	StatementMonth string
}

// PreviewTransaction hareket önizlemesi.
func PreviewTransaction(in TransactionPreviewInput, clk Clock, rates Rates) TransactionPreview {
	count := 1
	if in.Kind == KindExpense && in.Account != nil && in.Account.Kind == AccountCreditCard && in.Installments > 1 {
		count = in.Installments
	}
	amount := in.Amount
	if amount == "" {
		amount = "0"
	}
	p := TransactionPreview{Installments: count, InstallmentAmount: InstallmentAmount(amount, count)}
	if CurrencyOf(in.Currency) != rates.Base() {
		if v, ok := rates.ToBase(p.InstallmentAmount, in.Currency); ok {
			p.ApproxTRY = &v
		}
		if r, ok := rates.rate(in.Currency); ok {
			v := wire(r)
			p.FXRate = &v
		}
	}
	if in.Account != nil && in.Account.Kind == AccountCreditCard && in.Account.StatementDay != nil {
		p.StatementMonth = clk.MonthKey(clk.StatementMonth(in.Date, *in.Account.StatementDay))
	}
	return p
}

// DuplicateTransaction hareketin bugünün tarihiyle kopyası (TransactionsView.duplicate):
// başlık, tutar, tür, kategori, hesaplar, not, para birimi ve approxTRY
// kopyalanır; kaynak manual olur, taksit, tekrarlayan ve fiş bilgisi düşer.
func DuplicateTransaction(tx store.Transaction, id string, now time.Time) store.Transaction {
	return store.Transaction{
		UserID: tx.UserID, ID: id, Title: tx.Title, Amount: tx.Amount, Kind: tx.Kind, Category: tx.Category,
		AccountID: tx.AccountID, ToAccountID: tx.ToAccountID, Date: now, Note: tx.Note, Source: "manual",
		Currency: tx.Currency, ApproxTRY: tx.ApproxTRY,
	}
}
