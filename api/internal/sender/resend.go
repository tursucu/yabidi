package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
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
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	HTML    string   `json:"html"`
}

// SendCode giriş kodu e-postasını gönderir.
func (r *Resend) SendCode(ctx context.Context, to, code string) error {
	subject, text, html := CodeEmail(code)
	return r.send(ctx, to, subject, text, html)
}

// SendEmailChangeCode e-posta değişikliği doğrulama kodunu gönderir.
func (r *Resend) SendEmailChangeCode(ctx context.Context, to, code string) error {
	subject, text, html := EmailChangeEmail(code)
	return r.send(ctx, to, subject, text, html)
}

func (r *Resend) send(ctx context.Context, to, subject, text, html string) error {
	from := r.From
	if from == "" {
		from = DefaultMailFrom
	}
	body, err := json.Marshal(resendEmail{From: from, To: []string{to}, Subject: subject, Text: text, HTML: html})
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

// CodeEmail giriş kodu e-postasının konusu, düz metni ve HTML'idir. Kod yalnızca rakamdır.
func CodeEmail(code string) (subject, text, html string) {
	return codeEmail("yabidi giriş kodun: "+code, "yabidi giriş kodun:", code,
		"Bu isteği sen yapmadıysan bu e-postayı yok sayabilirsin.")
}

// EmailChangeEmail e-posta değişikliği doğrulama e-postasıdır: oturumdaki
// kullanıcı bu adresi hesabına eklemek istiyor. Kod yalnızca rakamdır.
func EmailChangeEmail(code string) (subject, text, html string) {
	return codeEmail("yabidi doğrulama kodun: "+code, "Bu adresi yabidi hesabına eklemek için doğrulama kodun:", code,
		"Bu isteği sen yapmadıysan bu e-postayı yok sayabilirsin; adresin hiçbir hesaba eklenmez.")
}

func codeEmail(subject, lead, code, ignore string) (string, string, string) {
	text := "Merhaba,\n\n" +
		lead + " " + code + "\n\n" +
		"Kod 10 dakika geçerli. Kimseyle paylaşma; yabidi bu kodu hiçbir zaman senden istemez.\n\n" +
		ignore + "\n"
	html := `<!doctype html><html lang="tr"><body style="margin:0;padding:24px;font-family:-apple-system,Helvetica,Arial,sans-serif;color:#1c1c1e">` +
		`<p style="margin:0 0 16px">Merhaba,</p>` +
		`<p style="margin:0 0 8px">` + lead + `</p>` +
		`<p style="margin:0 0 16px;font-size:32px;font-weight:600;letter-spacing:6px;font-family:Menlo,Consolas,monospace">` + code + `</p>` +
		`<p style="margin:0 0 16px">Kod 10 dakika geçerli. Kimseyle paylaşma; yabidi bu kodu hiçbir zaman senden istemez.</p>` +
		`<p style="margin:0;color:#6e6e73;font-size:13px">` + ignore + `</p>` +
		`</body></html>`
	return subject, text, html
}
