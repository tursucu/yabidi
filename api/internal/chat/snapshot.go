package chat

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Snapshot (FinanceSnapshot) modele son kullanıcı turunda giden finans
// özetidir. Sunucu, kullanıcının saklanan verisinden ve kendi saat diliminde
// kurar (BuildSnapshot); rakamları calc üretir, model yeniden hesaplamaz.
// Tutarlar ondalık metindir ("1748.46") ve Currency'dedir (kullanıcının taban
// para birimi, profile.baseCurrency; boşsa TRY); başka para birimindeki bir
// hesabın satırı kendi para birimini Currency alanında taşır. Anlık görüntü
// saklanmaz. Biçim eski istemcilerin gönderdiğiyle aynıdır
// (spec/fixtures/snapshot.json); istekteki snapshot alanı artık yok sayılır.
type Snapshot struct {
	V        int          `json:"v,omitempty"`
	Today    string       `json:"today"`    // "2026-09-26" (kullanıcının saat dilimi)
	Month    string       `json:"month"`    // "2026-09"
	Currency string       `json:"currency"` // ISO 4217, ör. "TRY"
	Totals   Totals       `json:"totals"`
	Budgets  []BudgetLine `json:"budgets"`
	Goals    []GoalLine   `json:"goals"`
	Debts    []DebtLine   `json:"debts"`
	DebtPlan *DebtPlan    `json:"debtPlan,omitempty"`
	// DebtPlanLocked ücretsiz planda birden çok borç var: plan (debtPlan) Premium'dadır, gönderilmez (calc/limits.go).
	DebtPlanLocked   bool          `json:"debtPlanLocked,omitempty"`
	UpcomingPayments []PaymentLine `json:"upcomingPayments"`
	Recurring        []Recurring   `json:"recurring,omitempty"`
	Accounts         []AccountLine `json:"accounts,omitempty"`
	Last30Days       SpendWindow   `json:"last30Days"`
	Weeks            *Weeks        `json:"weeks,omitempty"`
}

// Totals ayın ve varlıkların özeti.
type Totals struct {
	NetWorth         string `json:"netWorth"`
	Assets           string `json:"assets"`
	Liabilities      string `json:"liabilities"`
	MonthIncome      string `json:"monthIncome"`
	MonthExpense     string `json:"monthExpense"`
	MonthNet         string `json:"monthNet"`
	LastMonthIncome  string `json:"lastMonthIncome,omitempty"`
	LastMonthExpense string `json:"lastMonthExpense,omitempty"`
	BudgetLimit      string `json:"budgetLimit,omitempty"`
	BudgetSpent      string `json:"budgetSpent,omitempty"`
	BudgetRemaining  string `json:"budgetRemaining,omitempty"`
	DaysLeftInMonth  int    `json:"daysLeftInMonth"`
}

// BudgetLine bir kategorinin bu ayki bütçesi.
type BudgetLine struct {
	CategoryKey string `json:"categoryKey"`
	Limit       string `json:"limit"`
	Spent       string `json:"spent"`
	Remaining   string `json:"remaining"`   // limit − spent (aşımda negatif)
	UsedPercent int    `json:"usedPercent"` // yarım yukarı, 0…10000
	State       string `json:"state"`       // normal | warning | over | done
	IsFixed     bool   `json:"isFixed,omitempty"`
}

// GoalLine birikim hedefi.
type GoalLine struct {
	Name            string `json:"name"`
	Target          string `json:"target"`
	Saved           string `json:"saved"`
	SavedThisMonth  string `json:"savedThisMonth,omitempty"`
	ProgressPercent int    `json:"progressPercent"`
	Deadline        string `json:"deadline,omitempty"` // YYYY-MM-DD
	MonthlyNeeded   string `json:"monthlyNeeded,omitempty"`
	IsCompleted     bool   `json:"isCompleted,omitempty"`
}

// DebtLine borç (kart, kredi, kişi).
type DebtLine struct {
	Name                  string `json:"name"`
	Kind                  string `json:"kind"` // creditCard | loan | person
	Balance               string `json:"balance"`
	Currency              string `json:"currency,omitempty"`           // yalnızca Snapshot.Currency'den farklıysa
	MonthlyRatePercent    string `json:"monthlyRatePercent,omitempty"` // "4.25"
	MinimumPayment        string `json:"minimumPayment,omitempty"`
	MinimumPaymentPercent string `json:"minimumPaymentPercent,omitempty"`
	NextPaymentDate       string `json:"nextPaymentDate,omitempty"`
	NextPaymentAmount     string `json:"nextPaymentAmount,omitempty"`
	CardLimit             string `json:"cardLimit,omitempty"`
	LastFour              string `json:"lastFour,omitempty"`
	InstallmentsPaid      *int   `json:"installmentsPaid,omitempty"`
	InstallmentsTotal     *int   `json:"installmentsTotal,omitempty"`
}

