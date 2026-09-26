package phone

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
)

const maxBody = 4 << 10

// Handler /v1/phone/* uçlarını sunar (oturum gerekir).
type Handler struct {
	Service *Service
}

// StartRequest POST /v1/phone/start gövdesi.
type StartRequest struct {
	Phone string `json:"phone"`
}

// VerifyRequest POST /v1/phone/verify gövdesi.
type VerifyRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

// VerifyResponse doğrulanan numara.
type VerifyResponse struct {
	Phone           string    `json:"phone"`
	PhoneVerifiedAt time.Time `json:"phoneVerifiedAt"`
}

// Start POST /v1/phone/start: numaraya SMS kodu gönderir, 204.
func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req StartRequest
	if err := httpx.DecodeJSON(w, r, &req, maxBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if err := h.Service.Start(r.Context(), p.UserID, req.Phone); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Verify POST /v1/phone/verify: kodu doğrular, numarayı yazar; 200 {phone, phoneVerifiedAt}.
func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req VerifyRequest
	if err := httpx.DecodeJSON(w, r, &req, maxBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	u, err := h.Service.Verify(r.Context(), p.UserID, req.Phone, req.Code)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	resp := VerifyResponse{Phone: u.Phone}
	if u.PhoneVerifiedAt != nil {
		resp.PhoneVerifiedAt = u.PhoneVerifiedAt.UTC()
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidPhone):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_phone", "Numarayı ülke koduyla yaz (ör. +905321234567).")
	case errors.Is(err, ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "unavailable", "SMS şu an gönderilemiyor. Biraz sonra tekrar dene.")
	case errors.Is(err, store.ErrPhoneInUse):
		httpx.WriteError(w, http.StatusConflict, "phone_in_use", "Bu numara başka bir hesapta doğrulanmış.")
	case errors.Is(err, store.ErrNotFound):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum geçersiz ya da süresi dolmuş.")
	case otp.WriteError(w, err):
	default:
		h.Service.log().Error("telefon doğrulaması", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
	}
}

// UserGetter kullanıcıyı okur.
type UserGetter interface {
	GetUser(ctx context.Context, userID store.ID) (store.User, error)
}

// Require telefon zorunluluğunu uygular (RequireAuth'tan sonra): numarası
// doğrulanmamış kullanıcıya 403 phone_verification_required döner. Dev token
// kullanıcısı doğrulanmış sayılır.
func Require(users UserGetter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := httpx.PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
				return
			}
			u, err := users.GetUser(r.Context(), p.UserID)
			switch {
			case errors.Is(err, store.ErrNotFound):
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum geçersiz ya da süresi dolmuş.")
			case err != nil:
				slog.Error("telefon zorunluluğu", "err", err, "requestId", httpx.GetRequestID(r.Context()))
				httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
			case !u.PhoneOK():
				httpx.WriteError(w, http.StatusForbidden, "phone_verification_required", "Devam etmek için telefon numaranı doğrula.")
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}
