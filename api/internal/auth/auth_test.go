package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// testIdP yerel RSA anahtarlarıyla imzalar ve httptest üzerinden JWKS sunar.
type testIdP struct {
	mu   sync.Mutex
	keys map[string]*rsa.PrivateKey
	srv  *httptest.Server
	hits atomic.Int32
}

func newIdP(t *testing.T, kids ...string) *testIdP {
	t.Helper()
	p := &testIdP{keys: map[string]*rsa.PrivateKey{}}
	for _, kid := range kids {
		p.addKey(t, kid)
	}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.hits.Add(1)
		p.mu.Lock()
		defer p.mu.Unlock()
		var out struct {
			Keys []map[string]string `json:"keys"`
		}
		for kid, k := range p.keys {
			out.Keys = append(out.Keys, map[string]string{
				"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(k.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(k.E)).Bytes()),
			})
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *testIdP) addKey(t *testing.T, kid string) {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	p.keys[kid] = k
	p.mu.Unlock()
}

func (p *testIdP) sign(t *testing.T, kid string, claims jwt.MapClaims) string {
	t.Helper()
	p.mu.Lock()
	k := p.keys[kid]
	p.mu.Unlock()
	if k == nil {
		var err error
		k, err = rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(k)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var testNow = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

func clock() time.Time { return testNow }

func hexSHA(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type fixture struct {
	svc    *Service
	apple  *testIdP
	google *testIdP
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	apple := newIdP(t, "apple-1")
	google := newIdP(t, "google-1")
	aj := NewJWKS(apple.srv.URL)
	aj.Now, aj.MinRefresh = clock, 0
	gj := NewJWKS(google.srv.URL)
	gj.Now, gj.MinRefresh = clock, 0
	svc := &Service{
		Store:      memstore.New(),
		Apple:      &AppleVerifier{JWKS: aj, BundleID: "com.yabidi.app", Now: clock},
		Google:     &GoogleVerifier{JWKS: gj, ClientIDs: []string{"ios-client.apps.googleusercontent.com"}, Now: clock},
		Secret:     []byte(strings.Repeat("k", 40)),
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 60 * 24 * time.Hour,
		Now:        clock,
	}
	return &fixture{svc: svc, apple: apple, google: google}
}

func appleClaims(nonceRaw string) jwt.MapClaims {
	return jwt.MapClaims{
		"iss":            AppleIssuer,
		"aud":            "com.yabidi.app",
		"sub":            "001234.apple-user",
		"iat":            testNow.Add(-time.Minute).Unix(),
		"exp":            testNow.Add(10 * time.Minute).Unix(),
		"nonce":          hexSHA(nonceRaw),
		"email":          "x@privaterelay.appleid.com",
		"email_verified": "true",
	}
}

func TestAppleSignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	req := AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("raw-nonce-1")), RawNonce: "raw-nonce-1"}
	req.FullName = &struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
	}{"Ayşe", "Yılmaz"}
	resp, err := f.svc.SignInApple(ctx, req, Meta{UserAgent: "yabidi-ios"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.User.Provider != "apple" || resp.User.DisplayName != "Ayşe Yılmaz" || resp.ExpiresIn != 900 {
		t.Fatalf("yanıt: %+v", resp.User)
	}
	if len(resp.RefreshToken) != 43 {
		t.Fatalf("yenileme token'ı 32 bayt base64url olmalı: %d", len(resp.RefreshToken))
	}
	p, err := f.svc.Authenticate(ctx, resp.AccessToken)
	if err != nil || p.UserID.Hex() != resp.User.ID {
		t.Fatalf("erişim token'ı doğrulanmalı: %v", err)
	}
	// Erişim token'ının iddiaları.
	parsed, _, err := jwt.NewParser().ParseUnverified(resp.AccessToken, jwt.MapClaims{})
	if err != nil {
		t.Fatal(err)
	}
	claims := parsed.Claims.(jwt.MapClaims)
	if claims["iss"] != Issuer || claims["sub"] != resp.User.ID || parsed.Method.Alg() != "HS256" {
		t.Fatalf("iddialar: %v", claims)
	}
	if aud, _ := claims.GetAudience(); len(aud) != 1 || aud[0] != Audience {
		t.Fatalf("aud: %v", aud)
	}
	// İkinci giriş aynı kullanıcı (sağlayıcı + sub).
	resp2, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("n2")), RawNonce: "n2"}, Meta{})
	if err != nil || resp2.User.ID != resp.User.ID || resp2.User.DisplayName != "Ayşe Yılmaz" {
		t.Fatalf("ikinci giriş: %+v %v", resp2.User, err)
	}
}

