package billing

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/billing/billingtest"
	"github.com/tursucu/yabidi/api/internal/store"
)

var t0 = time.Date(2026, 9, 27, 10, 0, 0, 0, time.UTC)

// Apple'ın gerçek üretim zinciri: "Prod ECC Mac App Store and iTunes Store Receipt Signing" ← Apple WWDR G6 ←
// Apple Root CA - G3. Herkese açık sertifikalardır; Apple'ın App Store Server Library testlerinde
// (apple/app-store-server-library-python, tests/test_x509_verifiction.py, MIT, Copyright (c) 2023 Apple Inc.)
// aynı değerlerle ve aynı anla (realAppleEffective) kullanılır.
const (
	realAppleIntermediate = "MIIDFjCCApygAwIBAgIUIsGhRwp0c2nvU4YSycafPTjzbNcwCgYIKoZIzj0EAwMwZzEbMBkGA1UEAwwSQXBwbGUgUm9vdCBDQSAtIEczMSYwJAYDVQQLDB1BcHBsZSBDZXJ0aWZpY2F0aW9uIEF1dGhvcml0eTETMBEGA1UECgwKQXBwbGUgSW5jLjELMAkGA1UEBhMCVVMwHhcNMjEwMzE3MjAzNzEwWhcNMzYwMzE5MDAwMDAwWjB1MUQwQgYDVQQDDDtBcHBsZSBXb3JsZHdpZGUgRGV2ZWxvcGVyIFJlbGF0aW9ucyBDZXJ0aWZpY2F0aW9uIEF1dGhvcml0eTELMAkGA1UECwwCRzYxEzARBgNVBAoMCkFwcGxlIEluYy4xCzAJBgNVBAYTAlVTMHYwEAYHKoZIzj0CAQYFK4EEACIDYgAEbsQKC94PrlWmZXnXgtxzdVJL8T0SGYngDRGpngn3N6PT8JMEb7FDi4bBmPhCnZ3/sq6PF/cGcKXWsL5vOteRhyJ45x3ASP7cOB+aao90fcpxSv/EZFbniAbNgZGhIhpIo4H6MIH3MBIGA1UdEwEB/wQIMAYBAf8CAQAwHwYDVR0jBBgwFoAUu7DeoVgziJqkipnevr3rr9rLJKswRgYIKwYBBQUHAQEEOjA4MDYGCCsGAQUFBzABhipodHRwOi8vb2NzcC5hcHBsZS5jb20vb2NzcDAzLWFwcGxlcm9vdGNhZzMwNwYDVR0fBDAwLjAsoCqgKIYmaHR0cDovL2NybC5hcHBsZS5jb20vYXBwbGVyb290Y2FnMy5jcmwwHQYDVR0OBBYEFD8vlCNR01DJmig97bB85c+lkGKZMA4GA1UdDwEB/wQEAwIBBjAQBgoqhkiG92NkBgIBBAIFADAKBggqhkjOPQQDAwNoADBlAjBAXhSq5IyKogMCPtw490BaB677CaEGJXufQB/EqZGd6CSjiCtOnuMTbXVXmxxcxfkCMQDTSPxarZXvNrkxU3TkUMI33yzvFVVRT4wxWJC994OsdcZ4+RGNsYDyR5gmdr0nDGg="
	realAppleSigning      = "MIIEMTCCA7agAwIBAgIQR8KHzdn554Z/UoradNx9tzAKBggqhkjOPQQDAzB1MUQwQgYDVQQDDDtBcHBsZSBXb3JsZHdpZGUgRGV2ZWxvcGVyIFJlbGF0aW9ucyBDZXJ0aWZpY2F0aW9uIEF1dGhvcml0eTELMAkGA1UECwwCRzYxEzARBgNVBAoMCkFwcGxlIEluYy4xCzAJBgNVBAYTAlVTMB4XDTI1MDkxOTE5NDQ1MVoXDTI3MTAxMzE3NDcyM1owgZIxQDA+BgNVBAMMN1Byb2QgRUNDIE1hYyBBcHAgU3RvcmUgYW5kIGlUdW5lcyBTdG9yZSBSZWNlaXB0IFNpZ25pbmcxLDAqBgNVBAsMI0FwcGxlIFdvcmxkd2lkZSBEZXZlbG9wZXIgUmVsYXRpb25zMRMwEQYDVQQKDApBcHBsZSBJbmMuMQswCQYDVQQGEwJVUzBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABNnVvhcv7iT+7Ex5tBMBgrQspHzIsXRi0Yxfek7lv8wEmj/bHiWtNwJqc2BoHzsQiEjP7KFIIKg4Y8y0/nynuAmjggIIMIICBDAMBgNVHRMBAf8EAjAAMB8GA1UdIwQYMBaAFD8vlCNR01DJmig97bB85c+lkGKZMHAGCCsGAQUFBwEBBGQwYjAtBggrBgEFBQcwAoYhaHR0cDovL2NlcnRzLmFwcGxlLmNvbS93d2RyZzYuZGVyMDEGCCsGAQUFBzABhiVodHRwOi8vb2NzcC5hcHBsZS5jb20vb2NzcDAzLXd3ZHJnNjAyMIIBHgYDVR0gBIIBFTCCAREwggENBgoqhkiG92NkBQYBMIH+MIHDBggrBgEFBQcCAjCBtgyBs1JlbGlhbmNlIG9uIHRoaXMgY2VydGlmaWNhdGUgYnkgYW55IHBhcnR5IGFzc3VtZXMgYWNjZXB0YW5jZSBvZiB0aGUgdGhlbiBhcHBsaWNhYmxlIHN0YW5kYXJkIHRlcm1zIGFuZCBjb25kaXRpb25zIG9mIHVzZSwgY2VydGlmaWNhdGUgcG9saWN5IGFuZCBjZXJ0aWZpY2F0aW9uIHByYWN0aWNlIHN0YXRlbWVudHMuMDYGCCsGAQUFBwIBFipodHRwOi8vd3d3LmFwcGxlLmNvbS9jZXJ0aWZpY2F0ZWF1dGhvcml0eS8wHQYDVR0OBBYEFIFioG4wMMVA1ku9zJmGNPAVn3eqMA4GA1UdDwEB/wQEAwIHgDAQBgoqhkiG92NkBgsBBAIFADAKBggqhkjOPQQDAwNpADBmAjEA+qXnREC7hXIWVLsLxznjRpIzPf7VHz9V/CTm8+LJlrQepnmcPvGLNcX6XPnlcgLAAjEA5IjNZKgg5pQ79knF4IbTXdKv8vutIDMXDmjPVT3dGvFtsGRwXOywR2kZCdSrfeot"
)

