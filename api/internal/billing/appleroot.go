package billing

import (
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"fmt"
	"sync"
)

// appleRootCAG3 Apple Root CA - G3 (DER). Kaynak:
// https://www.apple.com/certificateauthority/AppleRootCA-G3.cer (macOS sistem
// anahtarlığındakiyle bayt bayt aynı). App Store'un imzalı işlemleri bu köke
// zincirlenir: imza sertifikası ← Apple WWDR G6 ← Apple Root CA - G3.
//
//go:embed certs/AppleRootCA-G3.cer
var appleRootCAG3 []byte

// AppleRootCAG3SHA256 kökün SHA-256 parmak izidir (Apple PKI sayfasındakiyle aynı).
const AppleRootCAG3SHA256 = "63343abfb89a6a03ebb57e9b3f5fa7be7c4f5c756f3017b3a8c488c3653e9179"

var (
	appleRootsOnce sync.Once
	appleRoots     *x509.CertPool
	appleRootsErr  error
)

// AppleRoots gömülü Apple Root CA - G3'ü içeren güven havuzudur. Dosya
// değişmişse (parmak izi tutmazsa) hata döner; sunucu açılmaz.
func AppleRoots() (*x509.CertPool, error) {
	appleRootsOnce.Do(func() {
		sum := sha256.Sum256(appleRootCAG3)
		if got := hex.EncodeToString(sum[:]); got != AppleRootCAG3SHA256 {
			appleRootsErr = fmt.Errorf("billing: gömülü Apple kök sertifikasının parmak izi beklenen değil (%s)", got)
			return
		}
		cert, err := x509.ParseCertificate(appleRootCAG3)
		if err != nil {
			appleRootsErr = fmt.Errorf("billing: Apple kök sertifikası okunamadı: %w", err)
			return
		}
		appleRoots = x509.NewCertPool()
		appleRoots.AddCert(cert)
	})
	return appleRoots, appleRootsErr
}
