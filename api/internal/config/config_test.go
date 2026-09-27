package config

import (
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/review"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// strongSecret yalnızca testte kullanılan, rastgele görünen bir JWT_SECRET
// (WeakSecret'tan geçer). Gerçek sırlar ~/yabidi-secrets'ta durur.
const strongSecret = "unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa"

// testEncryptionKey yalnızca testte kullanılan TOKEN_ENCRYPTION_KEY: 0..31 baytlarının base64'ü.
const testEncryptionKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func TestSIWASettings(t *testing.T) {
	load := func(appEnv string, extra map[string]string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		for k, v := range extra {
			m[k] = v
		}
		return Load(env(m))
	}
	full := map[string]string{"APPLE_SIWA_KEY_ID": "7GR42Z63K6", "APPLE_SIWA_KEY_FILE": "/run/secrets/AuthKey_7GR42Z63K6.p8",
		"APPLE_SIWA_TEAM_ID": "8FX2KQ33T6", "TOKEN_ENCRYPTION_KEY": testEncryptionKey}
	c, err := load("production", full)
	if err != nil {
		t.Fatal(err)
	}
	if !c.SIWAEnabled() || c.AppleSIWATeamID != "8FX2KQ33T6" || c.AppleAuthURL != "https://appleid.apple.com" ||
		len(c.TokenEncryptionKey) != 32 || c.TokenEncryptionKey[31] != 31 {
		t.Fatalf("ayarlar: %+v", c)
	}
	if s := c.String(); !strings.Contains(s, "siwa=true") || strings.Contains(s, testEncryptionKey) {
		t.Fatalf("özet: %s", s)
	}
	// Ekip kimliği boşsa APNS_TEAM_ID kullanılır (aynı .p8 iki işi de görür).
	noTeam := map[string]string{"APNS_KEY_ID": "7GR42Z63K6", "APNS_TEAM_ID": "8FX2KQ33T6", "APNS_KEY_FILE": "/run/secrets/AuthKey_7GR42Z63K6.p8"}
	for k, v := range full {
		if k != "APPLE_SIWA_TEAM_ID" {
			noTeam[k] = v
		}
	}
	if c, err := load("production", noTeam); err != nil || c.AppleSIWATeamID != "8FX2KQ33T6" {
		t.Fatalf("APNS_TEAM_ID'ye düşmeli: %v %q", err, c.AppleSIWATeamID)
	}
	// dev: şifreleme anahtarı yoksa JWT_SECRET'tan türetilir (uyarıyla); canlıda zorunludur.
	devNoKey := map[string]string{"APPLE_SIWA_KEY_ID": "7GR42Z63K6", "APPLE_SIWA_KEY_FILE": "/tmp/k.p8", "APPLE_SIWA_TEAM_ID": "8FX2KQ33T6"}
	if c, err := load("dev", devNoKey); err != nil || len(c.TokenEncryptionKey) != 32 || !strings.Contains(strings.Join(c.Warnings, "\n"), "TOKEN_ENCRYPTION_KEY") {
		t.Fatalf("dev'de türetilmeli: %v %v", err, c.Warnings)
	}
	bad := map[string]map[string]string{
		"yalnızca anahtar kimliği": {"APPLE_SIWA_KEY_ID": "7GR42Z63K6", "TOKEN_ENCRYPTION_KEY": testEncryptionKey},
		"yalnızca dosya":           {"APPLE_SIWA_KEY_FILE": "/run/secrets/k.p8", "TOKEN_ENCRYPTION_KEY": testEncryptionKey},
		"şifreleme anahtarı yok":   devNoKey,
		"kısa anahtar kimliği":     {"APPLE_SIWA_KEY_ID": "7GR42", "APPLE_SIWA_KEY_FILE": "/k.p8", "APPLE_SIWA_TEAM_ID": "8FX2KQ33T6", "TOKEN_ENCRYPTION_KEY": testEncryptionKey},
		"ekip kimliği yok":         {"APPLE_SIWA_KEY_ID": "7GR42Z63K6", "APPLE_SIWA_KEY_FILE": "/k.p8", "TOKEN_ENCRYPTION_KEY": testEncryptionKey},
		"http kimlik sunucusu":     {"APPLE_SIWA_KEY_ID": "7GR42Z63K6", "APPLE_SIWA_KEY_FILE": "/k.p8", "APPLE_SIWA_TEAM_ID": "8FX2KQ33T6", "TOKEN_ENCRYPTION_KEY": testEncryptionKey, "APPLE_AUTH_URL": "http://appleid.apple.com"},
		"kısa şifreleme anahtarı":  {"TOKEN_ENCRYPTION_KEY": "AAECAwQFBgc="},
		"zayıf şifreleme anahtarı": {"TOKEN_ENCRYPTION_KEY": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="},
	}
	for name, extra := range bad {
		if _, err := load("production", extra); err == nil || !(strings.Contains(err.Error(), "APPLE_") || strings.Contains(err.Error(), "TOKEN_ENCRYPTION_KEY")) {
			t.Errorf("%s: reddedilmeli: %v", name, err)
		}
	}
	// Canlıda kapalıysa yüksek sesli uyarı; dev'de sessiz.
	if c, err := load("production", nil); err != nil || !strings.Contains(strings.Join(c.Alerts, "\n"), "APPLE_SIWA_KEY_ID") {
		t.Fatalf("canlı uyarısı bekleniyordu: %v %v", err, c.Alerts)
	}
	if c, err := load("dev", nil); err != nil || strings.Contains(strings.Join(c.Warnings, "\n"), "APPLE_SIWA") {
		t.Fatalf("dev'de uyarı olmamalı: %v %v", err, c.Warnings)
	}
}

func base() map[string]string {
	return map[string]string{
		"APP_ENV":    "dev",
		"MONGO_URI":  "mongodb://mongo:27017/yabidi",
		"JWT_SECRET": strongSecret,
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
	if s := c.String(); !strings.Contains(s, "mail=dev-log") || !strings.Contains(s, "apns=dev-log") {
		t.Fatalf("dev özeti: %s", s)
	}
	m := base()
	m["APP_ENV"] = "production"
	m["JWT_SECRET"] = strongSecret
	c, err = Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	// Canlıda eksik Resend ve APNs yüksek sesli uyarıdır (Alerts), sıradan uyarı değil.
	alerted := strings.Join(c.Alerts, "\n")
	for _, want := range []string{"RESEND_API_KEY", "APNS"} {
		if !strings.Contains(alerted, want) {
			t.Fatalf("prod uyarısı %q yok: %s", want, alerted)
		}
	}
	if s := c.String(); !strings.Contains(s, "mail=off") || !strings.Contains(s, "apns=off") {
		t.Fatalf("prod özeti: %s", s)
	}
}

// production'da hizmeti bozan her eksik ayar Alerts'e düşer; dolu ayarda uyarı yok.
func TestProductionAlerts(t *testing.T) {
	m := base()
	m["APP_ENV"] = "production"
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	alerted := strings.Join(c.Alerts, "\n")
	for _, want := range []string{"RESEND_API_KEY", "APNS", "ANTHROPIC_API_KEY", "GOOGLE_CLIENT_IDS", "TRUSTED_PROXIES", "APPLE_SIWA_KEY_ID"} {
		if !strings.Contains(alerted, want) {
			t.Errorf("canlı uyarısı %q yok: %s", want, alerted)
		}
	}
	if warned := strings.Join(c.Warnings, "\n"); strings.Contains(warned, "RESEND_API_KEY") {
		t.Errorf("canlıda aynı eksik iki kez yazılmamalı: %s", warned)
	}

	m["RESEND_API_KEY"] = "re_test_value"
	m["ANTHROPIC_API_KEY"] = "anthropic-test-value"
	m["GOOGLE_CLIENT_IDS"] = "a.apps.googleusercontent.com"
	m["TRUSTED_PROXIES"] = "172.30.0.0/24"
	m["APNS_KEY_ID"], m["APNS_TEAM_ID"], m["APNS_KEY_FILE"] = "KEY1234567", "TEAM123456", "/run/secrets/AuthKey.p8"
	m["APPLE_SIWA_KEY_ID"], m["APPLE_SIWA_KEY_FILE"] = "KEY1234567", "/run/secrets/AuthKey.p8"
	m["TOKEN_ENCRYPTION_KEY"] = testEncryptionKey
	if c, err = Load(env(m)); err != nil || len(c.Alerts) != 0 {
		t.Fatalf("tam ayarda canlı uyarısı olmamalı: %v %v", err, c.Alerts)
	}

	// staging ve dev yüksek sesli uyarı üretmez (staging'de sıradan uyarıdır).
	for _, e := range []string{"dev", "staging"} {
		m := base()
		m["APP_ENV"] = e
		if c, err := Load(env(m)); err != nil || len(c.Alerts) != 0 {
			t.Fatalf("%s: Alerts boş olmalı: %v %v", e, err, c.Alerts)
		}
	}
}

func TestWeakJWTSecret(t *testing.T) {
	weak := map[string]string{
		"tek karakter":   strings.Repeat("s", 40),
		"iki karakter":   strings.Repeat("ab", 20),
		"kısa tekrar":    strings.Repeat("k7Qp2vX9", 5),
		"artan dizi":     "abcdefghijklmnopqrstuvwxyz0123456789",
		"azalan dizi":    "zyxwvutsrqponmlkjihgfedcba9876543210",
		"örnek sözcük":   "my-super-long-jwt-secret-for-yabidi-api-2026",
		"parola sözcüğü": "Password1234567890abcdefghijKLMNOP",
		"marka adı":      "yabidi-9f8e7d6c5b4a39281706aa55bb66cc",
		"değiştir":       "changeme-9f8e7d6c5b4a39281706aa55bb66cc",
	}
	for name, secret := range weak {
		if WeakSecret(secret) == "" {
			t.Errorf("%s: zayıf sayılmalı: %q", name, secret)
		}
		for _, e := range []string{"staging", "production"} {
			m := base()
			m["APP_ENV"] = e
			m["JWT_SECRET"] = secret
			if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "JWT_SECRET zayıf") {
				t.Errorf("%s/%s: reddedilmeli: %v", name, e, err)
			}
		}
		// dev'de yalnızca uyarı.
		m := base()
		m["JWT_SECRET"] = secret
		c, err := Load(env(m))
		if err != nil || !strings.Contains(strings.Join(c.Warnings, "\n"), "JWT_SECRET zayıf") {
			t.Errorf("%s/dev: uyarıyla açılmalı: %v %v", name, err, c.Warnings)
		}
	}
	// Rastgele üretilmiş sırlar (openssl rand -base64 48 ve -hex 32 biçimleri) geçer.
	for _, secret := range []string{
		strongSecret,
		"q2Zt8kP1xV7nR4mW9cJ6hB3yF0sL5dGaT8uE2iO7pA1zX4vN6bM9",
		"3f9c1a7e5b2d8046f1c3e9a7b5d2f8046a1c3e5b7d9f2048c6e1a3b5d7f9024",
	} {
		if why := WeakSecret(secret); why != "" {
			t.Errorf("güçlü sır reddedilmemeli (%s): %q", why, secret)
		}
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
		m["JWT_SECRET"] = strongSecret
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
	m["JWT_SECRET"] = strongSecret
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
	if s := c.String(); !strings.Contains(s, "env=staging") || !strings.Contains(s, "mail=off") ||
		!strings.Contains(s, "otpTest=false") {
		t.Fatalf("staging özeti: %s", s)
	}
}

func TestOTPTestCode(t *testing.T) {
	const code = "246810"
	load := func(appEnv, otp string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		m["JWT_SECRET"] = strongSecret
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
	if strings.Contains(warned, "RESEND_API_KEY") {
		t.Fatalf("test kipinde e-posta uyarısı gereksiz: %s", warned)
	}
	if s := c.String(); strings.Contains(s, code) || !strings.Contains(s, "otpTest=true") ||
		!strings.Contains(s, "mail=test") {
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
	if s := c.String(); !strings.Contains(s, "mail=dev-log") {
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

func TestClientSettings(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil || c.MinAppVersion != DefaultMinAppVersion || c.SupportURL != DefaultSupportURL {
		t.Fatalf("varsayılanlar: %v %q %q", err, c.MinAppVersion, c.SupportURL)
	}
	for _, v := range []string{"1", "1.0", "1.2.3", "10.20.30"} {
		m := base()
		m["MIN_APP_VERSION"] = v
		if c, err := Load(env(m)); err != nil || c.MinAppVersion != v {
			t.Errorf("%q kabul edilmeli: %v", v, err)
		}
	}
	for _, v := range []string{"1.0.0.0", "v1.0", "1.0-beta", "1..0", "1.0 (42)"} {
		m := base()
		m["MIN_APP_VERSION"] = v
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "MIN_APP_VERSION") {
			t.Errorf("%q reddedilmeli: %v", v, err)
		}
	}
	for _, v := range []string{"http://yabidi.com/support", "yabidi.com/support", "https://", "https://user:pass@yabidi.com/support"} {
		m := base()
		m["SUPPORT_URL"] = v
		if _, err := Load(env(m)); err == nil || !strings.Contains(err.Error(), "SUPPORT_URL") {
			t.Errorf("%q reddedilmeli: %v", v, err)
		}
	}
}

// reviewJSON verilen kodla tek adreslik REVIEW_ACCOUNTS değeri (strongSecret'la).
func reviewJSON(email, code string) string {
	h := review.CodeHMAC(review.Key([]byte(strongSecret)), email, code)
	return `[{"email":"` + email + `","codeHMAC":"` + h + `","dataset":"us"}]`
}

// production inceleme hesaplarını kabul eder ve OTP_TEST_CODE'u yine reddeder
// (docs/launch/app-review.md §4 testleri).
func TestReviewAccounts(t *testing.T) {
	load := func(appEnv string, extra map[string]string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		m["RESEND_API_KEY"] = "re_test_value"
		for k, v := range extra {
			m[k] = v
		}
		return Load(env(m))
	}
	on := map[string]string{"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": reviewJSON("review-us@yabidi.com", "482913")}

	c, err := load("production", on)
	if err != nil {
		t.Fatal(err)
	}
	if !c.ReviewLogin() || len(c.ReviewAccounts) != 1 || c.ReviewAccounts[0].Email != "review-us@yabidi.com" || c.ReviewAccounts[0].Dataset != "us" {
		t.Fatalf("production inceleme hesabını kabul etmeli: %+v", c.ReviewAccounts)
	}
	if s := c.String(); !strings.Contains(s, "reviewAccounts=1") || strings.Contains(s, "review-us") || strings.Contains(s, c.ReviewAccounts[0].CodeHMAC) {
		t.Fatalf("özet yalnızca sayıyı yazmalı: %s", s)
	}
	if c, err := load("staging", on); err != nil || !c.ReviewLogin() {
		t.Fatalf("staging de kabul etmeli: %v", err)
	}
	// production'da OTP_TEST_CODE inceleme hesabı olsa da reddedilir.
	withOTP := map[string]string{"OTP_TEST_CODE": "246810"}
	for k, v := range on {
		withOTP[k] = v
	}
	if _, err := load("production", withOTP); err == nil || !strings.Contains(err.Error(), "OTP_TEST_CODE") {
		t.Fatalf("production'da OTP_TEST_CODE reddedilmeli: %v", err)
	}
	// Test sunucusunun sabit kodu inceleme kodu olamaz.
	sameAsOTP := map[string]string{"OTP_TEST_CODE": "246810", "REVIEW_LOGIN_ENABLED": "true",
		"REVIEW_ACCOUNTS": reviewJSON("review-us@yabidi.com", "246810")}
	if _, err := load("staging", sameAsOTP); err == nil || !strings.Contains(err.Error(), "kod zayıf") {
		t.Fatalf("OTP_TEST_CODE ile aynı kod reddedilmeli: %v", err)
	}

	// dev'de yok sayılır.
	if c, err := load("dev", on); err != nil || c.ReviewLogin() || !strings.Contains(strings.Join(c.Warnings, "\n"), "REVIEW_LOGIN_ENABLED yalnızca") {
		t.Fatalf("dev'de yok sayılmalı: %v %v", err, c.Warnings)
	}
	// Kapalıyken liste yok sayılır, açılış bozulmaz.
	if c, err := load("production", map[string]string{"REVIEW_ACCOUNTS": "bozuk"}); err != nil || c.ReviewLogin() {
		t.Fatalf("kapalıyken liste yok sayılmalı: %v", err)
	}

	bad := map[string]map[string]string{
		"liste yok":          {"REVIEW_LOGIN_ENABLED": "true"},
		"bozuk bayrak":       {"REVIEW_LOGIN_ENABLED": "evet"},
		"bozuk JSON":         {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": "review-us@yabidi.com:482913"},
		"başka alan adı":     {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": reviewJSON("review@gmail.com", "482913")},
		"tekrar eden kod":    {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": reviewJSON("review-us@yabidi.com", "000000")},
		"ardışık kod":        {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": reviewJSON("review-us@yabidi.com", "123456")},
		"azalan ardışık":     {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": reviewJSON("review-us@yabidi.com", "987654")},
		"bilinmeyen alan":    {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": `[{"email":"review-us@yabidi.com","code":"482913","dataset":"us"}]`},
		"veri seti geçersiz": {"REVIEW_LOGIN_ENABLED": "true", "REVIEW_ACCOUNTS": strings.Replace(reviewJSON("review-us@yabidi.com", "482913"), `"us"`, `"u"`, 1)},
	}
	for name, extra := range bad {
		if _, err := load("production", extra); err == nil || !strings.Contains(err.Error(), "REVIEW_") {
			t.Errorf("%s: reddedilmeli: %v", name, err)
		}
	}
}

// Canlıda Resend yokken inceleme hesabı açıksa uygulama e-posta girişini gizler: yüksek sesli uyarı.
func TestReviewAccountsNeedEmailLogin(t *testing.T) {
	m := base()
	m["APP_ENV"] = "production"
	m["REVIEW_LOGIN_ENABLED"] = "true"
	m["REVIEW_ACCOUNTS"] = reviewJSON("review-us@yabidi.com", "482913")
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if c.EmailLoginAvailable() || !strings.Contains(strings.Join(c.Alerts, "\n"), "App Review inceleme hesabıyla giremez") {
		t.Fatalf("uyarı bekleniyordu: %v", c.Alerts)
	}
	m["RESEND_API_KEY"] = "re_test_value"
	if c, err = Load(env(m)); err != nil || !c.EmailLoginAvailable() || strings.Contains(strings.Join(c.Alerts, "\n"), "inceleme") {
		t.Fatalf("Resend varken uyarı olmamalı: %v %v", err, c.Alerts)
	}
	// İnceleme hesabı kapalıysa canlıda hatırlatma yazılır (uyarı düzeyinde).
	delete(m, "REVIEW_LOGIN_ENABLED")
	if c, err = Load(env(m)); err != nil || !strings.Contains(strings.Join(c.Warnings, "\n"), "REVIEW_LOGIN_ENABLED kapalı") {
		t.Fatalf("hatırlatma bekleniyordu: %v %v", err, c.Warnings)
	}
}

// App Store: Production ve Sandbox her ortamda (App Review ve TestFlight Sandbox imzalıdır); Xcode yalnızca dev'de.
func TestAppStoreConfig(t *testing.T) {
	load := func(appEnv string, extra map[string]string) (Config, error) {
		m := base()
		m["APP_ENV"] = appEnv
		for k, v := range extra {
			m[k] = v
		}
		return Load(env(m))
	}
	c, err := load("dev", nil)
	if err != nil || strings.Join(c.AppStoreEnvironments, ",") != "Production,Sandbox,Xcode" || c.AppStoreBundleID != "com.yabidi.app" ||
		c.AppStoreAppAppleID != 0 || !strings.Contains(c.String(), "appStore=Production+Sandbox+Xcode") {
		t.Fatalf("dev varsayılanı: %+v %v", c.AppStoreEnvironments, err)
	}
	for _, e := range []string{"staging", "production"} {
		c, err := load(e, nil)
		if err != nil || strings.Join(c.AppStoreEnvironments, ",") != "Production,Sandbox" {
			t.Fatalf("%s varsayılanı: %v %v", e, c.AppStoreEnvironments, err)
		}
		if _, err := load(e, map[string]string{"APPSTORE_ENVIRONMENTS": "Sandbox,Xcode"}); err == nil || !strings.Contains(err.Error(), "Xcode") {
			t.Fatalf("%s'da Xcode reddedilmeli: %v", e, err)
		}
	}
	c, err = load("production", map[string]string{"APPSTORE_ENVIRONMENTS": " production , SANDBOX,production",
		"APPSTORE_APP_APPLE_ID": "6739012345", "APPSTORE_BUNDLE_ID": "com.yabidi.app.beta"})
	if err != nil || strings.Join(c.AppStoreEnvironments, ",") != "Production,Sandbox" || c.AppStoreAppAppleID != 6739012345 ||
		c.AppStoreBundleID != "com.yabidi.app.beta" {
		t.Fatalf("elle: %+v %v", c, err)
	}
	for key, bad := range map[string]string{"APPSTORE_ENVIRONMENTS": "Production,TestFlight", "APPSTORE_APP_APPLE_ID": "abc"} {
		if _, err := load("production", map[string]string{key: bad}); err == nil || !strings.Contains(err.Error(), key) {
			t.Fatalf("%s=%q reddedilmeli: %v", key, bad, err)
		}
	}
	if _, err := load("production", map[string]string{"APPSTORE_ENVIRONMENTS": " , "}); err == nil {
		t.Fatal("boş liste reddedilmeli")
	}
}
