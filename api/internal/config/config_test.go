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
	for _, e := range []string{"staging", "production"} {
		m["APP_ENV"] = e
		if _, err := Load(env(m)); err == nil {
			t.Fatalf("%s'da yer tutucu reddedilmeli", e)
		}
	}
}

func TestDevTokenIgnoredOutsideDev(t *testing.T) {
	for _, e := range []string{"staging", "production"} {
		m := base()
		m["APP_ENV"] = e
		m["DEV_TOKEN"] = strings.Repeat("d", 20)
		c, err := Load(env(m))
		if err != nil {
			t.Fatal(err)
		}
		if c.DevTokenEnabled() || c.DevToken != "" || c.IsDev() {
			t.Fatalf("%s'da dev token kapalı olmalı", e)
		}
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
	m["APP_ENV"] = "production"
	m["JWT_SECRET"] = strings.Repeat("p", 40)
	c, err = Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	warned := strings.Join(c.Warnings, "\n")
	for _, want := range []string{"RESEND_API_KEY", "APNS"} {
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

func TestEnvNames(t *testing.T) {
	for _, e := range []string{"dev", "staging", "production"} {
		m := base()
		m["APP_ENV"] = e
		m["JWT_SECRET"] = strings.Repeat("e", 40)
		c, err := Load(env(m))
		if err != nil {
			t.Fatalf("%s kabul edilmeli: %v", e, err)
		}
		if c.IsDev() != (e == "dev") || c.IsStaging() != (e == "staging") || c.IsProduction() != (e == "production") {
			t.Fatalf("%s: dev=%t staging=%t production=%t", e, c.IsDev(), c.IsStaging(), c.IsProduction())
		}
	}
	m := base()
	delete(m, "APP_ENV")
	if c, err := Load(env(m)); err != nil || !c.IsDev() {
		t.Fatalf("APP_ENV boşsa dev: %v %q", err, c.Env)
	}
	for _, bad := range []string{"prod", "test", "Production", "stage", "live"} {
		m := base()
		m["APP_ENV"] = bad
		_, err := Load(env(m))
		if err == nil || !strings.Contains(err.Error(), "APP_ENV dev, staging ya da production olmalı") {
			t.Fatalf("%q reddedilmeli: %v", bad, err)
		}
		if bad == "prod" && !strings.Contains(err.Error(), `"prod" yerine "production"`) {
			t.Fatalf("prod için ipucu bekleniyordu: %v", err)
		}
	}
}

// staging production gibi davranır: yer tutucu sır yok, dev token yok, uyarılar aynı.
func TestStagingLikeProduction(t *testing.T) {
	m := base()
	m["APP_ENV"] = "staging"
	m["JWT_SECRET"] = strings.Repeat("t", 40)
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if c.IsDev() || c.DevTokenEnabled() || c.OTPTestMode() {
		t.Fatalf("staging dev gibi davranmamalı: %+v", c)
	}
	warned := strings.Join(c.Warnings, "\n")
	for _, want := range []string{"RESEND_API_KEY", "APNS"} {
		if !strings.Contains(warned, want) {
			t.Fatalf("staging uyarısı %q yok: %s", want, warned)
		}
	}
	if s := c.String(); !strings.Contains(s, "env=staging") || !strings.Contains(s, "mail=off") || !strings.Contains(s, "sms=off") ||
		!strings.Contains(s, "otpTest=false") {
		t.Fatalf("staging özeti: %s", s)
	}
}

func TestOTPTestCode(t *testing.T) {
	const code = "246810"
	load := func(appEnv, otp string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		m["JWT_SECRET"] = strings.Repeat("o", 40)
		m["OTP_TEST_CODE"] = otp
		return Load(env(m))
	}

	// staging: açılır, uyarır; özette ve uyarıda kod yok.
	c, err := load("staging", " "+code+" ")
	if err != nil {
		t.Fatal(err)
	}
	if !c.OTPTestMode() || c.OTPTestCode != code {
		t.Fatalf("staging'de test kodu açık olmalı: %q %t", c.OTPTestCode, c.OTPTestMode())
	}
	warned := strings.Join(c.Warnings, "\n")
	if !strings.Contains(warned, "OTP_TEST_CODE açık") || strings.Contains(warned, code) {
		t.Fatalf("uyarı olmalı, kod yazılmamalı: %s", warned)
	}
	// Kod gönderilmediği için sağlayıcı eksikliği uyarılmaz.
	if strings.Contains(warned, "RESEND_API_KEY") || strings.Contains(warned, "SMS sağlayıcısı") {
		t.Fatalf("test kipinde e-posta/SMS uyarısı gereksiz: %s", warned)
	}
	if s := c.String(); strings.Contains(s, code) || !strings.Contains(s, "otpTest=true") ||
		!strings.Contains(s, "mail=test") || !strings.Contains(s, "sms=test") {
		t.Fatalf("özet: %s", s)
	}

	// production: sunucu açılmaz.
	if _, err := load("production", code); err == nil || !strings.Contains(err.Error(), "OTP_TEST_CODE APP_ENV=production iken kullanılamaz") {
		t.Fatalf("production'da OTP_TEST_CODE reddedilmeli: %v", err)
	}
	// Geçersiz ortamda da kabul edilmez.
	if _, err := load("prod", code); err == nil || !strings.Contains(err.Error(), "OTP_TEST_CODE") {
		t.Fatalf("prod'da da reddedilmeli: %v", err)
	}

	// dev: yok sayılır (kodlar zaten günlüğe yazılır), davranış değişmez.
	c, err = load("dev", code)
	if err != nil {
		t.Fatal(err)
	}
	if c.OTPTestMode() || c.OTPTestCode != "" || !strings.Contains(strings.Join(c.Warnings, "\n"), "OTP_TEST_CODE yalnızca APP_ENV=staging") {
		t.Fatalf("dev'de yok sayılmalı: %q %v", c.OTPTestCode, c.Warnings)
	}
	if s := c.String(); !strings.Contains(s, "mail=dev-log") || !strings.Contains(s, "sms=dev-log") {
		t.Fatalf("dev özeti değişmemeli: %s", s)
	}

	// Biçim: tam 6 rakam.
	for _, bad := range []string{"12345", "1234567", "abcdef", "12345a", "12 345", "١٢٣٤٥٦", "+12345"} {
		if _, err := load("staging", bad); err == nil || !strings.Contains(err.Error(), "tam 6 rakam") {
			t.Errorf("%q reddedilmeli: %v", bad, err)
		}
	}
	for _, ok := range []string{"000000", "123456", "999999"} {
		if c, err := load("staging", ok); err != nil || c.OTPTestCode != ok {
			t.Errorf("%q kabul edilmeli: %v", ok, err)
		}
	}
}

func TestTwilio(t *testing.T) {
	var (
		account = "AC" + strings.Repeat("0", 32)
		key     = "SK" + strings.Repeat("1", 32)
		service = "MG" + strings.Repeat("2", 32)
	)
	load := func(extra map[string]string) (Config, error) {
		m := base()
		m["APP_ENV"] = "production"
		m["JWT_SECRET"] = strings.Repeat("w", 40)
		for k, v := range extra {
			m[k] = v
		}
		return Load(env(m))
	}

	// Tercih edilen: API anahtarı + Messaging Service.
	c, err := load(map[string]string{"TWILIO_ACCOUNT_SID": account, "TWILIO_API_KEY_SID": key,
		"TWILIO_API_KEY_SECRET": "key-secret-value", "TWILIO_MESSAGING_SERVICE_SID": service})
	if err != nil {
		t.Fatal(err)
	}
	s := c.String()
	if !c.SMSEnabled() || !strings.Contains(s, "sms=twilio") || strings.Contains(s, "key-secret-value") {
		t.Fatalf("twilio: %t %s", c.SMSEnabled(), s)
	}
	if strings.Contains(strings.Join(c.Warnings, "\n"), "SMS sağlayıcısı") {
		t.Fatalf("sağlayıcı varken uyarı olmamalı: %v", c.Warnings)
	}

	// Yedek: hesap SID'i + Auth Token ve From.
	for _, from := range []string{"YABIDI", "yabidi 2", "+905321234567"} {
		c, err = load(map[string]string{"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": from})
		if err != nil || !c.SMSEnabled() || c.TwilioFrom != from || strings.Contains(c.String(), "auth-token-value") {
			t.Fatalf("From %q: %v", from, err)
		}
	}

	// İkisi birden verilirse tercih edilen kullanılır, diğeri için uyarılır.
	c, err = load(map[string]string{"TWILIO_ACCOUNT_SID": account, "TWILIO_API_KEY_SID": key, "TWILIO_API_KEY_SECRET": "key-secret-value",
		"TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_MESSAGING_SERVICE_SID": service, "TWILIO_FROM": "YABIDI"})
	warned := strings.Join(c.Warnings, "\n")
	if err != nil || !strings.Contains(warned, "TWILIO_AUTH_TOKEN kullanılmıyor") || !strings.Contains(warned, "TWILIO_FROM yok sayıldı") {
		t.Fatalf("uyarılar: %v %s", err, warned)
	}

	// Eksik ya da bozuk ayarla sunucu açılmaz.
	bad := map[string]map[string]string{
		"yalnızca hesap":         {"TWILIO_ACCOUNT_SID": account},
		"hesap yok":              {"TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABIDI"},
		"anahtar sırrı yok":      {"TWILIO_ACCOUNT_SID": account, "TWILIO_API_KEY_SID": key, "TWILIO_FROM": "YABIDI"},
		"anahtar SID'i yok":      {"TWILIO_ACCOUNT_SID": account, "TWILIO_API_KEY_SECRET": "key-secret-value", "TWILIO_FROM": "YABIDI"},
		"gönderen yok":           {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value"},
		"hesap yerine anahtar":   {"TWILIO_ACCOUNT_SID": key, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABIDI"},
		"kısa hesap":             {"TWILIO_ACCOUNT_SID": "AC123", "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABIDI"},
		"bozuk servis":           {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_MESSAGING_SERVICE_SID": "MGxyz"},
		"uzun ad":                {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABIDI FINANS"},
		"yalnızca rakam":         {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "12345"},
		"özel karakter":          {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YAB!DI"},
		"Türkçe harf":            {"TWILIO_ACCOUNT_SID": account, "TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABİDİ"},
		"yalnızca sır (yarım)":   {"TWILIO_API_KEY_SECRET": "key-secret-value"},
		"yalnızca gönderen":      {"TWILIO_FROM": "YABIDI"},
		"yalnızca servis":        {"TWILIO_MESSAGING_SERVICE_SID": service},
		"yalnızca anahtar SID'i": {"TWILIO_API_KEY_SID": key},
	}
	for name, extra := range bad {
		if _, err := load(extra); err == nil || !strings.Contains(err.Error(), "TWILIO") {
			t.Errorf("%s: hata bekleniyordu: %v", name, err)
		}
	}

	// Test sunucusunda sabit kod açıksa Twilio ayarlı olsa da SMS gitmez.
	c, err = load(map[string]string{"APP_ENV": "staging", "OTP_TEST_CODE": "246810", "TWILIO_ACCOUNT_SID": account,
		"TWILIO_AUTH_TOKEN": "auth-token-value", "TWILIO_FROM": "YABIDI"})
	if err != nil || !c.SMSEnabled() || !c.OTPTestMode() || !strings.Contains(c.String(), "sms=test") {
		t.Fatalf("test kipi kazanır: %v %s", err, c.String())
	}
}

func TestRequirePhoneVerification(t *testing.T) {
	load := func(appEnv, value string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		m["JWT_SECRET"] = strings.Repeat("r", 40)
		m["REQUIRE_PHONE_VERIFICATION"] = value
		return Load(env(m))
	}
	// v1: her ortamda varsayılan kapalı; SMS sağlayıcısı yokluğu uyarılmaz.
	for _, e := range []string{"dev", "staging", "production"} {
		c, err := load(e, "")
		if err != nil || c.RequirePhoneVerification || !strings.Contains(c.String(), "requirePhone=false") {
			t.Fatalf("%s: varsayılan kapalı olmalı: %v %s", e, err, c.String())
		}
		if strings.Contains(strings.Join(c.Warnings, "\n"), "SMS") {
			t.Fatalf("%s: telefon isteğe bağlıyken SMS uyarısı gereksiz: %v", e, c.Warnings)
		}
	}
	c, err := load("production", "true")
	if err != nil || !c.RequirePhoneVerification || !strings.Contains(c.String(), "requirePhone=true") {
		t.Fatalf("açık: %v %s", err, c.String())
	}
	if !strings.Contains(strings.Join(c.Warnings, "\n"), "SMS sağlayıcısı yok") {
		t.Fatalf("zorunluyken SMS sağlayıcısı yokluğu uyarılmalı: %v", c.Warnings)
	}
	// Test sunucusunda sabit kod varken SMS gerekmez.
	m := base()
	m["APP_ENV"], m["JWT_SECRET"], m["REQUIRE_PHONE_VERIFICATION"], m["OTP_TEST_CODE"] = "staging", strings.Repeat("r", 40), "1", "246810"
	if c, err := Load(env(m)); err != nil || !c.RequirePhoneVerification || strings.Contains(strings.Join(c.Warnings, "\n"), "SMS sağlayıcısı") {
		t.Fatalf("test kipi: %v %v", err, c.Warnings)
	}
	for _, bad := range []string{"evet", "yes", "2"} {
		if _, err := load("production", bad); err == nil || !strings.Contains(err.Error(), "REQUIRE_PHONE_VERIFICATION") {
			t.Errorf("%q reddedilmeli: %v", bad, err)
		}
	}
}

func TestTrustedProxies(t *testing.T) {
	m := base()
	c, err := Load(env(m))
	if err != nil || len(c.TrustedProxies) != 0 {
		t.Fatalf("varsayılan boş olmalı: %v %v", err, c.TrustedProxies)
	}
	m["TRUSTED_PROXIES"] = " 172.30.0.7/24, ,10.0.0.5, fd00::/8 "
	c, err = Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range c.TrustedProxies {
		got = append(got, p.String())
	}
	if strings.Join(got, ",") != "172.30.0.0/24,10.0.0.5/32,fd00::/8" {
		t.Fatalf("vekiller: %v", got)
	}
	if s := c.String(); !strings.Contains(s, "trustedProxies=3") {
		t.Fatalf("özet: %s", s)
	}
	for _, bad := range []string{"vekil", "172.30.0.0/33", "0.0.0.0/0", "::/0", "172.30.0.1:80"} {
		m := base()
		m["TRUSTED_PROXIES"] = bad
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "TRUSTED_PROXIES") {
			t.Errorf("%q reddedilmeli: %v", bad, err)
		}
	}
}

func TestFreeAIMessagesPerMonth(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if c.FreeAIMessagesPerMonth != DefaultFreeAIMessagesPerMonth || !strings.Contains(c.String(), "freeAIMessages=10") {
		t.Fatalf("varsayılan: %d %s", c.FreeAIMessagesPerMonth, c.String())
	}
	for value, want := range map[string]int{"25": 25, "0": 0, " 3 ": 3} {
		m := base()
		m["FREE_AI_MESSAGES_PER_MONTH"] = value
		c, err := Load(env(m))
		if err != nil || c.FreeAIMessagesPerMonth != want {
			t.Fatalf("%q: %d %v", value, c.FreeAIMessagesPerMonth, err)
		}
	}
	for _, bad := range []string{"-1", "on", "2.5"} {
		m := base()
		m["FREE_AI_MESSAGES_PER_MONTH"] = bad
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "FREE_AI_MESSAGES_PER_MONTH") {
			t.Fatalf("%q reddedilmeli: %v", bad, err)
		}
	}
}
