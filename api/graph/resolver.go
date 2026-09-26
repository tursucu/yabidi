// Package graph GraphQL v0 yüzeyidir (gqlgen, şema önce).
//
// Her çözücü bağlamdaki kullanıcıyla (httpx.PrincipalFrom) çalışır ve depoya
// her zaman userID verir.
package graph

//go:generate go run github.com/99designs/gqlgen generate

import (
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Resolver bağımlılıkları taşır.
type Resolver struct {
	Store store.Store
	Now   func() time.Time
}

func (r *Resolver) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
