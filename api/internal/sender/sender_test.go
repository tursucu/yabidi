package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/i18n"
)

func TestResendSendsCodeEmail(t *testing.T) {
	var got resendEmail
	var auth, ctype string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/emails" {
			t.Errorf("istek: %s %s", r.Method, r.URL.Path)
		}
		auth, ctype = r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte(`{"id":"49a3999c-0ce1-4ea6-ab68-afcd6dc2e794"}`))
	}))
	defer srv.Close()
	m := &Resend{APIKey: "re_test_key", BaseURL: srv.URL, Client: srv.Client()}
	if err := m.SendCode(context.Background(), "ayse@ornek.com", "123456", i18n.TR); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_test_key" || ctype != "application/json" {
		t.Fatalf("başlıklar: %q %q", auth, ctype)
	}
	if got.From != DefaultMailFrom || len(got.To) != 1 || got.To[0] != "ayse@ornek.com" {
		t.Fatalf("gönderen/alıcı: %+v", got)
	}
	if got.Subject != "yabidi giriş kodun: 123456" || !strings.Contains(got.Text, "123456") ||
		!strings.Contains(got.HTML, ">123456<") || !strings.Contains(got.Text, "10 dakika") {
		t.Fatalf("içerik: %+v", got)
	}
}

func TestResendSendsEmailChangeCode(t *testing.T) {
	var got resendEmail
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte(`{"id":"x"}`))
	}))
	defer srv.Close()
	m := &Resend{APIKey: "re_test_key", BaseURL: srv.URL, Client: srv.Client()}
	if err := m.SendEmailChangeCode(context.Background(), "yeni@ornek.com", "654321", i18n.TR); err != nil {
		t.Fatal(err)
	}
	if got.To[0] != "yeni@ornek.com" || got.Subject != "yabidi doğrulama kodun: 654321" ||
		!strings.Contains(got.Text, "hesabına eklemek için doğrulama kodun: 654321") || !strings.Contains(got.HTML, ">654321<") ||
		strings.Contains(got.Text, "giriş kodun") {
		t.Fatalf("içerik: %+v", got)
	}
}

func TestResendError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"statusCode":422,"name":"validation_error","message":"Invalid to field."}`))
	}))
	defer srv.Close()
	m := &Resend{APIKey: "re_secret_value", From: "yabidi <test@yabidi.com>", BaseURL: srv.URL}
	err := m.SendCode(context.Background(), "x@y.co", "000000", i18n.EN)
	if err == nil || !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "validation_error") {
		t.Fatalf("hata: %v", err)
	}
	if strings.Contains(err.Error(), "re_secret_value") {
		t.Fatal("hata anahtarı sızdırmamalı")
	}
}

func TestDevMailerLogsCode(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, nil))
	_ = DevMailer{Logger: l}.SendCode(context.Background(), "ayse@ornek.com", "654321", i18n.FRCA)
	out := buf.String()
	for _, want := range []string{"dev e-posta kodu", "ayse@ornek.com", "654321", `"lang":"fr-CA"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("günlükte %q yok: %s", want, out)
		}
	}
}

func TestMask(t *testing.T) {
	cases := map[string]string{
		"ayse@ornek.com": "a***@ornek.com",
		"a@ornek.com":    "a***@ornek.com",
		"@ornek.com":     "***@ornek.com",
		"abcdefgh":       "abc***gh",
		"abcde":          "***",
		"":               "***",
	}
	for in, want := range cases {
		if got := Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

// Türkçe e-posta bugünküyle bayt bayt aynı: testdata/turkish-email.json eski
// sunucunun (i18n öncesi) CodeEmail ve EmailChangeEmail çıktısıdır.
func TestTurkishEmailUnchanged(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "turkish-email.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden map[string][3]string
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	s, x, h := CodeEmail("123456", i18n.TR)
	if got := [3]string{s, x, h}; got != golden["code"] {
		t.Errorf("giriş kodu:\n%q\nbeklenen\n%q", got, golden["code"])
	}
	s, x, h = EmailChangeEmail("654321", i18n.TR)
	if got := [3]string{s, x, h}; got != golden["change"] {
		t.Errorf("e-posta değişikliği:\n%q\nbeklenen\n%q", got, golden["change"])
	}
}

func TestEmailLanguages(t *testing.T) {
	for _, c := range []struct {
		lang                          i18n.Lang
		subject, greeting, line, html string
	}{
		{i18n.EN, "Your yabidi sign-in code: 123456", "Hi,", "Your yabidi sign-in code: 123456", `<html lang="en">`},
		{"", "Your yabidi sign-in code: 123456", "Hi,", "Your yabidi sign-in code: 123456", `<html lang="en">`},
		{i18n.FR, "Votre code de connexion yabidi\u00a0: 123456", "Bonjour,", "Votre code de connexion yabidi\u00a0: 123456", `<html lang="fr">`},
		{i18n.FRCA, "Votre code de connexion yabidi\u00a0: 123456", "Bonjour,", "Votre code de connexion yabidi\u00a0: 123456", `<html lang="fr-CA">`},
	} {
		subject, text, html := CodeEmail("123456", c.lang)
		if subject != c.subject || !strings.HasPrefix(text, c.greeting+"\n\n"+c.line+"\n\n") || !strings.Contains(html, c.html) ||
			!strings.Contains(html, ">123456<") || strings.Contains(text, "Merhaba") {
			t.Errorf("%q: %q\n%q\n%q", c.lang, subject, text, html)
		}
	}
	// İngilizce metin: süre ve yok sayma satırları; HTML'de kaçışlı.
	_, text, html := CodeEmail("123456", i18n.EN)
	if !strings.Contains(text, "This code expires in 10 minutes.") || !strings.HasSuffix(text, "you can ignore this email.\n") ||
		!strings.Contains(html, "If you didn’t ask for this code") {
		t.Errorf("İngilizce: %q", text)
	}
	// Kanada Fransızcası "courriel" der; Fransa "e-mail".
	if _, fr, _ := CodeEmail("1", i18n.FR); !strings.Contains(fr, "ignorer cet e-mail.") {
		t.Errorf("fr: %q", fr)
	}
	if _, frCA, _ := CodeEmail("1", i18n.FRCA); !strings.Contains(frCA, "ignorer ce courriel.") {
		t.Errorf("fr-CA: %q", frCA)
	}
	subject, text, html := EmailChangeEmail("654321", i18n.EN)
	if subject != "Your yabidi verification code: 654321" || !strings.Contains(text, "Your code to add this address to your yabidi account: 654321") ||
		!strings.Contains(text, "Your address won’t be added to any account.") || !strings.Contains(html, `<html lang="en">`) {
		t.Errorf("değişiklik (en): %q %q", subject, text)
	}
	if subject, _, _ := EmailChangeEmail("654321", i18n.FRCA); subject != "Votre code de vérification yabidi\u00a0: 654321" {
		t.Errorf("değişiklik (fr-CA): %q", subject)
	}
}
