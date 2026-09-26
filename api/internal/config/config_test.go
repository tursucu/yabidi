package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func base() map[string]string {
	return map[string]string{
		"APP_ENV":    "dev",
		"MONGO_URI":  "mongodb://mongo:27017/yabidi",
		"JWT_SECRET": strings.Repeat("s", 40),
	}
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.MongoDatabase != "yabidi" || c.ChatModel != "claude-sonnet-5" {
		t.Fatalf("varsayılanlar yanlış: %+v", c)
	}
	if c.AIEnabled() {
		t.Fatal("anahtar yokken AI açık olmamalı")
	}
	if c.ChatEffort != "low" {
		t.Fatalf("effort: %q", c.ChatEffort)
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	m := base()
	m["JWT_SECRET"] = "short"
	if _, err := Load(env(m)); err == nil {
		t.Fatal("kısa JWT_SECRET reddedilmeli")
	}
}

func TestPlaceholderSecretOnlyInDev(t *testing.T) {
	m := base()
	m["JWT_SECRET"] = PlaceholderJWTSecret
	c, err := Load(env(m))
	if err != nil {
		t.Fatalf("dev'de yer tutucu uyarıyla kabul edilmeli: %v", err)
	}
	if len(c.Warnings) == 0 {
		t.Fatal("uyarı bekleniyordu")
	}
	m["APP_ENV"] = "prod"
	if _, err := Load(env(m)); err == nil {
		t.Fatal("prod'da yer tutucu reddedilmeli")
	}
}

func TestDevTokenIgnoredOutsideDev(t *testing.T) {
	m := base()
	m["APP_ENV"] = "prod"
	m["DEV_TOKEN"] = strings.Repeat("d", 20)
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if c.DevTokenEnabled() || c.DevToken != "" {
		t.Fatal("prod'da dev token kapalı olmalı")
	}
}

func TestGoogleClientIDs(t *testing.T) {
	m := base()
	m["GOOGLE_CLIENT_IDS"] = " a.apps.googleusercontent.com, ,b.apps.googleusercontent.com "
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.GoogleClientIDs) != 2 || c.GoogleClientIDs[1] != "b.apps.googleusercontent.com" {
		t.Fatalf("client id listesi: %v", c.GoogleClientIDs)
	}
}

func TestStringHidesSecrets(t *testing.T) {
	m := base()
	m["ANTHROPIC_API_KEY"] = "sk-ant-secret-value"
	m["RESEND_API_KEY"] = "re_secret_value"
	m["APNS_KEY_ID"], m["APNS_TEAM_ID"], m["APNS_KEY_FILE"] = "KEY1234567", "TEAM123456", "/run/secrets/AuthKey.p8"
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	s := c.String()
	if strings.Contains(s, "sk-ant") || strings.Contains(s, string(c.JWTSecret)) || strings.Contains(s, "re_secret") ||
		strings.Contains(s, "AuthKey") {
		t.Fatalf("String sır sızdırıyor: %s", s)
	}
	if !strings.Contains(s, "mail=resend") || !strings.Contains(s, "apns=apns") || !strings.Contains(s, "reminders=5m0s") {
		t.Fatalf("özet: %s", s)
	}
}

func TestNotificationDefaults(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if c.MailFrom != "yabidi <notify@yabidi.com>" || c.APNSTopic != "com.yabidi.app" || c.ReminderInterval != 5*time.Minute ||
		c.MailEnabled() || c.APNSEnabled() {
		t.Fatalf("varsayılanlar: %+v", c)
	}
	if s := c.String(); !strings.Contains(s, "mail=dev-log") || !strings.Contains(s, "sms=dev-log") || !strings.Contains(s, "apns=dev-log") {
		t.Fatalf("dev özeti: %s", s)
	}
	m := base()
	m["APP_ENV"] = "test"
	if c, err := Load(env(m)); err != nil || c.ReminderInterval != 0 || !strings.Contains(c.String(), "reminders=off") {
		t.Fatalf("testte hatırlatma döngüsü kapalı olmalı: %v %v", err, c.ReminderInterval)
	}
	m = base()
	m["APP_ENV"] = "prod"
	m["JWT_SECRET"] = strings.Repeat("p", 40)
	c, err = Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	warned := strings.Join(c.Warnings, "\n")
	for _, want := range []string{"RESEND_API_KEY", "SMS", "APNS"} {
		if !strings.Contains(warned, want) {
			t.Fatalf("prod uyarısı %q yok: %s", want, warned)
		}
	}
	if s := c.String(); !strings.Contains(s, "mail=off") || !strings.Contains(s, "sms=off") || !strings.Contains(s, "apns=off") {
		t.Fatalf("prod özeti: %s", s)
	}
}

func TestNotificationConfigErrors(t *testing.T) {
	cases := map[string]map[string]string{
		"eksik APNS":        {"APNS_KEY_ID": "KEY1234567"},
		"iki APNS":          {"APNS_KEY_ID": "KEY1234567", "APNS_TEAM_ID": "TEAM123456"},
		"bozuk aralık":      {"REMINDER_INTERVAL": "beş dakika"},
		"eksi aralık":       {"REMINDER_INTERVAL": "-5m"},
		"çok kısa aralık":   {"REMINDER_INTERVAL": "10s"},
		"bozuk gönderen":    {"MAIL_FROM": "yabidi notify"},
		"açılı parantezsiz": {"MAIL_FROM": "<>"},
	}
	for name, extra := range cases {
		m := base()
		for k, v := range extra {
			m[k] = v
		}
		if _, err := Load(env(m)); err == nil {
			t.Errorf("%s: hata bekleniyordu", name)
		}
	}
	m := base()
	m["REMINDER_INTERVAL"] = "0"
	m["MAIL_FROM"] = "yabidi <test@yabidi.com>"
	c, err := Load(env(m))
	if err != nil || c.ReminderInterval != 0 || c.MailFrom != "yabidi <test@yabidi.com>" {
		t.Fatalf("0 döngüyü kapatır: %v %+v", err, c)
	}
}
