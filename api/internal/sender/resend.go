package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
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
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
	HTML    string   `json:"html"`
}

// SendCode giriş kodu e-postasını lang dilinde gönderir.
func (r *Resend) SendCode(ctx context.Context, to, code string, lang i18n.Lang) error {
	subject, text, html := CodeEmail(code, lang)
	return r.send(ctx, to, subject, text, html)
}

// SendEmailChangeCode e-posta değişikliği doğrulama kodunu lang dilinde gönderir.
func (r *Resend) SendEmailChangeCode(ctx context.Context, to, code string, lang i18n.Lang) error {
	subject, text, html := EmailChangeEmail(code, lang)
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

// CodeEmail giriş kodu e-postasının konusu, düz metni ve HTML'idir, lang
// dilinde (api.email.code.*; Türkçesi bugünküyle aynı). Kod yalnızca rakamdır.
func CodeEmail(code string, lang i18n.Lang) (subject, text, html string) {
	return codeEmail(lang, "api.email.code", code)
}

// EmailChangeEmail e-posta değişikliği doğrulama e-postasıdır: oturumdaki
// kullanıcı bu adresi hesabına eklemek istiyor (api.email.change.*;
// selamlama ve süre notu girişteki gibi). Kod yalnızca rakamdır.
func EmailChangeEmail(code string, lang i18n.Lang) (subject, text, html string) {
	return codeEmail(lang, "api.email.change", code)
}

// codeEmail kodlu e-postayı kurar: prefix'in subject, codeLabel (HTML'de kodun
// üstü), codeLine (düz metinde kodlu satır) ve ignore metinleri; selamlama ve
// süre notu api.email.code.*'dır. HTML'in lang özniteliği metnin dilidir.
func codeEmail(lang i18n.Lang, prefix, code string) (string, string, string) {
	l := i18n.Locale{Lang: lang}
	if l.Lang == "" {
		l.Lang = i18n.EN
	}
	args := i18n.Args{"code": code}
	greeting := l.Text("api.email.code.greeting", nil)
	validity := l.Text("api.email.code.validity", nil)
	ignore := l.Text(prefix+".ignore", nil)
	text := greeting + "\n\n" +
		l.Text(prefix+".codeLine", args) + "\n\n" +
		validity + "\n\n" +
		ignore + "\n"
	esc := html.EscapeString
	body := `<!doctype html><html lang="` + esc(string(l.Lang)) + `"><body style="margin:0;padding:24px;font-family:-apple-system,Helvetica,Arial,sans-serif;color:#1c1c1e">` +
		`<p style="margin:0 0 16px">` + esc(greeting) + `</p>` +
		`<p style="margin:0 0 8px">` + esc(l.Text(prefix+".codeLabel", nil)) + `</p>` +
		`<p style="margin:0 0 16px;font-size:32px;font-weight:600;letter-spacing:6px;font-family:Menlo,Consolas,monospace">` + esc(code) + `</p>` +
		`<p style="margin:0 0 16px">` + esc(validity) + `</p>` +
		`<p style="margin:0;color:#6e6e73;font-size:13px">` + esc(ignore) + `</p>` +
		`</body></html>`
	return l.Text(prefix+".subject", args), text, body
}
