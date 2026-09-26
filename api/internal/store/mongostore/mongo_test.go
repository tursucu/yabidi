package mongostore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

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
