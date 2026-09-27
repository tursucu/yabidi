package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/push"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Uçtan uca: gerçek mux, ara katmanlar ve bellek deposu.

const devToken = "dev-token-0123456789"

// inbox e-postayla giden kodları tutar (giriş ve e-posta değişikliği ayrı).
type inbox struct {
	mu      sync.Mutex
	codes   map[string]string
	changes map[string]string
	langs   map[string]i18n.Lang // adres → son e-postanın dili
}

func (b *inbox) put(to, code string, lang i18n.Lang) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.codes == nil {
		b.codes = map[string]string{}
	}
	b.codes[to] = code
	b.setLang(to, lang)
}

func (b *inbox) setLang(to string, lang i18n.Lang) {
	if b.langs == nil {
		b.langs = map[string]i18n.Lang{}
	}
	b.langs[to] = lang
}

func (b *inbox) lang(to string) i18n.Lang {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.langs[to]
}

func (b *inbox) get(to string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.codes[to]
}

func (b *inbox) change(to string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.changes[to]
}

func (b *inbox) SendCode(_ context.Context, to, code string, lang i18n.Lang) error {
	b.put(to, code, lang)
	return nil
}

func (b *inbox) SendEmailChangeCode(_ context.Context, to, code string, lang i18n.Lang) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.changes == nil {
		b.changes = map[string]string{}
	}
	b.changes[to] = code
	b.setLang(to, lang)
	return nil
}

type pushLog struct {
	mu   sync.Mutex
	sent []push.Message
}

func (p *pushLog) Send(_ context.Context, _ store.Device, m push.Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent = append(p.sent, m)
	return nil
}

func newTestServer(t *testing.T, dev bool) (http.Handler, *inbox, *pushLog, *memstore.Store) {
	t.Helper()
	st := memstore.New()
	secret := []byte(strings.Repeat("s", 40))
	codes := otp.NewService(st, secret)
	box := &inbox{}
	authSvc := &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour,
		Codes: codes, Mailer: box, DevToken: devToken}
	pl := &pushLog{}
	s := &server{
		dev: dev, store: st, auth: authSvc,
		chat:      &chat.Handler{Store: st},
		memory:    &memory.Service{Store: st},
		graphql:   graph.NewHandler(&graph.Resolver{Store: st}, dev),
		reminders: &reminder.Scheduler{Store: st, Push: pl},
	}
	return s.routes(), box, pl, st
}

type reply struct {
	status int
	header http.Header
	body   []byte
}

func (r reply) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.body, &m); err != nil {
		t.Fatalf("JSON değil: %d %s", r.status, r.body)
	}
	return m
}

