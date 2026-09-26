// Package config ortam değişkenlerini okur ve doğrular.
//
// Sırlar (JWT_SECRET, DEV_TOKEN, ANTHROPIC_API_KEY, RESEND_API_KEY ve
// APNS_KEY_FILE'daki anahtar) hiçbir zaman loglanmaz; String() yöntemi
// bunları gizler.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

// Bildirim ve gönderim varsayılanları.
const (
	DefaultMailFrom         = "yabidi <notify@yabidi.com>"
	DefaultAPNSTopic        = "com.yabidi.app"
	DefaultReminderInterval = 5 * time.Minute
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
	// APNs (token tabanlı, .p8). Üçü birlikte verilir; yoksa dev'de bildirim günlüğe yazılır.
	APNSKeyID   string
	APNSTeamID  string
	APNSKeyFile string
	APNSTopic   string
	// ReminderInterval otomatik hatırlatma turlarının aralığı; 0 döngüyü kapatır.
	ReminderInterval time.Duration
	// Uyarılar: açılışta loglanır (ör. yer tutucu sır, boş GOOGLE_CLIENT_IDS).
	Warnings []string
}

// IsDev APP_ENV=dev ise true.
func (c Config) IsDev() bool { return c.Env == "dev" }

// AIEnabled Anthropic anahtarı varsa true.
func (c Config) AIEnabled() bool { return c.AnthropicAPIKey != "" }

// DevTokenEnabled geliştirme ortamında DEV_TOKEN tanımlıysa true.
func (c Config) DevTokenEnabled() bool { return c.IsDev() && c.DevToken != "" }

// MailEnabled Resend anahtarı varsa true.
func (c Config) MailEnabled() bool { return c.ResendAPIKey != "" }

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
	reminders := "off"
	if c.ReminderInterval > 0 {
		reminders = c.ReminderInterval.String()
	}
	return fmt.Sprintf("env=%s port=%s mongoDB=%s ai=%t chatModel=%s memoryModel=%s devToken=%t googleClients=%d mail=%s sms=%s apns=%s reminders=%s",
		c.Env, c.Port, c.MongoDatabase, c.AIEnabled(), c.ChatModel, c.MemoryModel, c.DevTokenEnabled(), len(c.GoogleClientIDs),
		mode("resend", c.MailEnabled()), mode("", false), mode("apns", c.APNSEnabled()), reminders)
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
		Env:                  get("APP_ENV", "dev"),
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
	}
	var errs []error

	switch c.Env {
	case "dev", "test", "staging", "prod":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV dev, test, staging ya da prod olmalı (şu an %q)", c.Env))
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
	if !c.MailEnabled() && !c.IsDev() {
		c.Warnings = append(c.Warnings, "RESEND_API_KEY boş; e-postayla giriş unavailable (503) döner")
	}
	if !c.IsDev() {
		// SMS sağlayıcısı henüz seçilmedi: dev dışında telefon doğrulaması, dolayısıyla finans ve sohbet açılmaz.
		c.Warnings = append(c.Warnings, "SMS sağlayıcısı yok; telefon doğrulaması unavailable (503) döner")
	}
	switch set := countSet(c.APNSKeyID, c.APNSTeamID, c.APNSKeyFile); {
	case set > 0 && set < 3:
		errs = append(errs, errors.New("APNS_KEY_ID, APNS_TEAM_ID ve APNS_KEY_FILE birlikte verilmeli"))
	case set == 0 && c.IsDev():
		c.Warnings = append(c.Warnings, "APNS ayarları yok; anlık bildirimler günlüğe yazılır")
	case set == 0:
		c.Warnings = append(c.Warnings, "APNS ayarları yok; anlık bildirim gönderilmez (uygulama içi bildirim yazılır)")
	}

	// Hatırlatma döngüsü: varsayılan 5 dakika; APP_ENV=test'te kapalı. "0" kapatır.
	defInterval := DefaultReminderInterval.String()
	if c.Env == "test" {
		defInterval = "0"
	}
	switch d, err := time.ParseDuration(get("REMINDER_INTERVAL", defInterval)); {
	case err != nil || d < 0:
		errs = append(errs, errors.New(`REMINDER_INTERVAL süre olmalı (ör. "5m"; "0" kapatır)`))
	case d > 0 && d < time.Minute:
		errs = append(errs, errors.New("REMINDER_INTERVAL en az 1 dakika olmalı"))
	default:
		c.ReminderInterval = d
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
