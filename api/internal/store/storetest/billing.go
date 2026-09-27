package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// App Store abonelikleri: iyimser kilit, sahiplik (token ya da bağ), bildirim tekilliği, hesap silme ve sohbet sayacı.

func runBilling(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("AbonelikSurum", func(t *testing.T) { testSubscriptionVersion(t, newStore(t)) })
	t.Run("AbonelikSahiplik", func(t *testing.T) { testSubscriptionOwnership(t, newStore(t)) })
	t.Run("AppStoreBildirimi", func(t *testing.T) { testAppStoreNotifications(t, newStore(t)) })
	t.Run("AbonelikHesapSilme", func(t *testing.T) { testDeleteUserBilling(t, newStore(t)) })
	t.Run("SohbetSayaci", func(t *testing.T) { testAIUsage(t, newStore(t)) })
}

func sampleSubscription(env, orig string) store.Subscription {
	grace := t0.Add(40 * 24 * time.Hour)
	reason := 1
	return store.Subscription{
		Environment: env, OriginalTransactionID: orig, ProductID: "com.yabidi.app.premium.monthly",
		TransactionID: orig, PurchaseDate: t0, ExpiresAt: t0.Add(30 * 24 * time.Hour), IsTrial: true, TrialUsed: true,
		TransactionSignedAt: t0.Add(time.Second), AutoRenew: true, AutoRenewProductID: "com.yabidi.app.premium.yearly",
		GracePeriodExpiresAt: &grace, RevocationReason: &reason, RenewalSignedAt: t0.Add(2 * time.Second),
		Status: store.SubscriptionActive, LastNotification: "SUBSCRIBED/INITIAL_BUY", CreatedAt: t0, UpdatedAt: t0,
	}
}

func testSubscriptionVersion(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "sub-v")
	sub := sampleSubscription(store.StoreEnvSandbox, "1000")
	token := store.AppAccountToken(u.ID)
	sub.AppAccountToken, sub.UserID = token, &u.ID
	put, err := s.PutSubscription(ctx, sub)
	if err != nil || put.Version != 1 || put.ID.IsZero() {
		t.Fatalf("ilk yazma: %+v %v", put, err)
	}
	if _, err := s.PutSubscription(ctx, sub); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("aynı anahtarla ikinci kayıt ErrConflict olmalı: %v", err)
	}
	got, err := s.Subscription(ctx, store.StoreEnvSandbox, "1000")
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || got.ID != put.ID || got.AppAccountToken != token || got.UserID == nil || *got.UserID != u.ID ||
		!got.ExpiresAt.Equal(sub.ExpiresAt) || got.GracePeriodExpiresAt == nil || !got.GracePeriodExpiresAt.Equal(*sub.GracePeriodExpiresAt) ||
		got.RevocationReason == nil || *got.RevocationReason != 1 || !got.IsTrial || !got.AutoRenew || got.LastNotification != sub.LastNotification {
		t.Fatalf("okunan kayıt: %+v", got)
	}
	// Aynı okumadan iki yazma: ikincisi çakışır.
	got.ExpiresAt = t0.Add(60 * 24 * time.Hour)
	next, err := s.PutSubscription(ctx, got)
	if err != nil || next.Version != 2 {
		t.Fatalf("güncelleme: %+v %v", next, err)
	}
	if _, err := s.PutSubscription(ctx, got); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("eski sürümle yazma ErrConflict olmalı: %v", err)
	}
	if _, err := s.Subscription(ctx, store.StoreEnvProduction, "1000"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ortam anahtarın parçası: %v", err)
	}
	// Ortam farklıysa aynı özgün işlem kimliği ayrı kayıttır (Xcode'un "0"ı gibi).
	if _, err := s.PutSubscription(ctx, sampleSubscription(store.StoreEnvProduction, "1000")); err != nil {
		t.Fatal(err)
	}
}

