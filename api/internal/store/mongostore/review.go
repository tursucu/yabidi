package mongostore

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tursucu/yabidi/api/internal/store"
)

// İnceleme hesabı girişlerinin denetim kaydı (reviewLogins, store/review.go).
// Kullanıcı verisi değildir: DeleteUserData silmez, TTL 400 gün sonra siler.

const colReviewLogins = "reviewLogins"

func reviewValidators() map[string]bson.M {
	str := func(max int) bson.M { return bson.M{"bsonType": "string", "maxLength": max} }
	return map[string]bson.M{
		colReviewLogins: {
			"bsonType": "object",
			"required": bson.A{"at", "account", "email", "result"},
			"properties": bson.M{
				"at":      bson.M{"bsonType": "date"},
				"account": bson.M{"bsonType": "string", "minLength": 1, "maxLength": 64},
				"email":   str(320),
				"userId":  bson.M{"bsonType": "objectId"},
				"result": bson.M{"enum": bson.A{store.ReviewLoginOK, store.ReviewLoginWrongCode, store.ReviewLoginLocked,
					store.ReviewLoginUnlocked, store.ReviewLoginSeeded}},
				"ip":         str(64),
				"userAgent":  str(512),
				"appVersion": str(64),
				"requestId":  str(128),
				"detail":     str(200),
			},
		},
	}
}

func (s *Store) reviewIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.reviewLogins: {
			{Keys: bson.D{{Key: "account", Value: 1}, {Key: "at", Value: 1}}},
			{Keys: bson.D{{Key: "account", Value: 1}, {Key: "result", Value: 1}, {Key: "at", Value: -1}}},
			{Keys: bson.D{{Key: "at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(store.ReviewLoginTTL / time.Second))},
		},
	}
}

func (s *Store) AddReviewLogin(ctx context.Context, r store.ReviewLogin) error {
	if r.ID.IsZero() {
		r.ID = store.NewID()
	}
	r.At = r.At.UTC().Truncate(time.Millisecond)
	_, err := s.reviewLogins.InsertOne(ctx, r)
	return err
}

func (s *Store) ReviewLoginsSince(ctx context.Context, account string, since time.Time) ([]store.ReviewLogin, error) {
	filter := bson.D{{Key: "account", Value: account}, {Key: "at", Value: bson.D{{Key: "$gte", Value: since.UTC()}}}}
	cur, err := s.reviewLogins.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var out []store.ReviewLogin
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) LastSessionAt(ctx context.Context, userID store.ID) (time.Time, error) {
	var sess struct {
		CreatedAt time.Time `bson:"createdAt"`
	}
	err := s.sessions.FindOne(ctx, bson.D{{Key: "userId", Value: userID}}, options.FindOne().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetProjection(bson.D{{Key: "createdAt", Value: 1}})).Decode(&sess)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return time.Time{}, nil
	}
	return sess.CreatedAt, err
}

func (s *Store) LatestReviewLogin(ctx context.Context, account, result string) (store.ReviewLogin, error) {
	var r store.ReviewLogin
	err := s.reviewLogins.FindOne(ctx, bson.D{{Key: "account", Value: account}, {Key: "result", Value: result}},
		options.FindOne().SetSort(bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})).Decode(&r)
	return r, notFound(err)
}
