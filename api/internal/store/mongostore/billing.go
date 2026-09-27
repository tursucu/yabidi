package mongostore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tursucu/yabidi/api/internal/store"
)

// App Store abonelikleri (appStoreSubscriptions: (environment,
// originalTransactionId) tekil) ve işlenmiş sunucu bildirimleri
// (appStoreNotifications: _id = notificationUUID, TTL ile silinir).

func billingValidators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	boolean := bson.M{"bsonType": "bool"}
	integer := bson.M{"bsonType": bson.A{"int", "long"}}
	id := bson.M{"bsonType": "string", "minLength": 1, "maxLength": 64}
	envs := bson.M{"enum": bson.A{store.StoreEnvProduction, store.StoreEnvSandbox, store.StoreEnvXcode}}
	return map[string]bson.M{
		colAppStoreSubs: {
			"bsonType": "object",
			"required": bson.A{"version", "environment", "originalTransactionId", "productId", "transactionId",
				"purchaseDate", "expiresAt", "isTrial", "trialUsed", "autoRenew", "billingRetry", "status", "createdAt", "updatedAt"},
			"properties": bson.M{
				"version":               integer,
				"environment":           envs,
				"originalTransactionId": id,
				"appAccountToken":       bson.M{"bsonType": "string", "minLength": 36, "maxLength": 36},
				"userId":                objectID,
				"productId":             bson.M{"bsonType": "string", "minLength": 1, "maxLength": 200},
				"transactionId":         id,
				"purchaseDate":          date,
				"expiresAt":             date,
				"isTrial":               boolean,
				"trialUsed":             boolean,
				"revokedAt":             date,
				"revocationReason":      integer,
				"transactionSignedAt":   date,
				"autoRenew":             boolean,
				"autoRenewProductId":    bson.M{"bsonType": "string", "maxLength": 200},
				"gracePeriodExpiresAt":  date,
				"billingRetry":          boolean,
				"expirationIntent":      integer,
				"renewalSignedAt":       date,
				"status": bson.M{"enum": bson.A{store.SubscriptionActive, store.SubscriptionGracePeriod,
					store.SubscriptionBillingRetry, store.SubscriptionExpired, store.SubscriptionRevoked}},
				"lastNotification": bson.M{"bsonType": "string", "maxLength": 100},
				"createdAt":        date,
				"updatedAt":        date,
			},
		},
		colAppStoreNotifications: {
			"bsonType": "object",
			"required": bson.A{"_id", "type", "signedAt", "receivedAt"},
			"properties": bson.M{
				"_id":                   bson.M{"bsonType": "string", "minLength": 1, "maxLength": 64},
				"type":                  bson.M{"bsonType": "string", "minLength": 1, "maxLength": 64},
				"subtype":               bson.M{"bsonType": "string", "maxLength": 64},
				"environment":           bson.M{"bsonType": "string", "maxLength": 32},
				"originalTransactionId": bson.M{"bsonType": "string", "maxLength": 64},
				"signedAt":              date,
				"receivedAt":            date,
			},
		},
	}
}

