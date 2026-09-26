package otp

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/tursucu/yabidi/api/internal/httpx"
)

// WriteError kod hatalarını standart yanıta çevirir; tanınmayan hatada hiçbir
// şey yazmaz ve false döner. Kod hataları 400'dür (401 değil: istemci 401'de
// oturumunu yeniler), sınır 429 ve Retry-After başlığıyla gelir.
func WriteError(w http.ResponseWriter, err error) bool {
	var lim *LimitError
	switch {
	case errors.As(err, &lim):
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(lim.RetryAfter.Seconds())))))
		httpx.WriteError(w, http.StatusTooManyRequests, "too_many_requests", "Çok fazla kod istendi. Biraz sonra tekrar dene.")
	case errors.Is(err, ErrAttemptsExceeded):
		httpx.WriteError(w, http.StatusBadRequest, "code_attempts_exceeded", "Çok fazla yanlış deneme. Yeni kod iste.")
	case errors.Is(err, ErrCodeInvalid):
		httpx.WriteError(w, http.StatusBadRequest, "code_invalid", "Kod yanlış ya da süresi dolmuş.")
	default:
		return false
	}
	return true
}
