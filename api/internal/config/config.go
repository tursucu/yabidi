// Package config ortam değişkenlerini okur ve doğrular.
//
// Ortamlar (APP_ENV): dev, staging, production. staging (test sunucusu,
// test.yabidi.com) production gibi davranır: DEV_TOKEN, playground, şema
// sorgulama ve /v1/dev/* kapalıdır, Apple ve Google token'ları gerçekten
// doğrulanır. Tek farkı OTP_TEST_CODE'a izin vermesidir: doluysa giriş kodu
// e-postası gönderilmez, bu sabit kod her adreste geçer. production'da
// OTP_TEST_CODE varsa sunucu açılmaz.
//
// Sırlar (JWT_SECRET, DEV_TOKEN, ANTHROPIC_API_KEY, RESEND_API_KEY,
// OTP_TEST_CODE ve APNS_KEY_FILE'daki anahtar) hiçbir zaman loglanmaz;
// String() yöntemi bunları gizler.
//
// Canlı sertleştirme: dev dışında zayıf JWT_SECRET (yer tutucu, az farklı
// karakter, tekrar eden parça, ardışık dizi, belgelerdeki örnek sözcükler)
// reddedilir. production'da hizmeti bozan eksik ayarlar (Resend, APNs,
// Anthropic, Google) Alerts'e yazılır; main bunları ERROR düzeyinde loglar.
package config

import (
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/review"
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
	// DefaultMinAppVersion desteklenen en eski uygulama sürümü (ilk sürüm).
	DefaultMinAppVersion = "1.0"
	// DefaultSupportURL destek sayfası (App Store Connect'teki Support URL ile aynı).
	DefaultSupportURL = "https://yabidi.com/support"
)

// appVersionRE uygulama sürümü: 1 ile 3 parçalı sayılar ("1.0", "1.2.3").
var appVersionRE = regexp.MustCompile(`^[0-9]{1,4}(\.[0-9]{1,4}){0,2}$`)

// appleIDRE Apple'ın Key ID ve Team ID biçimi (10 büyük harf ya da rakam).
var appleIDRE = regexp.MustCompile(`^[A-Z0-9]{10}$`)

// decodeKey32 base64 (standart ya da URL, dolgulu ya da dolgusuz) 32 baytlık anahtarı çözer.
func decodeKey32(raw string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if key, err := enc.DecodeString(raw); err == nil && len(key) == 32 {
			return key, nil
		}
	}
	return nil, errors.New("32 baytlık base64 değil")
}

// distinctBytes farklı bayt sayısı (rastgele 32 baytta ~30).
func distinctBytes(b []byte) int {
	seen := map[byte]bool{}
	for _, x := range b {
		seen[x] = true
	}
	return len(seen)
}

