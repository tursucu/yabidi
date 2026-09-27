// Package mongostore store arayüzlerinin MongoDB (resmi sürücü v2) uygulamasıdır.
//
// Kullanıcı verisine giden her filtre userId içerir. Koleksiyonlar JSON
// şema doğrulayıcıları ve benzersiz indekslerle açılır (EnsureSchema).
package mongostore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Koleksiyon adları.
const (
	colUsers      = "users"
	colSessions   = "sessions"
	colConvs      = "conversations"
	colMessages   = "messages"
	colMemory     = "memory_items"
	colTombstones = "memory_tombstones"

	// Finans verisi (v1).
	colAccounts      = "accounts"
	colTransactions  = "transactions"
	colBudgets       = "budgets"
	colGoals         = "goals"
	colRecurring     = "recurring"
	colNotifications = "notifications"
	colProfiles      = "financeProfiles"

	// Giriş, telefon doğrulaması ve bildirimler.
	colCodes         = "verificationCodes"
	colDevices       = "devices"
	colSentReminders = "sentReminders"

	// Profil fotoğrafları (_id = kullanıcı).
	colPhotos = "userPhotos"

	// Widget'ların salt okunur token'ları.
	colWidgetTokens = "widgetTokens"
	// App Store abonelikleri ve işlenmiş sunucu bildirimleri (billing.go).
	colAppStoreSubs          = "appStoreSubscriptions"
	colAppStoreNotifications = "appStoreNotifications"
)

// Store MongoDB deposudur.
type Store struct {
	client     *mongo.Client
	db         *mongo.Database
	users      *mongo.Collection
	sessions   *mongo.Collection
	convs      *mongo.Collection
	messages   *mongo.Collection
	memory     *mongo.Collection
	tombstones *mongo.Collection

	accounts      *mongo.Collection
	transactions  *mongo.Collection
	budgets       *mongo.Collection
	goals         *mongo.Collection
	recurring     *mongo.Collection
	notifications *mongo.Collection
	profiles      *mongo.Collection

	codes         *mongo.Collection
	devices       *mongo.Collection
	sentReminders *mongo.Collection

	photos *mongo.Collection

	assistant    *mongo.Collection
	reports      *mongo.Collection
	reviewLogins *mongo.Collection

	appleTokens      *mongo.Collection
	appleRevocations *mongo.Collection
	widgets          *mongo.Collection

	appStoreSubs          *mongo.Collection
	appStoreNotifications *mongo.Collection
}

var _ store.Store = (*Store)(nil)

// Connect bağlanır ve sunucuya ping atar.
func Connect(ctx context.Context, uri, database string) (*Store, error) {
	client, err := mongo.Connect(options.Client().
		ApplyURI(uri).
		SetAppName("yabidi-api").
		SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		return nil, fmt.Errorf("mongo bağlantısı: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	db := client.Database(database)
	return &Store{
		client:     client,
		db:         db,
		users:      db.Collection(colUsers),
		sessions:   db.Collection(colSessions),
		convs:      db.Collection(colConvs),
		messages:   db.Collection(colMessages),
		memory:     db.Collection(colMemory),
		tombstones: db.Collection(colTombstones),

		accounts:      db.Collection(colAccounts),
		transactions:  db.Collection(colTransactions),
		budgets:       db.Collection(colBudgets),
		goals:         db.Collection(colGoals),
		recurring:     db.Collection(colRecurring),
		notifications: db.Collection(colNotifications),
		profiles:      db.Collection(colProfiles),

		codes:         db.Collection(colCodes),
		devices:       db.Collection(colDevices),
		sentReminders: db.Collection(colSentReminders),

		photos: db.Collection(colPhotos),

		assistant:    db.Collection(colAssistant),
		reports:      db.Collection(colReports),
		reviewLogins: db.Collection(colReviewLogins),

		appleTokens:      db.Collection(colAppleTokens),
		appleRevocations: db.Collection(colAppleRevocations),
		widgets:          db.Collection(colWidgetTokens),

		appStoreSubs:          db.Collection(colAppStoreSubs),
		appStoreNotifications: db.Collection(colAppStoreNotifications),
	}, nil
}

// Ping sağlık kontrolü içindir.
func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx, readpref.Primary())
}

