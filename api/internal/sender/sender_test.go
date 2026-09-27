package sender

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"html/template"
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
	// Uygulama ikonu gömülü gider: HTML cid ile gösterir, içerik Base64 PNG.
	if len(got.Attachments) != 1 {
		t.Fatalf("ekler: %+v", got.Attachments)
	}
	a := got.Attachments[0]
	png, err := base64.StdEncoding.DecodeString(a.Content)
	if err != nil || !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) || a.ContentID != IconContentID ||
		a.ContentType != "image/png" || a.Filename != "yabidi.png" || !strings.Contains(got.HTML, `src="cid:yabidi-icon"`) {
		t.Fatalf("ikon eki: %s %s %s %v", a.Filename, a.ContentType, a.ContentID, err)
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
		strings.Contains(got.Text, "giriş kodun") || !strings.Contains(got.HTML, "E-posta adresini doğrula") || len(got.Attachments) != 1 {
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

// Türkçe konu ve düz metin bugünküyle bayt bayt aynı: testdata/turkish-email.json
// eski sunucunun (i18n öncesi) CodeEmail ve EmailChangeEmail çıktısıdır. HTML
// tasarımla değişti; onu TestEmailHTMLGolden korur.
func TestTurkishEmailUnchanged(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "turkish-email.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden map[string][2]string
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	m := mustEmail(t)(CodeEmail("123456", i18n.TR))
	if got := [2]string{m.Subject, m.Text}; got != golden["code"] {
		t.Errorf("giriş kodu:\n%q\nbeklenen\n%q", got, golden["code"])
	}
	m = mustEmail(t)(EmailChangeEmail("654321", i18n.TR))
	if got := [2]string{m.Subject, m.Text}; got != golden["change"] {
		t.Errorf("e-posta değişikliği:\n%q\nbeklenen\n%q", got, golden["change"])
	}
}

func mustEmail(t *testing.T) func(Message, error) Message {
	return func(m Message, err error) Message {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
}

func TestEmailLanguages(t *testing.T) {
	must := mustEmail(t)
	for _, c := range []struct {
		lang                          i18n.Lang
		subject, greeting, line, html string
	}{
		{i18n.EN, "Your yabidi sign-in code: 123456", "Hi,", "Your yabidi sign-in code: 123456", `<html lang="en" `},
		{"", "Your yabidi sign-in code: 123456", "Hi,", "Your yabidi sign-in code: 123456", `<html lang="en" `},
		{i18n.FR, "Votre code de connexion yabidi\u00a0: 123456", "Bonjour,", "Votre code de connexion yabidi\u00a0: 123456", `<html lang="fr" `},
		{i18n.FRCA, "Votre code de connexion yabidi\u00a0: 123456", "Bonjour,", "Votre code de connexion yabidi\u00a0: 123456", `<html lang="fr-CA" `},
	} {
		m := must(CodeEmail("123456", c.lang))
		if m.Subject != c.subject || !strings.HasPrefix(m.Text, c.greeting+"\n\n"+c.line+"\n\n") || !strings.Contains(m.HTML, c.html) ||
			!strings.Contains(m.HTML, ">123456<") || strings.Contains(m.Text, "Merhaba") {
			t.Errorf("%q: %q\n%q\n%q", c.lang, m.Subject, m.Text, m.HTML)
		}
	}
	// İngilizce metin: süre ve yok sayma satırları; HTML'de kaçışlı.
	m := must(CodeEmail("123456", i18n.EN))
	if !strings.Contains(m.Text, "This code expires in 10 minutes.") || !strings.HasSuffix(m.Text, "you can ignore this email.\n") ||
		!strings.Contains(m.HTML, "If you didn’t ask for this code") {
		t.Errorf("İngilizce: %q", m.Text)
	}
	// Kanada Fransızcası "courriel" der; Fransa "e-mail".
	if fr := must(CodeEmail("1", i18n.FR)); !strings.Contains(fr.Text, "ignorer cet e-mail.") {
		t.Errorf("fr: %q", fr.Text)
	}
	if frCA := must(CodeEmail("1", i18n.FRCA)); !strings.Contains(frCA.Text, "ignorer ce courriel.") ||
		!strings.Contains(frCA.HTML, "Vous recevez ce courriel") {
		t.Errorf("fr-CA: %q", frCA.Text)
	}
	m = must(EmailChangeEmail("654321", i18n.EN))
	if m.Subject != "Your yabidi verification code: 654321" || !strings.Contains(m.Text, "Your code to add this address to your yabidi account: 654321") ||
		!strings.Contains(m.Text, "Your address won’t be added to any account.") || !strings.Contains(m.HTML, `<html lang="en" `) {
		t.Errorf("değişiklik (en): %q %q", m.Subject, m.Text)
	}
	if m := must(EmailChangeEmail("654321", i18n.FRCA)); m.Subject != "Votre code de vérification yabidi\u00a0: 654321" ||
		!strings.Contains(m.HTML, "Confirmez votre adresse courriel") {
		t.Errorf("değişiklik (fr-CA): %q", m.Subject)
	}
}

// Tasarımın her dilde tamam olduğunu denetler: başlık, ikon, koyu tema,
// Outlook yorumları, dile göre site bağlantıları, önizleme metni; kaçış
// hatası (ZgotmplZ) ve İngilizceye düşmüş metin yok.
func TestEmailHTML(t *testing.T) {
	must := mustEmail(t)
	for _, c := range []struct {
		lang                       i18n.Lang
		code, change, site, footer string
	}{
		{i18n.TR, "Giriş kodun", "E-posta adresini doğrula", "https://yabidi.com/tr/privacy", "Yapay zeka destekli kişisel finans yöneticin"},
		{i18n.EN, "Your sign-in code", "Confirm your email address", "https://yabidi.com/privacy", "Your AI-powered personal finance manager"},
		{i18n.FR, "Votre code de connexion", "Confirmez votre adresse e-mail", "https://yabidi.com/privacy", "propulsé par l’IA"},
		{i18n.FRCA, "Votre code de connexion", "Confirmez votre adresse courriel", "https://yabidi.com/privacy", "propulsé par l’IA"},
	} {
		for kind, m := range map[string]Message{
			c.code:   must(CodeEmail("482913", c.lang)),
			c.change: must(EmailChangeEmail("482913", c.lang)),
		} {
			h := m.HTML
			for _, want := range []string{
				"<h1 ", ">" + kind + "</h1>", ">482913</div>", `src="cid:yabidi-icon"`, "prefers-color-scheme: dark",
				"<!--[if mso]>", c.site, strings.Replace(c.site, "privacy", "support", 1), c.footer, "<title>" + template.HTMLEscapeString(m.Subject) + "</title>",
			} {
				if !strings.Contains(h, want) {
					t.Errorf("%s/%q: HTML'de %q yok", c.lang, kind, want)
				}
			}
			if strings.Contains(h, "ZgotmplZ") || strings.Contains(h, "{{") || strings.Count(h, ">482913<") != 1 {
				t.Errorf("%s/%q: bozuk HTML", c.lang, kind)
			}
			if c.lang != i18n.EN && strings.Contains(h, "You’re getting this email") {
				t.Errorf("%s/%q: künye İngilizceye düştü", c.lang, kind)
			}
			if len(m.Inline) != 1 || m.Inline[0].ContentID != IconContentID || len(m.Inline[0].Data) < 1000 {
				t.Errorf("%s/%q: ikon: %+v", c.lang, kind, len(m.Inline))
			}
		}
	}
}

var updateGolden = flag.Bool("update", false, "testdata/email-*.html dosyalarını yeniden yaz")

// Şablonun çıktısını dosyada tutar: tasarım değişikliği farkta görünür.
// Yenilemek için: go test ./internal/sender -run TestEmailHTMLGolden -update
func TestEmailHTMLGolden(t *testing.T) {
	must := mustEmail(t)
	for name, m := range map[string]Message{
		"email-code-tr.html":   must(CodeEmail("482913", i18n.TR)),
		"email-change-en.html": must(EmailChangeEmail("482913", i18n.EN)),
	} {
		path := filepath.Join("testdata", name)
		if *updateGolden {
			if err := os.WriteFile(path, []byte(m.HTML), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if m.HTML != string(want) {
			t.Errorf("%s değişti; bilerek değiştiyse -update ile yenile", name)
		}
	}
}
