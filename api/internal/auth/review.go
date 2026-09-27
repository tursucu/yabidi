package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// İnceleme hesabıyla giriş (App Review, docs/launch/app-review.md §4).
//
// İzin listesindeki (REVIEW_ACCOUNTS) adres için:
//   - email/start kod üretmez, e-posta göndermez, diğer adreslerdeki gibi 204
//     döner. Resend kurulmamış olsa da çalışır.
//   - email/verify kodu listedeki özetle sabit sürede karşılaştırır. Doğruysa
//     e-posta kullanıcısı açılır ya da bulunur, reviewAccount işaretlenir,
//     örnek veri gerekiyorsa yüklenir (ReviewSeeder) ve token verilir.
//   - Sınırlar denetim kaydından sayılır (sunucu yeniden başlasa da sürer):
//     15 dakikada 5 yanlış koddan sonra 429; bir günde 20 yanlış kodda adres
//     kilitlenir (cmd/review unlock açana kadar 429, ERROR "alert"); günde en
//     çok 50 başarılı giriş. IP sınırları (routes.go) ayrıca geçerlidir.
//   - Her deneme denetim kaydına (reviewLogins) ve "review login" günlük
//     satırına yazılır; kod ve tam adres hiçbir zaman yazılmaz.
//
// Listede olmayan her adres normal kodlu girişi izler.

// ErrReviewAccount işlem inceleme hesabında yapılamaz (403 forbidden_for_review_account):
// inceleme hesabının adresi değiştirilemez, başka hesap da bir inceleme adresini alamaz.
var ErrReviewAccount = errors.New("auth: inceleme hesabında izin yok")

// İnceleme girişinin sınırları.
const (
	reviewFailWindow   = 15 * time.Minute
	reviewFailMax      = 5
	reviewDay          = 24 * time.Hour
	reviewDayFailLock  = 20
	reviewDayLoginsMax = 50
	// reviewLockedRetry kilitli adreste Retry-After (kilit elle açılır; istemci yeniden denemesin).
	reviewLockedRetry = time.Hour
)

// ReviewSeeder inceleme hesabına örnek veriyi yükler (internal/seed). Hesapta
// finans verisi yoksa yükler; eski ve bir süredir kullanılmayan hesabı silip
// yeniden kurabilir. Dönen kayıt (sıfır değilse) hata olsa da geçerli
// kullanıcıdır. Hata girişi bozmaz.
type ReviewSeeder interface {
	EnsureSeeded(ctx context.Context, user store.User, entry review.Entry) (store.User, error)
}

// reviewRow denetim satırının ortak alanları.
func (s *Service) reviewRow(ctx context.Context, e review.Entry, meta Meta, result string) store.ReviewLogin {
	return store.ReviewLogin{At: s.now(), Account: review.AccountKey(e.Email), Email: sender.Mask(e.Email), Result: result,
		IP: clip(meta.IP, 64), UserAgent: clip(meta.UserAgent, 512), AppVersion: clip(meta.AppVersion, 64),
		RequestID: clip(httpx.GetRequestID(ctx), 128)}
}

// reviewLog "review login" satırını yazar; kod ve tam adres yazılmaz.
func (s *Service) reviewLog(ctx context.Context, level slog.Level, event string, e review.Entry, meta Meta, attrs ...any) {
	args := append([]any{"event", event, "email", sender.Mask(e.Email), "account", review.AccountKey(e.Email),
		"ip", meta.IP, "requestId", httpx.GetRequestID(ctx)}, attrs...)
	s.log().Log(ctx, level, "review login", args...)
}

// startReview inceleme adresinin kod isteğidir: hiçbir şey üretilmez ve gönderilmez.
func (s *Service) startReview(ctx context.Context, e review.Entry, meta Meta) {
	s.reviewLog(ctx, slog.LevelInfo, "review_login_start", e, meta)
}

