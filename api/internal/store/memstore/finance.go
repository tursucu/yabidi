package memstore

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Finans kayıtları BSON olarak tutulur: Decimal128, milisaniye ve boş alan
// davranışı Mongo'yla aynı olur; dönen değerler depoyla bellek paylaşmaz.

// financeData bir kullanıcının finans verisidir; listeler eklenme sırasındadır.
type financeData struct {
	accounts      []memDoc
	transactions  []memDoc
	budgets       []memDoc
	goals         []memDoc
	recurring     []memDoc
	notifications []memDoc
	profile       bson.Raw // store.FinanceProfilePatch; nil: hiç yazılmadı
}

type memDoc struct {
	id  string
	raw bson.Raw
}

func (s *Store) FinanceState(_ context.Context, userID store.ID) (store.FinanceState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	var st store.FinanceState
	var err error
	if st.Accounts, err = readDocs[store.Account](f.accounts); err != nil {
		return store.FinanceState{}, err
	}
	if st.Transactions, err = readDocs[store.Transaction](f.transactions); err != nil {
		return store.FinanceState{}, err
	}
	if st.Budgets, err = readDocs[store.Budget](f.budgets); err != nil {
		return store.FinanceState{}, err
	}
	if st.Goals, err = readDocs[store.Goal](f.goals); err != nil {
		return store.FinanceState{}, err
	}
	if st.Recurring, err = readDocs[store.RecurringPayment](f.recurring); err != nil {
		return store.FinanceState{}, err
	}
	if st.Notifications, err = readDocs[store.Notification](f.notifications); err != nil {
		return store.FinanceState{}, err
	}
	if st.Profile, err = s.profileLocked(userID); err != nil {
		return store.FinanceState{}, err
	}
	return st, nil
}

func (s *Store) FinanceProfile(_ context.Context, userID store.ID) (store.FinanceProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.profileLocked(userID)
}

// profileLocked varsayılanları doldurulmuş profil (kilit tutulurken).
func (s *Store) profileLocked(userID store.ID) (store.FinanceProfile, error) {
	var p store.FinanceProfilePatch
	if raw := s.finance[userID].profile; raw != nil {
		if err := bson.Unmarshal(raw, &p); err != nil {
			return store.FinanceProfile{}, err
		}
	}
	return p.Resolve(s.users[userID].FirstName()), nil
}

// ApplyFinanceChanges partinin tamamını uygular ya da hiçbirini (bellekte
// atomik: f yerel kopyadır, hata olursa depoya yazılmaz).
func (s *Store) ApplyFinanceChanges(_ context.Context, userID store.ID, ch store.FinanceChanges, now time.Time) (int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch = ch.Normalize(userID, now)
	f := s.finance[userID]
	deleted, n := 0, 0
	var err error
	if f.accounts, n, err = applyDocs(f.accounts, ch.UpsertAccounts, func(a store.Account) string { return a.ID }, ch.DeleteAccounts); err != nil {
		return 0, 0, err
	}
	deleted += n
	if f.transactions, n, err = applyDocs(f.transactions, ch.UpsertTransactions, func(t store.Transaction) string { return t.ID }, ch.DeleteTransactions); err != nil {
		return 0, 0, err
	}
	deleted += n
	if f.budgets, n, err = applyDocs(f.budgets, ch.UpsertBudgets, func(b store.Budget) string { return b.ID }, ch.DeleteBudgets); err != nil {
		return 0, 0, err
	}
	deleted += n
	if f.goals, n, err = applyDocs(f.goals, ch.UpsertGoals, func(g store.Goal) string { return g.ID }, ch.DeleteGoals); err != nil {
		return 0, 0, err
	}
	deleted += n
	if f.recurring, n, err = applyDocs(f.recurring, ch.UpsertRecurring, func(r store.RecurringPayment) string { return r.ID }, ch.DeleteRecurring); err != nil {
		return 0, 0, err
	}
	deleted += n
	if f.notifications, n, err = applyDocs(f.notifications, ch.UpsertNotifications, func(x store.Notification) string { return x.ID }, ch.DeleteNotifications); err != nil {
		return 0, 0, err
	}
	deleted += n
	if ch.Profile != nil && !ch.Profile.Empty() {
		var p store.FinanceProfilePatch
		if f.profile != nil {
			if err := bson.Unmarshal(f.profile, &p); err != nil {
				return 0, 0, err
			}
		}
		p.Apply(*ch.Profile)
		if f.profile, err = bson.Marshal(p); err != nil {
			return 0, 0, err
		}
	}
	s.finance[userID] = f
	return ch.Upserts(), deleted, nil
}

func (s *Store) DeleteUserData(_ context.Context, userID store.ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.finance, userID)
	for id, c := range s.convs {
		if c.UserID == userID {
			delete(s.convs, id)
			delete(s.messages, id)
		}
	}
	delete(s.memory, userID)
	delete(s.tombstones, userID)
	for id, sess := range s.sessions {
		if sess.UserID == userID {
			delete(s.sessions, id)
		}
	}
	for id, w := range s.widgets {
		if w.UserID == userID {
			delete(s.widgets, id)
		}
	}
	delete(s.devices, userID)
	delete(s.reminders, userID)
	delete(s.photos, userID)
	delete(s.assistant, userID)
	s.reports = slices.DeleteFunc(s.reports, func(r store.ChatReport) bool { return r.UserID == userID })
	s.deleteUserBillingLocked(userID)
	s.deleteUserCodes(s.users[userID], userID)
	// Apple token'ı silinmez, Apple'da iptal edilmek üzere kuyruğa taşınır.
	s.queueAppleRevocationLocked(userID)
	delete(s.users, userID)
	return nil
}

// applyDocs önce upsert'leri, sonra silmeleri uygular; silinen sayısını döndürür.
func applyDocs[T any](docs []memDoc, upserts []T, id func(T) string, deletes []string) ([]memDoc, int, error) {
	next, err := upsertDocs(docs, upserts, id)
	if err != nil {
		return nil, 0, err
	}
	next, n := deleteDocs(next, deletes)
	return next, n, nil
}

// upsertDocs kaydı kimliğiyle değiştirir (yeri korunur) ya da sona ekler.
// Verilen dilim değiştirilmez.
func upsertDocs[T any](docs []memDoc, items []T, id func(T) string) ([]memDoc, error) {
	out := slices.Clone(docs)
	for _, it := range items {
		raw, err := bson.Marshal(it)
		if err != nil {
			return nil, err
		}
		key := id(it)
		if i := slices.IndexFunc(out, func(d memDoc) bool { return d.id == key }); i >= 0 {
			out[i].raw = raw
		} else {
			out = append(out, memDoc{id: key, raw: raw})
		}
	}
	return out, nil
}

// deleteDocs kimlikleri siler; yalnızca gerçekten silineni sayar.
func deleteDocs(docs []memDoc, ids []string) ([]memDoc, int) {
	if len(ids) == 0 {
		return docs, 0
	}
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		drop[id] = true
	}
	out := make([]memDoc, 0, len(docs))
	for _, d := range docs {
		if !drop[d.id] {
			out = append(out, d)
		}
	}
	return out, len(docs) - len(out)
}

func readDocs[T any](docs []memDoc) ([]T, error) {
	out := make([]T, 0, len(docs))
	for _, d := range docs {
		var v T
		if err := bson.Unmarshal(d.raw, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
