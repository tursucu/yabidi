package otp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func newSvc() (*Service, *memstore.Store, *clock) {
	st := memstore.New()
	c := &clock{t: time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)}
	s := NewService(st, []byte(strings.Repeat("k", 40)))
	s.Now = c.now
	return s, st, c
}

const email = "ayse@ornek.com"

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestIssueAndVerify(t *testing.T) {
	s, st, _ := newSvc()
	ctx := context.Background()
	code, err := s.Issue(ctx, store.CodeEmail, email, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !validFormat(code) {
		t.Fatalf("6 rakam olmalı: %q", code)
	}
	saved, err := st.VerificationCode(ctx, store.CodeEmail, email)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.CodeHash) != 64 || strings.Contains(saved.CodeHash, code) || saved.Attempts != 0 {
		t.Fatalf("kod düz saklanmamalı: %+v", saved)
	}
	if !saved.ExpiresAt.Equal(saved.SentAt.Add(10*time.Minute)) || !saved.PurgeAt.Equal(saved.SentAt.Add(time.Hour)) {
		t.Fatalf("süreler: %+v", saved)
	}
	// Anahtar JWT sırrının kendisi değildir; aynı sırla aynı özet üretilir.
	if other := NewService(st, []byte(strings.Repeat("x", 40))); other.hash(store.CodeEmail, email, nil, code) == saved.CodeHash {
		t.Fatal("başka sırla özet aynı olmamalı")
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, " "+code+" "); err != nil {
		t.Fatalf("doğru kod: %v", err)
	}
	if _, err := st.VerificationCode(ctx, store.CodeEmail, email); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("başarılı doğrulamada kod silinmeli")
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("kod ikinci kez kullanılmamalı: %v", err)
	}
	// Kod başka hedefte geçmez.
	code2, _ := s.Issue(ctx, store.CodeEmail, "baska@ornek.com", nil)
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code2); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("başka adresin kodu: %v", err)
	}
	if err := s.Verify(ctx, store.CodePhone, "baska@ornek.com", nil, code2); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("başka amaç: %v", err)
	}
}

func TestWrongCodeAndAttempts(t *testing.T) {
	s, st, c := newSvc()
	ctx := context.Background()
	code, _ := s.Issue(ctx, store.CodeEmail, email, nil)
	for _, bad := range []string{"12345", "1234567", "abcdef", ""} {
		if err := s.Verify(ctx, store.CodeEmail, email, nil, bad); !errors.Is(err, ErrCodeInvalid) {
			t.Fatalf("biçimsiz %q: %v", bad, err)
		}
	}
	if saved, _ := st.VerificationCode(ctx, store.CodeEmail, email); saved.Attempts != 0 {
		t.Fatalf("biçimsiz kod deneme saymamalı: %d", saved.Attempts)
	}
	for i := 1; i <= 4; i++ {
		if err := s.Verify(ctx, store.CodeEmail, email, nil, wrong(code)); !errors.Is(err, ErrCodeInvalid) {
			t.Fatalf("yanlış deneme %d: %v", i, err)
		}
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, wrong(code)); !errors.Is(err, ErrAttemptsExceeded) {
		t.Fatalf("beşinci yanlış deneme hakkı bitirmeli: %v", err)
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code); !errors.Is(err, ErrAttemptsExceeded) {
		t.Fatalf("hak bitince doğru kod da geçmemeli: %v", err)
	}
	// Kayıt durur (bekleme süresi ve saatlik sınır sürer); yeni kod hakkı sıfırlar.
	if _, err := s.Issue(ctx, store.CodeEmail, email, nil); err == nil {
		t.Fatal("bekleme süresi dolmadan yeni kod verilmemeli")
	}
	c.add(time.Minute)
	fresh, err := s.Issue(ctx, store.CodeEmail, email, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, fresh); err != nil {
		t.Fatalf("yeni kod geçmeli: %v", err)
	}

	// Doğru kod beşinci denemede de geçer.
	c.add(time.Minute)
	code, _ = s.Issue(ctx, store.CodeEmail, email, nil)
	for i := 0; i < 4; i++ {
		_ = s.Verify(ctx, store.CodeEmail, email, nil, wrong(code))
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code); err != nil {
		t.Fatalf("beşinci denemede doğru kod: %v", err)
	}
}

func TestExpiry(t *testing.T) {
	s, _, c := newSvc()
	ctx := context.Background()
	code, _ := s.Issue(ctx, store.CodeEmail, email, nil)
	c.add(10*time.Minute - time.Second)
	if err := s.Verify(ctx, store.CodeEmail, email, nil, wrong(code)); !errors.Is(err, ErrCodeInvalid) {
		t.Fatal(err)
	}
	c.add(time.Second)
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("10 dakika sonra kod geçersiz olmalı: %v", err)
	}

	s2, _, c2 := newSvc()
	code, _ = s2.Issue(ctx, store.CodeEmail, email, nil)
	c2.add(10*time.Minute - time.Millisecond)
	if err := s2.Verify(ctx, store.CodeEmail, email, nil, code); err != nil {
		t.Fatalf("süre dolmadan geçmeli: %v", err)
	}
}