func (s *Store) billingIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.appStoreSubs: {
			{Keys: bson.D{{Key: "environment", Value: 1}, {Key: "originalTransactionId", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "appAccountToken", Value: 1}}, Options: options.Index().SetSparse(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}}, Options: options.Index().SetSparse(true)},
		},
		s.appStoreNotifications: {
			{Keys: bson.D{{Key: "receivedAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(store.AppStoreNotificationTTL / time.Second))},
			{Keys: bson.D{{Key: "environment", Value: 1}, {Key: "originalTransactionId", Value: 1}}},
		},
	}
}

func (s *Store) Subscription(ctx context.Context, environment, originalTransactionID string) (store.Subscription, error) {
	var sub store.Subscription
	err := s.appStoreSubs.FindOne(ctx, bson.D{
		{Key: "environment", Value: environment}, {Key: "originalTransactionId", Value: originalTransactionID},
	}).Decode(&sub)
	return sub, notFound(err)
}

func (s *Store) PutSubscription(ctx context.Context, sub store.Subscription) (store.Subscription, error) {
	prev := sub.Version
	sub.Version++
	sub.PurchaseDate, sub.ExpiresAt = msTime(sub.PurchaseDate), msTime(sub.ExpiresAt)
	sub.TransactionSignedAt, sub.RenewalSignedAt = msTime(sub.TransactionSignedAt), msTime(sub.RenewalSignedAt)
	sub.CreatedAt, sub.UpdatedAt = msTime(sub.CreatedAt), msTime(sub.UpdatedAt)
	sub.RevokedAt, sub.GracePeriodExpiresAt = msPtr(sub.RevokedAt), msPtr(sub.GracePeriodExpiresAt)
	if prev == 0 {
		if sub.ID.IsZero() {
			sub.ID = store.NewID()
		}
		if _, err := s.appStoreSubs.InsertOne(ctx, sub); err != nil {
			if mongo.IsDuplicateKeyError(err) {
				return store.Subscription{}, store.ErrConflict
			}
			return store.Subscription{}, fmt.Errorf("%s: %w", colAppStoreSubs, err)
		}
		return sub, nil
	}
	res, err := s.appStoreSubs.ReplaceOne(ctx, bson.D{
		{Key: "_id", Value: sub.ID}, {Key: "version", Value: prev},
	}, sub)
	if err != nil {
		return store.Subscription{}, fmt.Errorf("%s: %w", colAppStoreSubs, err)
	}
	if res.MatchedCount == 0 {
		return store.Subscription{}, store.ErrConflict
	}
	return sub, nil
}

func (s *Store) UserSubscriptions(ctx context.Context, userID store.ID, token string) ([]store.Subscription, error) {
	cur, err := s.appStoreSubs.Find(ctx, userSubscriptionsFilter(userID, token),
		options.Find().SetSort(bson.D{{Key: "expiresAt", Value: -1}}).SetLimit(50))
	if err != nil {
		return nil, err
	}
	var out []store.Subscription
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// userSubscriptionsFilter kullanıcının kayıtları: token'ı onunki ya da token'sız ve ona bağlı.
func userSubscriptionsFilter(userID store.ID, token string) bson.D {
	claimed := bson.D{{Key: "appAccountToken", Value: bson.D{{Key: "$exists", Value: false}}}, {Key: "userId", Value: userID}}
	if token == "" {
		return claimed
	}
	return bson.D{{Key: "$or", Value: bson.A{bson.D{{Key: "appAccountToken", Value: token}}, claimed}}}
}

func (s *Store) AppStoreNotificationSeen(ctx context.Context, uuid string) (bool, error) {
	err := s.appStoreNotifications.FindOne(ctx, bson.D{{Key: "_id", Value: uuid}},
		options.FindOne().SetProjection(bson.D{{Key: "_id", Value: 1}})).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) RecordAppStoreNotification(ctx context.Context, n store.AppStoreNotification) error {
	n.SignedAt, n.ReceivedAt = msTime(n.SignedAt), msTime(n.ReceivedAt)
	_, err := s.appStoreNotifications.InsertOne(ctx, n)
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

// IsReviewAccount kullanıcı kaydında reviewAccount true ise true (App Review'un inceleme hesabı; alanı inceleme
// girişi yazar). Kayıt yoksa false. billing.Service.ReviewAccount'a bağlanır: inceleme hesabı Premium sayılır.
func (s *Store) IsReviewAccount(ctx context.Context, userID store.ID) (bool, error) {
	var u struct {
		ReviewAccount bool `bson:"reviewAccount"`
	}
	err := s.users.FindOne(ctx, bson.D{{Key: "_id", Value: userID}},
		options.FindOne().SetProjection(bson.D{{Key: "reviewAccount", Value: 1}})).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return u.ReviewAccount, err
}

func (s *Store) AIUsage(ctx context.Context, userID store.ID) (store.AIUsage, error) {
	p, err := s.profilePatch(ctx, userID)
	if err != nil {
		return store.AIUsage{}, err
	}
	return store.AIUsageOf(p), nil
}

// deleteUserBilling kullanıcının abonelik kayıtlarını ve bunların bildirim kayıtlarını siler. Başka kullanıcının
// token'ına geçmiş kayıtta yalnızca bu kullanıcıya bağ kaldırılır.
func (s *Store) deleteUserBilling(ctx context.Context, userID store.ID) error {
	filter := userSubscriptionsFilter(userID, store.AppAccountToken(userID))
	cur, err := s.appStoreSubs.Find(ctx, filter, options.Find().SetProjection(bson.D{
		{Key: "environment", Value: 1}, {Key: "originalTransactionId", Value: 1}}))
	if err != nil {
		return fmt.Errorf("%s: %w", colAppStoreSubs, err)
	}
	var owned []struct {
		Environment           string `bson:"environment"`
		OriginalTransactionID string `bson:"originalTransactionId"`
	}
	if err := cur.All(ctx, &owned); err != nil {
		return fmt.Errorf("%s: %w", colAppStoreSubs, err)
	}
	for _, o := range owned {
		if _, err := s.appStoreNotifications.DeleteMany(ctx, bson.D{
			{Key: "environment", Value: o.Environment}, {Key: "originalTransactionId", Value: o.OriginalTransactionID},
		}); err != nil {
			return fmt.Errorf("%s: %w", colAppStoreNotifications, err)
		}
	}
	if _, err := s.appStoreSubs.DeleteMany(ctx, filter); err != nil {
		return fmt.Errorf("%s: %w", colAppStoreSubs, err)
	}
	if _, err := s.appStoreSubs.UpdateMany(ctx, bson.D{{Key: "userId", Value: userID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "userId", Value: ""}}}}); err != nil {
		return fmt.Errorf("%s: %w", colAppStoreSubs, err)
	}
	return nil
}

func msPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := msTime(*t)
	return &v
}
