// Package sender giriş ve doğrulama kodlarını e-postayla gönderir.
//
// Canlıda e-posta Resend'le gider (RESEND_API_KEY). DevMailer kodu sunucu
// günlüğüne yazar ve yalnızca APP_ENV=dev iken, sağlayıcı yokken kullanılır
// (main bağlar). Dev dışında sağlayıcı yoksa uç 503 döner.
//
// E-posta kullanıcının dilindedir (internal/i18n; api.email.* metinleri): giriş
// kodunda isteğin Accept-Language başlığından, e-posta değişikliğinde
// profildeki dilden (yoksa Accept-Language) gelir; auth paketi seçer.
package sender

import (
	"context"
	"log/slog"
	"strings"

	"github.com/tursucu/yabidi/api/internal/i18n"
)

// Mailer kodları e-postayla gönderir.
type Mailer interface {
	// SendCode e-postayla giriş kodunu lang dilinde gönderir.
	SendCode(ctx context.Context, to, code string, lang i18n.Lang) error
	// SendEmailChangeCode oturumdaki kullanıcının yeni adresine doğrulama kodunu lang dilinde gönderir.
	SendEmailChangeCode(ctx context.Context, to, code string, lang i18n.Lang) error
}

// Mask adresi günlük için kısaltır; tam hâli yazılmaz: "ayse@ornek.com" →
// "a***@ornek.com". Adres değilse ilk üç ve son iki karakter kalır.
func Mask(target string) string {
	if local, domain, ok := strings.Cut(target, "@"); ok {
		if local == "" {
			return "***@" + domain
		}
		return local[:1] + "***@" + domain
	}
	if len(target) <= 5 {
		return "***"
	}
	return target[:3] + strings.Repeat("*", len(target)-5) + target[len(target)-2:]
}

// DevMailer kodu e-posta yerine sunucu günlüğüne yazar (yalnızca dev).
type DevMailer struct{ Logger *slog.Logger }

// SendCode kodu günlüğe yazar.
func (m DevMailer) SendCode(_ context.Context, to, code string, lang i18n.Lang) error {
	logger(m.Logger).Info("dev e-posta kodu", "email", to, "code", code, "lang", string(lang))
	return nil
}

// SendEmailChangeCode kodu günlüğe yazar.
func (m DevMailer) SendEmailChangeCode(_ context.Context, to, code string, lang i18n.Lang) error {
	logger(m.Logger).Info("dev e-posta değişikliği kodu", "email", to, "code", code, "lang", string(lang))
	return nil
}

func logger(l *slog.Logger) *slog.Logger {
	if l != nil {
		return l
	}
	return slog.Default()
}
