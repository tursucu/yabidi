// Package storetest iki depo uygulamasının (Mongo ve bellek) aynı kuralları
// izlediğini doğrulayan ortak test takımıdır.
package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Run tüm testleri verilen depo üreticisiyle çalıştırır.
func Run(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("KullanicilarBirbirininSohbetiniOkuyamaz", func(t *testing.T) { testIsolation(t, newStore(t)) })
	t.Run("MesajSirasiVeSayfalama", func(t *testing.T) { testMessages(t, newStore(t)) })
	t.Run("SohbetListesiSayfalama", func(t *testing.T) { testConversationPaging(t, newStore(t)) })
	t.Run("Kilit", func(t *testing.T) { testLock(t, newStore(t)) })
	t.Run("Oturumlar", func(t *testing.T) { testSessions(t, newStore(t)) })
	t.Run("WidgetTokenlari", func(t *testing.T) { testWidgetTokens(t, newStore(t)) })
	t.Run("KullaniciUpsert", func(t *testing.T) { testUpsert(t, newStore(t)) })
	t.Run("Hafiza", func(t *testing.T) { testMemory(t, newStore(t)) })
	t.Run("FinansKullaniciYalitimi", func(t *testing.T) { testFinanceIsolation(t, newStore(t)) })
	t.Run("FinansUpsertIdempotent", func(t *testing.T) { testFinanceIdempotent(t, newStore(t)) })
	t.Run("FinansUpsertKaydinTamaminiDegistirir", func(t *testing.T) { testFinanceReplace(t, newStore(t)) })
	t.Run("FinansOlmayaniSilmek", func(t *testing.T) { testFinanceDeleteMissing(t, newStore(t)) })
	t.Run("FinansOndalikVeZaman", func(t *testing.T) { testFinanceRoundTrip(t, newStore(t)) })
	t.Run("FinansEklenmeSirasi", func(t *testing.T) { testFinanceOrder(t, newStore(t)) })
	t.Run("FinansProfil", func(t *testing.T) { testFinanceProfile(t, newStore(t)) })
	t.Run("KullaniciVerisiniSil", func(t *testing.T) { testDeleteUserData(t, newStore(t)) })
	t.Run("DogrulamaKodlari", func(t *testing.T) { testCodes(t, newStore(t)) })
	t.Run("EpostaKullanicisi", func(t *testing.T) { testEmailUser(t, newStore(t)) })
	t.Run("Cihazlar", func(t *testing.T) { testDevices(t, newStore(t)) })
	t.Run("Hatirlatmalar", func(t *testing.T) { testReminders(t, newStore(t)) })
	runDocuments(t, newStore)  // documents.go: ek belgelerin metni 24 saat sonra silinir
	runIdentity(t, newStore)   // identity.go: ad, e-posta değişikliği ve profil fotoğrafı
	runFinanceOps(t, newStore) // finance_ops.go: işlem katmanı
	runJobs(t, newStore)       // finance_jobs.go: zamanlı işler ve sohbet kotası
	runAssistant(t, newStore)  // assistant.go: yapay zeka onayı, örnek mesaj, bildirimler
	runReview(t, newStore)     // review.go: inceleme hesabı işareti ve denetim kaydı
	runApple(t, newStore)      // apple.go: Apple yenileme token'ları ve iptal kuyruğu
	runBilling(t, newStore)    // billing.go: App Store abonelikleri
}

var t0 = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

func userText(text string) store.Message {
	return store.Message{Role: store.RoleUser, Visible: true,
		Blocks: []store.Block{{Type: store.BlockText, Text: text, Origin: store.OriginMessage}}}
}

func assistantText(text string) store.Message {
	return store.Message{Role: store.RoleAssistant, Visible: true,
		Blocks: []store.Block{{Type: store.BlockText, Text: text}}}
}

