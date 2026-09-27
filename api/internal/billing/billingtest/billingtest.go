// Package billingtest App Store'un imzalı verisini testler için üretir: kendi
// kök → ara → imza sertifikası zinciri (Apple'ın uzantılarıyla) ve ES256 JWS.
// Doğrulayıcıya Roots() verilir; gerçek Apple kökü yerine bu kök güvenilir olur.
// Ağ ve Apple hesabı gerekmez.
package billingtest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
	"time"
)

// Apple'ın uzantıları (internal/billing/jws.go ile aynı).
var (
	OIDAppStoreSigning   = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 11, 1}
	OIDAppleIntermediate = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 2, 1}
)

// BundleID testlerin uygulama kimliği.
const BundleID = "com.yabidi.app"

// Options zinciri bozmak için (olumsuz testler).
type Options struct {
	// NoLeafOID imza sertifikasında App Store uzantısı yok.
	NoLeafOID bool
	// NoIntermediateOID ara sertifikada Apple uzantısı yok.
	NoIntermediateOID bool
	// Xcode Xcode'daki yerel StoreKit testi gibi: tek kendinden imzalı sertifika, kid "Apple_Xcode_Key".
	Xcode bool
}

// Signer imzalı veri üretir.
type Signer struct {
	opts                         Options
	rootDER, interDER, leafDER   []byte
	root, intermediate, leafCert *x509.Certificate
	key                          *ecdsa.PrivateKey
}

// New Apple'ınki gibi bir zincir kurar.
func New(t testing.TB) *Signer { return NewWith(t, Options{}) }

// NewWith zinciri seçeneklerle kurar.
func NewWith(t testing.TB, opts Options) *Signer {
	t.Helper()
	s := &Signer{opts: opts}
	notBefore, notAfter := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)
	leafKey := mustKey(t, elliptic.P256())
	s.key = leafKey
	if opts.Xcode {
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "StoreKit Testing in Xcode"},
			NotBefore: notBefore, NotAfter: notAfter, KeyUsage: x509.KeyUsageDigitalSignature}
		s.leafDER = mustCert(t, tmpl, tmpl, &leafKey.PublicKey, leafKey)
		s.leafCert = mustParse(t, s.leafDER)
		return s
	}
	rootKey, interKey := mustKey(t, elliptic.P384()), mustKey(t, elliptic.P384())
	rootTmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test Root CA - G3"},
		NotBefore: notBefore, NotAfter: notAfter, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	s.rootDER = mustCert(t, rootTmpl, rootTmpl, &rootKey.PublicKey, rootKey)
	s.root = mustParse(t, s.rootDER)

	interTmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test WWDR G6"},
		NotBefore: notBefore, NotAfter: notAfter, IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	if !opts.NoIntermediateOID {
		interTmpl.ExtraExtensions = []pkix.Extension{{Id: OIDAppleIntermediate, Value: []byte{0x05, 0x00}}}
	}
	s.interDER = mustCert(t, interTmpl, s.root, &interKey.PublicKey, rootKey)
	s.intermediate = mustParse(t, s.interDER)

	leafTmpl := &x509.Certificate{SerialNumber: big.NewInt(3),
		Subject:   pkix.Name{CommonName: "Test ECC Mac App Store and iTunes Store Receipt Signing"},
		NotBefore: notBefore, NotAfter: notAfter, KeyUsage: x509.KeyUsageDigitalSignature}
	if !opts.NoLeafOID {
		leafTmpl.ExtraExtensions = []pkix.Extension{{Id: OIDAppStoreSigning, Value: []byte{0x05, 0x00}}}
	}
	s.leafDER = mustCert(t, leafTmpl, s.intermediate, &leafKey.PublicKey, interKey)
	s.leafCert = mustParse(t, s.leafDER)
	return s
}

// Roots doğrulayıcının güveneceği kök (Xcode imzacısında nil).
func (s *Signer) Roots() *x509.CertPool {
	if s.root == nil {
		return nil
	}
	p := x509.NewCertPool()
	p.AddCert(s.root)
	return p
}

// Sign yükü ES256 ile imzalar: başlıkta x5c [imza, ara, kök] (Xcode'da tek sertifika ve kid).
func (s *Signer) Sign(t testing.TB, payload any) string {
	t.Helper()
	header := map[string]any{"alg": "ES256"}
	if s.opts.Xcode {
		header["kid"], header["typ"] = "Apple_Xcode_Key", "JWT"
		header["x5c"] = []string{b64std(s.leafDER)}
	} else {
		header["x5c"] = []string{b64std(s.leafDER), b64std(s.interDER), b64std(s.rootDER)}
	}
	h, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	p, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	input := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(p)
	sum := sha256.Sum256([]byte(input))
	r, sig, err := ecdsa.Sign(rand.Reader, s.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, 64)
	r.FillBytes(raw[:32])
	sig.FillBytes(raw[32:])
	return input + "." + base64.RawURLEncoding.EncodeToString(raw)
}

// Tx örnek işlem yükü (JWSTransactionDecodedPayload); alanlar sonradan değiştirilebilir.
func Tx(env, originalID, txID, product string, purchase, expires time.Time) map[string]any {
	return map[string]any{
		"bundleId": BundleID, "environment": env, "originalTransactionId": originalID, "transactionId": txID,
		"webOrderLineItemId": txID, "productId": product, "subscriptionGroupIdentifier": "21500000",
		"purchaseDate": purchase.UnixMilli(), "originalPurchaseDate": purchase.UnixMilli(), "expiresDate": expires.UnixMilli(),
		"signedDate": purchase.UnixMilli(), "type": "Auto-Renewable Subscription", "inAppOwnershipType": "PURCHASED",
		"transactionReason": "PURCHASE", "storefront": "USA", "storefrontId": "143441", "quantity": 1,
	}
}

// Renewal örnek yenileme bilgisi (JWSRenewalInfoDecodedPayload).
func Renewal(env, originalID, product string, autoRenew bool, signed time.Time) map[string]any {
	status := 0
	if autoRenew {
		status = 1
	}
	return map[string]any{
		"environment": env, "originalTransactionId": originalID, "productId": product, "autoRenewProductId": product,
		"autoRenewStatus": status, "signedDate": signed.UnixMilli(), "recentSubscriptionStartDate": signed.UnixMilli(),
	}
}

// Notification örnek sunucu bildirimi (ResponseBodyV2DecodedPayload); boş JWS'ler yazılmaz.
func Notification(uuid, typ, subtype, env, signedTx, signedRenewal string, signed time.Time) map[string]any {
	data := map[string]any{"bundleId": BundleID, "bundleVersion": "1", "environment": env, "appAppleId": 6700000000}
	if signedTx != "" {
		data["signedTransactionInfo"] = signedTx
	}
	if signedRenewal != "" {
		data["signedRenewalInfo"] = signedRenewal
	}
	n := map[string]any{"notificationType": typ, "notificationUUID": uuid, "version": "2.0",
		"signedDate": signed.UnixMilli(), "data": data}
	if subtype != "" {
		n["subtype"] = subtype
	}
	return n
}

func mustKey(t testing.TB, c elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(c, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func mustCert(t testing.TB, tmpl, parent *x509.Certificate, pub *ecdsa.PublicKey, signer *ecdsa.PrivateKey) []byte {
	t.Helper()
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, pub, signer)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func mustParse(t testing.TB, der []byte) *x509.Certificate {
	t.Helper()
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func b64std(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
