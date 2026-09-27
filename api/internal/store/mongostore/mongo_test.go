package mongostore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/storetest"
)

// Bu testler gerçek MongoDB ister: MONGO_TEST_URI (varsayılan
// mongodb://127.0.0.1:27017). Ulaşılamazsa atlanır.
func TestMongoStore(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	probe, err := Connect(ctx, uri, "yabidi_probe")
	if err != nil {
		t.Skipf("MongoDB'ye ulaşılamadı (%s), atlanıyor: %v", uri, err)
	}
	_ = probe.Close(context.Background())

	storetest.Run(t, func(t *testing.T) store.Store {
		buf := make([]byte, 6)
		_, _ = rand.Read(buf)
		name := "yabidi_test_" + hex.EncodeToString(buf)
		s, err := Connect(context.Background(), uri, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.EnsureSchema(context.Background()); err != nil {
			t.Fatal(err)
		}
		// İkinci çağrı da hatasız olmalı (collMod yolu).
		if err := s.EnsureSchema(context.Background()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = s.DropDatabase(context.Background())
			_ = s.Close(context.Background())
		})
		return s
	})
}

// IsReviewAccount kullanıcı kaydındaki reviewAccount alanını okur (inceleme girişi yazar); yoksa false.
func TestIsReviewAccount(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	ctx := context.Background()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	s, err := Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Skipf("MongoDB'ye ulaşılamadı (%s), atlanıyor: %v", uri, err)
	}
	t.Cleanup(func() {
		_ = s.DropDatabase(context.Background())
		_ = s.Close(context.Background())
	})
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	reviewer, _ := s.UpsertUser(ctx, store.ProviderEmail, "review-us@yabidi.com", store.Profile{Email: "review-us@yabidi.com"}, time.Now())
	normal, _ := s.UpsertUser(ctx, store.ProviderEmail, "kisi@ornek.com", store.Profile{Email: "kisi@ornek.com"}, time.Now())
	if _, err := s.users.UpdateOne(ctx, bson.D{{Key: "_id", Value: reviewer.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "reviewAccount", Value: true}}}}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[store.ID]bool{reviewer.ID: true, normal.ID: false, store.NewID(): false} {
		if got, err := s.IsReviewAccount(ctx, id); err != nil || got != want {
			t.Fatalf("%s: %v %v (beklenen %v)", id.Hex(), got, err, want)
		}
	}
}

func TestValidatorRejectsBadMessage(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	s, err := Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Skipf("MongoDB'ye ulaşılamadı: %v", err)
	}
	defer func() {
		_ = s.DropDatabase(context.Background())
		_ = s.Close(context.Background())
	}()
	if err := s.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	// userId'siz mesaj doğrulayıcıya takılmalı.
	_, err = s.messages.InsertOne(context.Background(), map[string]any{"role": "user", "seq": 1, "blocks": []any{}})
	if err == nil {
		t.Fatal("şema doğrulayıcı userId'siz mesajı reddetmeli")
	}
}

// Finans belgesi: tutar Decimal128, zaman date, boş alan yok, (userId, id) tekil.
func TestFinanceDocumentShape(t *testing.T) {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	s, err := Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Skipf("MongoDB'ye ulaşılamadı: %v", err)
	}
	defer func() {
		_ = s.DropDatabase(context.Background())
		_ = s.Close(context.Background())
	}()
	bg := context.Background()
	if err := s.EnsureSchema(bg); err != nil {
		t.Fatal(err)
	}
	userID := store.NewID()
	day := time.Date(2026, 9, 26, 14, 32, 0, 0, time.FixedZone("", 3*3600))
	acc := store.Account{ID: "0a000000-0000-0000-0000-000000000001", Name: "Maaş hesabı", Institution: "Ziraat",
		Kind: "bank", Balance: decimal.MustParse("17080.00"), Currency: "TRY", NextPaymentDate: &day}
	if _, _, err := s.ApplyFinanceChanges(bg, userID, store.FinanceChanges{UpsertAccounts: []store.Account{acc}}, day); err != nil {
		t.Fatal(err)
	}
	raw, err := s.accounts.FindOne(bg, bson.D{{Key: "userId", Value: userID}}).Raw()
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]bson.Type{
		"_id": bson.TypeObjectID, "userId": bson.TypeObjectID, "id": bson.TypeString,
		"balance": bson.TypeDecimal128, "nextPaymentDate": bson.TypeDateTime, "updatedAt": bson.TypeDateTime,
	}
	for key, want := range types {
		if got := raw.Lookup(key).Type; got != want {
			t.Fatalf("%s: %v, beklenen %v", key, got, want)
		}
	}
	if raw.Lookup("id").StringValue() != "0A000000-0000-0000-0000-000000000001" {
		t.Fatalf("kimlik büyük harf olmalı: %v", raw.Lookup("id"))
	}
	for _, key := range []string{"lastFour", "note", "cardLimit", "monthChangePercent", "installmentsPaid"} {
		if _, err := raw.LookupErr(key); err == nil {
			t.Fatalf("boş alan yazılmamalı: %s", key)
		}
	}
	// Aynı (userId, id) ikinci kez eklenemez.
	d128, _ := raw.Lookup("balance").Decimal128OK()
	dup := bson.D{{Key: "userId", Value: userID}, {Key: "id", Value: "0A000000-0000-0000-0000-000000000001"}, {Key: "name", Value: "x"},
		{Key: "institution", Value: "x"}, {Key: "kind", Value: "bank"}, {Key: "balance", Value: d128},
		{Key: "currency", Value: "TRY"}, {Key: "connectionBroken", Value: false}, {Key: "isManual", Value: false},
		{Key: "isArchived", Value: false}, {Key: "updatedAt", Value: day}}
	if _, err := s.accounts.InsertOne(bg, dup); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("(userId, id) tekil olmalı: %v", err)
	}
	// Tutar double olarak yazılamaz; aynı belge Decimal128 ile yazılır.
	dup[1].Value = "0A000000-0000-0000-0000-000000000002"
	dup[5].Value = 12.5
	if _, err := s.accounts.InsertOne(bg, dup); err == nil || mongo.IsDuplicateKeyError(err) {
		t.Fatalf("doğrulayıcı double tutarı reddetmeli: %v", err)
	}
	dup[5].Value = d128
	if _, err := s.accounts.InsertOne(bg, dup); err != nil {
		t.Fatalf("Decimal128 tutar kabul edilmeli: %v", err)
	}
}
