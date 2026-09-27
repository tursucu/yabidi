package siwa

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Service girişte token'ı alır ve saklar; hesap silinince kuyruğa giren
// token'ları Apple'da iptal eder. Kuyruğa alma depodadır: DeleteUserData
// token'ı silmeden önce iptal kuyruğuna taşır (store/apple.go), böylece silme
// iptali beklemez ve iptal hiçbir silme yolunda kaybolmaz.
//
// İptal başarısızsa artan aralıklarla (1 dk, 5 dk, 15 dk, 1 sa, 3 sa, 6 sa,
// 12 sa, sonra günde bir) MaxAttempts kez denenir; her başarısız deneme
// günlüğe yazılır, vazgeçiş ERROR ve "alert" alanıyla. Token hiçbir zaman
// günlüğe yazılmaz.
type Service struct {
	Client *Client
	Sealer *Sealer
	Store  store.AppleTokens
	Logger *slog.Logger
	Now    func() time.Time
	// Interval kuyruğun tarama aralığı; boşsa 1 dakika.
	Interval time.Duration

	once sync.Once
	kick chan struct{}
}

// MaxAttempts bir token için en çok iptal denemesi (yaklaşık 6 gün).
const MaxAttempts = 12

// batch bir turda işlenen en çok iş.
const batch = 20

var backoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour,
	3 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour}

// RetryAfter n. başarısız denemeden sonraki bekleme.
func RetryAfter(attempts int) time.Duration {
	return backoff[min(max(attempts, 1), len(backoff))-1]
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// SaveFromCode Apple girişindeki authorizationCode'u yenileme token'ına çevirir
// ve şifreli saklar (öncekinin yerine). Hata girişi bozmamalı; çağıran günlüğe yazar.
func (s *Service) SaveFromCode(ctx context.Context, userID store.ID, code string) error {
	token, err := s.Client.ExchangeCode(ctx, code)
	if err != nil {
		return err
	}
	sealed, err := s.Sealer.Seal(userID, token)
	if err != nil {
		return err
	}
	return s.Store.PutAppleToken(ctx, store.AppleToken{UserID: userID, Sealed: sealed, UpdatedAt: s.now()})
}

// ProcessDue zamanı gelen iptalleri dener; iptal edilen sayısını döndürür.
func (s *Service) ProcessDue(ctx context.Context) (int, error) {
	now := s.now()
	jobs, err := s.Store.DueAppleRevocations(ctx, now, batch)
	if err != nil {
		return 0, err
	}
	revoked := 0
	for _, job := range jobs {
		if ctx.Err() != nil {
			return revoked, ctx.Err()
		}
		token, err := s.Sealer.Open(job.ID, job.Sealed)
		if err != nil {
			// Anahtar değişmiş ya da kayıt bozuk: yeniden denemek işe yaramaz.
			s.log().Error("apple token iptali: şifreli token açılamadı; vazgeçildi", "alert", true, "userId", job.ID.Hex())
			if err := s.Store.DeleteAppleRevocation(ctx, job.ID); err != nil {
				return revoked, err
			}
			continue
		}
		err = s.Client.Revoke(ctx, token)
		if err == nil {
			if err := s.Store.DeleteAppleRevocation(ctx, job.ID); err != nil {
				return revoked, err
			}
			revoked++
			s.log().Info("apple token iptal edildi", "userId", job.ID.Hex(), "attempts", job.Attempts+1)
			continue
		}
		job.Attempts++
		job.LastError = clip(err.Error(), 500)
		if job.Attempts >= MaxAttempts {
			s.log().Error("apple token iptali: deneme hakkı bitti; vazgeçildi", "alert", true, "userId", job.ID.Hex(),
				"attempts", job.Attempts, "err", err)
			if err := s.Store.DeleteAppleRevocation(ctx, job.ID); err != nil {
				return revoked, err
			}
			continue
		}
		job.NextAt = now.Add(RetryAfter(job.Attempts))
		s.log().Warn("apple token iptali başarısız; yeniden denenecek", "userId", job.ID.Hex(), "attempts", job.Attempts,
			"nextAt", job.NextAt, "err", err)
		if err := s.Store.UpdateAppleRevocation(ctx, job); err != nil {
			return revoked, err
		}
	}
	return revoked, nil
}

// Start kuyruğu arka planda işler: hemen, her Interval'de ve Kick'te. ctx
// bitince durur.
func (s *Service) Start(ctx context.Context) {
	s.once.Do(func() { s.kick = make(chan struct{}, 1) })
	interval := s.Interval
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			if _, err := s.ProcessDue(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.log().Error("apple token iptal kuyruğu", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			case <-s.kick:
			}
		}
	}()
}

// Kick kuyruğu hemen işletir (hesap silindikten sonra). Start'tan önce ya da
// bekleyen bir tetik varken yok sayılır.
func (s *Service) Kick() {
	s.once.Do(func() { s.kick = make(chan struct{}, 1) })
	select {
	case s.kick <- struct{}{}:
	default:
	}
}