func mustUser(t *testing.T, s store.Store, sub string) store.User {
	t.Helper()
	u, err := s.UpsertUser(context.Background(), store.ProviderApple, sub, store.Profile{}, t0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func testIsolation(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "user-a")
	b := mustUser(t, s, "user-b")
	conv, err := s.CreateConversation(ctx, a.ID, "A'nın sohbeti", t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AppendMessages(ctx, a.ID, conv.ID, []store.Message{userText("gizli"), assistantText("cevap")}, t0); err != nil {
		t.Fatal(err)
	}
	// B'nin sayaç güncellemesi A'yı etkilememeli (hata ya da sessiz no-op).
	_ = s.MarkExtracted(ctx, b.ID, conv.ID, 5)

	if _, err := s.GetConversation(ctx, b.ID, conv.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("B, A'nın sohbetini görmemeli: %v", err)
	}
	if msgs, err := s.RecentMessages(ctx, b.ID, conv.ID, 20); err != nil || len(msgs) != 0 {
		t.Fatalf("B, A'nın mesajlarını okumamalı: %d %v", len(msgs), err)
	}
	if msgs, _, err := s.ListVisibleMessages(ctx, b.ID, conv.ID, 20, ""); err != nil || len(msgs) != 0 {
		t.Fatalf("B, görünür mesajları okumamalı: %d %v", len(msgs), err)
	}
	if texts, err := s.UserTexts(ctx, b.ID, conv.ID, 20); err != nil || len(texts) != 0 {
		t.Fatalf("B, kullanıcı metinlerini okumamalı: %v %v", texts, err)
	}
	if list, _, err := s.ListConversations(ctx, b.ID, 20, ""); err != nil || len(list) != 0 {
		t.Fatalf("B'nin listesi boş olmalı: %d %v", len(list), err)
	}
	if _, err := s.AppendMessages(ctx, b.ID, conv.ID, []store.Message{userText("sızma")}, t0); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("B, A'nın sohbetine yazmamalı: %v", err)
	}
	if err := s.LockConversation(ctx, b.ID, conv.ID, t0.Add(time.Minute), t0); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("B, A'nın sohbetini kilitlememeli: %v", err)
	}
	if n, err := s.DeleteAllConversations(ctx, b.ID); err != nil || n != 0 {
		t.Fatalf("B'nin silmesi A'yı etkilememeli: %d %v", n, err)
	}
	msgs, err := s.RecentMessages(ctx, a.ID, conv.ID, 20)
	if err != nil || len(msgs) != 2 {
		t.Fatalf("A kendi mesajlarını görmeli: %d %v", len(msgs), err)
	}
	c, err := s.GetConversation(ctx, a.ID, conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c.ExtractedTurns != 0 {
		t.Fatalf("B, A'nın sayaçlarını değiştirmemeli: %d", c.ExtractedTurns)
	}
	if n, err := s.DeleteAllConversations(ctx, a.ID); err != nil || n != 1 {
		t.Fatalf("A silebilmeli: %d %v", n, err)
	}
	if msgs, _ := s.RecentMessages(ctx, a.ID, conv.ID, 20); len(msgs) != 0 {
		t.Fatalf("mesajlar da silinmeli: %d", len(msgs))
	}
}

func testMessages(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "user-m")
	conv, _ := s.CreateConversation(ctx, u.ID, "t", t0)
	var batch []store.Message
	for i := 0; i < 5; i++ {
		batch = append(batch, userText("soru"), assistantText("cevap"))
	}
	hidden := store.Message{Role: store.RoleUser, Visible: false,
		Blocks: []store.Block{{Type: store.BlockToolResult, ToolUseID: "t1", Content: `{"ok":true}`}}}
	batch = append(batch, hidden)
	out, err := s.AppendMessages(ctx, u.ID, conv.ID, batch, t0)
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range out {
		if m.Seq != int64(i+1) || m.ID.IsZero() {
			t.Fatalf("sıra %d: seq=%d", i, m.Seq)
		}
	}
	c, _ := s.GetConversation(ctx, u.ID, conv.ID)
	if c.Seq != 11 || c.MessageCount != 11 || c.UserTurns != 5 {
		t.Fatalf("sayaçlar: %+v", c)
	}
	recent, _ := s.RecentMessages(ctx, u.ID, conv.ID, 4)
	if len(recent) != 4 || recent[0].Seq != 8 || recent[3].Seq != 11 {
		t.Fatalf("son mesajlar eskiden yeniye olmalı: %v", seqs(recent))
	}
	page1, cursor, err := s.ListVisibleMessages(ctx, u.ID, conv.ID, 4, "")
	if err != nil || len(page1) != 4 || page1[0].Seq != 10 || cursor == "" {
		t.Fatalf("ilk sayfa: %v %q %v", seqs(page1), cursor, err)
	}
	page2, cursor2, err := s.ListVisibleMessages(ctx, u.ID, conv.ID, 10, cursor)
	if err != nil || len(page2) != 6 || page2[0].Seq != 6 || cursor2 != "" {
		t.Fatalf("ikinci sayfa: %v %q %v", seqs(page2), cursor2, err)
	}
	texts, _ := s.UserTexts(ctx, u.ID, conv.ID, 3)
	if len(texts) != 3 {
		t.Fatalf("kullanıcı metinleri: %v", texts)
	}
	if err := s.MarkExtracted(ctx, u.ID, conv.ID, 5); err != nil {
		t.Fatal(err)
	}
	_ = s.MarkExtracted(ctx, u.ID, conv.ID, 3)
	c, _ = s.GetConversation(ctx, u.ID, conv.ID)
	if c.ExtractedTurns != 5 {
		t.Fatalf("extractedTurns geri gitmemeli: %d", c.ExtractedTurns)
	}
}

