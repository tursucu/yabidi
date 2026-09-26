// Package push anlık bildirim gönderir (docs/decisions/auth-and-notifications.md §3).
//
// iOS cihazlarına APNs (token tabanlı, .p8) ile gider. Ayar yoksa dev'de
// bildirim günlüğe yazılır (LogSender); dev dışında gönderilmez (Disabled),
// uygulama içi bildirim yine yazılır. Android (FCM) henüz yok.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/tursucu/yabidi/api/internal/store"
)

var (
	// ErrDeviceGone APNs token'ın geçersiz olduğunu söyledi (410, BadDeviceToken,
	// Unregistered); cihaz kaydı silinmelidir.
	ErrDeviceGone = errors.New("push: cihaz token'ı geçersiz")
	// ErrUnsupported bu gönderici cihazın platformuna gönderemez (ör. Android).
	ErrUnsupported = errors.New("push: platform desteklenmiyor")
)

// Message bildirimin içeriği; Link bildirime dokununca açılan derin bağlantıdır (yabidi://…).
type Message struct {
	Title string
	Body  string
	Link  string
}

// Sender bir cihaza bildirim gönderir.
type Sender interface {
	Send(ctx context.Context, d store.Device, m Message) error
}

type alert struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type aps struct {
	Alert alert  `json:"alert"`
	Sound string `json:"sound"`
}

type payload struct {
	APS  aps    `json:"aps"`
	Link string `json:"link,omitempty"`
}

// Payload APNs gövdesidir: {"aps":{"alert":{"title","body"},"sound":"default"},"link":"yabidi://…"}.
func Payload(m Message) []byte {
	b, _ := json.Marshal(payload{APS: aps{Alert: alert{Title: m.Title, Body: m.Body}, Sound: "default"}, Link: m.Link})
	return b
}

// LogSender bildirimi göndermek yerine günlüğe yazar (yalnızca dev, APNs ayarı yokken).
type LogSender struct{ Logger *slog.Logger }

// Send gövdeyi günlüğe yazar.
func (l LogSender) Send(_ context.Context, d store.Device, m Message) error {
	logger := l.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Info("dev anlık bildirim", "userId", d.UserID.Hex(), "platform", d.Platform, "environment", d.Environment,
		"token", shortToken(d.Token), "payload", string(Payload(m)))
	return nil
}

// Disabled hiçbir şey göndermez (dev dışında APNs ayarı yokken). İçerik günlüğe yazılmaz.
type Disabled struct{}

// Send hiçbir şey yapmaz.
func (Disabled) Send(context.Context, store.Device, Message) error { return nil }

func shortToken(t string) string {
	if len(t) > 8 {
		return t[:8] + "…"
	}
	return t
}
