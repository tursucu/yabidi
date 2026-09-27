package auth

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

	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
)

// captureMailer gönderilen kodları ve dillerini tutar (giriş ve e-posta değişikliği ayrı).
type captureMailer struct {
	mu      sync.Mutex
	codes   map[string]string
	changes map[string]string
	langs   map[string]i18n.Lang // adres → son e-postanın dili
	sent    int
	err     error
}

func (m *captureMailer) SendCode(_ context.Context, to, code string, lang i18n.Lang) error {
	return m.put(&m.codes, to, code, lang)
}

func (m *captureMailer) SendEmailChangeCode(_ context.Context, to, code string, lang i18n.Lang) error {
	return m.put(&m.changes, to, code, lang)
}

func (m *captureMailer) put(box *map[string]string, to, code string, lang i18n.Lang) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	if *box == nil {
		*box = map[string]string{}
	}
	if m.langs == nil {
		m.langs = map[string]i18n.Lang{}
	}
	(*box)[to] = code
	m.langs[to] = lang
	m.sent++
	return nil
}

func (m *captureMailer) lang(to string) i18n.Lang {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.langs[to]
}

func (m *captureMailer) code(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[to]
}

func (m *captureMailer) changeCode(to string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.changes[to]
}

// emailFixture saati ilerletilebilen e-posta girişi.
func emailFixture(t *testing.T) (*fixture, *captureMailer, *time.Time) {
	t.Helper()
	f := newFixture(t)
	now := testNow
	clock := func() time.Time { return now }
	f.svc.Now = clock
	f.svc.Codes = otp.NewService(f.svc.Store.(store.Codes), f.svc.Secret)
	f.svc.Codes.Now = clock
	m := &captureMailer{}
	f.svc.Mailer = m
	return f, m, &now
}

func TestNormalizeEmail(t *testing.T) {
	ok := map[string]string{
		"  Ayse@Ornek.COM ":         "ayse@ornek.com",
		"a.b+etiket@alt.ornek.com":  "a.b+etiket@alt.ornek.com",
		"x_y-z@xn--rnek-ssa.com.tr": "x_y-z@xn--rnek-ssa.com.tr",
	}
	for in, want := range ok {
		if got, valid := NormalizeEmail(in); !valid || got != want {
			t.Errorf("%q: %q %v, beklenen %q", in, got, valid, want)
		}
	}
	for _, bad := range []string{"", "ayse", "ayse@", "@ornek.com", "ayse@ornek", "ayse@@ornek.com", "a b@ornek.com",
		"ayse@ornek..com", "ayse@-ornek.com", "ayse@ornek.c", "ayse@ornek.123", ".ayse@ornek.com", "ay..se@ornek.com",
		"ayşe@ornek.com", "ayse@örnek.com", "<ayse@ornek.com>", "ay\nse@ornek.com", strings.Repeat("a", 65) + "@ornek.com",
		"a@" + strings.Repeat("b", 250) + ".com"} {
		if got, valid := NormalizeEmail(bad); valid {
			t.Errorf("%q geçersiz olmalı: %q", bad, got)
		}
	}
}

