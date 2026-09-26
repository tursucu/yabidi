package otp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

const testCode = "246810"

// Test sunucusu: kod sabittir; bütün kurallar aynen geçerlidir.
func TestFixedTestCode(t *testing.T) {
	s, st, c := newSvc()
	s.TestCode = testCode
	ctx := context.Background()
	if !s.TestMode() {
		t.Fatal("TestCode varken TestMode açık olmalı")
	}

	// Her adres aynı kodu alır; kod yine düz saklanmaz.
	for _, addr := range []string{email, "baska@ornek.com"} {
		code, err := s.Issue(ctx, store.CodeEmail, addr, nil)
		if err != nil || code != testCode {
			t.Fatalf("%s: %q %v", addr, code, err)
		}
		saved, _ := st.VerificationCode(ctx, store.CodeEmail, addr)
		if len(saved.CodeHash) != 64 || strings.Contains(saved.CodeHash, testCode) {
			t.Fatalf("kod düz saklanmamalı: %+v", saved)
		}
	}
	if err := s.Verify(ctx, store.CodeEmail, "baska@ornek.com", nil, testCode); err != nil {
		t.Fatalf("sabit kod geçmeli: %v", err)
	}
	// Tek kullanımlık; istenmemiş adreste geçmez (her şeyi açan anahtar değildir).
	if err := s.Verify(ctx, store.CodeEmail, "baska@ornek.com", nil, testCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("kullanılmış kod: %v", err)
	}
	if err := s.Verify(ctx, store.CodeEmail, "istenmemis@ornek.com", nil, testCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("kod istenmeden: %v", err)
	}

	// Bekleme süresi sürer.
	var lim *LimitError
	if _, err := s.Issue(ctx, store.CodeEmail, email, nil); !errors.As(err, &lim) {
		t.Fatalf("60 sn bekleme test kipinde de geçerli: %v", err)
	}

	// Deneme hakkı sürer: beş yanlıştan sonra sabit kod da geçmez.
	for i := 1; i <= 4; i++ {
		if err := s.Verify(ctx, store.CodeEmail, email, nil, "135791"); !errors.Is(err, ErrCodeInvalid) {
			t.Fatalf("yanlış deneme %d: %v", i, err)
		}
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, "135791"); !errors.Is(err, ErrAttemptsExceeded) {
		t.Fatalf("beşinci yanlış deneme hakkı bitirmeli: %v", err)
	}
	if err := s.Verify(ctx, store.CodeEmail, email, nil, testCode); !errors.Is(err, ErrAttemptsExceeded) {
		t.Fatalf("hak bitince sabit kod da geçmemeli: %v", err)
	}

	// Süre sürer.
	c.add(time.Minute)
	if _, err := s.Issue(ctx, store.CodeEmail, email, nil); err != nil {
		t.Fatal(err)
	}
	c.add(10 * time.Minute)
	if err := s.Verify(ctx, store.CodeEmail, email, nil, testCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("süresi dolan sabit kod: %v", err)
	}

	// Saatlik sınır sürer (adres başına 5 kod).
	const phone = "+905321234567"
	a, b := store.NewID(), store.NewID()
	for i := 0; i < 5; i++ {
		if _, err := s.Issue(ctx, store.CodePhone, phone, &a); err != nil {
			t.Fatalf("kod %d: %v", i+1, err)
		}
		c.add(61 * time.Second)
	}
	if _, err := s.Issue(ctx, store.CodePhone, phone, &a); !errors.As(err, &lim) {
		t.Fatalf("saatte en çok 5 kod: %v", err)
	}
	// Telefon kodu isteyen kullanıcıya bağlıdır: B, A'nın isteğiyle doğrulayamaz.
	if err := s.Verify(ctx, store.CodePhone, phone, &b, testCode); !errors.Is(err, ErrCodeInvalid) {
		t.Fatalf("başka kullanıcı: %v", err)
	}
	if err := s.Verify(ctx, store.CodePhone, phone, &a, testCode); err != nil {
		t.Fatalf("A doğrulayabilmeli: %v", err)
	}
}

func TestTestModeOff(t *testing.T) {
	s, _, _ := newSvc()
	var none *Service
	if s.TestMode() || none.TestMode() {
		t.Fatal("varsayılan kapalı")
	}
	code, err := s.Issue(context.Background(), store.CodeEmail, email, nil)
	if err != nil || !validFormat(code) {
		t.Fatalf("rastgele kod: %q %v", code, err)
	}
	s2, _, _ := newSvc()
	s2.TestCode = "12345"
	if _, err := s2.Issue(context.Background(), store.CodeEmail, email, nil); err == nil {
		t.Fatal("biçimsiz test kodu reddedilmeli")
	}
}
