package memstore

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İşlem katmanı (store.FinanceOps). Kayıtlar finance.go'daki ile aynı
// listelerde durur; ek alanlar (taban, eklemeler, etkiler) belgenin içindedir,
// syncFinance belgeyi değiştirince düşer (Mongo'yla aynı).

func (s *Store) LedgerState(_ context.Context, userID store.ID) (store.LedgerState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	var st store.LedgerState
	var err error
	if st.Accounts, err = readDocs[store.LedgerAccount](f.accounts); err != nil {
		return store.LedgerState{}, err
	}
	if st.Transactions, err = readDocs[store.LedgerTransaction](f.transactions); err != nil {
		return store.LedgerState{}, err
	}
	if st.Budgets, err = readDocs[store.Budget](f.budgets); err != nil {
		return store.LedgerState{}, err
	}
	if st.Goals, err = readDocs[store.LedgerGoal](f.goals); err != nil {
		return store.LedgerState{}, err
	}
	if st.Recurring, err = readDocs[store.LedgerRecurring](f.recurring); err != nil {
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
	st.Profile = p.Resolve(s.users[userID].FirstName())
	return st, nil
}

// putDocs kayıtları kullanıcının listesine yazar; list hangi listenin güncelleneceğini seçer.
func putDocs[T any](s *Store, userID store.ID, items []T, id func(T) string, list func(*financeData) *[]memDoc) error {
	if len(items) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	next, err := upsertDocs(*list(&f), items, id)
	if err != nil {
		return err
	}
	*list(&f) = next
	s.finance[userID] = f
	return nil
}

func (s *Store) PutLedgerAccounts(_ context.Context, userID store.ID, accounts []store.LedgerAccount, now time.Time) error {
	return putDocs(s, userID, store.NormalizeLedgerAccounts(userID, accounts, now), func(a store.LedgerAccount) string { return a.ID },
		func(f *financeData) *[]memDoc { return &f.accounts })
}

func (s *Store) PutLedgerTransactions(_ context.Context, userID store.ID, txs []store.LedgerTransaction, now time.Time) error {
	return putDocs(s, userID, store.NormalizeLedgerTransactions(userID, txs, now), func(t store.LedgerTransaction) string { return t.ID },
		func(f *financeData) *[]memDoc { return &f.transactions })
}

func (s *Store) PutLedgerRecurring(_ context.Context, userID store.ID, items []store.LedgerRecurring, now time.Time) error {
	return putDocs(s, userID, store.NormalizeLedgerRecurring(userID, items, now), func(r store.LedgerRecurring) string { return r.ID },
		func(f *financeData) *[]memDoc { return &f.recurring })
}

func (s *Store) PutLedgerGoals(_ context.Context, userID store.ID, goals []store.LedgerGoal, now time.Time) error {
	return putDocs(s, userID, store.NormalizeLedgerGoals(userID, goals, now), func(g store.LedgerGoal) string { return g.ID },
		func(f *financeData) *[]memDoc { return &f.goals })
}
