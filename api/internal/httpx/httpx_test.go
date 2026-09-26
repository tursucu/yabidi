package httpx

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

type fakeAuth struct{ id store.ID }

func (f fakeAuth) Authenticate(_ context.Context, token string) (Principal, error) {
	if token == "good" {
		return Principal{UserID: f.id, Provider: "dev"}, nil
	}
	return Principal{}, errors.New("hayır")
}

func TestRequireAuth(t *testing.T) {
	id := store.NewID()
	h := RequireAuth(fakeAuth{id})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFrom(r.Context())
		if !ok || p.UserID != id {
			t.Error("principal bağlamda olmalı")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, c := range []struct {
		header string
		want   int
	}{
		{"", http.StatusUnauthorized},
		{"Bearer bad", http.StatusUnauthorized},
		{"Basic good", http.StatusUnauthorized},
		{"Bearer good", http.StatusNoContent},
		{"bearer good", http.StatusNoContent},
	} {
		req := httptest.NewRequest(http.MethodPost, "/x", nil)
		if c.header != "" {
			req.Header.Set("Authorization", c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%q: durum %d, beklenen %d", c.header, rec.Code, c.want)
		}
	}
}

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(60, 2)
	now := time.Unix(1000, 0)
	l.now = func() time.Time { return now }
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("ilk istek geçmeli")
	}
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("ikinci istek (patlama) geçmeli")
	}
	if ok, wait := l.Allow("k"); ok || wait <= 0 {
		t.Fatal("üçüncü istek durmalı")
	}
	if ok, _ := l.Allow("baska"); !ok {
		t.Fatal("başka anahtar etkilenmemeli")
	}
	now = now.Add(time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("bir saniye sonra jeton dolmalı")
	}
}

func TestRateLimiterPerHour(t *testing.T) {
	l := NewRateLimiterPer(20, time.Hour)
	now := time.Unix(1000, 0)
	l.now = func() time.Time { return now }
	for i := 0; i < 20; i++ {
		if ok, _ := l.Allow("ip"); !ok {
			t.Fatalf("istek %d geçmeli", i+1)
		}
	}
	ok, wait := l.Allow("ip")
	if ok || wait != 3*time.Minute {
		t.Fatalf("21. istek durmalı, bir jeton 3 dakikada dolar: %v %v", ok, wait)
	}
	// Temizlik dolmamış kovayı silmez: 11 dakika boşta kalınca sınır sıfırlanmamalı.
	now = now.Add(11 * time.Minute)
	for i := 0; i < 2000; i++ {
		l.Allow("başka-" + strconv.Itoa(i)) // temizliği tetikler
	}
	allowed := 0
	for i := 0; i < 20; i++ {
		if ok, _ := l.Allow("ip"); ok {
			allowed++
		}
	}
	if allowed != 3 { // 11 dakikada 3,67 jeton
		t.Fatalf("11 dakika sonra 3 istek geçmeli: %d", allowed)
	}
}

func TestRateLimitCode(t *testing.T) {
	h := RateLimitCode(NewRateLimiter(1, 1), "kod", "too_many_requests")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), `"code":"too_many_requests"`) || rec.Header().Get("Retry-After") != "60" {
		t.Fatalf("too_many_requests bekleniyordu: %d %s %q", rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	l := NewRateLimiter(1, 1)
	h := RateLimit(l, "test")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("429 ve Retry-After bekleniyordu: %d", rec.Code)
	}
}

func TestRecoverAndRequestID(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") }),
		RequestID, AccessLog(logger), Recover(logger))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "abc-123")
	req.Header.Set("Authorization", "Bearer gizli-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("500 bekleniyordu: %d", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") != "abc-123" {
		t.Fatal("istek kimliği korunmalı")
	}
	if strings.Contains(logs.String(), "gizli-token") {
		t.Fatal("token loglanmamalı")
	}
	req.Header.Set("X-Request-ID", "kötü id!")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if id := rec.Header().Get("X-Request-ID"); id == "" || id == "kötü id!" {
		t.Fatalf("geçersiz kimlik yenilenmeli: %q", id)
	}
}

func TestDecodeJSON(t *testing.T) {
	var v struct{ A int }
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"A":1}`))
	if err := DecodeJSON(httptest.NewRecorder(), req, &v, 100); err != nil || v.A != 1 {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"A":1}{"A":2}`))
	if err := DecodeJSON(httptest.NewRecorder(), req, &v, 100); err == nil {
		t.Fatal("fazladan veri reddedilmeli")
	}
	req = httptest.NewRequest(http.MethodPost, "/", io.NopCloser(strings.NewReader(`{"A":"`+strings.Repeat("x", 200)+`"}`)))
	if err := DecodeJSON(httptest.NewRecorder(), req, &v, 100); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("büyük gövde: %v", err)
	}
}
