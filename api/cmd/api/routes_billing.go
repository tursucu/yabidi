package main

import (
	"net/http"

	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/httpx"
)

// billingRoutes App Store abonelik uçlarını bağlar (internal/billing,
// docs/decisions/pricing-and-subscriptions.md). Servis yoksa (testler) uçlar açılmaz.
//
//   - POST /v1/billing/transactions (Bearer): uygulamanın imzalı işlemi; kullanıcı başına dakikada 30.
//   - POST /v1/webhooks/appstore (kimliksiz): App Store Server Notifications V2. Yalnızca Apple'ın imzası
//     geçerlidir; Caddy'de anahtar kapısının tek istisnasıdır (deploy/Caddyfile). IP başına dakikada 300.
func (s *server) billingRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	if s.billing == nil {
		return
	}
	h := &billing.Handler{Service: s.billing}
	txLimit := httpx.RateLimit(httpx.NewRateLimiter(30, 10), "billing")
	mux.Handle("POST /v1/billing/transactions", requireAuth(txLimit(http.HandlerFunc(h.Transactions))))
	hookLimit := httpx.RateLimit(httpx.NewRateLimiter(300, 100), "appstore-webhook")
	mux.Handle("POST /v1/webhooks/appstore", hookLimit(http.HandlerFunc(h.Webhook)))
}

// chatQuota sohbetin kotası ve planı: Premium sınırsızdır ve birden çok borcun planı açıktır (IsPremium); App
// Review'un inceleme hesabı ücretsiz planda kalır, yalnızca kotadan muaftır (AIQuotaExempt). Karar yalnızca
// sunucudadır (docs/decisions/pricing-and-subscriptions.md).
func chatQuota(b *billing.Service, freePerMonth int) *chat.Quota {
	return &chat.Quota{FreePerMonth: freePerMonth, IsPremium: b.IsPremium, IsExempt: b.AIQuotaExempt}
}
