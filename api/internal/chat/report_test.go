package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

func TestReportIsLoggedForOwnConversation(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	owner, err := st.UpsertUser(ctx, store.ProviderDev, "owner", store.Profile{}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	other, err := st.UpsertUser(ctx, store.ProviderDev, "other", store.Profile{}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	conv, err := st.CreateConversation(ctx, owner.ID, "bütçe", fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	h := &ReportHandler{Store: st, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	post := func(userID store.ID, body map[string]any) int {
		t.Helper()
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/report", bytes.NewReader(raw))
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	messageID := conv.ID.Hex()

	if code := post(owner.ID, map[string]any{"v": 1, "conversationId": conv.ID.Hex(), "messageId": messageID,
		"reason": "advice", "note": "  Hisse önerdi.  "}); code != http.StatusNoContent {
		t.Fatalf("geçerli bildirim: %d", code)
	}
	line := logs.String()
	for _, want := range []string{`"msg":"sohbet bildirimi"`, `"reason":"advice"`, `"note":"Hisse önerdi."`,
		`"conversationId":"` + conv.ID.Hex() + `"`, `"userId":"` + owner.ID.Hex() + `"`} {
		if !strings.Contains(line, want) {
			t.Fatalf("günlükte %s yok: %s", want, line)
		}
	}

	// Kimliksiz bildirim (sunucuya ulaşılamayınca cihazdaki asistanın cevabı) de kabul edilir.
	if code := post(owner.ID, map[string]any{"v": 1, "reason": "wrong"}); code != http.StatusNoContent {
		t.Fatalf("kimliksiz bildirim: %d", code)
	}

	cases := []struct {
		name   string
		user   store.ID
		body   map[string]any
		status int
	}{
		{"başka kullanıcının sohbeti", other.ID, map[string]any{"v": 1, "conversationId": conv.ID.Hex(), "reason": "wrong"}, http.StatusNotFound},
		{"olmayan sohbet", owner.ID, map[string]any{"v": 1, "conversationId": strings.Repeat("a", 24), "reason": "wrong"}, http.StatusNotFound},
		{"bozuk sohbet kimliği", owner.ID, map[string]any{"v": 1, "conversationId": "x", "reason": "wrong"}, http.StatusNotFound},
		{"bilinmeyen neden", owner.ID, map[string]any{"v": 1, "reason": "spam"}, http.StatusBadRequest},
		{"uzun not", owner.ID, map[string]any{"v": 1, "reason": "other", "note": strings.Repeat("ğ", 501)}, http.StatusBadRequest},
		{"bozuk mesaj kimliği", owner.ID, map[string]any{"v": 1, "reason": "other", "messageId": "../../x"}, http.StatusBadRequest},
		{"sürüm", owner.ID, map[string]any{"v": 2, "reason": "other"}, http.StatusBadRequest},
	}
	for _, c := range cases {
		if code := post(c.user, c.body); code != c.status {
			t.Errorf("%s: %d, beklenen %d", c.name, code, c.status)
		}
	}

	// Oturumsuz istek.
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/report", strings.NewReader(`{"v":1,"reason":"wrong"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", rec.Code)
	}
}
