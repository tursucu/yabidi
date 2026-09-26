package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"
)

// ErrUnknownKey JWKS'te bu kid yok.
var ErrUnknownKey = errors.New("auth: bilinmeyen anahtar kimliği")

// JWKS uzak bir JWK kümesini önbellekler. Bilinmeyen kid gelince yeniden
// çeker; saldırganın rastgele kid ile sürekli çekim yaptırmaması için
// çekimler en az MinRefresh aralıkla yapılır.
type JWKS struct {
	URL        string
	HTTPClient *http.Client
	TTL        time.Duration
	MinRefresh time.Duration
	Now        func() time.Time

	mu          sync.Mutex
	keys        map[string]*rsa.PublicKey
	fetchedAt   time.Time
	lastAttempt time.Time
}

// NewJWKS varsayılan ayarlarla önbellek kurar.
func NewJWKS(url string) *JWKS {
	return &JWKS{
		URL:        url,
		HTTPClient: &http.Client{Timeout: 5 * time.Second},
		TTL:        6 * time.Hour,
		MinRefresh: 30 * time.Second,
		Now:        time.Now,
	}
}

// Key kid'e karşılık gelen RSA açık anahtarını döndürür.
func (j *JWKS) Key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	now := j.Now()
	key, known := j.keys[kid]
	fresh := !j.fetchedAt.IsZero() && now.Sub(j.fetchedAt) < j.TTL
	if known && fresh {
		return key, nil
	}
	if j.lastAttempt.IsZero() || now.Sub(j.lastAttempt) >= j.MinRefresh {
		j.lastAttempt = now
		if err := j.fetch(ctx); err != nil {
			if known {
				// Çekim başarısızsa eski anahtarla devam et.
				return key, nil
			}
			return nil, err
		}
		j.fetchedAt = now
	}
	if key, ok := j.keys[kid]; ok {
		return key, nil
	}
	return nil, ErrUnknownKey
}

type jwkSet struct {
	Keys []struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		Use string `json:"use"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

func (j *JWKS) fetch(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.URL, nil)
	if err != nil {
		return err
	}
	resp, err := j.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("jwks çekimi: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks çekimi: durum %d", resp.StatusCode)
	}
	var set jwkSet
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&set); err != nil {
		return fmt.Errorf("jwks çözümü: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Kid == "" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		pub, err := rsaKey(k.N, k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return errors.New("jwks: kullanılabilir anahtar yok")
	}
	j.keys = keys
	return nil
}

func rsaKey(n64, e64 string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(n64)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(e64)
	if err != nil {
		return nil, err
	}
	if len(eb) == 0 || len(eb) > 4 || len(nb) < 256 {
		return nil, errors.New("jwks: geçersiz anahtar")
	}
	e := 0
	for _, b := range eb {
		e = e<<8 | int(b)
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}, nil
}