// Close bağlantıyı kapatır.
func (s *Store) Close(ctx context.Context) error { return s.client.Disconnect(ctx) }

// DropDatabase yalnızca testlerde kullanılır.
func (s *Store) DropDatabase(ctx context.Context) error { return s.db.Drop(ctx) }

// EnsureSchema doğrulayıcıları ve indeksleri kurar. Tekrar çağrılabilir.
func (s *Store) EnsureSchema(ctx context.Context) error {
	schemas := validators()
	maps.Copy(schemas, financeValidators())
	maps.Copy(schemas, notifyValidators())
	maps.Copy(schemas, photoValidators())
	maps.Copy(schemas, assistantValidators())
	maps.Copy(schemas, reviewValidators())
	maps.Copy(schemas, appleValidators())
	maps.Copy(schemas, widgetValidators())
	maps.Copy(schemas, billingValidators())
	for name, schema := range schemas {
		if err := s.ensureCollection(ctx, name, schema); err != nil {
			return err
		}
	}
	indexes := map[*mongo.Collection][]mongo.IndexModel{
		s.users: {
			{Keys: bson.D{{Key: "provider", Value: 1}, {Key: "providerSub", Value: 1}}, Options: options.Index().SetUnique(true)},
		},
		s.sessions: {
			{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "familyId", Value: 1}}},
			{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
		s.convs: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "updatedAt", Value: -1}, {Key: "_id", Value: -1}}},
		},
		s.messages: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "conversationId", Value: 1}, {Key: "seq", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "conversationId", Value: 1}, {Key: "visible", Value: 1}, {Key: "seq", Value: -1}}},
			// Belge metni silme turu (PurgeDocumentBlocks). Kısmi: yalnızca belge taşıyan mesajlar.
			{Keys: bson.D{{Key: "blocks.origin", Value: 1}, {Key: "blocks.purged", Value: 1}, {Key: "createdAt", Value: 1}},
				Options: options.Index().SetPartialFilterExpression(bson.D{{Key: "blocks.origin", Value: store.OriginDocument}})},
		},
		s.memory: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "hash", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "createdAt", Value: 1}}},
		},
		s.tombstones: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "hash", Value: 1}}, Options: options.Index().SetUnique(true)},
			{Keys: bson.D{{Key: "createdAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(365 * 24 * 3600)},
		},
	}
	for _, coll := range s.financeCollections() {
		indexes[coll] = []mongo.IndexModel{
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "id", Value: 1}}, Options: options.Index().SetUnique(true)},
		}
	}
	maps.Copy(indexes, s.notifyIndexes())
	maps.Copy(indexes, s.assistantIndexes())
	maps.Copy(indexes, s.reviewIndexes())
	maps.Copy(indexes, s.appleIndexes())
	maps.Copy(indexes, s.widgetIndexes())
	maps.Copy(indexes, s.billingIndexes())
	indexes[s.transactions] = append(indexes[s.transactions],
		mongo.IndexModel{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "date", Value: 1}}})
	for coll, models := range indexes {
		if _, err := coll.Indexes().CreateMany(ctx, models); err != nil {
			return fmt.Errorf("%s indeksleri: %w", coll.Name(), err)
		}
	}
	return nil
}

func (s *Store) ensureCollection(ctx context.Context, name string, schema bson.M) error {
	validator := bson.M{"$jsonSchema": schema}
	err := s.db.CreateCollection(ctx, name, options.CreateCollection().
		SetValidator(validator).
		SetValidationLevel("strict").
		SetValidationAction("error"))
	if err == nil {
		return nil
	}
	var cmdErr mongo.CommandError
	if errors.As(err, &cmdErr) && cmdErr.Code == 48 { // NamespaceExists
		return s.db.RunCommand(ctx, bson.D{
			{Key: "collMod", Value: name},
			{Key: "validator", Value: validator},
			{Key: "validationLevel", Value: "strict"},
		}).Err()
	}
	return fmt.Errorf("%s koleksiyonu: %w", name, err)
}

