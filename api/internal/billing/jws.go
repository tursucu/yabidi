package billing

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// App Store'un imzalı verisi (işlem, yenileme bilgisi, sunucu bildirimi) JWS
// kompakt biçimindedir: ES256 imza, başlıkta x5c sertifika zinciri. Doğrulama
// Apple'ın App Store Server Library'sindeki gibidir:
//   - zincir tam 3 sertifikadır: imza sertifikası, ara sertifika, kök;
//   - imza sertifikası ara sertifikaya, ara sertifika bizim gömülü Apple Root
//     CA - G3'ümüze zincirlenir (başlıktaki kök kullanılmaz);
//   - geçerlilik verinin imza anında (signedDate) denetlenir;
//   - imza sertifikasında 1.2.840.113635.100.6.11.1, ara sertifikada
//     1.2.840.113635.100.6.2.1 uzantısı vardır;
//   - imza, imza sertifikasının P-256 anahtarıyla doğrulanır.
// Çevrim içi iptal denetimi (OCSP) yapılmaz.
//
// Xcode'daki yerel StoreKit testi veriyi kendinden imzalı tek bir sertifikayla
// imzalar (kid "Apple_Xcode_Key", environment "Xcode"). Bu yalnızca dev
// sunucusunda ve açıkça izin verilirse kabul edilir; imza yine o sertifikanın
// anahtarıyla denetlenir (bütünlük, kaynak değil).

// Apple'ın sertifika uzantıları.
var (
	oidAppStoreSigning   = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 11, 1}
	oidAppleIntermediate = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 6, 2, 1}
)

// xcodeKeyID Xcode'daki yerel StoreKit testinin imza anahtarının kimliği.
const xcodeKeyID = "Apple_Xcode_Key"

// maxJWSLen tek bir imzalı verinin en çok uzunluğu (üç sertifikalı zincir ~5 KB).
const maxJWSLen = 64 << 10

type jwsHeader struct {
	Alg string   `json:"alg"`
	Kid string   `json:"kid"`
	X5C []string `json:"x5c"`
}

// signedPayload doğrulanmış yük ve imzanın türü.
type signedPayload struct {
	body []byte
	// xcode veri Xcode'un yerel sertifikasıyla imzalı.
	xcode bool
}

// chainVerifier JWS imzasını ve sertifika zincirini doğrular.
type chainVerifier struct {
	roots      *x509.CertPool
	allowXcode bool
	now        func() time.Time
}

func (v chainVerifier) verify(raw string) (signedPayload, error) {
	if raw == "" || len(raw) > maxJWSLen {
		return signedPayload{}, errors.New("boş ya da çok uzun")
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return signedPayload{}, errors.New("JWS üç parça değil")
	}
	headerJSON, err := b64(parts[0])
	if err != nil {
		return signedPayload{}, fmt.Errorf("başlık: %w", err)
	}
	var h jwsHeader
	if err := json.Unmarshal(headerJSON, &h); err != nil {
		return signedPayload{}, fmt.Errorf("başlık: %w", err)
	}
	if h.Alg != "ES256" {
		return signedPayload{}, fmt.Errorf("alg %q", h.Alg)
	}
	body, err := b64(parts[1])
	if err != nil {
		return signedPayload{}, fmt.Errorf("yük: %w", err)
	}
	sig, err := b64(parts[2])
	if err != nil || len(sig) != 64 {
		return signedPayload{}, errors.New("imza 64 bayt değil")
	}
	signingInput := parts[0] + "." + parts[1]

	if h.Kid == xcodeKeyID || len(h.X5C) == 1 {
		if !v.allowXcode {
			return signedPayload{}, errors.New("Xcode imzası bu sunucuda kabul edilmiyor")
		}
		if len(h.X5C) != 1 {
			return signedPayload{}, errors.New("Xcode zinciri tek sertifika değil")
		}
		cert, err := parseCert(h.X5C[0])
		if err != nil {
			return signedPayload{}, err
		}
		if err := verifyES256(cert, signingInput, sig); err != nil {
			return signedPayload{}, err
		}
		return signedPayload{body: body, xcode: true}, nil
	}

	if len(h.X5C) != 3 {
		return signedPayload{}, fmt.Errorf("zincir %d sertifika (3 olmalı)", len(h.X5C))
	}
	leaf, err := parseCert(h.X5C[0])
	if err != nil {
		return signedPayload{}, err
	}
	intermediate, err := parseCert(h.X5C[1])
	if err != nil {
		return signedPayload{}, err
	}
	if err := v.verifyChain(leaf, intermediate, effectiveDate(body, v.now)); err != nil {
		return signedPayload{}, err
	}
	if err := verifyES256(leaf, signingInput, sig); err != nil {
		return signedPayload{}, err
	}
	return signedPayload{body: body}, nil
}

