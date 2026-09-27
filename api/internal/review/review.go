// Package review App Review için inceleme hesaplarının izin listesidir
// (docs/launch/app-review.md §4): yalnızca listedeki adresler, kendi sabit
// 6 haneli kodlarıyla, e-posta gönderilmeden girer. Diğer her adres normal
// kodlu girişi izler.
//
// Kod düz saklanmaz. REVIEW_ACCOUNTS her adres için yalnızca
//
//	codeHMAC = hex(HMAC-SHA256(HKDF-SHA256(JWT_SECRET, info "yabidi/review/v1"), email + "\x00" + code))
//
// taşır; düz kod yalnızca App Store Connect'te ve kurucunun parola
// yöneticisindedir. JWT_SECRET değişirse değerler yeniden üretilir
// (go run ./cmd/review hmac). Paket yapraktır (yalnızca standart kitaplık):
// config ve auth ikisi de kullanır.
package review

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Sınırlar ve kurallar.
const (
	// Domain inceleme adreslerinin alan adı: yalnızca kendi takma adlarımız
	// (kod bir gün gönderilse bile bize gelir).
	Domain = "yabidi.com"
	// MaxAccounts listede en çok adres.
	MaxAccounts = 5
	// hkdfInfo HMAC anahtarının türetme etiketi; JWT imza anahtarı doğrudan kullanılmaz.
	hkdfInfo = "yabidi/review/v1"
)

var (
	localRE   = regexp.MustCompile(`^[a-z0-9]([a-z0-9._+-]{0,62}[a-z0-9])?$`)
	hmacRE    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	datasetRE = regexp.MustCompile(`^[a-z]{2,8}$`)
)

// Entry REVIEW_ACCOUNTS'taki tek adres.
type Entry struct {
	// Email küçük harfli tam adres (ör. review-us@yabidi.com).
	Email string `json:"email"`
	// CodeHMAC kodun özeti (64 küçük hex; Key ve CodeHMAC).
	CodeHMAC string `json:"codeHMAC"`
	// Dataset örnek veri setinin adı (ör. "us"; spec/mock-data.us.json).
	Dataset string `json:"dataset"`
}

// ParseAccounts REVIEW_ACCOUNTS JSON dizisini okur ve doğrular: bilinmeyen
// alan yok; adres @yabidi.com ile biter ve tekrarsızdır; en çok MaxAccounts
// adres; codeHMAC 64 hex; dataset 2–8 küçük harf. Adresler kırpılıp küçük
// harfe çevrilir. Kodun zayıf olup olmadığı anahtar gerektirdiği için
// WeakEntries ile ayrıca denetlenir.
func ParseAccounts(raw string) ([]Entry, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var entries []Entry
	if err := dec.Decode(&entries); err != nil {
		return nil, fmt.Errorf(`JSON dizisi olmalı ([{"email":"review-us@yabidi.com","codeHMAC":"<64 hex>","dataset":"us"}]): %v`, err)
	}
	if dec.More() {
		return nil, errors.New("tek bir JSON dizisi olmalı")
	}
	if len(entries) == 0 {
		return nil, errors.New("en az bir adres gerekli")
	}
	if len(entries) > MaxAccounts {
		return nil, fmt.Errorf("en çok %d adres olabilir (şu an %d)", MaxAccounts, len(entries))
	}
	seen := map[string]bool{}
	for i := range entries {
		e := &entries[i]
		e.Email = strings.ToLower(strings.TrimSpace(e.Email))
		e.CodeHMAC = strings.ToLower(strings.TrimSpace(e.CodeHMAC))
		e.Dataset = strings.ToLower(strings.TrimSpace(e.Dataset))
		local, domain, ok := strings.Cut(e.Email, "@")
		switch {
		case !ok || domain != Domain || !localRE.MatchString(local) || strings.Contains(local, ".."):
			return nil, fmt.Errorf("[%d].email @%s ile biten geçerli bir adres olmalı (%q)", i, Domain, e.Email)
		case seen[e.Email]:
			return nil, fmt.Errorf("[%d].email iki kez yazılmış (%q)", i, e.Email)
		case !hmacRE.MatchString(e.CodeHMAC):
			return nil, fmt.Errorf("[%d].codeHMAC 64 hex karakter olmalı (go run ./cmd/review hmac)", i)
		case !datasetRE.MatchString(e.Dataset):
			return nil, fmt.Errorf("[%d].dataset 2–8 küçük harf olmalı (ör. \"us\")", i)
		}
		seen[e.Email] = true
	}
	return entries, nil
}

