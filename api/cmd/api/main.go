// Komut api yabidi API sunucusudur.
//
//	GET  /healthz                      canlılık (+ mongo ve ai durumu)
//	GET  /readyz                       hazır olma (mongo yoksa 503)
//	POST /v1/auth/apple|google         giriş
//	POST /v1/auth/email/start|verify   e-postayla kodlu giriş
//	POST /v1/auth/refresh|logout       token döndürme, çıkış
//	POST /v1/me/email/start|verify     e-posta adresini kodla değiştirme
//	GET|PUT|DELETE /v1/me/photo        profil fotoğrafı
//	POST /v1/chat                      sohbet (application/x-ndjson akışı)
//	POST /v1/chat/memory/extract       hafıza çıkarımı
//	POST /v1/billing/transactions      App Store işlemi (StoreKit 2 JWS) → hak
//	POST /v1/webhooks/appstore         App Store Server Notifications V2 (kimliksiz, Apple imzalı)
//	POST /graphql                      GraphQL (GET /playground yalnızca dev)
//	POST /v1/auth/widget-token         widget token'ı (erişim token'ıyla)
//	GET  /v1/widget/summary            widget özeti (yalnızca widget token'ıyla)
//	POST /v1/dev/notifications/run     zamanlı işleri ve hatırlatmaları hemen çalıştırır (yalnızca dev)
//
// Süreç ayrıca otomatik hatırlatma döngüsünü çalıştırır (REMINDER_INTERVAL);
// her turda önce zamanlı işler (internal/jobs), sonra hatırlatmalar. Ondan
// bağımsız olarak, sohbete eklenen belgelerin maskelenmiş metnini 24 saat
// sonra siler: açılışta ve saatte bir (internal/chat/retention.go).
// -healthcheck bayrağı Docker HEALTHCHECK içindir (imajda kabuk yok).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // IANA saat dilimleri ikilide: imajda zoneinfo olmasa da hatırlatmalar yerel saatle hesaplanır

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/config"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/jobs"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/photo"
	"github.com/tursucu/yabidi/api/internal/push"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "sağlık kontrolü yap ve çık (Docker HEALTHCHECK)")
	flag.Parse()
	if *healthcheck {
		os.Exit(runHealthcheck())
	}
	if err := run(); err != nil {
		slog.Error("sunucu durdu", "err", err)
		os.Exit(1)
	}
}

func runHealthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("yapılandırma: %w", err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	for _, w := range cfg.Warnings {
		logger.Warn(w)
	}
	// Canlıda bir özelliği kapatan eksik ayarlar: ERROR ve "alert" alanıyla (deploy.sh gösterir).
	for _, a := range cfg.Alerts {
		logger.Error("CANLI UYARI: "+a, "alert", true)
	}
	logger.Info("yapılandırma", "config", cfg.String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := connect(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close(context.Background()) }()
	schemaCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	err = st.EnsureSchema(schemaCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("şema: %w", err)
	}

	var ai *anthropic.Client
	if cfg.AIEnabled() {
		opts := []option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(cfg.AnthropicAPIKey)}
		if cfg.AnthropicBaseURL != "" {
			opts = append(opts, option.WithBaseURL(cfg.AnthropicBaseURL))
		}
		if cfg.AnthropicWorkspaceID != "" {
			opts = append(opts, option.WithHeader("anthropic-workspace-id", cfg.AnthropicWorkspaceID))
		}
		c := anthropic.NewClient(opts...)
		ai = &c
	}

	authSvc := &auth.Service{
		Store:      st,
		Apple:      &auth.AppleVerifier{JWKS: auth.NewJWKS(cfg.AppleJWKSURL), BundleID: cfg.AppleBundleID},
		Google:     &auth.GoogleVerifier{JWKS: auth.NewJWKS(cfg.GoogleJWKSURL), ClientIDs: cfg.GoogleClientIDs},
		Secret:     cfg.JWTSecret,
		AccessTTL:  cfg.AccessTTL,
		RefreshTTL: cfg.RefreshTTL,
		// Google girişinde profil resmi bizim veritabanımıza alınır (yalnızca …googleusercontent.com, 5 sn, 1 MB).
		Photos: &photo.Fetcher{},
		Logger: logger,
	}
	if cfg.DevTokenEnabled() {
		authSvc.DevToken = cfg.DevToken
	}
	memSvc := &memory.Service{Store: st, AI: ai, Model: cfg.MemoryModel, Logger: logger}
	// App Store abonelikleri: imzalar gömülü Apple Root CA - G3'e zincirlenir (internal/billing).
	// İnceleme hesabı (users.reviewAccount) abonelik olmadan Premium sayılır.
	if _, err := billing.AppleRoots(); err != nil {
		return err
	}
	billingSvc := &billing.Service{
		Store: st,
		Verifier: &billing.Verifier{BundleID: cfg.AppStoreBundleID, AppAppleID: cfg.AppStoreAppAppleID,
			Environments: cfg.AppStoreEnvironments},
		FreeAIMessagesPerMonth: cfg.FreeAIMessagesPerMonth,
		Logger:                 logger,
	}
	chatHandler := &chat.Handler{
		Store: st, AI: ai, Model: cfg.ChatModel, Effort: cfg.ChatEffort, MaxTokens: cfg.ChatMaxTokens,
		Logger: logger,
		// Premium sınırsızdır; karar yalnızca sunucuda (billing.Service.IsPremium).
		Quota: &chat.Quota{FreePerMonth: cfg.FreeAIMessagesPerMonth, IsPremium: billingSvc.IsPremium},
	}
	if ai != nil {
		chatHandler.Memory, chatHandler.MemoryEvery = memSvc, 6
	}

	// E-postayla giriş kodları. Sağlayıcı yoksa dev'de kod günlüğe yazılır; dev
	// dışında uç 503 döner (gönderici nil). Test sunucusunda (OTP_TEST_CODE)
	// sağlayıcı olsa da hiçbir şey gönderilmez.
	codes := otp.NewService(st, cfg.JWTSecret)
	if cfg.OTPTestMode() {
		codes.TestCode = cfg.OTPTestCode // yalnızca staging: kod gönderilmez, sabit kod geçer
	}
	authSvc.Codes = codes
	// App Review inceleme hesapları: yalnızca listedeki adresler sabit koduyla, e-posta gönderilmeden girer.
	if cfg.ReviewLogin() {
		authSvc.Review = review.NewAllowlist(cfg.JWTSecret, cfg.ReviewAccounts)
		// Girişte örnek veri (review.go): veri seti yoksa sunucu açılmaz.
		seeder, err := newReviewSeeder(cfg, st, logger)
		if err != nil {
			return err
		}
		authSvc.ReviewSeeder = seeder
	}
	switch {
	case cfg.MailEnabled():
		authSvc.Mailer = &sender.Resend{APIKey: cfg.ResendAPIKey, From: cfg.MailFrom}
	case cfg.IsDev():
		authSvc.Mailer = sender.DevMailer{Logger: logger}
	}

	// Sign in with Apple: girişte yenileme token'ı alınır, hesap silinince Apple'da iptal edilir (apple.go).
	appleTokens, err := startAppleTokens(ctx, cfg, st, logger)
	if err != nil {
		return err
	}
	if appleTokens != nil {
		authSvc.AppleTokens = appleTokens
	}

	pusher, err := newPusher(cfg, logger)
	if err != nil {
		return err
	}
	scheduler := &reminder.Scheduler{Store: st, Push: pusher, Interval: cfg.ReminderInterval, Logger: logger,
		Jobs: &jobs.Runner{Store: st, Logger: logger}}
	scheduler.Start(ctx)
	// Belge metni 24 saat sonra silinir; REMINDER_INTERVAL=0 iken de çalışır.
	(&chat.DocumentPurger{Store: st, Logger: logger}).Start(ctx)

	mux := (&server{
		dev: cfg.IsDev(), ai: cfg.AIEnabled(), store: st, auth: authSvc, chat: chatHandler,
		memory: memSvc, graphql: graph.NewHandler(&graph.Resolver{Store: st, AccountDeleted: accountDeletedHook(appleTokens), Billing: billingSvc}, cfg.IsDev()), reminders: scheduler,
		client:  newClientConfig(cfg),
		billing: billingSvc,
	}).routes()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.Chain(mux, trustProxies(cfg.TrustedProxies), httpx.RequestID, httpx.AccessLog(logger), httpx.Recover(logger), httpx.SecurityHeaders),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    16 << 10,
		// WriteTimeout yok: sohbet akışı uzun sürebilir; akış kendi yazma
		// süresini ResponseController ile her satırda uzatır.
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	logger.Info("dinleniyor", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// connect Mongo hazır olana kadar kısa aralıklarla dener (en çok 60 sn).
func connect(ctx context.Context, cfg config.Config, logger *slog.Logger) (*mongostore.Store, error) {
	deadline := time.Now().Add(60 * time.Second)
	for {
		st, err := mongostore.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase)
		if err == nil {
			return st, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, fmt.Errorf("mongo: %w", err)
		}
		logger.Warn("mongo bekleniyor", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// newPusher anlık bildirim göndericisini seçer: APNs ayarı varsa APNs, yoksa
// dev'de günlük, dev dışında hiçbir şey (uygulama içi bildirim yine yazılır).
func newPusher(cfg config.Config, logger *slog.Logger) (push.Sender, error) {
	switch {
	case cfg.APNSEnabled():
		key, err := push.LoadKey(cfg.APNSKeyFile)
		if err != nil {
			return nil, err
		}
		return push.NewAPNs(push.APNsConfig{KeyID: cfg.APNSKeyID, TeamID: cfg.APNSTeamID, Topic: cfg.APNSTopic, Key: key})
	case cfg.IsDev():
		return push.LogSender{Logger: logger}, nil
	default:
		return push.Disabled{}, nil
	}
}

type healthHandler struct {
	store interface{ Ping(context.Context) error }
	ai    bool
}

type healthBody struct {
	Status string `json:"status"`
	Mongo  string `json:"mongo"`
	AI     string `json:"ai"`
}

func (h *healthHandler) check(ctx context.Context) healthBody {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	body := healthBody{Status: "ok", Mongo: "ok", AI: "configured"}
	if err := h.store.Ping(ctx); err != nil {
		body.Status, body.Mongo = "degraded", "down"
	}
	if !h.ai {
		body.AI = "missing"
	}
	return body
}

// live süreç ayaktaysa 200 döner; bileşen durumlarını da yazar.
func (h *healthHandler) live(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, h.check(r.Context()))
}

// ready Mongo'ya ulaşılamıyorsa 503 döner.
func (h *healthHandler) ready(w http.ResponseWriter, r *http.Request) {
	body := h.check(r.Context())
	status := http.StatusOK
	if body.Mongo != "ok" {
		status = http.StatusServiceUnavailable
	}
	httpx.WriteJSON(w, status, body)
}
