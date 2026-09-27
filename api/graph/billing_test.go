package graph

import (
	"context"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/store"
)

const billingFields = `{ me { plan appAccountToken aiQuota { used limit resetsAt }
	subscription { productId status expiresAt gracePeriodExpiresAt isTrial trialUsed willRenew autoRenewProductId environment } } }`

// me'nin abonelik alanları: kayıt yoksa FREE ve null; token'lı kayıt kullanıcıya görünür, durum ve kota sunucudan.
func TestMeBillingFields(t *testing.T) {
	h, st, u, _ := setup(t, false)
	res := query(t, h, u.ID, billingFields, nil)
	if len(res.Errors) > 0 {
		t.Fatalf("me: %+v", res.Errors)
	}
	me := res.Data["me"].(map[string]any)
	if me["plan"] != "FREE" || me["subscription"] != nil || me["appAccountToken"] != store.AppAccountToken(u.ID) {
		t.Fatalf("ücretsiz: %v", me)
	}
	// Resolver'da servis yoksa ücretsiz sınır 0 görünür (sunucuda FREE_AI_MESSAGES_PER_MONTH verilir).
	if q := me["aiQuota"].(map[string]any); q["limit"] != float64(0) || q["used"] != float64(0) {
		t.Fatalf("kota: %v", q)
	}

	expires := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Millisecond)
	if _, err := st.PutSubscription(context.Background(), store.Subscription{
		Environment: store.StoreEnvSandbox, OriginalTransactionID: "1", AppAccountToken: store.AppAccountToken(u.ID),
		ProductID: billing.ProductYearly, TransactionID: "1", PurchaseDate: now, ExpiresAt: expires, IsTrial: true, TrialUsed: true,
		AutoRenew: true, AutoRenewProductID: billing.ProductMonthly, Status: store.SubscriptionActive, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	res = query(t, NewHandler(&Resolver{Store: st, Billing: &billing.Service{Store: st, FreeAIMessagesPerMonth: 10}}, false),
		u.ID, billingFields, nil)
	if len(res.Errors) > 0 {
		t.Fatalf("me: %+v", res.Errors)
	}
	me = res.Data["me"].(map[string]any)
	sub := me["subscription"].(map[string]any)
	if me["plan"] != "PREMIUM" || sub["status"] != "ACTIVE" || sub["isTrial"] != true || sub["willRenew"] != true ||
		sub["autoRenewProductId"] != billing.ProductMonthly || sub["environment"] != "SANDBOX" || sub["gracePeriodExpiresAt"] != nil ||
		sub["expiresAt"] != expires.Format(time.RFC3339Nano) || me["aiQuota"].(map[string]any)["limit"] != nil {
		t.Fatalf("Premium: %v", me)
	}
}