// validators ucuz JSON şema kuralları: zorunlu alanlar, türler, sınırlar.
func validators() map[string]bson.M {
	objectID := bson.M{"bsonType": "objectId"}
	date := bson.M{"bsonType": "date"}
	integer := bson.M{"bsonType": bson.A{"int", "long"}}
	return map[string]bson.M{
		colUsers: {
			"bsonType": "object",
			"required": bson.A{"provider", "providerSub", "createdAt"},
			"properties": bson.M{
				"provider":       bson.M{"enum": bson.A{store.ProviderApple, store.ProviderGoogle, store.ProviderEmail, store.ProviderDev}},
				"providerSub":    bson.M{"bsonType": "string", "minLength": 1, "maxLength": 320},
				"email":          bson.M{"bsonType": "string", "maxLength": 320},
				"emailVerified":  bson.M{"bsonType": "bool"},
				"emailSetByUser": bson.M{"bsonType": "bool"},
				"displayName":    bson.M{"bsonType": "string", "maxLength": 200},
				// Uygulama 50 karakteri zorlar (store.MaxNameLen); burada bayt payı bırakılır.
				"givenName":     bson.M{"bsonType": "string", "maxLength": 200},
				"familyName":    bson.M{"bsonType": "string", "maxLength": 200},
				"nameSetByUser": bson.M{"bsonType": "bool"},
				"reviewAccount": bson.M{"bsonType": "bool"},
				"createdAt":     date,
			},
		},
		colSessions: {
			"bsonType": "object",
			"required": bson.A{"userId", "familyId", "tokenHash", "createdAt", "expiresAt"},
			"properties": bson.M{
				"userId":    objectID,
				"familyId":  objectID,
				"tokenHash": bson.M{"bsonType": "string", "minLength": 64, "maxLength": 64},
				"expiresAt": date,
			},
		},
		colConvs: {
			"bsonType": "object",
			"required": bson.A{"userId", "createdAt", "seq"},
			"properties": bson.M{
				"userId": objectID,
				"title":  bson.M{"bsonType": "string", "maxLength": 200},
				"seq":    integer,
			},
		},
		colMessages: {
			"bsonType": "object",
			"required": bson.A{"userId", "conversationId", "seq", "role", "blocks", "createdAt"},
			"properties": bson.M{
				"userId":         objectID,
				"conversationId": objectID,
				"seq":            integer,
				"role":           bson.M{"enum": bson.A{store.RoleUser, store.RoleAssistant}},
				"blocks":         bson.M{"bsonType": "array"},
			},
		},
		colMemory: {
			"bsonType": "object",
			"required": bson.A{"userId", "text", "hash", "createdAt"},
			"properties": bson.M{
				"userId": objectID,
				// Uygulama 100 karakteri zorlar; burada bayt payı bırakılır.
				"text": bson.M{"bsonType": "string", "minLength": 1, "maxLength": 400},
				"hash": bson.M{"bsonType": "string", "minLength": 64, "maxLength": 64},
			},
		},
		colTombstones: {
			"bsonType": "object",
			"required": bson.A{"userId", "hash", "createdAt"},
			"properties": bson.M{
				"userId": objectID,
				"hash":   bson.M{"bsonType": "string", "minLength": 64, "maxLength": 64},
			},
		},
	}
}

// ---- Kimlik ----

