package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Sign in with Apple ayarı varsa anahtar açılışta okunur (yoksa sunucu açılmaz); ayar yoksa kapalıdır.
func TestStartAppleTokens(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st := memstore.New()
	if svc, err := startAppleTokens(ctx, loadConfig(t, map[string]string{"APP_ENV": "staging"}), st, nil); svc != nil || err != nil {
		t.Fatalf("ayar yokken kapalı olmalı: %v %v", svc, err)
	}
	if accountDeletedHook(nil) != nil {
		t.Fatal("servis yokken kanca olmamalı")
	}

	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	path := filepath.Join(t.TempDir(), "AuthKey_7GR42Z63K6.p8")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"APP_ENV": "staging", "APPLE_SIWA_KEY_ID": "7GR42Z63K6", "APPLE_SIWA_KEY_FILE": path,
		"APPLE_SIWA_TEAM_ID": "8FX2KQ33T6", "TOKEN_ENCRYPTION_KEY": "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="}
	svc, err := startAppleTokens(ctx, loadConfig(t, env), st, nil)
	if err != nil || svc == nil || accountDeletedHook(svc) == nil {
		t.Fatalf("kurulmalı: %v %v", svc, err)
	}
	accountDeletedHook(svc)(store.NewID()) // kuyruğu tetikler; boş kuyrukta sorun çıkmamalı

	env["APPLE_SIWA_KEY_FILE"] = filepath.Join(t.TempDir(), "yok.p8")
	if _, err := startAppleTokens(ctx, loadConfig(t, env), st, nil); err == nil {
		t.Fatal("anahtar dosyası yoksa sunucu açılmamalı")
	}
}
