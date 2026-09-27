package main

import (
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/photo"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/widget"
)

// server uçların bağımlılıklarıdır; routes onları bağlar. Testler bellek
// deposuyla kurar (routes_test.go).
type server struct {
	dev       bool
	ai        bool
	store     store.Store
	auth      *auth.Service
	chat      http.Handler
	memory    *memory.Service
	graphql   http.Handler
	reminders *reminder.Scheduler
	// client GET /v1/config yanıtı (client_config.go).
	client  clientConfig
	billing *billing.Service // App Store abonelikleri (routes_billing.go); nil ise uçlar yok
}

// routes uçları ve sınırlarını bağlar. Sınırlar bellek içidir (tek örnek).
func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	health := &healthHandler{store: s.store, ai: s.ai}
	mux.HandleFunc("GET /healthz", health.live)
	mux.HandleFunc("GET /readyz", health.ready)
	s.clientConfigRoutes(mux)

	authHandler := &auth.Handler{Service: s.auth}
	authLimit := httpx.RateLimit(httpx.NewRateLimiter(30, 10), "auth")
	mux.Handle("POST /v1/auth/apple", authLimit(http.HandlerFunc(authHandler.Apple)))
	mux.Handle("POST /v1/auth/google", authLimit(http.HandlerFunc(authHandler.Google)))
	mux.Handle("POST /v1/auth/refresh", authLimit(http.HandlerFunc(authHandler.Refresh)))
	mux.Handle("POST /v1/auth/logout", authLimit(http.HandlerFunc(authHandler.Logout)))

	// Kod istekleri IP başına saatte en çok 20 (adres başına sınır otp'de).
	// Doğrulama denemeleri kod başına 5 hakla sınırlıdır; uç ayrıca dakikada 30.
	emailStartLimit := httpx.RateLimitCode(httpx.NewRateLimiterPer(20, time.Hour), "email-start", "too_many_requests")
	emailVerifyLimit := httpx.RateLimitCode(httpx.NewRateLimiter(30, 10), "email-verify", "too_many_requests")
	mux.Handle("POST /v1/auth/email/start", emailStartLimit(http.HandlerFunc(authHandler.EmailStart)))
	mux.Handle("POST /v1/auth/email/verify", emailVerifyLimit(http.HandlerFunc(authHandler.EmailVerify)))

	requireAuth := httpx.RequireAuth(s.auth)

	// E-posta değişikliği: kod kuralları ve sınırlar e-postayla girişteki gibidir (otp);
	// uçlar oturum ister, sınır kullanıcı başınadır.
	changeStartLimit := httpx.RateLimitCode(httpx.NewRateLimiterPer(20, time.Hour), "email-change-start", "too_many_requests")
	changeVerifyLimit := httpx.RateLimitCode(httpx.NewRateLimiter(30, 10), "email-change-verify", "too_many_requests")
	mux.Handle("POST /v1/me/email/start", requireAuth(changeStartLimit(http.HandlerFunc(authHandler.EmailChangeStart))))
	mux.Handle("POST /v1/me/email/verify", requireAuth(changeVerifyLimit(http.HandlerFunc(authHandler.EmailChangeVerify))))

	// Profil fotoğrafı: yükleme en çok 1 MB (photo.MaxBytes; Caddy'nin sınırı 2 MiB). Yükleme resmi
	// çözüp yeniden kodladığı için okumadan sıkı sınırlıdır.
	photos := &photo.Handler{Store: s.store}
	photoRead := httpx.RateLimit(httpx.NewRateLimiter(120, 30), "photo-read")
	photoWrite := httpx.RateLimit(httpx.NewRateLimiter(20, 10), "photo-write")
	mux.Handle("GET /v1/me/photo", requireAuth(photoRead(http.HandlerFunc(photos.Get))))
	mux.Handle("PUT /v1/me/photo", requireAuth(photoWrite(http.HandlerFunc(photos.Put))))
	mux.Handle("DELETE /v1/me/photo", requireAuth(photoWrite(http.HandlerFunc(photos.Delete))))

	chatLimit := httpx.RateLimit(httpx.NewRateLimiter(20, 5), "chat")
	mux.Handle("POST /v1/chat", requireAuth(chatLimit(s.chat)))
	memoryLimit := httpx.RateLimit(httpx.NewRateLimiter(6, 3), "memory")
	mux.Handle("POST /v1/chat/memory/extract",
		requireAuth(memoryLimit(chat.RequireConsent(s.store, &memory.Handler{Service: s.memory}))))
	reportLimit := httpx.RateLimit(httpx.NewRateLimiter(10, 5), "chat-report")
	mux.Handle("POST /v1/chat/report", requireAuth(reportLimit(&chat.ReportHandler{Store: s.store})))
	// Yapay zeka veri paylaşımı onayı: sohbet ve hafıza çıkarımı onaysız 403 ai_consent_required.
	consent := &chat.ConsentHandler{Store: s.store}
	consentLimit := httpx.RateLimit(httpx.NewRateLimiter(30, 10), "ai-consent")
	mux.Handle("GET /v1/me/ai-consent", requireAuth(consentLimit(consent)))
	mux.Handle("POST /v1/me/ai-consent", requireAuth(consentLimit(consent)))
	mux.Handle("DELETE /v1/me/ai-consent", requireAuth(consentLimit(consent)))

	s.billingRoutes(mux, requireAuth)

	gqlLimit := httpx.RateLimit(httpx.NewRateLimiter(120, 30), "graphql")
	// 1 MB: syncFinance partisi en çok 500 kayıt taşır.
	mux.Handle("POST /graphql", requireAuth(gqlLimit(maxBody(1<<20, s.graphql))))

	// Widget'lar (docs/decisions/data-on-server.md › Widget'lar): uygulama token'ı erişim token'ıyla alır;
	// özet ucu yalnızca widget token'ını kabul eder, widget token'ı başka hiçbir uçta geçmez.
	widgetTokenLimit := httpx.RateLimit(httpx.NewRateLimiter(10, 5), "widget-token")
	mux.Handle("POST /v1/auth/widget-token", requireAuth(widgetTokenLimit(http.HandlerFunc(authHandler.WidgetToken))))
	requireWidget := httpx.RequireAuth(auth.WidgetAuthenticator{Service: s.auth})
	widgetLimit := httpx.RateLimit(httpx.NewRateLimiter(30, 20), "widget")
	// Rates graph.Resolver'daki gibi boş (calc.PhoneRates): rakamlar financeView'la aynı kalır.
	mux.Handle("GET /v1/widget/summary", requireWidget(widgetLimit(&widget.Handler{Store: s.store})))
	if s.dev {
		mux.Handle("GET /playground", playground.Handler("yabidi GraphQL", "/graphql"))
		mux.Handle("POST /v1/dev/notifications/run", requireAuth(&reminder.DevHandler{Scheduler: s.reminders}))
	}
	return mux
}

func maxBody(n int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}
