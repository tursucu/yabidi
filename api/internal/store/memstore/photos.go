package memstore

import (
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Profil fotoğrafları: kullanıcı başına tek kayıt (Mongo'da userPhotos, _id = kullanıcı).

func (s *Store) Photo(_ context.Context, userID store.ID, withData bool) (store.Photo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.photos[userID]
	if !ok {
		return store.Photo{}, store.ErrNotFound
	}
	if withData {
		p.Data = slices.Clone(p.Data)
	} else {
		p.Data = nil
	}
	return p, nil
}

func (s *Store) PutPhoto(_ context.Context, p store.Photo) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.photos[p.UserID]; ok && p.Source == store.PhotoSourceGoogle && cur.Source != store.PhotoSourceGoogle {
		return false, nil
	}
	p.Data = slices.Clone(p.Data)
	if p.Version == "" {
		p.Version = store.PhotoVersion(p.Data)
	}
	p.UpdatedAt = ms(p.UpdatedAt)
	s.photos[p.UserID] = p
	return true, nil
}

func (s *Store) RemovePhoto(_ context.Context, userID store.ID, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.photos[userID] = store.Photo{UserID: userID, Source: store.PhotoSourceUser, UpdatedAt: ms(now)}
	return nil
}
