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

// Asistan ayarları (assistantSettings, _id = kullanıcı) ve sohbet bildirimleri
// (chatReports, inceleme kuyruğu). Kullanıcı kaydı sık okunduğu için ayarlar
// ayrı koleksiyonda durur.

const (
	colAssistant = "assistantSettings"
	colReports   = "chatReports"
)

func assistantValidators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	return map[string]bson.M{
		colAssistant: {
			"bsonType": "object",
			"required": bson.A{"_id", "updatedAt"},
			"properties": bson.M{
				"_id":                objectID,
				"consentVersion":     bson.M{"bsonType": "string", "minLength": 1, "maxLength": 32},
				"consentAt":          date,
				"consentWithdrawnAt": date,
				"introUsedAt":        date,
				"updatedAt":          date,
			},
		},
		colReports: {
			"bsonType": "object",
			"required": bson.A{"_id", "userId", "reason", "status", "createdAt"},
			"properties": bson.M{
				"_id":            objectID,
				"userId":         objectID,
				"conversationId": objectID,
				"messageId":      objectID,
				"reason":         bson.M{"enum": bson.A{"wrong", "advice", "harmful", "other"}},
				"note":           bson.M{"bsonType": "string", "maxLength": 2000},
				"text":           bson.M{"bsonType": "string", "maxLength": 40000},
				"locale":         bson.M{"bsonType": "string", "maxLength": 35},
				"appVersion":     bson.M{"bsonType": "string", "maxLength": 64},
				"status":         bson.M{"enum": bson.A{store.ReportOpen, store.ReportReviewed}},
				"createdAt":      date,
			},
		},
	}
}

func (s *Store) assistantIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.reports: {
			{Keys: bson.D{{Key: "status", Value: 1}, {Key: "createdAt", Value: -1}}},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: -1}}},
		},
	}
}

func (s *Store) AssistantSettings(ctx context.Context, userID store.ID) (store.AssistantSettings, error) {
	var a store.AssistantSettings
	err := s.assistant.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&a)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return store.AssistantSettings{UserID: userID}, nil
	}
	return a, err
}

// updateAssistant ayar belgesini günceller (yoksa açar) ve yeni hâlini döndürür.
func (s *Store) updateAssistant(ctx context.Context, filter bson.D, update bson.D) (store.AssistantSettings, error) {
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var a store.AssistantSettings
	err := s.assistant.FindOneAndUpdate(ctx, filter, update, opts).Decode(&a)
	if mongo.IsDuplicateKeyError(err) {
		// Eşzamanlı ilk yazma: diğer istek belgeyi açtı, tekrar dene.
		err = s.assistant.FindOneAndUpdate(ctx, filter, update, opts).Decode(&a)
	}
	return a, err
}

func (s *Store) SetAIConsent(ctx context.Context, userID store.ID, version string, now time.Time) (store.AssistantSettings, error) {
	at := now.UTC().Truncate(time.Millisecond)
	return s.updateAssistant(ctx, bson.D{{Key: "_id", Value: userID}}, bson.D{{Key: "$set", Value: bson.D{
		{Key: "consentVersion", Value: version}, {Key: "consentAt", Value: at}, {Key: "updatedAt", Value: at},
	}}})
}

func (s *Store) WithdrawAIConsent(ctx context.Context, userID store.ID, now time.Time) (store.AssistantSettings, error) {
	at := now.UTC().Truncate(time.Millisecond)
	return s.updateAssistant(ctx, bson.D{{Key: "_id", Value: userID}}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "consentWithdrawnAt", Value: at}, {Key: "updatedAt", Value: at}}},
		{Key: "$unset", Value: bson.D{{Key: "consentVersion", Value: ""}, {Key: "consentAt", Value: ""}}},
	})
}

func (s *Store) ClaimAIIntro(ctx context.Context, userID store.ID, now time.Time) (bool, error) {
	at := now.UTC().Truncate(time.Millisecond)
	// Yalnızca introUsedAt yazılmamışsa: belge yoksa açılır, varsa ve alan doluysa
	// koşul tutmaz, upsert aynı _id'yi eklemeye çalışır ve reddedilir (zaten kullanılmış).
	filter := bson.D{{Key: "_id", Value: userID}, {Key: "introUsedAt", Value: bson.D{{Key: "$exists", Value: false}}}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "introUsedAt", Value: at}, {Key: "updatedAt", Value: at}}}}
	_, err := s.assistant.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) CreateChatReport(ctx context.Context, r store.ChatReport) (store.ChatReport, error) {
	if r.ID.IsZero() {
		r.ID = store.NewID()
	}
	if r.Status == "" {
		r.Status = store.ReportOpen
	}
	r.CreatedAt = r.CreatedAt.UTC().Truncate(time.Millisecond)
	_, err := s.reports.InsertOne(ctx, r)
	return r, err
}

func (s *Store) ChatReports(ctx context.Context, userID store.ID) ([]store.ChatReport, error) {
	cur, err := s.reports.Find(ctx, bson.D{{Key: "userId", Value: userID}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: -1}}))
	if err != nil {
		return nil, err
	}
	var out []store.ChatReport
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}
