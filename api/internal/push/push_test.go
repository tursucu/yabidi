package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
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
)

// apnsServer HTTP/2 üzerinden APNs'i taklit eder ve gelen istekleri tutar.
type apnsServer struct {
	srv   *httptest.Server
	mu    sync.Mutex
	reqs  []recorded
	reply func(n int) (int, string) // n. istek (0'dan) → durum, reason
}

type recorded struct {
	path, auth, topic, pushType, priority, expiration string
	proto                                             int
	body                                              []byte
}

func newAPNsServer(t *testing.T) *apnsServer {
	t.Helper()
	s := &apnsServer{reply: func(int) (int, string) { return http.StatusOK, "" }}
	s.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		n := len(s.reqs)
		s.reqs = append(s.reqs, recorded{
			path: r.URL.Path, auth: r.Header.Get("authorization"), topic: r.Header.Get("apns-topic"),
			pushType: r.Header.Get("apns-push-type"), priority: r.Header.Get("apns-priority"),
			expiration: r.Header.Get("apns-expiration"), proto: r.ProtoMajor, body: body,
		})
		reply := s.reply
		s.mu.Unlock()
		status, reason := reply(n)
		w.Header().Set("apns-id", "test")
		w.WriteHeader(status)
		if reason != "" {
			_, _ = w.Write([]byte(`{"reason":"` + reason + `"}`))
		}
	}))
	s.srv.EnableHTTP2 = true
	s.srv.StartTLS()
	t.Cleanup(s.srv.Close)
	return s
}

func (s *apnsServer) setReply(f func(n int) (int, string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reply = f
}

func (s *apnsServer) requests() []recorded {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]recorded{}, s.reqs...)
}

// writeKey .p8 biçiminde (PKCS#8 PEM) test anahtarı yazar.
func writeKey(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "AuthKey_TEST.p8")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, k
}

var t0 = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

