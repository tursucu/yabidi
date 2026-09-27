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
	// Rates TRY dışı tutarların kurları (para birimi → 1 birimin TRY karşılığı);
	// nil ise telefondaki sabit kurlar (calc.PhoneRates: USD 46.20, EUR 50.10).
	Rates calc.Rates
	// Billing abonelik hakkı ve sohbet kotası (me.plan, me.subscription, me.aiQuota);
	// nil ise yalnızca depodan okuyan bir servis kurulur (graph/billing.go).
	Billing *billing.Service
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
