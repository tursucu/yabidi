package memstore

import (
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İnceleme hesabı girişlerinin denetim kaydı (store/review.go). Kullanıcı
// verisi değildir: DeleteUserData silmez.

func (s *Store) AddReviewLogin(_ context.Context, r store.ReviewLogin) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.ID.IsZero() {
		r.ID = store.NewID()
	}
	r.At = ms(r.At)
	if r.UserID != nil {
		id := *r.UserID
		r.UserID = &id
	}
	s.reviewLogins = append(s.reviewLogins, r)
	return nil
}

func (s *Store) ReviewLoginsSince(_ context.Context, account string, since time.Time) ([]store.ReviewLogin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.ReviewLogin
	for _, r := range s.reviewLogins {
		if r.Account == account && !r.At.Before(since) {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b store.ReviewLogin) int { return a.At.Compare(b.At) })
	return out, nil
}

func (s *Store) LastSessionAt(_ context.Context, userID store.ID) (time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var last time.Time
	for _, sess := range s.sessions {
		if sess.UserID == userID && sess.CreatedAt.After(last) {
			last = sess.CreatedAt
		}
	}
	return last, nil
}

func (s *Store) LatestReviewLogin(_ context.Context, account, result string) (store.ReviewLogin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var latest *store.ReviewLogin
	for i := range s.reviewLogins {
		r := &s.reviewLogins[i]
		if r.Account == account && r.Result == result && (latest == nil || !r.At.Before(latest.At)) {
			latest = r
		}
	}
	if latest == nil {
		return store.ReviewLogin{}, store.ErrNotFound
	}
	return *latest, nil
}