func TestAppleRejects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	mutate := func(fn func(c jwt.MapClaims)) string {
		c := appleClaims("raw")
		fn(c)
		return f.apple.sign(t, "apple-1", c)
	}
	cases := map[string]AppleRequest{
		"yanlış nonce":   {IdentityToken: mutate(func(c jwt.MapClaims) {}), RawNonce: "başka"},
		"nonce yok":      {IdentityToken: mutate(func(c jwt.MapClaims) {}), RawNonce: ""},
		"yanlış aud":     {IdentityToken: mutate(func(c jwt.MapClaims) { c["aud"] = "com.baska.app" }), RawNonce: "raw"},
		"yanlış iss":     {IdentityToken: mutate(func(c jwt.MapClaims) { c["iss"] = "https://evil.example" }), RawNonce: "raw"},
		"süresi dolmuş":  {IdentityToken: mutate(func(c jwt.MapClaims) { c["exp"] = testNow.Add(-5 * time.Minute).Unix() }), RawNonce: "raw"},
		"exp yok":        {IdentityToken: mutate(func(c jwt.MapClaims) { delete(c, "exp") }), RawNonce: "raw"},
		"gelecek iat":    {IdentityToken: mutate(func(c jwt.MapClaims) { c["iat"] = testNow.Add(time.Hour).Unix() }), RawNonce: "raw"},
		"bilinmeyen kid": {IdentityToken: f.apple.sign(t, "yok", appleClaims("raw")), RawNonce: "raw"},
		"bozuk":          {IdentityToken: "bogus", RawNonce: "raw"},
	}
	for name, req := range cases {
		if _, err := f.svc.SignInApple(ctx, req, Meta{}); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: ErrInvalidToken bekleniyordu, %v", name, err)
		}
	}
	// HS256 ile imzalanmış (alg karışıklığı) token reddedilmeli.
	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, appleClaims("raw"))
	hs.Header["kid"] = "apple-1"
	raw, _ := hs.SignedString([]byte("any-secret"))
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: raw, RawNonce: "raw"}, Meta{}); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("HS256 reddedilmeli: %v", err)
	}
	// İmzası değiştirilmiş token.
	good := f.apple.sign(t, "apple-1", appleClaims("raw"))
	tampered := good[:len(good)-4] + "AAAA"
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: tampered, RawNonce: "raw"}, Meta{}); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("bozuk imza reddedilmeli: %v", err)
	}
}

func TestJWKSRefreshOnUnknownKid(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("a")), RawNonce: "a"}, Meta{}); err != nil {
		t.Fatal(err)
	}
	hits := f.apple.hits.Load()
	// Aynı kid önbellekten gelir.
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("b")), RawNonce: "b"}, Meta{}); err != nil {
		t.Fatal(err)
	}
	if f.apple.hits.Load() != hits {
		t.Fatal("bilinen kid için yeniden çekim olmamalı")
	}
	// Apple anahtar döndürdü: yeni kid gelince JWKS yenilenir.
	f.apple.addKey(t, "apple-2")
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-2", appleClaims("c")), RawNonce: "c"}, Meta{}); err != nil {
		t.Fatalf("yeni kid kabul edilmeli: %v", err)
	}
	if f.apple.hits.Load() != hits+1 {
		t.Fatalf("bilinmeyen kid tek bir yeniden çekim yapmalı: %d", f.apple.hits.Load()-hits)
	}
}