func (r reply) errCode(t *testing.T) string {
	t.Helper()
	e, _ := r.json(t)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func call(t *testing.T, h http.Handler, path, token string, body any) reply {
	t.Helper()
	var buf io.Reader = http.NoBody
	if body != nil {
		raw, _ := json.Marshal(body)
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(http.MethodPost, path, buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return reply{status: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}
}

func gql(t *testing.T, h http.Handler, token, query string, vars map[string]any) map[string]any {
	t.Helper()
	r := call(t, h, "/graphql", token, map[string]any{"query": query, "variables": vars})
	if r.status != http.StatusOK {
		t.Fatalf("graphql: %d %s", r.status, r.body)
	}
	return r.json(t)
}

func gqlCode(res map[string]any) any {
	errs, _ := res["errors"].([]any)
	if len(errs) == 0 {
		return nil
	}
	return errs[0].(map[string]any)["extensions"].(map[string]any)["code"]
}

func TestEmailFinanceAndChatFlow(t *testing.T) {
	h, box, pl, _ := newTestServer(t, true)

	// 1. E-postayla giriş.
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "Ayse@Ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": "ayse@ornek.com", "code": box.get("ayse@ornek.com")})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify: %d %s", r.status, r.body)
	}
	tok := r.json(t)["accessToken"].(string)
	me := gql(t, h, tok, `{ me { provider email emailVerified } }`, nil)["data"].(map[string]any)["me"].(map[string]any)
	if me["provider"] != "EMAIL" || me["emailVerified"] != true {
		t.Fatalf("me: %v", me)
	}
	// Telefon alanları ve uçları yok (v1'den kaldırıldı).
	if r := call(t, h, "/graphql", tok, map[string]any{"query": `{ me { phoneVerified } }`}); r.status != http.StatusUnprocessableEntity {
		t.Fatalf("me.phoneVerified olmamalı: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/phone/start", tok, map[string]any{"phone": "+905321234567"}); r.status != http.StatusNotFound {
		t.Fatalf("phone/start olmamalı: %d", r.status)
	}

	// 2. Finans ve sohbet girişten hemen sonra açık.
	if res := gql(t, h, tok, `{ finance { serverTime } }`, nil); gqlCode(res) != nil {
		t.Fatalf("finance: %v", res)
	}
	chatBody := map[string]any{"v": 1, "message": map[string]any{"text": "merhaba"}}
	if r := call(t, h, "/v1/chat", "", chatBody); r.status != http.StatusUnauthorized {
		t.Fatalf("oturumsuz chat: %d", r.status)
	}
	// Yapay zeka onayı olmadan sohbet ve hafıza çıkarımı 403; onay sunucuya yazılınca açılır.
	if r := call(t, h, "/v1/chat", tok, chatBody); r.status != http.StatusForbidden || !strings.Contains(string(r.body), `"code":"ai_consent_required"`) {
		t.Fatalf("onaysız chat: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/chat/memory/extract", tok, map[string]any{"conversationId": strings.Repeat("a", 24)}); r.status != http.StatusForbidden {
		t.Fatalf("onaysız hafıza çıkarımı: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/me/ai-consent", tok, map[string]any{"version": chat.AIConsentVersion}); r.status != http.StatusOK ||
		r.json(t)["granted"] != true {
		t.Fatalf("onay: %d %s", r.status, r.body)
	}
	// Bağlamı sunucu kurar; burada AI anahtarı olmadığı için akış ai_unavailable ile biter.
	if r := call(t, h, "/v1/chat", tok, chatBody); r.status != http.StatusOK || !strings.Contains(string(r.body), `"code":"ai_unavailable"`) {
		t.Fatalf("chat: %d %s", r.status, r.body)
	}
	// Onay geri çekilince sohbet yeniden kapanır.
	withdraw := httptest.NewRequest(http.MethodDelete, "/v1/me/ai-consent", http.NoBody)
	withdraw.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, withdraw)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"granted":false`) {
		t.Fatalf("onayı geri çekme: %d %s", rec.Code, rec.Body)
	}
	if r := call(t, h, "/v1/chat", tok, chatBody); r.status != http.StatusForbidden {
		t.Fatalf("geri çekilen onayla chat: %d %s", r.status, r.body)
	}
	dev := map[string]any{"in": map[string]any{"token": strings.Repeat("ab", 32), "platform": "ios", "environment": "sandbox", "locale": "tr-TR"}}
	if res := gql(t, h, tok, `mutation($in: DeviceInput!) { registerDevice(input: $in) }`, dev); res["data"].(map[string]any)["registerDevice"] != true {
		t.Fatalf("registerDevice: %v", res)
	}
	sync := `mutation($c: FinanceChanges!) { syncFinance(changes: $c) { upserted } }`
	due := time.Now().UTC().Add(72 * time.Hour).Format(time.RFC3339)
	changes := map[string]any{"c": map[string]any{"upsertAccounts": []any{map[string]any{
		"id": "0a000000-0000-0000-0000-000000000005", "name": "Garanti Bonus", "institution": "Garanti BBVA", "kind": "creditCard",
		"balance": "8742.30", "currency": "TRY", "connectionBroken": false, "isManual": true, "isArchived": false,
		"minimumPayment": "1748.46", "nextPaymentDate": due,
	}}}}
	if res := gql(t, h, tok, sync, changes); gqlCode(res) != nil {
		t.Fatalf("syncFinance: %v", res)
	}

	// 3. Dev tetikleyici: 3 gün önceki 09:00 hatırlatması; bildirim listesine yazılır ve cihaza iletilir.
	loc, _ := time.LoadLocation("Europe/Istanbul")
	dueDay, _ := time.Parse(time.RFC3339, due)
	local := dueDay.In(loc)
	at := time.Date(local.Year(), local.Month(), local.Day()-3, 9, 1, 0, 0, loc)
	r = call(t, h, "/v1/dev/notifications/run", tok, map[string]any{"now": at.Format(time.RFC3339)})
	gen, _ := r.json(t)["generated"].([]any)
	if r.status != http.StatusOK || len(gen) != 1 || gen[0].(map[string]any)["title"] != "Garanti Bonus son ödeme 3 gün sonra" ||
		gen[0].(map[string]any)["pushed"] != float64(1) {
		t.Fatalf("dev tetikleyici: %d %s", r.status, r.body)
	}
	if len(pl.sent) != 1 || pl.sent[0].Link != "yabidi://debt/0A000000-0000-0000-0000-000000000005" {
		t.Fatalf("iletilen: %+v", pl.sent)
	}
	fin := gql(t, h, tok, `{ finance { notifications { title kind tone isRead } } }`, nil)
	ns := fin["data"].(map[string]any)["finance"].(map[string]any)["notifications"].([]any)
	if len(ns) != 1 || ns[0].(map[string]any)["kind"] != "payment" || ns[0].(map[string]any)["tone"] != "warning" {
		t.Fatalf("finance bildirimleri: %v", fin)
	}

	// Dev token de sohbete girer (onaydan sonra).
	if r := call(t, h, "/v1/me/ai-consent", devToken, map[string]any{"version": chat.AIConsentVersion}); r.status != http.StatusOK {
		t.Fatalf("dev onayı: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/chat", devToken, chatBody); r.status != http.StatusOK {
		t.Fatalf("dev kullanıcısı: %d %s", r.status, r.body)
	}
}

func TestEmailStartIPLimitAndEnumeration(t *testing.T) {
	h, _, _, st := newTestServer(t, false)
	if _, err := st.UpsertUser(context.Background(), store.ProviderEmail, "var@ornek.com",
		store.Profile{Email: "var@ornek.com", EmailVerified: true}, time.Now()); err != nil {
		t.Fatal(err)
	}
	known := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "var@ornek.com"})
	unknown := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "yok@ornek.com"})
	if known.status != unknown.status || !bytes.Equal(known.body, unknown.body) || known.status != http.StatusNoContent {
		t.Fatalf("hesap varlığı sızmamalı: %d %q / %d %q", known.status, known.body, unknown.status, unknown.body)
	}
	for i := 3; i <= 20; i++ {
		if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": fmt.Sprintf("kisi%d@ornek.com", i)}); r.status != http.StatusNoContent {
			t.Fatalf("istek %d: %d %s", i, r.status, r.body)
		}
	}
	r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": "kisi21@ornek.com"})
	if r.status != http.StatusTooManyRequests || r.errCode(t) != "too_many_requests" || r.header.Get("Retry-After") == "" {
		t.Fatalf("IP başına saatte 20: %d %s", r.status, r.body)
	}
	// Dev dışında tetikleyici yok.
	if r := call(t, h, "/v1/dev/notifications/run", devToken, nil); r.status != http.StatusNotFound {
		t.Fatalf("dev tetikleyici prod'da olmamalı: %d", r.status)
	}
}