// deriveKey sırdan amaca bağlı 32 baytlık anahtar türetir (HKDF-SHA256).
func deriveKey(secret []byte, info string) []byte {
	k, err := hkdf.Key(sha256.New, secret, nil, info, 32)
	if err != nil {
		panic("config: hkdf: " + err.Error())
	}
	return k
}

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
	// TrustedProxies X-Forwarded-For'una güvenilen ters vekiller (Caddy). Boşsa başlık yok sayılır.
	TrustedProxies []netip.Prefix
	// App Review inceleme hesapları (docs/launch/app-review.md §4): yalnızca
	// staging ve production; dev'de yok sayılır (kodlar günlüğe yazılır).
	// ReviewLoginEnabled REVIEW_LOGIN_ENABLED; kapalıysa liste yok sayılır.
	ReviewLoginEnabled bool
	// ReviewAccounts REVIEW_ACCOUNTS: adres, codeHMAC ve örnek veri seti (review.ParseAccounts).
	ReviewAccounts []review.Entry
	// ReviewDataDir REVIEW_DATA_DIR: örnek veri setlerinin klasörü (spec/). Boşsa
	// çalışma klasöründen yukarı doğru aranır; sunucuda /spec (compose bağlar).
	ReviewDataDir string
	// GET /v1/config: uygulamanın desteklenen en eski sürümü (MIN_APP_VERSION,
	// "1.0" gibi) ve destek sayfası (SUPPORT_URL, https).
	MinAppVersion string
	SupportURL    string
	// Sign in with Apple sunucu işlemleri (internal/siwa): girişteki
	// authorizationCode yenileme token'ına çevrilir, hesap silinince Apple'da
	// iptal edilir. Anahtar Sign in with Apple yetkili .p8'dir (APNs ile aynı
	// dosya olabilir). İkisi birlikte verilir; ekip kimliği boşsa APNS_TEAM_ID.
	AppleSIWAKeyID   string
	AppleSIWAKeyFile string
	AppleSIWATeamID  string
	// AppleAuthURL Apple'ın kimlik sunucusu (APPLE_AUTH_URL; testler için).
	AppleAuthURL string
	// TokenEncryptionKey saklanan Apple yenileme token'larını şifreler (AES-256-GCM,
	// 32 bayt; TOKEN_ENCRYPTION_KEY base64). Değişirse eski token'lar açılmaz.
	TokenEncryptionKey []byte
	// App Store abonelikleri (internal/billing). AppStoreBundleID imzalı işlemdeki
	// bundleId (varsayılan APPLE_BUNDLE_ID); AppStoreEnvironments kabul edilen
	// ortamlar (Production, Sandbox; Xcode yalnızca dev); AppStoreAppAppleID
	// doluysa Production bildirimlerinde uygulama kimliği denetlenir.
	AppStoreBundleID     string
	AppStoreEnvironments []string
	AppStoreAppAppleID   int64
	// Uyarılar: açılışta loglanır (ör. yer tutucu sır, boş GOOGLE_CLIENT_IDS).
	Warnings []string
	// Alerts yalnızca production: canlıda bir özelliği kapatan eksik ayarlar
	// (Resend, APNs, Anthropic, Google). Açılışta ERROR düzeyinde, "alert"
	// alanıyla loglanır; sunucu yine açılır. deploy.sh kurulumdan sonra gösterir.
	Alerts []string
}

// IsDev APP_ENV=dev ise true.
func (c Config) IsDev() bool { return c.Env == EnvDev }

// IsStaging APP_ENV=staging (test sunucusu) ise true.
func (c Config) IsStaging() bool { return c.Env == EnvStaging }

// IsProduction APP_ENV=production ise true.
func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// OTPTestMode test sunucusunda sabit giriş kodu açıksa true: e-posta
// gönderilmez, OTPTestCode her adreste geçer.
func (c Config) OTPTestMode() bool { return c.IsStaging() && c.OTPTestCode != "" }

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

// SIWAEnabled Sign in with Apple token değişimi ve iptali açıksa true.
func (c Config) SIWAEnabled() bool {
	return c.AppleSIWAKeyID != "" && c.AppleSIWAKeyFile != ""
}

// ReviewLogin inceleme hesaplarıyla giriş açıksa true (dev dışında, liste doluyken).
func (c Config) ReviewLogin() bool {
	return c.ReviewLoginEnabled && !c.IsDev() && len(c.ReviewAccounts) > 0
}