// verifyChain imza sertifikasını verilen ara sertifika üzerinden güvenilen köke
// zincirler ve Apple uzantılarını denetler.
func (v chainVerifier) verifyChain(leaf, intermediate *x509.Certificate, at time.Time) error {
	if v.roots == nil {
		return errors.New("güvenilen kök yok")
	}
	inter := x509.NewCertPool()
	inter.AddCert(intermediate)
	chains, err := leaf.Verify(x509.VerifyOptions{
		Roots:         v.roots,
		Intermediates: inter,
		CurrentTime:   at,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	})
	if err != nil {
		return fmt.Errorf("zincir: %w", err)
	}
	viaIntermediate := false
	for _, c := range chains {
		if len(c) == 3 && c[1].Equal(intermediate) {
			viaIntermediate = true
			break
		}
	}
	if !viaIntermediate {
		return errors.New("zincir ara sertifikadan geçmiyor")
	}
	if !hasExtension(leaf, oidAppStoreSigning) {
		return errors.New("imza sertifikasında App Store uzantısı yok")
	}
	if !hasExtension(intermediate, oidAppleIntermediate) {
		return errors.New("ara sertifikada Apple uzantısı yok")
	}
	return nil
}

// effectiveDate zincirin denetlendiği an: yükteki signedDate (Apple'ın
// kütüphanesindeki gibi); yoksa şimdi. Böylece eski ama geçerli imzalı veri
// (yeniden gönderilen bildirim) sertifika süresi dolduktan sonra da okunur.
func effectiveDate(body []byte, now func() time.Time) time.Time {
	var p struct {
		SignedDate          millis `json:"signedDate"`
		ReceiptCreationDate millis `json:"receiptCreationDate"`
	}
	if json.Unmarshal(body, &p) == nil {
		if p.SignedDate > 0 {
			return p.SignedDate.Time()
		}
		if p.ReceiptCreationDate > 0 {
			return p.ReceiptCreationDate.Time()
		}
	}
	if now != nil {
		return now()
	}
	return time.Now()
}

func hasExtension(c *x509.Certificate, oid asn1.ObjectIdentifier) bool {
	for _, e := range c.Extensions {
		if e.Id.Equal(oid) {
			return true
		}
	}
	return false
}

func parseCert(s string) (*x509.Certificate, error) {
	der, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("sertifika base64 değil: %w", err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("sertifika okunamadı: %w", err)
	}
	return c, nil
}

// verifyES256 JWS imzasını (r‖s, 64 bayt) sertifikanın P-256 anahtarıyla doğrular.
func verifyES256(c *x509.Certificate, signingInput string, sig []byte) error {
	key, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() {
		return errors.New("imza anahtarı P-256 değil")
	}
	sum := sha256.Sum256([]byte(signingInput))
	r, s := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])
	if !ecdsa.Verify(key, sum[:], r, s) {
		return errors.New("imza doğrulanamadı")
	}
	return nil
}

// b64 base64url (dolgusuz) çözer; dolgulu gelirse de okur.
func b64(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
