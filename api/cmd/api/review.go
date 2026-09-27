package main

import (
	"fmt"
	"log/slog"

	"github.com/tursucu/yabidi/api/internal/config"
	"github.com/tursucu/yabidi/api/internal/seed"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// newReviewSeeder inceleme hesaplarının örnek veri setlerini açılışta okur
// (biri yoksa ya da bozuksa sunucu açılmaz) ve girişte veriyi yükleyen
// Seeder'ı kurar (docs/launch/app-review.md §4). İnceleme kapalıysa nil.
func newReviewSeeder(cfg config.Config, st store.Store, logger *slog.Logger) (*seed.Seeder, error) {
	if !cfg.ReviewLogin() {
		return nil, nil
	}
	dir, err := seed.FindDataDir(cfg.ReviewDataDir)
	if err != nil {
		return nil, fmt.Errorf("inceleme veri setleri (REVIEW_DATA_DIR): %w", err)
	}
	lib := &seed.Library{Dir: dir}
	for _, e := range cfg.ReviewAccounts {
		if _, err := lib.Load(e.Dataset); err != nil {
			return nil, fmt.Errorf("REVIEW_ACCOUNTS (%s): %w", sender.Mask(e.Email), err)
		}
	}
	return &seed.Seeder{Store: st, Library: lib, Logger: logger}, nil
}