// EmailLoginAvailable e-postayla giriş kodu teslim edilebiliyorsa true: Resend
// bağlı, dev (kod günlüğe yazılır) ya da test sunucusunun sabit kodu. /v1/config
// bunu yayımlar; false iken uygulama e-posta girişini gizler.
func (c Config) EmailLoginAvailable() bool {
	return c.MailEnabled() || c.IsDev() || c.OTPTestMode()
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
	// Giriş kodları test kipinde hiç gönderilmez.
	mail := mode("resend", c.MailEnabled())
	if c.OTPTestMode() {
		mail = "test"
	}
	reminders := "off"
	if c.ReminderInterval > 0 {
		reminders = c.ReminderInterval.String()
	}
	// İnceleme hesaplarının yalnızca sayısı yazılır (adres ve özet yazılmaz).
	reviewAccounts := 0
	if c.ReviewLogin() {
		reviewAccounts = len(c.ReviewAccounts)
	}
	return fmt.Sprintf("env=%s port=%s mongoDB=%s ai=%t chatModel=%s memoryModel=%s devToken=%t googleClients=%d mail=%s apns=%s siwa=%t reminders=%s otpTest=%t trustedProxies=%d freeAIMessages=%d reviewAccounts=%d appStore=%s",
		c.Env, c.Port, c.MongoDatabase, c.AIEnabled(), c.ChatModel, c.MemoryModel, c.DevTokenEnabled(), len(c.GoogleClientIDs),
		mail, mode("apns", c.APNSEnabled()), c.SIWAEnabled(), reminders, c.OTPTestMode(), len(c.TrustedProxies), c.FreeAIMessagesPerMonth, reviewAccounts,
		strings.Join(c.AppStoreEnvironments, "+"))
}

// App Store ortamları (APPSTORE_ENVIRONMENTS; internal/store.StoreEnv* ile aynı yazım).
var appStoreEnvironments = []string{"Production", "Sandbox", "Xcode"}

// defaultAppStoreEnvironments Production ve Sandbox her ortamda kabul edilir:
// App Review ve TestFlight satın alımları canlı uygulamada da Sandbox imzalıdır.
// dev ayrıca Xcode'daki yerel StoreKit testini kabul eder.
func defaultAppStoreEnvironments(env string) string {
	if env == EnvDev {
		return "Production,Sandbox,Xcode"
	}
	return "Production,Sandbox"
}

