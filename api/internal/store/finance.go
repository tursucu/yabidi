package store

import (
	"context"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// Finans verisi (API v1). Sunucu tek kaynaktır; iş kuralları uygulamadadır
// (docs/decisions/data-on-server.md).
//
// Kayıtlar istemcinin ürettiği UUID ile anahtarlanır (ID, büyük harf). Mongo
// belgesi {_id, userId, id, …alanlar, updatedAt} biçimindedir; (userId, id)
// tekildir. Alan adları GraphQL ve iOS JSON'uyla aynıdır. Tutarlar ve oranlar
// decimal.Decimal'dir (Mongo'da Decimal128). Boş (nil) isteğe bağlı alan
// belgeye yazılmaz. Zamanlar UTC ve milisaniye hassasiyetindedir.

// Account hesap ya da borç kaydı (iOS Account).
type Account struct {
	UserID                 ID               `bson:"userId"`
	ID                     string           `bson:"id"`
	Name                   string           `bson:"name"`
	Institution            string           `bson:"institution"`
	LastFour               *string          `bson:"lastFour,omitempty"`
	Kind                   string           `bson:"kind"`
	Balance                decimal.Decimal  `bson:"balance"`
	Currency               string           `bson:"currency"`
	Note                   *string          `bson:"note,omitempty"`
	MonthChangePercent     *float64         `bson:"monthChangePercent,omitempty"`
	ConnectionBroken       bool             `bson:"connectionBroken"`
	IsManual               bool             `bson:"isManual"`
	IsArchived             bool             `bson:"isArchived"`
	CardLimit              *decimal.Decimal `bson:"cardLimit,omitempty"`
	StatementDay           *int             `bson:"statementDay,omitempty"`
	MonthlyInterestPercent *decimal.Decimal `bson:"monthlyInterestPercent,omitempty"`
	AnnualInterestPercent  *decimal.Decimal `bson:"annualInterestPercent,omitempty"` // yıllık girilen faiz (APR); hesaplar aylık orandır, aylık girildiyse boş
	MinimumPayment         *decimal.Decimal `bson:"minimumPayment,omitempty"`
	MinimumPaymentPercent  *decimal.Decimal `bson:"minimumPaymentPercent,omitempty"`
	NextPaymentAmount      *decimal.Decimal `bson:"nextPaymentAmount,omitempty"`
	NextPaymentDate        *time.Time       `bson:"nextPaymentDate,omitempty"`
	OriginalBalance        *decimal.Decimal `bson:"originalBalance,omitempty"`
	InstallmentsPaid       *int             `bson:"installmentsPaid,omitempty"`
	InstallmentsTotal      *int             `bson:"installmentsTotal,omitempty"`
	UpdatedAt              time.Time        `bson:"updatedAt"`
}

// Transaction hareket (iOS Transaction).
type Transaction struct {
	UserID             ID               `bson:"userId"`
	ID                 string           `bson:"id"`
	Title              string           `bson:"title"`
	Amount             decimal.Decimal  `bson:"amount"`
	Kind               string           `bson:"kind"`
	Category           string           `bson:"category"`
	AccountID          *string          `bson:"accountID,omitempty"`
	ToAccountID        *string          `bson:"toAccountID,omitempty"`
	Date               time.Time        `bson:"date"`
	Note               *string          `bson:"note,omitempty"`
	Source             string           `bson:"source"`
	IsRecurring        bool             `bson:"isRecurring"`
	InstallmentCurrent *int             `bson:"installmentCurrent,omitempty"`
	InstallmentTotal   *int             `bson:"installmentTotal,omitempty"`
	NeedsReview        bool             `bson:"needsReview"`
	ReceiptMatched     bool             `bson:"receiptMatched"`
	Currency           string           `bson:"currency"`
	ApproxTRY          *decimal.Decimal `bson:"approxTRY,omitempty"`
	UpdatedAt          time.Time        `bson:"updatedAt"`
}

// Budget kategori bütçesi.
type Budget struct {
	UserID    ID              `bson:"userId"`
	ID        string          `bson:"id"`
	Category  string          `bson:"category"`
	Limit     decimal.Decimal `bson:"limit"`
	IsFixed   bool            `bson:"isFixed"`
	UpdatedAt time.Time       `bson:"updatedAt"`
}

// Goal birikim hedefi.
type Goal struct {
	UserID         ID              `bson:"userId"`
	ID             string          `bson:"id"`
	Name           string          `bson:"name"`
	Symbol         string          `bson:"symbol"`
	Target         decimal.Decimal `bson:"target"`
	Saved          decimal.Decimal `bson:"saved"`
	Deadline       *time.Time      `bson:"deadline,omitempty"`
	SavedThisMonth decimal.Decimal `bson:"savedThisMonth"`
	CompletedAt    *time.Time      `bson:"completedAt,omitempty"`
	AccountID      *string         `bson:"accountID,omitempty"`
	UpdatedAt      time.Time       `bson:"updatedAt"`
}

// RecurringPayment tekrarlayan ödeme ya da gelir.
type RecurringPayment struct {
	UserID         ID              `bson:"userId"`
	ID             string          `bson:"id"`
	Title          string          `bson:"title"`
	Amount         decimal.Decimal `bson:"amount"`
	Category       string          `bson:"category"`
	AccountID      *string         `bson:"accountID,omitempty"`
	Frequency      string          `bson:"frequency"`
	NextDate       time.Time       `bson:"nextDate"`
	IsSubscription bool            `bson:"isSubscription"`
	IsIncome       bool            `bson:"isIncome"`
	IsPaused       bool            `bson:"isPaused"`
	UpdatedAt      time.Time       `bson:"updatedAt"`
}

// Notification uygulama bildirimi (iOS AppNotification).
type Notification struct {
	UserID    ID        `bson:"userId"`
	ID        string    `bson:"id"`
	Title     string    `bson:"title"`
	Body      string    `bson:"body"`
	Date      time.Time `bson:"date"`
	Kind      string    `bson:"kind"`
	IsRead    bool      `bson:"isRead"`
	Tone      string    `bson:"tone"`
	Link      *string   `bson:"link,omitempty"` // dokununca açılacak yer ("yabidi://debt/<hesap>")
	UpdatedAt time.Time `bson:"updatedAt"`
}

// NetWorthSnapshot ay sonu net değeri.
type NetWorthSnapshot struct {
	Month string          `bson:"month"` // YYYY-MM
	Value decimal.Decimal `bson:"value"`
}

// FinanceProfile kullanıcının uygulama ayarları ve sayaçları (varsayılanlar dolu).
//
// Bildirim tercihleri (docs/decisions/auth-and-notifications.md §3):
// NotifyPayments kart, kredi ve tekrarlayan ödeme hatırlatmaları;
// PaymentReminderDays kaç gün önce (0–7); NotifyBudget bütçe %80 ve aşım;
// NotifyWeekly haftalık özet; TimeZone IANA saat dilimi (hatırlatmalar bu
// saatle hesaplanır, uygulama her açılışta yazar).
//
// Ülke ve dil ayrıdır (docs/decisions/markets-and-localization.md §1):
// Country bankaları, para birimini ve kuralları belirler (kurulumda
// onaylanır); Locale sunucu metinlerinin (hatırlatma, e-posta, varsayılan
// başlık) dilidir, uygulama her açılışta yazar. İkisi de yazılmamışsa boştur.
type FinanceProfile struct {
	UserName            string
	Onboarded           bool
	DebtStrategy        string
	DebtMonthlyBudget   decimal.Decimal
	AIMessagesUsed      int
	AmountsHidden       bool
	NetWorthSnapshots   []NetWorthSnapshot
	NotifyPayments      bool
	PaymentReminderDays int
	NotifyBudget        bool
	NotifyWeekly        bool
	TimeZone            string
	BaseCurrency        string // toplamların para birimi (ISO 4217); yazılmamışsa ülkeden (BaseCurrencyFor)
	Country             string // ISO 3166-1 alfa-2 ("US"); boş: bilinmiyor
	Locale              string // BCP 47 ("en-US", "fr-CA", "tr-TR"); boş: bilinmiyor
}

// Profil varsayılanları.
const (
	DefaultDebtStrategy        = "avalanche"
	DefaultDebtMonthlyBudget   = decimal.Decimal("0")
	DefaultNotifyPayments      = true
	DefaultPaymentReminderDays = 3
	DefaultNotifyBudget        = true
	DefaultNotifyWeekly        = false
	DefaultTimeZone            = "Europe/Istanbul"
	// DefaultBaseCurrency ülkesi de yazılmamış (eski) profilin taban para birimi (BaseCurrencyFor).
	DefaultBaseCurrency = "TRY"
	// MaxPaymentReminderDays paymentReminderDays üst sınırı (alt sınır 0: yalnızca son gün).
	MaxPaymentReminderDays = 7
)

// countryCurrencies ilk pazarların para birimleri (docs/decisions/markets-and-localization.md §2).
// Tabloda olmayan ülke USD alır: uygulama ABD önce çıkar, ülke profili
// (spec/countries) geldikçe tablo büyür.
var countryCurrencies = map[string]string{"US": "USD", "CA": "CAD", "TR": "TRY"}

// BaseCurrencyFor kullanıcının kendisi seçmediği taban para birimidir: ülkenin
// para birimi (US USD, CA CAD, TR TRY; başka ülke USD). Ülke boşsa (yeni
// uygulama henüz yazmamış eski Türk kullanıcı) DefaultBaseCurrency (TRY):
// bugünkü kullanıcıların para birimi ülkeleri yazılana kadar değişmez.
func BaseCurrencyFor(country string) string {
	if country == "" {
		return DefaultBaseCurrency
	}
	if c, ok := countryCurrencies[strings.ToUpper(country)]; ok {
		return c
	}
	return "USD"
}

// FinanceProfilePatch profilin yazılacak alanlarıdır; nil alana dokunulmaz.
// NetWorthSnapshots nil değilse listenin tamamının yerine geçer (boş liste
// listeyi boşaltır). Saklanan profil belgesi de bu biçimdedir: hiç yazılmamış
// alan belgede yoktur ve okurken varsayılanı kullanılır.
type FinanceProfilePatch struct {
	UserName            *string             `bson:"userName,omitempty"`
	Onboarded           *bool               `bson:"onboarded,omitempty"`
	DebtStrategy        *string             `bson:"debtStrategy,omitempty"`
	DebtMonthlyBudget   *decimal.Decimal    `bson:"debtMonthlyBudget,omitempty"`
	AIMessagesUsed      *int                `bson:"aiMessagesUsed,omitempty"`
	AIMessagesMonth     *string             `bson:"aiMessagesMonth,omitempty"` // sayacın ayı (YYYY-MM, kullanıcının saati); yalnızca sunucu yazar (finance_jobs.go)
	AmountsHidden       *bool               `bson:"amountsHidden,omitempty"`
	NetWorthSnapshots   *[]NetWorthSnapshot `bson:"netWorthSnapshots,omitempty"`
	NotifyPayments      *bool               `bson:"notifyPayments,omitempty"`
	PaymentReminderDays *int                `bson:"paymentReminderDays,omitempty"`
	NotifyBudget        *bool               `bson:"notifyBudget,omitempty"`
	NotifyWeekly        *bool               `bson:"notifyWeekly,omitempty"`
	TimeZone            *string             `bson:"timeZone,omitempty"`
	BaseCurrency        *string             `bson:"baseCurrency,omitempty"`
	Country             *string             `bson:"country,omitempty"`
	Locale              *string             `bson:"locale,omitempty"`
}

// Empty hiçbir alan dolu değilse true.
func (p FinanceProfilePatch) Empty() bool {
	return p.UserName == nil && p.Onboarded == nil && p.DebtStrategy == nil && p.DebtMonthlyBudget == nil &&
		p.AIMessagesUsed == nil && p.AIMessagesMonth == nil && p.AmountsHidden == nil && p.NetWorthSnapshots == nil &&
		p.NotifyPayments == nil && p.PaymentReminderDays == nil && p.NotifyBudget == nil &&
		p.NotifyWeekly == nil && p.TimeZone == nil && p.BaseCurrency == nil && p.Country == nil && p.Locale == nil
}

// Apply patch'in dolu alanlarını p'ye yazar.
func (p *FinanceProfilePatch) Apply(patch FinanceProfilePatch) {
	if patch.UserName != nil {
		p.UserName = patch.UserName
	}
	if patch.Onboarded != nil {
		p.Onboarded = patch.Onboarded
	}
	if patch.DebtStrategy != nil {
		p.DebtStrategy = patch.DebtStrategy
	}
	if patch.DebtMonthlyBudget != nil {
		p.DebtMonthlyBudget = patch.DebtMonthlyBudget
	}
	if patch.AIMessagesUsed != nil {
		p.AIMessagesUsed = patch.AIMessagesUsed
	}
	if patch.AIMessagesMonth != nil {
		p.AIMessagesMonth = patch.AIMessagesMonth
	}
	if patch.AmountsHidden != nil {
		p.AmountsHidden = patch.AmountsHidden
	}
	if patch.NetWorthSnapshots != nil {
		p.NetWorthSnapshots = patch.NetWorthSnapshots
	}
	if patch.NotifyPayments != nil {
		p.NotifyPayments = patch.NotifyPayments
	}
	if patch.PaymentReminderDays != nil {
		p.PaymentReminderDays = patch.PaymentReminderDays
	}
	if patch.NotifyBudget != nil {
		p.NotifyBudget = patch.NotifyBudget
	}
	if patch.NotifyWeekly != nil {
		p.NotifyWeekly = patch.NotifyWeekly
	}
	if patch.TimeZone != nil {
		p.TimeZone = patch.TimeZone
	}
	if patch.BaseCurrency != nil {
		p.BaseCurrency = patch.BaseCurrency
	}
	if patch.Country != nil {
		p.Country = patch.Country
	}
	if patch.Locale != nil {
		p.Locale = patch.Locale
	}
}

// Resolve eksik alanları varsayılanla doldurur. Selamlama adı (userName) ayrıca
// yazılmamışsa kişinin adıdır (firstName = User.FirstName: kaydın adı; eski
// kayıtta tam adın son kelimesi dışındaki kısmı), o da yoksa boş kalır. Kişi
// adını uygulamada değiştirince (SetUserName) yazılmış selamlama adı silinir;
// böylece selamlama her zaman tek kaynaktan, kullanıcı kaydındaki addan gelir.
// Taban para birimi kullanıcı yazdıysa odur, yazmadıysa ülkeden gelir
// (BaseCurrencyFor; ülke de yoksa TRY).
func (p FinanceProfilePatch) Resolve(firstName string) FinanceProfile {
	out := FinanceProfile{
		DebtStrategy:        DefaultDebtStrategy,
		DebtMonthlyBudget:   DefaultDebtMonthlyBudget,
		NetWorthSnapshots:   []NetWorthSnapshot{},
		NotifyPayments:      DefaultNotifyPayments,
		PaymentReminderDays: DefaultPaymentReminderDays,
		NotifyBudget:        DefaultNotifyBudget,
		NotifyWeekly:        DefaultNotifyWeekly,
		TimeZone:            DefaultTimeZone,
	}
	if p.UserName != nil {
		out.UserName = *p.UserName
	} else {
		out.UserName = firstName
	}
	if p.Onboarded != nil {
		out.Onboarded = *p.Onboarded
	}
	if p.DebtStrategy != nil {
		out.DebtStrategy = *p.DebtStrategy
	}
	if p.DebtMonthlyBudget != nil {
		out.DebtMonthlyBudget = *p.DebtMonthlyBudget
	}
	if p.AIMessagesUsed != nil {
		out.AIMessagesUsed = *p.AIMessagesUsed
	}
	if p.AmountsHidden != nil {
		out.AmountsHidden = *p.AmountsHidden
	}
	if p.NetWorthSnapshots != nil {
		out.NetWorthSnapshots = append(out.NetWorthSnapshots, *p.NetWorthSnapshots...)
	}
	if p.NotifyPayments != nil {
		out.NotifyPayments = *p.NotifyPayments
	}
	if p.PaymentReminderDays != nil {
		out.PaymentReminderDays = *p.PaymentReminderDays
	}
	if p.NotifyBudget != nil {
		out.NotifyBudget = *p.NotifyBudget
	}
	if p.NotifyWeekly != nil {
		out.NotifyWeekly = *p.NotifyWeekly
	}
	if p.TimeZone != nil {
		out.TimeZone = *p.TimeZone
	}
	if p.Country != nil {
		out.Country = *p.Country
	}
	if p.Locale != nil {
		out.Locale = *p.Locale
	}
	out.BaseCurrency = BaseCurrencyFor(out.Country)
	if p.BaseCurrency != nil {
		out.BaseCurrency = *p.BaseCurrency
	}
	return out
}

// FinanceState kullanıcının tüm finans verisidir. Listeler eklenme sırasındadır:
// yeni kimlik sona eklenir, upsert kaydın yerini değiştirmez.
type FinanceState struct {
	Profile       FinanceProfile
	Accounts      []Account
	Transactions  []Transaction
	Budgets       []Budget
	Goals         []Goal
	Recurring     []RecurringPayment
	Notifications []Notification
}

// FinanceChanges doğrulanmış bir eşitleme partisidir. Upsert (userId, id) ile
// kaydı tamamen değiştirir (verilmeyen alan silinir); delete olmayan kimliği yok sayar.
type FinanceChanges struct {
	Profile             *FinanceProfilePatch
	UpsertAccounts      []Account
	DeleteAccounts      []string
	UpsertTransactions  []Transaction
	DeleteTransactions  []string
	UpsertBudgets       []Budget
	DeleteBudgets       []string
	UpsertGoals         []Goal
	DeleteGoals         []string
	UpsertRecurring     []RecurringPayment
	DeleteRecurring     []string
	UpsertNotifications []Notification
	DeleteNotifications []string
}

// Upserts upsert edilecek kayıt sayısıdır (profil sayılmaz).
func (c FinanceChanges) Upserts() int {
	return len(c.UpsertAccounts) + len(c.UpsertTransactions) + len(c.UpsertBudgets) +
		len(c.UpsertGoals) + len(c.UpsertRecurring) + len(c.UpsertNotifications)
}

// Normalize depoya yazılacak biçimi üretir: userId ve updatedAt yazılır,
// kimlikler büyük harfe, zamanlar UTC milisaniyeye çevrilir. Çağıranın
// dilimlerine ve işaretçilerine dokunmaz.
func (c FinanceChanges) Normalize(userID ID, now time.Time) FinanceChanges {
	now = msUTC(now)
	out := FinanceChanges{
		DeleteAccounts:      upperAll(c.DeleteAccounts),
		DeleteTransactions:  upperAll(c.DeleteTransactions),
		DeleteBudgets:       upperAll(c.DeleteBudgets),
		DeleteGoals:         upperAll(c.DeleteGoals),
		DeleteRecurring:     upperAll(c.DeleteRecurring),
		DeleteNotifications: upperAll(c.DeleteNotifications),
	}
	if c.Profile != nil {
		p := *c.Profile
		out.Profile = &p
	}
	for _, a := range c.UpsertAccounts {
		a.UserID, a.ID, a.UpdatedAt = userID, strings.ToUpper(a.ID), now
		a.NextPaymentDate = msUTCPtr(a.NextPaymentDate)
		out.UpsertAccounts = append(out.UpsertAccounts, a)
	}
	for _, t := range c.UpsertTransactions {
		t.UserID, t.ID, t.UpdatedAt = userID, strings.ToUpper(t.ID), now
		t.AccountID, t.ToAccountID = upperPtr(t.AccountID), upperPtr(t.ToAccountID)
		t.Date = msUTC(t.Date)
		out.UpsertTransactions = append(out.UpsertTransactions, t)
	}
	for _, b := range c.UpsertBudgets {
		b.UserID, b.ID, b.UpdatedAt = userID, strings.ToUpper(b.ID), now
		out.UpsertBudgets = append(out.UpsertBudgets, b)
	}
	for _, g := range c.UpsertGoals {
		g.UserID, g.ID, g.UpdatedAt = userID, strings.ToUpper(g.ID), now
		g.AccountID = upperPtr(g.AccountID)
		g.Deadline, g.CompletedAt = msUTCPtr(g.Deadline), msUTCPtr(g.CompletedAt)
		out.UpsertGoals = append(out.UpsertGoals, g)
	}
	for _, r := range c.UpsertRecurring {
		r.UserID, r.ID, r.UpdatedAt = userID, strings.ToUpper(r.ID), now
		r.AccountID = upperPtr(r.AccountID)
		r.NextDate = msUTC(r.NextDate)
		out.UpsertRecurring = append(out.UpsertRecurring, r)
	}
	for _, n := range c.UpsertNotifications {
		n.UserID, n.ID, n.UpdatedAt = userID, strings.ToUpper(n.ID), now
		n.Date = msUTC(n.Date)
		out.UpsertNotifications = append(out.UpsertNotifications, n)
	}
	return out
}

func msUTC(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }

func msUTCPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := msUTC(*t)
	return &v
}

func upperPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.ToUpper(*s)
	return &v
}

func upperAll(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strings.ToUpper(id)
	}
	return out
}

// Finance finans verisi deposu.
type Finance interface {
	// FinanceState kullanıcının tüm finans verisini döndürür; profil yoksa varsayılanlar.
	FinanceState(ctx context.Context, userID ID) (FinanceState, error)
	// FinanceProfile yalnızca profildir (FinanceState.Profile ile aynı; kayıtlar okunmaz).
	FinanceProfile(ctx context.Context, userID ID) (FinanceProfile, error)
	// ApplyFinanceChanges partiyi uygular. Aynı parti tekrar gelirse sonuç
	// değişmez (idempotent). Çok belgeli işlem yoktur; yarıda kalan parti
	// yeniden gönderilerek tamamlanır. upserted profil hariç upsert sayısı,
	// deleted gerçekten silinen kayıt sayısıdır.
	ApplyFinanceChanges(ctx context.Context, userID ID, changes FinanceChanges, now time.Time) (upserted, deleted int, err error)
	// DeleteUserData kullanıcının finans verisini, profilini, sohbetlerini ve
	// mesajlarını, hafızasını (mezar taşları dahil), oturumlarını ve widget
	// token'larını, cihazlarını, profil fotoğrafını, doğrulama kodlarını
	// (kullanıcıya bağlı kodlar ve e-posta kullanıcısının adresine giden giriş
	// kodu), gönderilmiş hatırlatma kayıtlarını, App Store abonelik kayıtlarını
	// (kullanıcının token'ıyla ya da kendisine bağlı) ve bunların işlenmiş
	// bildirim kayıtlarını, en son da kullanıcı kaydını siler. Apple yenileme
	// token'ı silinmeden önce Apple'da iptal kuyruğuna taşınır (apple.go).
	// Başka kullanıcıya dokunmaz; tekrar çağrılabilir.
	DeleteUserData(ctx context.Context, userID ID) error
}
