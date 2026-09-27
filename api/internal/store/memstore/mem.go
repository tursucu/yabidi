// Package memstore store arayüzlerinin bellek içi uygulamasıdır. Testlerde ve
// eval koşucusunda kullanılır. Mongo uygulamasıyla aynı kuralları izler:
// her kullanıcı verisi erişimi userID ile süzülür.
package memstore

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Store bellek içi depodur.
type Store struct {
	mu         sync.Mutex
	users      map[store.ID]store.User
	sessions   map[store.ID]store.Session
	convs      map[store.ID]store.Conversation
	messages   map[store.ID][]store.Message // conversationID → mesajlar (seq sırasında)
	memory     map[store.ID][]store.MemoryItem
	tombstones map[store.ID]map[string]bool
	finance    map[store.ID]financeData
	codes      map[string]store.VerificationCode // codeKey(amaç, hedef) → kayıt
	devices    map[store.ID][]store.Device       // kullanıcı → cihazlar (ilk kayıt sırasında)
	reminders  map[store.ID]map[string]time.Time // kullanıcı → anahtar → açılma anı
	photos     map[store.ID]store.Photo          // kullanıcı → profil fotoğrafı
	assistant  map[store.ID]store.AssistantSettings
	reports    []store.ChatReport // eklenme sırasında
	// reviewLogins inceleme girişlerinin denetim satırları (eklenme sırasında).
	reviewLogins []store.ReviewLogin
	// Apple yenileme token'ları (kullanıcı → şifreli token) ve iptal kuyruğu.
	appleTokens      map[store.ID]store.AppleToken
	appleRevocations map[store.ID]store.AppleRevocation
	// widgets widget token kimliği → kayıt.
	widgets map[store.ID]store.WidgetToken
	billing billingData // App Store abonelikleri (billing.go)
}

var _ store.Store = (*Store)(nil)

// New boş depo açar.
func New() *Store {
	return &Store{
		users:      map[store.ID]store.User{},
		sessions:   map[store.ID]store.Session{},
		convs:      map[store.ID]store.Conversation{},
		messages:   map[store.ID][]store.Message{},
		memory:     map[store.ID][]store.MemoryItem{},
		tombstones: map[store.ID]map[string]bool{},
		finance:    map[store.ID]financeData{},
		codes:      map[string]store.VerificationCode{},
		devices:    map[store.ID][]store.Device{},
		reminders:  map[store.ID]map[string]time.Time{},
		photos:     map[store.ID]store.Photo{},
		assistant:  map[store.ID]store.AssistantSettings{},
		billing:    newBillingData(),

		appleTokens:      map[store.ID]store.AppleToken{},
		appleRevocations: map[store.ID]store.AppleRevocation{},
		widgets:          map[store.ID]store.WidgetToken{},
	}
}

func (s *Store) Ping(context.Context) error  { return nil }
func (s *Store) Close(context.Context) error { return nil }

func ms(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }

// ---- Kimlik ----

func (s *Store) UpsertUser(_ context.Context, provider, sub string, p store.Profile, now time.Time) (store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now = ms(now)
	for id, u := range s.users {
		if u.Provider == provider && u.ProviderSub == sub {
			u.UpdatedAt, u.LastLoginAt = now, now
			store.ApplyProfile(&u, p)
			s.users[id] = u
			return cloneUser(u), nil
		}
	}
	u := store.User{ID: store.NewID(), Provider: provider, ProviderSub: sub, CreatedAt: now, UpdatedAt: now, LastLoginAt: now}
	store.ApplyProfile(&u, p)
	s.users[u.ID] = u
	return cloneUser(u), nil
}

func (s *Store) SetUserName(_ context.Context, userID store.ID, given, family string, now time.Time) (store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	u.GivenName, u.FamilyName = store.CleanName(given), store.CleanName(family)
	u.DisplayName = store.JoinName(u.GivenName, u.FamilyName)
	u.NameSetByUser = true
	u.UpdatedAt = ms(now)
	s.users[userID] = u
	// Yazılmış selamlama adı silinir: selamlama yeniden adı izler.
	if f, ok := s.finance[userID]; ok && f.profile != nil {
		var p store.FinanceProfilePatch
		if err := bson.Unmarshal(f.profile, &p); err != nil {
			return store.User{}, err
		}
		if p.UserName != nil {
			p.UserName = nil
			raw, err := bson.Marshal(p)
			if err != nil {
				return store.User{}, err
			}
			f.profile = raw
			s.finance[userID] = f
		}
	}
	return cloneUser(u), nil
}

func (s *Store) SetUserEmail(_ context.Context, userID store.ID, email string, now time.Time) (store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	if u.Provider == store.ProviderEmail {
		for id, other := range s.users {
			if id != userID && other.Provider == store.ProviderEmail && other.ProviderSub == email {
				return store.User{}, store.ErrTaken
			}
		}
		u.ProviderSub = email
	} else {
		u.EmailSetByUser = true
	}
	u.Email, u.EmailVerified = email, true
	u.UpdatedAt = ms(now)
	s.users[userID] = u
	return cloneUser(u), nil
}

