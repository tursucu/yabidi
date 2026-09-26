// Package sender doğrulama kodlarını e-postayla ve SMS'le gönderir.
//
// Canlıda e-posta Resend'le (RESEND_API_KEY), SMS Twilio Programmable
// Messaging'le (TWILIO_*, "YABIDI" alfanümerik gönderen) gider. Günlükçüler
// kodu sunucu günlüğüne yazar ve yalnızca APP_ENV=dev iken, sağlayıcı yokken
// kullanılır (main bağlar). Dev dışında sağlayıcı yoksa uçlar 503 döner.
package sender

import (
	"context"
	"log/slog"
	"strings"
)

// Mailer giriş kodunu e-postayla gönderir.
type Mailer interface {
	SendCode(ctx context.Context, to, code string) error
}

// SMSSender kısa mesaj gönderir. to E.164 numaradır.
type SMSSender interface {
	SendSMS(ctx context.Context, to, text string) error
}

// CodeSMS telefon doğrulama mesajının metnidir. Bağlantı içermez (Türk
// operatörleri yurt dışı göndericiden gelen bağlantılı SMS'i engeller) ve UCS-2
// ile de tek parçaya (70 karakter) sığar.
func CodeSMS(code string) string {
	return "yabidi doğrulama kodun: " + code + ". Kimseyle paylaşma."
}

// Mask adresi ya da numarayı günlük için kısaltır; tam hâli yazılmaz:
// "ayse@ornek.com" → "a***@ornek.com", "+905321234567" → "+90********67".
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
func (m DevMailer) SendCode(_ context.Context, to, code string) error {
	logger(m.Logger).Info("dev e-posta kodu", "email", to, "code", code)
	return nil
}

// DevSMS mesajı SMS yerine sunucu günlüğüne yazar (yalnızca dev).
type DevSMS struct{ Logger *slog.Logger }

// SendSMS mesajı günlüğe yazar.
func (s DevSMS) SendSMS(_ context.Context, to, text string) error {
	logger(s.Logger).Info("dev sms kodu", "phone", to, "text", text)
	return nil
}

func logger(l *slog.Logger) *slog.Logger {
	if l != nil {
		return l
	}
	return slog.Default()
}
