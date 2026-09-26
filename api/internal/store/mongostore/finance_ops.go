package mongostore

import (
	"context"
	"errors"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İşlem katmanı (store.FinanceOps). Hesap ve hedef belgeleri accounts ve goals
// koleksiyonlarındadır; ek alanlar (baseBalance, savedMonth, contributions)
// şema doğrulayıcısında tanımsızdır ama serbesttir. syncFinance belgeyi
// değiştirince bu alanlar düşer; işlem katmanı bunu bilerek kurulmuştur.

func (s *Store) LedgerState(ctx context.Context, userID store.ID) (store.LedgerState, error) {
	var st store.LedgerState
	var err error
	if st.Accounts, err = findAll[store.LedgerAccount](ctx, s.accounts, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Transactions, err = findAll[store.Transaction](ctx, s.transactions, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Budgets, err = findAll[store.Budget](ctx, s.budgets, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Goals, err = findAll[store.LedgerGoal](ctx, s.goals, userID); err != nil {
		return store.LedgerState{}, err
	}
	if st.Recurring, err = findAll[store.RecurringPayment](ctx, s.recurring, userID); err != nil {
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
	docs := store.NormalizeLedgerAccounts(userID, accounts, now)
	_, err := applyDocs(ctx, s.accounts, userID, docs, func(a store.LedgerAccount) string { return a.ID }, nil)
	return err
}

func (s *Store) PutLedgerGoals(ctx context.Context, userID store.ID, goals []store.LedgerGoal, now time.Time) error {
	if len(goals) == 0 {
		return nil
	}
	docs := store.NormalizeLedgerGoals(userID, goals, now)
	_, err := applyDocs(ctx, s.goals, userID, docs, func(g store.LedgerGoal) string { return g.ID }, nil)
	return err
}
