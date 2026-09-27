package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Sign in with Apple yenileme token'ları ve iptal kuyruğu (store/apple.go).

func runApple(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("AppleTokenlari", func(t *testing.T) { testAppleTokens(t, newStore(t)) })
	t.Run("AppleIptalKuyrugu", func(t *testing.T) { testAppleRevocationQueue(t, newStore(t)) })
}

func testAppleTokens(t *testing.T, s store.Store) {
	ctx := context.Background()
	a, b := mustUser(t, s, "apple-a"), mustUser(t, s, "apple-b")
	if _, err := s.AppleToken(ctx, a.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("token yok: %v", err)
	}
	for _, sealed := range []string{"v1.ilk", "v1.ikinci"} {
		if err := s.PutAppleToken(ctx, store.AppleToken{UserID: a.ID, Sealed: sealed, UpdatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.AppleToken(ctx, a.ID)
	if err != nil || got.Sealed != "v1.ikinci" || !got.UpdatedAt.Equal(t0) {
		t.Fatalf("son token: %+v %v", got, err)
	}
	if _, err := s.AppleToken(ctx, b.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("başka kullanıcının token'ı yok: %v", err)
	}
}

func testAppleRevocationQueue(t *testing.T, s store.Store) {
	ctx := context.Background()
	a, b := mustUser(t, s, "apple-del-a"), mustUser(t, s, "apple-del-b")
	for _, u := range []store.User{a, b} {
		if err := s.PutAppleToken(ctx, store.AppleToken{UserID: u.ID, Sealed: "v1." + u.ProviderSub, UpdatedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}
	// Silme token'ı iptal kuyruğuna taşır; tekrar silmek işi çoğaltmaz.
	for i := 0; i < 2; i++ {
		if err := s.DeleteUserData(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AppleToken(ctx, a.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("silinen kullanıcının token'ı kalmamalı: %v", err)
	}
	if _, err := s.AppleToken(ctx, b.ID); err != nil {
		t.Fatalf("başka kullanıcının token'ı kalmalı: %v", err)
	}
	far := time.Now().Add(time.Hour)
	due, err := s.DueAppleRevocations(ctx, far, 10)
	if err != nil || len(due) != 1 || due[0].ID != a.ID || due[0].Sealed != "v1.apple-del-a" || due[0].Attempts != 0 ||
		due[0].CreatedAt.IsZero() {
		t.Fatalf("kuyruk: %+v %v", due, err)
	}
	// Zamanı gelmemiş iş dönmez; deneme sonrası güncelleme yazılır.
	job := due[0]
	job.Attempts, job.NextAt, job.LastError = 1, far.Add(time.Hour), "apple: 503"
	if err := s.UpdateAppleRevocation(ctx, job); err != nil {
		t.Fatal(err)
	}
	if due, err := s.DueAppleRevocations(ctx, far, 10); err != nil || len(due) != 0 {
		t.Fatalf("zamanı gelmemiş iş dönmemeli: %+v %v", due, err)
	}
	due, err = s.DueAppleRevocations(ctx, far.Add(2*time.Hour), 10)
	if err != nil || len(due) != 1 || due[0].Attempts != 1 || due[0].LastError != "apple: 503" || due[0].Sealed != "v1.apple-del-a" {
		t.Fatalf("güncellenen iş: %+v %v", due, err)
	}
	// İkinci hesap da silinince iki iş, en erken zamanlı önce; sınır uygulanır.
	if err := s.DeleteUserData(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	due, err = s.DueAppleRevocations(ctx, far.Add(2*time.Hour), 10)
	if err != nil || len(due) != 2 || due[0].ID != b.ID || due[1].ID != a.ID {
		t.Fatalf("sıra: %+v %v", due, err)
	}
	if due, err := s.DueAppleRevocations(ctx, far.Add(2*time.Hour), 1); err != nil || len(due) != 1 {
		t.Fatalf("sınır: %+v %v", due, err)
	}
	if err := s.DeleteAppleRevocation(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if due, err := s.DueAppleRevocations(ctx, far.Add(2*time.Hour), 10); err != nil || len(due) != 1 || due[0].ID != b.ID {
		t.Fatalf("silinen iş kalmamalı: %+v %v", due, err)
	}
	// Token'ı olmayan hesabın silinmesi kuyruğa bir şey eklemez.
	c := mustUser(t, s, "apple-none")
	if err := s.DeleteUserData(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if due, err := s.DueAppleRevocations(ctx, far.Add(2*time.Hour), 10); err != nil || len(due) != 1 {
		t.Fatalf("token'sız hesap kuyruğa girmemeli: %+v %v", due, err)
	}
}
