// Package config ortam değişkenlerini okur ve doğrular.
//
// Ortamlar (APP_ENV): dev, staging, production. staging (test sunucusu,
// test.yabidi.com) production gibi davranır: DEV_TOKEN, playground, şema
// sorgulama ve /v1/dev/* kapalıdır, Apple ve Google token'ları gerçekten
// doğrulanır. Tek farkı OTP_TEST_CODE'a izin vermesidir: doluysa e-posta ve
// SMS gönderilmez, bu sabit kod her adreste ve numarada geçer. production'da
// OTP_TEST_CODE varsa sunucu açılmaz.
//
// Sırlar (JWT_SECRET, DEV_TOKEN, ANTHROPIC_API_KEY, RESEND_API_KEY,
// TWILIO_API_KEY_SECRET, TWILIO_AUTH_TOKEN, OTP_TEST_CODE ve APNS_KEY_FILE'daki
// anahtar) hiçbir zaman loglanmaz; String() yöntemi bunları gizler.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Ortamlar (APP_ENV).
const (
	EnvDev        = "dev"
	EnvStaging    = "staging"
	EnvProduction = "production"
)

// Bildirim ve gönderim varsayılanları.
const (
	DefaultMailFrom         = "yabidi <notify@yabidi.com>"
	DefaultAPNSTopic        = "com.yabidi.app"
	DefaultReminderInterval = 5 * time.Minute
	// DefaultFreeAIMessagesPerMonth ücretsiz planın aylık sohbet mesajı sınırı.
	DefaultFreeAIMessagesPerMonth = 10
)

// .env.example'daki yer tutucular. Geliştirme dışında bunlarla açılmaz.
const (
	PlaceholderJWTSecret = "replace-with-at-least-32-random-characters"
	PlaceholderDevToken  = "replace-with-a-long-random-dev-token"
)

// MinJWTSecretLen JWT_SECRET için en az uzunluk (bayt).
const MinJWTSecretLen = 32

// MinDevTokenLen DEV_TOKEN için en az uzunluk.
const MinDevTokenLen = 16

type Config struct {
	// Env APP_ENV: dev, staging ya da production.
	Env              string
	Port             string
	MongoURI         string
	MongoDatabase    string
	JWTSecret        []byte
	DevToken         string
	AnthropicAPIKey  string
	AnthropicBaseURL string
	// Çalışma alanına bağlı olmayan (kuruluş düzeyi) anahtarlar için; doluysa anthropic-workspace-id başlığı gönderilir.
	AnthropicWorkspaceID string
	ChatModel            string
	ChatEffort           string
	ChatMaxTokens        int64
	MemoryModel          string
	AppleBundleID        string
	GoogleClientIDs      []string
	AppleJWKSURL         string
	GoogleJWKSURL        string
	AccessTTL            time.Duration
	RefreshTTL           time.Duration
	LogLevel             slog.Level
	// E-postayla giriş (Resend). Anahtar boşsa dev'de kod günlüğe yazılır, dev dışında uç 503 döner.
	ResendAPIKey string
	MailFrom     string
	// Telefon doğrulama SMS'i (Twilio Programmable Messaging). Verilirse eksiksiz
	// olmalı: hesap SID'i, kimlik (API anahtarı SID+sırrı ya da Auth Token) ve
	// gönderen (Messaging Service SID'i ya da From). Yoksa dev'de kod günlüğe
	// yazılır, dev dışında uç 503 döner.
	TwilioAccountSID          string
	TwilioAPIKeySID           string
	TwilioAPIKeySecret        string
	TwilioAuthToken           string
	TwilioMessagingServiceSID string
	TwilioFrom                string
	// APNs (token tabanlı, .p8). Üçü birlikte verilir; yoksa dev'de bildirim günlüğe yazılır.
	APNSKeyID   string
	APNSTeamID  string
	APNSKeyFile string
	APNSTopic   string
	// ReminderInterval otomatik hatırlatma ve zamanlı iş turlarının aralığı; 0 döngüyü kapatır.
	ReminderInterval time.Duration
	// FreeAIMessagesPerMonth ücretsiz planda ayda en çok sohbet mesajı (sunucu sayar); 0 ücretsiz sohbeti kapatır.
	FreeAIMessagesPerMonth int
	// OTPTestCode yalnızca staging: 6 rakamlık sabit doğrulama kodu (bkz. OTPTestMode). dev'de yok sayılır.
	OTPTestCode string
	// RequirePhoneVerification true ise finans ve sohbet doğrulanmış telefon ister
	// (REQUIRE_PHONE_VERIFICATION). Varsayılan her ortamda false: v1'de telefon
	// doğrulaması yok; /v1/phone/* uçları ileride isteğe bağlı "telefon ekle" için durur.
	RequirePhoneVerification bool
	// TrustedProxies X-Forwarded-For'una güvenilen ters vekiller (Caddy). Boşsa başlık yok sayılır.
	TrustedProxies []netip.Prefix
	// Uyarılar: açılışta loglanır (ör. yer tutucu sır, boş GOOGLE_CLIENT_IDS).
	Warnings []string
}

