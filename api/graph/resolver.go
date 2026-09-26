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
	// Rates TRY dışı tutarların kurları (para birimi → 1 birimin TRY karşılığı);
	// nil ise telefondaki sabit kurlar (calc.PhoneRates: USD 46.20, EUR 50.10).
	Rates calc.Rates
	// PhoneOptional true ise telefon doğrulaması istenmez (REQUIRE_PHONE_VERIFICATION=false,
	// v1 varsayılanı); false (sıfır değer) ise finans PHONE_VERIFICATION_REQUIRED döner.
	PhoneOptional bool
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
