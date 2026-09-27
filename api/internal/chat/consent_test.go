package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

func (e *env) withdrawConsent() {
	e.t.Helper()
	if _, err := e.store.WithdrawAIConsent(context.Background(), e.user.ID, fixedNow); err != nil {
		e.t.Fatal(err)
	}
}

// Onay yoksa ya da geri çekildiyse sohbet 403 ai_consent_required döner; model
// çağrılmaz, sohbet açılmaz, mesaj sayılmaz. Metin istemcinin dilinde.
func TestChatRequiresConsent(t *testing.T) {
	for locale, want := range map[string]string{
		"tr-TR": "Asistanı kullanmak için önce verilerini kullanmasına izin ver.",
		"en-US": "To use the assistant, allow it to use your data first.",
		"fr-CA": "Pour utiliser l’assistant, autorisez-le d’abord à utiliser vos données.",
	} {
		e := newEnv(t, aitest.Message("end_turn", aitest.Text("Tamam.")))
		e.h.Quota = &Quota{FreePerMonth: 5}
		e.withdrawConsent()
		res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "bütçem nasıl"}, "locale": locale})
		var body struct {
			Error struct{ Code, Message string } `json:"error"`
		}
		_ = json.Unmarshal([]byte(res.body), &body)
		if res.status != http.StatusForbidden || body.Error.Code != "ai_consent_required" || body.Error.Message != want {
			t.Fatalf("%s: %d %s", locale, res.status, res.body)
		}
		if len(e.ai.Requests()) != 0 || e.conversations() != 0 || e.aiUsed() != 0 {
			t.Fatalf("%s: onaysız istek hiçbir şey yapmamalı", locale)
		}
	}
	// Eski sürümdeki onay da geçmez.
	e := newEnv(t)
	if _, err := e.store.SetAIConsent(context.Background(), e.user.ID, "2025-01-01", fixedNow); err != nil {
		t.Fatal(err)
	}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "?"}}); res.status != http.StatusForbidden {
		t.Fatalf("eski sürüm: %d", res.status)
	}
}

func consentCall(t *testing.T, h http.Handler, method string, userID store.ID, body any) (int, map[string]any) {
	t.Helper()
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, "/v1/me/ai-consent", bytes.NewReader(raw))
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// Onay uçları: oku, ver (yalnızca güncel sürüm), geri çek; sohbet buna uyar.
func TestConsentEndpoints(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.withdrawConsent()
	now := fixedNow.Add(time.Hour)
	h := &ConsentHandler{Store: e.store, Now: func() time.Time { return now }}

	code, body := consentCall(t, h, http.MethodGet, e.user.ID, nil)
	if code != http.StatusOK || body["granted"] != false || body["currentVersion"] != AIConsentVersion || body["withdrawnAt"] == nil {
		t.Fatalf("okuma: %d %v", code, body)
	}
	if code, _ := consentCall(t, h, http.MethodPost, e.user.ID, map[string]any{"version": "1999-01-01"}); code != http.StatusBadRequest {
		t.Fatalf("bilinmeyen sürüm: %d", code)
	}
	code, body = consentCall(t, h, http.MethodPost, e.user.ID, map[string]any{"version": AIConsentVersion})
	if code != http.StatusOK || body["granted"] != true || body["version"] != AIConsentVersion ||
		body["grantedAt"] != now.Format(time.RFC3339) {
		t.Fatalf("onay: %d %v", code, body)
	}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK || res.text() != "Tamam." {
		t.Fatalf("onaydan sonra sohbet: %d %s", res.status, res.body)
	}
	code, body = consentCall(t, h, http.MethodDelete, e.user.ID, nil)
	if code != http.StatusOK || body["granted"] != false || body["version"] != nil {
		t.Fatalf("geri çekme: %d %v", code, body)
	}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusForbidden {
		t.Fatalf("geri çekilince sohbet: %d", res.status)
	}
	if code, _ := consentCall(t, h, http.MethodPut, e.user.ID, nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT: %d", code)
	}
}

// Hafıza çıkarımı gibi uçlar RequireConsent ile korunur.
func TestRequireConsentMiddleware(t *testing.T) {
	e := newEnv(t)
	reached := false
	h := RequireConsent(e.store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusNoContent)
	}))
	call := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/memory/extract", strings.NewReader("{}"))
		req.Header.Set("Accept-Language", "fr-CA,fr;q=0.9")
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: e.user.ID}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call(); rec.Code != http.StatusNoContent || !reached {
		t.Fatalf("onaylı: %d", rec.Code)
	}
	reached = false
	e.withdrawConsent()
	rec := call()
	if rec.Code != http.StatusForbidden || reached || !strings.Contains(rec.Body.String(), "autorisez-le") {
		t.Fatalf("onaysız: %d %s", rec.Code, rec.Body)
	}
}

// Kurulumdaki örnek mesaj (intro) kullanıcı başına bir kez kotadan düşmez.
func TestIntroMessageIsFreeOnce(t *testing.T) {
	e := newEnv(t,
		aitest.Message("end_turn", aitest.Text("Kahveyi ekleyeyim.")),
		aitest.Message("end_turn", aitest.Text("Tamam.")),
		aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.h.Quota = &Quota{FreePerMonth: 1}
	intro := map[string]any{"message": map[string]any{"text": "Kahve 85 TL ekle"}, "intro": true}
	if res := e.post(e.user.ID, intro); res.status != http.StatusOK || e.aiUsed() != 0 {
		t.Fatalf("ilk örnek mesaj ücretsiz: %d, sayaç %d", res.status, e.aiUsed())
	}
	settings, _ := e.store.AssistantSettings(context.Background(), e.user.ID)
	if settings.IntroUsedAt == nil {
		t.Fatal("örnek mesaj kullanıldı olarak yazılmalı")
	}
	// İkinci "intro" normal sayılır; hak dolunca 402.
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Kahve 85 TL ekle"}, "intro": true}); res.status != http.StatusOK || e.aiUsed() != 1 {
		t.Fatalf("ikinci örnek mesaj sayılmalı: %d, sayaç %d", res.status, e.aiUsed())
	}
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "bir daha"}}); res.status != http.StatusPaymentRequired {
		t.Fatalf("hak doldu: %d", res.status)
	}
}
