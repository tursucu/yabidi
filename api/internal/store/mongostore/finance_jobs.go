package mongostore

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Zamanlı işlerin ve sohbet kotasının hedefli yazmaları (store.Jobs). Her
// yöntem tek belgede koşullu ve atomiktir; işlem mutasyonlarıyla aynı anda
// çalışsa da tam belge yazmadığı için onların alanlarını silmez.

func msTime(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }

// aiMessagesRead profildeki sayaç ve ayı.
func (s *Store) aiMessagesRead(ctx context.Context, userID store.ID, month string) (int, error) {
	p, err := s.profilePatch(ctx, userID)
	if err != nil {
		return 0, err
	}
	if p.AIMessagesUsed == nil || p.AIMessagesMonth == nil || *p.AIMessagesMonth != month {
		return 0, nil
	}
	return *p.AIMessagesUsed, nil
}

func (s *Store) IncrementAIMessages(ctx context.Context, userID store.ID, month string, limit int, now time.Time) (int, bool, error) {
	if limit <= 0 {
		used, err := s.aiMessagesRead(ctx, userID, month)
		return used, false, err
	}
	// Sayaç başka aya aitse 1'den başlar; bu ayınsa sınırın altındayken bir artar.
	filter := bson.D{{Key: "_id", Value: userID}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "aiMessagesMonth", Value: bson.D{{Key: "$ne", Value: month}}}},
		bson.D{{Key: "aiMessagesUsed", Value: bson.D{{Key: "$exists", Value: false}}}},
		bson.D{{Key: "aiMessagesUsed", Value: bson.D{{Key: "$lt", Value: limit}}}},
	}}}
	update := mongo.Pipeline{{{Key: "$set", Value: bson.D{
		{Key: "aiMessagesUsed", Value: bson.D{{Key: "$cond", Value: bson.A{
			bson.D{{Key: "$eq", Value: bson.A{"$aiMessagesMonth", month}}},
			bson.D{{Key: "$add", Value: bson.A{bson.D{{Key: "$ifNull", Value: bson.A{"$aiMessagesUsed", 0}}}, 1}}},
			1,
		}}}},
		{Key: "aiMessagesMonth", Value: month},
		{Key: "updatedAt", Value: msTime(now)},
	}}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	for attempt := 0; attempt < 2; attempt++ {
		var out struct {
			Used int `bson:"aiMessagesUsed"`
		}
		err := s.profiles.FindOneAndUpdate(ctx, filter, update, opts).Decode(&out)
		if err == nil {
			return out.Used, true, nil
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return 0, false, err
		}
		// Profil belgesi yok ya da sınır dolu: belge yoksa ilk mesajla açılır.
		_, err = s.profiles.InsertOne(ctx, bson.D{
			{Key: "_id", Value: userID}, {Key: "aiMessagesUsed", Value: 1},
			{Key: "aiMessagesMonth", Value: month}, {Key: "updatedAt", Value: msTime(now)},
		})
		if err == nil {
			return 1, true, nil
		}
		if !mongo.IsDuplicateKeyError(err) {
			return 0, false, err
		}
		// Belge var: ya sınır doldu ya da aynı anda açıldı (bir kez daha dene).
	}
	used, err := s.aiMessagesRead(ctx, userID, month)
	return used, false, err
}

func (s *Store) RefundAIMessage(ctx context.Context, userID store.ID, month string, now time.Time) error {
	_, err := s.profiles.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: userID}, {Key: "aiMessagesMonth", Value: month}, {Key: "aiMessagesUsed", Value: bson.D{{Key: "$gt", Value: 0}}}},
		bson.D{{Key: "$inc", Value: bson.D{{Key: "aiMessagesUsed", Value: -1}}}, {Key: "$set", Value: bson.D{{Key: "updatedAt", Value: msTime(now)}}}})
	return err
}

