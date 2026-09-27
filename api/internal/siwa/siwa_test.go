package siwa

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

const (
	testClientID = "com.yabidi.app"
	testTeamID   = "TEAM000001"
	testKeyID    = "KEY0000001"
)

// fakeApple Apple'ın /auth/token ve /auth/revoke uçlarının sahtesidir; her
// istekte istemci sırrını (ES256 JWT) Apple gibi denetler.
type fakeApple struct {
	t   *testing.T
	pub *ecdsa.PublicKey
	srv *httptest.Server
	// now sırrın süresini denetleyen saat (testin saati; gerçek tarihe bağlı kalmaz).
	now func() time.Time

	mu         sync.Mutex
	codes      map[string]string // authorizationCode → refresh token
	revoked    []string
	failRevoke int // sonraki kaç iptal 503 dönsün
	secrets    int
}

func newFakeApple(t *testing.T, pub *ecdsa.PublicKey) *fakeApple {
	t.Helper()
	f := &fakeApple{t: t, pub: pub, codes: map[string]string{}, now: time.Now}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeApple) fail(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

// checkSecret istemci sırrını Apple'ın beklediği gibi doğrular.
func (f *fakeApple) checkSecret(r *http.Request) bool {
	claims := &jwt.RegisteredClaims{}
	tok, err := jwt.ParseWithClaims(r.PostForm.Get("client_secret"), claims, func(tok *jwt.Token) (any, error) {
		if tok.Header["kid"] != testKeyID {
			return nil, errors.New("kid")
		}
		return f.pub, nil
	}, jwt.WithValidMethods([]string{"ES256"}), jwt.WithIssuer(testTeamID), jwt.WithSubject(testClientID),
		jwt.WithAudience("https://appleid.apple.com"), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithTimeFunc(f.now))
	return err == nil && tok.Valid && r.PostForm.Get("client_id") == testClientID
}

func (f *fakeApple) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.ParseForm() != nil {
		f.fail(w, http.StatusBadRequest, "invalid_request")
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.checkSecret(r) {
		f.fail(w, http.StatusBadRequest, "invalid_client")
		return
	}
	f.secrets++
	switch r.URL.Path {
	case "/auth/token":
		rt, ok := f.codes[r.PostForm.Get("code")]
		if r.PostForm.Get("grant_type") != "authorization_code" || !ok {
			f.fail(w, http.StatusBadRequest, "invalid_grant")
			return
		}
		delete(f.codes, r.PostForm.Get("code")) // tek kullanımlık
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 3600,
			"refresh_token": rt, "id_token": "it"})
	case "/auth/revoke":
		if r.PostForm.Get("token_type_hint") != "refresh_token" || r.PostForm.Get("token") == "" {
			f.fail(w, http.StatusBadRequest, "invalid_request")
			return
		}
		if f.failRevoke > 0 {
			f.failRevoke--
			f.fail(w, http.StatusServiceUnavailable, "server_error")
			return
		}
		f.revoked = append(f.revoked, r.PostForm.Get("token"))
	default:
		f.fail(w, http.StatusNotFound, "not_found")
	}
}

func (f *fakeApple) revokedTokens() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.revoked...)
}

