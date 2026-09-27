package store

import (
	"context"
	"time"
)

// WidgetScope widget token'ının tek yetkisidir: ana ekran ve kilit ekranı
// widget'larının özetini okumak (GET /v1/widget/summary).
const WidgetScope = "widget:read"

// WidgetToken widget'ların salt okunur token'ıdır (docs/decisions/data-on-server.md
// › Widget'lar). Yenileme token'ı değildir: döndürülmez, yenileme ve diğer
// uçlarda geçmez. Veritabanında yalnızca SHA-256 özeti durur.
//
// Bir oturum ailesine (cihazdaki girişe) bağlıdır. Ailede tek token olur:
// yenisi yazılınca eskisi silinir. Aile iptal edilince (çıkış, tekrar
// kullanım) ve kullanıcı silinince token da gider; süresi dolunca TTL siler.
type WidgetToken struct {
	ID     ID `bson:"_id"`
	UserID ID `bson:"userId"`
	// FamilyID token'ı isteyen oturumun ailesi. Dev token'ında (oturumsuz,
	// yalnızca APP_ENV=dev) sıfırdır.
	FamilyID  ID        `bson:"familyId"`
	TokenHash string    `bson:"tokenHash"`
	Scope     string    `bson:"scope"`
	CreatedAt time.Time `bson:"createdAt"`
	ExpiresAt time.Time `bson:"expiresAt"`
}

// WidgetTokens widget token'larının kimlik ilkeleridir (Identity'nin parçası).
type WidgetTokens interface {
	// PutWidgetToken aynı kullanıcı ve ailenin önceki widget token'larını
	// siler, sonra bunu yazar.
	PutWidgetToken(ctx context.Context, t WidgetToken) error
	// WidgetTokenByHash widget kimlik doğrulamasının giriş noktasıdır
	// (SessionByTokenHash gibi); sonraki her işlem dönen kaydın UserID'siyle yapılır.
	WidgetTokenByHash(ctx context.Context, tokenHash string) (WidgetToken, error)
	// SessionFamily kullanıcının oturumunun ailesi; oturum yoksa ErrNotFound.
	SessionFamily(ctx context.Context, userID, sessionID ID) (ID, error)
	// FamilyActive ailede iptal edilmemiş ve süresi dolmamış oturum varsa true.
	FamilyActive(ctx context.Context, userID, familyID ID, now time.Time) (bool, error)
}
