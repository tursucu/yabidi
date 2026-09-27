package auth

// Widget token'ı (docs/decisions/data-on-server.md › Widget'lar): ana ekran ve
// kilit ekranı widget'ları özeti uygulamayı açmadan sunucudan okur.
//
//   - Uygulama erişim token'ıyla POST /v1/auth/widget-token çağırır (girişte ve
//     her açılışta). Oturum ailesinin önceki widget token'ı silinir; cihaz başına
//     tek token olur.
//   - Token "ybw_" önekli 32 rastgele bayttır (base64url); veritabanında yalnızca
//     SHA-256 özeti durur. Kapsamı "widget:read": yalnızca GET /v1/widget/summary.
//     Erişim JWT'si, dev token ya da yenileme token'ı yerine geçmez; widget ucu da
//     yalnızca widget token'ını kabul eder.
//   - 30 gün geçerlidir. Aile iptal edilince (çıkış, yenileme token'ının tekrar
//     kullanımı) ve hesap silinince gider; her doğrulamada ailenin hâlâ etkin
//     olduğu da denetlenir.

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

const (
	// WidgetTokenPrefix widget token'larını ayırt eder.
	WidgetTokenPrefix = "ybw_"
	// WidgetTokenTTL widget token'ının ömrü; uygulama her açılışta yenisini alır.
	WidgetTokenTTL = 30 * 24 * time.Hour
)

// WidgetTokenResponse POST /v1/auth/widget-token yanıtı.
type WidgetTokenResponse struct {
	WidgetToken string `json:"widgetToken"`
	ExpiresIn   int64  `json:"expiresIn"`
	Scope       string `json:"scope"`
}

// IssueWidgetToken erişim token'ıyla (ya da dev token'ıyla) doğrulanmış
// çağırana, oturum ailesi için yeni bir widget token'ı verir; ailenin önceki
// widget token'ı silinir.
func (s *Service) IssueWidgetToken(ctx context.Context, p httpx.Principal) (WidgetTokenResponse, error) {
	var family store.ID
	switch {
	case !p.SessionID.IsZero():
		f, err := s.Store.SessionFamily(ctx, p.UserID, p.SessionID)
		if errors.Is(err, store.ErrNotFound) {
			return WidgetTokenResponse{}, ErrUnauthorized
		}
		if err != nil {
			return WidgetTokenResponse{}, err
		}
		family = f
	case p.Provider == store.ProviderDev && s.DevToken != "":
		// Dev token'ının oturumu yoktur: aile sıfır kalır ve token yalnızca dev token açıkken geçer.
	default:
		return WidgetTokenResponse{}, ErrUnauthorized
	}
	raw, err := randomToken()
	if err != nil {
		return WidgetTokenResponse{}, err
	}
	token := WidgetTokenPrefix + raw
	now := s.now()
	err = s.Store.PutWidgetToken(ctx, store.WidgetToken{
		ID: store.NewID(), UserID: p.UserID, FamilyID: family, TokenHash: hashToken(token),
		Scope: store.WidgetScope, CreatedAt: now, ExpiresAt: now.Add(WidgetTokenTTL),
	})
	if err != nil {
		return WidgetTokenResponse{}, err
	}
	return WidgetTokenResponse{WidgetToken: token, ExpiresIn: int64(WidgetTokenTTL / time.Second), Scope: store.WidgetScope}, nil
}

// AuthenticateWidget yalnızca widget token'ını kabul eder: kayıt var, kapsamı
// widget:read, süresi dolmamış ve ailesi hâlâ etkin olmalı. Dev token'ıyla
// alınmış token (aile sıfır) yalnızca dev token açıkken ve kullanıcı dururken
// geçer. Depo yanıt vermezse httpx.ErrAuthUnavailable (503; token geçersiz
// sayılmaz, widget son görüntüsünü korur).
func (s *Service) AuthenticateWidget(ctx context.Context, token string) (httpx.Principal, error) {
	if !validWidgetFormat(token) {
		return httpx.Principal{}, ErrUnauthorized
	}
	t, err := s.Store.WidgetTokenByHash(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return httpx.Principal{}, ErrUnauthorized
	}
	if err != nil {
		return httpx.Principal{}, fmt.Errorf("%w: %v", httpx.ErrAuthUnavailable, err)
	}
	now := s.now()
	if t.Scope != store.WidgetScope || !now.Before(t.ExpiresAt) {
		return httpx.Principal{}, ErrUnauthorized
	}
	if t.FamilyID.IsZero() {
		if s.DevToken == "" {
			return httpx.Principal{}, ErrUnauthorized
		}
		if _, err := s.Store.GetUser(ctx, t.UserID); errors.Is(err, store.ErrNotFound) {
			return httpx.Principal{}, ErrUnauthorized
		} else if err != nil {
			return httpx.Principal{}, fmt.Errorf("%w: %v", httpx.ErrAuthUnavailable, err)
		}
	} else {
		active, err := s.Store.FamilyActive(ctx, t.UserID, t.FamilyID, now)
		if err != nil {
			return httpx.Principal{}, fmt.Errorf("%w: %v", httpx.ErrAuthUnavailable, err)
		}
		if !active {
			return httpx.Principal{}, ErrUnauthorized
		}
	}
	return httpx.Principal{UserID: t.UserID}, nil
}

// WidgetAuthenticator widget ucunun doğrulayıcısıdır (httpx.RequireAuth ile).
type WidgetAuthenticator struct{ Service *Service }

// Authenticate yalnızca widget token'ını kabul eder.
func (a WidgetAuthenticator) Authenticate(ctx context.Context, token string) (httpx.Principal, error) {
	return a.Service.AuthenticateWidget(ctx, token)
}

// WidgetToken POST /v1/auth/widget-token (Bearer erişim token'ı): oturum
// ailesi için yeni widget token'ı. Gövde yok sayılır.
func (h *Handler) WidgetToken(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	resp, err := h.Service.IssueWidgetToken(r.Context(), p)
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusOK, resp)
	case errors.Is(err, ErrUnauthorized):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum geçersiz ya da süresi dolmuş.")
	default:
		h.Service.log().Error("widget token'ı", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Widget token'ı verilemedi.")
	}
}

func validWidgetFormat(t string) bool {
	raw, ok := strings.CutPrefix(t, WidgetTokenPrefix)
	if !ok || len(raw) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(raw)
	return err == nil
}
