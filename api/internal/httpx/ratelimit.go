package httpx

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// RateLimiter anahtar başına basit jeton kovasıdır (bellek içi, tek süreç).
// Birden çok örnekte paylaşılmaz; v0 için yeterli.
type RateLimiter struct {
	mu      sync.Mutex
	rate    float64 // saniyede jeton
	burst   float64
	buckets map[string]*bucket
	now     func() time.Time
	ops     int
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter dakikada perMinute istek, en çok burst patlama.
func NewRateLimiter(perMinute, burst int) *RateLimiter {
	return &RateLimiter{
		rate:    float64(perMinute) / 60,
		burst:   float64(burst),
		buckets: map[string]*bucket{},
		now:     time.Now,
	}
}

// Allow jeton varsa harcar ve true döner; yoksa kaç saniye sonra dolacağını verir.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.ops++
	if l.ops%1024 == 0 {
		l.sweep(now)
	}
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	return false, wait
}

// sweep dolu ve uzun süre boşta kalan kovaları siler.
func (l *RateLimiter) sweep(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.last) > 10*time.Minute {
			delete(l.buckets, k)
		}
	}
}

// RateLimit anahtarı kullanıcıya (varsa) ya da IP'ye göre seçer.
func RateLimit(l *RateLimiter, scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := scope + ":ip:" + ClientIP(r)
			if p, ok := PrincipalFrom(r.Context()); ok {
				key = scope + ":user:" + p.UserID.Hex()
			}
			if ok, wait := l.Allow(key); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
				WriteError(w, http.StatusTooManyRequests, "rate_limited", "Çok fazla istek. Biraz sonra tekrar dene.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
