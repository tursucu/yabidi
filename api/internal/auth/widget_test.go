package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// widgetFor girişteki erişim token'ıyla widget token'ı alır.
func widgetFor(t *testing.T, f *fixture, access string) string {
	t.Helper()
	ctx := context.Background()
	p, err := f.svc.Authenticate(ctx, access)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := f.svc.IssueWidgetToken(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp.WidgetToken, WidgetTokenPrefix) || len(resp.WidgetToken) != 47 ||
		resp.ExpiresIn != 30*24*3600 || resp.Scope != "widget:read" {
		t.Fatalf("widget token yanıtı: %+v", resp)
	}
	return resp.WidgetToken
}

func signIn(t *testing.T, f *fixture, nonce string) TokenResponse {
	t.Helper()
	resp, err := f.svc.SignInApple(context.Background(),
		AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims(nonce)), RawNonce: nonce}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func widgetOK(t *testing.T, f *fixture, token, userID string) {
	t.Helper()
	p, err := f.svc.AuthenticateWidget(context.Background(), token)
	if err != nil || p.UserID.Hex() != userID || !p.SessionID.IsZero() {
		t.Fatalf("widget token geçmeli: %+v %v", p, err)
	}
}

func widgetRejected(t *testing.T, f *fixture, token, why string) {
	t.Helper()
	if _, err := f.svc.AuthenticateWidget(context.Background(), token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("%s: widget token reddedilmeli: %v", why, err)
	}
}

// Kapsam: widget token'ı yalnızca widget doğrulamasında geçer; erişim, yenileme ve dev token'ı orada geçmez.
func TestWidgetTokenScope(t *testing.T) {
	f := newFixture(t)
	f.svc.DevToken = "dev-token-0123456789"
	ctx := context.Background()
	login := signIn(t, f, "w1")
	token := widgetFor(t, f, login.AccessToken)
	widgetOK(t, f, token, login.User.ID)

	if _, err := f.svc.Authenticate(ctx, token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("widget token erişim token'ı yerine geçmemeli: %v", err)
	}
	if _, err := f.svc.Refresh(ctx, token, Meta{}); !errors.Is(err, ErrInvalidRefresh) {
		t.Fatalf("widget token yenileme token'ı yerine geçmemeli: %v", err)
	}
	if _, err := f.svc.Refresh(ctx, strings.TrimPrefix(token, WidgetTokenPrefix), Meta{}); !errors.Is(err, ErrInvalidRefresh) {
		t.Fatalf("öneksiz widget token yenileme token'ı yerine geçmemeli: %v", err)
	}
	for why, other := range map[string]string{
		"erişim token'ı":   login.AccessToken,
		"yenileme token'ı": login.RefreshToken,
		"dev token":        "dev-token-0123456789",
		"öneksiz":          strings.TrimPrefix(token, WidgetTokenPrefix),
		"bozuk":            token[:len(token)-1] + "x",
		"başka önek":       "ybx_" + strings.TrimPrefix(token, WidgetTokenPrefix),
		"boş":              "",
	} {
		widgetRejected(t, f, other, why)
	}
	// Widget principal'ı yeni widget token'ı alamaz (oturumu yok).
	wp, _ := f.svc.AuthenticateWidget(ctx, token)
	if _, err := f.svc.IssueWidgetToken(ctx, wp); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("widget token'ıyla yeni token alınmamalı: %v", err)
	}
	// Olmayan oturum.
	if _, err := f.svc.IssueWidgetToken(ctx, httpx.Principal{UserID: wp.UserID, SessionID: store.NewID()}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("olmayan oturum: %v", err)
	}
	// Veritabanında token değil özeti durur.
	if _, err := f.svc.Store.WidgetTokenByHash(ctx, token); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("token düz saklanmamalı")
	}
}

// Döndürme ve iptal: yenisi eskisini siler; yenileme aileyi korur; çıkış, tekrar kullanım, süre ve hesap silme iptal eder.
func TestWidgetTokenLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	login := signIn(t, f, "w2")
	old := widgetFor(t, f, login.AccessToken)
	token := widgetFor(t, f, login.AccessToken)
	widgetRejected(t, f, old, "döndürülen eski token")
	widgetOK(t, f, token, login.User.ID)

	// Başka cihazdaki giriş (başka aile) bu token'a dokunmaz.
	other := signIn(t, f, "w3")
	otherToken := widgetFor(t, f, other.AccessToken)
	widgetOK(t, f, token, login.User.ID)

	// Yenileme aynı ailede yeni oturum açar; widget token'ı geçerli kalır.
	if _, err := f.svc.Refresh(ctx, login.RefreshToken, Meta{}); err != nil {
		t.Fatal(err)
	}
	widgetOK(t, f, token, login.User.ID)

	// Tekrar kullanım aileyi iptal eder: widget token'ı da gider.
	if _, err := f.svc.Refresh(ctx, login.RefreshToken, Meta{}); !errors.Is(err, ErrRefreshReused) {
		t.Fatalf("tekrar kullanım: %v", err)
	}
	widgetRejected(t, f, token, "tekrar kullanımdan sonra")
	widgetOK(t, f, otherToken, other.User.ID)

	// Çıkış.
	if err := f.svc.Logout(ctx, other.RefreshToken); err != nil {
		t.Fatal(err)
	}
	widgetRejected(t, f, otherToken, "çıkıştan sonra")

	// Süre: 30 gün.
	fresh := signIn(t, f, "w4")
	token = widgetFor(t, f, fresh.AccessToken)
	f.svc.Now = func() time.Time { return testNow.Add(30*24*time.Hour - time.Second) }
	widgetOK(t, f, token, fresh.User.ID)
	f.svc.Now = func() time.Time { return testNow.Add(30 * 24 * time.Hour) }
	widgetRejected(t, f, token, "30 gün sonra")
	f.svc.Now = clock

	// Hesap silme.
	token = widgetFor(t, f, fresh.AccessToken)
	userID, err := store.ParseID(fresh.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Store.(*memstore.Store).DeleteUserData(ctx, userID); err != nil {
		t.Fatal(err)
	}
	widgetRejected(t, f, token, "hesap silindikten sonra")
}

func TestWidgetTokenDev(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.svc.DevToken = "dev-token-0123456789"
	p, err := f.svc.Authenticate(ctx, "dev-token-0123456789")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := f.svc.IssueWidgetToken(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	widgetOK(t, f, resp.WidgetToken, p.UserID.Hex())
	again, err := f.svc.IssueWidgetToken(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	widgetRejected(t, f, resp.WidgetToken, "dev: döndürülen eski token")
	// Dev token kapanınca (dev dışı ortam) dev'de alınan token geçmez.
	f.svc.DevToken = ""
	widgetRejected(t, f, again.WidgetToken, "dev token kapalı")
	if _, err := f.svc.IssueWidgetToken(ctx, p); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("dev token kapalıyken oturumsuz principal token alamamalı: %v", err)
	}
}

func TestWidgetTokenHandler(t *testing.T) {
	f := newFixture(t)
	h := &Handler{Service: f.svc}
	login := signIn(t, f, "w5")
	p, err := f.svc.Authenticate(context.Background(), login.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.WidgetToken(rec, httptest.NewRequest(http.MethodPost, "/v1/auth/widget-token", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/widget-token", nil)
	h.WidgetToken(rec, req.WithContext(httpx.WithPrincipal(req.Context(), p)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"widgetToken":"ybw_`) ||
		!strings.Contains(rec.Body.String(), `"scope":"widget:read"`) {
		t.Fatalf("widget token: %d %s", rec.Code, rec.Body)
	}
}