func (s *Store) UpsertUser(ctx context.Context, provider, sub string, p store.Profile, now time.Time) (store.User, error) {
	now = now.UTC().Truncate(time.Millisecond)
	filter := bson.D{{Key: "provider", Value: provider}, {Key: "providerSub", Value: sub}}
	update := bson.D{
		{Key: "$set", Value: bson.D{{Key: "updatedAt", Value: now}, {Key: "lastLoginAt", Value: now}}},
		{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: store.NewID()}, {Key: "createdAt", Value: now}}},
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var u store.User
	err := s.users.FindOneAndUpdate(ctx, filter, update, opts).Decode(&u)
	if mongo.IsDuplicateKeyError(err) {
		// Eşzamanlı ilk giriş: diğer istek kaydı açtı, tekrar dene.
		err = s.users.FindOneAndUpdate(ctx, filter, update, opts).Decode(&u)
	}
	if err != nil {
		return store.User{}, err
	}
	before := u
	if !store.ApplyProfile(&u, p) {
		return u, nil
	}
	// Girişte gelen e-posta ve ad (store.ApplyProfile). Kullanıcı bu arada adresini
	// ya da adını uygulamada değiştirdiyse seçimi ezilmez: koşul tutmazsa kayıt
	// yeniden okunur, eksik kalan bir sonraki girişte yazılır.
	guard := bson.D{{Key: "_id", Value: u.ID}, {Key: "provider", Value: provider}, {Key: "providerSub", Value: sub}}
	var set bson.D
	if u.Email != before.Email || u.EmailVerified != before.EmailVerified {
		set = append(set, bson.E{Key: "email", Value: u.Email}, bson.E{Key: "emailVerified", Value: u.EmailVerified})
		guard = append(guard, bson.E{Key: "emailSetByUser", Value: bson.D{{Key: "$ne", Value: true}}})
	}
	if u.ReviewAccount != before.ReviewAccount {
		set = append(set, bson.E{Key: "reviewAccount", Value: u.ReviewAccount})
	}
	if u.GivenName != before.GivenName || u.FamilyName != before.FamilyName || u.DisplayName != before.DisplayName {
		set = append(set, bson.E{Key: "givenName", Value: u.GivenName}, bson.E{Key: "familyName", Value: u.FamilyName},
			bson.E{Key: "displayName", Value: u.DisplayName})
		guard = append(guard, bson.E{Key: "nameSetByUser", Value: bson.D{{Key: "$ne", Value: true}}})
	}
	res, err := s.users.UpdateOne(ctx, guard, bson.D{{Key: "$set", Value: set}})
	if err != nil {
		return store.User{}, err
	}
	if res.MatchedCount == 0 {
		return s.GetUser(ctx, u.ID)
	}
	return u, nil
}

func (s *Store) GetUser(ctx context.Context, userID store.ID) (store.User, error) {
	var u store.User
	err := s.users.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&u)
	return u, notFound(err)
}

func (s *Store) SetUserName(ctx context.Context, userID store.ID, given, family string, now time.Time) (store.User, error) {
	given, family = store.CleanName(given), store.CleanName(family)
	set := bson.D{
		{Key: "givenName", Value: given},
		{Key: "familyName", Value: family},
		{Key: "displayName", Value: store.JoinName(given, family)},
		{Key: "nameSetByUser", Value: true},
		{Key: "updatedAt", Value: now.UTC().Truncate(time.Millisecond)},
	}
	var u store.User
	err := s.users.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: userID}}, bson.D{{Key: "$set", Value: set}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&u)
	if err != nil {
		return store.User{}, notFound(err)
	}
	// Yazılmış selamlama adı silinir: selamlama yeniden adı izler.
	if _, err := s.profiles.UpdateOne(ctx, bson.D{{Key: "_id", Value: userID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "userName", Value: ""}}}}); err != nil {
		return store.User{}, fmt.Errorf("%s: %w", colProfiles, err)
	}
	return u, nil
}

