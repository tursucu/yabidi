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

// Doğrulama kodları (verificationCodes), cihazlar (devices) ve gönderilmiş
// hatırlatmalar (sentReminders).

func notifyValidators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	return map[string]bson.M{
		colCodes: {
			"bsonType": "object",
			"required": bson.A{"purpose", "target", "codeHash", "attempts", "sentAt", "sends", "expiresAt", "purgeAt"},
			"properties": bson.M{
				"purpose":   bson.M{"enum": bson.A{store.CodeEmail, store.CodeEmailChange, store.CodePhone}},
				"target":    bson.M{"bsonType": "string", "minLength": 1, "maxLength": 320},
				"userId":    objectID,
				"codeHash":  bson.M{"bsonType": "string", "minLength": 64, "maxLength": 64},
				"attempts":  bson.M{"bsonType": bson.A{"int", "long"}, "minimum": 0},
				"sentAt":    date,
				"sends":     bson.M{"bsonType": "array", "maxItems": 50, "items": date},
				"expiresAt": date,
				"purgeAt":   date,
			},
		},
		colDevices: {
			"bsonType": "object",
			"required": bson.A{"userId", "token", "platform", "environment", "locale", "createdAt", "updatedAt"},
			"properties": bson.M{
				"userId":      objectID,
				"token":       bson.M{"bsonType": "string", "minLength": 1, "maxLength": 4096},
				"platform":    bson.M{"enum": bson.A{store.PlatformIOS, store.PlatformAndroid}},
				"environment": bson.M{"enum": bson.A{store.PushSandbox, store.PushProduction}},
				"locale":      bson.M{"bsonType": "string", "maxLength": 64},
				"createdAt":   date,
				"updatedAt":   date,
			},
		},
		colSentReminders: {
			"bsonType": "object",
			"required": bson.A{"userId", "key", "createdAt"},
			"properties": bson.M{
				"userId":    objectID,
				"key":       bson.M{"bsonType": "string", "minLength": 1, "maxLength": 200},
				"createdAt": date,
			},
		},
	}
}

func (s *Store) notifyIndexes() map[*mongo.Collection][]mongo.IndexModel {
	return map[*mongo.Collection][]mongo.IndexModel{
		s.codes: {
			{Keys: bson.D{{Key: "purpose", Value: 1}, {Key: "target", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}}, Options: options.Index().SetSparse(true)},
			// Kod geçtikten sonra da saatlik pencere boyunca durur; sonra TTL siler.
			{Keys: bson.D{{Key: "purgeAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
		s.devices: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "token", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "token", Value: 1}}},
		},
		s.sentReminders: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "key", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "createdAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(store.SentReminderTTL / time.Second))},
		},
	}
}

// ---- Doğrulama kodları ----

func codeFilter(c store.VerificationCode) bson.D {
	return bson.D{{Key: "_id", Value: c.ID}, {Key: "codeHash", Value: c.CodeHash}}
}

func msCode(c store.VerificationCode) store.VerificationCode {
	ms := func(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }
	c.SentAt, c.ExpiresAt, c.PurgeAt = ms(c.SentAt), ms(c.ExpiresAt), ms(c.PurgeAt)
	sends := make([]time.Time, len(c.Sends))
	for i, t := range c.Sends {
		sends[i] = ms(t)
	}
	c.Sends = sends
	return c
}

func (s *Store) VerificationCode(ctx context.Context, purpose, target string) (store.VerificationCode, error) {
	var c store.VerificationCode
	err := s.codes.FindOne(ctx, bson.D{{Key: "purpose", Value: purpose}, {Key: "target", Value: target}}).Decode(&c)
	return c, notFound(err)
}

func (s *Store) SaveVerificationCode(ctx context.Context, c store.VerificationCode, prev *store.VerificationCode) (bool, error) {
	c = msCode(c)
	if prev == nil {
		if c.ID.IsZero() {
			c.ID = store.NewID()
		}
		_, err := s.codes.InsertOne(ctx, c)
		if mongo.IsDuplicateKeyError(err) {
			return false, nil
		}
		return err == nil, err
	}
	c.ID = prev.ID
	res, err := s.codes.ReplaceOne(ctx, codeFilter(*prev), c)
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}