// parseAppStoreEnvironments virgüllü listeyi okur (büyük/küçük harf fark etmez).
func parseAppStoreEnvironments(raw, env string) ([]string, error) {
	var out []string
	for _, s := range strings.Split(raw, ",") {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		known := ""
		for _, e := range appStoreEnvironments {
			if strings.EqualFold(s, e) {
				known = e
			}
		}
		switch {
		case known == "":
			return nil, fmt.Errorf("APPSTORE_ENVIRONMENTS yalnızca Production, Sandbox ve Xcode içerebilir (%q geçersiz)", s)
		case known == "Xcode" && env != EnvDev:
			return nil, errors.New("APPSTORE_ENVIRONMENTS'ta Xcode yalnızca APP_ENV=dev iken olabilir (yerel imza Apple'a zincirlenmez)")
		case !slices.Contains(out, known):
			out = append(out, known)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("APPSTORE_ENVIRONMENTS boş olamaz (ör. Production,Sandbox)")
	}
	return out, nil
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
	default:
		// Tahmin edilebilir sır: dev'de uyarı, test sunucusunda ve canlıda açılmaz.
		if why := WeakSecret(string(c.JWTSecret)); why != "" {
			if c.IsDev() {
				c.Warnings = append(c.Warnings, "JWT_SECRET zayıf ("+why+"); dev dışında sunucu açılmaz")
			} else {
				errs = append(errs, fmt.Errorf("JWT_SECRET zayıf (%s); rastgele üret: openssl rand -base64 48", why))
			}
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

	// Sabit giriş kodu yalnızca test sunucusunda (staging). production'da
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
			c.Warnings = append(c.Warnings, "OTP_TEST_CODE açık: giriş kodu e-postası gönderilmez, sabit kod her adreste geçer (yalnızca test sunucusu)")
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
	// warnOrAlert canlıda yüksek sesli uyarı (Alerts), diğer ortamlarda uyarıdır.
	warnOrAlert := func(msg string) {
		if c.IsProduction() {
			c.Alerts = append(c.Alerts, msg)
		} else {
			c.Warnings = append(c.Warnings, msg)
		}
	}
	if len(c.GoogleClientIDs) == 0 {
		warnOrAlert("GOOGLE_CLIENT_IDS boş; Google ile giriş her token'ı reddeder (/v1/config google=false)")
	}
	if c.AnthropicAPIKey == "" {
		warnOrAlert("ANTHROPIC_API_KEY boş; sohbet ai_unavailable döner")
	}

	if _, err := mail.ParseAddress(c.MailFrom); err != nil {
		errs = append(errs, fmt.Errorf("MAIL_FROM geçerli bir adres olmalı (ör. %q)", DefaultMailFrom))
	}
	if !c.MailEnabled() && !c.IsDev() && !c.OTPTestMode() {
		warnOrAlert("RESEND_API_KEY boş; e-postayla giriş unavailable (503) döner ve /v1/config email=false (uygulama e-posta girişini gizler)")
	}
	switch set := countSet(c.APNSKeyID, c.APNSTeamID, c.APNSKeyFile); {
	case set > 0 && set < 3:
		errs = append(errs, errors.New("APNS_KEY_ID, APNS_TEAM_ID ve APNS_KEY_FILE birlikte verilmeli"))
	case set == 0 && c.IsDev():
		c.Warnings = append(c.Warnings, "APNS ayarları yok; anlık bildirimler günlüğe yazılır")
	case set == 0:
		warnOrAlert("APNS ayarları yok; anlık bildirim gönderilmez (uygulama içi bildirim yazılır)")
	}

	// Sign in with Apple: hesap silinince Apple jetonu iptal edilir (App Store 5.1.1(v)).
	c.AppleSIWAKeyID = get("APPLE_SIWA_KEY_ID", "")
	c.AppleSIWAKeyFile = get("APPLE_SIWA_KEY_FILE", "")
	c.AppleSIWATeamID = get("APPLE_SIWA_TEAM_ID", c.APNSTeamID)
	c.AppleAuthURL = get("APPLE_AUTH_URL", "https://appleid.apple.com")
	switch {
	case (c.AppleSIWAKeyID == "") != (c.AppleSIWAKeyFile == ""):
		errs = append(errs, errors.New("APPLE_SIWA_KEY_ID ve APPLE_SIWA_KEY_FILE birlikte verilmeli"))
	case c.SIWAEnabled():
		if !appleIDRE.MatchString(c.AppleSIWAKeyID) {
			errs = append(errs, errors.New("APPLE_SIWA_KEY_ID 10 karakter olmalı (büyük harf ve rakam; .p8'in Key ID'si)"))
		}
		if !appleIDRE.MatchString(c.AppleSIWATeamID) {
			errs = append(errs, errors.New("APPLE_SIWA_TEAM_ID (boşsa APNS_TEAM_ID) 10 karakterlik Team ID olmalı"))
		}
		if u, err := url.Parse(c.AppleAuthURL); err != nil || u.Host == "" || (u.Scheme != "https" && !(c.IsDev() && u.Scheme == "http")) {
			errs = append(errs, errors.New("APPLE_AUTH_URL https:// ile başlamalı (dev dışında)"))
		}
	case !c.IsDev():
		warnOrAlert("APPLE_SIWA_KEY_ID ve APPLE_SIWA_KEY_FILE boş; hesap silinince Sign in with Apple jetonu Apple'da iptal edilmez (App Store 5.1.1(v))")
	}
	switch raw := get("TOKEN_ENCRYPTION_KEY", ""); {
	case raw != "":
		key, err := decodeKey32(raw)
		switch {
		case err != nil:
			errs = append(errs, errors.New("TOKEN_ENCRYPTION_KEY 32 baytın base64'ü olmalı (openssl rand -base64 32)"))
		case distinctBytes(key) < 16 && !c.IsDev():
			errs = append(errs, errors.New("TOKEN_ENCRYPTION_KEY zayıf; rastgele üret: openssl rand -base64 32"))
		default:
			c.TokenEncryptionKey = key
		}
	case c.SIWAEnabled() && c.IsDev():
		// Yalnızca dev: sırdan türetilir; JWT_SECRET değişirse saklanan token'lar açılmaz.
		c.TokenEncryptionKey = deriveKey(c.JWTSecret, "yabidi/token-encryption/v1")
		c.Warnings = append(c.Warnings, "TOKEN_ENCRYPTION_KEY boş; dev'de JWT_SECRET'tan türetildi")
	case c.SIWAEnabled():
		errs = append(errs, errors.New("APPLE_SIWA_KEY_ID verildiğinde TOKEN_ENCRYPTION_KEY gerekli (openssl rand -base64 32)"))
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
	if len(c.TrustedProxies) == 0 && !c.IsDev() {
		// Caddy arkasında vekil listesi yoksa X-Forwarded-For yok sayılır: IP'ye göre
		// sınırlar (giriş, kod istekleri) bütün istemcileri vekilin tek adresinde toplar.
		warnOrAlert("TRUSTED_PROXIES boş; Caddy arkasında IP'ye göre hız sınırları herkesi vekilin tek adresinde toplar")
	}

	// İnceleme hesapları (App Review, docs/launch/app-review.md §4). Kod düz
	// saklanmaz; özet JWT_SECRET'tan türetilen anahtarla hesaplanır (review.Key).
	c.ReviewDataDir = get("REVIEW_DATA_DIR", "")
	rawReview := get("REVIEW_ACCOUNTS", "")
	switch enabled, err := strconv.ParseBool(get("REVIEW_LOGIN_ENABLED", "false")); {
	case err != nil:
		errs = append(errs, errors.New("REVIEW_LOGIN_ENABLED true ya da false olmalı"))
	case enabled && c.IsDev():
		c.Warnings = append(c.Warnings, "REVIEW_LOGIN_ENABLED yalnızca staging ve production'da çalışır; dev'de yok sayıldı")
	case enabled && rawReview == "":
		errs = append(errs, errors.New("REVIEW_LOGIN_ENABLED=true iken REVIEW_ACCOUNTS gerekli"))
	case enabled:
		entries, err := review.ParseAccounts(rawReview)
		if err != nil {
			errs = append(errs, fmt.Errorf("REVIEW_ACCOUNTS: %w", err))
			break
		}
		// Tekrar eden ya da ardışık rakamlar ve test sunucusunun sabit kodu inceleme kodu olamaz.
		if weak := review.WeakEntries(review.Key(c.JWTSecret), entries, c.OTPTestCode); len(weak) > 0 {
			errs = append(errs, fmt.Errorf("REVIEW_ACCOUNTS[%d]: kod zayıf (tekrar eden ya da ardışık rakamlar ya da OTP_TEST_CODE); yenisini üret: go run ./cmd/review hmac", weak[0]))
			break
		}
		c.ReviewLoginEnabled, c.ReviewAccounts = true, entries
	case rawReview != "":
		c.Warnings = append(c.Warnings, "REVIEW_LOGIN_ENABLED kapalı; REVIEW_ACCOUNTS yok sayıldı")
	}
	switch {
	case c.ReviewLogin() && !c.EmailLoginAvailable():
		// Uygulama /v1/config email=false iken e-posta girişini gizler: inceleme hesabı kullanılamaz.
		warnOrAlert("inceleme hesabı açık ama e-postayla giriş kapalı (RESEND_API_KEY boş): /v1/config email=false, uygulama e-posta girişini gizler ve App Review inceleme hesabıyla giremez")
	case c.IsProduction() && !c.ReviewLogin():
		c.Warnings = append(c.Warnings, "REVIEW_LOGIN_ENABLED kapalı: App Review için inceleme hesabı yok")
	}

	// Uygulamaya yayımlanan ayarlar (GET /v1/config).
	c.MinAppVersion = get("MIN_APP_VERSION", DefaultMinAppVersion)
	if !appVersionRE.MatchString(c.MinAppVersion) {
		errs = append(errs, fmt.Errorf(`MIN_APP_VERSION "1.0" ya da "1.2.3" biçiminde olmalı (şu an %q)`, c.MinAppVersion))
	}
	c.SupportURL = get("SUPPORT_URL", DefaultSupportURL)
	if u, err := url.Parse(c.SupportURL); err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		errs = append(errs, fmt.Errorf("SUPPORT_URL https:// ile başlayan tam adres olmalı (ör. %s)", DefaultSupportURL))
	}

	// App Store abonelikleri.
	c.AppStoreBundleID = get("APPSTORE_BUNDLE_ID", c.AppleBundleID)
	if envs, err := parseAppStoreEnvironments(get("APPSTORE_ENVIRONMENTS", defaultAppStoreEnvironments(c.Env)), c.Env); err != nil {
		errs = append(errs, err)
	} else {
		c.AppStoreEnvironments = envs
	}
	if raw := get("APPSTORE_APP_APPLE_ID", ""); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err != nil || id <= 0 {
			errs = append(errs, errors.New("APPSTORE_APP_APPLE_ID App Store Connect'teki sayısal uygulama kimliği olmalı (ör. 6739012345)"))
		} else {
			c.AppStoreAppAppleID = id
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

// weakWords belgelerdeki ve örnek dosyalardaki yer tutucuların parçaları; sırda
// geçiyorsa sır elle yazılmış ya da örnekten kopyalanmış demektir.
var weakWords = []string{"replace", "changeme", "change-me", "change_me", "example", "placeholder", "password", "secret", "yabidi"}

// minDistinctSecretChars sırda en az farklı karakter sayısı. Rastgele 32 hex
// karakterde beklenen ~14'tür; "aaaa…", "abab…" gibi değerler bunun çok altındadır.
const minDistinctSecretChars = 8

// WeakSecret sırrın tahmin edilebilir olduğunu gösteren nedeni verir; güçlüyse
// boş döner. Kurallar kaba ama ucuzdur ve rastgele üretilmiş bir sırrı
// (openssl rand -base64 48 ya da -hex 32) pratikte hiç reddetmez: belgelerdeki
// örnek sözcükler, az sayıda farklı karakter, kısa bir parçanın tekrarı
// ("abc123abc123…") ve uzun ardışık dizi ("abcdefgh…", "98765…"). Uzunluk ayrıca
// denetlenir (MinJWTSecretLen).
func WeakSecret(s string) string {
	lower := strings.ToLower(s)
	for _, w := range weakWords {
		if strings.Contains(lower, w) {
			return fmt.Sprintf("%q içeriyor", w)
		}
	}
	distinct := map[byte]bool{}
	for i := 0; i < len(s); i++ {
		distinct[s[i]] = true
	}
	if len(distinct) < minDistinctSecretChars {
		return fmt.Sprintf("yalnızca %d farklı karakter", len(distinct))
	}
	if p := period(s); p > 0 && p <= len(s)/2 {
		return "kısa bir parçanın tekrarı"
	}
	if run := longestStepRun(s); run >= 12 || run >= len(s)/2 {
		return "ardışık karakter dizisi"
	}
	return ""
}

// period s'nin en kısa tekrar boyudur (s[i] == s[i-p]); tekrar yoksa 0.
func period(s string) int {
	for p := 1; p < len(s); p++ {
		ok := true
		for i := p; i < len(s); i++ {
			if s[i] != s[i-p] {
				ok = false
				break
			}
		}
		if ok {
			return p
		}
	}
	return 0
}

// longestStepRun art arda +1 ya da −1 adımla ilerleyen en uzun karakter dizisi.
func longestStepRun(s string) int {
	best, run, step := 1, 1, 0
	for i := 1; i < len(s); i++ {
		d := int(s[i]) - int(s[i-1])
		switch {
		case (d == 1 || d == -1) && d == step:
			run++
		case d == 1 || d == -1:
			run, step = 2, d
		default:
			run, step = 1, 0
		}
		best = max(best, run)
	}
	return best
}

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
