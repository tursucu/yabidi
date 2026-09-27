// Package billing App Store aboneliklerini sunucuda doğrular ve hakkı
// (entitlement) verir: StoreKit 2 + kendi sunucumuz, RevenueCat yok
// (docs/decisions/pricing-and-subscriptions.md).
//
//   - Uygulama satın alma, yenileme ve geri yüklemede imzalı işlemi (JWS)
//     POST /v1/billing/transactions ile gönderir (SubmitTransaction).
//   - Apple, App Store Server Notifications V2'yi POST /v1/webhooks/appstore'a
//     yollar (HandleNotification); notificationUUID ile tekilleşir.
//   - Hak yalnızca burada hesaplanır (Entitlement): me.plan, sohbet kotası
//     (chat.Quota.IsPremium), ücretsiz planın sınırları (hedefler, birden çok
//     borcun planı; calc/limits.go) ve ayarlardaki abonelik satırı bunu okur.
//   - İnceleme hesabı (App Review) ücretsiz plandadır: satın alma ekranlarını
//     görür, sandbox'ta satın alabilir. Yalnızca sohbet kotasından muaftır
//     (AIQuotaExempt).
package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Premium veren ürünler (App Store Connect'te "yabidi Premium" grubu, aynı seviye).
const (
	ProductMonthly = "com.yabidi.app.premium.monthly"
	ProductYearly  = "com.yabidi.app.premium.yearly"
)

// Planlar (GraphQL Plan enum'uyla aynı yazım).
const (
	PlanFree    = "FREE"
	PlanPremium = "PREMIUM"
)

var (
	// ErrAccountMismatch işlem başka bir yabidi hesabının (appAccountToken) ya da başka bir hesaba bağlı.
	ErrAccountMismatch = errors.New("billing: satın alım başka bir hesaba ait")
	// ErrUnknownProduct işlem bizim abonelik ürünlerimizden değil.
	ErrUnknownProduct = errors.New("billing: bilinmeyen ürün")
	// ErrNoUser oturumdaki kullanıcı silinmiş.
	ErrNoUser = errors.New("billing: kullanıcı yok")
)

// Service abonelik kayıtlarını yazar ve hakkı hesaplar.
type Service struct {
	Store store.Store
	// Verifier imzalı veriyi doğrular; yalnızca okuyan kullanımda (GraphQL testleri) nil olabilir.
	Verifier *Verifier
	// Products Premium veren ürünler; boşsa ProductMonthly ve ProductYearly.
	Products []string
	// FreeAIMessagesPerMonth ücretsiz planın aylık sohbet sınırı (FREE_AI_MESSAGES_PER_MONTH).
	FreeAIMessagesPerMonth int
	Logger                 *slog.Logger
	Now                    func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

func (s *Service) premiumProduct(id string) bool {
	products := s.Products
	if len(products) == 0 {
		products = []string{ProductMonthly, ProductYearly}
	}
	for _, p := range products {
		if p == id {
			return true
		}
	}
	return false
}

// Entitlement kullanıcının hakkı: plan ve (varsa) aboneliği. REST yanıtında da
// bu biçim döner (me.plan ve me.subscription ile aynı adlar ve değerler).
type Entitlement struct {
	Plan         string            `json:"plan"`
	Subscription *SubscriptionView `json:"subscription"`
}

// SubscriptionView aboneliğin gösterilen hâli. Durum ve ortam GraphQL enum yazımıyla.
type SubscriptionView struct {
	ProductID            string     `json:"productId"`
	Status               string     `json:"status"`
	ExpiresAt            time.Time  `json:"expiresAt"`
	GracePeriodExpiresAt *time.Time `json:"gracePeriodExpiresAt"`
	IsTrial              bool       `json:"isTrial"`
	TrialUsed            bool       `json:"trialUsed"`
	WillRenew            bool       `json:"willRenew"`
	AutoRenewProductID   *string    `json:"autoRenewProductId"`
	Environment          string     `json:"environment"`
}

// IsPremium Premium mı: sohbet kotası ve ücretsiz planın sınırları (hedefler, birden çok borcun planı) bunu sorar.
func (s *Service) IsPremium(ctx context.Context, userID store.ID) (bool, error) {
	e, err := s.Entitlement(ctx, userID)
	return e.Plan == PlanPremium, err
}

// Entitlement kullanıcının şu anki hakkıdır: App Store aboneliği. Birden çok kayıt varsa (ör. Sandbox ve
// Production) Premium veren en uzun süreli kayıt, yoksa en son biten gösterilir. İnceleme hesabı da buna göredir:
// aboneliği yoksa ücretsiz plandadır, sandbox'ta satın alınca Premium olur.
func (s *Service) Entitlement(ctx context.Context, userID store.ID) (Entitlement, error) {
	return s.subscriptionEntitlement(ctx, userID)
}

// AIQuotaExempt ücretsiz planda olup sohbet kotasından muaf mı: App Review'un inceleme hesabı. İnceleme ekibi
// aylık mesaj sınırına takılmaz ama satın alma ekranlarını görür (docs/decisions/launch-v1.md, karar 10). Premium
// ayrıca sınırsızdır (IsPremium). Hesap okunamazsa hata döner; ücretsiz sayılıp sessizce 402 verilmez.
func (s *Service) AIQuotaExempt(ctx context.Context, userID store.ID) (bool, error) {
	return s.reviewAccount(ctx, userID)
}

// reviewAccount kullanıcı App Review'un inceleme hesabı mı (users.reviewAccount; inceleme girişi yazar,
// docs/launch/app-review.md §4). Kullanıcı yoksa false.
func (s *Service) reviewAccount(ctx context.Context, userID store.ID) (bool, error) {
	u, err := s.Store.GetUser(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	return err == nil && u.ReviewAccount, err
}

func (s *Service) subscriptionEntitlement(ctx context.Context, userID store.ID) (Entitlement, error) {
	subs, err := s.Store.UserSubscriptions(ctx, userID, store.AppAccountToken(userID))
	if err != nil {
		return Entitlement{Plan: PlanFree}, err
	}
	now := s.now()
	var best *store.Subscription
	bestPremium := false
	for i := range subs {
		sub := &subs[i]
		premium := s.premiumProduct(sub.ProductID) && grantsPremium(effectiveStatus(*sub, now))
		switch {
		case best == nil,
			premium && !bestPremium,
			premium == bestPremium && laterEnd(*sub, *best):
			best, bestPremium = sub, premium
		}
	}
	if best == nil {
		return Entitlement{Plan: PlanFree}, nil
	}
	e := Entitlement{Plan: PlanFree, Subscription: view(*best, now)}
	if bestPremium {
		e.Plan = PlanPremium
	}
	return e, nil
}

// laterEnd a'nın erişimi b'ninkinden sonra biter (ek süre dahil).
func laterEnd(a, b store.Subscription) bool {
	return accessEnd(a).After(accessEnd(b))
}

func accessEnd(s store.Subscription) time.Time {
	if s.GracePeriodExpiresAt != nil && s.GracePeriodExpiresAt.After(s.ExpiresAt) {
		return *s.GracePeriodExpiresAt
	}
	return s.ExpiresAt
}

func view(s store.Subscription, now time.Time) *SubscriptionView {
	status := effectiveStatus(s, now)
	v := &SubscriptionView{
		ProductID:            s.ProductID,
		Status:               strings.ToUpper(status),
		ExpiresAt:            s.ExpiresAt,
		GracePeriodExpiresAt: s.GracePeriodExpiresAt,
		IsTrial:              s.IsTrial && status == store.SubscriptionActive,
		TrialUsed:            s.TrialUsed,
		WillRenew:            s.AutoRenew && status != store.SubscriptionExpired && status != store.SubscriptionRevoked,
		Environment:          strings.ToUpper(s.Environment),
	}
	if s.AutoRenewProductID != "" {
		p := s.AutoRenewProductID
		v.AutoRenewProductID = &p
	}
	return v
}

// SubmitTransaction uygulamanın gönderdiği imzalı işlemi (ve varsa yenileme
// bilgisini) doğrular, kullanıcıya bağlar ve yeni hakkı döndürür.
//   - İşlemin appAccountToken'ı varsa oturumdaki kullanıcınınki olmalıdır; değilse ErrAccountMismatch.
//   - Token'sız işlem (App Store'da kod kullanımı gibi) kaydı başka hesaba bağlı değilse bu kullanıcıya bağlar.
//   - Aynı işlem tekrar gelirse sonuç değişmez (idempotent).
func (s *Service) SubmitTransaction(ctx context.Context, userID store.ID, signedTransaction, signedRenewalInfo string) (Entitlement, error) {
	if s.Verifier == nil {
		return Entitlement{}, errors.New("billing: doğrulayıcı yok")
	}
	tx, err := s.Verifier.Transaction(signedTransaction)
	if err != nil {
		return Entitlement{}, err
	}
	if tx.Type != typeAutoRenewable {
		return Entitlement{}, fmt.Errorf("%w: tür %q", ErrUnknownProduct, tx.Type)
	}
	if !s.premiumProduct(tx.ProductID) {
		return Entitlement{}, fmt.Errorf("%w: %s", ErrUnknownProduct, tx.ProductID)
	}
	var ri *RenewalInfo
	if signedRenewalInfo != "" {
		if ri, err = s.Verifier.RenewalInfo(signedRenewalInfo); err != nil {
			return Entitlement{}, err
		}
		if ri.OriginalTransactionID != tx.OriginalTransactionID || ri.Environment != tx.Environment {
			return Entitlement{}, fmt.Errorf("%w: yenileme bilgisi başka aboneliğin", ErrInvalid)
		}
	}
	want := store.AppAccountToken(userID)
	if token := strings.ToLower(tx.AppAccountToken); token != "" && token != want {
		return Entitlement{}, ErrAccountMismatch
	}
	if _, err := s.Store.GetUser(ctx, userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Entitlement{}, ErrNoUser
		}
		return Entitlement{}, err
	}
	err = s.update(ctx, tx.Environment, tx.OriginalTransactionID, func(rec *store.Subscription) error {
		applyTransaction(rec, tx)
		if ri != nil {
			applyRenewal(rec, ri)
		}
		switch {
		case rec.AppAccountToken == want:
			rec.UserID = &userID
		case rec.AppAccountToken != "":
			// Zincirin en yeni işlemi başka bir hesabın: eski bir işlem bu hesabı sahip yapmaz.
			return ErrAccountMismatch
		case rec.UserID != nil && *rec.UserID != userID:
			return ErrAccountMismatch
		default:
			rec.UserID = &userID
		}
		rec.LastNotification = ""
		return nil
	})
	if err != nil {
		return Entitlement{}, err
	}
	return s.Entitlement(ctx, userID)
}

// update kaydı okur, değiştirir ve iyimser kilitle yazar; araya başka yazma
// girerse yeniden okuyup dener. Kayıt yoksa açılır.
func (s *Service) update(ctx context.Context, env, originalTransactionID string, change func(*store.Subscription) error) error {
	for attempt := 0; attempt < 5; attempt++ {
		rec, err := s.Store.Subscription(ctx, env, originalTransactionID)
		if errors.Is(err, store.ErrNotFound) {
			rec, err = store.Subscription{Environment: env, OriginalTransactionID: originalTransactionID, CreatedAt: s.now()}, nil
		}
		if err != nil {
			return err
		}
		if err := change(&rec); err != nil {
			return err
		}
		now := s.now()
		rec.Status = effectiveStatus(rec, now)
		rec.UpdatedAt = now
		if _, err = s.Store.PutSubscription(ctx, rec); !errors.Is(err, store.ErrConflict) {
			return err
		}
	}
	return fmt.Errorf("billing: abonelik kaydı yazılamadı (çakışma): %s", originalTransactionID)
}

// Bildirim işleme sonuçları (günlük ve testler için).
const (
	NotificationProcessed = "processed"
	NotificationDuplicate = "duplicate"
	NotificationIgnored   = "ignored"
	NotificationTest      = "test"
)

// HandleNotification App Store Server Notification V2'yi (signedPayload)
// doğrular ve uygular. notificationUUID daha önce işlendiyse hiçbir şey yapmaz.
// ErrInvalid dışındaki hatada çağıran 5xx döner; Apple yeniden dener.
func (s *Service) HandleNotification(ctx context.Context, signedPayload string) (string, *Notification, error) {
	if s.Verifier == nil {
		return "", nil, errors.New("billing: doğrulayıcı yok")
	}
	n, err := s.Verifier.Notification(signedPayload)
	if errors.Is(err, ErrEnvironment) {
		// Apple'ın imzası geçerli ama bu sunucu o ortamı kabul etmiyor (ör. yanlış sunucu adresi): yeniden denenmesin.
		s.log().Warn("app store bildirimi: ortam kabul edilmiyor", "type", n.NotificationType, "uuid", n.NotificationUUID, "err", err)
		return NotificationIgnored, n, nil
	}
	if err != nil {
		return "", nil, err
	}
	seen, err := s.Store.AppStoreNotificationSeen(ctx, n.NotificationUUID)
	if err != nil {
		return "", n, err
	}
	if seen {
		return NotificationDuplicate, n, nil
	}
	result, record, err := s.applyNotification(ctx, n)
	if err != nil {
		return "", n, err
	}
	if err := s.Store.RecordAppStoreNotification(ctx, record); err != nil {
		return "", n, err
	}
	return result, n, nil
}

func (s *Service) applyNotification(ctx context.Context, n *Notification) (string, store.AppStoreNotification, error) {
	record := store.AppStoreNotification{UUID: n.NotificationUUID, Type: n.NotificationType, Subtype: n.Subtype,
		SignedAt: n.SignedDate.Time(), ReceivedAt: s.now()}
	if n.Data != nil {
		record.Environment = n.Data.Environment
	}
	if n.NotificationType == NotifyTest {
		return NotificationTest, record, nil
	}
	if n.Data == nil || n.Data.SignedTransactionInfo == "" {
		// Özet (RENEWAL_EXTENSION/SUMMARY) ya da işlemsiz bildirim: kayıt değişmez.
		return NotificationIgnored, record, nil
	}
	tx, err := s.Verifier.Transaction(n.Data.SignedTransactionInfo)
	if err != nil {
		return "", record, err
	}
	if tx.Environment != n.Data.Environment {
		return "", record, fmt.Errorf("%w: işlemin ortamı bildirimle uyuşmuyor", ErrInvalid)
	}
	record.OriginalTransactionID = tx.OriginalTransactionID
	if tx.Type != typeAutoRenewable || !s.premiumProduct(tx.ProductID) {
		s.log().Warn("app store bildirimi: bilinmeyen ürün", "type", n.NotificationType, "product", tx.ProductID)
		return NotificationIgnored, record, nil
	}
	var ri *RenewalInfo
	if n.Data.SignedRenewalInfo != "" {
		if ri, err = s.Verifier.RenewalInfo(n.Data.SignedRenewalInfo); err != nil {
			return "", record, err
		}
		if ri.OriginalTransactionID != tx.OriginalTransactionID {
			return "", record, fmt.Errorf("%w: yenileme bilgisi başka aboneliğin", ErrInvalid)
		}
	}
	label := n.NotificationType
	if n.Subtype != "" {
		label += "/" + n.Subtype
	}
	err = s.update(ctx, tx.Environment, tx.OriginalTransactionID, func(rec *store.Subscription) error {
		current := applyTransaction(rec, tx) || tx.TransactionID == rec.TransactionID
		if ri != nil {
			applyRenewal(rec, ri)
		}
		if current {
			switch n.NotificationType {
			case NotifyExpired, NotifyGracePeriodExpired:
				// Apple aboneliğin bittiğini söylüyor: ek süre ve ödeme denemesi de bitti.
				rec.GracePeriodExpiresAt, rec.BillingRetry = nil, false
				if n.NotificationType == NotifyExpired {
					rec.AutoRenew = false
				}
			}
		}
		rec.LastNotification = label
		return nil
	})
	if err != nil {
		return "", record, err
	}
	return NotificationProcessed, record, nil
}

// AIQuota bu ayki sohbet kotası.
type AIQuota struct {
	// Used kullanıcının saat dilimindeki bu ayın sayacı.
	Used int
	// Limit aylık sınır; Premium'da nil (sınırsız).
	Limit *int
	// ResetsAt gelecek ayın başı (kullanıcının saat dilimi).
	ResetsAt time.Time
}

// AIQuota kullanıcının bu ayki mesaj sayısı ve sınırı. Sayaç başka aya aitse 0'dır
// (ay başı işi gecikse de); unlimited ise (Premium ya da kotadan muaf inceleme hesabı) sınır yoktur.
func (s *Service) AIQuota(ctx context.Context, userID store.ID, unlimited bool) (AIQuota, error) {
	usage, err := s.Store.AIUsage(ctx, userID)
	if err != nil {
		return AIQuota{}, err
	}
	clk := calc.NewClock(s.now(), calc.LoadLocation(usage.TimeZone))
	q := AIQuota{ResetsAt: clk.AddMonths(1, clk.CurrentMonth())}
	if usage.Month == clk.MonthKey(clk.Now()) {
		q.Used = usage.Used
	}
	if !unlimited {
		limit := s.FreeAIMessagesPerMonth
		q.Limit = &limit
	}
	return q, nil
}