func (s *Store) SetUserEmail(ctx context.Context, userID store.ID, email string, now time.Time) (store.User, error) {
	cur, err := s.GetUser(ctx, userID)
	if err != nil {
		return store.User{}, err
	}
	set := bson.D{
		{Key: "email", Value: email},
		{Key: "emailVerified", Value: true},
		{Key: "updatedAt", Value: now.UTC().Truncate(time.Millisecond)},
	}
	if cur.Provider == store.ProviderEmail {
		// Giriş kimliği de değişir; (provider, providerSub) tekil indeksi başka hesabın adresini reddeder.
		set = append(set, bson.E{Key: "providerSub", Value: email})
	} else {
		set = append(set, bson.E{Key: "emailSetByUser", Value: true})
	}
	var u store.User
	err = s.users.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: userID}, {Key: "provider", Value: cur.Provider}},
		bson.D{{Key: "$set", Value: set}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&u)
	if mongo.IsDuplicateKeyError(err) {
		return store.User{}, store.ErrTaken
	}
	return u, notFound(err)
}

func (s *Store) CreateSession(ctx context.Context, sess store.Session) error {
	sess.CreatedAt = sess.CreatedAt.UTC().Truncate(time.Millisecond)
	sess.ExpiresAt = sess.ExpiresAt.UTC().Truncate(time.Millisecond)
	_, err := s.sessions.InsertOne(ctx, sess)
	return err
}

func (s *Store) SessionByTokenHash(ctx context.Context, tokenHash string) (store.Session, error) {
	var sess store.Session
	err := s.sessions.FindOne(ctx, bson.D{{Key: "tokenHash", Value: tokenHash}}).Decode(&sess)
	return sess, notFound(err)
}

func (s *Store) MarkSessionRotated(ctx context.Context, userID, sessionID store.ID, now time.Time) (bool, error) {
	res, err := s.sessions.UpdateOne(ctx,
		bson.D{
			{Key: "_id", Value: sessionID},
			{Key: "userId", Value: userID},
			{Key: "rotatedAt", Value: bson.D{{Key: "$exists", Value: false}}},
			{Key: "revokedAt", Value: bson.D{{Key: "$exists", Value: false}}},
		},
		bson.D{{Key: "$set", Value: bson.D{{Key: "rotatedAt", Value: now.UTC()}}}})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount == 1, nil
}

func (s *Store) RevokeSessionFamily(ctx context.Context, userID, familyID store.ID, now time.Time) error {
	_, err := s.sessions.UpdateMany(ctx,
		bson.D{
			{Key: "userId", Value: userID},
			{Key: "familyId", Value: familyID},
			{Key: "revokedAt", Value: bson.D{{Key: "$exists", Value: false}}},
		},
		bson.D{{Key: "$set", Value: bson.D{{Key: "revokedAt", Value: now.UTC()}}}})
	if err != nil {
		return err
	}
	return s.deleteWidgetTokens(ctx, userID, familyID)
}

func (s *Store) SessionActive(ctx context.Context, userID, sessionID store.ID, now time.Time) (bool, error) {
	n, err := s.sessions.CountDocuments(ctx, bson.D{
		{Key: "_id", Value: sessionID},
		{Key: "userId", Value: userID},
		{Key: "revokedAt", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "expiresAt", Value: bson.D{{Key: "$gt", Value: now.UTC()}}},
	}, options.Count().SetLimit(1))
	return n == 1, err
}

// ---- Sohbetler ----

func (s *Store) CreateConversation(ctx context.Context, userID store.ID, title string, now time.Time) (store.Conversation, error) {
	now = now.UTC().Truncate(time.Millisecond)
	c := store.Conversation{ID: store.NewID(), UserID: userID, Title: title, CreatedAt: now, UpdatedAt: now}
	_, err := s.convs.InsertOne(ctx, c)
	return c, err
}

func (s *Store) GetConversation(ctx context.Context, userID, convID store.ID) (store.Conversation, error) {
	var c store.Conversation
	err := s.convs.FindOne(ctx, bson.D{{Key: "_id", Value: convID}, {Key: "userId", Value: userID}}).Decode(&c)
	return c, notFound(err)
}

