// Package graph GraphQL v0 yüzeyidir (gqlgen, şema önce).
//
// Her çözücü bağlamdaki kullanıcıyla (httpx.PrincipalFrom) çalışır ve depoya
// her zaman userID verir.
package graph

//go:generate go run github.com/99designs/gqlgen generate

import (
	"time"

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
	// (calc.PhoneRates: USD 46.20, EUR 50.10, CAD 32.66). Toplamların tabanı
	// her kullanıcının profile.baseCurrency'sidir (ledger.Derive: Rates.In).
	Rates calc.Rates
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
