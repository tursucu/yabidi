package chat

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Ek belgelerin saklanması (attachments.go): belgenin maskelenmiş metni
// mesajdan store.DocumentTextTTL (24 saat) sonra sunucudan silinir; blok sabit
// notla kalır (store.PurgedDocumentText). Silme turu API sürecinde açılışta
// bir kez, sonra DocumentPurgeInterval'de bir çalışır (sunucu kapalı kaldıysa
// açılıştaki tur gecikeni siler). Hatırlatma döngüsünden bağımsızdır:
// REMINDER_INTERVAL=0 iken de çalışır. Tur tek sorgudur ve tekrar çağrılabilir;
// günlüğe yalnızca sayı yazılır, içerik yazılmaz.

// DocumentPurgeInterval silme turlarının aralığı. Tur, DocumentTextTTL'den bir
// aralık önceki mesajları siler: tur saatte bir çalıştığı için metin en geç
// DocumentTextTTL (24 saat) sonra silinmiş olur (gizlilik politikası "24 saat
// içinde" der).
const DocumentPurgeInterval = time.Hour

// purgeTimeout bir turun en uzun süresi.
const purgeTimeout = time.Minute

// PurgeStore silme turunun depo yöntemi.
type PurgeStore interface {
	PurgeDocumentBlocks(ctx context.Context, before time.Time) (int, error)
}

// DocumentPurger saklama süresi dolan belge metinlerini siler.
type DocumentPurger struct {
	Store PurgeStore
	// Interval turların aralığı; 0 ise DocumentPurgeInterval.
	Interval time.Duration
	Logger   *slog.Logger
	Now      func() time.Time
}

func (p *DocumentPurger) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *DocumentPurger) log() *slog.Logger {
	if p.Logger != nil {
		return p.Logger
	}
	return slog.Default()
}

// Start döngüyü arka planda başlatır: hemen bir tur, sonra her Interval'de
// bir. ctx bitince durur.
func (p *DocumentPurger) Start(ctx context.Context) {
	interval := p.Interval
	if interval <= 0 {
		interval = DocumentPurgeInterval
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			// Hata RunOnce'ta günlüğe yazılır; sonraki tur yeniden dener.
			_, _ = p.RunOnce(ctx)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

// RunOnce bir tur: DocumentTextTTL − DocumentPurgeInterval'den (23 saat) eski
// mesajların belge metnini siler ve değişen mesaj sayısını döndürür.
func (p *DocumentPurger) RunOnce(ctx context.Context) (int, error) {
	start := time.Now()
	before := p.now().Add(-(store.DocumentTextTTL - DocumentPurgeInterval))
	rctx, cancel := context.WithTimeout(ctx, purgeTimeout)
	defer cancel()
	n, err := p.Store.PurgeDocumentBlocks(rctx, before)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			p.log().Error("belge metinleri silinemedi", "err", err)
		}
		return 0, err
	}
	p.log().Info("belge metni silme turu", "messages", n, "before", before, "durationMs", time.Since(start).Milliseconds())
	return n, nil
}
