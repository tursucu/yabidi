// Package graph GraphQL v0 yüzeyidir (gqlgen, şema önce).
//
// Her çözücü bağlamdaki kullanıcıyla (httpx.PrincipalFrom) çalışır ve depoya
// her zaman userID verir.
package graph

//go:generate go run github.com/99designs/gqlgen generate

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Resolver bağımlılıkları taşır.
type Resolver struct {
	Store store.Store
	Now   func() time.Time
	// DemoFixed doluysa finans görünümleri örnek veri modunun sabit serilerini
	// kullanır (spec/mock-view.json üretimi); gerçek sunucuda nil.
	DemoFixed *calc.Fixed
	// Rates kur tablosu (calc.Rates, TRY üzerinden); nil ise sabit kurlar
	// (calc.PhoneRates: USD 46.20, EUR 50.10, CAD 33.48). Toplamların tabanı
	// her kullanıcının profile.baseCurrency'sidir (loadBook: Rates.In).
	Rates calc.Rates
	// AccountDeleted deleteMyAccount başarıyla bitince çağrılır (nil olabilir):
	// Apple token iptal kuyruğunu hemen işletir (siwa.Service.Kick).
	AccountDeleted func(userID store.ID)
	// Billing abonelik hakkı ve sohbet kotası (me.plan, me.subscription, me.aiQuota) ve ücretsiz planın
	// sınırları (hedef, birden çok borcun planı; calc/limits.go); nil ise yalnızca depodan okuyan bir servis
	// kurulur (graph/billing.go).
	Billing *billing.Service
	// AllFeatures doluysa ücretsiz planın sınırları uygulanmaz: örnek görünüm (spec/mock-view*.json,
	// calc/demoexport; App Store ekran görüntüleri) ve sunucunun kendi yazdığı örnek veri (inceleme hesabının seti,
	// internal/seed) her özelliği gösterir. Gerçek sunucuda false: sınırlar Premium olmayan herkese uygulanır.
	AllFeatures bool
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