// IsDev APP_ENV=dev ise true.
func (c Config) IsDev() bool { return c.Env == EnvDev }

// IsStaging APP_ENV=staging (test sunucusu) ise true.
func (c Config) IsStaging() bool { return c.Env == EnvStaging }

// IsProduction APP_ENV=production ise true.
func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// OTPTestMode test sunucusunda sabit doğrulama kodu açıksa true: e-posta ve
// SMS gönderilmez, OTPTestCode her adreste ve numarada geçer.
func (c Config) OTPTestMode() bool { return c.IsStaging() && c.OTPTestCode != "" }

// AIEnabled Anthropic anahtarı varsa true.
func (c Config) AIEnabled() bool { return c.AnthropicAPIKey != "" }

// DevTokenEnabled geliştirme ortamında DEV_TOKEN tanımlıysa true.
func (c Config) DevTokenEnabled() bool { return c.IsDev() && c.DevToken != "" }

// MailEnabled Resend anahtarı varsa true.
func (c Config) MailEnabled() bool { return c.ResendAPIKey != "" }

// SMSEnabled Twilio ayarlıysa true (Load eksik ayarı reddeder).
func (c Config) SMSEnabled() bool { return c.TwilioAccountSID != "" }

// APNSEnabled APNs ayarları tamsa true.
func (c Config) APNSEnabled() bool {
	return c.APNSKeyID != "" && c.APNSTeamID != "" && c.APNSKeyFile != ""
}

// String sırları gizleyerek özet verir (loglamak için güvenli).
func (c Config) String() string {
	// Gönderim kipi: sağlayıcı adı, dev'de günlük, yoksa kapalı.
	mode := func(provider string, enabled bool) string {
		switch {
		case enabled:
			return provider
		case c.IsDev():
			return "dev-log"
		default:
			return "off"
		}
	}
	// Doğrulama kodları test kipinde hiç gönderilmez.
	codes := func(provider string, enabled bool) string {
		if c.OTPTestMode() {
			return "test"
		}
		return mode(provider, enabled)
	}
	reminders := "off"
	if c.ReminderInterval > 0 {
		reminders = c.ReminderInterval.String()
	}
	return fmt.Sprintf("env=%s port=%s mongoDB=%s ai=%t chatModel=%s memoryModel=%s devToken=%t googleClients=%d mail=%s sms=%s apns=%s reminders=%s otpTest=%t trustedProxies=%d requirePhone=%t freeAIMessages=%d",
		c.Env, c.Port, c.MongoDatabase, c.AIEnabled(), c.ChatModel, c.MemoryModel, c.DevTokenEnabled(), len(c.GoogleClientIDs),
		codes("resend", c.MailEnabled()), codes("twilio", c.SMSEnabled()), mode("apns", c.APNSEnabled()), reminders,
		c.OTPTestMode(), len(c.TrustedProxies), c.RequirePhoneVerification, c.FreeAIMessagesPerMonth)
}

