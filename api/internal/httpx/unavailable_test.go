package httpx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

type authFunc func(ctx context.Context, token string) (Principal, error)

func (f authFunc) Authenticate(ctx context.Context, token string) (Principal, error) {
	return f(ctx, token)
}

// Depo yanıt vermediği için doğrulanamayan token 401 değil 503 olur (istemci oturumu düşürmez).
func TestRequireAuthUnavailable(t *testing.T) {
	for want, err := range map[int]error{
		http.StatusServiceUnavailable: fmt.Errorf("%w: mongo", ErrAuthUnavailable),
		http.StatusUnauthorized:       errors.New("geçersiz"),
	} {
		h := RequireAuth(authFunc(func(context.Context, string) (Principal, error) { return Principal{}, err }))(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("işleyiciye ulaşmamalı") }))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer x")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%v: %d, beklenen %d", err, rec.Code, want)
		}
	}
}
