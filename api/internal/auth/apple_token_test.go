package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/tursucu/yabidi/api/internal/store"
)

// fakeAppleTokens siwa.Service'in yerine: gelen kodları kaydeder.
type fakeAppleTokens struct {
	mu    sync.Mutex
	calls []string // "userId:code"
	err   error
}

func (f *fakeAppleTokens) SaveFromCode(ctx context.Context, userID store.ID, code string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("değişim süre sınırıyla çağrılmalı")
	}
	f.calls = append(f.calls, userID.Hex()+":"+code)
	return f.err
}

// Apple girişinde authorizationCode yenileme token'ına çevrilmek üzere verilir;
// değişim başarısız olsa da giriş sürer ve kod günlüğe yazılmaz.
func TestAppleSignInSavesRefreshToken(t *testing.T) {
	f := newFixture(t)
	tokens := &fakeAppleTokens{}
	logs := &bytes.Buffer{}
	f.svc.AppleTokens = tokens
	f.svc.Logger = slog.New(slog.NewJSONHandler(logs, nil))
	ctx := context.Background()

	resp, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("n1")), RawNonce: "n1",
		AuthorizationCode: "c0de-from-apple"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens.calls) != 1 || tokens.calls[0] != resp.User.ID+":c0de-from-apple" {
		t.Fatalf("değişim: %v", tokens.calls)
	}
	// Kod yoksa (eski istemci) değişim yapılmaz.
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("n2")), RawNonce: "n2"}, Meta{}); err != nil {
		t.Fatal(err)
	}
	if len(tokens.calls) != 1 {
		t.Fatalf("kodsuz girişte değişim olmamalı: %v", tokens.calls)
	}
	// Apple'a ulaşılamasa da giriş sürer; günlüğe kod yazılmaz.
	tokens.err = errors.New("apple: HTTP 503")
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("n3")), RawNonce: "n3",
		AuthorizationCode: "second-c0de"}, Meta{}); err != nil {
		t.Fatalf("değişim hatası girişi bozmamalı: %v", err)
	}
	if out := logs.String(); !strings.Contains(out, "apple yenileme token'ı alınamadı") || strings.Contains(out, "second-c0de") {
		t.Fatalf("günlük: %s", out)
	}
	// Aşırı uzun kod Apple'a gönderilmez.
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("n4")), RawNonce: "n4",
		AuthorizationCode: strings.Repeat("x", maxAppleCodeLen+1)}, Meta{}); err != nil {
		t.Fatal(err)
	}
	if len(tokens.calls) != 2 {
		t.Fatalf("uzun kod gönderilmemeli: %d", len(tokens.calls))
	}
}