func (s *Store) ResetAIMessages(ctx context.Context, userID store.ID, month string, now time.Time) (bool, error) {
	res, err := s.profiles.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: userID}, {Key: "aiMessagesUsed", Value: bson.D{{Key: "$gt", Value: 0}}},
			{Key: "aiMessagesMonth", Value: bson.D{{Key: "$ne", Value: month}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "aiMessagesUsed", Value: 0}, {Key: "aiMessagesMonth", Value: month},
			{Key: "updatedAt", Value: msTime(now)}}}})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount == 1, nil
}

func (s *Store) ResetGoalsSavedThisMonth(ctx context.Context, userID store.ID, month string, monthStart, now time.Time) (int, error) {
	filter := bson.D{
		{Key: "userId", Value: userID},
		{Key: "savedThisMonth", Value: bson.D{{Key: "$ne", Value: decimal.Decimal("0")}}},
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "savedMonth", Value: bson.D{{Key: "$exists", Value: true}, {Key: "$ne", Value: month}}}},
			bson.D{{Key: "savedMonth", Value: bson.D{{Key: "$exists", Value: false}}}, {Key: "updatedAt", Value: bson.D{{Key: "$lt", Value: msTime(monthStart)}}}},
		}},
	}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "savedThisMonth", Value: decimal.Decimal("0.00")},
		{Key: "savedMonth", Value: month},
		{Key: "updatedAt", Value: msTime(now)},
	}}}
	res, err := s.goals.UpdateMany(ctx, filter, update)
	if err != nil {
		return 0, err
	}
	return int(res.ModifiedCount), nil
}

func (s *Store) AddNetWorthSnapshot(ctx context.Context, userID store.ID, snap store.NetWorthSnapshot, now time.Time) (bool, error) {
	// Yalnızca ayın kaydı yoksa eklenir; liste aya göre sıralanır ve en yeni
	// kayıtlarla sınırlanır. Profil yoksa açılır; ay varsa filtre tutmaz ve
	// upsert _id çakışmasına düşer (eklenmedi).
	filter := bson.D{{Key: "_id", Value: userID}, {Key: "netWorthSnapshots.month", Value: bson.D{{Key: "$ne", Value: snap.Month}}}}
	update := bson.D{
		{Key: "$push", Value: bson.D{{Key: "netWorthSnapshots", Value: bson.D{
			{Key: "$each", Value: bson.A{snap}},
			{Key: "$sort", Value: bson.D{{Key: "month", Value: 1}}},
			{Key: "$slice", Value: -store.MaxNetWorthSnapshots},
		}}}},
		{Key: "$set", Value: bson.D{{Key: "updatedAt", Value: msTime(now)}}},
	}
	res, err := s.profiles.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return res.ModifiedCount == 1 || res.UpsertedCount == 1, nil
}

func (s *Store) RebaseRecurring(ctx context.Context, userID store.ID, r store.RecurringRebase, now time.Time) (bool, error) {
	filter := bson.D{
		{Key: "userId", Value: userID},
		{Key: "id", Value: strings.ToUpper(r.ID)},
		{Key: "nextDate", Value: msTime(r.ExpectNextDate)},
	}
	if r.ExpectBase == nil {
		filter = append(filter, bson.E{Key: "nextDateBase", Value: bson.D{{Key: "$exists", Value: false}}})
	} else {
		filter = append(filter, bson.E{Key: "nextDateBase", Value: msTime(*r.ExpectBase)})
	}
	reflected := make(bson.A, 0, len(r.Reflected))
	for _, id := range r.Reflected {
		reflected = append(reflected, strings.ToUpper(id))
	}
	next := msTime(r.NextDate)
	res, err := s.recurring.UpdateOne(ctx, filter, bson.D{{Key: "$set", Value: bson.D{
		{Key: "nextDateBase", Value: next},
		{Key: "reflected", Value: reflected},
		{Key: "nextDate", Value: next},
		{Key: "updatedAt", Value: msTime(now)},
	}}})
	if err != nil {
		return false, err
	}
	return res.MatchedCount == 1, nil
}
