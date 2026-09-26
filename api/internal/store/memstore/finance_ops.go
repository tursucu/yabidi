package memstore

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İşlem katmanı (store.FinanceOps). Hesap ve hedef belgeleri finance.go'daki
// ile aynı listelerde durur; ek alanlar (baseBalance, eklemeler) belgenin
// içindedir, syncFinance belgeyi değiştirince düşer (Mongo'yla aynı).

func (s *Store) LedgerState(_ context.Context, userID store.ID) (store.LedgerState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	var st store.LedgerState
	var err error
	if st.Accounts, err = readDocs[store.LedgerAccount](f.accounts); err != nil {
		return store.LedgerState{}, err
	}
	if st.Transactions, err = readDocs[store.Transaction](f.transactions); err != nil {
		return store.LedgerState{}, err
	}
	if st.Budgets, err = readDocs[store.Budget](f.budgets); err != nil {
		return store.LedgerState{}, err
	}
	if st.Goals, err = readDocs[store.LedgerGoal](f.goals); err != nil {
		return store.LedgerState{}, err
	}
	if st.Recurring, err = readDocs[store.RecurringPayment](f.recurring); err != nil {
		return store.LedgerState{}, err
	}
	if st.Notifications, err = readDocs[store.Notification](f.notifications); err != nil {
		return store.LedgerState{}, err
	}
	var p store.FinanceProfilePatch
	if f.profile != nil {
		if err := bson.Unmarshal(f.profile, &p); err != nil {
			return store.LedgerState{}, err
		}
	}
	st.Profile = p.Resolve(s.users[userID].DisplayName)
	return st, nil
}

func (s *Store) PutLedgerAccounts(_ context.Context, userID store.ID, accounts []store.LedgerAccount, now time.Time) error {
	if len(accounts) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	next, err := upsertDocs(f.accounts, store.NormalizeLedgerAccounts(userID, accounts, now), func(a store.LedgerAccount) string { return a.ID })
	if err != nil {
		return err
	}
	f.accounts = next
	s.finance[userID] = f
	return nil
}

func (s *Store) PutLedgerGoals(_ context.Context, userID store.ID, goals []store.LedgerGoal, now time.Time) error {
	if len(goals) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	next, err := upsertDocs(f.goals, store.NormalizeLedgerGoals(userID, goals, now), func(g store.LedgerGoal) string { return g.ID })
	if err != nil {
		return err
	}
	f.goals = next
	s.finance[userID] = f
	return nil
}
