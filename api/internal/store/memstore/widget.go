package memstore

import (
	"context"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// ---- Widget token'ları ----

func (s *Store) PutWidgetToken(_ context.Context, t store.WidgetToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, other := range s.widgets {
		if other.TokenHash == t.TokenHash {
			return store.ErrBusy
		}
	}
	s.deleteWidgetTokens(t.UserID, t.FamilyID)
	t.CreatedAt, t.ExpiresAt = ms(t.CreatedAt), ms(t.ExpiresAt)
	s.widgets[t.ID] = t
	return nil
}

func (s *Store) WidgetTokenByHash(_ context.Context, tokenHash string) (store.WidgetToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.widgets {
		if t.TokenHash == tokenHash {
			return t, nil
		}
	}
	return store.WidgetToken{}, store.ErrNotFound
}

func (s *Store) SessionFamily(_ context.Context, userID, sessionID store.ID) (store.ID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[sessionID]
	if !ok || sess.UserID != userID {
		return store.ID{}, store.ErrNotFound
	}
	return sess.FamilyID, nil
}

func (s *Store) FamilyActive(_ context.Context, userID, familyID store.ID, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.sessions {
		if sess.UserID == userID && sess.FamilyID == familyID && sess.RevokedAt == nil && sess.ExpiresAt.After(now) {
			return true, nil
		}
	}
	return false, nil
}

// deleteWidgetTokens ailenin widget token'larını siler (kilit çağıranda).
func (s *Store) deleteWidgetTokens(userID, familyID store.ID) {
	for id, t := range s.widgets {
		if t.UserID == userID && t.FamilyID == familyID {
			delete(s.widgets, id)
		}
	}
}