// Load ortamı okur. getenv genelde os.Getenv'dir; testte sahte verilir.
func Load(getenv func(string) string) (Config, error) {
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}
	c := Config{
		Env:                  get("APP_ENV", EnvDev),
		Port:                 get("PORT", "8080"),
		MongoURI:             get("MONGO_URI", ""),
		JWTSecret:            []byte(get("JWT_SECRET", "")),
		DevToken:             get("DEV_TOKEN", ""),
		AnthropicAPIKey:      get("ANTHROPIC_API_KEY", ""),
		AnthropicBaseURL:     get("ANTHROPIC_BASE_URL", ""),
		AnthropicWorkspaceID: get("ANTHROPIC_WORKSPACE_ID", ""),
		ChatModel:            get("CHAT_MODEL", "claude-sonnet-5"),
		ChatEffort:           get("CHAT_EFFORT", "low"),
		MemoryModel:          get("MEMORY_MODEL", "claude-haiku-4-5-20251001"),
		AppleBundleID:        get("APPLE_BUNDLE_ID", "com.yabidi.app"),
		AppleJWKSURL:         get("APPLE_JWKS_URL", "https://appleid.apple.com/auth/keys"),
		GoogleJWKSURL:        get("GOOGLE_JWKS_URL", "https://www.googleapis.com/oauth2/v3/certs"),
		AccessTTL:            15 * time.Minute,
		RefreshTTL:           60 * 24 * time.Hour,
		ChatMaxTokens:        8192,
		ResendAPIKey:         get("RESEND_API_KEY", ""),
		MailFrom:             get("MAIL_FROM", DefaultMailFrom),
		APNSKeyID:            get("APNS_KEY_ID", ""),
		APNSTeamID:           get("APNS_TEAM_ID", ""),
		APNSKeyFile:          get("APNS_KEY_FILE", ""),
		APNSTopic:            get("APNS_TOPIC", DefaultAPNSTopic),
		OTPTestCode:          get("OTP_TEST_CODE", ""),

		TwilioAccountSID:          get("TWILIO_ACCOUNT_SID", ""),
		TwilioAPIKeySID:           get("TWILIO_API_KEY_SID", ""),
		TwilioAPIKeySecret:        get("TWILIO_API_KEY_SECRET", ""),
		TwilioAuthToken:           get("TWILIO_AUTH_TOKEN", ""),
		TwilioMessagingServiceSID: get("TWILIO_MESSAGING_SERVICE_SID", ""),
		TwilioFrom:                get("TWILIO_FROM", ""),
	}
	var errs []error

	switch c.Env {
	case EnvDev, EnvStaging, EnvProduction:
	default:
		msg := fmt.Sprintf("APP_ENV dev, staging ya da production olmalı (şu an %q)", c.Env)
		if c.Env == "prod" {
			msg += `; "prod" yerine "production" yaz`
		}
		errs = append(errs, errors.New(msg))
	}

	if c.MongoURI == "" {
		errs = append(errs, errors.New("MONGO_URI gerekli"))
	} else {
		u, err := url.Parse(c.MongoURI)
		if err != nil || (u.Scheme != "mongodb" && u.Scheme != "mongodb+srv") {
			errs = append(errs, errors.New("MONGO_URI mongodb:// ya da mongodb+srv:// ile başlamalı"))
		} else {
			c.MongoDatabase = strings.Trim(u.Path, "/")
			if c.MongoDatabase == "" {
				c.MongoDatabase = "yabidi"
			}
		}
	}

	switch {
	case len(c.JWTSecret) == 0:
		errs = append(errs, fmt.Errorf("JWT_SECRET gerekli (en az %d karakter)", MinJWTSecretLen))
	case len(c.JWTSecret) < MinJWTSecretLen:
		errs = append(errs, fmt.Errorf("JWT_SECRET en az %d karakter olmalı", MinJWTSecretLen))
	case string(c.JWTSecret) == PlaceholderJWTSecret:
		if c.IsDev() {
			c.Warnings = append(c.Warnings, "JWT_SECRET .env.example'daki yer tutucu; .env.local'da değiştir")
		} else {
			errs = append(errs, errors.New("JWT_SECRET yer tutucu değerde; gerçek bir sır ver"))
		}
	}

	if c.DevToken != "" {
		switch {
		case !c.IsDev():
			c.Warnings = append(c.Warnings, "DEV_TOKEN yalnızca APP_ENV=dev iken çalışır; yok sayıldı")
			c.DevToken = ""
		case len(c.DevToken) < MinDevTokenLen:
			errs = append(errs, fmt.Errorf("DEV_TOKEN en az %d karakter olmalı", MinDevTokenLen))
		case c.DevToken == PlaceholderDevToken:
			c.Warnings = append(c.Warnings, "DEV_TOKEN .env.example'daki yer tutucu; .env.local'da değiştir")
		}
	}

	// Sabit doğrulama kodu yalnızca test sunucusunda (staging). production'da
	// sunucu açılmaz; dev'de gerek yok (kodlar zaten günlüğe yazılır).
	if c.OTPTestCode != "" {
		switch {
		case c.IsDev():
			c.Warnings = append(c.Warnings, "OTP_TEST_CODE yalnızca APP_ENV=staging iken çalışır; yok sayıldı")
			c.OTPTestCode = ""
		case !c.IsStaging():
			errs = append(errs, fmt.Errorf("OTP_TEST_CODE APP_ENV=%s iken kullanılamaz; yalnızca staging (test sunucusu) içindir, kaldır", c.Env))
		case !sixDigits(c.OTPTestCode):
			errs = append(errs, errors.New("OTP_TEST_CODE tam 6 rakam olmalı (ör. 246810)"))
		default:
			c.Warnings = append(c.Warnings, "OTP_TEST_CODE açık: e-posta ve SMS gönderilmez, sabit kod her adreste ve numarada geçer (yalnızca test sunucusu)")
		}
	}

	switch c.ChatEffort {
	case "none":
		c.ChatEffort = ""
	case "low", "medium", "high", "xhigh", "max":
	default:
		errs = append(errs, fmt.Errorf("CHAT_EFFORT low, medium, high, xhigh, max ya da none olmalı (şu an %q)", c.ChatEffort))
	}

	if raw := get("GOOGLE_CLIENT_IDS", ""); raw != "" {
		for _, id := range strings.Split(raw, ",") {
			if id = strings.TrimSpace(id); id != "" {
				c.GoogleClientIDs = append(c.GoogleClientIDs, id)
			}
		}
	}
	if len(c.GoogleClientIDs) == 0 {
		c.Warnings = append(c.Warnings, "GOOGLE_CLIENT_IDS boş; Google ile giriş her token'ı reddeder")
	}
	if c.AnthropicAPIKey == "" {
		c.Warnings = append(c.Warnings, "ANTHROPIC_API_KEY boş; sohbet ai_unavailable döner")
	}

	if _, err := mail.ParseAddress(c.MailFrom); err != nil {
		errs = append(errs, fmt.Errorf("MAIL_FROM geçerli bir adres olmalı (ör. %q)", DefaultMailFrom))
	}
	if !c.MailEnabled() && !c.IsDev() && !c.OTPTestMode() {
		c.Warnings = append(c.Warnings, "RESEND_API_KEY boş; e-postayla giriş unavailable (503) döner")
	}
	errs = append(errs, c.checkTwilio()...)
	switch v, err := strconv.ParseBool(get("REQUIRE_PHONE_VERIFICATION", "false")); {
	case err != nil:
		errs = append(errs, errors.New("REQUIRE_PHONE_VERIFICATION true ya da false olmalı"))
	default:
		c.RequirePhoneVerification = v
	}
	if c.RequirePhoneVerification && !c.SMSEnabled() && !c.IsDev() && !c.OTPTestMode() {
		// Telefon doğrulanamazsa finans ve sohbet de açılmaz.
		c.Warnings = append(c.Warnings, "REQUIRE_PHONE_VERIFICATION açık ama SMS sağlayıcısı yok (TWILIO_* boş): telefon doğrulanamaz, finans ve sohbet kapalı kalır")
	}
	switch set := countSet(c.APNSKeyID, c.APNSTeamID, c.APNSKeyFile); {
	case set > 0 && set < 3:
		errs = append(errs, errors.New("APNS_KEY_ID, APNS_TEAM_ID ve APNS_KEY_FILE birlikte verilmeli"))
	case set == 0 && c.IsDev():
		c.Warnings = append(c.Warnings, "APNS ayarları yok; anlık bildirimler günlüğe yazılır")
	case set == 0:
		c.Warnings = append(c.Warnings, "APNS ayarları yok; anlık bildirim gönderilmez (uygulama içi bildirim yazılır)")
	}

	// Hatırlatma döngüsü: varsayılan 5 dakika; "0" kapatır.
	switch d, err := time.ParseDuration(get("REMINDER_INTERVAL", DefaultReminderInterval.String())); {
	case err != nil || d < 0:
		errs = append(errs, errors.New(`REMINDER_INTERVAL süre olmalı (ör. "5m"; "0" kapatır)`))
	case d > 0 && d < time.Minute:
		errs = append(errs, errors.New("REMINDER_INTERVAL en az 1 dakika olmalı"))
	default:
		c.ReminderInterval = d
	}

	// Sohbet kotası: ücretsiz planda aylık mesaj sınırı (varsayılan 10).
	if n, err := strconv.Atoi(get("FREE_AI_MESSAGES_PER_MONTH", strconv.Itoa(DefaultFreeAIMessagesPerMonth))); err != nil || n < 0 {
		errs = append(errs, errors.New("FREE_AI_MESSAGES_PER_MONTH sıfır ya da pozitif tam sayı olmalı (ör. 10)"))
	} else {
		c.FreeAIMessagesPerMonth = n
	}

	// Ters vekil (Caddy): X-Forwarded-For yalnızca bu adreslerden gelirse okunur.
	if raw := get("TRUSTED_PROXIES", ""); raw != "" {
		for _, s := range strings.Split(raw, ",") {
			if s = strings.TrimSpace(s); s == "" {
				continue
			}
			p, err := parsePrefix(s)
			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("TRUSTED_PROXIES IP ya da CIDR listesi olmalı (%q geçersiz)", s))
			case p.Bits() == 0:
				errs = append(errs, fmt.Errorf("TRUSTED_PROXIES çok geniş (%q): herkes istemci adresini seçebilirdi", s))
			default:
				c.TrustedProxies = append(c.TrustedProxies, p)
			}
		}
	}

	switch strings.ToLower(get("LOG_LEVEL", "info")) {
	case "debug":
		c.LogLevel = slog.LevelDebug
	case "warn":
		c.LogLevel = slog.LevelWarn
	case "error":
		c.LogLevel = slog.LevelError
	default:
		c.LogLevel = slog.LevelInfo
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return c, nil
}