func seqs(list []store.Message) []int64 {
	var out []int64
	for _, m := range list {
		out = append(out, m.Seq)
	}
	return out
}

func testConversationPaging(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "user-p")
	for i := 0; i < 5; i++ {
		c, err := s.CreateConversation(ctx, u.ID, "t", t0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AppendMessages(ctx, u.ID, c.ID, []store.Message{userText("x")}, t0.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[store.ID]bool{}
	cursor := ""
	for page := 0; page < 5; page++ {
		list, next, err := s.ListConversations(ctx, u.ID, 2, cursor)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range list {
			if seen[c.ID] {
				t.Fatalf("tekrar eden sohbet")
			}
			seen[c.ID] = true
			if i > 0 && list[i-1].UpdatedAt.Before(c.UpdatedAt) {
				t.Fatalf("sıra yanlış")
			}
		}
		if next == "" {
			break
		}
		cursor = next
	}
	if len(seen) != 5 {
		t.Fatalf("5 sohbet bekleniyordu, %d", len(seen))
	}
}

func testLock(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "user-l")
	c, _ := s.CreateConversation(ctx, u.ID, "t", t0)
	if err := s.LockConversation(ctx, u.ID, c.ID, t0.Add(time.Minute), t0); err != nil {
		t.Fatal(err)
	}
	if err := s.LockConversation(ctx, u.ID, c.ID, t0.Add(time.Minute), t0.Add(time.Second)); !errors.Is(err, store.ErrBusy) {
		t.Fatalf("ikinci kilit ErrBusy olmalı: %v", err)
	}
	if err := s.LockConversation(ctx, u.ID, c.ID, t0.Add(3*time.Minute), t0.Add(2*time.Minute)); err != nil {
		t.Fatalf("süresi dolan kilit alınabilmeli: %v", err)
	}
	if err := s.UnlockConversation(ctx, u.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.LockConversation(ctx, u.ID, c.ID, t0.Add(4*time.Minute), t0.Add(2*time.Minute)); err != nil {
		t.Fatalf("açılan kilit alınabilmeli: %v", err)
	}
}

func testSessions(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "user-s")
	other := mustUser(t, s, "user-s2")
	family := store.NewID()
	sess := store.Session{ID: store.NewID(), UserID: u.ID, FamilyID: family, TokenHash: hash64("a"),
		CreatedAt: t0, ExpiresAt: t0.Add(24 * time.Hour)}
	if err := s.CreateSession(ctx, sess); err != nil {
		t.Fatal(err)
	}
	got, err := s.SessionByTokenHash(ctx, hash64("a"))
	if err != nil || got.ID != sess.ID {
		t.Fatalf("oturum bulunamadı: %v", err)
	}
	if _, err := s.SessionByTokenHash(ctx, hash64("yok")); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan oturum: %v", err)
	}
	if ok, _ := s.SessionActive(ctx, u.ID, sess.ID, t0); !ok {
		t.Fatal("oturum etkin olmalı")
	}
	if ok, _ := s.SessionActive(ctx, other.ID, sess.ID, t0); ok {
		t.Fatal("başka kullanıcı için etkin görünmemeli")
	}
	if ok, _ := s.MarkSessionRotated(ctx, other.ID, sess.ID, t0); ok {
		t.Fatal("başka kullanıcı döndürememeli")
	}
	if ok, _ := s.MarkSessionRotated(ctx, u.ID, sess.ID, t0); !ok {
		t.Fatal("ilk döndürme başarılı olmalı")
	}
	if ok, _ := s.MarkSessionRotated(ctx, u.ID, sess.ID, t0); ok {
		t.Fatal("ikinci döndürme başarısız olmalı")
	}
	if err := s.RevokeSessionFamily(ctx, u.ID, family, t0); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.SessionActive(ctx, u.ID, sess.ID, t0); ok {
		t.Fatal("iptal edilen oturum etkin olmamalı")
	}
	if ok, _ := s.SessionActive(ctx, u.ID, store.NewID(), t0); ok {
		t.Fatal("olmayan oturum etkin olmamalı")
	}
}

