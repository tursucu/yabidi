// Package otp e-postayla giriş ve telefon doğrulaması için tek kullanımlık
// kodları üretir, saklar ve denetler (docs/decisions/auth-and-notifications.md).
//
// Kurallar: 6 rakam (crypto/rand), 10 dakika geçerli, en çok 5 deneme (sonra
// geçersiz). Yeni kod 60 saniyede bir istenebilir; hedef (adres ya da numara)
// başına saatte en çok 5 kod. IP sınırı HTTP katmanındadır (httpx.RateLimiter).
//
// Kod düz saklanmaz: sunucu sırrından (JWT_SECRET) türetilen anahtarla
// HMAC-SHA256 özeti tutulur. Özete amaç, hedef ve (telefonda) kodu isteyen
// kullanıcı da girer; kod başka hedefte ya da başka hesapta geçmez. Başarılı
// doğrulamada kod silinir.
//
// Test sunucusunda (APP_ENV=staging + OTP_TEST_CODE) kod rastgele değil
// sabittir ve gönderilmez (Service.TestCode); kurallar aynıdır.
package otp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Rules kod kurallarıdır.
type Rules struct {
	TTL          time.Duration // kodun geçerliliği
	Cooldown     time.Duration // iki kod arası en az süre
	Window       time.Duration // saatlik sınır penceresi
	MaxPerWindow int           // pencerede hedef başına en çok kod
	MaxAttempts  int           // kod başına en çok deneme
}

// DefaultRules karar belgesindeki kurallar.
var DefaultRules = Rules{TTL: 10 * time.Minute, Cooldown: time.Minute, Window: time.Hour, MaxPerWindow: 5, MaxAttempts: 5}

var (
	// ErrCodeInvalid kod yanlış, süresi dolmuş, kullanılmış ya da hiç istenmemiş.
	ErrCodeInvalid = errors.New("otp: kod yanlış ya da süresi dolmuş")
	// ErrAttemptsExceeded kodun deneme hakkı bitti; yeni kod istenmeli.
	ErrAttemptsExceeded = errors.New("otp: deneme hakkı bitti")
)

// LimitError yeni kod için beklenmesi gereken süreyi taşır (bekleme süresi ya da saatlik sınır).
type LimitError struct{ RetryAfter time.Duration }

func (e *LimitError) Error() string {
	return fmt.Sprintf("otp: çok fazla kod isteği; %s sonra", e.RetryAfter.Round(time.Second))
}

// Service kod işlemleri.
type Service struct {
	Store store.Codes
	Rules Rules
	Now   func() time.Time
	// TestCode doluysa (6 rakam) her kod budur ve çağıran kodu göndermez (bkz.
	// TestMode). Yalnızca test sunucusu içindir: main, APP_ENV=staging ve
	// OTP_TEST_CODE varken verir; config production'da açılmayı reddeder.
	// Diğer kurallar (bekleme, saatlik sınır, deneme hakkı, süre, tek
	// kullanım, telefonda kullanıcı bağı) aynen geçerlidir.
	TestCode string
	key      []byte
}

// TestMode sabit test kodu açıksa true: e-posta ya da SMS gönderilmez.
func (s *Service) TestMode() bool { return s != nil && s.TestCode != "" }

// NewService sunucu sırrından kod anahtarını türetir (HMAC-SHA256(sır, etiket)):
// JWT imza anahtarı kod özetinde doğrudan kullanılmaz.
func NewService(st store.Codes, secret []byte) *Service {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("yabidi/otp/v1"))
	return &Service{Store: st, Rules: DefaultRules, key: mac.Sum(nil)}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// hash kodun özetidir; amaç, hedef ve kullanıcıya bağlıdır.
func (s *Service) hash(purpose, target string, userID *store.ID, code string) string {
	user := ""
	if userID != nil {
		user = userID.Hex()
	}
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(purpose + "\x00" + target + "\x00" + user + "\x00" + code))
	return hex.EncodeToString(mac.Sum(nil))
}