// DebtPlan kullanıcının kayıtlı yöntem ve aylık bütçesiyle borç planı.
type DebtPlan struct {
	MonthlyBudget string `json:"monthlyBudget"`
	Strategy      string `json:"strategy"` // avalanche | snowball
	Months        int    `json:"months"`
	DebtFreeDate  string `json:"debtFreeDate"` // YYYY-MM-DD
	TotalInterest string `json:"totalInterest"`
	IsFeasible    bool   `json:"isFeasible"`
}

// PaymentLine yaklaşan ödeme (30 gün).
type PaymentLine struct {
	Title    string `json:"title"`
	Amount   string `json:"amount"`
	Currency string `json:"currency,omitempty"` // yalnızca Snapshot.Currency'den farklıysa
	Date     string `json:"date"`
	Kind     string `json:"kind"` // creditCard | loan | bill | subscription | other
}

// Recurring tekrarlayan ödeme ya da gelir.
type Recurring struct {
	Title          string `json:"title"`
	Amount         string `json:"amount"`
	Currency       string `json:"currency,omitempty"` // bağlı hesabın para birimi, Snapshot.Currency'den farklıysa
	Frequency      string `json:"frequency"`          // weekly | monthly | yearly
	NextDate       string `json:"nextDate"`
	CategoryKey    string `json:"categoryKey"`
	IsSubscription bool   `json:"isSubscription,omitempty"`
	IsIncome       bool   `json:"isIncome,omitempty"`
	IsPaused       bool   `json:"isPaused,omitempty"`
}

// AccountLine arşivlenmemiş hesap.
type AccountLine struct {
	Name               string `json:"name"`
	Kind               string `json:"kind"` // bank | cash | investment | creditCard | loan | person
	Balance            string `json:"balance"`
	Currency           string `json:"currency,omitempty"` // yalnızca Snapshot.Currency'den farklıysa
	Institution        string `json:"institution,omitempty"`
	LastFour           string `json:"lastFour,omitempty"`
	MonthChangePercent string `json:"monthChangePercent,omitempty"` // yatırım: "2.4"
}

// SpendWindow bir tarih aralığındaki harcama dağılımı.
type SpendWindow struct {
	From            string           `json:"from"`
	To              string           `json:"to"`
	Total           string           `json:"total,omitempty"`
	SpendByCategory []CategoryAmount `json:"spendByCategory"`
	TopMerchants    []Merchant       `json:"topMerchants,omitempty"`
}

// CategoryAmount kategori toplamı.
type CategoryAmount struct {
	CategoryKey string `json:"categoryKey"`
	Amount      string `json:"amount"`
}

// Merchant en çok harcanan yer.
type Merchant struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Count  int    `json:"count"`
}

// Weeks bu hafta ve geçen hafta (Pazartesi başlangıçlı).
type Weeks struct {
	Current  SpendWindow `json:"current"`
	Previous SpendWindow `json:"previous"`
}

// CategoryKeys iOS Category enum'unun ham değerleri.
var CategoryKeys = calc.Categories()

// ExpenseCategoryKeys bütçede kullanılan gider kategorileri.
var ExpenseCategoryKeys = calc.ExpenseCategories()

var (
	datePattern    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	percentPattern = regexp.MustCompile(`^-?\d{1,6}(\.\d{1,4})?$`)
	lastFourPat    = regexp.MustCompile(`^\d{4}$`)
)

// Anlık görüntünün sınırları (sözleşme: README, FinanceSnapshot).
const (
	maxBudgets    = 20
	maxGoals      = 20
	maxDebts      = 20
	maxPayments   = 20
	maxRecurring  = 40
	maxAccounts   = 30
	maxMonths     = 600
	maxPercent    = 10_000
	topMerchants  = 8
	dayLayout     = "2006-01-02"
	percentDigits = 4
)

func validDate(s string) bool {
	if !datePattern.MatchString(s) {
		return false
	}
	_, err := time.Parse(dayLayout, s)
	return err == nil
}

