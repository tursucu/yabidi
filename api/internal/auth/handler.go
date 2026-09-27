package auth

import (
	"errors"
	"net/http"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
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

// EmailStart POST /v1/auth/email/start: adrese giriş kodu gönderir, 204.
// Adres kayıtlı olsun olmasın yanıt aynıdır. E-postanın dili isteğin
// Accept-Language başlığındaki ilk tr, fr ya da en dilidir (yoksa en).
func (h *Handler) EmailStart(w http.ResponseWriter, r *http.Request) {
	var req EmailStartRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if err := h.Service.StartEmailFrom(r.Context(), req.Email, requestLocale(r), meta(r)); err != nil {
		h.respond(w, r, TokenResponse{}, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// EmailVerify POST /v1/auth/email/verify: kodu doğrular, Apple/Google'daki gibi TokenResponse döner.
func (h *Handler) EmailVerify(w http.ResponseWriter, r *http.Request) {
	var req EmailVerifyRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	resp, err := h.Service.VerifyEmail(r.Context(), req.Email, req.Code, meta(r))
	h.respond(w, r, resp, err)
}

// EmailChangeStart POST /v1/me/email/start (Bearer): oturumdaki kullanıcının yeni
// adresine doğrulama kodu gönderir, 204. Gövde e-postayla girişteki gibidir.
// E-posta profildeki dilde (yoksa Accept-Language, o da yoksa en).
func (h *Handler) EmailChangeStart(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req EmailStartRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if err := h.Service.StartEmailChange(r.Context(), p.UserID, req.Email, requestLocale(r)); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// EmailChangeVerify POST /v1/me/email/verify (Bearer): kodu doğrular ve adresi
// yazar; 200 {"email","emailVerified"}. Adres başka bir e-posta hesabının
// girişiyse 409 email_taken.
func (h *Handler) EmailChangeVerify(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req EmailVerifyRequest
	if err := httpx.DecodeJSON(w, r, &req, maxAuthBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	u, err := h.Service.VerifyEmailChange(r.Context(), p.UserID, req.Email, req.Code)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, EmailChangeResponse{Email: u.Email, EmailVerified: u.EmailVerified})
}

// requestLocale isteğin Accept-Language başlığındaki ilk tr, fr ya da en dil etiketi (yoksa "en").
func requestLocale(r *http.Request) string {
	return i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"))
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
	if err == nil {
		httpx.WriteJSON(w, http.StatusOK, resp)
		return
	}
	h.writeError(w, r, err)
}

// writeError hatayı standart yanıta çevirir.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidToken):
		h.Service.log().Info("kimlik token'ı reddedildi", "reason", err.Error(), "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_token", "Kimlik doğrulanamadı.")
	case errors.Is(err, ErrRefreshReused):
		httpx.WriteError(w, http.StatusUnauthorized, "refresh_token_reused", "Oturum güvenlik nedeniyle kapatıldı. Tekrar giriş yap.")
	case errors.Is(err, ErrInvalidRefresh):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_refresh_token", "Oturum süresi dolmuş. Tekrar giriş yap.")
	case errors.Is(err, ErrInvalidEmail):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_email", "Geçerli bir e-posta adresi yaz.")
	case errors.Is(err, ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "unavailable", "E-posta şu an gönderilemiyor. Biraz sonra tekrar dene.")
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(w, http.StatusConflict, "email_taken", "Bu adresle açılmış başka bir yabidi hesabı var.")
	case errors.Is(err, ErrEmailUnchanged):
		httpx.WriteError(w, http.StatusBadRequest, "email_unchanged", "Bu adres zaten hesabında kayıtlı.")
	case errors.Is(err, ErrReviewAccount):
		httpx.WriteError(w, http.StatusForbidden, "forbidden_for_review_account", "İnceleme hesabında bu işlem yapılamaz.")
	case errors.Is(err, store.ErrNotFound):
		// Hesap silinmiş, erişim token'ının süresi dolmamış: istemci oturumu kapatır.
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
	case otp.WriteError(w, err):
	default:
		h.Service.log().Error("auth", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Giriş şu an yapılamıyor.")
	}
}

func meta(r *http.Request) Meta {
	return Meta{UserAgent: r.UserAgent(), IP: httpx.ClientIP(r), AppVersion: r.Header.Get("X-App-Version")}
}
