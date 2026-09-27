package billing

import (
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

var (
	// ErrInvalid imzalı veri doğrulanamadı ya da bizim uygulamamıza ait değil.
	ErrInvalid = errors.New("billing: geçersiz imzalı veri")
	// ErrEnvironment imza geçerli ama ortam (Sandbox, Production, Xcode) bu sunucuda kabul edilmiyor.
	ErrEnvironment = errors.New("billing: ortam kabul edilmiyor")
)

// Verifier App Store'un imzalı verisini doğrular: imza ve zincir (jws.go),
// bundle kimliği, ortam ve (verildiyse) bildirimdeki uygulama kimliği.
type Verifier struct {
	// Roots güvenilen kökler; nil ise gömülü Apple Root CA - G3. Testler kendi kökünü verir.
	Roots *x509.CertPool
	// BundleID uygulamanın bundle kimliği (com.yabidi.app).
	BundleID string
	// AppAppleID App Store Connect'teki uygulama kimliği (sayı). Doluysa Production
	// bildirimlerinde denetlenir.
	AppAppleID int64
	// Environments kabul edilen ortamlar (store.StoreEnv*). Xcode yalnızca dev sunucusunda verilir.
	Environments []string
	Now          func() time.Time
}

func (v *Verifier) now() time.Time {
	if v.Now != nil {
		return v.Now()
	}
	return time.Now()
}

func (v *Verifier) allows(env string) bool {
	for _, e := range v.Environments {
		if e == env {
			return true
		}
	}
	return false
}

func (v *Verifier) chain() (chainVerifier, error) {
	roots := v.Roots
	if roots == nil {
		var err error
		if roots, err = AppleRoots(); err != nil {
			return chainVerifier{}, err
		}
	}
	return chainVerifier{roots: roots, allowXcode: v.allows(store.StoreEnvXcode), now: v.now}, nil
}

// decode imzayı doğrular ve yükü dst'ye çözer; imzanın türüyle yükün ortamı
// tutarlı olmalıdır (Xcode imzası yalnızca Xcode ortamında).
func (v *Verifier) decode(raw string, dst any, env func() string) error {
	cv, err := v.chain()
	if err != nil {
		return err
	}
	p, err := cv.verify(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := json.Unmarshal(p.body, dst); err != nil {
		return fmt.Errorf("%w: yük: %v", ErrInvalid, err)
	}
	if (env() == store.StoreEnvXcode) != p.xcode {
		return fmt.Errorf("%w: imza türü ortamla uyuşmuyor (%s)", ErrInvalid, env())
	}
	return nil
}

// Transaction imzalı işlemi (Transaction.jwsRepresentation, signedTransactionInfo) doğrular.
func (v *Verifier) Transaction(raw string) (*Transaction, error) {
	var t Transaction
	if err := v.decode(raw, &t, func() string { return t.Environment }); err != nil {
		return nil, err
	}
	switch {
	case t.BundleID != v.BundleID:
		return nil, fmt.Errorf("%w: bundle %q", ErrInvalid, t.BundleID)
	case t.TransactionID == "" || t.OriginalTransactionID == "" || t.ProductID == "":
		return nil, fmt.Errorf("%w: işlem kimliği ya da ürün yok", ErrInvalid)
	case !v.allows(t.Environment):
		return nil, fmt.Errorf("%w: %s", ErrEnvironment, t.Environment)
	}
	return &t, nil
}

// RenewalInfo imzalı yenileme bilgisini (signedRenewalInfo) doğrular. Yenileme
// bilgisi bundle kimliği taşımaz; hangi aboneliğe ait olduğu özgün işlem kimliğiyle eşleşir.
func (v *Verifier) RenewalInfo(raw string) (*RenewalInfo, error) {
	var r RenewalInfo
	if err := v.decode(raw, &r, func() string { return r.Environment }); err != nil {
		return nil, err
	}
	switch {
	case r.OriginalTransactionID == "":
		return nil, fmt.Errorf("%w: özgün işlem kimliği yok", ErrInvalid)
	case !v.allows(r.Environment):
		return nil, fmt.Errorf("%w: %s", ErrEnvironment, r.Environment)
	}
	return &r, nil
}

// Notification imzalı sunucu bildirimini (signedPayload) doğrular. Ortamı kabul
// edilmeyen ama geçerli imzalı bildirim ErrEnvironment ile döner (çağıran yok sayar).
func (v *Verifier) Notification(raw string) (*Notification, error) {
	var n Notification
	env := func() string {
		if n.Data != nil {
			return n.Data.Environment
		}
		return ""
	}
	if err := v.decode(raw, &n, env); err != nil {
		return nil, err
	}
	if n.NotificationUUID == "" || n.NotificationType == "" || len(n.NotificationUUID) > 64 {
		return nil, fmt.Errorf("%w: bildirim kimliği ya da türü yok", ErrInvalid)
	}
	if n.Data == nil {
		return &n, nil
	}
	switch {
	case n.Data.BundleID != v.BundleID:
		return nil, fmt.Errorf("%w: bundle %q", ErrInvalid, n.Data.BundleID)
	case v.AppAppleID != 0 && n.Data.Environment == store.StoreEnvProduction && n.Data.AppAppleID != v.AppAppleID:
		return nil, fmt.Errorf("%w: uygulama kimliği %d", ErrInvalid, n.Data.AppAppleID)
	case !v.allows(n.Data.Environment):
		return &n, fmt.Errorf("%w: %s", ErrEnvironment, n.Data.Environment)
	}
	return &n, nil
}
