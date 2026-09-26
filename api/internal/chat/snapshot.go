package chat

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/tursucu/yabidi/api/internal/money"
)

// Snapshot (FinanceSnapshot) istemcinin her istekte gönderdiği özet veridir.
// Rakamları uygulamanın deterministik hesapları üretir (AppStore, DebtPlanner);
// model bunları olduğu gibi kullanır, yeniden hesaplamaz. Tutarlar ondalık
// metindir ("1748.46"), para birimi Currency'dir. Bilinmeyen alanlar yok
// sayılır (ileri uyumluluk). Anlık görüntü yalnızca son kullanıcı turuna
// konur, saklanmaz.
type Snapshot struct {
	V                int           `json:"v,omitempty"`
	Today            string        `json:"today"`    // "2026-09-26" (uygulama takvimi, Europe/Istanbul)
	Month            string        `json:"month"`    // "2026-09"
	Currency         string        `json:"currency"` // ISO 4217, ör. "TRY"
	Totals           Totals        `json:"totals"`
	Budgets          []BudgetLine  `json:"budgets"`
	Goals            []GoalLine    `json:"goals"`
	Debts            []DebtLine    `json:"debts"`
	DebtPlan         *DebtPlan     `json:"debtPlan,omitempty"`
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
	UsedPercent int    `json:"usedPercent"` // yuvarlanmış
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
	Deadline        string `json:"deadline,omitempty"`      // YYYY-MM-DD
	MonthlyNeeded   string `json:"monthlyNeeded,omitempty"` // uygulamanın hesabı
	IsCompleted     bool   `json:"isCompleted,omitempty"`
}

// DebtLine borç (kart, kredi, kişi).
type DebtLine struct {
	Name                  string `json:"name"`
	Kind                  string `json:"kind"` // creditCard | loan | person
	Balance               string `json:"balance"`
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

// DebtPlan uygulamanın mevcut borç planı (DebtPlanner sonucu).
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
	Title  string `json:"title"`
	Amount string `json:"amount"`
	Date   string `json:"date"`
	Kind   string `json:"kind"` // creditCard | loan | bill | subscription | other
}

// Recurring tekrarlayan ödeme ya da gelir.
type Recurring struct {
	Title          string `json:"title"`
	Amount         string `json:"amount"`
	Frequency      string `json:"frequency"` // weekly | monthly | yearly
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
var CategoryKeys = []string{"market", "food", "transport", "home", "bills", "health", "shopping", "entertainment", "education", "other", "income"}

// ExpenseCategoryKeys bütçede kullanılan gider kategorileri.
var ExpenseCategoryKeys = CategoryKeys[:len(CategoryKeys)-1]

var (
	datePattern    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	monthPattern   = regexp.MustCompile(`^\d{4}-\d{2}$`)
	percentPattern = regexp.MustCompile(`^-?\d{1,6}(\.\d{1,4})?$`)
	lastFourPat    = regexp.MustCompile(`^\d{4}$`)
)

// Sınırlar: istemci bunlardan fazlasını göndermemeli.
const (
	maxBudgets    = 20
	maxGoals      = 20
	maxDebts      = 20
	maxPayments   = 20
	maxRecurring  = 40
	maxAccounts   = 30
	maxCategories = 11
	maxMerchants  = 10
	maxNameRunes  = 60
)

// snapshotValidator hataları yol bilgisiyle toplar.
type snapshotValidator struct {
	currency string
	errs     []string
}

func (v *snapshotValidator) fail(path, msg string) {
	if len(v.errs) < 20 {
		v.errs = append(v.errs, path+": "+msg)
	}
}

// amount zorunlu ya da isteğe bağlı tutarı doğrular ve kanonik biçime çevirir.
func (v *snapshotValidator) amount(path string, s *string, required bool) {
	if *s == "" {
		if required {
			v.fail(path, "gerekli")
		}
		return
	}
	a, err := money.Parse(*s, v.currency)
	if err != nil {
		v.fail(path, "ondalık tutar olmalı (ör. \"1748.46\")")
		return
	}
	*s = a.String()
}

func (v *snapshotValidator) date(path, s string, required bool) {
	if s == "" {
		if required {
			v.fail(path, "gerekli")
		}
		return
	}
	if !validDate(s) {
		v.fail(path, "YYYY-MM-DD olmalı")
	}
}

func (v *snapshotValidator) percent(path, s string) {
	if s != "" && !percentPattern.MatchString(s) {
		v.fail(path, "ondalık yüzde olmalı (ör. \"4.25\")")
	}
}

func (v *snapshotValidator) name(path string, s *string) {
	*s = cleanName(*s)
	if *s == "" {
		v.fail(path, "gerekli")
	}
}

func (v *snapshotValidator) enum(path, s string, allowed ...string) {
	for _, a := range allowed {
		if s == a {
			return
		}
	}
	v.fail(path, "şunlardan biri olmalı: "+strings.Join(allowed, ", "))
}

func (v *snapshotValidator) max(path string, n, limit int) bool {
	if n > limit {
		v.fail(path, fmt.Sprintf("en çok %d öğe", limit))
		return false
	}
	return true
}

func validDate(s string) bool {
	if !datePattern.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// cleanName kontrol karakterlerini ve açılı parantezleri atar, kısaltır.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '<' || r == '>' {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxNameRunes {
		s = string(r[:maxNameRunes])
	}
	return s
}