func testSubscriptionOwnership(t *testing.T, s store.Store) {
	ctx := context.Background()
	a, b := mustUser(t, s, "sub-own-a"), mustUser(t, s, "sub-own-b")
	tokenA, tokenB := store.AppAccountToken(a.ID), store.AppAccountToken(b.ID)
	withToken := sampleSubscription(store.StoreEnvSandbox, "2000")
	withToken.AppAccountToken = tokenA
	claimed := sampleSubscription(store.StoreEnvSandbox, "2001")
	claimed.UserID = &a.ID
	claimed.ExpiresAt = t0.Add(90 * 24 * time.Hour)
	// Token B'nin, bağ A'nın (zincir B'ye geçmiş): A'nın değil.
	moved := sampleSubscription(store.StoreEnvSandbox, "2002")
	moved.AppAccountToken, moved.UserID = tokenB, &a.ID
	unbound := sampleSubscription(store.StoreEnvSandbox, "2003")
	for _, sub := range []store.Subscription{withToken, claimed, moved, unbound} {
		if _, err := s.PutSubscription(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.UserSubscriptions(ctx, a.ID, tokenA)
	if err != nil || len(list) != 2 || list[0].OriginalTransactionID != "2001" || list[1].OriginalTransactionID != "2000" {
		t.Fatalf("A'nın kayıtları (bitişe göre yeniden eskiye): %v %v", ids(list), err)
	}
	if list, _ := s.UserSubscriptions(ctx, b.ID, tokenB); len(list) != 1 || list[0].OriginalTransactionID != "2002" {
		t.Fatalf("B'nin kayıtları: %v", ids(list))
	}
}

func ids(list []store.Subscription) []string {
	var out []string
	for _, s := range list {
		out = append(out, s.OriginalTransactionID)
	}
	return out
}

func testAppStoreNotifications(t *testing.T, s store.Store) {
	ctx := context.Background()
	if seen, err := s.AppStoreNotificationSeen(ctx, "uuid-1"); err != nil || seen {
		t.Fatalf("yeni bildirim: %v %v", seen, err)
	}
	n := store.AppStoreNotification{UUID: "uuid-1", Type: "DID_RENEW", Environment: store.StoreEnvSandbox,
		OriginalTransactionID: "3000", SignedAt: t0, ReceivedAt: t0}
	for i := 0; i < 2; i++ {
		if err := s.RecordAppStoreNotification(ctx, n); err != nil {
			t.Fatalf("%d. kayıt hata vermemeli: %v", i+1, err)
		}
	}
	if seen, err := s.AppStoreNotificationSeen(ctx, "uuid-1"); err != nil || !seen {
		t.Fatalf("işlenmiş bildirim: %v %v", seen, err)
	}
}

func testDeleteUserBilling(t *testing.T, s store.Store) {
	ctx := context.Background()
	a, b := mustUser(t, s, "sub-del-a"), mustUser(t, s, "sub-del-b")
	mine := sampleSubscription(store.StoreEnvSandbox, "4000")
	mine.AppAccountToken = store.AppAccountToken(a.ID)
	claimed := sampleSubscription(store.StoreEnvSandbox, "4001")
	claimed.UserID = &a.ID
	moved := sampleSubscription(store.StoreEnvSandbox, "4002")
	moved.AppAccountToken, moved.UserID = store.AppAccountToken(b.ID), &a.ID
	for _, sub := range []store.Subscription{mine, claimed, moved} {
		if _, err := s.PutSubscription(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	for i, orig := range []string{"4000", "4002"} {
		n := store.AppStoreNotification{UUID: "del-" + orig, Type: "SUBSCRIBED", Environment: store.StoreEnvSandbox,
			OriginalTransactionID: orig, SignedAt: t0, ReceivedAt: t0.Add(time.Duration(i) * time.Second)}
		if err := s.RecordAppStoreNotification(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteUserData(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	for _, orig := range []string{"4000", "4001"} {
		if _, err := s.Subscription(ctx, store.StoreEnvSandbox, orig); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("A'nın kaydı silinmeli (%s): %v", orig, err)
		}
	}
	if seen, _ := s.AppStoreNotificationSeen(ctx, "del-4000"); seen {
		t.Fatal("A'nın aboneliğinin bildirim kaydı silinmeli")
	}
	kept, err := s.Subscription(ctx, store.StoreEnvSandbox, "4002")
	if err != nil || kept.UserID != nil {
		t.Fatalf("B'ye geçmiş kayıt kalmalı, A'ya bağ kalkmalı: %+v %v", kept, err)
	}
	if seen, _ := s.AppStoreNotificationSeen(ctx, "del-4002"); !seen {
		t.Fatal("B'nin bildirim kaydı kalmalı")
	}
}

func testAIUsage(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "ai-usage")
	if got, err := s.AIUsage(ctx, u.ID); err != nil || got != (store.AIUsage{}) {
		t.Fatalf("profilsiz: %+v %v", got, err)
	}
	tz := "America/New_York"
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{TimeZone: &tz}})
	for i := 0; i < 2; i++ {
		if _, ok, err := s.IncrementAIMessages(ctx, u.ID, "2026-09", 10, t0); err != nil || !ok {
			t.Fatal(err)
		}
	}
	got, err := s.AIUsage(ctx, u.ID)
	if err != nil || got != (store.AIUsage{Used: 2, Month: "2026-09", TimeZone: tz}) {
		t.Fatalf("sayaç: %+v %v", got, err)
	}
}
