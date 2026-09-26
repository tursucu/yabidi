package auth

import (
	"errors"
	"net/http"

	"github.com/tursucu/yabidi/api/internal/httpx"
)

// Gövde sınırı: kimlik token'ları birkaç KB'dir.
const maxAuthBody = 16 << 10

// Handler /v1/auth/* uçlarını sunar.
type Handler struct {
	Service *Service
}

// Apple POST /v1/auth/apple.
func (h *Handler) Apple(w http.ResponseWriter, r *http.Request) {
	var req AppleRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	resp, err := h.Service.SignInApple(r.Context(), req, meta(r))
	h.respond(w, r, resp, err)
}

// Google POST /v1/auth/google.
func (h *Handler) Google(w http.ResponseWriter, r *http.Request) {
	var req GoogleRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	resp, err := h.Service.SignInGoogle(r.Context(), req, meta(r))
	h.respond(w, r, resp, err)
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Refresh POST /v1/auth/refresh.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	resp, err := h.Service.Refresh(r.Context(), req.RefreshToken, meta(r))
	h.respond(w, r, resp, err)
}

// Logout POST /v1/auth/logout: yenileme token'ının ailesini iptal eder, 204.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if err := h.Service.Logout(r.Context(), req.RefreshToken); err != nil {
		h.Service.log().Error("çıkış", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Çıkış yapılamadı.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, resp TokenResponse, err error) {
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusOK, resp)
	case errors.Is(err, ErrInvalidToken):
		h.Service.log().Info("kimlik token'ı reddedildi", "reason", err.Error(), "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "Kimlik doğrulanamadı.")
	case errors.Is(err, ErrRefreshReused):
		httpx.WriteError(w, http.StatusUnauthorized, "refresh_token_reused", "Oturum güvenlik nedeniyle kapatıldı. Tekrar giriş yap.")
	case errors.Is(err, ErrInvalidRefresh):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_refresh_token", "Oturum süresi dolmuş. Tekrar giriş yap.")
	default:
		h.Service.log().Error("auth", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Giriş şu an yapılamıyor.")
	}
}

func meta(r *http.Request) Meta {
	return Meta{UserAgent: r.UserAgent()}
}
