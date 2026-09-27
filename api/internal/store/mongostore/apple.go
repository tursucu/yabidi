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

// Sign in with Apple yenileme token'ları (appleTokens, _id = kullanıcı) ve
// hesap silinince Apple'da iptal kuyruğu (appleRevocations, _id = silinen
// kullanıcı). Token yalnızca şifreli saklanır (internal/siwa).

const (
	colAppleTokens      = "appleTokens"
	colAppleRevocations = "appleRevocations"
)

func appleValidators() map[string]bson.M {
	sealed := bson.M{"bsonType": "string", "minLength": 1, "maxLength": 4096}
	date := bson.M{"bsonType": "date"}
	return map[string]bson.M{
		colAppleTokens: {
			"bsonType": "object",
			"required": bson.A{"_id", "sealed", "updatedAt"},
			"properties": bson.M{
				"_id":       bson.M{"bsonType": "objectId"},
				"sealed":    sealed,
				"updatedAt": date,
			},
		},
		colAppleRevocations: {
			"bsonType": "object",
			"required": bson.A{"_id", "sealed", "attempts", "nextAt", "createdAt"},
			"properties": bson.M{
				"_id":       bson.M{"bsonType": "objectId"},
				"sealed":    sealed,
				"attempts":  bson.M{"bsonType": bson.A{"int", "long"}, "minimum": 0},
				"nextAt":    date,
				"createdAt": date,
				"lastError": bson.M{"bsonType": "string", "maxLength": 500},
			},
		},
	}
}

func (s *Store) appleIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.appleRevocations: {{Keys: bson.D{{Key: "nextAt", Value: 1}}}},
	}
}

func (s *Store) PutAppleToken(ctx context.Context, t store.AppleToken) error {
	t.UpdatedAt = t.UpdatedAt.UTC().Truncate(time.Millisecond)
	_, err := s.appleTokens.ReplaceOne(ctx, bson.D{{Key: "_id", Value: t.UserID}}, t, options.Replace().SetUpsert(true))
	return err
}

func (s *Store) AppleToken(ctx context.Context, userID store.ID) (store.AppleToken, error) {
	var t store.AppleToken
	err := s.appleTokens.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&t)
	return t, notFound(err)
}

func (s *Store) DueAppleRevocations(ctx context.Context, now time.Time, limit int) ([]store.AppleRevocation, error) {
	cur, err := s.appleRevocations.Find(ctx, bson.D{{Key: "nextAt", Value: bson.D{{Key: "$lte", Value: now.UTC()}}}},
		options.Find().SetSort(bson.D{{Key: "nextAt", Value: 1}, {Key: "_id", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	var out []store.AppleRevocation
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateAppleRevocation(ctx context.Context, r store.AppleRevocation) error {
	_, err := s.appleRevocations.UpdateOne(ctx, bson.D{{Key: "_id", Value: r.ID}}, bson.D{{Key: "$set", Value: bson.D{
		{Key: "attempts", Value: r.Attempts},
		{Key: "nextAt", Value: r.NextAt.UTC().Truncate(time.Millisecond)},
		{Key: "lastError", Value: r.LastError},
	}}})
	return err
}

func (s *Store) DeleteAppleRevocation(ctx context.Context, id store.ID) error {
	_, err := s.appleRevocations.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
	return err
}

// queueAppleRevocation hesap silinirken Apple token'ını iptal kuyruğuna taşır
// (DeleteUserData). Tekrar çağrılabilir: kuyruktaki iş korunur.
func (s *Store) queueAppleRevocation(ctx context.Context, userID store.ID) error {
	t, err := s.AppleToken(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	_, err = s.appleRevocations.UpdateOne(ctx, bson.D{{Key: "_id", Value: userID}}, bson.D{{Key: "$setOnInsert", Value: bson.D{
		{Key: "sealed", Value: t.Sealed}, {Key: "attempts", Value: 0}, {Key: "nextAt", Value: now}, {Key: "createdAt", Value: now},
	}}}, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return err
	}
	_, err = s.appleTokens.DeleteOne(ctx, bson.D{{Key: "_id", Value: userID}})
	return err
}
