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
		"reason": "advice", "note": "  Hisse önerdi.  ", "locale": "tr-TR", "appVersion": "1.0 (7)"}); code != http.StatusNoContent {
		t.Fatalf("geçerli bildirim: %d", code)
	}
	stored, _ := st.ChatReports(ctx, owner.ID)
	if len(stored) != 1 || stored[0].Reason != "advice" || stored[0].Note != "Hisse önerdi." || stored[0].Status != store.ReportOpen ||
		*stored[0].ConversationID != conv.ID || stored[0].Locale != "tr-TR" || stored[0].AppVersion != "1.0 (7)" {
		t.Fatalf("bildirim koleksiyona yazılmalı: %+v", stored)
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

// Bildirim, cevabın turundaki asistan metnini sunucunun kaydından kopyalar
// (araç sonucu arada olsa da); istemci metni göndermez.
func TestReportCopiesTheReportedTurn(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderDev, "u", store.Profile{}, fixedNow)
	conv, _ := st.CreateConversation(ctx, u.ID, "t", fixedNow)
	text := func(role, origin, s string) store.Message {
		return store.Message{Role: role, Visible: true, Blocks: []store.Block{{Type: store.BlockText, Text: s, Origin: origin}}}
	}
	saved, err := st.AppendMessages(ctx, u.ID, conv.ID, []store.Message{
		text(store.RoleUser, store.OriginMessage, "önceki soru"),
		text(store.RoleAssistant, "", "Önceki cevap."),
		text(store.RoleUser, store.OriginMessage, "hangi hisseyi alayım"),
		{Role: store.RoleAssistant, Blocks: []store.Block{{Type: store.BlockText, Text: "Bakıyorum."},
			{Type: store.BlockToolUse, ToolUseID: "t1", Name: "show_portfolio", Input: "{}"}}},
		{Role: store.RoleUser, Blocks: []store.Block{{Type: store.BlockToolResult, ToolUseID: "t1", Content: `{"status":"shown"}`}}},
		text(store.RoleAssistant, "", "X hissesini al."),
	}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	h := &ReportHandler{Store: st}
	raw, _ := json.Marshal(map[string]any{"v": 1, "conversationId": conv.ID.Hex(), "messageId": saved[5].ID.Hex(), "reason": "advice"})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/report", bytes.NewReader(raw))
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: u.ID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("bildirim: %d %s", rec.Code, rec.Body)
	}
	reports, _ := st.ChatReports(ctx, u.ID)
	if len(reports) != 1 || reports[0].Text != "Bakıyorum.\n\nX hissesini al." || *reports[0].MessageID != saved[5].ID {
		t.Fatalf("bildirilen metin: %+v", reports)
	}

	// Metinsiz ekli mesaj (yalnızca belge) da yeni bir tur başlatır.
	more, err := st.AppendMessages(ctx, u.ID, conv.ID, []store.Message{
		text(store.RoleUser, store.OriginDocument, "<document index=\"1\" source=\"photo\" pages=\"1\" note=\"…\">\nMIGROS\n</document>"),
		text(store.RoleAssistant, "", "Fişte bir harcama var."),
	}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(map[string]any{"v": 1, "conversationId": conv.ID.Hex(), "messageId": more[1].ID.Hex(), "reason": "wrong"})
	req = httptest.NewRequest(http.MethodPost, "/v1/chat/report", bytes.NewReader(raw))
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: u.ID}))
	h.ServeHTTP(httptest.NewRecorder(), req)
	reports, _ = st.ChatReports(ctx, u.ID)
	var docReport string
	for _, r := range reports {
		if *r.MessageID == more[1].ID {
			docReport = r.Text
		}
	}
	if docReport != "Fişte bir harcama var." {
		t.Fatalf("ekli turun metni: %q", docReport)
	}
}