func (s *Store) GetUser(_ context.Context, userID store.ID) (store.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[userID]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return cloneUser(u), nil
}

// cloneUser dönen kaydı depodakinden ayırır (User'da işaretçi alan yok; kopya yeter).
func cloneUser(u store.User) store.User { return u }

func (s *Store) CreateSession(_ context.Context, sess store.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, other := range s.sessions {
		if other.TokenHash == sess.TokenHash {
			return store.ErrBusy
		}
	}
	sess.CreatedAt, sess.ExpiresAt = ms(sess.CreatedAt), ms(sess.ExpiresAt)
	s.sessions[sess.ID] = sess
	return nil
}

func (s *Store) SessionByTokenHash(_ context.Context, tokenHash string) (store.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.sessions {
		if sess.TokenHash == tokenHash {
			return sess, nil
		}
	}
	return store.Session{}, store.ErrNotFound
}

func (s *Store) MarkSessionRotated(_ context.Context, userID, sessionID store.ID, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[sessionID]
	if !ok || sess.UserID != userID || sess.RotatedAt != nil || sess.RevokedAt != nil {
		return false, nil
	}
	t := ms(now)
	sess.RotatedAt = &t
	s.sessions[sessionID] = sess
	return true, nil
}

func (s *Store) RevokeSessionFamily(_ context.Context, userID, familyID store.ID, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := ms(now)
	for id, sess := range s.sessions {
		if sess.UserID == userID && sess.FamilyID == familyID && sess.RevokedAt == nil {
			sess.RevokedAt = &t
			s.sessions[id] = sess
		}
	}
	s.deleteWidgetTokens(userID, familyID)
	return nil
}

func (s *Store) SessionActive(_ context.Context, userID, sessionID store.ID, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[sessionID]
	return ok && sess.UserID == userID && sess.RevokedAt == nil && sess.ExpiresAt.After(now), nil
}

// ---- Sohbetler ----

func (s *Store) CreateConversation(_ context.Context, userID store.ID, title string, now time.Time) (store.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now = ms(now)
	c := store.Conversation{ID: store.NewID(), UserID: userID, Title: title, CreatedAt: now, UpdatedAt: now}
	s.convs[c.ID] = c
	return c, nil
}

func (s *Store) conv(userID, convID store.ID) (store.Conversation, error) {
	c, ok := s.convs[convID]
	if !ok || c.UserID != userID {
		return store.Conversation{}, store.ErrNotFound
	}
	return c, nil
}

func (s *Store) GetConversation(_ context.Context, userID, convID store.ID) (store.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conv(userID, convID)
}

func (s *Store) ListConversations(_ context.Context, userID store.ID, limit int, cursor string) ([]store.Conversation, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []store.Conversation
	for _, c := range s.convs {
		if c.UserID == userID {
			list = append(list, c)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if !list[i].UpdatedAt.Equal(list[j].UpdatedAt) {
			return list[i].UpdatedAt.After(list[j].UpdatedAt)
		}
		return list[i].ID.Hex() > list[j].ID.Hex()
	})
	if cursor != "" {
		t, id, err := store.DecodeConvCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		idx := len(list)
		for i, c := range list {
			if c.UpdatedAt.Before(t) || (c.UpdatedAt.Equal(t) && c.ID.Hex() < id.Hex()) {
				idx = i
				break
			}
		}
		list = list[idx:]
	}
	next := ""
	if len(list) > limit {
		list = list[:limit]
		last := list[len(list)-1]
		next = store.EncodeConvCursor(last.UpdatedAt, last.ID)
	}
	return list, next, nil
}

func (s *Store) LockConversation(_ context.Context, userID, convID store.ID, until, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.conv(userID, convID)
	if err != nil {
		return err
	}
	if c.LockedUntil != nil && c.LockedUntil.After(now) {
		return store.ErrBusy
	}
	u := ms(until)
	c.LockedUntil = &u
	s.convs[convID] = c
	return nil
}

func (s *Store) UnlockConversation(_ context.Context, userID, convID store.ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.conv(userID, convID)
	if err != nil {
		return nil
	}
	c.LockedUntil = nil
	s.convs[convID] = c
	return nil
}

func (s *Store) AppendMessages(_ context.Context, userID, convID store.ID, msgs []store.Message, now time.Time) ([]store.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.conv(userID, convID)
	if err != nil {
		return nil, err
	}
	now = ms(now)
	out := make([]store.Message, len(msgs))
	for i, m := range msgs {
		c.Seq++
		c.MessageCount++
		if m.HasUserText() {
			c.UserTurns++
		}
		if m.ID.IsZero() {
			m.ID = store.NewID()
		}
		m.UserID, m.ConversationID, m.Seq, m.CreatedAt = userID, convID, c.Seq, now
		m.Blocks = slices.Clone(m.Blocks)
		out[i] = m
	}
	c.UpdatedAt = now
	s.convs[convID] = c
	s.messages[convID] = append(s.messages[convID], out...)
	return slices.Clone(out), nil
}

