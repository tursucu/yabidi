package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/httpx"
)

var caddyNet = []netip.Prefix{netip.MustParsePrefix("172.30.0.0/24"), netip.MustParsePrefix("fd00::/8")}

func TestForwardedClient(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		xff    []string
		want   string // boşsa RemoteAddr kalır
	}{
		{"vekil + tek adres", "172.30.0.3:5555", []string{"203.0.113.7"}, "203.0.113.7"},
		{"zincirde en sağdaki vekil olmayan", "172.30.0.3:5555", []string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7"},
		{"araya giren vekil atlanır", "172.30.0.3:5555", []string{"203.0.113.7, 172.30.0.9"}, "203.0.113.7"},
		{"birden çok başlık satırı", "172.30.0.3:5555", []string{"198.51.100.1", "203.0.113.7"}, "203.0.113.7"},
		{"IPv6 istemci", "172.30.0.3:5555", []string{"2001:db8::5"}, "2001:db8::5"},
		{"IPv4-mapped istemci", "172.30.0.3:5555", []string{"::ffff:203.0.113.7"}, "203.0.113.7"},
		{"IPv6 vekil", "[fd00::2]:443", []string{" 203.0.113.7 "}, "203.0.113.7"},
		{"güvenilmeyen eşin başlığı yok sayılır", "203.0.113.50:5555", []string{"1.2.3.4"}, ""},
		{"başlık yok", "172.30.0.3:5555", nil, ""},
		{"bozuk değer", "172.30.0.3:5555", []string{"1.2.3.4, bozuk"}, ""},
		{"yalnızca vekiller", "172.30.0.3:5555", []string{"172.30.0.8"}, ""},
		{"bozuk RemoteAddr", "@", []string{"1.2.3.4"}, ""},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = c.remote
		for _, v := range c.xff {
			req.Header.Add("X-Forwarded-For", v)
		}
		var seen string
		trustProxies(caddyNet)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seen = httpx.ClientIP(r)
		})).ServeHTTP(httptest.NewRecorder(), req)
		want := c.want
		if want == "" {
			want = httpx.ClientIP(req)
		}
		if seen != want {
			t.Errorf("%s: %q, beklenen %q", c.name, seen, want)
		}
		if req.RemoteAddr != c.remote {
			t.Errorf("%s: çağıranın isteği değişmemeli: %q", c.name, req.RemoteAddr)
		}
	}
}

// Caddy arkasında IP sınırı istemci başınadır; vekil listesi boşsa (eski
// davranış) herkes vekilin tek kovasında toplanır.
func TestTrustProxiesRateLimitPerClient(t *testing.T) {
	send := func(h http.Handler, client string, i int) int {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/email/start", strings.NewReader(fmt.Sprintf(`{"email":"kisi%d@ornek.com"}`, i)))
		req.RemoteAddr = "172.30.0.3:40000"
		req.Header.Set("X-Forwarded-For", client)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	mux, _, _, _ := newTestServer(t, false)
	h := httpx.Chain(mux, trustProxies(caddyNet))
	for i := 0; i < 20; i++ {
		if code := send(h, "203.0.113.7", i); code != http.StatusNoContent {
			t.Fatalf("istek %d: %d", i+1, code)
		}
	}
	if code := send(h, "203.0.113.7", 20); code != http.StatusTooManyRequests {
		t.Fatalf("aynı istemci IP başına saatte 20: %d", code)
	}
	if code := send(h, "198.51.100.1", 21); code != http.StatusNoContent {
		t.Fatalf("başka istemci etkilenmemeli: %d", code)
	}

	mux, _, _, _ = newTestServer(t, false)
	plain := httpx.Chain(mux, trustProxies(nil))
	for i := 0; i < 20; i++ {
		if code := send(plain, fmt.Sprintf("203.0.113.%d", i+1), i); code != http.StatusNoContent {
			t.Fatalf("istek %d: %d", i+1, code)
		}
	}
	if code := send(plain, "198.51.100.1", 20); code != http.StatusTooManyRequests {
		t.Fatalf("vekil listesi boşken başlık yok sayılmalı: %d", code)
	}
}
