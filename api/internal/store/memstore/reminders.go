package memstore

import (
	"context"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/store"
)

func (s *Store) ReminderUserIDs(_ context.Context, after store.ID, limit int) ([]store.ID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []store.ID
	for id := range s.users {
		if after.IsZero() || id.Hex() > after.Hex() {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Hex() < ids[j].Hex() })
	if len(ids) > limit {
		ids = ids[:limit]
	}
	return ids, nil
}

func (s *Store) ReminderData(_ context.Context, userID store.ID, from, to time.Time) (store.ReminderData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	var d store.ReminderData
	var err error
	if d.Accounts, err = readDocs[store.Account](f.accounts); err != nil {
		return store.ReminderData{}, err
	}
	if d.Budgets, err = readDocs[store.Budget](f.budgets); err != nil {
		return store.ReminderData{}, err
	}
	if d.Recurring, err = readDocs[store.RecurringPayment](f.recurring); err != nil {
		return store.ReminderData{}, err
	}
	all, err := readDocs[store.Transaction](f.transactions)
	if err != nil {
		return store.ReminderData{}, err
	}
	d.Transactions = []store.Transaction{}
	for _, t := range all {
		if !t.Date.Before(from) && t.Date.Before(to) {
			d.Transactions = append(d.Transactions, t)
		}
	}
	var p store.FinanceProfilePatch
	if f.profile != nil {
		if err := bson.Unmarshal(f.profile, &p); err != nil {
			return store.ReminderData{}, err
		}
	}
	d.Profile = p.Resolve(s.users[userID].FirstName())
	return d, nil
}

func (s *Store) ClaimReminder(_ context.Context, userID store.ID, key string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := s.reminders[userID]
	if keys == nil {
		keys = map[string]time.Time{}
		s.reminders[userID] = keys
	}
	if _, ok := keys[key]; ok {
		return false, nil
	}
	keys[key] = ms(now)
	return true, nil
}

func (s *Store) ReleaseReminder(_ context.Context, userID store.ID, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.reminders[userID], key)
	return nil
}
