package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Widget token'ı uçtan uca: yalnızca GET /v1/widget/summary'yi açar, başka hiçbir uçta geçmez; çıkış, yenileme
// token'ının tekrar kullanımı ve hesap silme onu iptal eder; özet ucu hız sınırlıdır.

func callMethod(t *testing.T, h http.Handler, method, path, token string, body any) reply {
	t.Helper()
	var buf io.Reader = http.NoBody
	if body != nil {
		raw, _ := json.Marshal(body)
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return reply{status: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}
}

// emailSession e-postayla giriş yapar; erişim ve yenileme token'ı döner.
func emailSession(t *testing.T, h http.Handler, box *inbox, email string) (access, refresh string) {
	t.Helper()
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": email}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": email, "code": box.get(email)})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify: %d %s", r.status, r.body)
	}
	m := r.json(t)
	return m["accessToken"].(string), m["refreshToken"].(string)
}

func issueWidget(t *testing.T, h http.Handler, access string) string {
	t.Helper()
	r := call(t, h, "/v1/auth/widget-token", access, nil)
	if r.status != http.StatusOK {
		t.Fatalf("widget-token: %d %s", r.status, r.body)
	}
	m := r.json(t)
	token, _ := m["widgetToken"].(string)
	if !strings.HasPrefix(token, "ybw_") || m["scope"] != "widget:read" || m["expiresIn"] != float64(30*24*3600) {
		t.Fatalf("widget-token yanıtı: %s", r.body)
	}
	return token
}

func summaryStatus(t *testing.T, h http.Handler, token string) int {
	t.Helper()
	return callMethod(t, h, http.MethodGet, "/v1/widget/summary", token, nil).status
}

func TestWidgetTokenScope(t *testing.T) {
	h, box, _, _ := newTestServer(t, true)
	access, refresh := emailSession(t, h, box, "widget@ornek.com")
	if r := call(t, h, "/v1/auth/widget-token", "", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("oturumsuz widget-token: %d", r.status)
	}
	token := issueWidget(t, h, access)

	r := callMethod(t, h, http.MethodGet, "/v1/widget/summary", token, nil)
	if r.status != http.StatusOK {
		t.Fatalf("özet: %d %s", r.status, r.body)
	}
	if m := r.json(t); m["currency"] != "TRY" || m["amountsHidden"] != false || m["todayTotal"] != "0.00" {
		t.Fatalf("özet gövdesi: %s", r.body)
	}

	// Widget token'ı başka hiçbir uçta geçmez.
	for _, path := range []string{"/graphql", "/v1/chat", "/v1/chat/memory/extract", "/v1/auth/widget-token", "/v1/dev/notifications/run"} {
		body := map[string]any{"query": "{ me { id } }", "v": 1, "message": map[string]any{"text": "merhaba"}}
		if r := call(t, h, path, token, body); r.status != http.StatusUnauthorized {
			t.Errorf("%s widget token'ıyla açılmamalı: %d %s", path, r.status, r.body)
		}
	}
	if r := call(t, h, "/v1/auth/refresh", "", map[string]any{"refreshToken": token}); r.status != http.StatusUnauthorized ||
		r.errCode(t) != "invalid_refresh_token" {
		t.Errorf("widget token yenileme token'ı yerine geçmemeli: %d %s", r.status, r.body)
	}
	// Özet ucu yalnızca widget token'ını kabul eder.
	for name, other := range map[string]string{"erişim": access, "yenileme": refresh, "dev": devToken, "yok": ""} {
		if s := summaryStatus(t, h, other); s != http.StatusUnauthorized {
			t.Errorf("özet %s token'ıyla açılmamalı: %d", name, s)
		}
	}
	if r := callMethod(t, h, http.MethodPost, "/v1/widget/summary", token, nil); r.status != http.StatusMethodNotAllowed {
		t.Errorf("özet yalnızca GET: %d", r.status)
	}
	// Widget token'ı çıkış ucunda aileyi kapatmaz (yenileme token'ı değildir).
	if r := call(t, h, "/v1/auth/logout", "", map[string]any{"refreshToken": token}); r.status != http.StatusNoContent {
		t.Fatalf("logout: %d", r.status)
	}
	if s := summaryStatus(t, h, token); s != http.StatusOK {
		t.Fatalf("widget token'ıyla çıkış bir şey kapatmamalı: %d", s)
	}
}

func TestWidgetTokenRevocation(t *testing.T) {
	h, box, _, _ := newTestServer(t, true)

	// Döndürme: her açılışta yenisi alınır, eskisi geçmez.
	access, refresh := emailSession(t, h, box, "iptal@ornek.com")
	old := issueWidget(t, h, access)
	token := issueWidget(t, h, access)
	if summaryStatus(t, h, old) != http.StatusUnauthorized || summaryStatus(t, h, token) != http.StatusOK {
		t.Fatal("döndürülen eski token geçmemeli, yenisi geçmeli")
	}

	// Çıkış.
	if r := call(t, h, "/v1/auth/logout", "", map[string]any{"refreshToken": refresh}); r.status != http.StatusNoContent {
		t.Fatalf("logout: %d", r.status)
	}
	if s := summaryStatus(t, h, token); s != http.StatusUnauthorized {
		t.Fatalf("çıkıştan sonra widget token'ı geçmemeli: %d", s)
	}

	// Yenileme token'ının tekrar kullanımı aileyi, dolayısıyla widget token'ını iptal eder.
	access, refresh = emailSession(t, h, box, "iptal@ornek.com")
	token = issueWidget(t, h, access)
	r := call(t, h, "/v1/auth/refresh", "", map[string]any{"refreshToken": refresh})
	if r.status != http.StatusOK {
		t.Fatalf("refresh: %d %s", r.status, r.body)
	}
	if s := summaryStatus(t, h, token); s != http.StatusOK {
		t.Fatalf("yenileme aileyi korur, widget token'ı geçmeli: %d", s)
	}
	if r := call(t, h, "/v1/auth/refresh", "", map[string]any{"refreshToken": refresh}); r.errCode(t) != "refresh_token_reused" {
		t.Fatalf("tekrar kullanım: %d %s", r.status, r.body)
	}
	if s := summaryStatus(t, h, token); s != http.StatusUnauthorized {
		t.Fatalf("tekrar kullanımdan sonra widget token'ı geçmemeli: %d", s)
	}

	// Hesap silme.
	access, _ = emailSession(t, h, box, "iptal@ornek.com")
	token = issueWidget(t, h, access)
	if res := gql(t, h, access, `mutation { deleteMyAccount }`, nil); res["data"].(map[string]any)["deleteMyAccount"] != true {
		t.Fatalf("deleteMyAccount: %v", res)
	}
	if s := summaryStatus(t, h, token); s != http.StatusUnauthorized {
		t.Fatalf("hesap silindikten sonra widget token'ı geçmemeli: %d", s)
	}
}

func TestWidgetSummaryRateLimit(t *testing.T) {
	h, box, _, _ := newTestServer(t, false)
	access, _ := emailSession(t, h, box, "sinir@ornek.com")
	token := issueWidget(t, h, access)
	for i := 1; i <= 20; i++ {
		if s := summaryStatus(t, h, token); s != http.StatusOK {
			t.Fatalf("istek %d: %d", i, s)
		}
	}
	r := callMethod(t, h, http.MethodGet, "/v1/widget/summary", token, nil)
	if r.status != http.StatusTooManyRequests || r.errCode(t) != "rate_limited" || r.header.Get("Retry-After") == "" {
		t.Fatalf("özet hız sınırı: %d %s", r.status, r.body)
	}
}
