package sender

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

var (
	testAccountSID = "AC" + strings.Repeat("0", 32)
	testKeySID     = "SK" + strings.Repeat("1", 32)
	testServiceSID = "MG" + strings.Repeat("2", 32)
)

const testPhone = "+905321234567"

// twilioStub isteği kaydeder ve verilen yanıtı döner.
type twilioStub struct {
	path, user, pass, ctype string
	form                    url.Values
}

func (s *twilioStub) server(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("yöntem: %s", r.Method)
		}
		s.path, s.ctype = r.URL.Path, r.Header.Get("Content-Type")
		s.user, s.pass, _ = r.BasicAuth()
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		s.form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTwilioAPIKeyAndMessagingService(t *testing.T) {
	var stub twilioStub
	srv := stub.server(t, http.StatusCreated, `{"sid":"SM`+strings.Repeat("3", 32)+`","status":"accepted","error_code":null}`)
	var logs bytes.Buffer
	tw := &Twilio{AccountSID: testAccountSID, APIKeySID: testKeySID, APIKeySecret: "key-secret-value", AuthToken: "auth-token-value",
		MessagingServiceSID: testServiceSID, From: "YABIDI", BaseURL: srv.URL, Client: srv.Client(),
		Logger: slog.New(slog.NewTextHandler(&logs, nil))}
	if err := tw.SendSMS(context.Background(), testPhone, CodeSMS("123456")); err != nil {
		t.Fatal(err)
	}
	if stub.path != "/2010-04-01/Accounts/"+testAccountSID+"/Messages.json" || stub.ctype != "application/x-www-form-urlencoded" {
		t.Fatalf("istek: %s %s", stub.path, stub.ctype)
	}
	if stub.user != testKeySID || stub.pass != "key-secret-value" {
		t.Fatalf("API anahtarı tercih edilmeli: %q", stub.user)
	}
	if stub.form.Get("To") != testPhone || stub.form.Get("Body") != "yabidi doğrulama kodun: 123456. Kimseyle paylaşma." ||
		stub.form.Get("MessagingServiceSid") != testServiceSID || stub.form.Has("From") {
		t.Fatalf("form: %v", stub.form)
	}
	out := logs.String()
	if !strings.Contains(out, "sms gönderildi") || !strings.Contains(out, "SM"+strings.Repeat("3", 32)) || !strings.Contains(out, "+90********67") ||
		strings.Contains(out, testPhone) || strings.Contains(out, "123456") {
		t.Fatalf("günlük: %s", out)
	}
}

func TestTwilioAuthTokenAndFrom(t *testing.T) {
	var stub twilioStub
	srv := stub.server(t, http.StatusCreated, `{"sid":"SMx","status":"queued"}`)
	tw := &Twilio{AccountSID: testAccountSID, AuthToken: "auth-token-value", From: "YABIDI", BaseURL: srv.URL + "/"}
	if err := tw.SendSMS(context.Background(), testPhone, CodeSMS("654321")); err != nil {
		t.Fatal(err)
	}
	if stub.user != testAccountSID || stub.pass != "auth-token-value" {
		t.Fatalf("API anahtarı yoksa hesap SID'i ve Auth Token: %q", stub.user)
	}
	if stub.form.Get("From") != "YABIDI" || stub.form.Has("MessagingServiceSid") {
		t.Fatalf("form: %v", stub.form)
	}
}

func TestTwilioErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		code   int
	}{
		{"geçersiz numara", http.StatusBadRequest,
			`{"code":21211,"message":"The 'To' number ` + testPhone + ` is not a valid phone number.","more_info":"https://www.twilio.com/docs/errors/21211","status":400}`, 21211},
		{"kimlik", http.StatusUnauthorized, `{"code":20003,"message":"Authenticate","status":401}`, 20003},
		{"bölge kapalı", http.StatusBadRequest, `{"code":21408,"message":"Permission to send an SMS has not been enabled for the region indicated by the 'To' number: ` + testPhone + `","status":400}`, 21408},
		{"JSON olmayan", http.StatusServiceUnavailable, `<html>bakımda</html>`, 0},
	}
	for _, c := range cases {
		var stub twilioStub
		srv := stub.server(t, c.status, c.body)
		tw := &Twilio{AccountSID: testAccountSID, APIKeySID: testKeySID, APIKeySecret: "key-secret-value",
			MessagingServiceSID: testServiceSID, BaseURL: srv.URL}
		err := tw.SendSMS(context.Background(), testPhone, CodeSMS("123456"))
		var te *TwilioError
		if !errors.As(err, &te) || te.Status != c.status || te.Code != c.code {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		// Twilio'nun metni numarayı içerebilir: hataya ne metin ne numara ne kod ne sır girer.
		for _, leak := range []string{testPhone, "5321234567", "123456", "key-secret-value", "not a valid", "Permission"} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: hata %q sızdırıyor: %v", c.name, leak, err)
			}
		}
	}

	// Bağlantı hatası: adres (hesap SID'i) hataya girmez.
	var stub twilioStub
	srv := stub.server(t, http.StatusCreated, `{}`)
	srv.Close()
	tw := &Twilio{AccountSID: testAccountSID, AuthToken: "auth-token-value", From: "YABIDI", BaseURL: srv.URL}
	err := tw.SendSMS(context.Background(), testPhone, CodeSMS("123456"))
	if err == nil || strings.Contains(err.Error(), testAccountSID) || strings.Contains(err.Error(), testPhone) {
		t.Fatalf("bağlantı hatası: %v", err)
	}
}

func TestCodeSMSShortAndLinkFree(t *testing.T) {
	text := CodeSMS("123456")
	if n := utf8.RuneCountInString(text); n > 70 {
		t.Fatalf("UCS-2'de tek parça (70) olmalı: %d karakter", n)
	}
	for _, link := range []string{"http", "www", ".com", "://"} {
		if strings.Contains(strings.ToLower(text), link) {
			t.Fatalf("SMS bağlantı içermemeli (%q): %s", link, text)
		}
	}
}

func TestMask(t *testing.T) {
	cases := map[string]string{
		"ayse@ornek.com": "a***@ornek.com",
		"a@ornek.com":    "a***@ornek.com",
		"@ornek.com":     "***@ornek.com",
		"+905321234567":  "+90********67",
		"+12345678":      "+12****78",
		"+1234":          "***",
		"":               "***",
	}
	for in, want := range cases {
		if got := Mask(in); got != want {
			t.Errorf("Mask(%q) = %q, beklenen %q", in, got, want)
		}
	}
}
