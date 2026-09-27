package store

import (
	"context"
	"time"
)

// Cihaz platformları ve APNs ortamları (GraphQL DevicePlatform, PushEnvironment).
const (
	PlatformIOS     = "ios"
	PlatformAndroid = "android"
	PushSandbox     = "sandbox"
	PushProduction  = "production"
)

// MaxDevicesPerUser kullanıcı başına en çok cihaz. Fazlası olursa en eski
// güncellenen kayıt silinir: bir hesap sınırsız token kaydedip her
// hatırlatmada sunucuya binlerce APNs isteği attıramaz.
const MaxDevicesPerUser = 10

// Device anlık bildirim alan cihazdır; (userId, token) tekildir.
type Device struct {
	UserID      ID        `bson:"userId"`
	Token       string    `bson:"token"`
	Platform    string    `bson:"platform"`
	Environment string    `bson:"environment"`
	Locale      string    `bson:"locale"`
	CreatedAt   time.Time `bson:"createdAt"`
	UpdatedAt   time.Time `bson:"updatedAt"`
}

// NewestLocale en son kaydolan (güncellenen) cihazın dilidir; eşitse ilk
// kaydı yeni olan, o da eşitse listede sonra gelen. Dili boş cihaz sayılmaz;
// hiçbiri yoksa boş.
func NewestLocale(devices []Device) string {
	// newer a b'den yeni mi: güncelleme anı, eşitse ilk kayıt anı; o da eşitse a (listede sonra gelen).
	newer := func(a, b *Device) bool {
		if !a.UpdatedAt.Equal(b.UpdatedAt) {
			return a.UpdatedAt.After(b.UpdatedAt)
		}
		return !a.CreatedAt.Before(b.CreatedAt)
	}
	var best *Device
	for i := range devices {
		if d := &devices[i]; d.Locale != "" && (best == nil || newer(d, best)) {
			best = d
		}
	}
	if best == nil {
		return ""
	}
	return best.Locale
}

// Devices cihaz deposu.
type Devices interface {
	// RegisterDevice cihazı (userId, token) ile ekler ya da günceller. Token
	// fiziksel cihazı gösterir: aynı token başka kullanıcıda kayıtlıysa o kayıt
	// silinir (son kaydeden sahibidir; userID kuralının bilinçli istisnası).
	// Kullanıcının MaxDevicesPerUser'dan fazla cihazı olursa en eski güncellenenler silinir.
	RegisterDevice(ctx context.Context, userID ID, d Device, now time.Time) error
	// UnregisterDevice kullanıcının cihazını siler; silindiyse true.
	UnregisterDevice(ctx context.Context, userID ID, token string) (bool, error)
	// ListDevices kullanıcının cihazlarını ilk kayıt sırasıyla döndürür.
	ListDevices(ctx context.Context, userID ID) ([]Device, error)
}