var realAppleEffective = time.Unix(1761962975, 0) // 1 Kasım 2025

func embeddedRoots(t *testing.T) *x509.CertPool {
	t.Helper()
	roots, err := AppleRoots()
	if err != nil {
		t.Fatal(err)
	}
	return roots
}

func TestEmbeddedAppleRoot(t *testing.T) {
	sum := sha256.Sum256(appleRootCAG3)
	if hex.EncodeToString(sum[:]) != AppleRootCAG3SHA256 {
		t.Fatal("gömülü kök değişmiş")
	}
	cert, err := x509.ParseCertificate(appleRootCAG3)
	if err != nil {
		t.Fatal(err)
	}
	if cert.Subject.CommonName != "Apple Root CA - G3" || !cert.IsCA || cert.NotAfter.Year() != 2039 {
		t.Fatalf("kök: %s %v %v", cert.Subject, cert.IsCA, cert.NotAfter)
	}
	embeddedRoots(t)
}

// Apple'ın gerçek imza zinciri gömülü köke zincirlenir ve uzantı denetimini geçer; sertifika süresi dolunca geçmez.
func TestRealAppleChain(t *testing.T) {
	leaf, err := parseCert(realAppleSigning)
	if err != nil {
		t.Fatal(err)
	}
	inter, err := parseCert(realAppleIntermediate)
	if err != nil {
		t.Fatal(err)
	}
	cv := chainVerifier{roots: embeddedRoots(t)}
	if err := cv.verifyChain(leaf, inter, realAppleEffective); err != nil {
		t.Fatalf("gerçek Apple zinciri geçmeli: %v", err)
	}
	if err := cv.verifyChain(leaf, inter, time.Date(2027, 11, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("süresi dolmuş imza sertifikası geçmemeli")
	}
	// Başka bir köke güvenen doğrulayıcı Apple zincirini reddeder.
	other := billingtest.New(t)
	if err := (chainVerifier{roots: other.Roots()}).verifyChain(leaf, inter, realAppleEffective); err == nil {
		t.Fatal("güvenilmeyen kökte geçmemeli")
	}
	// Ara sertifika imza sertifikasının yerine konamaz (App Store uzantısı yok).
	if err := cv.verifyChain(inter, inter, realAppleEffective); err == nil {
		t.Fatal("ara sertifika imza sertifikası gibi geçmemeli")
	}
}

func testVerifier(s *billingtest.Signer, envs ...string) *Verifier {
	if len(envs) == 0 {
		envs = []string{store.StoreEnvProduction, store.StoreEnvSandbox}
	}
	return &Verifier{Roots: s.Roots(), BundleID: billingtest.BundleID, Environments: envs, Now: func() time.Time { return t0 }}
}

func TestVerifyTransaction(t *testing.T) {
	s := billingtest.New(t)
	v := testVerifier(s)
	payload := billingtest.Tx("Sandbox", "2000000100", "2000000100", ProductYearly, t0, t0.Add(7*24*time.Hour))
	payload["appAccountToken"] = "0A1B2C3D-0000-5000-8000-000000000001"
	payload["offerType"] = 1
	tx, err := v.Transaction(s.Sign(t, payload))
	if err != nil {
		t.Fatal(err)
	}
	if tx.OriginalTransactionID != "2000000100" || tx.ProductID != ProductYearly || !tx.PurchaseDate.Time().Equal(t0) ||
		!tx.ExpiresDate.Time().Equal(t0.Add(7*24*time.Hour)) || !tx.isFreeTrial() || tx.Environment != "Sandbox" {
		t.Fatalf("işlem: %+v", tx)
	}
}

func TestVerifyRejects(t *testing.T) {
	s := billingtest.New(t)
	good := billingtest.Tx("Sandbox", "1", "1", ProductMonthly, t0, t0.Add(time.Hour))
	signed := s.Sign(t, good)
	parts := strings.Split(signed, ".")

	tamperedPayload := billingtest.Tx("Sandbox", "1", "1", ProductMonthly, t0, t0.Add(1000*time.Hour))
	tampered := parts[0] + "." + base64.RawURLEncoding.EncodeToString(mustJSON(t, tamperedPayload)) + "." + parts[2]

	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	shortChain := func() string {
		h, err := b64(parts[0])
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		mustUnmarshal(t, h, &m)
		m["x5c"] = m["x5c"].([]any)[:2]
		return base64.RawURLEncoding.EncodeToString(mustJSON(t, m)) + "." + parts[1] + "." + parts[2]
	}()
	noLeafOID := billingtest.NewWith(t, billingtest.Options{NoLeafOID: true})
	noInterOID := billingtest.NewWith(t, billingtest.Options{NoIntermediateOID: true})

	cases := map[string]struct {
		v   *Verifier
		raw string
		err error
	}{
		"değiştirilmiş yük":      {testVerifier(s), tampered, ErrInvalid},
		"alg none":               {testVerifier(s), noneHeader + "." + parts[1] + "." + parts[2], ErrInvalid},
		"iki sertifikalı zincir": {testVerifier(s), shortChain, ErrInvalid},
		"bozuk":                  {testVerifier(s), "a.b", ErrInvalid},
		"boş":                    {testVerifier(s), "", ErrInvalid},
		"Apple kökü, test zinciri": {&Verifier{BundleID: billingtest.BundleID, Environments: []string{"Sandbox"}},
			signed, ErrInvalid},
		"imza uzantısı yok": {testVerifier(noLeafOID), noLeafOID.Sign(t, good), ErrInvalid},
		"ara uzantısı yok":  {testVerifier(noInterOID), noInterOID.Sign(t, good), ErrInvalid},
		"başka uygulama":    {testVerifier(s), s.Sign(t, withField(good, "bundleId", "com.example.other")), ErrInvalid},
		"ürün yok":          {testVerifier(s), s.Sign(t, withField(good, "productId", "")), ErrInvalid},
		"ortam kapalı":      {testVerifier(s, store.StoreEnvProduction), signed, ErrEnvironment},
		"Apple zinciri, Xcode ortamı": {testVerifier(s, store.StoreEnvXcode, store.StoreEnvSandbox),
			s.Sign(t, withField(good, "environment", "Xcode")), ErrInvalid},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := c.v.Transaction(c.raw); !errors.Is(err, c.err) {
				t.Fatalf("%v bekleniyordu, %v", c.err, err)
			}
		})
	}
}

