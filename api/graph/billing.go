package graph

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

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

// freePlan kullanıcıya ücretsiz planın sınırları uygulanır mı: Premium değilse (billing.Service.IsPremium; inceleme
// hesabı da ücretsiz plandadır). AllFeatures (örnek görünüm, sunucunun yazdığı örnek veri) sınırları kapatır. Hak
// okunamazsa hata döner; ücretsiz sayılıp özellik sessizce kilitlenmez.
func (r *Resolver) freePlan(ctx context.Context, userID store.ID) (bool, error) {
	if r.AllFeatures {
		return false, nil
	}
	premium, err := r.billing().IsPremium(ctx, userID)
	return !premium, err
}

// premiumRequired Premium'a ait işlem ücretsiz planda: PREMIUM_REQUIRED, extensions.feature ("goals" ya da
// "debtPlan"). Hiçbir şey yazılmaz; uygulama ödeme ekranını açar.
func premiumRequired(ctx context.Context, feature string) error {
	msg := map[string]string{
		featureGoals:    "Birden fazla açık hedef yabidi Premium'dadır.",
		featureDebtPlan: "Birden çok borcu birlikte planlamak yabidi Premium'dadır.",
	}[feature]
	return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: msg,
		Extensions: map[string]any{"code": "PREMIUM_REQUIRED", "feature": feature}}
}

// PREMIUM_REQUIRED hatasının özellikleri (extensions.feature).
const (
	featureGoals    = "goals"
	featureDebtPlan = "debtPlan"
)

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
