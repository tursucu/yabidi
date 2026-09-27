package store

import (
	"context"
	"time"
)

// Sign in with Apple yenileme token'ları ve hesap silinince Apple'da iptal
// (docs/launch/app-review.md §2.5 P3; docs/decisions/launch-v1.md §11).
//
// Apple ile girişte uygulamanın gönderdiği authorizationCode Apple'da
// yenileme token'ına çevrilir (internal/siwa) ve yalnızca şifreli saklanır
// (AES-256-GCM, TOKEN_ENCRYPTION_KEY; şifre kullanıcı kimliğine bağlı).
// DeleteUserData token'ı silmez, iptal kuyruğuna taşır (AppleRevocation,
// _id = kullanıcı): hangi yoldan silinirse silinsin iptal kaybolmaz. siwa
// kuyruğu işler; Apple'a ulaşılamazsa artan aralıklarla yeniden dener.

// AppleToken kullanıcının son Apple yenileme token'ı (şifreli).
type AppleToken struct {
	UserID    ID        `bson:"_id"`
	Sealed    string    `bson:"sealed"`
	UpdatedAt time.Time `bson:"updatedAt"`
}

// AppleRevocation Apple'da iptal edilecek token (silinmiş hesabın). ID silinen
// kullanıcının kimliğidir; şifre bu kimliğe bağlıdır ve aynı hesap iki kez
// kuyruğa girmez.
type AppleRevocation struct {
	ID        ID        `bson:"_id"`
	Sealed    string    `bson:"sealed"`
	Attempts  int       `bson:"attempts"`
	NextAt    time.Time `bson:"nextAt"`
	CreatedAt time.Time `bson:"createdAt"`
	LastError string    `bson:"lastError,omitempty"`
}

// AppleTokens token ve iptal kuyruğu deposu.
type AppleTokens interface {
	// PutAppleToken kullanıcının token'ını yazar (öncekinin yerine).
	PutAppleToken(ctx context.Context, t AppleToken) error
	// AppleToken kullanıcının token'ı; yoksa ErrNotFound.
	AppleToken(ctx context.Context, userID ID) (AppleToken, error)
	// DueAppleRevocations NextAt'i now ya da öncesi olan işler, en eskiden (en çok limit).
	DueAppleRevocations(ctx context.Context, now time.Time, limit int) ([]AppleRevocation, error)
	// UpdateAppleRevocation denemeden sonra işi yazar (Attempts, NextAt, LastError).
	UpdateAppleRevocation(ctx context.Context, r AppleRevocation) error
	// DeleteAppleRevocation işi kaldırır (iptal edildi ya da vazgeçildi).
	DeleteAppleRevocation(ctx context.Context, id ID) error
}
