package storetest

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// runDocuments ek belgelerin metninin saklama süresi (store.DocumentTextTTL):
// PurgeDocumentBlocks eski mesajlardaki belge bloklarının metnini yer
// tutucuyla değiştirir; başka bloklara, mesaj alanlarına ve sohbete dokunmaz.
func runDocuments(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("BelgeMetniYalnizcaEskiMesajlarda", func(t *testing.T) { testPurgeOlderOnly(t, newStore(t)) })
	t.Run("BelgeMetniKarisikBloklar", func(t *testing.T) { testPurgeMixedBlocks(t, newStore(t)) })
	t.Run("BelgeMetniSilmeTekrarCagrilabilir", func(t *testing.T) { testPurgeIdempotent(t, newStore(t)) })
	t.Run("BelgeMetniSilmeKullaniciYalitimi", func(t *testing.T) { testPurgeIsolation(t, newStore(t)) })
}

// document telefonda okunmuş bir belgenin saklanan bloğu.
func document(text string) store.Block {
	return store.Block{Type: store.BlockText, Origin: store.OriginDocument,
		Text: "<document index=\"1\" source=\"photo\" pages=\"1\" note=\"…\">\n" + text + "\n</document>"}
}

// purged metni silinmiş belge bloğu.
var purged = store.Block{Type: store.BlockText, Text: store.PurgedDocumentText, Origin: store.OriginDocument, Purged: true}

func userBlocks(blocks ...store.Block) store.Message {
	return store.Message{Role: store.RoleUser, Visible: true, Blocks: blocks}
}

