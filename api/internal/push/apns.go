package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tursucu/yabidi/api/internal/store"
)

// APNs sunucuları; cihazın environment alanına göre seçilir.
const (
	APNsProduction = "https://api.push.apple.com"
	APNsSandbox    = "https://api.sandbox.push.apple.com"
)

// providerTokenTTL sağlayıcı token'ının yeniden kullanım süresi. Apple token'ı
// 20 dakikadan sık yenilemeyi reddeder, 60 dakikadan eskisini kabul etmez.
const providerTokenTTL = 50 * time.Minute

// APNsConfig token tabanlı APNs ayarlarıdır (APNS_KEY_ID, APNS_TEAM_ID, APNS_KEY_FILE, APNS_TOPIC).
type APNsConfig struct {
	KeyID  string
	TeamID string
	Topic  string            // uygulamanın bundle id'si: com.yabidi.app
	Key    *ecdsa.PrivateKey // .p8 anahtarı (P-256)
	// ProductionURL ve SandboxURL boşsa Apple adresleri kullanılır (testler yerel sunucu verir).
	ProductionURL string
	SandboxURL    string
	Client        *http.Client // boşsa HTTP/2 istemcisi
	Now           func() time.Time
}

// APNs bildirimi Apple Push Notification service'e HTTP/2 ile gönderir.
// Sağlayıcı token'ı (ES256 JWT) yaklaşık 50 dakika önbellekte tutulur.
type APNs struct {
	cfg      APNsConfig
	mu       sync.Mutex
	token    string
	issuedAt time.Time
}

// NewAPNs göndericiyi kurar.
func NewAPNs(cfg APNsConfig) (*APNs, error) {
	if cfg.KeyID == "" || cfg.TeamID == "" || cfg.Topic == "" || cfg.Key == nil {
		return nil, errors.New("apns: KeyID, TeamID, Topic ve anahtar gerekli")
	}
	if cfg.Key.Curve != elliptic.P256() {
		return nil, errors.New("apns: anahtar P-256 olmalı")
	}
	if cfg.ProductionURL == "" {
		cfg.ProductionURL = APNsProduction
	}
	if cfg.SandboxURL == "" {
		cfg.SandboxURL = APNsSandbox
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				ForceAttemptHTTP2:   true, // APNs yalnızca HTTP/2 konuşur
				TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
				TLSHandshakeTimeout: 10 * time.Second,
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     5 * time.Minute,
			},
		}
	}
	return &APNs{cfg: cfg}, nil
}

// LoadKey .p8 dosyasını (PEM, PKCS#8 EC anahtarı) okur. İçerik günlüğe ve hataya yazılmaz.
func LoadKey(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("apns anahtarı okunamadı: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("apns anahtarı PEM biçiminde değil")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("apns anahtarı PKCS#8 değil")
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("apns anahtarı EC anahtarı değil")
	}
	return ec, nil
}

func (a *APNs) now() time.Time {
	if a.cfg.Now != nil {
		return a.cfg.Now()
	}
	return time.Now()
}

// providerToken önbellekteki JWT'yi ya da yenisini döndürür: başlıkta kid, iddialarda iss (Team ID) ve iat.
func (a *APNs) providerToken() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if a.token != "" && now.Sub(a.issuedAt) < providerTokenTTL {
		return a.token, nil
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{"iss": a.cfg.TeamID, "iat": now.Unix()})
	tok.Header["kid"] = a.cfg.KeyID
	s, err := tok.SignedString(a.cfg.Key)
	if err != nil {
		return "", fmt.Errorf("apns token'ı: %w", err)
	}
	a.token, a.issuedAt = s, now
	return s, nil
}

// dropToken Apple süresi dolmuş dediği token'ı bırakır (başka istek yenilediyse dokunmaz).
func (a *APNs) dropToken(old string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token == old {
		a.token = ""
	}
}

// Send bildirimi gönderir. Token geçersizse (410, BadDeviceToken, Unregistered)
// ErrDeviceGone döner; çağıran cihaz kaydını siler. Android cihazda ErrUnsupported.
func (a *APNs) Send(ctx context.Context, d store.Device, m Message) error {
	if d.Platform != store.PlatformIOS {
		return ErrUnsupported
	}
	base := a.cfg.ProductionURL
	if d.Environment == store.PushSandbox {
		base = a.cfg.SandboxURL
	}
	endpoint := strings.TrimRight(base, "/") + "/3/device/" + url.PathEscape(d.Token)
	body := Payload(m)
	for attempt := 0; ; attempt++ {
		tok, err := a.providerToken()
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("authorization", "bearer "+tok)
		req.Header.Set("apns-topic", a.cfg.Topic)
		req.Header.Set("apns-push-type", "alert")
		req.Header.Set("apns-priority", "10")
		// Cihaz kapalıysa APNs bir gün boyunca saklar; sonrası hatırlatma için anlamsızdır.
		req.Header.Set("apns-expiration", strconv.FormatInt(a.now().Add(24*time.Hour).Unix(), 10))
		req.Header.Set("content-type", "application/json")
		resp, err := a.cfg.Client.Do(req)
		if err != nil {
			return fmt.Errorf("apns: %w", err)
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return nil
		}
		var e struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(raw, &e)
		switch {
		case resp.StatusCode == http.StatusGone || e.Reason == "BadDeviceToken" || e.Reason == "Unregistered":
			return fmt.Errorf("%w: %d %s", ErrDeviceGone, resp.StatusCode, e.Reason)
		case resp.StatusCode == http.StatusForbidden && e.Reason == "ExpiredProviderToken" && attempt == 0:
			a.dropToken(tok)
		default:
			return fmt.Errorf("apns: %d %s", resp.StatusCode, e.Reason)
		}
	}
}