// Normalize anlık görüntüyü doğrular, tutarları kanonik biçime çevirir.
func (s *Snapshot) Normalize() []string {
	s.Currency = strings.ToUpper(strings.TrimSpace(s.Currency))
	v := &snapshotValidator{currency: s.Currency}
	if !money.ValidCurrency(s.Currency) {
		v.fail("currency", "ISO 4217 kodu olmalı (ör. \"TRY\")")
		return v.errs
	}
	v.date("today", s.Today, true)
	if !monthPattern.MatchString(s.Month) {
		v.fail("month", "YYYY-MM olmalı")
	}
	t := &s.Totals
	v.amount("totals.netWorth", &t.NetWorth, true)
	v.amount("totals.assets", &t.Assets, true)
	v.amount("totals.liabilities", &t.Liabilities, true)
	v.amount("totals.monthIncome", &t.MonthIncome, true)
	v.amount("totals.monthExpense", &t.MonthExpense, true)
	v.amount("totals.monthNet", &t.MonthNet, true)
	v.amount("totals.lastMonthIncome", &t.LastMonthIncome, false)
	v.amount("totals.lastMonthExpense", &t.LastMonthExpense, false)
	v.amount("totals.budgetLimit", &t.BudgetLimit, false)
	v.amount("totals.budgetSpent", &t.BudgetSpent, false)
	v.amount("totals.budgetRemaining", &t.BudgetRemaining, false)
	if t.DaysLeftInMonth < 0 || t.DaysLeftInMonth > 31 {
		v.fail("totals.daysLeftInMonth", "0-31 olmalı")
	}

	if v.max("budgets", len(s.Budgets), maxBudgets) {
		for i := range s.Budgets {
			b := &s.Budgets[i]
			p := fmt.Sprintf("budgets[%d]", i)
			v.enum(p+".categoryKey", b.CategoryKey, ExpenseCategoryKeys...)
			v.amount(p+".limit", &b.Limit, true)
			v.amount(p+".spent", &b.Spent, true)
			v.amount(p+".remaining", &b.Remaining, true)
			v.enum(p+".state", b.State, "normal", "warning", "over", "done")
			if b.UsedPercent < 0 || b.UsedPercent > 10000 {
				v.fail(p+".usedPercent", "0-10000 olmalı")
			}
		}
	}
	if v.max("goals", len(s.Goals), maxGoals) {
		for i := range s.Goals {
			g := &s.Goals[i]
			p := fmt.Sprintf("goals[%d]", i)
			v.name(p+".name", &g.Name)
			v.amount(p+".target", &g.Target, true)
			v.amount(p+".saved", &g.Saved, true)
			v.amount(p+".savedThisMonth", &g.SavedThisMonth, false)
			v.amount(p+".monthlyNeeded", &g.MonthlyNeeded, false)
			v.date(p+".deadline", g.Deadline, false)
			if g.ProgressPercent < 0 || g.ProgressPercent > 100 {
				v.fail(p+".progressPercent", "0-100 olmalı")
			}
		}
	}
	if v.max("debts", len(s.Debts), maxDebts) {
		for i := range s.Debts {
			d := &s.Debts[i]
			p := fmt.Sprintf("debts[%d]", i)
			v.name(p+".name", &d.Name)
			v.enum(p+".kind", d.Kind, "creditCard", "loan", "person")
			v.amount(p+".balance", &d.Balance, true)
			v.percent(p+".monthlyRatePercent", d.MonthlyRatePercent)
			v.percent(p+".minimumPaymentPercent", d.MinimumPaymentPercent)
			v.amount(p+".minimumPayment", &d.MinimumPayment, false)
			v.amount(p+".nextPaymentAmount", &d.NextPaymentAmount, false)
			v.amount(p+".cardLimit", &d.CardLimit, false)
			v.date(p+".nextPaymentDate", d.NextPaymentDate, false)
			if d.LastFour != "" && !lastFourPat.MatchString(d.LastFour) {
				v.fail(p+".lastFour", "dört rakam olmalı")
			}
		}
	}
	if s.DebtPlan != nil {
		dp := s.DebtPlan
		v.amount("debtPlan.monthlyBudget", &dp.MonthlyBudget, true)
		v.amount("debtPlan.totalInterest", &dp.TotalInterest, true)
		v.enum("debtPlan.strategy", dp.Strategy, "avalanche", "snowball")
		v.date("debtPlan.debtFreeDate", dp.DebtFreeDate, true)
		if dp.Months < 0 || dp.Months > 600 {
			v.fail("debtPlan.months", "0-600 olmalı")
		}
	}
	if v.max("upcomingPayments", len(s.UpcomingPayments), maxPayments) {
		for i := range s.UpcomingPayments {
			pm := &s.UpcomingPayments[i]
			p := fmt.Sprintf("upcomingPayments[%d]", i)
			v.name(p+".title", &pm.Title)
			v.amount(p+".amount", &pm.Amount, true)
			v.date(p+".date", pm.Date, true)
			v.enum(p+".kind", pm.Kind, "creditCard", "loan", "bill", "subscription", "other")
		}
	}
	if v.max("recurring", len(s.Recurring), maxRecurring) {
		for i := range s.Recurring {
			r := &s.Recurring[i]
			p := fmt.Sprintf("recurring[%d]", i)
			v.name(p+".title", &r.Title)
			v.amount(p+".amount", &r.Amount, true)
			v.enum(p+".frequency", r.Frequency, "weekly", "monthly", "yearly")
			v.date(p+".nextDate", r.NextDate, true)
			v.enum(p+".categoryKey", r.CategoryKey, CategoryKeys...)
		}
	}
	if v.max("accounts", len(s.Accounts), maxAccounts) {
		for i := range s.Accounts {
			a := &s.Accounts[i]
			p := fmt.Sprintf("accounts[%d]", i)
			v.name(p+".name", &a.Name)
			a.Institution = cleanName(a.Institution)
			v.enum(p+".kind", a.Kind, "bank", "cash", "investment", "creditCard", "loan", "person")
			v.amount(p+".balance", &a.Balance, true)
			v.percent(p+".monthChangePercent", a.MonthChangePercent)
			if a.LastFour != "" && !lastFourPat.MatchString(a.LastFour) {
				v.fail(p+".lastFour", "dört rakam olmalı")
			}
		}
	}
	v.window("last30Days", &s.Last30Days)
	if s.Weeks != nil {
		v.window("weeks.current", &s.Weeks.Current)
		v.window("weeks.previous", &s.Weeks.Previous)
	}
	return v.errs
}

func (v *snapshotValidator) window(path string, w *SpendWindow) {
	v.date(path+".from", w.From, true)
	v.date(path+".to", w.To, true)
	v.amount(path+".total", &w.Total, false)
	if v.max(path+".spendByCategory", len(w.SpendByCategory), maxCategories) {
		for i := range w.SpendByCategory {
			c := &w.SpendByCategory[i]
			p := fmt.Sprintf("%s.spendByCategory[%d]", path, i)
			v.enum(p+".categoryKey", c.CategoryKey, ExpenseCategoryKeys...)
			v.amount(p+".amount", &c.Amount, true)
		}
	}
	if v.max(path+".topMerchants", len(w.TopMerchants), maxMerchants) {
		for i := range w.TopMerchants {
			m := &w.TopMerchants[i]
			p := fmt.Sprintf("%s.topMerchants[%d]", path, i)
			v.name(p+".name", &m.Name)
			v.amount(p+".amount", &m.Amount, true)
		}
	}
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
