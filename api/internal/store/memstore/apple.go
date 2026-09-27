package memstore

import (
	"bytes"
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Sign in with Apple yenileme token'ları ve iptal kuyruğu (store/apple.go).

func (s *Store) PutAppleToken(_ context.Context, t store.AppleToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.UpdatedAt = ms(t.UpdatedAt)
	s.appleTokens[t.UserID] = t
	return nil
}

func (s *Store) AppleToken(_ context.Context, userID store.ID) (store.AppleToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.appleTokens[userID]
	if !ok {
		return store.AppleToken{}, store.ErrNotFound
	}
	return t, nil
}

func (s *Store) DueAppleRevocations(_ context.Context, now time.Time, limit int) ([]store.AppleRevocation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.AppleRevocation
	for _, r := range s.appleRevocations {
		if !r.NextAt.After(now) {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b store.AppleRevocation) int {
		if c := a.NextAt.Compare(b.NextAt); c != 0 {
			return c
		}
		return bytes.Compare(a.ID[:], b.ID[:]) // Mongo'daki _id sırası
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Store) UpdateAppleRevocation(_ context.Context, r store.AppleRevocation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.appleRevocations[r.ID]
	if !ok {
		return nil
	}
	cur.Attempts, cur.NextAt, cur.LastError = r.Attempts, ms(r.NextAt), r.LastError
	s.appleRevocations[r.ID] = cur
	return nil
}

func (s *Store) DeleteAppleRevocation(_ context.Context, id store.ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.appleRevocations, id)
	return nil
}

// queueAppleRevocationLocked hesap silinirken token'ı iptal kuyruğuna taşır;
// kuyruktaki iş korunur. s.mu tutulurken çağrılır.
func (s *Store) queueAppleRevocationLocked(userID store.ID) {
	t, ok := s.appleTokens[userID]
	if !ok {
		return
	}
	if _, queued := s.appleRevocations[userID]; !queued {
		now := ms(time.Now())
		s.appleRevocations[userID] = store.AppleRevocation{ID: userID, Sealed: t.Sealed, NextAt: now, CreatedAt: now}
	}
	delete(s.appleTokens, userID)
}
