package graph

import (
	"context"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/store"
)

// billing hak servisidir; Resolver'da verilmediyse (testler) depodan okuyan bir
// servis kurulur: ücretsiz planın sınırı 0 görünür.
func (r *Resolver) billing() *billing.Service {
	if r.Billing != nil {
		return r.Billing
	}
	return &billing.Service{Store: r.Store, Now: r.Now}
}

// entitlement kullanıcının hakkıdır (User alanları yalnızca oturumdaki kullanıcı için çözülür: me, updateMyName).
func (r *userResolver) entitlement(ctx context.Context, obj *model.User) (billing.Entitlement, error) {
	userID, err := store.ParseID(obj.ID)
	if err != nil {
		return billing.Entitlement{Plan: billing.PlanFree}, notFound(ctx)
	}
	e, err := r.billing().Entitlement(ctx, userID)
	if err != nil {
		return billing.Entitlement{Plan: billing.PlanFree}, internal(ctx, err)
	}
	return e, nil
}

func toAppStoreSubscription(v *billing.SubscriptionView) *model.AppStoreSubscription {
	return &model.AppStoreSubscription{
		ProductID:            v.ProductID,
		Status:               model.SubscriptionStatus(v.Status),
		ExpiresAt:            v.ExpiresAt,
		GracePeriodExpiresAt: v.GracePeriodExpiresAt,
		IsTrial:              v.IsTrial,
		TrialUsed:            v.TrialUsed,
		WillRenew:            v.WillRenew,
		AutoRenewProductID:   v.AutoRenewProductID,
		Environment:          model.StoreEnvironment(v.Environment),
	}
}
