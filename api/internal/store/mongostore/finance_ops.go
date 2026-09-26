package mongostore

import (
	"context"
	"errors"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İşlem katmanı (store.FinanceOps). Kayıtlar finans koleksiyonlarındadır; ek
// alanlar (baseBalance, schedule, effects, nextDateBase, reflected, savedMonth,
// contributions) şema doğrulayıcısında tanımsızdır ama serbesttir. syncFinance
// belgeyi değiştirince bu alanlar düşer; işlem katmanı bunu bilerek kurulmuştur.

func (s *Store) LedgerState(ctx context.Context, userID store.ID) (store.LedgerState, error) {
	var st store.LedgerState
	var err error
	if st.Accounts, err = findAll[store.LedgerAccount](ctx, s.accounts, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Transactions, err = findAll[store.LedgerTransaction](ctx, s.transactions, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Budgets, err = findAll[store.Budget](ctx, s.budgets, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Goals, err = findAll[store.LedgerGoal](ctx, s.goals, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Recurring, err = findAll[store.LedgerRecurring](ctx, s.recurring, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Notifications, err = findAll[store.Notification](ctx, s.notifications, userID); err != nil {
		return store.LedgerState{}, err
	}
	p, err := s.profilePatch(ctx, userID)
	if err != nil {
		return store.LedgerState{}, err
	}
	displayName := ""
	if p.UserName == nil {
		u, err := s.GetUser(ctx, userID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return store.LedgerState{}, err
		}
		displayName = u.DisplayName
	}
	st.Profile = p.Resolve(displayName)
	return st, nil
}

func (s *Store) PutLedgerAccounts(ctx context.Context, userID store.ID, accounts []store.LedgerAccount, now time.Time) error {
	if len(accounts) == 0 {
		return nil
	}
	_, err := applyDocs(ctx, s.accounts, userID, store.NormalizeLedgerAccounts(userID, accounts, now), func(a store.LedgerAccount) string { return a.ID }, nil)
	return err
}

func (s *Store) PutLedgerTransactions(ctx context.Context, userID store.ID, txs []store.LedgerTransaction, now time.Time) error {
	if len(txs) == 0 {
		return nil
	}
	_, err := applyDocs(ctx, s.transactions, userID, store.NormalizeLedgerTransactions(userID, txs, now), func(t store.LedgerTransaction) string { return t.ID }, nil)
	return err
}

func (s *Store) PutLedgerRecurring(ctx context.Context, userID store.ID, items []store.LedgerRecurring, now time.Time) error {
	if len(items) == 0 {
		return nil
	}
	_, err := applyDocs(ctx, s.recurring, userID, store.NormalizeLedgerRecurring(userID, items, now), func(r store.LedgerRecurring) string { return r.ID }, nil)
	return err
}

func (s *Store) PutLedgerGoals(ctx context.Context, userID store.ID, goals []store.LedgerGoal, now time.Time) error {
	if len(goals) == 0 {
		return nil
	}
	_, err := applyDocs(ctx, s.goals, userID, store.NormalizeLedgerGoals(userID, goals, now), func(g store.LedgerGoal) string { return g.ID }, nil)
	return err
}