func TestJWKSRateLimitsRefetch(t *testing.T) {
	idp := newIdP(t, "k1")
	j := NewJWKS(idp.srv.URL)
	j.Now = clock
	j.MinRefresh = time.Minute
	ctx := context.Background()
	if _, err := j.Key(ctx, "k1"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		if _, err := j.Key(ctx, "rastgele"); !errors.Is(err, ErrUnknownKey) {
			t.Fatalf("bilinmeyen kid: %v", err)
		}
	}
	if idp.hits.Load() != 1 {
		t.Fatalf("çekimler sınırlanmalı: %d", idp.hits.Load())
	}
}

func googleClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss":            "https://accounts.google.com",
		"aud":            "ios-client.apps.googleusercontent.com",
		"sub":            "1098765",
		"iat":            testNow.Add(-time.Minute).Unix(),
		"exp":            testNow.Add(30 * time.Minute).Unix(),
		"email":          "ayse@gmail.com",
		"email_verified": true,
	}
}

func TestGoogleSignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	resp, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", googleClaims())}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.User.Provider != "google" || resp.User.Email != "ayse@gmail.com" {
		t.Fatalf("yanıt: %+v", resp.User)
	}
	c := googleClaims()
	c["iss"] = "accounts.google.com"
	if _, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", c)}, Meta{}); err != nil {
		t.Fatalf("şemasız iss kabul edilmeli: %v", err)
	}
	for name, fn := range map[string]func(jwt.MapClaims){
		"doğrulanmamış e-posta": func(c jwt.MapClaims) { c["email_verified"] = false },
		"yanlış aud":            func(c jwt.MapClaims) { c["aud"] = "web-client.apps.googleusercontent.com" },
		"yanlış iss":            func(c jwt.MapClaims) { c["iss"] = "https://evil.example" },
		"süresi dolmuş":         func(c jwt.MapClaims) { c["exp"] = testNow.Add(-time.Hour).Unix() },
	} {
		c := googleClaims()
		fn(c)
		if _, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", c)}, Meta{}); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: reddedilmeli, %v", name, err)
		}
	}
	// İstemci kimliği tanımlı değilse aud denetimi atlanmamalı.
	f.svc.Google.ClientIDs = nil
	if _, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", googleClaims())}, Meta{}); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("istemci kimliği yoksa her token reddedilmeli: %v", err)
	}
}