// verifyReview inceleme adresinin kodunu denetler ve token verir.
func (s *Service) verifyReview(ctx context.Context, e review.Entry, code string, meta Meta) (TokenResponse, error) {
	now := s.now()
	account := review.AccountKey(e.Email)
	if err := s.reviewLimits(ctx, e, meta, account, now); err != nil {
		return TokenResponse{}, err
	}
	if !s.Review.Match(e, code) {
		row := s.reviewRow(ctx, e, meta, store.ReviewLoginWrongCode)
		if err := s.Store.AddReviewLogin(ctx, row); err != nil {
			return TokenResponse{}, err
		}
		s.reviewLog(ctx, slog.LevelWarn, "wrong_code", e, meta)
		// Günlük sınır dolduysa adres kilitlenir.
		if fails, _, _, err := s.reviewCounts(ctx, account, now); err == nil && fails.day >= reviewDayFailLock {
			locked := s.reviewRow(ctx, e, meta, store.ReviewLoginLocked)
			if err := s.Store.AddReviewLogin(ctx, locked); err != nil {
				return TokenResponse{}, err
			}
			s.reviewLog(ctx, slog.LevelError, "locked", e, meta, "alert", true,
				"reason", "bir günde 20 yanlış kod; açmak için: /review unlock -email <adres>")
		}
		return TokenResponse{}, otp.ErrCodeInvalid
	}

	yes := true
	user, err := s.Store.UpsertUser(ctx, store.ProviderEmail, e.Email,
		store.Profile{Email: e.Email, EmailVerified: true, ReviewAccount: &yes}, now)
	if err != nil {
		return TokenResponse{}, err
	}
	if s.ReviewSeeder != nil {
		// Hesap yeniden kurulduysa (eski ve boşta) yeni kayıt döner; hata olsa da geçerli kayıttır.
		seeded, err := s.ReviewSeeder.EnsureSeeded(ctx, user, e)
		if !seeded.ID.IsZero() {
			user = seeded
		}
		if err != nil {
			// Giriş bozulmaz; hesap boş kalabilir, cmd/review seed ile yüklenir.
			s.reviewLog(ctx, slog.LevelError, "seed_failed", e, meta, "alert", true, "userId", user.ID.Hex(), "err", err)
		}
	}
	row := s.reviewRow(ctx, e, meta, store.ReviewLoginOK)
	row.UserID = &user.ID
	if err := s.Store.AddReviewLogin(ctx, row); err != nil {
		return TokenResponse{}, err
	}
	s.reviewLog(ctx, slog.LevelInfo, "ok", e, meta, "userId", user.ID.Hex())
	return s.issue(ctx, user, store.NewID(), meta)
}

// reviewCount pencere içindeki satır sayısı ve en eskisinin zamanı.
type reviewCount struct {
	window, day  int
	oldestWindow time.Time
	oldestDay    time.Time
}

// reviewCounts son kilit açmadan sonraki yanlış kodları (15 dakika ve 24
// saat) ve 24 saatteki başarılı girişleri sayar.
func (s *Service) reviewCounts(ctx context.Context, account string, now time.Time) (fails, oks reviewCount, unlockedAt time.Time, err error) {
	since := now.Add(-reviewDay)
	if u, err := s.Store.LatestReviewLogin(ctx, account, store.ReviewLoginUnlocked); err == nil {
		unlockedAt = u.At
	} else if !errors.Is(err, store.ErrNotFound) {
		return fails, oks, unlockedAt, err
	}
	rows, err := s.Store.ReviewLoginsSince(ctx, account, since)
	if err != nil {
		return fails, oks, unlockedAt, err
	}
	for _, r := range rows {
		switch r.Result {
		case store.ReviewLoginWrongCode:
			if !r.At.After(unlockedAt) {
				continue
			}
			if fails.day == 0 {
				fails.oldestDay = r.At
			}
			fails.day++
			if !r.At.Before(now.Add(-reviewFailWindow)) {
				if fails.window == 0 {
					fails.oldestWindow = r.At
				}
				fails.window++
			}
		case store.ReviewLoginOK:
			if oks.day == 0 {
				oks.oldestDay = r.At
			}
			oks.day++
		}
	}
	return fails, oks, unlockedAt, nil
}

// reviewLimits kilidi ve sınırları denetler; aşımda *otp.LimitError (429, Retry-After).
func (s *Service) reviewLimits(ctx context.Context, e review.Entry, meta Meta, account string, now time.Time) error {
	fails, oks, unlockedAt, err := s.reviewCounts(ctx, account, now)
	if err != nil {
		return err
	}
	lock, err := s.Store.LatestReviewLogin(ctx, account, store.ReviewLoginLocked)
	switch {
	case err == nil && lock.At.After(unlockedAt):
		s.reviewLog(ctx, slog.LevelError, "locked", e, meta, "alert", true, "lockedAt", lock.At)
		return &otp.LimitError{RetryAfter: reviewLockedRetry}
	case err != nil && !errors.Is(err, store.ErrNotFound):
		return err
	}
	if fails.window >= reviewFailMax {
		s.reviewLog(ctx, slog.LevelWarn, "limited", e, meta, "reason", "15 dakikada 5 yanlış kod")
		return &otp.LimitError{RetryAfter: fails.oldestWindow.Add(reviewFailWindow).Sub(now)}
	}
	if oks.day >= reviewDayLoginsMax {
		s.reviewLog(ctx, slog.LevelError, "limited", e, meta, "alert", true, "reason", "günde 50 başarılı giriş")
		return &otp.LimitError{RetryAfter: oks.oldestDay.Add(reviewDay).Sub(now)}
	}
	return nil
}

// UnlockReview kilitli inceleme adresini açar (cmd/review unlock): sonraki
// yanlış kodlar sıfırdan sayılır.
func UnlockReview(ctx context.Context, st store.ReviewLogins, email string, now time.Time) error {
	return st.AddReviewLogin(ctx, store.ReviewLogin{At: now, Account: review.AccountKey(email), Email: sender.Mask(email),
		Result: store.ReviewLoginUnlocked})
}