// cleanName kontrol karakterlerini ve açılı parantezleri atar, boşlukları
// tekler, 60 karaktere kısaltır (calc.CleanName).
func cleanName(s string) string { return calc.CleanName(s, "") }

// accountKindTitles iOS AccountKind.title: adı boş hesabın satırdaki adı.
var accountKindTitles = map[string]string{
	calc.AccountBank: "Banka hesabı", calc.AccountCash: "Nakit", calc.AccountInvestment: "Yatırım",
	calc.AccountCreditCard: "Kredi kartı", calc.AccountLoan: "Kredi", calc.AccountPerson: "Kişi",
}

// BuildSnapshot kullanıcının finans özetini sunucudaki veriden kurar (iOS
// FinanceSnapshotBuilder'ın sunucudaki karşılığı). Book kullanıcının türetilmiş
// hâli, saat dilimi ve referans anıdır; rakamlar calc'tan gelir, burada
// yalnızca seçim, sıralama, sınırlar ve biçim vardır. Tutarlar iki ondalığa
// yarım yukarı yuvarlanır, yüzdeler en çok dört ondalıkla sade yazılır.
func BuildSnapshot(b *calc.Book) Snapshot {
	clk, st, base := b.Clock, b.State, b.Rates.Base()
	o := b.Overview()
	today := clk.Today()
	week := clk.WeekStart(today)
	window := func(from, to time.Time, merchants int) SpendWindow {
		return spendWindow(calc.SpendWindowOf(st.Transactions, from, to, merchants, clk, b.Rates))
	}
	return Snapshot{
		V:                ProtocolVersion,
		Today:            day(clk, today),
		Month:            o.Month,
		Currency:         base,
		Totals:           snapshotTotals(b, o),
		Budgets:          budgetLines(o.Budgets),
		Goals:            goalLines(st.Goals, o.Goals, clk),
		Debts:            debtLines(st.Accounts, clk, base),
		DebtPlan:         debtPlanLine(o.DebtPlan, clk),
		DebtPlanLocked:   o.DebtPlanLocked,
		UpcomingPayments: paymentLines(o.Upcoming, clk, base),
		Recurring:        recurringLines(st.Recurring, st.Accounts, clk, base),
		Accounts:         accountLines(st.Accounts, base),
		Last30Days:       window(clk.AddDays(-29, today), today, topMerchants),
		Weeks: &Weeks{
			Current:  window(week, clk.AddDays(6, week), 0),
			Previous: window(clk.AddDays(-7, week), clk.AddDays(-1, week), 0),
		},
	}
}

func snapshotTotals(b *calc.Book, o calc.Overview) Totals {
	t := Totals{
		NetWorth:        amountText(o.NetWorth.Net),
		Assets:          amountText(o.NetWorth.Assets),
		Liabilities:     amountText(o.NetWorth.Liabilities),
		MonthIncome:     amountText(o.Flows.Income),
		MonthExpense:    amountText(o.Flows.Expense),
		MonthNet:        amountText(o.Flows.Net),
		DaysLeftInMonth: min(31, max(0, o.DaysLeftInMonth)),
	}
	if income, expense, ok := lastMonthTotals(b, o.History); ok {
		t.LastMonthIncome, t.LastMonthExpense = amountText(income), amountText(expense)
	}
	if len(b.State.Budgets) > 0 {
		t.BudgetLimit, t.BudgetSpent, t.BudgetRemaining = amountText(o.BudgetTotals.Limit), amountText(o.BudgetTotals.Spent), amountText(o.BudgetTotals.Remaining)
	}
	return t
}

// lastMonthTotals geçen ayın geliri ve gideri: önce geçmiş özeti (rapor
// ekranının kaynağı), yoksa o ayın hareketleri; hareket de yoksa yok.
func lastMonthTotals(b *calc.Book, history []calc.MonthSummary) (income, expense decimal.Decimal, ok bool) {
	clk := b.Clock
	last := clk.AddMonths(-1, clk.CurrentMonth())
	key := clk.MonthKey(last)
	for _, h := range history {
		if h.Key == key {
			return h.Income, h.Expense, true
		}
	}
	if len(calc.TransactionsInMonth(b.State.Transactions, last, clk)) == 0 {
		return "", "", false
	}
	f := b.Month(last)
	return f.Income, f.Expense, true
}