func TestEmailSignIn(t *testing.T) {
	f, m, _ := emailFixture(t)
	ctx := context.Background()
	if err := f.svc.StartEmail(ctx, "Ayse@Ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	code := m.code("ayse@ornek.com")
	if len(code) != 6 {
		t.Fatalf("kod küçük harfli adrese gitmeli: %v", m.codes)
	}
	resp, err := f.svc.VerifyEmail(ctx, " AYSE@ornek.com", code, Meta{UserAgent: "yabidi-ios"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.User.Provider != store.ProviderEmail || resp.User.Email != "ayse@ornek.com" || resp.AccessToken == "" || len(resp.RefreshToken) != 43 {
		t.Fatalf("yanıt: %+v", resp)
	}
	p, err := f.svc.Authenticate(ctx, resp.AccessToken)
	if err != nil || p.UserID.Hex() != resp.User.ID || p.Provider != store.ProviderEmail {
		t.Fatalf("erişim token'ı: %v %+v", err, p)
	}
	u, _ := f.svc.Store.GetUser(ctx, p.UserID)
	if u.ProviderSub != "ayse@ornek.com" || !u.EmailVerified {
		t.Fatalf("kullanıcı: %+v", u)
	}
	// Kod tek kullanımlık.
	if _, err := f.svc.VerifyEmail(ctx, "ayse@ornek.com", code, Meta{}); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("kullanılmış kod: %v", err)
	}
	// İkinci giriş aynı kullanıcı; bekleme süresi dolunca.
	f.svc.Now = func() time.Time { return testNow.Add(2 * time.Minute) }
	f.svc.Codes.Now = f.svc.Now
	if err := f.svc.StartEmail(ctx, "ayse@ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.VerifyEmail(ctx, "ayse@ornek.com", m.code("ayse@ornek.com"), Meta{})
	if err != nil || again.User.ID != resp.User.ID {
		t.Fatalf("ikinci giriş aynı kullanıcı olmalı: %v %+v", err, again.User)
	}
	if err := f.svc.StartEmail(ctx, "bozuk", ""); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("geçersiz adres: %v", err)
	}
	f.svc.Mailer = nil
	if err := f.svc.StartEmail(ctx, "yeni@ornek.com", ""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sağlayıcı yokken: %v", err)
	}
}

func TestProviderEmailVerifiedFromClaims(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	resp, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("v")), RawNonce: "v"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := store.ParseID(resp.User.ID)
	if u, _ := f.svc.Store.GetUser(ctx, id); !u.EmailVerified {
		t.Fatalf("Apple email_verified \"true\" okunmalı: %+v", u)
	}
	c := appleClaims("w")
	c["sub"], c["email"], c["email_verified"] = "apple-2", nil, nil
	resp, err = f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", c), RawNonce: "w", Email: "istemci@ornek.com"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	id, _ = store.ParseID(resp.User.ID)
	if u, _ := f.svc.Store.GetUser(ctx, id); u.EmailVerified || u.Email != "istemci@ornek.com" {
		t.Fatalf("istemcinin yolladığı adres doğrulanmamış sayılmalı: %+v", u)
	}
	resp, err = f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", googleClaims())}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	id, _ = store.ParseID(resp.User.ID)
	if u, _ := f.svc.Store.GetUser(ctx, id); !u.EmailVerified {
		t.Fatalf("Google email_verified: %+v", u)
	}
}

func TestEmailHandlers(t *testing.T) {
	f, m, now := emailFixture(t)
	h := &Handler{Service: f.svc}
	do := func(fn http.HandlerFunc, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		fn(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		return rec
	}
	errCode := func(rec *httptest.ResponseRecorder) string {
		var b struct {
			Error struct{ Code string } `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &b)
		return b.Error.Code
	}

	// Hesap varlığı sızmaz: kayıtlı ve kayıtsız adres aynı yanıtı alır.
	if _, err := f.svc.Store.UpsertUser(context.Background(), store.ProviderEmail, "var@ornek.com",
		store.Profile{Email: "var@ornek.com", EmailVerified: true}, testNow); err != nil {
		t.Fatal(err)
	}
	known := do(h.EmailStart, `{"email":"var@ornek.com"}`)
	unknown := do(h.EmailStart, `{"email":"yok@ornek.com"}`)
	if known.Code != http.StatusNoContent || unknown.Code != http.StatusNoContent ||
		known.Body.Len() != 0 || unknown.Body.Len() != 0 || m.sent != 2 {
		t.Fatalf("204 ve boş gövde bekleniyordu: %d %q / %d %q (gönderilen %d)", known.Code, known.Body, unknown.Code, unknown.Body, m.sent)
	}
	if rec := do(h.EmailStart, `{"email":"bozuk@"}`); rec.Code != http.StatusBadRequest || errCode(rec) != "invalid_email" {
		t.Fatalf("geçersiz adres: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.EmailStart, `{bozuk`); rec.Code != http.StatusBadRequest || errCode(rec) != "invalid_request" {
		t.Fatalf("bozuk json: %d %s", rec.Code, rec.Body)
	}
	// Bekleme süresi: 429 + Retry-After.
	*now = now.Add(15 * time.Second)
	rec := do(h.EmailStart, `{"email":"yok@ornek.com"}`)
	if rec.Code != http.StatusTooManyRequests || errCode(rec) != "too_many_requests" || rec.Header().Get("Retry-After") != "45" {
		t.Fatalf("bekleme süresi: %d %s %q", rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}

	// Yanlış kod, deneme hakkı, doğru kod.
	code := m.code("yok@ornek.com")
	bad := "000000"
	if code == bad {
		bad = "999999"
	}
	for i := 0; i < 4; i++ {
		if rec := do(h.EmailVerify, `{"email":"yok@ornek.com","code":"`+bad+`"}`); rec.Code != http.StatusBadRequest || errCode(rec) != "code_invalid" {
			t.Fatalf("yanlış kod %d: %d %s", i, rec.Code, rec.Body)
		}
	}
	if rec := do(h.EmailVerify, `{"email":"yok@ornek.com","code":"`+bad+`"}`); errCode(rec) != "code_attempts_exceeded" {
		t.Fatalf("beşinci yanlış: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.EmailVerify, `{"email":"yok@ornek.com","code":"`+code+`"}`); errCode(rec) != "code_attempts_exceeded" {
		t.Fatalf("hak bitince doğru kod: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.EmailVerify, `{"email":"bozuk","code":"123456"}`); errCode(rec) != "invalid_email" {
		t.Fatalf("geçersiz adresle doğrulama: %s", rec.Body)
	}

	// Süresi dolan kod.
	code = m.code("var@ornek.com")
	*now = now.Add(10 * time.Minute)
	if rec := do(h.EmailVerify, `{"email":"var@ornek.com","code":"`+code+`"}`); errCode(rec) != "code_invalid" {
		t.Fatalf("süresi dolan kod: %d %s", rec.Code, rec.Body)
	}
	// Yeni kodla giriş: 200 ve TokenResponse.
	if rec := do(h.EmailStart, `{"email":"var@ornek.com"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("yeni kod: %d %s", rec.Code, rec.Body)
	}
	rec = do(h.EmailVerify, `{"email":"VAR@ornek.com","code":"`+m.code("var@ornek.com")+`"}`)
	var resp TokenResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || resp.User.Provider != "email" || resp.AccessToken == "" {
		t.Fatalf("giriş: %d %s", rec.Code, rec.Body)
	}

	// Sağlayıcı yoksa ya da gönderim başarısızsa 503.
	*now = now.Add(time.Hour)
	m.err = errors.New("resend: 500")
	if rec := do(h.EmailStart, `{"email":"var@ornek.com"}`); rec.Code != http.StatusServiceUnavailable || errCode(rec) != "unavailable" {
		t.Fatalf("gönderim hatası: %d %s", rec.Code, rec.Body)
	}
	f.svc.Mailer = nil
	if rec := do(h.EmailStart, `{"email":"baska@ornek.com"}`); rec.Code != http.StatusServiceUnavailable || errCode(rec) != "unavailable" {
		t.Fatalf("sağlayıcı yok: %d %s", rec.Code, rec.Body)
	}
}
