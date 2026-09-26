package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	if err := m.SendCode(context.Background(), "ayse@ornek.com", "123456"); err != nil {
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
	if err := m.SendEmailChangeCode(context.Background(), "yeni@ornek.com", "654321"); err != nil {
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
	err := m.SendCode(context.Background(), "x@y.co", "000000")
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
	_ = DevMailer{Logger: l}.SendCode(context.Background(), "ayse@ornek.com", "654321")
	out := buf.String()
	for _, want := range []string{"dev e-posta kodu", "ayse@ornek.com", "654321"} {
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
