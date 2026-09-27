package billing

import (
	"encoding/json"
	"math"
	"strconv"
	"time"
)

// App Store'un imzalı yükleri (App Store Server API ve Server Notifications V2
// belgelerindeki adlarla). Yalnızca kullandığımız alanlar okunur.

// millis UNIX milisaniye zaman damgasıdır. App Store tam sayı, Xcode kesirli
// yazar (1697679936049.7297); ikisi de okunur. Boş ya da null sıfırdır.
type millis int64

func (m *millis) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` {
		*m = 0
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*m = millis(math.Floor(f))
	return nil
}

// Time UTC an; sıfırsa sıfır zaman.
func (m millis) Time() time.Time {
	if m == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(m)).UTC()
}

// ptr sıfırsa nil.
func (m millis) ptr() *time.Time {
	if m == 0 {
		return nil
	}
	t := m.Time()
	return &t
}

// İşlem türü: yalnızca otomatik yenilenen abonelik satıyoruz.
const typeAutoRenewable = "Auto-Renewable Subscription"

// Teklif türleri (offerType) ve indirim türü.
const (
	offerIntroductory = 1
	discountFreeTrial = "FREE_TRIAL"
)

// Transaction JWSTransactionDecodedPayload.
type Transaction struct {
	AppAccountToken             string `json:"appAccountToken"`
	BundleID                    string `json:"bundleId"`
	Environment                 string `json:"environment"`
	ExpiresDate                 millis `json:"expiresDate"`
	InAppOwnershipType          string `json:"inAppOwnershipType"`
	IsUpgraded                  bool   `json:"isUpgraded"`
	OfferDiscountType           string `json:"offerDiscountType"`
	OfferType                   int    `json:"offerType"`
	OriginalTransactionID       string `json:"originalTransactionId"`
	ProductID                   string `json:"productId"`
	PurchaseDate                millis `json:"purchaseDate"`
	RevocationDate              millis `json:"revocationDate"`
	RevocationReason            *int   `json:"revocationReason"`
	SignedDate                  millis `json:"signedDate"`
	Storefront                  string `json:"storefront"`
	SubscriptionGroupIdentifier string `json:"subscriptionGroupIdentifier"`
	TransactionID               string `json:"transactionId"`
	TransactionReason           string `json:"transactionReason"`
	Type                        string `json:"type"`
}

// isFreeTrial dönem ücretsiz deneme: tanıtım teklifi ve (biliniyorsa) indirim türü FREE_TRIAL.
func (t *Transaction) isFreeTrial() bool {
	return t.OfferType == offerIntroductory && (t.OfferDiscountType == "" || t.OfferDiscountType == discountFreeTrial)
}

// RenewalInfo JWSRenewalInfoDecodedPayload.
type RenewalInfo struct {
	AutoRenewProductID     string `json:"autoRenewProductId"`
	AutoRenewStatus        int    `json:"autoRenewStatus"`
	Environment            string `json:"environment"`
	ExpirationIntent       int    `json:"expirationIntent"`
	GracePeriodExpiresDate millis `json:"gracePeriodExpiresDate"`
	IsInBillingRetryPeriod bool   `json:"isInBillingRetryPeriod"`
	OriginalTransactionID  string `json:"originalTransactionId"`
	ProductID              string `json:"productId"`
	RenewalDate            millis `json:"renewalDate"`
	SignedDate             millis `json:"signedDate"`
}

// Notification ResponseBodyV2DecodedPayload (App Store Server Notifications V2).
type Notification struct {
	NotificationType string            `json:"notificationType"`
	Subtype          string            `json:"subtype"`
	NotificationUUID string            `json:"notificationUUID"`
	Version          string            `json:"version"`
	SignedDate       millis            `json:"signedDate"`
	Data             *NotificationData `json:"data"`
	// Summary (RENEWAL_EXTENSION/SUMMARY) ve externalPurchaseToken işlenmez.
	Summary json.RawMessage `json:"summary"`
}

// NotificationData bildirimin uygulama ve abonelik verisi.
type NotificationData struct {
	AppAppleID            int64  `json:"appAppleId"`
	BundleID              string `json:"bundleId"`
	BundleVersion         string `json:"bundleVersion"`
	Environment           string `json:"environment"`
	SignedTransactionInfo string `json:"signedTransactionInfo"`
	SignedRenewalInfo     string `json:"signedRenewalInfo"`
	// Status aboneliğin durumu: 1 etkin, 2 bitti, 3 ödeme yeniden deneniyor, 4 ek süre, 5 geri alındı.
	Status int `json:"status"`
}

// Bildirim türleri. Hepsi aynı yoldan işlenir: bildirimdeki imzalı işlem ve
// yenileme bilgisi kayda uygulanır (state.go); EXPIRED ve GRACE_PERIOD_EXPIRED
// ayrıca ek süreyi kapatır, TEST yalnızca günlüğe yazılır. Listede olmayan
// türler (DID_CHANGE_RENEWAL_PREF, REFUND_REVERSED, OFFER_REDEEMED…) de imzalı
// veriden uygulanır.
const (
	NotifySubscribed             = "SUBSCRIBED"
	NotifyDidRenew               = "DID_RENEW"
	NotifyDidChangeRenewalStatus = "DID_CHANGE_RENEWAL_STATUS"
	NotifyDidFailToRenew         = "DID_FAIL_TO_RENEW"
	NotifyGracePeriodExpired     = "GRACE_PERIOD_EXPIRED"
	NotifyExpired                = "EXPIRED"
	NotifyRefund                 = "REFUND"
	NotifyRevoke                 = "REVOKE"
	NotifyTest                   = "TEST"
)
