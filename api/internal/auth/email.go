package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// E-postayla kodlu giriş (docs/decisions/auth-and-notifications.md §1). Şifre
// yoktur; aynı akış hem kayıt hem giriştir. Kod otp paketinin kurallarıyla
// üretilir ve Mailer ile gider.

var (
	// ErrInvalidEmail adres geçersiz.
	ErrInvalidEmail = errors.New("auth: geçersiz e-posta")
	// ErrUnavailable e-posta gönderilemiyor: sağlayıcı yok (dev dışında) ya da gönderim başarısız.
	ErrUnavailable = errors.New("auth: e-posta gönderilemiyor")
)

// EmailStartRequest POST /v1/auth/email/start gövdesi.
type EmailStartRequest struct {
	Email string `json:"email"`
}

// EmailVerifyRequest POST /v1/auth/email/verify gövdesi.
type EmailVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// StartEmail adrese giriş kodu gönderir. Adres kayıtlı olsun olmasın aynı
// davranır: kod her durumda gider (kayıt ve giriş aynı akış), hesap varlığı
// sızmaz. Bekleme süresi ya da saatlik sınır *otp.LimitError döner. Test
// sunucusunda (otp test kipi) e-posta gitmez; sabit kod geçer. İnceleme
// adresinde (REVIEW_ACCOUNTS) hiçbir şey üretilmez ve gönderilmez (review.go).
// E-posta locale'in dilindedir: profil yoktur, handler isteğin Accept-Language
// başlığını verir (i18n.FromAcceptLanguage; boşsa İngilizce).
func (s *Service) StartEmail(ctx context.Context, email, locale string) error {
	return s.StartEmailFrom(ctx, email, locale, Meta{})
}

// StartEmailFrom StartEmail'dir; istemci bilgisi inceleme adresinin günlük satırına yazılır.
func (s *Service) StartEmailFrom(ctx context.Context, email, locale string, meta Meta) error {
	addr, ok := NormalizeEmail(email)
	if !ok {
		return ErrInvalidEmail
	}
	if e, ok := s.Review.Lookup(addr); ok {
		s.startReview(ctx, e, meta)
		return nil
	}
	if s.Codes == nil || (s.Mailer == nil && !s.Codes.TestMode()) {
		return ErrUnavailable
	}
	code, err := s.Codes.Issue(ctx, store.CodeEmail, addr, nil)
	if err != nil {
		return err
	}
	if s.Codes.TestMode() {
		// Kod ve tam adres günlüğe yazılmaz.
		s.log().Info("test modu: kod gönderilmedi", "channel", "email", "to", sender.Mask(addr))
		return nil
	}
	if err := s.Mailer.SendCode(ctx, addr, code, i18n.LangOf(locale)); err != nil {
		// Adres ve kod günlüğe yazılmaz.
		s.log().Error("giriş kodu e-postası gönderilemedi", "err", err)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// VerifyEmail kodu doğrular; kullanıcıyı bulur ya da açar (sağlayıcı email,
// sub küçük harfli adres, emailVerified) ve Apple/Google'daki gibi token verir.
// İnceleme adresi sabit koduyla girer (review.go); normal kodla giren kullanıcının
// inceleme işareti kalkar (adres listeden çıkarılmıştır).
func (s *Service) VerifyEmail(ctx context.Context, email, code string, meta Meta) (TokenResponse, error) {
	addr, ok := NormalizeEmail(email)
	if !ok {
		return TokenResponse{}, ErrInvalidEmail
	}
	if e, ok := s.Review.Lookup(addr); ok {
		return s.verifyReview(ctx, e, code, meta)
	}
	if s.Codes == nil {
		return TokenResponse{}, ErrUnavailable
	}
	if err := s.Codes.Verify(ctx, store.CodeEmail, addr, nil, code); err != nil {
		return TokenResponse{}, err
	}
	notReview := false
	user, err := s.Store.UpsertUser(ctx, store.ProviderEmail, addr,
		store.Profile{Email: addr, EmailVerified: true, ReviewAccount: &notReview}, s.now())
	if err != nil {
		return TokenResponse{}, err
	}
	return s.issue(ctx, user, store.NewID(), meta)
}

// NormalizeEmail adresi kırpar, küçük harfe çevirir ve basitçe doğrular:
// tek "@", yerel kısım 1–64, alan adı noktalı ve harf/rakam/tire etiketli,
// toplam en çok 254 karakter; boşluk ve özel karakter yok.
func NormalizeEmail(raw string) (string, bool) {
	e := strings.ToLower(strings.TrimSpace(raw))
	if len(e) < 6 || len(e) > 254 {
		return "", false
	}
	local, domain, ok := strings.Cut(e, "@")
	if !ok || local == "" || len(local) > 64 || strings.Contains(domain, "@") {
		return "", false
	}
	for i := 0; i < len(local); i++ {
		c := local[i]
		if c <= ' ' || c > '~' || strings.IndexByte(`"(),:;<>[\]`, c) >= 0 {
			return "", false
		}
	}
	if local[0] == '.' || local[len(local)-1] == '.' || strings.Contains(local, "..") {
		return "", false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return "", false
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return "", false
		}
		for i := 0; i < len(l); i++ {
			if c := l[i]; !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return "", false
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 2 || strings.Trim(tld, "0123456789") == "" {
		return "", false
	}
	return e, true
}