func budgetLines(statuses []calc.BudgetStatus) []BudgetLine {
	out := make([]BudgetLine, 0, min(len(statuses), maxBudgets))
	for _, s := range statuses {
		if s.Category == calc.CategoryIncome {
			continue
		}
		if len(out) == maxBudgets {
			break
		}
		out = append(out, BudgetLine{
			CategoryKey: s.Category, Limit: amountText(s.Limit), Spent: amountText(s.Spent), Remaining: amountText(s.Remaining),
			UsedPercent: min(maxPercent, max(0, calc.Percent(s.Spent, s.Limit))), State: string(s.State), IsFixed: s.IsFixed,
		})
	}
	return out
}

func goalLines(goals []store.Goal, statuses []calc.GoalStatus, clk calc.Clock) []GoalLine {
	out := make([]GoalLine, 0, min(len(goals), maxGoals))
	for i, g := range goals {
		if i == maxGoals {
			break
		}
		s := statuses[i]
		line := GoalLine{
			Name: calc.CleanName(g.Name, "Hedef"), Target: amountText(g.Target), Saved: amountText(g.Saved),
			ProgressPercent: s.Percent, IsCompleted: s.IsCompleted,
		}
		if calc.Sign(g.SavedThisMonth) != 0 {
			line.SavedThisMonth = amountText(g.SavedThisMonth)
		}
		if g.Deadline != nil {
			line.Deadline = day(clk, *g.Deadline)
		}
		if s.MonthlyNeeded != nil {
			line.MonthlyNeeded = amountText(*s.MonthlyNeeded)
		}
		out = append(out, line)
	}
	return out
}

func debtLines(accounts []store.Account, clk calc.Clock, base string) []DebtLine {
	debts := calc.DebtAccounts(accounts)
	out := make([]DebtLine, 0, min(len(debts), maxDebts))
	for _, a := range debts {
		if len(out) == maxDebts {
			break
		}
		out = append(out, DebtLine{
			Name: calc.CleanName(a.Name, accountKindTitles[a.Kind]), Kind: a.Kind, Balance: amountText(a.Balance),
			Currency: lineCurrency(a.Currency, base), MonthlyRatePercent: plainPercent(a.MonthlyInterestPercent),
			MinimumPayment: amountTextPtr(a.MinimumPayment), MinimumPaymentPercent: plainPercent(a.MinimumPaymentPercent),
			NextPaymentDate: dayPtr(clk, a.NextPaymentDate), NextPaymentAmount: amountTextPtr(a.NextPaymentAmount),
			CardLimit: amountTextPtr(a.CardLimit), LastFour: lastFour(a.LastFour),
			InstallmentsPaid: a.InstallmentsPaid, InstallmentsTotal: a.InstallmentsTotal,
		})
	}
	return out
}

func debtPlanLine(p *calc.DebtPlan, clk calc.Clock) *DebtPlan {
	if p == nil {
		return nil
	}
	return &DebtPlan{
		MonthlyBudget: amountText(p.MonthlyBudget), Strategy: string(p.Strategy), Months: min(maxMonths, max(0, p.Months)),
		DebtFreeDate: day(clk, p.DebtFreeDate(clk)), TotalInterest: amountText(p.TotalInterest), IsFeasible: p.IsFeasible,
	}
}

func paymentLines(upcoming []calc.UpcomingPayment, clk calc.Clock, base string) []PaymentLine {
	out := make([]PaymentLine, 0, min(len(upcoming), maxPayments))
	for _, u := range upcoming {
		if len(out) == maxPayments {
			break
		}
		kind := "other"
		if u.Kind == calc.AccountCreditCard || u.Kind == calc.AccountLoan {
			kind = u.Kind
		}
		out = append(out, PaymentLine{Title: calc.CleanName(u.Title, "Ödeme"), Amount: amountText(u.Amount),
			Currency: lineCurrency(u.Currency, base), Date: day(clk, u.Date), Kind: kind})
	}
	return out
}

// recurringLines sonraki tarihe göre (eşitse kayıt sırası), en çok 40.
func recurringLines(items []store.RecurringPayment, accounts []store.Account, clk calc.Clock, base string) []Recurring {
	currency := map[string]string{}
	for _, a := range accounts {
		currency[a.ID] = a.Currency
	}
	sorted := append([]store.RecurringPayment(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].NextDate.Before(sorted[j].NextDate) })
	var out []Recurring
	for _, r := range sorted {
		if len(out) == maxRecurring {
			break
		}
		line := Recurring{
			Title: calc.CleanName(r.Title, calc.CategoryTitle(r.Category)), Amount: amountText(r.Amount), Frequency: r.Frequency,
			NextDate: day(clk, r.NextDate), CategoryKey: r.Category,
			IsSubscription: r.IsSubscription, IsIncome: r.IsIncome, IsPaused: r.IsPaused,
		}
		if r.AccountID != nil {
			line.Currency = lineCurrency(currency[*r.AccountID], base)
		}
		out = append(out, line)
	}
	return out
}