func (s *Store) owned(userID, convID store.ID) []store.Message {
	var list []store.Message
	for _, m := range s.messages[convID] {
		if m.UserID == userID {
			list = append(list, m)
		}
	}
	return list
}

func (s *Store) RecentMessages(_ context.Context, userID, convID store.ID, limit int) ([]store.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.owned(userID, convID)
	if len(list) > limit {
		list = list[len(list)-limit:]
	}
	return slices.Clone(list), nil
}

func (s *Store) ListVisibleMessages(_ context.Context, userID, convID store.ID, limit int, cursor string) ([]store.Message, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var before int64 = -1
	if cursor != "" {
		seq, err := store.DecodeSeqCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		before = seq
	}
	all := s.owned(userID, convID)
	var list []store.Message
	for i := len(all) - 1; i >= 0; i-- {
		m := all[i]
		if !m.Visible || (before >= 0 && m.Seq >= before) {
			continue
		}
		list = append(list, m)
	}
	next := ""
	if len(list) > limit {
		list = list[:limit]
		next = store.EncodeSeqCursor(list[len(list)-1].Seq)
	}
	return list, next, nil
}

func (s *Store) UserTexts(_ context.Context, userID, convID store.ID, limit int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var users []store.Message
	for _, m := range s.owned(userID, convID) {
		if m.Role == store.RoleUser && m.Visible {
			users = append(users, m)
		}
	}
	if len(users) > limit {
		users = users[len(users)-limit:]
	}
	var out []string
	for _, m := range users {
		for _, b := range m.Blocks {
			if b.Type == store.BlockText && b.Origin == store.OriginMessage && b.Text != "" {
				out = append(out, b.Text)
			}
		}
	}
	return out, nil
}

func (s *Store) MarkExtracted(_ context.Context, userID, convID store.ID, turns int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.conv(userID, convID)
	if err != nil {
		return err
	}
	if turns > c.ExtractedTurns {
		c.ExtractedTurns = turns
		s.convs[convID] = c
	}
	return nil
}

func (s *Store) DeleteAllConversations(_ context.Context, userID store.ID) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int64
	for id, c := range s.convs {
		if c.UserID == userID {
			delete(s.convs, id)
			delete(s.messages, id)
			n++
		}
	}
	return n, nil
}

// PurgeDocumentBlocks bütün kullanıcıların before'dan önceki mesajlarında
// silinmemiş belge bloklarının metnini yer tutucuyla değiştirir. Blok dilimi
// kopyalanarak yazılır: daha önce döndürülmüş mesajlar değişmez.
func (s *Store) PurgeDocumentBlocks(_ context.Context, before time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before = ms(before) // Mongo'daki gibi milisaniye
	n := 0
	for _, list := range s.messages {
		for i, m := range list {
			if !m.CreatedAt.Before(before) {
				continue
			}
			var blocks []store.Block
			for j, b := range m.Blocks {
				if b.Origin != store.OriginDocument || b.Purged {
					continue
				}
				if blocks == nil {
					blocks = slices.Clone(m.Blocks)
				}
				blocks[j].Text, blocks[j].Purged = store.PurgedDocumentText, true
			}
			if blocks != nil {
				list[i].Blocks = blocks
				n++
			}
		}
	}
	return n, nil
}

// ---- Hafıza ----

func (s *Store) ListMemory(_ context.Context, userID store.ID) ([]store.MemoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]store.MemoryItem{}, s.memory[userID]...), nil
}

func (s *Store) ReplaceMemory(_ context.Context, userID store.ID, texts []string, convID *store.ID, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now = ms(now)
	existing := s.memory[userID]
	plan := store.PlanReplace(existing, texts, store.MaxMemoryItems)
	var kept []store.MemoryItem
	for _, it := range existing {
		if !slices.Contains(plan.Remove, it.ID) {
			kept = append(kept, it)
		}
	}
	for i, text := range plan.Add {
		kept = append(kept, store.MemoryItem{ID: store.NewID(), UserID: userID, Text: text, Hash: store.FactHash(text),
			ConversationID: convID, CreatedAt: now.Add(time.Duration(i) * time.Millisecond), UpdatedAt: now})
	}
	s.memory[userID] = kept
	return len(plan.Remove) > 0 || len(plan.Add) > 0, nil
}

func (s *Store) DeleteMemoryItem(_ context.Context, userID, itemID store.ID, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.memory[userID]
	for i, it := range items {
		if it.ID == itemID {
			s.memory[userID] = append(items[:i:i], items[i+1:]...)
			s.addTombstone(userID, it.Hash)
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) DeleteAllMemory(_ context.Context, userID store.ID, _ time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.memory[userID]
	for _, it := range items {
		s.addTombstone(userID, it.Hash)
	}
	delete(s.memory, userID)
	return int64(len(items)), nil
}

func (s *Store) addTombstone(userID store.ID, hash string) {
	if s.tombstones[userID] == nil {
		s.tombstones[userID] = map[string]bool{}
	}
	s.tombstones[userID][hash] = true
}

func (s *Store) MemoryTombstones(_ context.Context, userID store.ID) (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]bool{}
	for h := range s.tombstones[userID] {
		out[h] = true
	}
	return out, nil
}
