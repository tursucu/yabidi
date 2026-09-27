package main

import (
	"context"
	"log/slog"

	"github.com/tursucu/yabidi/api/internal/config"
	"github.com/tursucu/yabidi/api/internal/siwa"
	"github.com/tursucu/yabidi/api/internal/store"
)

// startAppleTokens Sign in with Apple token değişimini ve hesap silmede iptali
// kurar (APPLE_SIWA_KEY_ID ve APPLE_SIWA_KEY_FILE verilmişse) ve iptal
// kuyruğunu arka planda işletir. Ayar yoksa nil döner.
func startAppleTokens(ctx context.Context, cfg config.Config, st store.AppleTokens, logger *slog.Logger) (*siwa.Service, error) {
	if !cfg.SIWAEnabled() {
		return nil, nil
	}
	key, err := siwa.LoadKey(cfg.AppleSIWAKeyFile)
	if err != nil {
		return nil, err
	}
	client, err := siwa.NewClient(siwa.Config{ClientID: cfg.AppleBundleID, TeamID: cfg.AppleSIWATeamID,
		KeyID: cfg.AppleSIWAKeyID, Key: key, BaseURL: cfg.AppleAuthURL})
	if err != nil {
		return nil, err
	}
	sealer, err := siwa.NewSealer(cfg.TokenEncryptionKey)
	if err != nil {
		return nil, err
	}
	svc := &siwa.Service{Client: client, Sealer: sealer, Store: st, Logger: logger}
	svc.Start(ctx)
	return svc, nil
}

// accountDeletedHook hesap silindikten sonra iptal kuyruğunu hemen işletir.
func accountDeletedHook(apple *siwa.Service) func(store.ID) {
	if apple == nil {
		return nil
	}
	return func(store.ID) { apple.Kick() }
}
