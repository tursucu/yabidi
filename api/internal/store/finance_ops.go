package store

import (
	"context"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// İşlem katmanı (GraphQL işlem mutasyonları, graph/finance_views*.go).
//
// Bakiyeler sunucunundur ve türetilir: hesap belgesi baseBalance'ı (tabanı)
// taşır, bakiye = taban + kullanıcının bütün hareketlerinin etkisidir. Her
// işlem tek belge yazar (hareket, hesap ya da hedef) ve tekrarlanabilir; çok
// belgeli işlem gerekmez. Belgedeki balance, eski okuyucular (finance sorgusu,
// hatırlatmalar) için her işlemden sonra hesaplanan değerle güncellenir.
//
// baseBalance olmayan hesap (eski syncFinance yazdı ya da hiç işlem yapılmadı)
// saklanan balance'ı hareketler dahil bakiye sayar; ilk işlemde taban ondan
// kurulur. syncFinance hesabı tamamen değiştirdiği için tabanı da siler; o
// zaman telefonun yazdığı bakiye yeniden esas alınır.
//
// Hedeflerde son eklemeler hedef belgesinde durur: aynı ekleme ikinci kez
// uygulanmaz ve geri alınabilir; ekleme ile birikim aynı belgededir.

// LedgerAccount hesap belgesi ve bakiye tabanı.
type LedgerAccount struct {
	Account `bson:",inline"`
	// BaseBalance hareketlerin etkisi hariç bakiye (Balance = BaseBalance + Σ etki); nil: kurulmadı.
	BaseBalance *decimal.Decimal `bson:"baseBalance,omitempty"`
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

// LedgerState işlem mutasyonlarının okuduğu hâl: FinanceState'in aynısı, hesap
// ve hedefler işlem katmanı alanlarıyla.
type LedgerState struct {
	Profile       FinanceProfile
	Accounts      []LedgerAccount
	Transactions  []Transaction
	Budgets       []Budget
	Goals         []LedgerGoal
	Recurring     []RecurringPayment
	Notifications []Notification
}

// Finance işlem katmanı alanları olmadan FinanceState (hesaplar saklanan bakiyeyle).
func (s LedgerState) Finance() FinanceState {
	out := FinanceState{
		Profile: s.Profile, Transactions: s.Transactions, Budgets: s.Budgets,
		Recurring: s.Recurring, Notifications: s.Notifications,
		Accounts: make([]Account, len(s.Accounts)), Goals: make([]Goal, len(s.Goals)),
	}
	for i, a := range s.Accounts {
		out.Accounts[i] = a.Account
	}
	for i, g := range s.Goals {
		out.Goals[i] = g.Goal
	}
	return out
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

// FinanceOps işlem mutasyonlarının depo yöntemleri. Diğer kayıtlar
// (hareket, bütçe, tekrarlayan, bildirim, profil) Finance.ApplyFinanceChanges
// ile yazılır.
type FinanceOps interface {
	// LedgerState kullanıcının finans verisini işlem katmanı alanlarıyla okur
	// (FinanceState ile aynı sıra ve varsayılanlar).
	LedgerState(ctx context.Context, userID ID) (LedgerState, error)
	// PutLedgerAccounts hesapları (userId, id) ile tamamen yazar (baseBalance
	// dahil); yeni kayıt sona eklenir, var olanın yeri değişmez. Tekrarlanabilir.
	PutLedgerAccounts(ctx context.Context, userID ID, accounts []LedgerAccount, now time.Time) error
	// PutLedgerGoals hedefleri aynı biçimde yazar (eklemeler dahil).
	PutLedgerGoals(ctx context.Context, userID ID, goals []LedgerGoal, now time.Time) error
}
