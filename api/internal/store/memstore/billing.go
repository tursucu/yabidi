package memstore

import (
	"context"
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// App Store abonelikleri (Mongo'da appStoreSubscriptions ve appStoreNotifications).

type billingData struct {
	subs          map[string]store.Subscription // subKey(ortam, özgün işlem) → kayıt
	notifications map[string]store.AppStoreNotification
}

func newBillingData() billingData {
	return billingData{subs: map[string]store.Subscription{}, notifications: map[string]store.AppStoreNotification{}}
}

func subKey(environment, originalTransactionID string) string {
	return environment + "\x00" + originalTransactionID
}

func cloneSubscription(s store.Subscription) store.Subscription {
	if s.UserID != nil {
		id := *s.UserID
		s.UserID = &id
	}
	s.RevokedAt = cloneTime(s.RevokedAt)
	s.GracePeriodExpiresAt = cloneTime(s.GracePeriodExpiresAt)
	if s.RevocationReason != nil {
		r := *s.RevocationReason
		s.RevocationReason = &r
	}
	return s
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := ms(*t)
	return &v
}

func (s *Store) Subscription(_ context.Context, environment, originalTransactionID string) (store.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub, ok := s.billing.subs[subKey(environment, originalTransactionID)]
	if !ok {
		return store.Subscription{}, store.ErrNotFound
	}
	return cloneSubscription(sub), nil
}

func (s *Store) PutSubscription(_ context.Context, sub store.Subscription) (store.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := subKey(sub.Environment, sub.OriginalTransactionID)
	cur, exists := s.billing.subs[key]
	switch {
	case sub.Version == 0 && exists:
		return store.Subscription{}, store.ErrConflict
	case sub.Version != 0 && (!exists || cur.Version != sub.Version):
		return store.Subscription{}, store.ErrConflict
	}
	if sub.ID.IsZero() {
		sub.ID = store.NewID()
	}
	if exists {
		sub.ID, sub.CreatedAt = cur.ID, cur.CreatedAt
	}
	sub.Version++
	sub.PurchaseDate, sub.ExpiresAt = ms(sub.PurchaseDate), ms(sub.ExpiresAt)
	sub.TransactionSignedAt, sub.RenewalSignedAt = ms(sub.TransactionSignedAt), ms(sub.RenewalSignedAt)
	sub.CreatedAt, sub.UpdatedAt = ms(sub.CreatedAt), ms(sub.UpdatedAt)
	sub = cloneSubscription(sub)
	s.billing.subs[key] = sub
	return cloneSubscription(sub), nil
}

func (s *Store) UserSubscriptions(_ context.Context, userID store.ID, token string) ([]store.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.Subscription
	for _, sub := range s.billing.subs {
		if ownedBy(sub, userID, token) {
			out = append(out, cloneSubscription(sub))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExpiresAt.After(out[j].ExpiresAt) })
	return out, nil
}

// ownedBy kayıt kullanıcınınsa true: token'ı onunki ya da token'sız ve ona bağlı.
func ownedBy(sub store.Subscription, userID store.ID, token string) bool {
	if sub.AppAccountToken != "" {
		return token != "" && sub.AppAccountToken == token
	}
	return sub.UserID != nil && *sub.UserID == userID
}

func (s *Store) AppStoreNotificationSeen(_ context.Context, uuid string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.billing.notifications[uuid]
	return ok, nil
}

func (s *Store) RecordAppStoreNotification(_ context.Context, n store.AppStoreNotification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.billing.notifications[n.UUID]; ok {
		return nil
	}
	n.SignedAt, n.ReceivedAt = ms(n.SignedAt), ms(n.ReceivedAt)
	s.billing.notifications[n.UUID] = n
	return nil
}

func (s *Store) AIUsage(_ context.Context, userID store.ID) (store.AIUsage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := profileLocked(s.finance[userID])
	if err != nil {
		return store.AIUsage{}, err
	}
	return store.AIUsageOf(p), nil
}

// deleteUserBillingLocked kullanıcının abonelik kayıtlarını ve bunların bildirim kayıtlarını siler (kilit
// tutulurken). Başka kullanıcının token'ına geçmiş kayıtta yalnızca bu kullanıcıya bağ kaldırılır.
func (s *Store) deleteUserBillingLocked(userID store.ID) {
	token := store.AppAccountToken(userID)
	for key, sub := range s.billing.subs {
		if !ownedBy(sub, userID, token) {
			if sub.UserID != nil && *sub.UserID == userID {
				sub.UserID = nil
				s.billing.subs[key] = sub
			}
			continue
		}
		delete(s.billing.subs, key)
		for id, n := range s.billing.notifications {
			if n.Environment == sub.Environment && n.OriginalTransactionID == sub.OriginalTransactionID {
				delete(s.billing.notifications, id)
			}
		}
	}
}
