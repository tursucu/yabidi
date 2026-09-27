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

// Finans verisi (v1). Her kayıt {_id, userId, id, …, updatedAt} belgesidir;
// (userId, id) tekildir. Profil financeProfiles'ta _id = userId ile durur.
// Mongo tek düğüm olduğu için çok belgeli işlem yoktur: her yazma
// idempotenttir, yarıda kalan parti yeniden gönderilerek tamamlanır.

func (s *Store) financeCollections() []*mongo.Collection {
	return []*mongo.Collection{s.accounts, s.transactions, s.budgets, s.goals, s.recurring, s.notifications}
}

func (s *Store) FinanceState(ctx context.Context, userID store.ID) (store.FinanceState, error) {
	var st store.FinanceState
	var err error
	if st.Accounts, err = findAll[store.Account](ctx, s.accounts, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Transactions, err = findAll[store.Transaction](ctx, s.transactions, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Budgets, err = findAll[store.Budget](ctx, s.budgets, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Goals, err = findAll[store.Goal](ctx, s.goals, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Recurring, err = findAll[store.RecurringPayment](ctx, s.recurring, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Notifications, err = findAll[store.Notification](ctx, s.notifications, userID); err != nil {
		return store.FinanceState{}, err
	}
	if st.Profile, err = s.resolvedProfile(ctx, userID); err != nil {
		return store.FinanceState{}, err
	}
	return st, nil
}

func (s *Store) FinanceProfile(ctx context.Context, userID store.ID) (store.FinanceProfile, error) {
	return s.resolvedProfile(ctx, userID)
}

// profilePatch saklanan profil belgesidir; yoksa boş (her alan varsayılan).
func (s *Store) profilePatch(ctx context.Context, userID store.ID) (store.FinanceProfilePatch, error) {
	var p store.FinanceProfilePatch
	err := s.profiles.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&p)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return store.FinanceProfilePatch{}, err
	}
	return p, nil
}

// resolvedProfile varsayılanları doldurulmuş profildir; selamlama adı
// yazılmamışsa kullanıcı kaydındaki addır (FinanceProfilePatch.Resolve).
func (s *Store) resolvedProfile(ctx context.Context, userID store.ID) (store.FinanceProfile, error) {
	p, err := s.profilePatch(ctx, userID)
	if err != nil {
		return store.FinanceProfile{}, err
	}
	firstName := ""
	if p.UserName == nil {
		u, err := s.GetUser(ctx, userID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return store.FinanceProfile{}, err
		}
		firstName = u.FirstName()
	}
	return p.Resolve(firstName), nil
}

// findAll kullanıcının kayıtlarını eklenme sırasıyla (_id) döndürür. Upsert
// belgeyi değiştirir ama _id'sini korur; yeni kaydın _id'si daha büyüktür.
func findAll[T any](ctx context.Context, coll *mongo.Collection, userID store.ID) ([]T, error) {
	cur, err := coll.Find(ctx, bson.D{{Key: "userId", Value: userID}}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	list := []T{}
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Store) ApplyFinanceChanges(ctx context.Context, userID store.ID, ch store.FinanceChanges, now time.Time) (int, int, error) {
	ch = ch.Normalize(userID, now)
	if ch.Profile != nil && !ch.Profile.Empty() {
		if err := s.patchProfile(ctx, userID, *ch.Profile, now); err != nil {
			return 0, 0, err
		}
	}
	steps := []func() (int, error){
		func() (int, error) {
			return applyDocs(ctx, s.accounts, userID, ch.UpsertAccounts, func(a store.Account) string { return a.ID }, ch.DeleteAccounts)
		},
		func() (int, error) {
			return applyDocs(ctx, s.transactions, userID, ch.UpsertTransactions, func(t store.Transaction) string { return t.ID }, ch.DeleteTransactions)
		},
		func() (int, error) {
			return applyDocs(ctx, s.budgets, userID, ch.UpsertBudgets, func(b store.Budget) string { return b.ID }, ch.DeleteBudgets)
		},
		func() (int, error) {
			return applyDocs(ctx, s.goals, userID, ch.UpsertGoals, func(g store.Goal) string { return g.ID }, ch.DeleteGoals)
		},
		func() (int, error) {
			return applyDocs(ctx, s.recurring, userID, ch.UpsertRecurring, func(r store.RecurringPayment) string { return r.ID }, ch.DeleteRecurring)
		},
		func() (int, error) {
			return applyDocs(ctx, s.notifications, userID, ch.UpsertNotifications, func(n store.Notification) string { return n.ID }, ch.DeleteNotifications)
		},
	}
	deleted := 0
	for _, step := range steps {
		n, err := step()
		if err != nil {
			return 0, 0, err
		}
		deleted += n
	}
	return ch.Upserts(), deleted, nil
}

// applyDocs önce upsert'leri, sonra silmeleri uygular; silinen sayısını döndürür.
func applyDocs[T any](ctx context.Context, coll *mongo.Collection, userID store.ID, upserts []T, id func(T) string, deletes []string) (int, error) {
	if len(upserts) > 0 {
		models := make([]mongo.WriteModel, 0, len(upserts))
		for _, d := range upserts {
			// Belgede _id yok: yeni kayıtta sunucu üretir, var olanda korunur.
			models = append(models, mongo.NewReplaceOneModel().
				SetFilter(bson.D{{Key: "userId", Value: userID}, {Key: "id", Value: id(d)}}).
				SetReplacement(d).
				SetUpsert(true))
		}
		// Sıralı yazma: yeni kayıtlar partideki sırayla eklenir.
		_, err := coll.BulkWrite(ctx, models)
		if mongo.IsDuplicateKeyError(err) {
			// Aynı kaydın eşzamanlı ilk eklenmesi: diğer yazma kazandı, tekrar dene.
			_, err = coll.BulkWrite(ctx, models)
		}
		if err != nil {
			return 0, fmt.Errorf("%s: %w", coll.Name(), err)
		}
	}
	if len(deletes) == 0 {
		return 0, nil
	}
	res, err := coll.DeleteMany(ctx, bson.D{
		{Key: "userId", Value: userID},
		{Key: "id", Value: bson.D{{Key: "$in", Value: deletes}}},
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", coll.Name(), err)
	}
	return int(res.DeletedCount), nil
}

// profileSet profilin $set belgesidir: yalnızca dolu alanlar ve updatedAt.
type profileSet struct {
	store.FinanceProfilePatch `bson:",inline"`
	UpdatedAt                 time.Time `bson:"updatedAt"`
}

func (s *Store) patchProfile(ctx context.Context, userID store.ID, p store.FinanceProfilePatch, now time.Time) error {
	filter := bson.D{{Key: "_id", Value: userID}}
	update := bson.D{{Key: "$set", Value: profileSet{p, now.UTC().Truncate(time.Millisecond)}}}
	opts := options.UpdateOne().SetUpsert(true)
	_, err := s.profiles.UpdateOne(ctx, filter, update, opts)
	if mongo.IsDuplicateKeyError(err) {
		_, err = s.profiles.UpdateOne(ctx, filter, update, opts)
	}
	return err
}

func (s *Store) DeleteUserData(ctx context.Context, userID store.ID) error {
	byUser := bson.D{{Key: "userId", Value: userID}}
	colls := append(s.financeCollections(), s.messages, s.convs, s.memory, s.tombstones, s.sessions, s.widgets,
		s.devices, s.sentReminders, s.codes, s.reports)
	for _, coll := range colls {
		if _, err := coll.DeleteMany(ctx, byUser); err != nil {
			return fmt.Errorf("%s: %w", coll.Name(), err)
		}
	}
	// E-posta kullanıcısının adresine giden, henüz kullanılmamış giriş kodu.
	u, err := s.GetUser(ctx, userID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("%s: %w", colUsers, err)
	}
	if err == nil && u.Provider == store.ProviderEmail {
		if _, err := s.codes.DeleteMany(ctx, bson.D{{Key: "purpose", Value: store.CodeEmail}, {Key: "target", Value: u.ProviderSub}}); err != nil {
			return fmt.Errorf("%s: %w", colCodes, err)
		}
	}
	byID := bson.D{{Key: "_id", Value: userID}}
	if _, err := s.profiles.DeleteOne(ctx, byID); err != nil {
		return fmt.Errorf("%s: %w", colProfiles, err)
	}
	if _, err := s.photos.DeleteOne(ctx, byID); err != nil {
		return fmt.Errorf("%s: %w", colPhotos, err)
	}
	if _, err := s.assistant.DeleteOne(ctx, byID); err != nil {
		return fmt.Errorf("%s: %w", colAssistant, err)
	}
	if err := s.deleteUserBilling(ctx, userID); err != nil {
		return err
	}
	// Apple token'ı silinmez, Apple'da iptal edilmek üzere kuyruğa taşınır (siwa işler).
	if err := s.queueAppleRevocation(ctx, userID); err != nil {
		return fmt.Errorf("%s: %w", colAppleRevocations, err)
	}
	// Kullanıcı kaydı en son: yarıda kalırsa kullanıcı yeniden girip tekrar silebilir.
	if _, err := s.users.DeleteOne(ctx, byID); err != nil {
		return fmt.Errorf("%s: %w", colUsers, err)
	}
	return nil
}

// financeValidators finans koleksiyonlarının JSON şema kuralları. Tutarlar
// Decimal128 olmak zorundadır; double reddedilir. Enum'lar GraphQL'de denetlenir.
func financeValidators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	dec := bson.M{"bsonType": "decimal"}
	integer := bson.M{"bsonType": bson.A{"int", "long"}}
	boolean := bson.M{"bsonType": "bool"}
	str := bson.M{"bsonType": "string"}
	uuid := bson.M{"bsonType": "string", "minLength": 36, "maxLength": 36}
	currency := bson.M{"bsonType": "string", "minLength": 3, "maxLength": 3}
	entity := func(required []string, props bson.M) bson.M {
		req := bson.A{"userId", "id", "updatedAt"}
		for _, r := range required {
			req = append(req, r)
		}
		props["userId"], props["id"], props["updatedAt"] = objectID, uuid, date
		return bson.M{"bsonType": "object", "required": req, "properties": props}
	}
	return map[string]bson.M{
		colAccounts: entity(
			[]string{"name", "institution", "kind", "balance", "currency", "connectionBroken", "isManual", "isArchived"},
			bson.M{
				"name": str, "institution": str, "kind": str, "balance": dec, "currency": currency,
				"lastFour": bson.M{"bsonType": "string", "minLength": 4, "maxLength": 4}, "note": str,
				"monthChangePercent": bson.M{"bsonType": "double"},
				"connectionBroken":   boolean, "isManual": boolean, "isArchived": boolean,
				"cardLimit": dec, "statementDay": integer, "monthlyInterestPercent": dec, "annualInterestPercent": dec, "minimumPayment": dec,
				"minimumPaymentPercent": dec, "nextPaymentAmount": dec, "nextPaymentDate": date,
				"originalBalance": dec, "installmentsPaid": integer, "installmentsTotal": integer,
			}),
		colTransactions: entity(
			[]string{"title", "amount", "kind", "category", "date", "source", "isRecurring", "needsReview", "receiptMatched", "currency"},
			bson.M{
				"title": str, "amount": dec, "kind": str, "category": str, "accountID": uuid, "toAccountID": uuid,
				"date": date, "note": str, "source": str, "isRecurring": boolean,
				"installmentCurrent": integer, "installmentTotal": integer,
				"needsReview": boolean, "receiptMatched": boolean, "currency": currency, "approxTRY": dec,
			}),
		colBudgets: entity(
			[]string{"category", "limit", "isFixed"},
			bson.M{"category": str, "limit": dec, "isFixed": boolean}),
		colGoals: entity(
			[]string{"name", "symbol", "target", "saved", "savedThisMonth"},
			bson.M{
				"name": str, "symbol": str, "target": dec, "saved": dec, "deadline": date,
				"savedThisMonth": dec, "completedAt": date, "accountID": uuid,
			}),
		colRecurring: entity(
			[]string{"title", "amount", "category", "frequency", "nextDate", "isSubscription", "isIncome", "isPaused"},
			bson.M{
				"title": str, "amount": dec, "category": str, "accountID": uuid, "frequency": str,
				"nextDate": date, "isSubscription": boolean, "isIncome": boolean, "isPaused": boolean,
			}),
		colNotifications: entity(
			[]string{"title", "body", "date", "kind", "isRead", "tone"},
			bson.M{"title": str, "body": str, "date": date, "kind": str, "isRead": boolean, "tone": str, "link": str}),
		colProfiles: {
			"bsonType": "object",
			"required": bson.A{"_id", "updatedAt"},
			"properties": bson.M{
				"_id":               objectID,
				"userName":          str,
				"onboarded":         boolean,
				"debtStrategy":      str,
				"debtMonthlyBudget": dec,
				"aiMessagesUsed":    bson.M{"bsonType": bson.A{"int", "long"}, "minimum": 0},
				"amountsHidden":     boolean,
				"notifyPayments":    boolean,
				"paymentReminderDays": bson.M{"bsonType": bson.A{"int", "long"}, "minimum": 0,
					"maximum": store.MaxPaymentReminderDays},
				"notifyBudget": boolean,
				"notifyWeekly": boolean,
				"timeZone":     bson.M{"bsonType": "string", "minLength": 1, "maxLength": 64},
				"baseCurrency": currency,
				"country":      bson.M{"bsonType": "string", "minLength": 2, "maxLength": 2},
				"locale":       bson.M{"bsonType": "string", "minLength": 2, "maxLength": 35},
				"netWorthSnapshots": bson.M{
					"bsonType": "array",
					"maxItems": 120,
					"items": bson.M{
						"bsonType":   "object",
						"required":   bson.A{"month", "value"},
						"properties": bson.M{"month": bson.M{"bsonType": "string", "pattern": `^\d{4}-(0[1-9]|1[0-2])$`}, "value": dec},
					},
				},
				"updatedAt": date,
			},
		},
	}
}
