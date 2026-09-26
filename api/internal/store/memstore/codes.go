package memstore

import (
	"context"
	"slices"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Doğrulama kodları: amaç + hedef başına tek kayıt; eşzamanlılık Mongo'daki
// gibi _id ve codeHash karşılaştırmasıyla.

func codeKey(purpose, target string) string { return purpose + "\x00" + target }

func cloneCode(c store.VerificationCode) store.VerificationCode {
	c.Sends = slices.Clone(c.Sends)
	if c.UserID != nil {
		id := *c.UserID
		c.UserID = &id
	}
	return c
}

func normalizeCode(c store.VerificationCode) store.VerificationCode {
	c = cloneCode(c)
	c.SentAt, c.ExpiresAt, c.PurgeAt = ms(c.SentAt), ms(c.ExpiresAt), ms(c.PurgeAt)
	for i, t := range c.Sends {
		c.Sends[i] = ms(t)
	}
	if c.Sends == nil {
		c.Sends = []time.Time{}
	}
	return c
}

func (s *Store) VerificationCode(_ context.Context, purpose, target string) (store.VerificationCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.codes[codeKey(purpose, target)]
	if !ok {
		return store.VerificationCode{}, store.ErrNotFound
	}
	return cloneCode(c), nil
}

func (s *Store) SaveVerificationCode(_ context.Context, c store.VerificationCode, prev *store.VerificationCode) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := codeKey(c.Purpose, c.Target)
	cur, exists := s.codes[key]
	if prev == nil {
		if exists {
			return false, nil
		}
		if c.ID.IsZero() {
			c.ID = store.NewID()
		}
		s.codes[key] = normalizeCode(c)
		return true, nil
	}
	if !exists || cur.ID != prev.ID || cur.CodeHash != prev.CodeHash {
		return false, nil
	}
	c.ID = cur.ID
	s.codes[key] = normalizeCode(c)
	return true, nil
}

// current kayıt hâlâ c ise (aynı _id ve codeHash) onu döndürür.
func (s *Store) current(c store.VerificationCode) (string, store.VerificationCode, bool) {
	key := codeKey(c.Purpose, c.Target)
	cur, ok := s.codes[key]
	return key, cur, ok && cur.ID == c.ID && cur.CodeHash == c.CodeHash
}

func (s *Store) AddCodeAttempt(_ context.Context, c store.VerificationCode, max int) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, cur, ok := s.current(c)
	if !ok || cur.Attempts >= max {
		return 0, false, nil
	}
	cur.Attempts++
	s.codes[key] = cur
	return cur.Attempts, true, nil
}

func (s *Store) DeleteVerificationCode(_ context.Context, c store.VerificationCode) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, _, ok := s.current(c)
	if !ok {
		return false, nil
	}
	delete(s.codes, key)
	return true, nil
}

// deleteUserCodes kullanıcının telefon kodlarını ve (e-posta kullanıcısıysa)
// adresine giden giriş kodunu siler. Kilit çağıranda.
func (s *Store) deleteUserCodes(u store.User, userID store.ID) {
	for key, c := range s.codes {
		mine := c.UserID != nil && *c.UserID == userID
		login := u.Provider == store.ProviderEmail && c.Purpose == store.CodeEmail && c.Target == u.ProviderSub
		if mine || login {
			delete(s.codes, key)
		}
	}
}
