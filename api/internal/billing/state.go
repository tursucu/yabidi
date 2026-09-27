package billing

import (
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Abonelik kaydının kuralları (saf işlevler). İmzalı veri sırasız gelebilir:
// uygulama eski bir işlemi yeni bildirimden sonra gönderebilir, Apple bildirimi
// yeniden deneyebilir. Kural: kayıtta her zaman en yeni dönem durur.
//   - İşlem: satın alma anı daha yeni (ya da aynı anda bitişi daha geç) ise yeni
//     dönemdir ve kaydın yerini alır. Aynı işlemin daha yeni imzalısı yalnızca
//     iade bilgisini günceller (REFUND, REVOKE, REFUND_REVERSED). Eski dönem
//     yok sayılır; yalnızca "deneme kullanıldı" bilgisi eklenir.
//   - Yenileme bilgisi: imza anı daha yeniyse otomatik yenileme, ek süre ve
//     ödeme denemesi alanlarının yerini alır.

// applyTransaction işlemi kayda uygular. Yeni dönemse true.
func applyTransaction(rec *store.Subscription, tx *Transaction) bool {
	if tx.OfferType == offerIntroductory {
		rec.TrialUsed = true
	}
	purchase, expires, signed := tx.PurchaseDate.Time(), tx.ExpiresDate.Time(), tx.SignedDate.Time()
	newer := rec.TransactionID == "" || purchase.After(rec.PurchaseDate) ||
		(purchase.Equal(rec.PurchaseDate) && tx.TransactionID != rec.TransactionID && expires.After(rec.ExpiresAt))
	switch {
	case newer:
		rec.TransactionID = tx.TransactionID
		rec.ProductID = tx.ProductID
		rec.PurchaseDate = purchase
		rec.ExpiresAt = expires
		rec.IsTrial = tx.isFreeTrial()
		rec.RevokedAt, rec.RevocationReason = tx.RevocationDate.ptr(), tx.RevocationReason
		rec.TransactionSignedAt = signed
		if token := strings.ToLower(tx.AppAccountToken); token != "" && token != rec.AppAccountToken {
			// Zincir başka bir hesaba geçti (aynı Apple hesabıyla başka kullanıcı yeniden abone oldu):
			// eski bağ kalkar, sahip yeni token'dır.
			rec.AppAccountToken = token
			rec.UserID = nil
		}
		if rec.RenewalSignedAt.Before(purchase) {
			// Eldeki yenileme bilgisi yeni dönemden eski: yeni dönem ödendi, yenileme bu ürünle açıktır.
			// Gerçek yenileme bilgisi gelince (aynı istekte ya da bildirimde) yerini alır.
			rec.AutoRenew, rec.AutoRenewProductID = true, tx.ProductID
			rec.GracePeriodExpiresAt, rec.BillingRetry, rec.ExpirationIntent = nil, false, 0
		}
		return true
	case tx.TransactionID == rec.TransactionID && !signed.Before(rec.TransactionSignedAt):
		rec.RevokedAt, rec.RevocationReason = tx.RevocationDate.ptr(), tx.RevocationReason
		rec.TransactionSignedAt = signed
		if exp := tx.ExpiresDate.Time(); !exp.IsZero() {
			rec.ExpiresAt = exp
		}
	}
	return false
}

// applyRenewal yenileme bilgisini kayda uygular (daha yeni imzalıysa).
func applyRenewal(rec *store.Subscription, ri *RenewalInfo) {
	signed := ri.SignedDate.Time()
	if signed.Before(rec.RenewalSignedAt) {
		return
	}
	rec.AutoRenew = ri.AutoRenewStatus == 1
	rec.AutoRenewProductID = ri.AutoRenewProductID
	rec.GracePeriodExpiresAt = ri.GracePeriodExpiresDate.ptr()
	rec.BillingRetry = ri.IsInBillingRetryPeriod
	rec.ExpirationIntent = ri.ExpirationIntent
	rec.RenewalSignedAt = signed
}

// effectiveStatus kaydın now anındaki durumu. Bildirim gelmese de süre dolunca biter.
func effectiveStatus(rec store.Subscription, now time.Time) string {
	switch {
	case rec.RevokedAt != nil:
		return store.SubscriptionRevoked
	case now.Before(rec.ExpiresAt):
		return store.SubscriptionActive
	case rec.GracePeriodExpiresAt != nil && now.Before(*rec.GracePeriodExpiresAt):
		return store.SubscriptionGracePeriod
	case rec.BillingRetry:
		return store.SubscriptionBillingRetry
	default:
		return store.SubscriptionExpired
	}
}

// grantsPremium durum Premium veriyorsa true: dönem sürüyor ya da Apple'ın ek süresi (ödeme sorunu) içinde.
func grantsPremium(status string) bool {
	return status == store.SubscriptionActive || status == store.SubscriptionGracePeriod
}