func appendAt(t *testing.T, s store.Store, userID, convID store.ID, at time.Time, msgs ...store.Message) []store.Message {
	t.Helper()
	out, err := s.AppendMessages(context.Background(), userID, convID, msgs, at)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func purge(t *testing.T, s store.Store, before time.Time) int {
	t.Helper()
	n, err := s.PurgeDocumentBlocks(context.Background(), before)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// checkBlocks konuşmanın mesajlarını sıra numarasına göre beklenen bloklarla karşılaştırır.
func checkBlocks(t *testing.T, s store.Store, userID, convID store.ID, want map[int64][]store.Block) {
	t.Helper()
	msgs, err := s.RecentMessages(context.Background(), userID, convID, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != len(want) {
		t.Fatalf("%d mesaj, beklenen %d", len(msgs), len(want))
	}
	for _, m := range msgs {
		if !slices.Equal(m.Blocks, want[m.Seq]) {
			t.Fatalf("mesaj %d:\n%+v\nbeklenen:\n%+v", m.Seq, m.Blocks, want[m.Seq])
		}
	}
}

// Yalnızca before'dan önce yazılmış mesajların belgesi silinir; sınırdaki
// mesaj (createdAt == before) kalır.
func testPurgeOlderOnly(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "belge-sure")
	conv, _ := s.CreateConversation(ctx, u.ID, "t", t0)
	reply := assistantText("Fişte bir harcama var.")
	appendAt(t, s, u.ID, conv.ID, t0, userBlocks(document("MIGROS 244,90")), reply)
	appendAt(t, s, u.ID, conv.ID, t0.Add(time.Hour), userBlocks(document("A101 99,50")))
	appendAt(t, s, u.ID, conv.ID, t0.Add(2*time.Hour), userBlocks(document("BIM 12,00")))

	if n := purge(t, s, t0.Add(time.Hour)); n != 1 {
		t.Fatalf("yalnızca ilk belge silinmeli: %d", n)
	}
	checkBlocks(t, s, u.ID, conv.ID, map[int64][]store.Block{
		1: {purged}, 2: reply.Blocks, 3: {document("A101 99,50")}, 4: {document("BIM 12,00")},
	})
	if n := purge(t, s, t0.Add(time.Hour+time.Millisecond)); n != 1 {
		t.Fatalf("sınırı geçen belge silinmeli: %d", n)
	}
	checkBlocks(t, s, u.ID, conv.ID, map[int64][]store.Block{
		1: {purged}, 2: reply.Blocks, 3: {purged}, 4: {document("BIM 12,00")},
	})
}

// Karışık turda yalnızca belge blokları değişir: diğer bloklar, sıra, mesaj
// alanları ve sohbet kaydı aynı kalır. Yalnızca belge taşıyan tur boşalmaz.
func testPurgeMixedBlocks(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "belge-karisik")
	conv, _ := s.CreateConversation(ctx, u.ID, "t", t0)
	mixed := userBlocks(
		store.Block{Type: store.BlockToolResult, ToolUseID: "toolu_1", Content: `{"status":"shown"}`},
		store.Block{Type: store.BlockText, Text: "<app_events>\n- card_confirmed\n</app_events>", Origin: store.OriginEvents},
		document("MIGROS 244,90"),
		document("EKSTRE EYLÜL"),
		store.Block{Type: store.BlockText, Text: "Bunları ekle", Origin: store.OriginMessage},
	)
	reply := store.Message{Role: store.RoleAssistant, Visible: true, Blocks: []store.Block{
		{Type: store.BlockText, Text: "İki belgede üç harcama var."},
		{Type: store.BlockToolUse, ID: "toolu_2", Name: "propose_transactions", Input: `{"items":[]}`, ToolKind: "proposal"},
	}}
	saved := appendAt(t, s, u.ID, conv.ID, t0, mixed, reply)
	only := appendAt(t, s, u.ID, conv.ID, t0, userBlocks(document("TEK BELGE")))
	convBefore, _ := s.GetConversation(ctx, u.ID, conv.ID)

	if n := purge(t, s, t0.Add(store.DocumentTextTTL)); n != 2 {
		t.Fatalf("iki belgeli mesaj değişmeli: %d", n)
	}
	want := slices.Clone(mixed.Blocks)
	want[2], want[3] = purged, purged
	checkBlocks(t, s, u.ID, conv.ID, map[int64][]store.Block{1: want, 2: reply.Blocks, 3: {purged}})

	msgs, _ := s.RecentMessages(ctx, u.ID, conv.ID, 10)
	refs := slices.Concat(saved, only)
	for i, m := range msgs {
		ref := refs[i]
		if m.ID != ref.ID || m.UserID != u.ID || m.ConversationID != conv.ID || m.Role != ref.Role ||
			m.Visible != ref.Visible || !m.CreatedAt.Equal(ref.CreatedAt) {
			t.Fatalf("mesaj %d alanları değişmemeli: %+v", m.Seq, m)
		}
	}
	if !msgs[0].HasUserText() || msgs[2].HasUserText() || !msgs[2].Visible {
		t.Fatal("kullanıcı metni sayımı ve görünürlük değişmemeli")
	}
	if texts, _ := s.UserTexts(ctx, u.ID, conv.ID, 10); !slices.Equal(texts, []string{"Bunları ekle"}) {
		t.Fatalf("kullanıcının yazdığı kalmalı: %q", texts)
	}
	c, _ := s.GetConversation(ctx, u.ID, conv.ID)
	if !c.UpdatedAt.Equal(convBefore.UpdatedAt) || c.Seq != convBefore.Seq || c.MessageCount != convBefore.MessageCount ||
		c.UserTurns != convBefore.UserTurns || c.Title != convBefore.Title {
		t.Fatalf("sohbet kaydı değişmemeli: %+v / %+v", c, convBefore)
	}
}

// Silme tekrar çağrılabilir: ikinci tur hiçbir şey değiştirmez, yer tutucu
// bir daha yazılmaz; sonra gelen belge kendi süresi dolunca silinir.
func testPurgeIdempotent(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := mustUser(t, s, "belge-tekrar")
	conv, _ := s.CreateConversation(ctx, u.ID, "t", t0)
	appendAt(t, s, u.ID, conv.ID, t0, userBlocks(document("MIGROS 244,90"), document("A101 99,50")))
	cutoff := t0.Add(store.DocumentTextTTL)
	if n := purge(t, s, cutoff); n != 1 {
		t.Fatalf("ilk tur: %d", n)
	}
	for _, at := range []time.Time{cutoff, cutoff.Add(48 * time.Hour)} {
		if n := purge(t, s, at); n != 0 {
			t.Fatalf("tekrar: %d mesaj değişti", n)
		}
	}
	checkBlocks(t, s, u.ID, conv.ID, map[int64][]store.Block{1: {purged, purged}})

	// Zamanlayıcı before = şimdi - DocumentTextTTL verir.
	appendAt(t, s, u.ID, conv.ID, cutoff, userBlocks(document("BIM 12,00")))
	if n := purge(t, s, cutoff.Add(23*time.Hour-store.DocumentTextTTL)); n != 0 {
		t.Fatalf("23 saatlik belge kalmalı: %d", n)
	}
	if n := purge(t, s, cutoff.Add(25*time.Hour-store.DocumentTextTTL)); n != 1 {
		t.Fatalf("25 saatlik belge silinmeli: %d", n)
	}
	checkBlocks(t, s, u.ID, conv.ID, map[int64][]store.Block{1: {purged, purged}, 2: {purged}})
}

// Silme zamana göre bütün kullanıcılarda çalışır ama yalnızca belge metnine
// dokunur: yeni belgeler ve belge olmayan metin (kullanıcı "<document>" yazsa
// da) kalır, mesajlar sahibinde kalır, kimse başkasının mesajını görmez.
func testPurgeIsolation(t *testing.T, s store.Store) {
	ctx := context.Background()
	a, b := mustUser(t, s, "belge-a"), mustUser(t, s, "belge-b")
	convA, _ := s.CreateConversation(ctx, a.ID, "A", t0)
	convB, _ := s.CreateConversation(ctx, b.ID, "B", t0)
	convB2, _ := s.CreateConversation(ctx, b.ID, "B2", t0)
	later := t0.Add(2 * store.DocumentTextTTL)
	appendAt(t, s, a.ID, convA.ID, t0, userBlocks(document("A ESKİ")))
	appendAt(t, s, a.ID, convA.ID, later, userBlocks(document("A YENİ")))
	appendAt(t, s, b.ID, convB.ID, t0, userBlocks(document("B ESKİ")))
	appendAt(t, s, b.ID, convB.ID, later, userBlocks(document("B YENİ")))
	typed, reply := userText("<document>kendi yazdığım</document>"), assistantText("Tamam.")
	appendAt(t, s, b.ID, convB2.ID, t0, typed, reply)

	if n := purge(t, s, later.Add(-store.DocumentTextTTL)); n != 2 {
		t.Fatalf("iki kullanıcının eski belgesi silinmeli: %d", n)
	}
	checkBlocks(t, s, a.ID, convA.ID, map[int64][]store.Block{1: {purged}, 2: {document("A YENİ")}})
	checkBlocks(t, s, b.ID, convB.ID, map[int64][]store.Block{1: {purged}, 2: {document("B YENİ")}})
	checkBlocks(t, s, b.ID, convB2.ID, map[int64][]store.Block{1: typed.Blocks, 2: reply.Blocks})
	if msgs, _ := s.RecentMessages(ctx, a.ID, convB.ID, 10); len(msgs) != 0 {
		t.Fatalf("A, B'nin mesajlarını görmemeli: %d", len(msgs))
	}
	if msgs, _ := s.RecentMessages(ctx, b.ID, convA.ID, 10); len(msgs) != 0 {
		t.Fatalf("B, A'nın mesajlarını görmemeli: %d", len(msgs))
	}
	if n, _ := s.DeleteAllConversations(ctx, a.ID); n != 1 {
		t.Fatalf("A kendi sohbetini silebilmeli: %d", n)
	}
	checkBlocks(t, s, b.ID, convB.ID, map[int64][]store.Block{1: {purged}, 2: {document("B YENİ")}})
	if n := purge(t, s, later.Add(store.DocumentTextTTL)); n != 1 {
		t.Fatalf("kalan tek yeni belge B'nin: %d", n)
	}
	checkBlocks(t, s, b.ID, convB.ID, map[int64][]store.Block{1: {purged}, 2: {purged}})
}
