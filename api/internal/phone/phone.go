// Package phone zorunlu telefon doğrulamasıdır (docs/decisions/auth-and-notifications.md §2).
//
// Kullanıcı E.164 numarasını yazar, SMS'le 6 haneli kod gelir (kurallar
// e-postadaki gibi, bkz. otp). Kod doğrulanınca numara kullanıcıya yazılır.
// Doğrulanmış numara tek hesaba aittir; başka hesaptaysa phone_in_use (409)
// döner. Bu, ücretsiz sohbet kotasının çok hesapla aşılmasını da engeller.
//
// Zorunluluk sunucudadır: finance, syncFinance ve /v1/chat doğrulanmamış
// kullanıcıya PHONE_VERIFICATION_REQUIRED döner (Require ve graph). Dev token
// kullanıcısı doğrulanmış sayılır (store.User.PhoneOK).
package phone

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

var (
	// ErrInvalidPhone numara E.164 biçiminde değil.
	ErrInvalidPhone = errors.New("phone: geçersiz numara")
	// ErrUnavailable SMS gönderilemiyor: sağlayıcı yok (dev dışında) ya da gönderim başarısız.
	ErrUnavailable = errors.New("phone: SMS gönderilemiyor")
)

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// Valid numara katı E.164 biçimindeyse true: "+", ülke kodu, toplam 8–15 rakam; boşluk ve tire yok.
func Valid(phone string) bool { return e164.MatchString(phone) }

// Users servisin kullanıcı deposu.
type Users interface {
	GetUser(ctx context.Context, userID store.ID) (store.User, error)
	SetUserPhone(ctx context.Context, userID store.ID, phone string, now time.Time) (store.User, error)
}

// Service telefon doğrulaması.
type Service struct {
	Users  Users
	Codes  *otp.Service
	SMS    sender.SMSSender // nil ise uçlar 503 döner
	Now    func() time.Time
	Logger *slog.Logger
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// Start numaraya doğrulama kodu gönderir. Kod isteyen kullanıcıya bağlıdır.
// Numaranın başka hesapta olup olmadığı burada söylenmez (numara taraması
// yapılamasın); bu, doğrulamada ortaya çıkar. Test sunucusunda (otp test
// kipi) SMS gitmez, sağlayıcı gerekmez; sabit kod geçer.
func (s *Service) Start(ctx context.Context, userID store.ID, phone string) error {
	phone = strings.TrimSpace(phone)
	if !Valid(phone) {
		return ErrInvalidPhone
	}
	if s.Codes == nil || (s.SMS == nil && !s.Codes.TestMode()) {
		return ErrUnavailable
	}
	code, err := s.Codes.Issue(ctx, store.CodePhone, phone, &userID)
	if err != nil {
		return err
	}
	if s.Codes.TestMode() {
		// Kod ve tam numara günlüğe yazılmaz.
		s.log().Info("test modu: kod gönderilmedi", "channel", "sms", "to", sender.Mask(phone), "userId", userID.Hex())
		return nil
	}
	if err := s.SMS.SendSMS(ctx, phone, sender.CodeSMS(code)); err != nil {
		// Numara ve kod günlüğe yazılmaz.
		s.log().Error("doğrulama SMS'i gönderilemedi", "err", err, "userId", userID.Hex())
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// Verify kodu doğrular ve numarayı kullanıcıya yazar. Numara başka hesapta
// doğrulanmışsa store.ErrPhoneInUse döner (kod yine de tüketilmiştir).
func (s *Service) Verify(ctx context.Context, userID store.ID, phone, code string) (store.User, error) {
	phone = strings.TrimSpace(phone)
	if !Valid(phone) {
		return store.User{}, ErrInvalidPhone
	}
	if s.Codes == nil {
		return store.User{}, ErrUnavailable
	}
	if err := s.Codes.Verify(ctx, store.CodePhone, phone, &userID, code); err != nil {
		return store.User{}, err
	}
	return s.Users.SetUserPhone(ctx, userID, phone, s.now())
}
