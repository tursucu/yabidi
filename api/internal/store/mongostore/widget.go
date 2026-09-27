package mongostore

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Widget token'ları (widgetTokens): yalnızca özet, kapsam ve süre; token'ın kendisi saklanmaz.

func widgetValidators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	return map[string]bson.M{
		colWidgetTokens: {
			"bsonType": "object",
			"required": bson.A{"userId", "familyId", "tokenHash", "scope", "createdAt", "expiresAt"},
			"properties": bson.M{
				"userId":    objectID,
				"familyId":  objectID,
				"tokenHash": bson.M{"bsonType": "string", "minLength": 64, "maxLength": 64},
				"scope":     bson.M{"enum": bson.A{store.WidgetScope}},
				"createdAt": date,
				"expiresAt": date,
			},
		},
	}
}

func (s *Store) widgetIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.widgets: {
			{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "familyId", Value: 1}}},
			{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
	}
}

func (s *Store) PutWidgetToken(ctx context.Context, t store.WidgetToken) error {
	if err := s.deleteWidgetTokens(ctx, t.UserID, t.FamilyID); err != nil {
		return err
	}
	t.CreatedAt = t.CreatedAt.UTC().Truncate(time.Millisecond)
	t.ExpiresAt = t.ExpiresAt.UTC().Truncate(time.Millisecond)
	_, err := s.widgets.InsertOne(ctx, t)
	return err
}

func (s *Store) WidgetTokenByHash(ctx context.Context, tokenHash string) (store.WidgetToken, error) {
	var t store.WidgetToken
	err := s.widgets.FindOne(ctx, bson.D{{Key: "tokenHash", Value: tokenHash}}).Decode(&t)
	return t, notFound(err)
}

func (s *Store) SessionFamily(ctx context.Context, userID, sessionID store.ID) (store.ID, error) {
	var sess store.Session
	err := s.sessions.FindOne(ctx, bson.D{{Key: "_id", Value: sessionID}, {Key: "userId", Value: userID}},
		options.FindOne().SetProjection(bson.D{{Key: "familyId", Value: 1}})).Decode(&sess)
	if err != nil {
		return store.ID{}, notFound(err)
	}
	return sess.FamilyID, nil
}

func (s *Store) FamilyActive(ctx context.Context, userID, familyID store.ID, now time.Time) (bool, error) {
	n, err := s.sessions.CountDocuments(ctx, bson.D{
		{Key: "userId", Value: userID},
		{Key: "familyId", Value: familyID},
		{Key: "revokedAt", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "expiresAt", Value: bson.D{{Key: "$gt", Value: now.UTC()}}},
	}, options.Count().SetLimit(1))
	return n == 1, err
}

func (s *Store) deleteWidgetTokens(ctx context.Context, userID, familyID store.ID) error {
	_, err := s.widgets.DeleteMany(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "familyId", Value: familyID}})
	return err
}
