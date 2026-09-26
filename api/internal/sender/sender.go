// Package sender doğrulama kodlarını e-postayla ve SMS'le gönderir.
//
// Canlıda e-posta Resend'le gider (RESEND_API_KEY). SMS sağlayıcısı henüz
// seçilmedi; yalnızca arayüz ve geliştirici günlükçüsü vardır. Günlükçüler
// kodu sunucu günlüğüne yazar ve yalnızca APP_ENV=dev iken, sağlayıcı yokken
// kullanılır (main bağlar). Dev dışında sağlayıcı yoksa uçlar 503 döner.
package sender

import (
	"context"
	"log/slog"
)

// Mailer giriş kodunu e-postayla gönderir.
type Mailer interface {
	SendCode(ctx context.Context, to, code string) error
}

// SMSSender kısa mesaj gönderir. to E.164 numaradır.
type SMSSender interface {
	SendSMS(ctx context.Context, to, text string) error
}

// CodeSMS telefon doğrulama mesajının metnidir.
func CodeSMS(code string) string {
	return "yabidi doğrulama kodun: " + code + ". Kimseyle paylaşma."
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
