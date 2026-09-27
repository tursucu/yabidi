package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/store"
)

// 24 saat sonra belge metni silinir; sonraki turda model belgenin yerinde
// yer tutucuyu görür ve istek geçerli kalır (yalnızca belgeyle açılan tur
// boşalmaz, roller sırayla, boş metin bloğu yok).
func TestPurgedDocumentInHistoryBuildsValidRequest(t *testing.T) {
	var lines []string
	for i := 1; i <= 40; i++ {
		lines = append(lines, fmt.Sprintf("%02d.09.2026  GIZLIMARKET %d  %d,50", (i%28)+1, i, 100+i))
	}
	e := newEnv(t,
		aitest.Message("end_turn", aitest.Text("İlk 30 satırı önerdim; 10 satır kaldı. Devam edeyim mi?")),
		aitest.Message("end_turn", aitest.Text("Belgenin metni silindi; devam için belgeyi yeniden ekler misin?")),
	)
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{
		"attachments": []any{attachment("file", 2, strings.Join(lines, "\n"))}}})
	if first.status != http.StatusOK || first.last()["stopReason"] != StopEndTurn {
		t.Fatalf("ilk tur: %d %s", first.status, first.body)
	}
	convID := first.last()["conversationId"].(string)

	var logs bytes.Buffer
	purger := &DocumentPurger{Store: e.store, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	purger.Now = func() time.Time { return fixedNow.Add(22 * time.Hour) }
	if n, err := purger.RunOnce(context.Background()); n != 0 || err != nil {
		t.Fatalf("22 saatlik belge kalmalı: %d %v", n, err)
	}
	// Tur saatte bir: 23 saati geçen metin bu turda silinir, 24 saate kalmaz.
	purger.Now = func() time.Time { return fixedNow.Add(23*time.Hour + time.Minute) }
	if n, err := purger.RunOnce(context.Background()); n != 1 || err != nil {
		t.Fatalf("23 saati geçen belge silinmeli: %d %v", n, err)
	}
	if strings.Contains(logs.String(), "GIZLIMARKET") || !strings.Contains(logs.String(), `"messages":1`) {
		t.Fatalf("günlükte yalnızca sayı olmalı:\n%s", logs.String())
	}
	id, _ := store.ParseID(convID)
	stored, _ := e.store.RecentMessages(context.Background(), e.user.ID, id, 10)
	want := store.Block{Type: store.BlockText, Text: store.PurgedDocumentText, Origin: store.OriginDocument, Purged: true}
	if len(stored[0].Blocks) != 1 || stored[0].Blocks[0] != want || !stored[0].Visible {
		t.Fatalf("belge bloğu yer tutucuyla kalmalı: %+v", stored[0])
	}

	e.h.Now = func() time.Time { return fixedNow.Add(25 * time.Hour) }
	next := e.post(e.user.ID, map[string]any{"conversationId": convID, "message": map[string]any{"text": "devam"}})
	if next.status != http.StatusOK || next.last()["stopReason"] != StopEndTurn {
		t.Fatalf("devam turu: %d %s", next.status, next.body)
	}
	req := e.ai.Requests()[1]
	if raw, _ := json.Marshal(req["messages"]); bytes.Contains(raw, []byte("GIZLIMARKET")) || bytes.Contains(raw, []byte("<document")) {
		t.Fatalf("silinen belge modele gitmemeli: %s", raw)
	}
	msgs := aitest.Messages(req)
	if len(msgs) != 3 || aitest.AllText(msgs[0]) != store.PurgedDocumentText || !strings.HasSuffix(aitest.AllText(msgs[2]), "devam") {
		t.Fatalf("geçmiş: yer tutucu, cevap, yeni mesaj bekleniyordu: %v", msgs)
	}
	for i, m := range msgs {
		if wantRole := []string{"user", "assistant", "user"}[i]; m["role"] != wantRole {
			t.Fatalf("mesaj %d rolü %v, beklenen %s", i, m["role"], wantRole)
		}
		blocks := aitest.Blocks(m)
		if len(blocks) == 0 {
			t.Fatalf("mesaj %d boş olmamalı", i)
		}
		for _, b := range blocks {
			if b["type"] == "text" && strings.TrimSpace(fmt.Sprint(b["text"])) == "" {
				t.Fatalf("mesaj %d: boş metin bloğu", i)
			}
		}
	}
	if sys := req["system"].([]any)[0].(map[string]any)["text"].(string); !strings.Contains(sys, "belgeyi yeniden eklemesini iste") {
		t.Fatal("istem silinen belge için yeniden eklemeyi istemeli")
	}
}

// İki istem de yer tutucudaki notu aynen anar: model notu tanır.
func TestPromptsNamePurgedDocumentNote(t *testing.T) {
	for name, c := range map[string]struct{ prompt, note string }{
		"tr": {systemPromptTR, "Belge metni 24 saat sonra silindi"},
		"en": {systemPromptEN, "Document text deleted after 24 hours"},
	} {
		if !strings.Contains(store.PurgedDocumentText, c.note) || !strings.Contains(c.prompt, `"`+c.note+`"`) {
			t.Errorf("%s: istem yer tutucunun notunu anmalı: %q", name, c.note)
		}
	}
}

// purgeCalls silme turlarını sayan sahte depo; ilk çağrı hata döner.
type purgeCalls struct {
	calls chan time.Time
	fail  chan struct{}
}

func (p *purgeCalls) PurgeDocumentBlocks(_ context.Context, before time.Time) (int, error) {
	select {
	case p.calls <- before:
	default:
	}
	select {
	case <-p.fail:
		return 0, errors.New("mongo yok")
	default:
		return 0, nil
	}
}

// Döngü açılışta hemen çalışır, 24 saat öncesini sınır alır, hatayı günlüğe
// yazıp sonraki turda yeniden dener.
func TestDocumentPurgerStart(t *testing.T) {
	st := &purgeCalls{calls: make(chan time.Time, 8), fail: make(chan struct{}, 1)}
	st.fail <- struct{}{}
	logs := &syncBuffer{}
	p := &DocumentPurger{Store: st, Interval: 10 * time.Millisecond, Now: func() time.Time { return fixedNow },
		Logger: slog.New(slog.NewJSONHandler(logs, nil))}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Start(ctx)
	for i := range 2 {
		select {
		case before := <-st.calls:
			if !before.Equal(fixedNow.Add(-23 * time.Hour)) {
				t.Fatalf("tur %d: sınır %v", i, before)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("tur %d çalışmadı", i)
		}
	}
	// İkinci tur ilk turun günlüğünden sonra başlar.
	if out := logs.String(); !strings.Contains(out, "belge metinleri silinemedi") || !strings.Contains(out, "mongo yok") {
		t.Fatalf("hata günlüğe yazılmalı:\n%s", out)
	}
}

// syncBuffer döngünün goroutine'iyle paylaşılan günlük.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
