package store

import (
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"time"
)

// App Store abonelikleri (docs/decisions/pricing-and-subscriptions.md). Satın
// alma StoreKit 2 iledir; imzalı işlemi (JWS) internal/billing doğrular ve
// buraya yazar. Kayıt Apple'ın abonelik zinciri başınadır: (ortam, özgün
// işlem kimliği) tekildir; yenilemeler, plan değişiklikleri ve yeniden abone
// olmalar aynı kaydı günceller.
//
// Sahiplik: uygulama satın alırken appAccountToken olarak kullanıcının
// AppAccountToken'ını verir. Token'lı kayıt o token'ın kullanıcısınındır
// (UserID yalnızca bilgi içindir). Token'sız kayıt (App Store'da kod
// kullanımı gibi uygulama dışı satın alma) onu ilk gönderen oturumun
// kullanıcısına bağlanır (UserID). Hak kararı yalnızca sunucudadır.

// ErrConflict kayıt okunduğundan beri değişti (iyimser kilit); çağıran yeniden okuyup dener.
var ErrConflict = errors.New("store: kayıt değişti")

// App Store ortamları (işlemdeki environment alanı).
const (
	StoreEnvProduction = "Production"
	StoreEnvSandbox    = "Sandbox"
	// StoreEnvXcode Xcode'daki yerel StoreKit testidir; yalnızca dev sunucusu kabul eder.
	StoreEnvXcode = "Xcode"
)

// Subscription bir App Store abonelik zinciridir. Alanlar Apple'ın imzalı
// işleminden (JWSTransaction) ve yenileme bilgisinden (JWSRenewalInfo) gelir;
// hangi verinin daha yeni olduğu imza ve dönem tarihleriyle seçilir
// (internal/billing). Status yazılırken hesaplanan durumdur; okurken etkin
// durum yeniden hesaplanır (süre dolunca bildirim gelmese de).
type Subscription struct {
	ID ID `bson:"_id"`
	// Version iyimser kilittir: her yazmada bir artar (PutSubscription).
	Version               int64  `bson:"version"`
	Environment           string `bson:"environment"`
	OriginalTransactionID string `bson:"originalTransactionId"`
	// AppAccountToken en yeni token'lı işlemin appAccountToken'ı (küçük harf UUID); yoksa boş.
	AppAccountToken string `bson:"appAccountToken,omitempty"`
	// UserID kaydı gönderen kullanıcı: token'sız kayıtta sahiptir, token'lıda bilgi içindir.
	UserID *ID `bson:"userId,omitempty"`

	// En yeni dönemin işlemi.
	ProductID     string    `bson:"productId"`
	TransactionID string    `bson:"transactionId"`
	PurchaseDate  time.Time `bson:"purchaseDate"`
	ExpiresAt     time.Time `bson:"expiresAt"`
	// IsTrial geçerli dönem ücretsiz deneme (tanıtım teklifi).
	IsTrial bool `bson:"isTrial"`
	// TrialUsed zincirde tanıtım teklifi kullanıldı.
	TrialUsed bool `bson:"trialUsed"`
	// RevokedAt geçerli işlem iade edildi ya da Apple geri aldı.
	RevokedAt        *time.Time `bson:"revokedAt,omitempty"`
	RevocationReason *int       `bson:"revocationReason,omitempty"`
	// TransactionSignedAt uygulanan işlemin imza anı (aynı işlemin yeniden imzalısı için sıra).
	TransactionSignedAt time.Time `bson:"transactionSignedAt"`

	// Yenileme bilgisi.
	AutoRenew            bool       `bson:"autoRenew"`
	AutoRenewProductID   string     `bson:"autoRenewProductId,omitempty"`
	GracePeriodExpiresAt *time.Time `bson:"gracePeriodExpiresAt,omitempty"`
	BillingRetry         bool       `bson:"billingRetry"`
	ExpirationIntent     int        `bson:"expirationIntent,omitempty"`
	RenewalSignedAt      time.Time  `bson:"renewalSignedAt"`

	// Status yazıldığı andaki durum (SubscriptionStatus* sabitleri).
	Status string `bson:"status"`
	// LastNotification son uygulanan bildirim ("DID_RENEW", "DID_FAIL_TO_RENEW/GRACE_PERIOD"); uygulamadan geldiyse boş.
	LastNotification string    `bson:"lastNotification,omitempty"`
	CreatedAt        time.Time `bson:"createdAt"`
	UpdatedAt        time.Time `bson:"updatedAt"`
}

// Abonelik durumları.
const (
	SubscriptionActive       = "active"
	SubscriptionGracePeriod  = "grace_period"
	SubscriptionBillingRetry = "billing_retry"
	SubscriptionExpired      = "expired"
	SubscriptionRevoked      = "revoked"
)