func (s *Store) AddCodeAttempt(ctx context.Context, c store.VerificationCode, max int) (int, bool, error) {
	filter := append(codeFilter(c), bson.E{Key: "attempts", Value: bson.D{{Key: "$lt", Value: max}}})
	var out store.VerificationCode
	err := s.codes.FindOneAndUpdate(ctx, filter,
		bson.D{{Key: "$inc", Value: bson.D{{Key: "attempts", Value: 1}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return out.Attempts, true, nil
}

func (s *Store) DeleteVerificationCode(ctx context.Context, c store.VerificationCode) (bool, error) {
	res, err := s.codes.DeleteOne(ctx, codeFilter(c))
	if err != nil {
		return false, err
	}
	return res.DeletedCount == 1, nil
}

// ---- Cihazlar ----

func (s *Store) RegisterDevice(ctx context.Context, userID store.ID, d store.Device, now time.Time) error {
	now = now.UTC().Truncate(time.Millisecond)
	// Token başka kullanıcıdaysa oradan silinir: son kaydeden sahibidir.
	if _, err := s.devices.DeleteMany(ctx, bson.D{
		{Key: "token", Value: d.Token},
		{Key: "userId", Value: bson.D{{Key: "$ne", Value: userID}}},
	}); err != nil {
		return err
	}
	filter := bson.D{{Key: "userId", Value: userID}, {Key: "token", Value: d.Token}}
	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "platform", Value: d.Platform},
			{Key: "environment", Value: d.Environment},
			{Key: "locale", Value: d.Locale},
			{Key: "updatedAt", Value: now},
		}},
		{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: store.NewID()}, {Key: "createdAt", Value: now}}},
	}
	opts := options.UpdateOne().SetUpsert(true)
	_, err := s.devices.UpdateOne(ctx, filter, update, opts)
	if mongo.IsDuplicateKeyError(err) {
		// Aynı cihazın eşzamanlı ilk kaydı: diğer yazma kazandı, güncelle.
		_, err = s.devices.UpdateOne(ctx, filter, update, opts)
	}
	if err != nil {
		return err
	}
	return s.trimDevices(ctx, userID)
}

// trimDevices kullanıcının MaxDevicesPerUser'ı aşan en eski cihazlarını siler.
func (s *Store) trimDevices(ctx context.Context, userID store.ID) error {
	cur, err := s.devices.Find(ctx, bson.D{{Key: "userId", Value: userID}}, options.Find().
		SetSort(bson.D{{Key: "updatedAt", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(store.MaxDevicesPerUser).
		SetProjection(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return err
	}
	var extra []struct {
		ID store.ID `bson:"_id"`
	}
	if err := cur.All(ctx, &extra); err != nil || len(extra) == 0 {
		return err
	}
	ids := make(bson.A, 0, len(extra))
	for _, e := range extra {
		ids = append(ids, e.ID)
	}
	_, err = s.devices.DeleteMany(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}})
	return err
}

func (s *Store) UnregisterDevice(ctx context.Context, userID store.ID, token string) (bool, error) {
	res, err := s.devices.DeleteOne(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "token", Value: token}})
	if err != nil {
		return false, err
	}
	return res.DeletedCount == 1, nil
}

func (s *Store) ListDevices(ctx context.Context, userID store.ID) ([]store.Device, error) {
	return findAll[store.Device](ctx, s.devices, userID)
}

// ---- Hatırlatmalar ----

func (s *Store) ReminderUserIDs(ctx context.Context, after store.ID, limit int) ([]store.ID, error) {
	filter := bson.D{}
	if !after.IsZero() {
		filter = bson.D{{Key: "_id", Value: bson.D{{Key: "$gt", Value: after}}}}
	}
	cur, err := s.users.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "_id", Value: 1}}).
		SetLimit(int64(limit)).
		SetProjection(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID store.ID `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	ids := make([]store.ID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (s *Store) ReminderData(ctx context.Context, userID store.ID, from, to time.Time) (store.ReminderData, error) {
	var d store.ReminderData
	var err error
	if d.Accounts, err = findAll[store.Account](ctx, s.accounts, userID); err != nil {
		return store.ReminderData{}, err
	}
	if d.Budgets, err = findAll[store.Budget](ctx, s.budgets, userID); err != nil {
		return store.ReminderData{}, err
	}
	if d.Recurring, err = findAll[store.RecurringPayment](ctx, s.recurring, userID); err != nil {
		return store.ReminderData{}, err
	}
	cur, err := s.transactions.Find(ctx, bson.D{
		{Key: "userId", Value: userID},
		{Key: "date", Value: bson.D{{Key: "$gte", Value: from.UTC()}, {Key: "$lt", Value: to.UTC()}}},
	}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return store.ReminderData{}, err
	}
	d.Transactions = []store.Transaction{}
	if err := cur.All(ctx, &d.Transactions); err != nil {
		return store.ReminderData{}, err
	}
	if d.Profile, err = s.resolvedProfile(ctx, userID); err != nil {
		return store.ReminderData{}, err
	}
	return d, nil
}

func (s *Store) ClaimReminder(ctx context.Context, userID store.ID, key string, now time.Time) (bool, error) {
	_, err := s.sentReminders.InsertOne(ctx, bson.D{
		{Key: "_id", Value: store.NewID()},
		{Key: "userId", Value: userID},
		{Key: "key", Value: key},
		{Key: "createdAt", Value: now.UTC().Truncate(time.Millisecond)},
	})
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) ReleaseReminder(ctx context.Context, userID store.ID, key string) error {
	_, err := s.sentReminders.DeleteOne(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "key", Value: key}})
	return err
}
