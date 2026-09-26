package phone

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tursucu/yabidi/api/internal/sender"
)

// Twilio üzerinden uçtan uca: başarılı gönderimde kod SMS metnindedir; Twilio
// hatası istemciye ayrıntısız 503 unavailable döner, günlükte yalnızca Twilio
// hata kodu kalır (numara ve Twilio metni yok).
func TestStartViaTwilio(t *testing.T) {
	var (
		mu     sync.Mutex
		body   string
		status = http.StatusCreated
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mu.Lock()
		defer mu.Unlock()
		body = r.PostForm.Get("Body")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusCreated {
			_, _ = w.Write([]byte(`{"sid":"SMabc","status":"accepted"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":21408,"message":"Permission to send an SMS has not been enabled for the region indicated by the 'To' number: +905559876543","status":400}`))
	}))
	defer srv.Close()

	e := newEnv(t)
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	e.svc.Logger = logger
	e.svc.SMS = &sender.Twilio{AccountSID: "AC" + strings.Repeat("0", 32), AuthToken: "auth-token-value", From: "YABIDI",
		BaseURL: srv.URL, Logger: logger}

	if rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905321234567"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	mu.Lock()
	code := strings.TrimSuffix(strings.TrimPrefix(body, "yabidi doğrulama kodun: "), ". Kimseyle paylaşma.")
	mu.Unlock()
	if rec := e.do(e.h.Verify, e.a.ID, `{"phone":"+905321234567","code":"`+code+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("verify %q: %d %s", code, rec.Code, rec.Body)
	}

	mu.Lock()
	status = http.StatusBadRequest
	mu.Unlock()
	rec := e.do(e.h.Start, e.a.ID, `{"phone":"+905559876543"}`)
	if rec.Code != http.StatusServiceUnavailable || errCode(rec) != "unavailable" ||
		strings.Contains(rec.Body.String(), "21408") || strings.Contains(rec.Body.String(), "Permission") {
		t.Fatalf("Twilio hatası ayrıntısız 503 olmalı: %d %s", rec.Code, rec.Body)
	}
	out := logs.String()
	if !strings.Contains(out, "21408") || strings.Contains(out, "5559876543") || strings.Contains(out, "5321234567") ||
		strings.Contains(out, "Permission") || strings.Contains(out, code) {
		t.Fatalf("günlük: %s", out)
	}
}
