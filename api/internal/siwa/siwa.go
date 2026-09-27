// Package siwa Sign in with Apple'ın sunucudan sunucuya işlemleridir: girişte
// uygulamanın gönderdiği authorizationCode Apple'da yenileme token'ına
// çevrilir, token şifreli saklanır ve hesap silinince Apple'da iptal edilir
// (App Store 5.1.1(v); docs/launch/app-review.md §2.5 P3).
//
// Apple uçları: POST {base}/auth/token (grant_type=authorization_code) ve
// POST {base}/auth/revoke (token_type_hint=refresh_token). İstemci sırrı,
// .p8 anahtarıyla (Sign in with Apple yetkili) imzalanan kısa ömürlü bir ES256
// JWT'dir: kid anahtar kimliği, iss ekip kimliği, sub istemci kimliği
// (com.yabidi.app), aud https://appleid.apple.com.
package siwa

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// DefaultBaseURL Apple'ın kimlik sunucusu.
	DefaultBaseURL = "https://appleid.apple.com"
	// audience istemci sırrının aud değeri (test sunucusunda da Apple'ınki).
	audience = "https://appleid.apple.com"
	// secretTTL istemci sırrının ömrü (Apple en çok 6 ay kabul eder; kısa tutulur).
	secretTTL = 5 * time.Minute
	// maxResponse Apple yanıtının okunan en çok boyu.
	maxResponse = 64 << 10
)

// Config Apple istemcisinin ayarları.
type Config struct {
	// ClientID uygulamanın bundle kimliği (com.yabidi.app).
	ClientID string
	// TeamID Apple Developer ekip kimliği.
	TeamID string
	// KeyID .p8 anahtarının kimliği.
	KeyID string
	// Key .p8 anahtarı (EC P-256).
	Key *ecdsa.PrivateKey
	// BaseURL boşsa DefaultBaseURL; testler sahte sunucu verir.
	BaseURL string
	// HTTP boşsa 10 saniye zaman aşımlı istemci.
	HTTP *http.Client
	Now  func() time.Time
}

// Client Apple'ın token ve iptal uçlarını çağırır.
type Client struct{ cfg Config }

// NewClient ayarları denetler.
func NewClient(cfg Config) (*Client, error) {
	switch {
	case cfg.ClientID == "" || cfg.TeamID == "" || cfg.KeyID == "":
		return nil, errors.New("siwa: istemci, ekip ve anahtar kimliği gerekli")
	case cfg.Key == nil:
		return nil, errors.New("siwa: .p8 anahtarı gerekli")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{cfg: cfg}, nil
}

// APIError Apple'ın hata yanıtı (ör. 400 invalid_grant).
type APIError struct {
	Status int
	Code   string
}

func (e *APIError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("apple: HTTP %d", e.Status)
	}
	return fmt.Sprintf("apple: HTTP %d %s", e.Status, e.Code)
}

func (c *Client) now() time.Time {
	if c.cfg.Now != nil {
		return c.cfg.Now()
	}
	return time.Now()
}

// clientSecret istemci sırrı: ES256 JWT, kid başlıkta.
func (c *Client) clientSecret() (string, error) {
	now := c.now()
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.RegisteredClaims{
		Issuer:    c.cfg.TeamID,
		Subject:   c.cfg.ClientID,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(secretTTL)),
	})
	tok.Header["kid"] = c.cfg.KeyID
	return tok.SignedString(c.cfg.Key)
}

// post formu gönderir; 200 dışında *APIError döner. out nil değilse gövde çözülür.
func (c *Client) post(ctx context.Context, path string, form url.Values, out any) error {
	secret, err := c.clientSecret()
	if err != nil {
		return fmt.Errorf("siwa: istemci sırrı: %w", err)
	}
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("siwa: %s: %w", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return fmt.Errorf("siwa: %s yanıtı: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		return &APIError{Status: resp.StatusCode, Code: clip(e.Error, 64)}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("siwa: %s yanıtı çözülemedi: %w", path, err)
	}
	return nil
}

// ExchangeCode uygulamanın authorizationCode'unu (5 dakika geçerli, tek
// kullanımlık) yenileme token'ına çevirir.
func (c *Client) ExchangeCode(ctx context.Context, code string) (string, error) {
	var out struct {
		RefreshToken string `json:"refresh_token"`
	}
	form := url.Values{"code": {code}, "grant_type": {"authorization_code"}}
	if err := c.post(ctx, "/auth/token", form, &out); err != nil {
		return "", err
	}
	if out.RefreshToken == "" {
		return "", errors.New("siwa: yanıtta refresh_token yok")
	}
	return out.RefreshToken, nil
}

// Revoke yenileme token'ını Apple'da iptal eder. Apple geçersiz ya da zaten
// iptal edilmiş token için de 200 döner (RFC 7009).
func (c *Client) Revoke(ctx context.Context, refreshToken string) error {
	form := url.Values{"token": {refreshToken}, "token_type_hint": {"refresh_token"}}
	return c.post(ctx, "/auth/revoke", form, nil)
}

// LoadKey .p8 dosyasını (PKCS#8, EC P-256) okur.
func LoadKey(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("siwa: anahtar okunamadı: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("siwa: anahtar PEM biçiminde değil")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("siwa: anahtar PKCS#8 değil")
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, errors.New("siwa: anahtar EC P-256 değil")
	}
	return ec, nil
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
