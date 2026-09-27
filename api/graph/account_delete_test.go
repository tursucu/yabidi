package graph

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// deleteMyAccount Apple token'ını iptal kuyruğuna bırakır ve kancayı çağırır
// (siwa kuyruğu hemen işletir); iptal silmeyi beklemez.
func TestDeleteMyAccountQueuesAppleRevocation(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderApple, "001234.delete", store.Profile{}, now)
	if err := st.PutAppleToken(ctx, store.AppleToken{UserID: u.ID, Sealed: "v1.sealed", UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	var deleted []store.ID
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now },
		AccountDeleted: func(id store.ID) { deleted = append(deleted, id) }}, false)

	res := query(t, h, u.ID, `mutation { deleteMyAccount }`, nil)
	if len(res.Errors) > 0 || res.Data["deleteMyAccount"] != true {
		t.Fatalf("silme: %+v", res)
	}
	if len(deleted) != 1 || deleted[0] != u.ID {
		t.Fatalf("kanca çağrılmalı: %v", deleted)
	}
	if _, err := st.GetUser(ctx, u.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("kullanıcı silinmeli: %v", err)
	}
	jobs, err := st.DueAppleRevocations(ctx, time.Now().Add(time.Hour), 10)
	if err != nil || len(jobs) != 1 || jobs[0].ID != u.ID || jobs[0].Sealed != "v1.sealed" {
		t.Fatalf("iptal kuyruğu: %+v %v", jobs, err)
	}
	// Kanca yoksa da silme çalışır.
	other, _ := st.UpsertUser(ctx, store.ProviderEmail, "kisi@ornek.com", store.Profile{}, now)
	h = NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }}, false)
	if res := query(t, h, other.ID, `mutation { deleteMyAccount }`, nil); len(res.Errors) > 0 || res.Data["deleteMyAccount"] != true {
		t.Fatalf("kancasız silme: %+v", res)
	}
}
