package phone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

var t0 = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

type captureSMS struct {
	mu   sync.Mutex
	last map[string]string
}

func (c *captureSMS) SendSMS(_ context.Context, to, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.last == nil {
		c.last = map[string]string{}
	}
	c.last[to] = text
	return nil
}

// code SMS metnindeki 6 haneli kod.
func (c *captureSMS) code(to string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	text := c.last[to]
	i := strings.Index(text, ": ")
	if i < 0 || len(text) < i+8 {
		return ""
	}
	return text[i+2 : i+8]
}

type env struct {
	st   *memstore.Store
	svc  *Service
	sms  *captureSMS
	h    *Handler
	now  *time.Time
	a, b store.User
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st := memstore.New()
	now := t0
	clock := func() time.Time { return now }
	codes := otp.NewService(st, []byte(strings.Repeat("k", 40)))
	codes.Now = clock
	sms := &captureSMS{}
	svc := &Service{Users: st, Codes: codes, SMS: sms, Now: clock}
	a, _ := st.UpsertUser(context.Background(), store.ProviderApple, "a", store.Profile{}, t0)
	b, _ := st.UpsertUser(context.Background(), store.ProviderGoogle, "b", store.Profile{}, t0)
	return &env{st: st, svc: svc, sms: sms, h: &Handler{Service: svc}, now: &now, a: a, b: b}
}

func (e *env) do(fn http.HandlerFunc, user store.ID, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if !user.IsZero() {
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: user}))
	}
	rec := httptest.NewRecorder()
	fn(rec, req)
	return rec
}

func errCode(rec *httptest.ResponseRecorder) string {
	var b struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	return b.Error.Code
}

func TestValid(t *testing.T) {
	for _, ok := range []string{"+905321234567", "+12025550123", "+4915112345678", "+12345678", "+123456789012345"} {
		if !Valid(ok) {
			t.Errorf("%q geçerli olmalı", ok)
		}
	}
	for _, bad := range []string{"", "905321234567", "+05321234567", "+90 532 123 45 67", "+90-532-123", "+1234567",
		"+1234567890123456", "+90532123456a", "++905321234567", "+٩٠٥٣٢١٢٣٤٥٦٧"} {
		if Valid(bad) {
			t.Errorf("%q geçersiz olmalı", bad)
		}
	}
}

func TestStartAndVerify(t *testing.T) {
	e := newEnv(t)
	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	if text := e.sms.last["+905321234567"]; !strings.HasPrefix(text, "yabidi doğrulama kodun: ") || !strings.HasSuffix(text, ". Kimseyle paylaşma.") {
		t.Fatalf("SMS metni: %q", text)
	}
	code := e.sms.code("+905321234567")
	// Başka kullanıcı A'nın koduyla doğrulayamaz.
	if rec := e.do(e.h.Verify, e.b.ID, `{"phone":"+905321234567","code":"`+code+`"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("başkasının kodu: %d %s", rec.Code, rec.Body)
	}
	rec := e.do(e.h.Verify, e.a.ID, `{"phone":" +905321234567 ","code":"`+code+`"}`)
	var resp VerifyResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.Phone != "+905321234567" || !resp.PhoneVerifiedAt.Equal(t0) {
		t.Fatalf("verify: %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"phoneVerifiedAt":"2026-09-26T12:00:00Z"`) {
		t.Fatalf("zaman UTC olmalı: %s", rec.Body)
	}
	u, _ := e.st.GetUser(context.Background(), e.a.ID)
	if u.Phone != "+905321234567" || !u.PhoneVerified || !u.PhoneOK() {
		t.Fatalf("kullanıcıya yazılmalı: %+v", u)
	}
	// Kod tek kullanımlık.
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"`+code+`"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("kullanılmış kod: %s", rec.Body)
	}
}

func TestPhoneInUse(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.st.SetUserPhone(ctx, e.a.ID, "+905321234567", t0); err != nil {
		t.Fatal(err)
	}
	// Başlangıç numaranın kullanımda olduğunu söylemez (numara taraması yapılamaz).
	if rec := e.do(e.h.Start, e.b.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	rec := e.do(e.h.Verify, e.b.ID, `{"phone":"+905321234567","code":"`+e.sms.code("+905321234567")+`"}`)
	if rec.Code != http.StatusConflict || errCode(rec) != "phone_in_use" {
		t.Fatalf("başka hesaptaki numara 409 olmalı: %d %s", rec.Code, rec.Body)
	}
	if u, _ := e.st.GetUser(ctx, e.b.ID); u.PhoneVerified {
		t.Fatal("B'ye yazılmamalı")
	}
	if _, err := e.svc.Verify(ctx, e.b.ID, "+905321234567", "123456"); err == nil || errors.Is(err, store.ErrPhoneInUse) {
		t.Fatalf("tüketilen kod yeniden 409 vermemeli: %v", err)
	}
}

func TestHandlerErrors(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		name   string
		fn     http.HandlerFunc
		user   store.ID
		body   string
		status int
		code   string
	}{
		{"oturumsuz", e.h.Start, store.ID{}, `{"phone":"+905321234567"}`, http.StatusUnauthorized, "unauthorized"},
		{"biçim", e.h.Start, e.a.ID, `{"phone":"0532 123 45 67"}`, http.StatusBadRequest, "invalid_phone"},
		{"bozuk json", e.h.Start, e.a.ID, `{`, http.StatusBadRequest, "invalid_request"},
		{"doğrulamada biçim", e.h.Verify, e.a.ID, `{"phone":"+90","code":"123456"}`, http.StatusBadRequest, "invalid_phone"},
		{"kod istenmemiş", e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"123456"}`, http.StatusBadRequest, "code_invalid"},
	}
	for _, c := range cases {
		rec := e.do(c.fn, c.user, c.body)
		if rec.Code != c.status || errCode(rec) != c.code {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatal(rec.Body)
	}
	*e.now = e.now.Add(10 * time.Second)
	rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905321234567"}`)
	if rec.Code != http.StatusTooManyRequests || errCode(rec) != "too_many_requests" || rec.Header().Get("Retry-After") != "50" {
		t.Fatalf("bekleme süresi: %d %s %q", rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}
	// Süresi dolan kod.
	code := e.sms.code("+905321234567")
	*e.now = e.now.Add(10 * time.Minute)
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"`+code+`"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("süresi dolan kod: %s", rec.Body)
	}
	e.svc.SMS = nil
	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905559876543"}`); rec.Code != http.StatusServiceUnavailable || errCode(rec) != "unavailable" {
		t.Fatalf("SMS sağlayıcısı yok: %d %s", rec.Code, rec.Body)
	}
}

func TestRequire(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	dev, _ := e.st.UpsertUser(ctx, store.ProviderDev, "dev-user", store.Profile{}, t0)
	_, _ = e.st.SetUserPhone(ctx, e.b.ID, "+905559876543", t0)
	h := Require(e.st)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	gone := store.NewID()
	for _, c := range []struct {
		user   store.ID
		status int
		code   string
	}{
		{e.a.ID, http.StatusForbidden, "phone_verification_required"},
		{e.b.ID, http.StatusTeapot, ""},
		{dev.ID, http.StatusTeapot, ""},
		{gone, http.StatusUnauthorized, "unauthorized"},
		{store.ID{}, http.StatusUnauthorized, "unauthorized"},
	} {
		rec := e.do(h.ServeHTTP, c.user, `{}`)
		if rec.Code != c.status || (c.code != "" && errCode(rec) != c.code) {
			t.Errorf("%s: %d %s", c.user.Hex(), rec.Code, rec.Body)
		}
	}
}