// accountLines arşivlenmemiş hesaplar, en çok 30. Nakit ve kişi hesabında kurum yazılmaz.
func accountLines(accounts []store.Account, base string) []AccountLine {
	var out []AccountLine
	for _, a := range calc.ActiveAccounts(accounts) {
		if len(out) == maxAccounts {
			break
		}
		line := AccountLine{
			Name: calc.CleanName(a.Name, accountKindTitles[a.Kind]), Kind: a.Kind, Balance: amountText(a.Balance),
			Currency: lineCurrency(a.Currency, base), LastFour: lastFour(a.LastFour), MonthChangePercent: doublePercent(a.MonthChangePercent),
		}
		if a.Kind != calc.AccountCash && a.Kind != calc.AccountPerson {
			line.Institution = cleanName(a.Institution)
		}
		out = append(out, line)
	}
	return out
}

func spendWindow(w calc.SpendWindow) SpendWindow {
	out := SpendWindow{From: w.From, To: w.To, Total: amountText(w.Total), SpendByCategory: make([]CategoryAmount, 0, len(w.ByCategory))}
	for _, c := range w.ByCategory {
		out.SpendByCategory = append(out.SpendByCategory, CategoryAmount{CategoryKey: c.Category, Amount: amountText(c.Amount)})
	}
	for _, m := range w.TopMerchants {
		out.TopMerchants = append(out.TopMerchants, Merchant{Name: m.Name, Amount: amountText(m.Amount), Count: m.Count})
	}
	return out
}

// ---- Biçim ----

// amountText tutarı iki ondalığa yarım yukarı yuvarlar: "8742.30", "12500.00".
func amountText(d decimal.Decimal) string { return string(calc.Round(d, 2)) }

func amountTextPtr(d *decimal.Decimal) string {
	if d == nil {
		return ""
	}
	return amountText(*d)
}

func day(clk calc.Clock, t time.Time) string { return t.In(clk.Location()).Format(dayLayout) }

func dayPtr(clk calc.Clock, t *time.Time) string {
	if t == nil {
		return ""
	}
	return day(clk, *t)
}

// lineCurrency satırın para birimi: taban para biriminden (base) farklıysa
// kodu, yoksa boş. Boş kod TRY'dir (calc.CurrencyOf).
func lineCurrency(code, base string) string {
	if c := calc.CurrencyOf(code); c != calc.CurrencyOf(base) {
		return c
	}
	return ""
}

// plainPercent oranı sade yazar: en çok dört ondalık, sondaki sıfırlar
// atılır ("20.00" → "20", "4.25" → "4.25"); mutlak değeri 1.000.000 ve
// üstüyse yazılmaz.
func plainPercent(d *decimal.Decimal) string {
	if d == nil || calc.Cmp(calc.Max(*d, calc.Neg(*d)), "1000000") >= 0 {
		return ""
	}
	s := string(calc.Round(*d, percentDigits))
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}

// doublePercent yatırım değişimi gibi float64 yüzdeyi en kısa ondalık
// yazımından okur (Swift String(Double)): 2.4 → "2.4".
func doublePercent(v *float64) string {
	if v == nil {
		return ""
	}
	s := strconv.FormatFloat(*v, 'f', -1, 64)
	if strings.ContainsAny(s, "NI") { // NaN, ±Inf
		return ""
	}
	d := decimal.Decimal(s)
	return plainPercent(&d)
}

// lastFour yalnızca dört rakamsa.
func lastFour(s *string) string {
	if s == nil || !lastFourPat.MatchString(*s) {
		return ""
	}
	return *s
}

// promptJSON anlık görüntüyü modele gidecek kararlı JSON'a çevirir. HTML
// kaçışı açık kalır: "<" ve ">" < olur, veri içindeki metin etiket taklit edemez.
func (s *Snapshot) promptJSON() string {
	b, err := json.Marshal(s)
	if err != nil {
		return "{}"
	}
	return string(b)
}