func hash64(seed string) string {
	h := store.FactHash(seed)
	return h
}

func testUpsert(t *testing.T, s store.Store) {
	ctx := context.Background()
	first, err := s.UpsertUser(ctx, store.ProviderApple, "sub-1", store.Profile{DisplayName: "Ayşe", Email: "a@privaterelay.appleid.com"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.UpsertUser(ctx, store.ProviderApple, "sub-1", store.Profile{DisplayName: "Başka"}, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || again.DisplayName != "Ayşe" || again.Email != "a@privaterelay.appleid.com" {
		t.Fatalf("aynı kullanıcı dönmeli, ad değişmemeli: %+v", again)
	}
	google, _ := s.UpsertUser(ctx, store.ProviderGoogle, "sub-1", store.Profile{}, t0)
	if google.ID == first.ID {
		t.Fatal("farklı sağlayıcı farklı kullanıcı olmalı (e-posta ile birleştirme yok)")
	}
	got, err := s.GetUser(ctx, first.ID)
	if err != nil || got.Provider != store.ProviderApple {
		t.Fatalf("GetUser: %v", err)
	}
}

func testMemory(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "user-mem-a")
	b := mustUser(t, s, "user-mem-b")
	changed, err := s.ReplaceMemory(ctx, a.ID, []string{"Yaz tatili için biriktiriyor", "yaz tatili için biriktiriyor.", "Evden çalışıyor"}, nil, t0)
	if err != nil || !changed {
		t.Fatalf("ekleme: %v %v", changed, err)
	}
	items, _ := s.ListMemory(ctx, a.ID)
	if len(items) != 2 {
		t.Fatalf("tekrar eden bilgi tek kalmalı: %d", len(items))
	}
	changed, _ = s.ReplaceMemory(ctx, a.ID, []string{"Yaz tatili için biriktiriyor", "Evden çalışıyor"}, nil, t0)
	if changed {
		t.Fatal("aynı liste değişiklik sayılmamalı")
	}
	if ok, _ := s.DeleteMemoryItem(ctx, b.ID, items[0].ID, t0); ok {
		t.Fatal("B, A'nın hafızasını silememeli")
	}
	if list, _ := s.ListMemory(ctx, b.ID); len(list) != 0 {
		t.Fatal("B'nin hafızası boş olmalı")
	}
	if ok, err := s.DeleteMemoryItem(ctx, a.ID, items[0].ID, t0); !ok || err != nil {
		t.Fatalf("A silebilmeli: %v", err)
	}
	tomb, _ := s.MemoryTombstones(ctx, a.ID)
	if !tomb[items[0].Hash] {
		t.Fatal("silinen bilginin özeti saklanmalı")
	}
	if tombB, _ := s.MemoryTombstones(ctx, b.ID); len(tombB) != 0 {
		t.Fatal("mezar taşları kullanıcıya özel olmalı")
	}
	var many []string
	for i := 0; i < 20; i++ {
		many = append(many, "Bilgi "+string(rune('A'+i)))
	}
	if _, err := s.ReplaceMemory(ctx, a.ID, many, nil, t0); err != nil {
		t.Fatal(err)
	}
	items, _ = s.ListMemory(ctx, a.ID)
	if len(items) != store.MaxMemoryItems {
		t.Fatalf("en çok %d bilgi: %d", store.MaxMemoryItems, len(items))
	}
	n, err := s.DeleteAllMemory(ctx, a.ID, t0)
	if err != nil || n != int64(store.MaxMemoryItems) {
		t.Fatalf("hepsini sil: %d %v", n, err)
	}
	if items, _ = s.ListMemory(ctx, a.ID); len(items) != 0 {
		t.Fatal("hafıza boş olmalı")
	}
}
