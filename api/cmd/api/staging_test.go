package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/phone"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

const stagingCode = "246810"

// newStagingServer test sunucusunu main'deki gibi kurar (APP_ENV=staging +
// OTP_TEST_CODE): dev yüzeyi kapalı, dev token yok, SMS sağlayıcısı yok, kod
// sabit. Resend bağlıymış gibi bir posta kutusu verilir; hiçbir şey gitmemeli.
func newStagingServer(t *testing.T) (http.Handler, *inbox) {
	t.Helper()
	st := memstore.New()
	secret := []byte(strings.Repeat("s", 40))
	codes := otp.NewService(st, secret)
	codes.TestCode = stagingCode
	box := &inbox{}
	authSvc := &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour,
		Codes: codes, Mailer: box}
	s := &server{
		dev: false, store: st, auth: authSvc,
		phone:     &phone.Service{Users: st, Codes: codes},
		chat:      &chat.Handler{Store: st},
		memory:    &memory.Service{Store: st},
		graphql:   graph.NewHandler(&graph.Resolver{Store: st}, false),
		reminders: &reminder.Scheduler{Store: st, Push: &pushLog{}},
	}
	return s.routes(), box
}

// signIn sabit kodla e-postayla girer ve erişim token'ını döndürür.
func signIn(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": email}); r.status != http.StatusNoContent {
		t.Fatalf("email/start %s: %d %s", email, r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": email, "code": stagingCode})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify %s: %d %s", email, r.status, r.body)
	}
	return r.json(t)["accessToken"].(string)
}

func TestStagingOTPTestFlow(t *testing.T) {
	h, box := newStagingServer(t)

	// E-postayla giriş: kod gitmez, sabit kod geçer; yanlış kod geçmez.
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "deneme@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": "deneme@ornek.com", "code": "135791"}); r.errCode(t) != "code_invalid" {
		t.Fatalf("yanlış kod: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": "deneme@ornek.com", "code": stagingCode})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify: %d %s", r.status, r.body)
	}
	tok := r.json(t)["accessToken"].(string)
	// Bekleme süresi sürer.
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "baska@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "baska@ornek.com"}); r.status != http.StatusTooManyRequests {
		t.Fatalf("bekleme süresi: %d %s", r.status, r.body)
	}

	// Telefon zorunluyken (REQUIRE_PHONE_VERIFICATION=true) SMS sağlayıcısı olmadan sabit kodla doğrulanır.
	if code := gqlCode(gql(t, h, tok, `{ finance { serverTime } }`, nil)); code != "PHONE_VERIFICATION_REQUIRED" {
		t.Fatalf("finance: %v", code)
	}
	if r := call(t, h, "/v1/phone/start", tok, map[string]any{"phone": "+905321234567"}); r.status != http.StatusNoContent {
		t.Fatalf("phone/start: %d %s", r.status, r.body)
	}
	r = call(t, h, "/v1/phone/verify", tok, map[string]any{"phone": "+905321234567", "code": stagingCode})
	if r.status != http.StatusOK || r.json(t)["phone"] != "+905321234567" {
		t.Fatalf("phone/verify: %d %s", r.status, r.body)
	}
	if res := gql(t, h, tok, `{ finance { serverTime } }`, nil); gqlCode(res) != nil {
		t.Fatalf("telefon doğrulanınca finans açılmalı: %v", res)
	}

	// Numara tekliği sürer: ikinci hesap aynı numarayı sabit kodla da alamaz.
	tok2 := signIn(t, h, "ikinci@ornek.com")
	if r := call(t, h, "/v1/phone/start", tok2, map[string]any{"phone": "+905321234567"}); r.status != http.StatusNoContent {
		t.Fatalf("phone/start: %d %s", r.status, r.body)
	}
	r = call(t, h, "/v1/phone/verify", tok2, map[string]any{"phone": "+905321234567", "code": stagingCode})
	if r.status != http.StatusConflict || r.errCode(t) != "phone_in_use" {
		t.Fatalf("phone_in_use: %d %s", r.status, r.body)
	}

	if len(box.codes) != 0 {
		t.Fatalf("test kipinde hiçbir kod gönderilmemeli: %v", box.codes)
	}
}

// staging production gibidir: playground, /v1/dev/*, şema sorgulama ve dev token kapalı.
func TestStagingClosesDevSurface(t *testing.T) {
	h, _ := newStagingServer(t)
	tok := signIn(t, h, "deneme@ornek.com")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/playground", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("playground kapalı olmalı: %d", rec.Code)
	}
	if r := call(t, h, "/v1/dev/notifications/run", tok, map[string]any{"now": time.Now().Format(time.RFC3339)}); r.status != http.StatusNotFound {
		t.Fatalf("dev tetikleyici kapalı olmalı: %d", r.status)
	}
	r := call(t, h, "/graphql", tok, map[string]any{"query": `{ __schema { queryType { name } } }`})
	if errs, _ := r.json(t)["errors"].([]any); len(errs) == 0 {
		t.Fatalf("şema sorgulama kapalı olmalı: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/graphql", devToken, map[string]any{"query": `{ me { id } }`}); r.status != http.StatusUnauthorized {
		t.Fatalf("dev token geçmemeli: %d %s", r.status, r.body)
	}
}
