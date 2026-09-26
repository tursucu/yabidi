package main

import (
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/phone"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/store"
)

// server uçların bağımlılıklarıdır; routes onları bağlar. Testler bellek
// deposuyla kurar (routes_test.go).
type server struct {
	dev       bool
	ai        bool
	store     store.Store
	auth      *auth.Service
	phone     *phone.Service
	chat      http.Handler
	memory    *memory.Service
	graphql   http.Handler
	reminders *reminder.Scheduler
	// phoneOptional true ise /v1/chat telefon doğrulaması istemez (REQUIRE_PHONE_VERIFICATION=false).
	phoneOptional bool
}

// routes uçları ve sınırlarını bağlar. Sınırlar bellek içidir (tek örnek).
func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	health := &healthHandler{store: s.store, ai: s.ai}
	mux.HandleFunc("GET /healthz", health.live)
	mux.HandleFunc("GET /readyz", health.ready)

	authHandler := &auth.Handler{Service: s.auth}
	authLimit := httpx.RateLimit(httpx.NewRateLimiter(30, 10), "auth")
	mux.Handle("POST /v1/auth/apple", authLimit(http.HandlerFunc(authHandler.Apple)))
	mux.Handle("POST /v1/auth/google", authLimit(http.HandlerFunc(authHandler.Google)))
	mux.Handle("POST /v1/auth/refresh", authLimit(http.HandlerFunc(authHandler.Refresh)))
	mux.Handle("POST /v1/auth/logout", authLimit(http.HandlerFunc(authHandler.Logout)))

	// Kod istekleri IP başına saatte en çok 20 (adres ya da numara başına sınır otp'de).
	// Doğrulama denemeleri kod başına 5 hakla sınırlıdır; uç ayrıca dakikada 30.
	emailStartLimit := httpx.RateLimitCode(httpx.NewRateLimiterPer(20, time.Hour), "email-start", "too_many_requests")
	emailVerifyLimit := httpx.RateLimitCode(httpx.NewRateLimiter(30, 10), "email-verify", "too_many_requests")
	mux.Handle("POST /v1/auth/email/start", emailStartLimit(http.HandlerFunc(authHandler.EmailStart)))
	mux.Handle("POST /v1/auth/email/verify", emailVerifyLimit(http.HandlerFunc(authHandler.EmailVerify)))

	requireAuth := httpx.RequireAuth(s.auth)
	requirePhone := phone.Require(s.store)
	if s.phoneOptional {
		requirePhone = func(next http.Handler) http.Handler { return next }
	}

	// Telefon: IP sınırı oturumdan önce (IP'ye göre), kullanıcı sınırı sonra
	// (tek hesabın farklı IP ve numaralarla SMS göndertmesini de keser).
	phoneHandler := &phone.Handler{Service: s.phone}
	phoneIPLimit := httpx.RateLimitCode(httpx.NewRateLimiterPer(20, time.Hour), "phone-start-ip", "too_many_requests")
	phoneUserLimit := httpx.RateLimitCode(httpx.NewRateLimiterPer(10, time.Hour), "phone-start-user", "too_many_requests")
	phoneVerifyLimit := httpx.RateLimitCode(httpx.NewRateLimiter(30, 10), "phone-verify", "too_many_requests")
	mux.Handle("POST /v1/phone/start", phoneIPLimit(requireAuth(phoneUserLimit(http.HandlerFunc(phoneHandler.Start)))))
	mux.Handle("POST /v1/phone/verify", requireAuth(phoneVerifyLimit(http.HandlerFunc(phoneHandler.Verify))))

	chatLimit := httpx.RateLimit(httpx.NewRateLimiter(20, 5), "chat")
	mux.Handle("POST /v1/chat", requireAuth(requirePhone(chatLimit(s.chat))))
	memoryLimit := httpx.RateLimit(httpx.NewRateLimiter(6, 3), "memory")
	mux.Handle("POST /v1/chat/memory/extract", requireAuth(memoryLimit(&memory.Handler{Service: s.memory})))

	gqlLimit := httpx.RateLimit(httpx.NewRateLimiter(120, 30), "graphql")
	// 1 MB: syncFinance partisi en çok 500 kayıt taşır.
	mux.Handle("POST /graphql", requireAuth(gqlLimit(maxBody(1<<20, s.graphql))))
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