func TestRefreshRotationAndReuse(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("r")), RawNonce: "r"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.svc.Refresh(ctx, first.RefreshToken, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if second.RefreshToken == first.RefreshToken || second.User.ID != first.User.ID {
		t.Fatal("yeni yenileme token'ı verilmeli")
	}
	if _, err := f.svc.Authenticate(ctx, second.AccessToken); err != nil {
		t.Fatalf("yeni erişim token'ı geçerli olmalı: %v", err)
	}
	// Eski token tekrar: tüm aile iptal.
	if _, err := f.svc.Refresh(ctx, first.RefreshToken, Meta{}); !errors.Is(err, ErrRefreshReused) {
		t.Fatalf("tekrar kullanım yakalanmalı: %v", err)
	}
	if _, err := f.svc.Refresh(ctx, second.RefreshToken, Meta{}); !errors.Is(err, ErrInvalidRefresh) {
		t.Fatalf("aile iptal edilince yeni token da geçersiz olmalı: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, second.AccessToken); err == nil {
		t.Fatal("iptal edilen oturumun erişim token'ı reddedilmeli")
	}
	if _, err := f.svc.Refresh(ctx, "kısa", Meta{}); !errors.Is(err, ErrInvalidRefresh) {
		t.Fatalf("biçimsiz token: %v", err)
	}
}

func TestRefreshExpired(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	resp, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("e")), RawNonce: "e"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	f.svc.Now = func() time.Time { return testNow.Add(61 * 24 * time.Hour) }
	if _, err := f.svc.Refresh(ctx, resp.RefreshToken, Meta{}); !errors.Is(err, ErrInvalidRefresh) {
		t.Fatalf("süresi dolan token reddedilmeli: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, resp.AccessToken); err == nil {
		t.Fatal("süresi dolan erişim token'ı reddedilmeli")
	}
}

func TestLogout(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	resp, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("l")), RawNonce: "l"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Logout(ctx, resp.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Refresh(ctx, resp.RefreshToken, Meta{}); err == nil {
		t.Fatal("çıkıştan sonra yenileme olmamalı")
	}
	if _, err := f.svc.Authenticate(ctx, resp.AccessToken); err == nil {
		t.Fatal("çıkıştan sonra erişim token'ı reddedilmeli")
	}
	if err := f.svc.Logout(ctx, "bilinmeyen"); err != nil {
		t.Fatal("bilinmeyen token'la çıkış hata vermemeli")
	}
}

func TestDevToken(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if _, err := f.svc.Authenticate(ctx, "dev-token-0123456789"); err == nil {
		t.Fatal("dev token kapalıyken reddedilmeli")
	}
	f.svc.DevToken = "dev-token-0123456789"
	p1, err := f.svc.Authenticate(ctx, "dev-token-0123456789")
	if err != nil || p1.Provider != "dev" {
		t.Fatalf("dev token: %v", err)
	}
	p2, _ := f.svc.Authenticate(ctx, "dev-token-0123456789")
	if p1.UserID != p2.UserID {
		t.Fatal("dev token hep aynı kullanıcıya eşlenmeli")
	}
	if _, err := f.svc.Authenticate(ctx, "dev-token-012345678X"); err == nil {
		t.Fatal("yanlış dev token reddedilmeli")
	}
	// deleteMyAccount geliştirici kaydını silerse yeni kayıt açılır.
	if err := f.svc.Store.(*memstore.Store).DeleteUserData(ctx, p1.UserID); err != nil {
		t.Fatal(err)
	}
	p3, err := f.svc.Authenticate(ctx, "dev-token-0123456789")
	if err != nil || p3.UserID == p1.UserID {
		t.Fatalf("silinen geliştirici kaydı yeniden açılmalı: %v", err)
	}
	if _, err := f.svc.Store.GetUser(ctx, p3.UserID); err != nil {
		t.Fatalf("yeni kayıt okunabilmeli: %v", err)
	}
}

func TestHandlerStatuses(t *testing.T) {
	f := newFixture(t)
	h := &Handler{Service: f.svc}
	do := func(fn http.HandlerFunc, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		fn(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		return rec
	}
	if rec := do(h.Apple, `{"identityToken":"bogus","rawNonce":"x"}`); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "invalid_token") {
		t.Fatalf("apple bozuk token: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.Google, `{"idToken":"bogus"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("google bozuk token: %d", rec.Code)
	}
	if rec := do(h.Apple, `{bozuk json`); rec.Code != http.StatusBadRequest {
		t.Fatalf("bozuk json: %d", rec.Code)
	}
	if rec := do(h.Refresh, `{"refreshToken":"x"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bozuk yenileme: %d", rec.Code)
	}
	if rec := do(h.Logout, `{"refreshToken":"x"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("çıkış: %d", rec.Code)
	}
	good := f.apple.sign(t, "apple-1", appleClaims("h"))
	rec := do(h.Apple, `{"identityToken":"`+good+`","rawNonce":"h","authorizationCode":"c-123"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("geçerli giriş: %d %s", rec.Code, rec.Body)
	}
	var resp TokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.AccessToken == "" || resp.User.ID == "" {
		t.Fatalf("yanıt biçimi: %s", rec.Body)
	}
}
