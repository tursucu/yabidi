package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/config"
)

// loadConfig config.Load'u verilen ortamla çalıştırır (canlıdaki gibi).
func loadConfig(t *testing.T, vars map[string]string) config.Config {
	t.Helper()
	base := map[string]string{"MONGO_URI": "mongodb://mongo:27017/yabidi", "JWT_SECRET": "unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa"}
	for k, v := range vars {
		base[k] = v
	}
	c, err := config.Load(func(k string) string { return base[k] })
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// GET /v1/config e-posta girişinin durumunu yansıtır: Resend yoksa canlıda false.
func TestClientConfigReflectsMailer(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want signInMethods
	}{
		{"canlı, Resend ve Google yok", map[string]string{"APP_ENV": "production"}, signInMethods{Apple: true}},
		{"canlı, Resend ve Google var", map[string]string{"APP_ENV": "production", "RESEND_API_KEY": "re_test_value",
			"GOOGLE_CLIENT_IDS": "a.apps.googleusercontent.com"}, signInMethods{Apple: true, Google: true, Email: true}},
		{"test sunucusu, sabit kod", map[string]string{"APP_ENV": "staging", "OTP_TEST_CODE": "246810"}, signInMethods{Apple: true, Email: true}},
		{"test sunucusu, kod yok", map[string]string{"APP_ENV": "staging"}, signInMethods{Apple: true}},
		{"dev, kod günlüğe", map[string]string{"APP_ENV": "dev"}, signInMethods{Apple: true, Email: true}},
	}
	for _, c := range cases {
		cc := newClientConfig(loadConfig(t, c.env))
		if cc.SignIn != c.want || cc.MinAppVersion != "1.0" || cc.SupportURL != "https://yabidi.com/support" {
			t.Errorf("%s: %+v", c.name, cc)
		}
	}
	cc := newClientConfig(loadConfig(t, map[string]string{"MIN_APP_VERSION": "1.2.3", "SUPPORT_URL": "https://yabidi.com/tr/support"}))
	if cc.MinAppVersion != "1.2.3" || cc.SupportURL != "https://yabidi.com/tr/support" {
		t.Fatalf("ayarlar: %+v", cc)
	}
}

func TestClientConfigEndpoint(t *testing.T) {
	h, _, _, _ := newTestServer(t, false)
	s := &server{client: newClientConfig(loadConfig(t, map[string]string{"APP_ENV": "production", "GOOGLE_CLIENT_IDS": "a.apps.googleusercontent.com"}))}
	mux := http.NewServeMux()
	s.clientConfigRoutes(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "public, max-age=300" {
		t.Fatalf("yanıt: %d %v", rec.Code, rec.Header())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"signIn":{"apple":true,"google":true,"email":false},"minAppVersion":"1.0","supportUrl":"https://yabidi.com/support"}` {
		t.Fatalf("gövde: %s", got)
	}

	// Gerçek yönlendiricide oturumsuz açılır; yalnızca GET.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/config", nil))
	var body map[string]any
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body["signIn"] == nil {
		t.Fatalf("yönlendirici: %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/config", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", rec.Code)
	}
}