type harness struct {
	svc   *Service
	apple *fakeApple
	st    *memstore.Store
	now   time.Time
	logs  *bytes.Buffer
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{apple: newFakeApple(t, &key.PublicKey), st: memstore.New(), logs: &bytes.Buffer{},
		now: time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return h.now }
	h.apple.now = clock
	client, err := NewClient(Config{ClientID: testClientID, TeamID: testTeamID, KeyID: testKeyID, Key: key,
		BaseURL: h.apple.srv.URL + "/", Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	sealer, err := NewSealer(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	h.svc = &Service{Client: client, Sealer: sealer, Store: h.st, Now: clock,
		Logger: slog.New(slog.NewJSONHandler(h.logs, nil))}
	return h
}

func TestExchangeCode(t *testing.T) {
	h := newHarness(t)
	h.apple.codes["code-1"] = "refresh-token-1"
	rt, err := h.svc.Client.ExchangeCode(context.Background(), "code-1")
	if err != nil || rt != "refresh-token-1" {
		t.Fatalf("token: %q %v", rt, err)
	}
	// Kod tek kullanımlık; bilinmeyen kod Apple'ın hatasıyla döner.
	_, err = h.svc.Client.ExchangeCode(context.Background(), "code-1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest || apiErr.Code != "invalid_grant" {
		t.Fatalf("ikinci kullanım: %v", err)
	}
	// Başka anahtarla imzalanan sır reddedilir (Apple invalid_client döner).
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	bad, _ := NewClient(Config{ClientID: testClientID, TeamID: testTeamID, KeyID: testKeyID, Key: other, BaseURL: h.apple.srv.URL,
		Now: func() time.Time { return h.now }})
	if err := bad.Revoke(context.Background(), "x"); !errors.As(err, &apiErr) || apiErr.Code != "invalid_client" {
		t.Fatalf("yanlış anahtar: %v", err)
	}
}

func TestSealer(t *testing.T) {
	s, _ := NewSealer(bytes.Repeat([]byte{1}, 32))
	u1, u2 := store.NewID(), store.NewID()
	sealed, err := s.Seal(u1, "refresh-token-xyz")
	if err != nil || !strings.HasPrefix(sealed, "v1.") || strings.Contains(sealed, "refresh-token-xyz") {
		t.Fatalf("şifreli: %q %v", sealed, err)
	}
	if again, _ := s.Seal(u1, "refresh-token-xyz"); again == sealed {
		t.Fatal("her şifreleme yeni nonce kullanmalı")
	}
	if got, err := s.Open(u1, sealed); err != nil || got != "refresh-token-xyz" {
		t.Fatalf("açma: %q %v", got, err)
	}
	other, _ := NewSealer(bytes.Repeat([]byte{2}, 32))
	tampered := sealed[:len(sealed)-2] + "AA"
	for name, open := range map[string]func() (string, error){
		"başka kullanıcı": func() (string, error) { return s.Open(u2, sealed) },
		"başka anahtar":   func() (string, error) { return other.Open(u1, sealed) },
		"bozulmuş":        func() (string, error) { return s.Open(u1, tampered) },
		"önek yok":        func() (string, error) { return s.Open(u1, strings.TrimPrefix(sealed, "v1.")) },
		"kısa":            func() (string, error) { return s.Open(u1, "v1.AAAA") },
	} {
		if _, err := open(); !errors.Is(err, ErrOpen) {
			t.Errorf("%s: ErrOpen bekleniyordu: %v", name, err)
		}
	}
	if _, err := NewSealer([]byte("kısa")); err == nil {
		t.Fatal("32 bayttan kısa anahtar reddedilmeli")
	}
}

// Girişte token saklanır; hesap silinince iptal edilir. Apple'a ulaşılamazsa
// silme beklemez, iptal artan aralıklarla yeniden denenir.
func TestRevokeOnDeletionWithRetry(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	u, _ := h.st.UpsertUser(ctx, store.ProviderApple, "001234.apple", store.Profile{}, h.now)
	h.apple.codes["auth-code"] = "refresh-secret-1"
	if err := h.svc.SaveFromCode(ctx, u.ID, "auth-code"); err != nil {
		t.Fatal(err)
	}
	stored, err := h.st.AppleToken(ctx, u.ID)
	if err != nil || strings.Contains(stored.Sealed, "refresh-secret-1") {
		t.Fatalf("token yalnızca şifreli saklanmalı: %+v %v", stored, err)
	}

	h.apple.failRevoke = 2
	if err := h.st.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := h.svc.ProcessDue(ctx); err != nil || n != 0 {
		t.Fatalf("ilk deneme başarısız olmalı: %d %v", n, err)
	}
	job, _ := h.st.DueAppleRevocations(ctx, h.now.Add(time.Hour), 10)
	if len(job) != 1 || job[0].Attempts != 1 || !job[0].NextAt.Equal(h.now.Add(time.Minute)) || !strings.Contains(job[0].LastError, "503") {
		t.Fatalf("yeniden deneme zamanlanmalı: %+v", job)
	}
	h.now = h.now.Add(30 * time.Second)
	if n, _ := h.svc.ProcessDue(ctx); n != 0 || h.apple.failRevoke != 1 {
		t.Fatalf("zamanı gelmeden denenmemeli: %d %d", n, h.apple.failRevoke)
	}
	h.now = h.now.Add(30 * time.Second)
	if n, _ := h.svc.ProcessDue(ctx); n != 0 {
		t.Fatalf("ikinci deneme de başarısız: %d", n)
	}
	h.now = h.now.Add(RetryAfter(2))
	if n, err := h.svc.ProcessDue(ctx); err != nil || n != 1 {
		t.Fatalf("üçüncü deneme iptal etmeli: %d %v", n, err)
	}
	if got := h.apple.revokedTokens(); len(got) != 1 || got[0] != "refresh-secret-1" {
		t.Fatalf("Apple'a giden token: %v", got)
	}
	if left, _ := h.st.DueAppleRevocations(ctx, h.now.Add(48*time.Hour), 10); len(left) != 0 {
		t.Fatalf("kuyruk boşalmalı: %+v", left)
	}
	logs := h.logs.String()
	if !strings.Contains(logs, "yeniden denenecek") || !strings.Contains(logs, "apple token iptal edildi") ||
		strings.Contains(logs, "refresh-secret-1") {
		t.Fatalf("günlük: %s", logs)
	}
}

func TestRevokeGivesUpAfterMaxAttempts(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	u, _ := h.st.UpsertUser(ctx, store.ProviderApple, "001234.gives-up", store.Profile{}, h.now)
	h.apple.codes["c"] = "refresh-secret-2"
	if err := h.svc.SaveFromCode(ctx, u.ID, "c"); err != nil {
		t.Fatal(err)
	}
	if err := h.st.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	h.apple.failRevoke = 1000
	for i := 1; i <= MaxAttempts; i++ {
		if _, err := h.svc.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
		h.now = h.now.Add(RetryAfter(i))
	}
	if left, _ := h.st.DueAppleRevocations(ctx, h.now.Add(48*time.Hour), 10); len(left) != 0 {
		t.Fatalf("deneme hakkı bitince iş silinmeli: %+v", left)
	}
	if logs := h.logs.String(); !strings.Contains(logs, "vazgeçildi") || !strings.Contains(logs, `"alert":true`) {
		t.Fatalf("vazgeçiş uyarısı: %s", logs)
	}
}

// Anahtar değişirse token açılamaz; yeniden denemek işe yaramaz, uyarı yazılır.
func TestRevokeUndecryptable(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	u, _ := h.st.UpsertUser(ctx, store.ProviderApple, "001234.key-rotated", store.Profile{}, h.now)
	if err := h.st.PutAppleToken(ctx, store.AppleToken{UserID: u.ID, Sealed: "v1.bozuk", UpdatedAt: h.now}); err != nil {
		t.Fatal(err)
	}
	if err := h.st.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if left, _ := h.st.DueAppleRevocations(ctx, h.now.Add(time.Hour), 10); len(left) != 0 || len(h.apple.revokedTokens()) != 0 {
		t.Fatalf("açılamayan iş silinmeli: %+v", left)
	}
	if !strings.Contains(h.logs.String(), "açılamadı") {
		t.Fatalf("uyarı: %s", h.logs.String())
	}
}

func TestStartProcessesOnKick(t *testing.T) {
	h := newHarness(t)
	// Arka plan döngüsü gerçek saatle çalışır; istemci sırrı ve sahte Apple da.
	h.svc.Now, h.svc.Client.cfg.Now, h.apple.now = time.Now, time.Now, time.Now
	h.svc.Interval = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h.svc.Start(ctx)
	u, _ := h.st.UpsertUser(ctx, store.ProviderApple, "001234.kick", store.Profile{}, time.Now())
	h.apple.codes["k"] = "refresh-secret-3"
	if err := h.svc.SaveFromCode(ctx, u.ID, "k"); err != nil {
		t.Fatal(err)
	}
	if err := h.st.DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	h.svc.Kick()
	deadline := time.Now().Add(5 * time.Second)
	for len(h.apple.revokedTokens()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := h.apple.revokedTokens(); len(got) != 1 || got[0] != "refresh-secret-3" {
		t.Fatalf("Kick kuyruğu işletmeli: %v", got)
	}
}

func TestLoadKey(t *testing.T) {
	dir := t.TempDir()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	good := filepath.Join(dir, "AuthKey_TEST.p8")
	if err := os.WriteFile(good, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if k, err := LoadKey(good); err != nil || !k.Equal(key) {
		t.Fatalf("anahtar: %v", err)
	}
	rsaKey, _ := rsa.GenerateKey(rand.Reader, 1024)
	rsaDER, _ := x509.MarshalPKCS8PrivateKey(rsaKey)
	bad := map[string][]byte{
		"pem değil": []byte("anahtar"),
		"rsa":       pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rsaDER}),
	}
	for name, raw := range bad {
		p := filepath.Join(dir, name+".p8")
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadKey(p); err == nil {
			t.Errorf("%s reddedilmeli", name)
		}
	}
	if _, err := LoadKey(filepath.Join(dir, "yok.p8")); err == nil {
		t.Fatal("olmayan dosya hata vermeli")
	}
}
