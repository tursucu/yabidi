package main

import (
	"net/http"

	"github.com/tursucu/yabidi/api/internal/config"
	"github.com/tursucu/yabidi/api/internal/httpx"
)

// GET /v1/config: uygulamanın açılışta okuduğu herkese açık ayarlar. Oturum
// istemez; Caddy'nin X-Yabidi-Key kapısının arkasındadır. Kullanıcıya özel
// ya da gizli hiçbir şey taşımaz.
//
//	{"signIn":{"apple":true,"google":true,"email":false},"minAppVersion":"1.0","supportUrl":"https://yabidi.com/support"}
//
// signIn.email yalnızca kod teslim edilebiliyorsa true'dur: Resend bağlı, dev
// (kod günlüğe yazılır) ya da test sunucusunun sabit kodu (OTP_TEST_CODE).
// false iken uygulama e-posta girişini gizler. signIn.google GOOGLE_CLIENT_IDS
// boşken false'tur (sunucu her Google token'ını reddederdi).

type clientConfig struct {
	SignIn        signInMethods `json:"signIn"`
	MinAppVersion string        `json:"minAppVersion"`
	SupportURL    string        `json:"supportUrl"`
}

type signInMethods struct {
	Apple  bool `json:"apple"`
	Google bool `json:"google"`
	Email  bool `json:"email"`
}

// clientConfigMaxAge yanıtın istemcide önbellekte kalma süresi (saniye): ayar
// değişince (ör. Resend bağlandı) en geç bu kadar sonra görülür.
const clientConfigMaxAge = "300"

func newClientConfig(cfg config.Config) clientConfig {
	return clientConfig{
		SignIn:        signInMethods{Apple: true, Google: len(cfg.GoogleClientIDs) > 0, Email: cfg.EmailLoginAvailable()},
		MinAppVersion: cfg.MinAppVersion,
		SupportURL:    cfg.SupportURL,
	}
}

// clientConfigRoutes GET /v1/config'i bağlar (IP başına dakikada 60).
func (s *server) clientConfigRoutes(mux *http.ServeMux) {
	limit := httpx.RateLimit(httpx.NewRateLimiter(60, 20), "config")
	body := s.client
	mux.Handle("GET /v1/config", limit(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age="+clientConfigMaxAge)
		httpx.WriteJSON(w, http.StatusOK, body)
	})))
}
