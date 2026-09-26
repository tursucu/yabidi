package store

import (
	"context"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// İşlem katmanı (GraphQL işlem mutasyonları, graph/finance_views*.go).
//
// Hesaplanan alanlar sunucunundur ve türetilir; her işlem tek belge yazar
// (hareket, hesap, tekrarlayan ya da hedef) ve tekrarlanabilir, çok belgeli
// işlem gerekmez. Belgelerdeki olağan alanlar (balance, nextPaymentDate,
// nextDate…) eski okuyucular (finance sorgusu, hatırlatmalar) için her
// işlemden sonra hesaplanan değerle güncellenir.
//
//   - Bakiye: hesap belgesi baseBalance'ı (tabanı) taşır; bakiye = taban +
//     kullanıcının bütün hareketlerinin etkisi.
//   - Borç takvimi (kart ve kredi): schedule tabanı taşır; tabana yansımamış
//     ödemeler (Reflected dışındaki gelen transferler) takvimi ilerletir, ödeme
//     silinince takvim geri döner.
//   - Tekrarlayan ödeme: nextDateBase ve Reflected; eşleşen yeni hareket
//     sonraki tarihi bir dönem ilerletir.
//   - Hareket: hesabınkinden farklı para birimindeyse yazıldığı andaki etki
//     saklanır (kur değişse de bakiye kaymaz).
//   - Hedef: son eklemeler hedef belgesinde durur; aynı ekleme ikinci kez
//     uygulanmaz ve geri alınabilir.
//
// Tabanı olmayan belge (eski syncFinance yazdı ya da hiç işlem yapılmadı)
// saklanan değerleri esas alır; ilk işlemde taban ondan kurulur. syncFinance
// belgeyi tamamen değiştirdiği için tabanı da siler; o zaman telefonun yazdığı
// değer yeniden esas alınır.

// DebtSchedule kart ve kredinin ödeme takvimi tabanı: formda girilen (ya da
// ilk işlemde saklanan) değerler ve bunlara zaten yansımış ödemeler.
type DebtSchedule struct {
	InstallmentsPaid  *int             `bson:"installmentsPaid,omitempty"`
	NextPaymentDate   *time.Time       `bson:"nextPaymentDate,omitempty"`
	NextPaymentAmount *decimal.Decimal `bson:"nextPaymentAmount,omitempty"`
	MinimumPayment    *decimal.Decimal `bson:"minimumPayment,omitempty"`
	// DueDay son ödeme ya da taksit günü (1–31; kısa ayda ayın sonuna kırpılır); 0: tarihin günü.
	DueDay int `bson:"dueDay,omitempty"`
	// Reflected tabanın içerdiği ödeme hareketleri (kimlikler); bunlar takvimi yeniden ilerletmez.
	Reflected []string `bson:"reflected,omitempty"`
}

// LedgerAccount hesap belgesi, bakiye tabanı ve borç takvimi tabanı.
type LedgerAccount struct {
	Account `bson:",inline"`
	// BaseBalance hareketlerin etkisi hariç bakiye (Balance = BaseBalance + Σ etki); nil: kurulmadı.
	BaseBalance *decimal.Decimal `bson:"baseBalance,omitempty"`
	// Schedule kart ve kredide takvim tabanı; nil: kurulmadı.
	Schedule *DebtSchedule `bson:"schedule,omitempty"`
}

// TransactionEffect hareketin bir hesaba yazıldığı andaki etkisi (hesabın para
// biriminde, işaretsiz); yalnızca para birimleri farklıyken saklanır.
type TransactionEffect struct {
	AccountID string          `bson:"accountID"`
	Currency  string          `bson:"currency"`
	Amount    decimal.Decimal `bson:"amount"`
}

// LedgerTransaction hareket belgesi ve saklanan etkileri.
type LedgerTransaction struct {
	Transaction `bson:",inline"`
	Effects     []TransactionEffect `bson:"effects,omitempty"`
}

// LedgerRecurring tekrarlayan ödeme ve sonraki tarih tabanı.
type LedgerRecurring struct {
	RecurringPayment `bson:",inline"`
	// NextDateBase formda girilen (ya da ilk işlemde saklanan) sonraki tarih; nil: kurulmadı.
	NextDateBase *time.Time `bson:"nextDateBase,omitempty"`
	// Reflected tabanın içerdiği eşleşen hareketler; bunlar tarihi yeniden ilerletmez.
	Reflected []string `bson:"reflected,omitempty"`
}

// GoalContribution hedefe yapılan bir ekleme.
type GoalContribution struct {
	// ID istemcinin ürettiği UUID (büyük harf).
	ID     string          `bson:"id"`
	Amount decimal.Decimal `bson:"amount"`
	// Month eklemenin ayı (YYYY-MM, kullanıcının saat dilimi).
	Month string    `bson:"month"`
	Date  time.Time `bson:"date"`
}

// MaxGoalContributions hedef belgesinde tutulan en çok ekleme (eskisi düşer).
const MaxGoalContributions = 100

// LedgerGoal hedef belgesi ve işlem katmanının alanları.
type LedgerGoal struct {
	Goal `bson:",inline"`
	// SavedMonth SavedThisMonth'un ayı (YYYY-MM). Başka bir ayda bu ayki birikim 0
	// sayılır; boşsa (eski kayıt) değer olduğu gibi kullanılır.
	SavedMonth string `bson:"savedMonth,omitempty"`
	// Contributions son eklemeler, eskiden yeniye.
	Contributions []GoalContribution `bson:"contributions,omitempty"`
}

// LedgerState işlem mutasyonlarının okuduğu hâl: FinanceState'in aynısı,
// kayıtlar işlem katmanı alanlarıyla.
type LedgerState struct {
	Profile       FinanceProfile
	Accounts      []LedgerAccount
	Transactions  []LedgerTransaction
	Budgets       []Budget
	Goals         []LedgerGoal
	Recurring     []LedgerRecurring
	Notifications []Notification
}

// Finance işlem katmanı alanları olmadan FinanceState (saklanan değerlerle).
func (s LedgerState) Finance() FinanceState {
	out := FinanceState{
		Profile: s.Profile, Budgets: s.Budgets, Notifications: s.Notifications,
		Accounts: make([]Account, len(s.Accounts)), Transactions: make([]Transaction, len(s.Transactions)),
		Goals: make([]Goal, len(s.Goals)), Recurring: make([]RecurringPayment, len(s.Recurring)),
	}
	for i, a := range s.Accounts {
		out.Accounts[i] = a.Account
	}
	for i, t := range s.Transactions {
		out.Transactions[i] = t.Transaction
	}
	for i, g := range s.Goals {
		out.Goals[i] = g.Goal
	}
	for i, r := range s.Recurring {
		out.Recurring[i] = r.RecurringPayment
	}
	return out
}

func upperIDs(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	return upperAll(ids)
}

// NormalizeLedgerAccounts depoya yazılacak biçim (FinanceChanges.Normalize ile aynı kurallar).
func NormalizeLedgerAccounts(userID ID, accounts []LedgerAccount, now time.Time) []LedgerAccount {
	plain := make([]Account, len(accounts))
	for i, a := range accounts {
		plain[i] = a.Account
	}
	norm := FinanceChanges{UpsertAccounts: plain}.Normalize(userID, now).UpsertAccounts
	out := make([]LedgerAccount, len(accounts))
	for i, a := range accounts {
		out[i] = LedgerAccount{Account: norm[i], BaseBalance: a.BaseBalance}
		if s := a.Schedule; s != nil {
			v := *s
			v.NextPaymentDate = msUTCPtr(s.NextPaymentDate)
			v.Reflected = upperIDs(s.Reflected)
			out[i].Schedule = &v
		}
	}
	return out
}

// NormalizeLedgerTransactions depoya yazılacak biçim; etkilerin hesap kimlikleri büyük harf.
func NormalizeLedgerTransactions(userID ID, txs []LedgerTransaction, now time.Time) []LedgerTransaction {
	plain := make([]Transaction, len(txs))
	for i, t := range txs {
		plain[i] = t.Transaction
	}
	norm := FinanceChanges{UpsertTransactions: plain}.Normalize(userID, now).UpsertTransactions
	out := make([]LedgerTransaction, len(txs))
	for i, t := range txs {
		out[i] = LedgerTransaction{Transaction: norm[i]}
		for _, e := range t.Effects {
			e.AccountID = strings.ToUpper(e.AccountID)
			out[i].Effects = append(out[i].Effects, e)
		}
	}
	return out
}

// NormalizeLedgerRecurring depoya yazılacak biçim.
func NormalizeLedgerRecurring(userID ID, items []LedgerRecurring, now time.Time) []LedgerRecurring {
	plain := make([]RecurringPayment, len(items))
	for i, r := range items {
		plain[i] = r.RecurringPayment
	}
	norm := FinanceChanges{UpsertRecurring: plain}.Normalize(userID, now).UpsertRecurring
	out := make([]LedgerRecurring, len(items))
	for i, r := range items {
		out[i] = LedgerRecurring{RecurringPayment: norm[i], NextDateBase: msUTCPtr(r.NextDateBase), Reflected: upperIDs(r.Reflected)}
	}
	return out
}

// NormalizeLedgerGoals depoya yazılacak biçim; ekleme kimlikleri büyük harf, zamanlar UTC milisaniye.
func NormalizeLedgerGoals(userID ID, goals []LedgerGoal, now time.Time) []LedgerGoal {
	plain := make([]Goal, len(goals))
	for i, g := range goals {
		plain[i] = g.Goal
	}
	norm := FinanceChanges{UpsertGoals: plain}.Normalize(userID, now).UpsertGoals
	out := make([]LedgerGoal, len(goals))
	for i, g := range goals {
		contributions := make([]GoalContribution, len(g.Contributions))
		for j, c := range g.Contributions {
			c.ID = strings.ToUpper(c.ID)
			c.Date = msUTC(c.Date)
			contributions[j] = c
		}
		if len(contributions) > MaxGoalContributions {
			contributions = contributions[len(contributions)-MaxGoalContributions:]
		}
		if len(contributions) == 0 {
			contributions = nil
		}
		out[i] = LedgerGoal{Goal: norm[i], SavedMonth: g.SavedMonth, Contributions: contributions}
	}
	return out
}

// FinanceOps işlem mutasyonlarının depo yöntemleri. Her Put kaydı (userId, id)
// ile tamamen yazar (işlem katmanı alanları dahil); yeni kayıt sona eklenir,
// var olanın yeri değişmez; tekrarlanabilir. Silmeler, bütçeler, bildirimler
// ve profil Finance.ApplyFinanceChanges ile yazılır.
type FinanceOps interface {
	// LedgerState kullanıcının finans verisini işlem katmanı alanlarıyla okur
	// (FinanceState ile aynı sıra ve varsayılanlar).
	LedgerState(ctx context.Context, userID ID) (LedgerState, error)
	PutLedgerAccounts(ctx context.Context, userID ID, accounts []LedgerAccount, now time.Time) error
	PutLedgerTransactions(ctx context.Context, userID ID, txs []LedgerTransaction, now time.Time) error
	PutLedgerRecurring(ctx context.Context, userID ID, items []LedgerRecurring, now time.Time) error
	PutLedgerGoals(ctx context.Context, userID ID, goals []LedgerGoal, now time.Time) error
}