func (s *Store) ListConversations(ctx context.Context, userID store.ID, limit int, cursor string) ([]store.Conversation, string, error) {
	filter := bson.D{{Key: "userId", Value: userID}}
	if cursor != "" {
		t, id, err := store.DecodeConvCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "updatedAt", Value: bson.D{{Key: "$lt", Value: t}}}},
			bson.D{{Key: "updatedAt", Value: t}, {Key: "_id", Value: bson.D{{Key: "$lt", Value: id}}}},
		}})
	}
	cur, err := s.convs.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "updatedAt", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limit+1)))
	if err != nil {
		return nil, "", err
	}
	var list []store.Conversation
	if err := cur.All(ctx, &list); err != nil {
		return nil, "", err
	}
	next := ""
	if len(list) > limit {
		list = list[:limit]
		last := list[len(list)-1]
		next = store.EncodeConvCursor(last.UpdatedAt, last.ID)
	}
	return list, next, nil
}

func (s *Store) LockConversation(ctx context.Context, userID, convID store.ID, until, now time.Time) error {
	res, err := s.convs.UpdateOne(ctx,
		bson.D{
			{Key: "_id", Value: convID},
			{Key: "userId", Value: userID},
			{Key: "$or", Value: bson.A{
				bson.D{{Key: "lockedUntil", Value: bson.D{{Key: "$exists", Value: false}}}},
				bson.D{{Key: "lockedUntil", Value: bson.D{{Key: "$lte", Value: now.UTC()}}}},
			}},
		},
		bson.D{{Key: "$set", Value: bson.D{{Key: "lockedUntil", Value: until.UTC()}}}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 1 {
		return nil
	}
	if _, err := s.GetConversation(ctx, userID, convID); err != nil {
		return err
	}
	return store.ErrBusy
}

func (s *Store) UnlockConversation(ctx context.Context, userID, convID store.ID) error {
	_, err := s.convs.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: convID}, {Key: "userId", Value: userID}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "lockedUntil", Value: ""}}}})
	return err
}

func (s *Store) AppendMessages(ctx context.Context, userID, convID store.ID, msgs []store.Message, now time.Time) ([]store.Message, error) {
	if len(msgs) == 0 {
		return nil, nil
	}
	now = now.UTC().Truncate(time.Millisecond)
	n := int64(len(msgs))
	var turns int64
	for _, m := range msgs {
		if m.HasUserText() {
			turns++
		}
	}
	var c store.Conversation
	err := s.convs.FindOneAndUpdate(ctx,
		bson.D{{Key: "_id", Value: convID}, {Key: "userId", Value: userID}},
		bson.D{
			{Key: "$inc", Value: bson.D{{Key: "seq", Value: n}, {Key: "messageCount", Value: n}, {Key: "userTurns", Value: turns}}},
			{Key: "$set", Value: bson.D{{Key: "updatedAt", Value: now}}},
		},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&c)
	if err != nil {
		return nil, notFound(err)
	}
	first := c.Seq - n + 1
	out := make([]store.Message, len(msgs))
	docs := make([]any, len(msgs))
	for i, m := range msgs {
		if m.ID.IsZero() {
			m.ID = store.NewID()
		}
		m.UserID = userID
		m.ConversationID = convID
		m.Seq = first + int64(i)
		m.CreatedAt = now
		if m.Blocks == nil {
			m.Blocks = []store.Block{}
		}
		out[i] = m
		docs[i] = m
	}
	if _, err := s.messages.InsertMany(ctx, docs); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) RecentMessages(ctx context.Context, userID, convID store.ID, limit int) ([]store.Message, error) {
	cur, err := s.messages.Find(ctx,
		bson.D{{Key: "userId", Value: userID}, {Key: "conversationId", Value: convID}},
		options.Find().SetSort(bson.D{{Key: "seq", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	var list []store.Message
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	slices.Reverse(list)
	return list, nil
}

func (s *Store) ListVisibleMessages(ctx context.Context, userID, convID store.ID, limit int, cursor string) ([]store.Message, string, error) {
	filter := bson.D{
		{Key: "userId", Value: userID},
		{Key: "conversationId", Value: convID},
		{Key: "visible", Value: true},
	}
	if cursor != "" {
		seq, err := store.DecodeSeqCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		filter = append(filter, bson.E{Key: "seq", Value: bson.D{{Key: "$lt", Value: seq}}})
	}
	cur, err := s.messages.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "seq", Value: -1}}).
		SetLimit(int64(limit+1)))
	if err != nil {
		return nil, "", err
	}
	var list []store.Message
	if err := cur.All(ctx, &list); err != nil {
		return nil, "", err
	}
	next := ""
	if len(list) > limit {
		list = list[:limit]
		next = store.EncodeSeqCursor(list[len(list)-1].Seq)
	}
	return list, next, nil
}