func newTestAPNs(t *testing.T, prod, sandbox *apnsServer, now *time.Time) (*APNs, *ecdsa.PrivateKey) {
	t.Helper()
	path, _ := writeKey(t)
	key, err := LoadKey(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAPNs(APNsConfig{
		KeyID: "ABC123DEFG", TeamID: "TEAM123456", Topic: "com.yabidi.app", Key: key,
		ProductionURL: prod.srv.URL, SandboxURL: sandbox.srv.URL, Client: prod.srv.Client(),
		Now: func() time.Time { return *now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return a, key
}

func iosDevice(env string) store.Device {
	return store.Device{UserID: store.NewID(), Token: strings.Repeat("ab", 32), Platform: store.PlatformIOS, Environment: env, Locale: "tr-TR"}
}

func TestAPNsSend(t *testing.T) {
	prod, sandbox := newAPNsServer(t), newAPNsServer(t)
	now := t0
	a, key := newTestAPNs(t, prod, sandbox, &now)
	msg := Message{Title: "Garanti Bonus son ödeme 3 gün sonra", Body: "Asgari 1.748,46 ₺", Link: "yabidi://debt/0A000000-0000-0000-0000-000000000005"}
	// Test sunucusunun sertifikası iki sunucuda da farklı; sandbox için kendi istemcisi.
	a.cfg.Client.Transport.(*http.Transport).TLSClientConfig.RootCAs.AddCert(sandbox.srv.Certificate())
	if err := a.Send(context.Background(), iosDevice(store.PushProduction), msg); err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), iosDevice(store.PushSandbox), msg); err != nil {
		t.Fatal(err)
	}
	pr, sr := prod.requests(), sandbox.requests()
	if len(pr) != 1 || len(sr) != 1 {
		t.Fatalf("ortama göre sunucu seçilmeli: prod %d, sandbox %d", len(pr), len(sr))
	}
	r := pr[0]
	if r.proto != 2 {
		t.Fatalf("HTTP/2 bekleniyordu: %d", r.proto)
	}
	if r.path != "/3/device/"+strings.Repeat("ab", 32) || r.topic != "com.yabidi.app" || r.pushType != "alert" || r.priority != "10" {
		t.Fatalf("istek: %+v", r)
	}
	if r.expiration != "1790510400" { // t0 + 24 saat
		t.Fatalf("apns-expiration: %s", r.expiration)
	}
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatal(err)
	}
	want := `{"aps":{"alert":{"body":"Asgari 1.748,46 ₺","title":"Garanti Bonus son ödeme 3 gün sonra"},"sound":"default"},"link":"yabidi://debt/0A000000-0000-0000-0000-000000000005"}`
	if got, _ := json.Marshal(body); string(got) != want {
		t.Fatalf("gövde:\n%s\n%s", got, want)
	}
	// Sağlayıcı token'ı: ES256, kid başlıkta, iss Team ID, iat şimdi.
	if !strings.HasPrefix(r.auth, "bearer ") {
		t.Fatalf("authorization: %q", r.auth)
	}
	tok, err := jwt.Parse(strings.TrimPrefix(r.auth, "bearer "), func(tok *jwt.Token) (any, error) { return &key.PublicKey, nil },
		jwt.WithValidMethods([]string{"ES256"}), jwt.WithIssuer("TEAM123456"), jwt.WithIssuedAt(),
		jwt.WithTimeFunc(func() time.Time { return t0 }))
	if err != nil {
		t.Fatalf("JWT doğrulanamadı: %v", err)
	}
	if tok.Header["kid"] != "ABC123DEFG" {
		t.Fatalf("kid: %v", tok.Header)
	}
	if iat, _ := tok.Claims.GetIssuedAt(); iat == nil || !iat.Equal(t0) {
		t.Fatalf("iat: %v", iat)
	}
	// Token ~50 dakika önbellekte; sonra yenilenir.
	now = t0.Add(49 * time.Minute)
	_ = a.Send(context.Background(), iosDevice(store.PushProduction), msg)
	now = t0.Add(51 * time.Minute)
	_ = a.Send(context.Background(), iosDevice(store.PushProduction), msg)
	pr = prod.requests()
	if pr[1].auth != pr[0].auth || pr[2].auth == pr[0].auth {
		t.Fatal("token önbellekten gelmeli, 50 dakikadan sonra yenilenmeli")
	}
}

func TestAPNsErrors(t *testing.T) {
	prod, sandbox := newAPNsServer(t), newAPNsServer(t)
	now := t0
	a, _ := newTestAPNs(t, prod, sandbox, &now)
	d := iosDevice(store.PushProduction)
	ctx := context.Background()
	cases := []struct {
		status int
		reason string
		gone   bool
	}{
		{http.StatusGone, "Unregistered", true},
		{http.StatusGone, "", true},
		{http.StatusBadRequest, "BadDeviceToken", true},
		{http.StatusBadRequest, "DeviceTokenNotForTopic", false},
		{http.StatusTooManyRequests, "TooManyRequests", false},
		{http.StatusInternalServerError, "InternalServerError", false},
	}
	for _, c := range cases {
		prod.setReply(func(int) (int, string) { return c.status, c.reason })
		err := a.Send(ctx, d, Message{Title: "t", Body: "b"})
		if err == nil || errors.Is(err, ErrDeviceGone) != c.gone {
			t.Errorf("%d %s: %v", c.status, c.reason, err)
		}
	}
	// Süresi dolmuş sağlayıcı token'ı: yenilenir ve bir kez yeniden denenir.
	before := len(prod.requests())
	prod.setReply(func(n int) (int, string) {
		if n == before {
			return http.StatusForbidden, "ExpiredProviderToken"
		}
		return http.StatusOK, ""
	})
	now = now.Add(21 * time.Minute)
	if err := a.Send(ctx, d, Message{Title: "t", Body: "b"}); err != nil {
		t.Fatalf("yenilenen token'la yeniden denenmeli: %v", err)
	}
	reqs := prod.requests()
	if len(reqs) != before+2 || reqs[before].auth == reqs[before+1].auth {
		t.Fatalf("iki istek ve farklı token bekleniyordu: %d", len(reqs)-before)
	}
	android := d
	android.Platform = store.PlatformAndroid
	if err := a.Send(ctx, android, Message{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("android: %v", err)
	}
}

func TestLoadKeyAndConfig(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.p8")
	_ = os.WriteFile(bad, []byte("değil"), 0o600)
	if _, err := LoadKey(bad); err == nil {
		t.Fatal("PEM olmayan dosya reddedilmeli")
	}
	if _, err := LoadKey(filepath.Join(dir, "yok.p8")); err == nil {
		t.Fatal("olmayan dosya")
	}
	path, _ := writeKey(t)
	key, err := LoadKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewAPNs(APNsConfig{KeyID: "K", TeamID: "T", Key: key}); err == nil {
		t.Fatal("topic gerekli")
	}
	a, err := NewAPNs(APNsConfig{KeyID: "K", TeamID: "T", Topic: "com.yabidi.app", Key: key})
	if err != nil || a.cfg.ProductionURL != APNsProduction || a.cfg.SandboxURL != APNsSandbox {
		t.Fatalf("varsayılanlar: %v %+v", err, a.cfg)
	}
	if tr := a.cfg.Client.Transport.(*http.Transport); !tr.ForceAttemptHTTP2 {
		t.Fatal("HTTP/2 zorunlu")
	}
}

func TestLogSender(t *testing.T) {
	var buf bytes.Buffer
	l := LogSender{Logger: slog.New(slog.NewJSONHandler(&buf, nil))}
	d := iosDevice(store.PushSandbox)
	if err := l.Send(context.Background(), d, Message{Title: "Kira ödemesi yarın", Body: "12.500,00 ₺", Link: "yabidi://recurring"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "dev anlık bildirim") || !strings.Contains(out, "Kira ödemesi yarın") ||
		!strings.Contains(out, "yabidi://recurring") || strings.Contains(out, d.Token) {
		t.Fatalf("günlük: %s", out)
	}
	if err := (Disabled{}).Send(context.Background(), d, Message{}); err != nil {
		t.Fatal(err)
	}
}
