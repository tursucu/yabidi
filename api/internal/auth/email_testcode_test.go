package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Test sunucusu (APP_ENV=staging + OTP_TEST_CODE): e-posta gitmez, sabit kod geçer.
func TestEmailTestMode(t *testing.T) {
	const code = "246810"
	f, m, now := emailFixture(t)
	var logs bytes.Buffer
	f.svc.Logger = slog.New(slog.NewTextHandler(&logs, nil))
	f.svc.Codes.TestCode = code
	ctx := context.Background()

	// Sağlayıcı bağlı olsa da gönderilmez; günlükte kod ve tam adres yok.
	if err := f.svc.StartEmail(ctx, "Ayse@Ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	if m.sent != 0 {
		t.Fatalf("test kipinde e-posta gitmemeli: %d", m.sent)
	}
	out := logs.String()
	if !strings.Contains(out, "test modu: kod gönderilmedi") || !strings.Contains(out, "a***@ornek.com") ||
		strings.Contains(out, code) || strings.Contains(out, "ayse@ornek.com") {
		t.Fatalf("günlük: %s", out)
	}
	resp, err := f.svc.VerifyEmail(ctx, "ayse@ornek.com", code, Meta{})
	if err != nil || resp.User.Provider != store.ProviderEmail || resp.User.Email != "ayse@ornek.com" || resp.AccessToken == "" {
		t.Fatalf("sabit kodla giriş: %v %+v", err, resp)
	}

	// Sağlayıcı yokken de çalışır (test sunucusunda RESEND_API_KEY gerekmez).
	f.svc.Mailer = nil
	h := &Handler{Service: f.svc}
	rec := httptest.NewRecorder()
	h.EmailStart(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"yeni@ornek.com"}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", rec.Code, rec.Body)
	}

	// Kurallar sürer: bekleme süresi, geçersiz adres, yanlış kod, tek kullanım.
	var lim *otp.LimitError
	if err := f.svc.StartEmail(ctx, "yeni@ornek.com", ""); !errors.As(err, &lim) {
		t.Fatalf("bekleme süresi: %v", err)
	}
	if err := f.svc.StartEmail(ctx, "bozuk", ""); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("geçersiz adres: %v", err)
	}
	if _, err := f.svc.VerifyEmail(ctx, "yeni@ornek.com", "135791", Meta{}); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("yanlış kod: %v", err)
	}
	if _, err := f.svc.VerifyEmail(ctx, "yeni@ornek.com", code, Meta{}); err != nil {
		t.Fatalf("sabit kod: %v", err)
	}
	if _, err := f.svc.VerifyEmail(ctx, "yeni@ornek.com", code, Meta{}); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("kod tek kullanımlık: %v", err)
	}
	// Kod istenmemiş adreste geçmez.
	*now = now.Add(time.Minute)
	if _, err := f.svc.VerifyEmail(ctx, "hic@ornek.com", code, Meta{}); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("istenmemiş kod: %v", err)
	}

	// Test kipi kapalıyken sağlayıcısız uç eskisi gibi 503'tür.
	f.svc.Codes.TestCode = ""
	if err := f.svc.StartEmail(ctx, "baska@ornek.com", ""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sağlayıcı yok: %v", err)
	}
}
