package photo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Google profil resmi. ID token'ın picture iddiası yalnızca Google'ın resim
// sunucularındaki (…googleusercontent.com) https adresiyse kabul edilir;
// sunucu resmi girişte bir kez indirir ve kendi veritabanına yazar.

// ErrBadURL adres Google'ın resim sunucusunda değil (ya da https değil).
var ErrBadURL = errors.New("photo: Google resim adresi değil")

// FetchTimeout Google'dan indirmenin en çok süresi.
const FetchTimeout = 5 * time.Second

const googleHostSuffix = ".googleusercontent.com"

// GooglePictureURL picture iddiası güvenilir bir Google resim adresiyse
// adresi ve true döndürür: https, googleusercontent.com alt alanı, kullanıcı
// bilgisi yok, port yok ya da 443, en çok 2048 karakter.
func GooglePictureURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2048 {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if !strings.HasSuffix(host, googleHostSuffix) || (u.Port() != "" && u.Port() != "443") {
		return "", false
	}
	return u.String(), true
}

// googleSizeRE Google resim adresinin boyut eki: "s96-c", "s96".
var googleSizeRE = regexp.MustCompile(`^s[0-9]{1,4}(-c)?$`)

// sizedURL adresin boyut ekini (…=s96-c) Size piksel kareye çevirir; ek
// yoksa adres olduğu gibi kalır (kırpma ve küçültme Normalize'dadır).
func sizedURL(raw string) string {
	i := strings.LastIndexByte(raw, '=')
	if i < 0 || strings.ContainsAny(raw[i:], "/?&#") || !googleSizeRE.MatchString(raw[i+1:]) {
		return raw
	}
	return fmt.Sprintf("%s=s%d-c", raw[:i], Size)
}

// Fetcher Google'daki profil resmini indirir: yalnızca GooglePictureURL'nin
// kabul ettiği adresler (yönlendirmeler de), en çok FetchTimeout ve MaxBytes;
// yanıt resim olmalıdır. Biçim denetimi ve yeniden kodlama Normalize'dadır.
type Fetcher struct {
	// Transport boşsa http.DefaultTransport (testler yerel yanıt verir).
	Transport http.RoundTripper
	// Timeout boşsa FetchTimeout.
	Timeout time.Duration
}

// Fetch resmi indirir.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) ([]byte, error) {
	u, ok := GooglePictureURL(rawURL)
	if !ok {
		return nil, ErrBadURL
	}
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = FetchTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sizedURL(u), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "image/jpeg,image/png;q=0.9")
	req.Header.Set("User-Agent", "yabidi-api")
	client := &http.Client{Transport: f.Transport, CheckRedirect: checkRedirect}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("photo: indirme: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("photo: indirme: HTTP %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(strings.ToLower(ct), "image/") {
		return nil, ErrUnsupported
	}
	if resp.ContentLength > MaxBytes {
		return nil, ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("photo: indirme: %w", err)
	}
	if len(data) > MaxBytes {
		return nil, ErrTooLarge
	}
	return data, nil
}

// checkRedirect yönlendirmeyi yalnızca Google'ın resim sunucularına, en çok üç kez izler.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return errors.New("photo: çok fazla yönlendirme")
	}
	if _, ok := GooglePictureURL(req.URL.String()); !ok {
		return ErrBadURL
	}
	return nil
}
