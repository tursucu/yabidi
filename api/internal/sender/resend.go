package sender

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/i18n"
)

// DefaultMailFrom MAIL_FROM varsayılanı.
const DefaultMailFrom = "yabidi <notify@yabidi.com>"

// ResendURL Resend API adresi.
const ResendURL = "https://api.resend.com"

// Resend e-postayı Resend HTTP API'siyle gönderir (POST /emails). API
// anahtarı yalnızca Authorization başlığında gider; hata mesajına ve günlüğe yazılmaz.
type Resend struct {
	APIKey  string
	From    string       // boşsa DefaultMailFrom
	BaseURL string       // boşsa ResendURL (testler yerel sunucu verir)
	Client  *http.Client // boşsa 10 sn zaman aşımlı istemci
}

type resendEmail struct {
	From        string             `json:"from"`
	To          []string           `json:"to"`
	Subject     string             `json:"subject"`
	Text        string             `json:"text"`
	HTML        string             `json:"html"`
	Attachments []resendAttachment `json:"attachments,omitempty"`
}

// resendAttachment gömülü görseldir: content_id HTML'deki cid: kimliği,
// content Base64.
type resendAttachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
}

// SendCode giriş kodu e-postasını lang dilinde gönderir.
func (r *Resend) SendCode(ctx context.Context, to, code string, lang i18n.Lang) error {
	m, err := CodeEmail(code, lang)
	if err != nil {
		return err
	}
	return r.send(ctx, to, m)
}

// SendEmailChangeCode e-posta değişikliği doğrulama kodunu lang dilinde gönderir.
func (r *Resend) SendEmailChangeCode(ctx context.Context, to, code string, lang i18n.Lang) error {
	m, err := EmailChangeEmail(code, lang)
	if err != nil {
		return err
	}
	return r.send(ctx, to, m)
}

func (r *Resend) send(ctx context.Context, to string, m Message) error {
	from := r.From
	if from == "" {
		from = DefaultMailFrom
	}
	email := resendEmail{From: from, To: []string{to}, Subject: m.Subject, Text: m.Text, HTML: m.HTML}
	for _, in := range m.Inline {
		email.Attachments = append(email.Attachments, resendAttachment{
			Filename:    in.Filename,
			Content:     base64.StdEncoding.EncodeToString(in.Data),
			ContentType: in.ContentType,
			ContentID:   in.ContentID,
		})
	}
	body, err := json.Marshal(email)
	if err != nil {
		return err
	}
	base := strings.TrimRight(r.BaseURL, "/")
	if base == "" {
		base = ResendURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "yabidi-api")
	client := r.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("resend: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode/100 == 2 {
		return nil
	}
	var e struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &e)
	return fmt.Errorf("resend: %d %s: %s", resp.StatusCode, e.Name, e.Message)
}
