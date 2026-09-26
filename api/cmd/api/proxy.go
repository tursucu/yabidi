package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// trustProxies ters vekil (Caddy) arkasında istemci adresini düzeltir. Doğrudan
// eş TRUSTED_PROXIES içindeyse X-Forwarded-For sağdan sola okunur; vekil
// olmayan ilk adres RemoteAddr olur. IP'ye göre hız sınırları (httpx.ClientIP)
// böylece herkesi tek vekil adresinde toplamaz. Güvenilmeyen eşten gelen
// başlık yok sayılır (sahte adresle sınır aşılamaz); liste boşsa (dev, vekilsiz)
// istek olduğu gibi geçer.
func trustProxies(trusted []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(trusted) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip, ok := forwardedClient(r, trusted); ok {
				r = r.WithContext(r.Context()) // sığ kopya: çağıranın isteği değişmez
				r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// forwardedClient vekilin bildirdiği istemci adresidir. Başlık yoksa, bozuksa
// ya da içindeki her adres vekilse false döner (RemoteAddr kalır).
func forwardedClient(r *http.Request, trusted []netip.Prefix) (netip.Addr, bool) {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || !inPrefixes(peer.Addr().Unmap(), trusted) {
		return netip.Addr{}, false
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		a, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			return netip.Addr{}, false
		}
		if a = a.Unmap(); !inPrefixes(a, trusted) {
			return a, true
		}
	}
	return netip.Addr{}, false
}

func inPrefixes(a netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}
