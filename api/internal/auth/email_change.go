package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// E-posta değişikliği (docs/decisions/auth-and-notifications.md §1). Oturumdaki
// kullanıcı yeni adresine giden 6 haneli kodla adresini değiştirir. Kod
// kuralları, gönderici ve sınırlar e-postayla girişteki gibidir (otp, Mailer);
// kod isteyen kullanıcıya bağlıdır, başka hesapta geçmez.
//
//   - E-posta kullanıcısında adres giriş kimliğidir: yeni adres sonraki
//     girişlerin adresi olur. Adres başka bir e-posta hesabınınsa kod
//     doğrulandıktan sonra ErrEmailTaken döner (hesap varlığı yalnızca adresin
//     sahibine söylenir).
//   - Apple ve Google kullanıcısında yalnızca bildirim ve e-postaların gittiği
//     iletişim adresidir; giriş değişmez, sonraki girişler adresi ezmez.

var (
	// ErrEmailTaken yeni adres başka bir e-posta hesabının giriş adresi (409 email_taken).
	ErrEmailTaken = errors.New("auth: adres başka hesapta")
	// ErrEmailUnchanged yeni adres kayıttaki doğrulanmış adresle aynı (400 email_unchanged).
	ErrEmailUnchanged = errors.New("auth: adres zaten kayıtlı")
)

// EmailChangeResponse POST /v1/me/email/verify yanıtı.
type EmailChangeResponse struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
}

// reviewEmailChange inceleme hesabının adresi değişmez ve hiçbir hesap bir
// inceleme adresini alamaz: adres ele geçirilemesin (ErrReviewAccount, 403).
func (s *Service) reviewEmailChange(u store.User, addr string) error {
	if _, listed := s.Review.Lookup(addr); u.ReviewAccount || listed {
		return ErrReviewAccount
	}
	return nil
}

// StartEmailChange yeni adrese doğrulama kodu gönderir. Adresin başka hesapta
// olup olmadığına burada bakılmaz. Bekleme süresi ya da saatlik sınır
// *otp.LimitError döner. Test sunucusunda (otp test kipi) e-posta gitmez.
// E-posta kullanıcının profildeki dilindedir; profilde dil yoksa locale
// (isteğin Accept-Language'i, i18n.FromAcceptLanguage), o da yoksa İngilizce.
func (s *Service) StartEmailChange(ctx context.Context, userID store.ID, email, locale string) error {
	addr, ok := NormalizeEmail(email)
	if !ok {
		return ErrInvalidEmail
	}
	u, err := s.Store.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if err := s.reviewEmailChange(u, addr); err != nil {
		return err
	}
	if u.EmailVerified && u.Email == addr {
		return ErrEmailUnchanged
	}
	if s.Codes == nil || (s.Mailer == nil && !s.Codes.TestMode()) {
		return ErrUnavailable
	}
	code, err := s.Codes.Issue(ctx, store.CodeEmailChange, addr, &userID)
	if err != nil {
		return err
	}
	if s.Codes.TestMode() {
		s.log().Info("test modu: kod gönderilmedi", "channel", "emailChange", "to", sender.Mask(addr))
		return nil
	}
	if err := s.Mailer.SendEmailChangeCode(ctx, addr, code, s.profileLang(ctx, userID, locale)); err != nil {
		// Adres ve kod günlüğe yazılmaz.
		s.log().Error("e-posta değişikliği kodu gönderilemedi", "err", err)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// profileLang kullanıcının e-posta dili: profildeki locale, yoksa fallback.
// Profil okunamazsa günlüğe yazılır ve fallback kullanılır (e-posta yine gider).
func (s *Service) profileLang(ctx context.Context, userID store.ID, fallback string) i18n.Lang {
	p, err := s.Store.FinanceProfile(ctx, userID)
	if err != nil {
		s.log().Warn("profil okunamadı; e-posta isteğin dilinde", "err", err)
		return i18n.LangOf(fallback)
	}
	if p.Locale != "" {
		return i18n.LangOf(p.Locale)
	}
	return i18n.LangOf(fallback)
}

// VerifyEmailChange kodu doğrular (kod tüketilir) ve adresi yazar; doğrulanmış
// adres (emailVerified true) güncel kaydıyla döner.
func (s *Service) VerifyEmailChange(ctx context.Context, userID store.ID, email, code string) (store.User, error) {
	addr, ok := NormalizeEmail(email)
	if !ok {
		return store.User{}, ErrInvalidEmail
	}
	if s.Codes == nil {
		return store.User{}, ErrUnavailable
	}
	current, err := s.Store.GetUser(ctx, userID)
	if err != nil {
		return store.User{}, err
	}
	if err := s.reviewEmailChange(current, addr); err != nil {
		return store.User{}, err
	}
	if err := s.Codes.Verify(ctx, store.CodeEmailChange, addr, &userID, code); err != nil {
		return store.User{}, err
	}
	u, err := s.Store.SetUserEmail(ctx, userID, addr, s.now())
	if errors.Is(err, store.ErrTaken) {
		return store.User{}, ErrEmailTaken
	}
	return u, err
}