func (s *Store) UserTexts(ctx context.Context, userID, convID store.ID, limit int) ([]string, error) {
	cur, err := s.messages.Find(ctx,
		bson.D{
			{Key: "userId", Value: userID},
			{Key: "conversationId", Value: convID},
			{Key: "role", Value: store.RoleUser},
			{Key: "visible", Value: true},
		},
		options.Find().SetSort(bson.D{{Key: "seq", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	var list []store.Message
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	slices.Reverse(list)
	return userTexts(list), nil
}

func userTexts(list []store.Message) []string {
	var out []string
	for _, m := range list {
		for _, b := range m.Blocks {
			if b.Type == store.BlockText && b.Origin == store.OriginMessage && b.Text != "" {
				out = append(out, b.Text)
			}
		}
	}
	return out
}

func (s *Store) MarkExtracted(ctx context.Context, userID, convID store.ID, turns int64) error {
	_, err := s.convs.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: convID}, {Key: "userId", Value: userID}},
		bson.D{{Key: "$max", Value: bson.D{{Key: "extractedTurns", Value: turns}}}})
	return err
}

func (s *Store) DeleteAllConversations(ctx context.Context, userID store.ID) (int64, error) {
	if _, err := s.messages.DeleteMany(ctx, bson.D{{Key: "userId", Value: userID}}); err != nil {
		return 0, err
	}
	res, err := s.convs.DeleteMany(ctx, bson.D{{Key: "userId", Value: userID}})
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}

// PurgeDocumentBlocks tek UpdateMany'dir: silinmemiş belge bloğu olan eski
// mesajlarda yalnızca o bloklar (arrayFilters) yer tutucuyla değişir.
func (s *Store) PurgeDocumentBlocks(ctx context.Context, before time.Time) (int, error) {
	filter, update, arrayFilters := purgeDocumentsQuery(before)
	res, err := s.messages.UpdateMany(ctx, filter, update, options.UpdateMany().SetArrayFilters(arrayFilters))
	var we mongo.WriteException
	if errors.As(err, &we) {
		// Yazma hatasının ayrıntısı (errInfo) belgedeki değerleri taşıyabilir;
		// hata günlüğe gider, yalnızca kodlar kalır.
		return 0, fmt.Errorf("%s: yazma hatası, kodlar %v", colMessages, we.ErrorCodes())
	}
	if err != nil {
		return 0, err
	}
	return int(res.ModifiedCount), nil
}

// purgeDocumentsQuery belge metni silme sorgusu. Filtre kısmi (blocks.origin,
// blocks.purged, createdAt) indeksini kullanır (EnsureSchema): silinmiş
// bloklar aralığın dışında kalır, tur yalnızca bekleyen mesajları okur
// (TestPurgeDocumentBlocksUsesIndex). Üstteki "blocks.origin" eşitliği
// $elemMatch'le aynı şeyi söyler; planlayıcı kısmi indeksi ancak onunla seçer.
func purgeDocumentsQuery(before time.Time) (filter, update bson.D, arrayFilters []any) {
	pending := func(prefix string) bson.D {
		return bson.D{
			{Key: prefix + "origin", Value: store.OriginDocument},
			{Key: prefix + "purged", Value: bson.D{{Key: "$ne", Value: true}}},
		}
	}
	filter = bson.D{
		{Key: "blocks.origin", Value: store.OriginDocument},
		{Key: "blocks", Value: bson.D{{Key: "$elemMatch", Value: pending("")}}},
		{Key: "createdAt", Value: bson.D{{Key: "$lt", Value: before.UTC()}}},
	}
	update = bson.D{{Key: "$set", Value: bson.D{
		{Key: "blocks.$[doc].text", Value: store.PurgedDocumentText},
		{Key: "blocks.$[doc].purged", Value: true},
	}}}
	return filter, update, []any{pending("doc.")}
}

// ---- Hafıza ----

func (s *Store) ListMemory(ctx context.Context, userID store.ID) ([]store.MemoryItem, error) {
	cur, err := s.memory.Find(ctx, bson.D{{Key: "userId", Value: userID}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	list := []store.MemoryItem{}
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Store) ReplaceMemory(ctx context.Context, userID store.ID, texts []string, convID *store.ID, now time.Time) (bool, error) {
	now = now.UTC().Truncate(time.Millisecond)
	existing, err := s.ListMemory(ctx, userID)
	if err != nil {
		return false, err
	}
	plan := store.PlanReplace(existing, texts, store.MaxMemoryItems)
	if len(plan.Remove) > 0 {
		if _, err := s.memory.DeleteMany(ctx, bson.D{
			{Key: "userId", Value: userID},
			{Key: "_id", Value: bson.D{{Key: "$in", Value: plan.Remove}}},
		}); err != nil {
			return false, err
		}
	}
	if len(plan.Add) > 0 {
		docs := make([]any, 0, len(plan.Add))
		for i, text := range plan.Add {
			docs = append(docs, store.MemoryItem{
				ID: store.NewID(), UserID: userID, Text: text, Hash: store.FactHash(text),
				ConversationID: convID, CreatedAt: now.Add(time.Duration(i) * time.Millisecond), UpdatedAt: now,
			})
		}
		if _, err := s.memory.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false)); err != nil && !mongo.IsDuplicateKeyError(err) {
			return false, err
		}
	}
	return len(plan.Remove) > 0 || len(plan.Add) > 0, nil
}

func (s *Store) DeleteMemoryItem(ctx context.Context, userID, itemID store.ID, now time.Time) (bool, error) {
	var it store.MemoryItem
	err := s.memory.FindOneAndDelete(ctx, bson.D{{Key: "_id", Value: itemID}, {Key: "userId", Value: userID}}).Decode(&it)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, s.tombstone(ctx, userID, []string{it.Hash}, now)
}

func (s *Store) DeleteAllMemory(ctx context.Context, userID store.ID, now time.Time) (int64, error) {
	items, err := s.ListMemory(ctx, userID)
	if err != nil {
		return 0, err
	}
	res, err := s.memory.DeleteMany(ctx, bson.D{{Key: "userId", Value: userID}})
	if err != nil {
		return 0, err
	}
	hashes := make([]string, 0, len(items))
	for _, it := range items {
		hashes = append(hashes, it.Hash)
	}
	return res.DeletedCount, s.tombstone(ctx, userID, hashes, now)
}

func (s *Store) tombstone(ctx context.Context, userID store.ID, hashes []string, now time.Time) error {
	for _, h := range hashes {
		_, err := s.tombstones.UpdateOne(ctx,
			bson.D{{Key: "userId", Value: userID}, {Key: "hash", Value: h}},
			bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: store.NewID()}, {Key: "createdAt", Value: now.UTC()}}}},
			options.UpdateOne().SetUpsert(true))
		if err != nil && !mongo.IsDuplicateKeyError(err) {
			return err
		}
	}
	return nil
}

func (s *Store) MemoryTombstones(ctx context.Context, userID store.ID) (map[string]bool, error) {
	cur, err := s.tombstones.Find(ctx, bson.D{{Key: "userId", Value: userID}})
	if err != nil {
		return nil, err
	}
	var list []struct {
		Hash string `bson:"hash"`
	}
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(list))
	for _, t := range list {
		out[t.Hash] = true
	}
	return out, nil
}

func notFound(err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return store.ErrNotFound
	}
	return err
}
