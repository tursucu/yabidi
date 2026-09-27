package chat

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Yapay zeka veri paylaşımı onayı (App Store 5.1.2(i); docs/decisions/launch-v1.md §9).
//
// Asistan kullanıcının mesajını, sohbet geçmişini, hafızasını ve finans özetini
// (hesap, bütçe, hedef, borç, kategori ve işlem adları) Anthropic'in Claude
// modeline gönderir. Uygulama bunu bir onay sayfasında anlatır; kullanıcı kabul
// edince onay sürümüyle sunucuya yazılır:
//
//	GET    /v1/me/ai-consent  → {"granted", "version", "grantedAt", "currentVersion"}
//	POST   /v1/me/ai-consent  {"version": "2026-09-27"} → aynı gövde
//	DELETE /v1/me/ai-consent  → aynı gövde (granted false); onay geri çekilir
//
// Onay yoksa ya da eski sürümdeyse POST /v1/chat ve POST /v1/chat/memory/extract
// 403 ai_consent_required döner; model çağrılmaz, hiçbir şey kaydedilmez.
// Hafızayı ve sohbet geçmişini görmek ve silmek (GraphQL) onaysız da çalışır.

// AIConsentVersion onay metninin bugünkü sürümüdür. Metin gönderilen veriyi
// değiştirecek biçimde güncellenirse sürüm artar ve kullanıcıdan yeniden onay
// istenir (AcceptedAIConsentVersions'tan eski sürüm çıkarılır).
const AIConsentVersion = "2026-09-27"

// AcceptedAIConsentVersions sohbetin kabul ettiği onay sürümleri.
var AcceptedAIConsentVersions = []string{AIConsentVersion}

// ConsentStore onayın depo yöntemleri (store.Assistant).
type ConsentStore interface {
	AssistantSettings(ctx context.Context, userID store.ID) (store.AssistantSettings, error)
	SetAIConsent(ctx context.Context, userID store.ID, version string, now time.Time) (store.AssistantSettings, error)
	WithdrawAIConsent(ctx context.Context, userID store.ID, now time.Time) (store.AssistantSettings, error)
}

// consentValid onay kayıtlı ve sürümü kabul ediliyorsa true.
func consentValid(a store.AssistantSettings) bool {
	return a.HasConsent() && slices.Contains(AcceptedAIConsentVersions, a.ConsentVersion)
}

// ConsentHandler /v1/me/ai-consent.
type ConsentHandler struct {
	Store  ConsentStore
	Logger *slog.Logger
	Now    func() time.Time
}

type consentBody struct {
	Granted        bool       `json:"granted"`
	Version        string     `json:"version,omitempty"`
	GrantedAt      *time.Time `json:"grantedAt,omitempty"`
	WithdrawnAt    *time.Time `json:"withdrawnAt,omitempty"`
	CurrentVersion string     `json:"currentVersion"`
}

func newConsentBody(a store.AssistantSettings) consentBody {
	b := consentBody{Granted: consentValid(a), CurrentVersion: AIConsentVersion, WithdrawnAt: a.ConsentWithdrawnAt}
	if a.HasConsent() {
		b.Version, b.GrantedAt = a.ConsentVersion, a.ConsentAt
	}
	return b
}

func (h *ConsentHandler) log() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

func (h *ConsentHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *ConsentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	ctx := r.Context()
	var (
		a   store.AssistantSettings
		err error
	)
	switch r.Method {
	case http.MethodGet:
		a, err = h.Store.AssistantSettings(ctx, p.UserID)
	case http.MethodPost:
		var req struct {
			Version string `json:"version"`
		}
		if err := httpx.DecodeJSON(w, r, &req, 1<<10); err != nil {
			httpx.WriteDecodeError(w, err)
			return
		}
		version := strings.TrimSpace(req.Version)
		if !slices.Contains(AcceptedAIConsentVersions, version) {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "version onay metninin güncel sürümü olmalı ("+AIConsentVersion+").")
			return
		}
		a, err = h.Store.SetAIConsent(ctx, p.UserID, version, h.now())
		if err == nil {
			h.log().Info("yapay zeka onayı verildi", "userId", p.UserID.Hex(), "version", version)
		}
	case http.MethodDelete:
		a, err = h.Store.WithdrawAIConsent(ctx, p.UserID, h.now())
		if err == nil {
			h.log().Info("yapay zeka onayı geri çekildi", "userId", p.UserID.Hex())
		}
	default:
		httpx.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "GET, POST ya da DELETE.")
		return
	}
	if err != nil {
		h.log().Error("yapay zeka onayı", "err", err, "requestId", httpx.GetRequestID(ctx))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newConsentBody(a))
}

// writeConsentRequired 403 ai_consent_required (metin istemcinin dilinde).
func writeConsentRequired(w http.ResponseWriter, locale string) {
	httpx.WriteError(w, http.StatusForbidden, "ai_consent_required", message(locale, "error.consentRequired"))
}

// RequireConsent onayı olmayan isteği 403 ai_consent_required ile geri çevirir
// (ör. hafıza çıkarımı). Dil Accept-Language'dan okunur.
func RequireConsent(st ConsentStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := httpx.PrincipalFrom(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
			return
		}
		a, err := st.AssistantSettings(r.Context(), p.UserID)
		if err != nil {
			slog.Default().Error("yapay zeka onayı okunamadı", "err", err, "requestId", httpx.GetRequestID(r.Context()))
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
			return
		}
		if !consentValid(a) {
			writeConsentRequired(w, normalizeLocale(acceptLanguage(r)))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// acceptLanguage Accept-Language başlığının ilk dili ("fr-CA,fr;q=0.9" → "fr-CA").
func acceptLanguage(r *http.Request) string {
	first, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	first, _, _ = strings.Cut(first, ";")
	return strings.TrimSpace(first)
}
