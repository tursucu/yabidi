package storetest

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İnceleme hesabı işareti ve denetim kaydı (docs/launch/app-review.md §4).

func runReview(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("IncelemeHesabiIsareti", func(t *testing.T) { testReviewAccountFlag(t, newStore(t)) })
	t.Run("IncelemeDenetimKaydi", func(t *testing.T) { testReviewLogins(t, newStore(t)) })
	t.Run("SonOturum", func(t *testing.T) { testLastSessionAt(t, newStore(t)) })
}

func testLastSessionAt(t *testing.T, s store.Store) {
	ctx := context.Background()
	u, other := mustUser(t, s, "last-session"), mustUser(t, s, "last-session-other")
	if at, err := s.LastSessionAt(ctx, u.ID); err != nil || !at.IsZero() {
		t.Fatalf("oturum yokken sıfır: %v %v", at, err)
	}
	family := store.NewID()
	for i, at := range []time.Time{t0.Add(-2 * time.Hour), t0.Add(-30 * time.Minute), t0.Add(-time.Hour)} {
		sess := store.Session{ID: store.NewID(), UserID: u.ID, FamilyID: family, TokenHash: fmt.Sprintf("%064d", i),
			CreatedAt: at, ExpiresAt: at.Add(24 * time.Hour)}
		if err := s.CreateSession(ctx, sess); err != nil {
			t.Fatal(err)
		}
	}
	later := store.Session{ID: store.NewID(), UserID: other.ID, FamilyID: store.NewID(), TokenHash: fmt.Sprintf("%064d", 9),
		CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)}
	if err := s.CreateSession(ctx, later); err != nil {
		t.Fatal(err)
	}
	if at, err := s.LastSessionAt(ctx, u.ID); err != nil || !at.Equal(t0.Add(-30*time.Minute)) {
		t.Fatalf("en son oturum: %v %v", at, err)
	}
}

func boolPtr(v bool) *bool { return &v }

func testReviewAccountFlag(t *testing.T, s store.Store) {
	ctx := context.Background()
	const addr = "review-us@yabidi.com"
	// İzin listesindeki adresle giriş işaretler; işaret okunan kayıtta da durur.
	u := upsert(t, s, store.ProviderEmail, addr, store.Profile{Email: addr, EmailVerified: true, ReviewAccount: boolPtr(true)})
	if read, err := s.GetUser(ctx, u.ID); err != nil || !u.ReviewAccount || !read.ReviewAccount {
		t.Fatalf("işaretlenmeli: %+v %+v %v", u, read, err)
	}
	// nil dokunmaz (Apple, Google ve eski girişler).
	u = upsert(t, s, store.ProviderEmail, addr, store.Profile{Email: addr, EmailVerified: true})
	if !u.ReviewAccount {
		t.Fatalf("nil işarete dokunmamalı: %+v", u)
	}
	// Kullanıcı adını uygulamada değiştirmiş olsa da işaret yazılır.
	if _, err := s.SetUserName(ctx, u.ID, "Alex", "Rivera", t0); err != nil {
		t.Fatal(err)
	}
	// Adres listeden çıkınca normal kodlu giriş işareti kaldırır.
	u = upsert(t, s, store.ProviderEmail, addr, store.Profile{Email: addr, EmailVerified: true, ReviewAccount: boolPtr(false)})
	if read, err := s.GetUser(ctx, u.ID); err != nil || u.ReviewAccount || read.ReviewAccount || read.GivenName != "Alex" {
		t.Fatalf("işaret kalkmalı, ad korunmalı: %+v %+v %v", u, read, err)
	}
	// Başka kullanıcılar etkilenmez.
	other := upsert(t, s, store.ProviderEmail, "kisi@ornek.com", store.Profile{Email: "kisi@ornek.com", EmailVerified: true, ReviewAccount: boolPtr(false)})
	if other.ReviewAccount {
		t.Fatalf("başka kullanıcı işaretlenmemeli: %+v", other)
	}
}

func testReviewLogins(t *testing.T, s store.Store) {
	ctx := context.Background()
	uid := store.NewID()
	rows := []store.ReviewLogin{
		{At: t0.Add(-2 * time.Hour), Account: "aaaa", Email: "r***@yabidi.com", Result: store.ReviewLoginWrongCode, IP: "203.0.113.7"},
		{At: t0.Add(-10 * time.Minute), Account: "aaaa", Email: "r***@yabidi.com", Result: store.ReviewLoginWrongCode},
		{At: t0.Add(-5 * time.Minute), Account: "aaaa", Email: "r***@yabidi.com", Result: store.ReviewLoginOK, UserID: &uid,
			UserAgent: "Yabidi/42 CFNetwork", AppVersion: "1.0 (42)", RequestID: "req-1"},
		{At: t0.Add(-1 * time.Minute), Account: "bbbb", Email: "r***@yabidi.com", Result: store.ReviewLoginWrongCode},
		{At: t0.Add(-30 * time.Minute), Account: "aaaa", Email: "r***@yabidi.com", Result: store.ReviewLoginLocked},
		{At: t0.Add(-20 * time.Minute), Account: "aaaa", Email: "r***@yabidi.com", Result: store.ReviewLoginUnlocked},
	}
	for _, r := range rows {
		if err := s.AddReviewLogin(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ReviewLoginsSince(ctx, "aaaa", t0.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{store.ReviewLoginLocked, store.ReviewLoginUnlocked, store.ReviewLoginWrongCode, store.ReviewLoginOK}
	if len(got) != len(want) {
		t.Fatalf("satırlar: %+v", got)
	}
	for i, r := range got {
		if r.Result != want[i] || r.Account != "aaaa" {
			t.Fatalf("sıra %d: %+v", i, got)
		}
	}
	ok := got[3]
	if ok.UserID == nil || *ok.UserID != uid || ok.UserAgent != "Yabidi/42 CFNetwork" || ok.AppVersion != "1.0 (42)" ||
		ok.RequestID != "req-1" || !ok.At.Equal(t0.Add(-5*time.Minute)) || ok.ID.IsZero() {
		t.Fatalf("başarılı satır: %+v", ok)
	}
	latest, err := s.LatestReviewLogin(ctx, "aaaa", store.ReviewLoginWrongCode)
	if err != nil || !latest.At.Equal(t0.Add(-10*time.Minute)) {
		t.Fatalf("en yeni yanlış kod: %+v %v", latest, err)
	}
	if _, err := s.LatestReviewLogin(ctx, "bbbb", store.ReviewLoginLocked); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("kilit yok: %v", err)
	}
	// Denetim kaydı kullanıcı verisi değildir: hesap silinse de kalır.
	u := mustUser(t, s, "review-delete")
	if err := s.AddReviewLogin(ctx, store.ReviewLogin{At: t0, Account: "cccc", Email: "r***@yabidi.com", Result: store.ReviewLoginOK, UserID: &u.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if rows, err := s.ReviewLoginsSince(ctx, "cccc", t0.Add(-time.Minute)); err != nil || len(rows) != 1 {
		t.Fatalf("silmeden sonra denetim satırı kalmalı: %+v %v", rows, err)
	}
}
