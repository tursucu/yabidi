package memstore

import (
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Asistan ayarları (kullanıcı başına tek kayıt) ve sohbet bildirimleri.

func (s *Store) AssistantSettings(_ context.Context, userID store.ID) (store.AssistantSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.assistantLocked(userID), nil
}

func (s *Store) assistantLocked(userID store.ID) store.AssistantSettings {
	a, ok := s.assistant[userID]
	if !ok {
		return store.AssistantSettings{UserID: userID}
	}
	return a
}

func (s *Store) SetAIConsent(_ context.Context, userID store.ID, version string, now time.Time) (store.AssistantSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.assistantLocked(userID)
	at := ms(now)
	a.ConsentVersion, a.ConsentAt, a.UpdatedAt = version, &at, at
	s.assistant[userID] = a
	return a, nil
}

func (s *Store) WithdrawAIConsent(_ context.Context, userID store.ID, now time.Time) (store.AssistantSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.assistantLocked(userID)
	at := ms(now)
	a.ConsentVersion, a.ConsentAt, a.ConsentWithdrawnAt, a.UpdatedAt = "", nil, &at, at
	s.assistant[userID] = a
	return a, nil
}

func (s *Store) ClaimAIIntro(_ context.Context, userID store.ID, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.assistantLocked(userID)
	if a.IntroUsedAt != nil {
		return false, nil
	}
	at := ms(now)
	a.IntroUsedAt, a.UpdatedAt = &at, at
	s.assistant[userID] = a
	return true, nil
}

func (s *Store) CreateChatReport(_ context.Context, r store.ChatReport) (store.ChatReport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.ID.IsZero() {
		r.ID = store.NewID()
	}
	if r.Status == "" {
		r.Status = store.ReportOpen
	}
	r.CreatedAt = ms(r.CreatedAt)
	s.reports = append(s.reports, r)
	return r, nil
}

func (s *Store) ChatReports(_ context.Context, userID store.ID) ([]store.ChatReport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.ChatReport
	for _, r := range slices.Backward(s.reports) {
		if r.UserID == userID {
			out = append(out, r)
		}
	}
	return out, nil
}