// newCode 000000–999999 arasında düzgün dağılımlı rastgele koddur.
func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// Issue hedefe yeni kod üretip saklar ve kodu döndürür; gönderim çağıranın
// işidir. Önceki kod geçersiz olur, deneme sayısı sıfırlanır. Bekleme süresi
// ya da saatlik sınır dolmuşsa *LimitError döner. userID telefon kodunda kodu
// isteyen kullanıcıdır, e-postada nil.
func (s *Service) Issue(ctx context.Context, purpose, target string, userID *store.ID) (string, error) {
	now := s.now()
	for try := 0; try < 3; try++ {
		prev, err := s.Store.VerificationCode(ctx, purpose, target)
		var prevPtr *store.VerificationCode
		var sends []time.Time
		switch {
		case errors.Is(err, store.ErrNotFound):
		case err != nil:
			return "", err
		default:
			prevPtr = &prev
			if wait := prev.SentAt.Add(s.Rules.Cooldown).Sub(now); wait > 0 {
				return "", &LimitError{RetryAfter: wait}
			}
			for _, t := range prev.Sends {
				if now.Sub(t) < s.Rules.Window {
					sends = append(sends, t)
				}
			}
			if len(sends) >= s.Rules.MaxPerWindow {
				return "", &LimitError{RetryAfter: sends[len(sends)-s.Rules.MaxPerWindow].Add(s.Rules.Window).Sub(now)}
			}
		}
		code := s.TestCode
		if code == "" {
			if code, err = newCode(); err != nil {
				return "", err
			}
		} else if !validFormat(code) {
			return "", errors.New("otp: test kodu 6 rakam olmalı")
		}
		c := store.VerificationCode{
			Purpose: purpose, Target: target, UserID: userID,
			CodeHash:  s.hash(purpose, target, userID, code),
			SentAt:    now,
			Sends:     append(sends, now),
			ExpiresAt: now.Add(s.Rules.TTL),
			// Kayıt hem kodun süresince hem de son gönderimin penceresi boyunca durur.
			PurgeAt: now.Add(max(s.Rules.TTL, s.Rules.Window)),
		}
		if prevPtr != nil {
			c.ID = prev.ID
		}
		ok, err := s.Store.SaveVerificationCode(ctx, c, prevPtr)
		if err != nil {
			return "", err
		}
		if ok {
			return code, nil
		}
		// Eşzamanlı istek önce yazdı: yeniden oku (büyük olasılıkla bekleme süresine takılır).
	}
	return "", &LimitError{RetryAfter: s.Rules.Cooldown}
}

// Verify kodu denetler; doğruysa kodu tüketir. Yanlış, süresi dolmuş,
// kullanılmış ya da başka kullanıcının kodu ErrCodeInvalid; deneme hakkı
// biten kod (beşinci yanlış deneme dahil) ErrAttemptsExceeded döner.
func (s *Service) Verify(ctx context.Context, purpose, target string, userID *store.ID, code string) error {
	code = strings.TrimSpace(code)
	if !validFormat(code) {
		return ErrCodeInvalid
	}
	c, err := s.Store.VerificationCode(ctx, purpose, target)
	if errors.Is(err, store.ErrNotFound) {
		return ErrCodeInvalid
	}
	if err != nil {
		return err
	}
	if !sameUser(c.UserID, userID) {
		return ErrCodeInvalid
	}
	if c.Attempts >= s.Rules.MaxAttempts {
		return ErrAttemptsExceeded
	}
	if !s.now().Before(c.ExpiresAt) {
		return ErrCodeInvalid
	}
	// Önce deneme hakkı ayrılır: eşzamanlı denemeler de sayılır.
	n, ok, err := s.Store.AddCodeAttempt(ctx, c, s.Rules.MaxAttempts)
	if err != nil {
		return err
	}
	if !ok {
		return s.staleError(ctx, c)
	}
	if !hmac.Equal([]byte(s.hash(purpose, target, userID, code)), []byte(c.CodeHash)) {
		if n >= s.Rules.MaxAttempts {
			return ErrAttemptsExceeded
		}
		return ErrCodeInvalid
	}
	deleted, err := s.Store.DeleteVerificationCode(ctx, c)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrCodeInvalid // aynı kod eşzamanlı başka istekte kullanıldı
	}
	return nil
}

// staleError deneme ayrılamadığında nedeni bulur: hak bitti mi, kod mu değişti.
func (s *Service) staleError(ctx context.Context, c store.VerificationCode) error {
	cur, err := s.Store.VerificationCode(ctx, c.Purpose, c.Target)
	if err == nil && cur.ID == c.ID && cur.CodeHash == c.CodeHash && cur.Attempts >= s.Rules.MaxAttempts {
		return ErrAttemptsExceeded
	}
	return ErrCodeInvalid
}

func sameUser(a, b *store.ID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func validFormat(code string) bool {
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