// Key HMAC anahtarını sunucu sırrından türetir (HKDF-SHA256, tuz yok, info "yabidi/review/v1").
func Key(secret []byte) []byte {
	k, err := hkdf.Key(sha256.New, secret, nil, hkdfInfo, sha256.Size)
	if err != nil {
		// Yalnızca istenen uzunluk sınırı aşılırsa olur; 32 bayt hiçbir zaman aşmaz.
		panic("review: hkdf: " + err.Error())
	}
	return k
}

// CodeHMAC adres ve kodun özetidir (64 küçük hex).
func CodeHMAC(key []byte, email, code string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(email + "\x00" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// SixDigits tam 6 ASCII rakamsa true.
func SixDigits(code string) bool {
	if len(code) != 6 {
		return false
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}

// WeakCodes tahmin edilebilir kodlar: aynı rakamın tekrarı (000000…999999),
// artan ve azalan diziler (012345…456789, 987654…543210) ve extra (ör. test
// sunucusunun OTP_TEST_CODE'u).
func WeakCodes(extra ...string) []string {
	var out []string
	for d := byte('0'); d <= '9'; d++ {
		out = append(out, strings.Repeat(string(d), 6))
	}
	for start := byte('0'); start <= '4'; start++ {
		up := make([]byte, 6)
		for i := range up {
			up[i] = start + byte(i)
		}
		out = append(out, string(up))
	}
	for start := byte('9'); start >= '5'; start-- {
		down := make([]byte, 6)
		for i := range down {
			down[i] = start - byte(i)
		}
		out = append(out, string(down))
	}
	for _, e := range extra {
		if SixDigits(e) {
			out = append(out, e)
		}
	}
	return out
}

// WeakCode kod tahmin edilebilirse true (WeakCodes).
func WeakCode(code string, extra ...string) bool {
	for _, w := range WeakCodes(extra...) {
		if code == w {
			return true
		}
	}
	return false
}

// WeakEntries kodu zayıf olan adreslerin sırasını verir: saklanan özet zayıf
// kodlardan birinin özetine eşitse kod zayıftır (düz kod bilinmeden denetlenir).
func WeakEntries(key []byte, entries []Entry, extra ...string) []int {
	var weak []int
	for i, e := range entries {
		for _, code := range WeakCodes(extra...) {
			if CodeHMAC(key, e.Email, code) == e.CodeHMAC {
				weak = append(weak, i)
				break
			}
		}
	}
	return weak
}

// NewCode zayıf olmayan rastgele 6 haneli kod üretir (crypto/rand).
func NewCode() (string, error) {
	for {
		n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
		if err != nil {
			return "", err
		}
		if code := fmt.Sprintf("%06d", n.Int64()); !WeakCode(code) {
			return code, nil
		}
	}
}

// AccountKey adresin denetim kayıtlarındaki anahtarı: adresin SHA-256
// özetinin ilk 16 hex karakteri. Maskeli adres (r***@yabidi.com) iki inceleme
// adresini ayırt etmez; tam adres de kayıtlara yazılmaz. JWT_SECRET'a bağlı
// değildir: sır değişse de kilit ve sayaçlar sürer.
func AccountKey(email string) string {
	sum := sha256.Sum256([]byte("yabidi/review/account\x00" + email))
	return hex.EncodeToString(sum[:8])
}

// Allowlist çalışan sunucunun izin listesidir.
type Allowlist struct {
	key     []byte
	entries map[string]Entry
}

// NewAllowlist sunucu sırrı ve doğrulanmış adreslerle listeyi kurar.
func NewAllowlist(secret []byte, entries []Entry) *Allowlist {
	l := &Allowlist{key: Key(secret), entries: map[string]Entry{}}
	for _, e := range entries {
		l.entries[e.Email] = e
	}
	return l
}

// Lookup adres listedeyse kaydını verir. Adres auth.NormalizeEmail'den geçmiş olmalı.
func (l *Allowlist) Lookup(email string) (Entry, bool) {
	if l == nil {
		return Entry{}, false
	}
	e, ok := l.entries[email]
	return e, ok
}

// Match kodu sabit sürede karşılaştırır; biçim yanlışsa false.
func (l *Allowlist) Match(e Entry, code string) bool {
	code = strings.TrimSpace(code)
	if l == nil || !SixDigits(code) {
		return false
	}
	got := CodeHMAC(l.key, e.Email, code)
	return subtle.ConstantTimeCompare([]byte(got), []byte(e.CodeHMAC)) == 1
}

// Len listedeki adres sayısı.
func (l *Allowlist) Len() int {
	if l == nil {
		return 0
	}
	return len(l.entries)
}

// Entries listedeki adresler (sırasız).
func (l *Allowlist) Entries() []Entry {
	if l == nil {
		return nil
	}
	out := make([]Entry, 0, len(l.entries))
	for _, e := range l.entries {
		out = append(out, e)
	}
	return out
}
