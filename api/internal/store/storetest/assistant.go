package storetest

import (
	"context"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

func runAssistant(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("YapayZekaOnayi", func(t *testing.T) { testAIConsent(t, newStore(t)) })
	t.Run("OrnekMesajBirKez", func(t *testing.T) { testAIIntro(t, newStore(t)) })
	t.Run("SohbetBildirimleri", func(t *testing.T) { testChatReports(t, newStore(t)) })
}

func testAIConsent(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := upsert(t, s, store.ProviderGoogle, "onay-a", store.Profile{})
	b := upsert(t, s, store.ProviderGoogle, "onay-b", store.Profile{})
	got, err := s.AssistantSettings(ctx, a.ID)
	if err != nil || got.HasConsent() || got.UserID != a.ID {
		t.Fatalf("kayıt yokken onay yok: %+v %v", got, err)
	}
	set, err := s.SetAIConsent(ctx, a.ID, "2026-09-27", t0)
	if err != nil || !set.HasConsent() || set.ConsentVersion != "2026-09-27" || !set.ConsentAt.Equal(t0) {
		t.Fatalf("onay: %+v %v", set, err)
	}
	if other, _ := s.AssistantSettings(ctx, b.ID); other.HasConsent() {
		t.Fatal("başka kullanıcının onayı görünmemeli")
	}
	later := t0.Add(time.Hour)
	w, err := s.WithdrawAIConsent(ctx, a.ID, later)
	if err != nil || w.HasConsent() || w.ConsentVersion != "" || w.ConsentWithdrawnAt == nil || !w.ConsentWithdrawnAt.Equal(later) {
		t.Fatalf("geri çekme: %+v %v", w, err)
	}
	if got, _ := s.AssistantSettings(ctx, a.ID); got.HasConsent() || got.ConsentWithdrawnAt == nil {
		t.Fatalf("geri çekilen onay okunmamalı: %+v", got)
	}
	// Onayı olmayanda geri çekme hata vermez; yeniden onay verilebilir.
	if _, err := s.WithdrawAIConsent(ctx, b.ID, later); err != nil {
		t.Fatal(err)
	}
	if again, err := s.SetAIConsent(ctx, a.ID, "2026-09-28", later.Add(time.Minute)); err != nil || again.ConsentVersion != "2026-09-28" {
		t.Fatalf("yeniden onay: %+v %v", again, err)
	}
}

func testAIIntro(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := upsert(t, s, store.ProviderGoogle, "ornek-a", store.Profile{})
	b := upsert(t, s, store.ProviderGoogle, "ornek-b", store.Profile{})
	if ok, err := s.ClaimAIIntro(ctx, a.ID, t0); !ok || err != nil {
		t.Fatalf("ilk örnek mesaj: %v %v", ok, err)
	}
	if ok, err := s.ClaimAIIntro(ctx, a.ID, t0.Add(time.Minute)); ok || err != nil {
		t.Fatalf("ikinci örnek mesaj muaf olmamalı: %v %v", ok, err)
	}
	// Onay kaydı örnek mesaj kaydını silmez; başka kullanıcı etkilenmez.
	if _, err := s.SetAIConsent(ctx, a.ID, "v1", t0); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.ClaimAIIntro(ctx, a.ID, t0); ok {
		t.Fatal("onaydan sonra da kullanılmış kalmalı")
	}
	if _, err := s.SetAIConsent(ctx, b.ID, "v1", t0); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.ClaimAIIntro(ctx, b.ID, t0); !ok || err != nil {
		t.Fatalf("onayı olan yeni kullanıcı: %v %v", ok, err)
	}
	got, _ := s.AssistantSettings(ctx, b.ID)
	if !got.HasConsent() || got.IntroUsedAt == nil {
		t.Fatalf("iki alan birlikte: %+v", got)
	}
}

func testChatReports(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := upsert(t, s, store.ProviderGoogle, "bildir-a", store.Profile{})
	b := upsert(t, s, store.ProviderGoogle, "bildir-b", store.Profile{})
	conv, msg := store.NewID(), store.NewID()
	first, err := s.CreateChatReport(ctx, store.ChatReport{UserID: a.ID, ConversationID: &conv, MessageID: &msg,
		Reason: "advice", Note: "not", Text: "Hisse al.", Locale: "tr-TR", AppVersion: "1.0 (7)", CreatedAt: t0})
	if err != nil || first.ID.IsZero() || first.Status != store.ReportOpen {
		t.Fatalf("bildirim: %+v %v", first, err)
	}
	if _, err := s.CreateChatReport(ctx, store.ChatReport{UserID: a.ID, Reason: "other", CreatedAt: t0.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateChatReport(ctx, store.ChatReport{UserID: b.ID, Reason: "wrong", CreatedAt: t0}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ChatReports(ctx, a.ID)
	if err != nil || len(list) != 2 || list[0].Reason != "other" || list[1].Text != "Hisse al." || *list[1].MessageID != msg {
		t.Fatalf("liste en yeniden eskiye, yalnızca kullanıcının: %+v %v", list, err)
	}
	// Hesap silinince ayarlar ve bildirimler de gider.
	if _, err := s.SetAIConsent(ctx, a.ID, "v1", t0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUserData(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ChatReports(ctx, a.ID); len(list) != 0 {
		t.Fatalf("silinen kullanıcının bildirimi kalmamalı: %+v", list)
	}
	if got, _ := s.AssistantSettings(ctx, a.ID); got.HasConsent() {
		t.Fatal("silinen kullanıcının onayı kalmamalı")
	}
	if list, _ := s.ChatReports(ctx, b.ID); len(list) != 1 {
		t.Fatalf("başka kullanıcının bildirimi kalmalı: %+v", list)
	}
}
