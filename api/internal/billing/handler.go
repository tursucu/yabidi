package billing

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/tursucu/yabidi/api/internal/httpx"
)

// Gövde sınırları: uygulamanın işlemi (iki JWS) ve Apple'ın bildirimi (iç içe üç JWS).
const (
	maxTransactionBody  = 64 << 10
	maxNotificationBody = 256 << 10
)

// Handler abonelik uçlarıdır.
type Handler struct {
	Service *Service
	Logger  *slog.Logger
}

func (h *Handler) log() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

// transactionRequest POST /v1/billing/transactions gövdesi: Transaction.jwsRepresentation ve
// (varsa) Product.SubscriptionInfo.RenewalInfo'nun jwsRepresentation'ı.
type transactionRequest struct {
	SignedTransaction string `json:"signedTransaction"`
	SignedRenewalInfo string `json:"signedRenewalInfo"`
}

// Transactions POST /v1/billing/transactions (Bearer): imzalı işlemi doğrular,
// kullanıcıya yazar ve hakkı döndürür: {"plan":"PREMIUM","subscription":{…}}.
// Hatalar: 400 invalid_transaction | environment_not_allowed, 403 account_mismatch,
// 401 unauthorized (hesap silinmiş).
func (h *Handler) Transactions(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req transactionRequest
	if err := httpx.DecodeJSON(w, r, &req, maxTransactionBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	req.SignedTransaction = strings.TrimSpace(req.SignedTransaction)
	if req.SignedTransaction == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "signedTransaction gerekli.")
		return
	}
	ent, err := h.Service.SubmitTransaction(r.Context(), p.UserID, req.SignedTransaction, strings.TrimSpace(req.SignedRenewalInfo))
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusOK, ent)
	case errors.Is(err, ErrAccountMismatch):
		h.log().Warn("abonelik başka hesaba ait", "userId", p.UserID.Hex())
		httpx.WriteError(w, http.StatusForbidden, "account_mismatch", "Bu abonelik başka bir yabidi hesabına bağlı.")
	case errors.Is(err, ErrEnvironment):
		h.log().Warn("abonelik ortamı kabul edilmiyor", "err", err)
		httpx.WriteError(w, http.StatusBadRequest, "environment_not_allowed", "Bu satın alım bu sunucuda kullanılamaz.")
	case errors.Is(err, ErrInvalid), errors.Is(err, ErrUnknownProduct):
		h.log().Warn("abonelik işlemi reddedildi", "err", err)
		httpx.WriteError(w, http.StatusBadRequest, "invalid_transaction", "Satın alım doğrulanamadı.")
	case errors.Is(err, ErrNoUser):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
	default:
		h.log().Error("abonelik işlemi yazılamadı", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
	}
}

// notificationRequest Apple'ın gövdesi: {"signedPayload": "<JWS>"}.
type notificationRequest struct {
	SignedPayload string `json:"signedPayload"`
}

// Webhook POST /v1/webhooks/appstore (kimliksiz; Caddy'de anahtar kapısının tek
// istisnası): App Store Server Notifications V2. Yalnızca Apple'ın imzasını
// taşıyan bildirim uygulanır. 200: işlendi, daha önce işlenmişti, TEST ya da
// yok sayıldı. 400: imza ya da yük geçersiz. 500: yazılamadı (Apple yeniden dener).
func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	var req notificationRequest
	if err := httpx.DecodeJSON(w, r, &req, maxNotificationBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	result, n, err := h.Service.HandleNotification(r.Context(), strings.TrimSpace(req.SignedPayload))
	if err != nil {
		if errors.Is(err, ErrInvalid) {
			h.log().Warn("app store bildirimi reddedildi", "err", err)
			httpx.WriteError(w, http.StatusBadRequest, "invalid_notification", "Bildirim doğrulanamadı.")
			return
		}
		h.log().Error("app store bildirimi işlenemedi", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
		return
	}
	attrs := []any{"result", result, "type", n.NotificationType, "subtype", n.Subtype, "uuid", n.NotificationUUID}
	if n.Data != nil {
		attrs = append(attrs, "environment", n.Data.Environment)
	}
	h.log().Info("app store bildirimi", attrs...)
	w.WriteHeader(http.StatusOK)
}