// AppStoreNotification işlenmiş bir App Store Server Notification'dır
// (notificationUUID ile tekil). Kişisel veri taşımaz; tekrar gelen bildirimi
// ayırt etmek içindir, AppStoreNotificationTTL sonra silinir.
type AppStoreNotification struct {
	UUID                  string    `bson:"_id"`
	Type                  string    `bson:"type"`
	Subtype               string    `bson:"subtype,omitempty"`
	Environment           string    `bson:"environment,omitempty"`
	OriginalTransactionID string    `bson:"originalTransactionId,omitempty"`
	SignedAt              time.Time `bson:"signedAt"`
	ReceivedAt            time.Time `bson:"receivedAt"`
}

// AppStoreNotificationTTL işlenmiş bildirim kaydının ömrü. Apple yeniden
// denemeyi 3 günde bitirir; geçmiş isteği (Get Notification History) de bu
// süre içinde yeniden işlenmez.
const AppStoreNotificationTTL = 180 * 24 * time.Hour

// Billing App Store abonelikleri deposu.
type Billing interface {
	// Subscription (ortam, özgün işlem kimliği) ile kaydı okur; yoksa ErrNotFound.
	Subscription(ctx context.Context, environment, originalTransactionID string) (Subscription, error)
	// PutSubscription kaydı yazar ve yazılanı döndürür. Version 0 ise yeni kayıt
	// açar (aynı anahtar varsa ErrConflict); değilse yalnızca saklanan sürüm
	// Version ise değiştirir (değilse ErrConflict). Yazılan kaydın sürümü bir artar.
	PutSubscription(ctx context.Context, s Subscription) (Subscription, error)
	// UserSubscriptions kullanıcının kayıtlarıdır: appAccountToken'ı token olanlar
	// ve token'sız olup userId'si userID olanlar.
	UserSubscriptions(ctx context.Context, userID ID, token string) ([]Subscription, error)
	// AppStoreNotificationSeen bildirim daha önce işlendiyse true.
	AppStoreNotificationSeen(ctx context.Context, uuid string) (bool, error)
	// RecordAppStoreNotification bildirimi işlendi olarak yazar; zaten varsa hata vermez.
	RecordAppStoreNotification(ctx context.Context, n AppStoreNotification) error
	// AIUsage profildeki sohbet sayacını, sayacın ayını ve saat dilimini okur
	// (me.aiQuota; tüm finans verisini okumadan). Profil yoksa sıfır değerler.
	AIUsage(ctx context.Context, userID ID) (AIUsage, error)
}

// AIUsage profildeki ham sohbet sayacı (financeProfiles: aiMessagesUsed, aiMessagesMonth, timeZone).
type AIUsage struct {
	Used int
	// Month sayacın ayı (YYYY-MM, kullanıcının saati); yazılmamışsa boş.
	Month string
	// TimeZone profilin IANA saat dilimi; yazılmamışsa boş (varsayılan İstanbul).
	TimeZone string
}

// AIUsageOf saklanan profilin sohbet sayacı (depo uygulamaları için).
func AIUsageOf(p FinanceProfilePatch) AIUsage {
	var u AIUsage
	if p.AIMessagesUsed != nil {
		u.Used = *p.AIMessagesUsed
	}
	if p.AIMessagesMonth != nil {
		u.Month = *p.AIMessagesMonth
	}
	if p.TimeZone != nil {
		u.TimeZone = *p.TimeZone
	}
	return u
}

// appAccountTokenNamespace AppAccountToken'ın UUIDv5 ad alanıdır. Değişmez:
// değişirse yenilemeler eski token'la geldiği için abonelikler sahipsiz kalır.
var appAccountTokenNamespace = [16]byte{0xc6, 0x0a, 0xd5, 0x20, 0x39, 0x05, 0x4b, 0x66, 0xad, 0x4c, 0xab, 0xc2, 0xff, 0xa0, 0xce, 0x3b}

// AppAccountToken kullanıcının App Store appAccountToken'ıdır: kimliğinden
// türeyen UUIDv5 (ad alanı sabit, ad "yabidi:user:<hex>"), küçük harf.
// Uygulama satın alırken bunu verir (me.appAccountToken); sunucu gelen
// işlemdeki token'ın oturumdaki kullanıcınınkiyle aynı olduğunu denetler.
// Kimlikten geri çözülemez ama gizli değildir: yetki değil, eşleştirmedir.
func AppAccountToken(userID ID) string {
	h := sha1.New()
	h.Write(appAccountTokenNamespace[:])
	h.Write([]byte("yabidi:user:" + userID.Hex()))
	var u [16]byte
	copy(u[:], h.Sum(nil))
	u[6] = (u[6] & 0x0f) | 0x50 // sürüm 5
	u[8] = (u[8] & 0x3f) | 0x80 // RFC 4122 varyantı
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
}