func withField(m map[string]any, key string, value any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	out[key] = value
	return out
}

// Xcode'daki yerel StoreKit testi: yalnızca izin verilirse ve yalnızca Xcode ortamında.
func TestXcodeSigned(t *testing.T) {
	x := billingtest.NewWith(t, billingtest.Options{Xcode: true})
	payload := billingtest.Tx("Xcode", "0", "0", ProductYearly, t0, t0.Add(time.Hour))
	raw := x.Sign(t, payload)
	prod := &Verifier{BundleID: billingtest.BundleID, Environments: []string{"Production", "Sandbox"}}
	if _, err := prod.Transaction(raw); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Xcode imzası dev dışında reddedilmeli: %v", err)
	}
	dev := &Verifier{BundleID: billingtest.BundleID, Environments: []string{"Production", "Sandbox", "Xcode"}}
	tx, err := dev.Transaction(raw)
	if err != nil || tx.Environment != "Xcode" {
		t.Fatalf("dev'de Xcode imzası geçmeli: %+v %v", tx, err)
	}
	// Xcode imzasıyla Production diye gelen işlem geçmez.
	if _, err := dev.Transaction(x.Sign(t, withField(payload, "environment", "Production"))); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Xcode imzalı Production reddedilmeli: %v", err)
	}
	// Değiştirilmiş yük imzayı bozar.
	parts := strings.Split(raw, ".")
	forged := parts[0] + "." + base64.RawURLEncoding.EncodeToString(mustJSON(t, withField(payload, "productId", ProductMonthly))) + "." + parts[2]
	if _, err := dev.Transaction(forged); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Xcode imzası da denetlenmeli: %v", err)
	}
}

// Xcode'un gerçek çıktısı (kesirli milisaniyeler, "\/" kaçışlı x5c). Kaynak:
// apple/app-store-server-library-python, tests/resources/xcode/xcode-signed-transaction (MIT, Copyright (c) 2023 Apple Inc.).
func TestRealXcodeSample(t *testing.T) {
	raw, err := os.ReadFile("testdata/xcode-signed-transaction.jws")
	if err != nil {
		t.Fatal(err)
	}
	v := &Verifier{BundleID: "com.example.naturelab.backyardbirds.example", Environments: []string{"Xcode"}}
	tx, err := v.Transaction(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if tx.OriginalTransactionID != "0" || tx.ProductID != "pass.premium" || tx.PurchaseDate != 1697679936049 ||
		tx.ExpiresDate != 1700358336049 || tx.SignedDate != 1697679936056 || tx.OfferType != 1 || tx.Environment != "Xcode" {
		t.Fatalf("Xcode örneği: %+v", tx)
	}
}
