package main

import (
	"net/http"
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

// REQUIRE_PHONE_VERIFICATION=false (v1 varsayılanı): finans ve sohbet telefon
// istemez; /v1/phone/* ileride isteğe bağlı "telefon ekle" için çalışmaya devam eder.
// Zorunlu hâli TestEmailPhoneFinanceAndChatFlow denetler.
func TestPhoneOptional(t *testing.T) {
	st := memstore.New()
	secret := []byte(strings.Repeat("s", 40))
	codes := otp.NewService(st, secret)
	box := &inbox{}
	s := &server{
		store: st,
		auth: &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour,
			Codes: codes, Mailer: box},
		phone:         &phone.Service{Users: st, Codes: codes, SMS: box},
		chat:          &chat.Handler{Store: st},
		memory:        &memory.Service{Store: st},
		graphql:       graph.NewHandler(&graph.Resolver{Store: st, PhoneOptional: true}, false),
		reminders:     &reminder.Scheduler{Store: st, Push: &pushLog{}},
		phoneOptional: true,
	}
	h := s.routes()

	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "ayse@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": "ayse@ornek.com", "code": box.get("ayse@ornek.com")})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify: %d %s", r.status, r.body)
	}
	tok := r.json(t)["accessToken"].(string)

	// Telefon doğrulanmadan finans ve sohbet açık.
	if res := gql(t, h, tok, `{ finance { serverTime } }`, nil); gqlCode(res) != nil {
		t.Fatalf("finance telefon istememeli: %v", res)
	}
	chatBody := map[string]any{"v": 1, "message": map[string]any{"text": "merhaba"}}
	// Sohbet bağlamını artık sunucu kurar; istek telefon kapısına (403) takılmadan akışa geçmeli.
	if r := call(t, h, "/v1/chat", tok, chatBody); r.status == http.StatusForbidden {
		t.Fatalf("sohbet telefon kapısına takılmamalı: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/chat", "", chatBody); r.status != http.StatusUnauthorized {
		t.Fatalf("oturum yine gerekli: %d", r.status)
	}

	// Telefon uçları durur.
	if r := call(t, h, "/v1/phone/start", tok, map[string]any{"phone": "+905321234567"}); r.status != http.StatusNoContent {
		t.Fatalf("phone/start: %d %s", r.status, r.body)
	}
	r = call(t, h, "/v1/phone/verify", tok, map[string]any{"phone": "+905321234567", "code": box.get("+905321234567")})
	if r.status != http.StatusOK || r.json(t)["phone"] != "+905321234567" {
		t.Fatalf("phone/verify: %d %s", r.status, r.body)
	}
}