func countSet(values ...string) int {
	n := 0
	for _, v := range values {
		if v != "" {
			n++
		}
	}
	return n
}

// checkTwilio Twilio ayarı verildiyse eksiksiz ve biçimce doğru olduğunu
// denetler; hiçbiri verilmediyse SMS kapalıdır.
func (c *Config) checkTwilio() []error {
	if countSet(c.TwilioAccountSID, c.TwilioAPIKeySID, c.TwilioAPIKeySecret, c.TwilioAuthToken,
		c.TwilioMessagingServiceSID, c.TwilioFrom) == 0 {
		return nil
	}
	var errs []error
	sid := func(key, value, prefix string) {
		if value != "" && !twilioSID(value, prefix) {
			errs = append(errs, fmt.Errorf("%s %s ile başlayan 34 karakterlik Twilio kimliği olmalı", key, prefix))
		}
	}
	if c.TwilioAccountSID == "" {
		errs = append(errs, errors.New("TWILIO_ACCOUNT_SID gerekli (Twilio ayarı eksik)"))
	}
	sid("TWILIO_ACCOUNT_SID", c.TwilioAccountSID, "AC")
	sid("TWILIO_API_KEY_SID", c.TwilioAPIKeySID, "SK")
	sid("TWILIO_MESSAGING_SERVICE_SID", c.TwilioMessagingServiceSID, "MG")
	switch {
	case (c.TwilioAPIKeySID == "") != (c.TwilioAPIKeySecret == ""):
		errs = append(errs, errors.New("TWILIO_API_KEY_SID ve TWILIO_API_KEY_SECRET birlikte verilmeli"))
	case c.TwilioAPIKeySID == "" && c.TwilioAuthToken == "":
		errs = append(errs, errors.New("Twilio kimliği eksik: TWILIO_API_KEY_SID + TWILIO_API_KEY_SECRET (tercih edilen) ya da TWILIO_AUTH_TOKEN"))
	case c.TwilioAPIKeySID != "" && c.TwilioAuthToken != "":
		c.Warnings = append(c.Warnings, "TWILIO_AUTH_TOKEN kullanılmıyor (API anahtarı var); sunucudan kaldır")
	}
	switch {
	case c.TwilioMessagingServiceSID == "" && c.TwilioFrom == "":
		errs = append(errs, errors.New("Twilio göndereni eksik: TWILIO_MESSAGING_SERVICE_SID (tercih edilen) ya da TWILIO_FROM"))
	case c.TwilioMessagingServiceSID != "" && c.TwilioFrom != "":
		c.Warnings = append(c.Warnings, "TWILIO_FROM yok sayıldı; gönderen Messaging Service'ten gelir")
	case c.TwilioFrom != "" && !smsFrom(c.TwilioFrom):
		errs = append(errs, errors.New(`TWILIO_FROM en çok 11 harf, rakam ve boşluktan oluşan ad (ör. "YABIDI") ya da E.164 numara olmalı`))
	}
	return errs
}

// twilioSID Twilio kimliği biçimi: iki harflik önek ve 32 onaltılık rakam.
func twilioSID(s, prefix string) bool {
	if len(s) != 34 || !strings.HasPrefix(s, prefix) {
		return false
	}
	for _, r := range s[2:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

// smsFrom alfanümerik gönderen adı (1–11 ASCII harf, rakam ya da boşluk; en az
// bir harf) ya da E.164 numara ise true.
func smsFrom(s string) bool {
	if e164.MatchString(s) {
		return true
	}
	if len(s) > 11 {
		return false
	}
	letter := false
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
			letter = true
		case r >= '0' && r <= '9', r == ' ':
		default:
			return false
		}
	}
	return letter
}

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// sixDigits tam 6 ASCII rakamsa true.
func sixDigits(s string) bool {
	if len(s) != 6 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// parsePrefix "172.30.0.0/24" ya da tek adres ("172.30.0.2" → /32) okur.
func parsePrefix(s string) (netip.Prefix, error) {
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return netip.Prefix{}, err
		}
		return p.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	a = a.Unmap()
	return netip.PrefixFrom(a, a.BitLen()), nil
}
