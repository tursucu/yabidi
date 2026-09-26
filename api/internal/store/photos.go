package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Profil fotoğrafı (docs/decisions/auth-and-notifications.md §1). Fotoğraf
// bizim veritabanımızda durur (userPhotos, _id = kullanıcı); uygulama
// Google'dan resim yüklemez. Resim her zaman sunucunun yeniden kodladığı
// kare JPEG'dir (internal/photo): EXIF ve konum bilgisi taşımaz.
//
// Kaynak: PhotoSourceGoogle girişte Google'dan indirilen fotoğraftır;
// PhotoSourceUser kullanıcının seçimidir (yüklediği fotoğraf ya da
// fotoğrafı kaldırması). Kullanıcı seçimini yaptıktan sonra Google'ın
// fotoğrafı bir daha yazılmaz.

// Fotoğraf kaynakları.
const (
	PhotoSourceGoogle = "google"
	PhotoSourceUser   = "user"
)

// Photo kullanıcının fotoğraf kaydıdır. Kullanıcı fotoğrafı kaldırınca kayıt
// resimsiz kalır (Version boş, Source user): karar saklanır.
type Photo struct {
	UserID      ID     `bson:"_id"`
	Data        []byte `bson:"data,omitempty"`
	ContentType string `bson:"contentType,omitempty"`
	// Version resmin içerik özetidir (PhotoVersion); resim yoksa boş.
	Version string `bson:"version,omitempty"`
	Source  string `bson:"source"`
	// SourceKey Google'daki resim adresinin özetidir; adres değişmediyse
	// girişte resim yeniden indirilmez. Adresin kendisi saklanmaz.
	SourceKey string    `bson:"sourceKey,omitempty"`
	UpdatedAt time.Time `bson:"updatedAt"`
}

// HasImage kayıtta resim varsa true.
func (p Photo) HasImage() bool { return p.Version != "" }

// PhotoVersion resmin sürümüdür: SHA-256 özetinin ilk 16 hex karakteri.
// Aynı resim aynı sürümü verir; uygulama sürüm değişince yeniden indirir.
func PhotoVersion(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

// PhotoSourceKey kaynak adresin özetidir (Photo.SourceKey).
func PhotoSourceKey(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:8])
}

// Photos profil fotoğrafı deposu. Her yöntem userID ile süzer.
type Photos interface {
	// Photo kullanıcının fotoğraf kaydıdır; withData false ise resim baytları
	// okunmaz (sürüm ve kaynak yeter). Kayıt yoksa ErrNotFound.
	Photo(ctx context.Context, userID ID, withData bool) (Photo, error)
	// PutPhoto resmi yazar (Version verilmezse PhotoVersion ile hesaplanır).
	// Kaynak PhotoSourceGoogle ise yalnızca kullanıcı seçimini yapmadıysa
	// (kayıt yok ya da kaynağı google) yazar; yapmışsa hiçbir şey yazmaz ve
	// false döner. Kaynak user her zaman yazar.
	PutPhoto(ctx context.Context, p Photo) (bool, error)
	// RemovePhoto resmi siler ve kararı saklar (kaynak user, resimsiz);
	// Google'ın fotoğrafı bir daha yazılmaz. Kayıt yoksa da karar yazılır.
	RemovePhoto(ctx context.Context, userID ID, now time.Time) error
}
