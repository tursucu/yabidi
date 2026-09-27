package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// testWidgetTokens widget token'larının kuralları: ailede tek token, aile
// iptalinde ve kullanıcı silinince gider, başka kullanıcıya dokunulmaz.
func testWidgetTokens(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "user-w")
	other := mustUser(t, s, "user-w2")
	fam1, fam2 := store.NewID(), store.NewID()
	for i, sess := range []store.Session{
		{ID: store.NewID(), UserID: u.ID, FamilyID: fam1, TokenHash: hash64("w1")},
		{ID: store.NewID(), UserID: u.ID, FamilyID: fam2, TokenHash: hash64("w2")},
		{ID: store.NewID(), UserID: other.ID, FamilyID: fam1, TokenHash: hash64("w3")},
	} {
		sess.CreatedAt, sess.ExpiresAt = t0, t0.Add(24*time.Hour)
		if err := s.CreateSession(ctx, sess); err != nil {
			t.Fatalf("oturum %d: %v", i, err)
		}
		if i == 0 {
			fam, err := s.SessionFamily(ctx, u.ID, sess.ID)
			if err != nil || fam != fam1 {
				t.Fatalf("oturumun ailesi: %v %v", fam, err)
			}
			if _, err := s.SessionFamily(ctx, other.ID, sess.ID); !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("başka kullanıcının oturumu: %v", err)
			}
		}
	}
	if _, err := s.SessionFamily(ctx, u.ID, store.NewID()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan oturum: %v", err)
	}

	put := func(user store.User, fam store.ID, seed string) store.WidgetToken {
		t.Helper()
		w := store.WidgetToken{ID: store.NewID(), UserID: user.ID, FamilyID: fam, TokenHash: hash64(seed),
			Scope: store.WidgetScope, CreatedAt: t0.Add(123456 * time.Nanosecond), ExpiresAt: t0.Add(30 * 24 * time.Hour)}
		if err := s.PutWidgetToken(ctx, w); err != nil {
			t.Fatal(err)
		}
		return w
	}
	exists := func(seed string) bool {
		t.Helper()
		_, err := s.WidgetTokenByHash(ctx, hash64(seed))
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			t.Fatal(err)
		}
		return err == nil
	}

	a := put(u, fam1, "a")
	got, err := s.WidgetTokenByHash(ctx, hash64("a"))
	if err != nil || got.ID != a.ID || got.UserID != u.ID || got.FamilyID != fam1 || got.Scope != store.WidgetScope ||
		!got.CreatedAt.Equal(t0) || !got.ExpiresAt.Equal(a.ExpiresAt) {
		t.Fatalf("widget token'ı: %+v %v", got, err)
	}
	// Aynı aileye yenisi: eskisi silinir. Başka aile ve başka kullanıcı etkilenmez.
	c := put(u, fam2, "c")
	d := put(other, fam1, "d")
	put(u, fam1, "b")
	if exists("a") || !exists("b") || !exists("c") || !exists("d") {
		t.Fatal("ailede tek token olmalı; başka aile ve kullanıcı kalmalı")
	}

	if ok, err := s.FamilyActive(ctx, u.ID, fam1, t0); err != nil || !ok {
		t.Fatalf("aile etkin olmalı: %v", err)
	}
	if ok, _ := s.FamilyActive(ctx, u.ID, fam1, t0.Add(25*time.Hour)); ok {
		t.Fatal("süresi dolan aile etkin olmamalı")
	}
	if ok, _ := s.FamilyActive(ctx, u.ID, store.NewID(), t0); ok {
		t.Fatal("olmayan aile etkin olmamalı")
	}
	// Aile iptali (çıkış, tekrar kullanım) ailenin widget token'ını siler.
	if err := s.RevokeSessionFamily(ctx, u.ID, fam1, t0); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.FamilyActive(ctx, u.ID, fam1, t0); ok {
		t.Fatal("iptal edilen aile etkin olmamalı")
	}
	if exists("b") || !exists("c") || !exists("d") {
		t.Fatal("yalnızca iptal edilen ailenin token'ı silinmeli")
	}
	if ok, _ := s.FamilyActive(ctx, other.ID, fam1, t0); !ok {
		t.Fatal("başka kullanıcının aynı kimlikli ailesi etkilenmemeli")
	}

	// Kullanıcı silinince widget token'ları da gider.
	if err := s.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if exists("c") || !exists("d") {
		t.Fatalf("silinen kullanıcının token'ı gitmeli, diğeri kalmalı (%s, %s)", c.ID.Hex(), d.ID.Hex())
	}
}
