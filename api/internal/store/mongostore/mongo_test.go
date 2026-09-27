package mongostore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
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

// Belge metni silme turu indeksle çalışır: silinmiş belgeler ve belgesiz
// mesajlar okunmaz, tur geçmiş büyüdükçe pahalılaşmaz.
func TestPurgeDocumentBlocksUsesIndex(t *testing.T) {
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
	u, err := s.UpsertUser(bg, store.ProviderApple, "purge-index", store.Profile{}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	conv, err := s.CreateConversation(bg, u.ID, "t", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	old := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	doc := store.Message{Role: store.RoleUser, Visible: true,
		Blocks: []store.Block{{Type: store.BlockText, Text: "<document>MIGROS</document>", Origin: store.OriginDocument}}}
	plain := store.Message{Role: store.RoleAssistant, Visible: true, Blocks: []store.Block{{Type: store.BlockText, Text: "Tamam."}}}
	var batch []store.Message
	for range 5 {
		batch = append(batch, doc, plain)
	}
	if _, err := s.AppendMessages(bg, u.ID, conv.ID, batch, old); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PurgeDocumentBlocks(bg, old.Add(time.Hour)); err != nil || n != 5 {
		t.Fatalf("ilk tur: %d %v", n, err)
	}
	if _, err := s.AppendMessages(bg, u.ID, conv.ID, []store.Message{doc, plain}, old.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Sunucu güncellemeyi yapmadan planı ve okunan belge sayısını söyler.
	filter, update, arrayFilters := purgeDocumentsQuery(old.Add(3 * time.Hour))
	var out struct {
		QueryPlanner struct {
			WinningPlan bson.Raw `bson:"winningPlan"`
		} `bson:"queryPlanner"`
		ExecutionStats struct {
			TotalDocsExamined int64 `bson:"totalDocsExamined"`
		} `bson:"executionStats"`
	}
	err = s.db.RunCommand(bg, bson.D{
		{Key: "explain", Value: bson.D{
			{Key: "update", Value: colMessages},
			{Key: "updates", Value: bson.A{bson.D{{Key: "q", Value: filter}, {Key: "u", Value: update},
				{Key: "multi", Value: true}, {Key: "arrayFilters", Value: arrayFilters}}}},
		}},
		{Key: "verbosity", Value: "executionStats"},
	}).Decode(&out)
	if err != nil {
		t.Fatal(err)
	}
	const index = "blocks.origin_1_blocks.purged_1_createdAt_1"
	if plan := out.QueryPlanner.WinningPlan.String(); !strings.Contains(plan, index) {
		t.Fatalf("sorgu %s indeksini kullanmalı:\n%s", index, plan)
	}
	if n := out.ExecutionStats.TotalDocsExamined; n != 1 {
		t.Fatalf("yalnızca bekleyen belge okunmalı: totalDocsExamined=%d", n)
	}
}
