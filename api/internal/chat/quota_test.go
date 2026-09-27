package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/store"
)

func (e *env) aiUsed() int {
	e.t.Helper()
	st, err := e.store.FinanceState(context.Background(), e.user.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return st.Profile.AIMessagesUsed
}

func (e *env) conversations() int {
	e.t.Helper()
	list, _, err := e.store.ListConversations(context.Background(), e.user.ID, 50, "")
	if err != nil {
		e.t.Fatal(err)
	}
	return len(list)
}

// Her kullanıcı mesajı sayılır; sınır dolunca akış başlamadan 402. Araç
// sonucu ve kart olayı taşıyan istekler sayılmaz.
func TestQuotaCountsMessagesAndBlocks(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_c", "propose_budget", `{"categoryKey":"market","newLimit":"5000"}`)),
		aitest.Message("end_turn", aitest.Text("Onaylarsan güncellerim.")),
		aitest.Message("end_turn", aitest.Text("Tamam.")),
	)
	e.h.Quota = &Quota{FreePerMonth: 2}
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Market bütçemi 5.000 TL yap"}})
	if first.last()["stopReason"] != StopEndTurn || e.aiUsed() != 1 {
		t.Fatalf("ilk mesaj sayılmalı: %v %d", first.events, e.aiUsed())
	}
	convID := first.last()["conversationId"].(string)
	// Kart olayı model çağırmaz, sayılmaz.
	ev := e.post(e.user.ID, map[string]any{"conversationId": convID,
		"events": []any{map[string]any{"type": "card_confirmed", "toolUseId": "toolu_c"}}})
	if ev.last()["stopReason"] != StopRecorded || e.aiUsed() != 1 {
		t.Fatalf("olay sayılmamalı: %v %d", ev.events, e.aiUsed())
	}
	second := e.post(e.user.ID, map[string]any{"conversationId": convID, "message": map[string]any{"text": "teşekkürler"}})
	if second.last()["stopReason"] != StopEndTurn || e.aiUsed() != 2 {
		t.Fatalf("ikinci mesaj: %v %d", second.events, e.aiUsed())
	}
	before := e.conversations()
	third := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "bir şey daha"}})
	if third.status != http.StatusPaymentRequired || len(third.events) != 0 {
		t.Fatalf("402 bekleniyordu: %d %s", third.status, third.body)
	}
	var body struct {
		Error struct {
			Code, Message string
			Limit, Used   int
			ResetsAt      time.Time
		}
	}
	if err := json.Unmarshal([]byte(third.body), &body); err != nil {
		t.Fatal(err)
	}
	b := body.Error
	if b.Code != "ai_quota_exceeded" || b.Limit != 2 || b.Used != 2 || !strings.Contains(b.Message, "1 Eki’de") ||
		!b.ResetsAt.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.FixedZone("", 3*3600))) || !strings.HasSuffix(third.body, "\n") ||
		!strings.Contains(third.body, `"resetsAt":"2026-10-01T00:00:00+03:00"`) {
		t.Fatalf("402 gövdesi: %s", third.body)
	}
	if len(e.ai.Requests()) != 3 || e.aiUsed() != 2 || e.conversations() != before {
		t.Fatalf("sınırda model çağrılmamalı, sohbet açılmamalı: %d %d", len(e.ai.Requests()), e.aiUsed())
	}
	// İngilizce metin.
	en := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "one more"}, "locale": "en-US"})
	if en.status != http.StatusPaymentRequired || !strings.Contains(en.body, "renew on Oct 1") {
		t.Fatalf("İngilizce: %d %s", en.status, en.body)
	}
}

// Yeni ay (kullanıcının saat dilimiyle) sayacı 1'den başlatır; iş gecikse de.
func TestQuotaRollsOverWithUserMonth(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")), aitest.Message("end_turn", aitest.Text("Selam.")))
	e.h.Quota = &Quota{FreePerMonth: 1}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK {
		t.Fatalf("ilk mesaj: %d", res.status)
	}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusPaymentRequired {
		t.Fatalf("sınır: %d", res.status)
	}
	// 30 Eylül 21:30 UTC: İstanbul'da 1 Ekim.
	e.h.Now = func() time.Time { return time.Date(2026, 9, 30, 21, 30, 0, 0, time.UTC) }
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK || e.aiUsed() != 1 {
		t.Fatalf("yeni ay: %d %d", res.status, e.aiUsed())
	}
}

// Model cevap veremezse sayım geri alınır; sohbet bulunamazsa ya da meşgulse de.
func TestQuotaRefundedWhenNothingAnswered(t *testing.T) {
	e := newEnv(t, aitest.Error(529))
	e.h.Quota = &Quota{FreePerMonth: 5}
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "özet"}})
	if res.last()["code"] != "ai_overloaded" || e.aiUsed() != 0 {
		t.Fatalf("sağlayıcı hatasında geri alınmalı: %v %d", res.events, e.aiUsed())
	}
	res = e.post(e.user.ID, map[string]any{"conversationId": store.NewID().Hex(), "message": map[string]any{"text": "özet"}})
	if res.status != http.StatusNotFound || e.aiUsed() != 0 {
		t.Fatalf("404'te geri alınmalı: %d %d", res.status, e.aiUsed())
	}
	e.ai.Push(aitest.Message("end_turn", aitest.Text("Selam.")))
	ok := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}})
	id, _ := store.ParseID(ok.last()["conversationId"].(string))
	if err := e.store.LockConversation(context.Background(), e.user.ID, id, fixedNow.Add(time.Minute), fixedNow); err != nil {
		t.Fatal(err)
	}
	busy := e.post(e.user.ID, map[string]any{"conversationId": id.Hex(), "message": map[string]any{"text": "tekrar"}})
	if busy.status != http.StatusConflict || e.aiUsed() != 1 {
		t.Fatalf("409'da geri alınmalı: %d %d", busy.status, e.aiUsed())
	}
}

// Ücretli plan sınırdan muaftır (mesajlar yine sayılır); abonelik okunamazsa 500.
func TestQuotaPremiumHook(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")), aitest.Message("end_turn", aitest.Text("Selam.")))
	premium := true
	e.h.Quota = &Quota{FreePerMonth: 1, IsPremium: func(context.Context, store.ID) (bool, error) { return premium, nil }}
	for i := 1; i <= 2; i++ {
		if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK || e.aiUsed() != i {
			t.Fatalf("ücretli %d. mesaj: %d %d", i, res.status, e.aiUsed())
		}
	}
	premium = false
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusPaymentRequired {
		t.Fatalf("ücretsiz planda sınır: %d", res.status)
	}
	e.h.Quota.IsPremium = func(context.Context, store.ID) (bool, error) { return false, errors.New("abonelik deposu kapalı") }
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusInternalServerError {
		t.Fatalf("abonelik hatası: %d", res.status)
	}
}

// Kota yoksa (testler, eval) sayılmaz.
func TestQuotaDisabled(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")))
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK || e.aiUsed() != 0 {
		t.Fatalf("kota kapalı: %d %d", res.status, e.aiUsed())
	}
}