func TestCooldownAndHourlyLimit(t *testing.T) {
	s, _, c := newSvc()
	ctx := context.Background()
	first, _ := s.Issue(ctx, store.CodeEmail, email, nil)
	c.add(20 * time.Second)
	_, err := s.Issue(ctx, store.CodeEmail, email, nil)
	var lim *LimitError
	if !errors.As(err, &lim) || lim.RetryAfter != 40*time.Second {
		t.Fatalf("60 sn bekleme: %v", err)
	}
	// Başka adres etkilenmez.
	if _, err := s.Issue(ctx, store.CodeEmail, "baska@ornek.com", nil); err != nil {
		t.Fatal(err)
	}
	c.add(40 * time.Second)
	second, err := s.Issue(ctx, store.CodeEmail, email, nil)
	if err != nil {
		t.Fatalf("60 sn sonra yeni kod: %v", err)
	}
	if first != second {
		if err := s.Verify(ctx, store.CodeEmail, email, nil, first); !errors.Is(err, ErrCodeInvalid) {
			t.Fatalf("yeni kod eskisini geçersiz kılmalı: %v", err)
		}
	}
	start := c.t.Add(-time.Minute) // ilk gönderim
	for i := 0; i < 3; i++ {
		c.add(61 * time.Second)
		if _, err := s.Issue(ctx, store.CodeEmail, email, nil); err != nil {
			t.Fatalf("kod %d: %v", i+3, err)
		}
	}
	c.add(61 * time.Second)
	_, err = s.Issue(ctx, store.CodeEmail, email, nil)
	if !errors.As(err, &lim) || lim.RetryAfter != start.Add(time.Hour).Sub(c.t) {
		t.Fatalf("saatte en çok 5 kod: %v (beklenen %s)", err, start.Add(time.Hour).Sub(c.t))
	}
	// Kodun süresi dolsa da sınır sürer (kayıt pencere boyunca durur).
	c.t = start.Add(time.Hour - time.Second)
	if _, err := s.Issue(ctx, store.CodeEmail, email, nil); !errors.As(err, &lim) {
		t.Fatalf("pencere dolmadan: %v", err)
	}
	c.t = start.Add(time.Hour)
	code, err := s.Issue(ctx, store.CodeEmail, email, nil)
	if err != nil {
		t.Fatalf("en eski gönderim pencereden çıkınca: %v", err)
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, code); err != nil {
		t.Fatal(err)
	}
}

func TestPhoneCodeBoundToUser(t *testing.T) {
	s, st, c := newSvc()
	ctx := context.Background()
	a, b := store.NewID(), store.NewID()
	code, err := s.Issue(ctx, store.CodePhone, "+905321234567", &a)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx, store.CodePhone, "+905321234567", &b, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("başka kullanıcı A'nın kodunu kullanamamalı: %v", err)
	}
	if err := s.Verify(ctx, store.CodePhone, "+905321234567", nil, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("kullanıcısız: %v", err)
	}
	if saved, _ := st.VerificationCode(ctx, store.CodePhone, "+905321234567"); saved.Attempts != 0 {
		t.Fatal("başkasının denemesi A'nın hakkını yememeli")
	}
	if err := s.Verify(ctx, store.CodePhone, "+905321234567", &a, code); err != nil {
		t.Fatalf("A doğrulayabilmeli: %v", err)
	}
	// Aynı numaraya B'nin isteği bekleme süresine tabidir ve A'nın kodunu geçersiz kılar.
	code, _ = s.Issue(ctx, store.CodePhone, "+905559876543", &a)
	if _, err := s.Issue(ctx, store.CodePhone, "+905559876543", &b); err == nil {
		t.Fatal("aynı numaraya bekleme süresi dolmadan kod gitmemeli")
	}
	c.add(time.Minute)
	if _, err := s.Issue(ctx, store.CodePhone, "+905559876543", &b); err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(ctx, store.CodePhone, "+905559876543", &a, code); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("değiştirilen kod: %v", err)
	}
}

func TestWriteError(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
		retry  string
	}{
		{&LimitError{RetryAfter: 1500 * time.Millisecond}, http.StatusTooManyRequests, "too_many_requests", "2"},
		{&LimitError{RetryAfter: 0}, http.StatusTooManyRequests, "too_many_requests", "1"},
		{ErrCodeInvalid, http.StatusBadRequest, "code_invalid", ""},
		{ErrAttemptsExceeded, http.StatusBadRequest, "code_attempts_exceeded", ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		if !WriteError(rec, c.err) {
			t.Fatalf("%v yazılmalı", c.err)
		}
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), `"code":"`+c.code+`"`) || rec.Header().Get("Retry-After") != c.retry {
			t.Fatalf("%v: %d %s %q", c.err, rec.Code, rec.Body, rec.Header().Get("Retry-After"))
		}
	}
	if WriteError(httptest.NewRecorder(), errors.New("başka")) {
		t.Fatal("tanınmayan hata yazılmamalı")
	}
}
