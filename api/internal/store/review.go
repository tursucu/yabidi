package store

import (
	"context"
	"time"
)

// İnceleme hesabı girişlerinin denetim kaydı (docs/launch/app-review.md §4).
// Her doğrulama denemesi (başarılı, yanlış kod) ve kilit ile kilit açma bir
// satırdır; sınırlar (15 dakikada 5 yanlış kod, günde 20 yanlışta kilit,
// günde en çok 50 başarılı giriş) bu satırlardan sayılır ve sunucu yeniden
// başlasa da sürer. Satırlar kullanıcı verisi değildir: hesap silinince
// kalır, 400 gün sonra TTL ile silinir. Tam adres ve kod hiçbir zaman yazılmaz.

// İnceleme girişi sonuçları.
const (
	ReviewLoginOK        = "ok"         // doğru kod, token verildi
	ReviewLoginWrongCode = "wrong_code" // yanlış ya da biçimsiz kod
	ReviewLoginLocked    = "locked"     // günlük yanlış kod sınırı: adres kilitlendi
	ReviewLoginUnlocked  = "unlock"     // kilit elle açıldı (cmd/review unlock)
	ReviewLoginSeeded    = "seeded"     // örnek veri yüklendi (UserID'ye)
)

// ReviewLoginTTL denetim satırlarının saklama süresi.
const ReviewLoginTTL = 400 * 24 * time.Hour

// ReviewLogin denetim satırı.
type ReviewLogin struct {
	ID ID        `bson:"_id"`
	At time.Time `bson:"at"`
	// Account adresin anahtarı (review.AccountKey); iki inceleme adresini ayırır.
	Account string `bson:"account"`
	// Email maskeli adres (r***@yabidi.com).
	Email      string `bson:"email"`
	UserID     *ID    `bson:"userId,omitempty"`
	Result     string `bson:"result"`
	IP         string `bson:"ip,omitempty"`
	UserAgent  string `bson:"userAgent,omitempty"`
	AppVersion string `bson:"appVersion,omitempty"`
	RequestID  string `bson:"requestId,omitempty"`
	// Detail kısa açıklama (ör. yüklenen veri seti); kod ya da tam adres olmaz.
	Detail string `bson:"detail,omitempty"`
}

// ReviewLogins inceleme girişlerinin denetim deposu.
type ReviewLogins interface {
	AddReviewLogin(ctx context.Context, r ReviewLogin) error
	// ReviewLoginsSince adresin since'ten (dahil) sonraki satırları, eskiden yeniye.
	ReviewLoginsSince(ctx context.Context, account string, since time.Time) ([]ReviewLogin, error)
	// LatestReviewLogin adresin verilen sonuçtaki en yeni satırı; yoksa ErrNotFound.
	LatestReviewLogin(ctx context.Context, account, result string) (ReviewLogin, error)
	// LastSessionAt kullanıcının en son açılan oturumunun zamanıdır (giriş ya da
	// token yenileme; uygulama açıkken 15 dakikada bir); oturum yoksa sıfır zaman.
	// İnceleme hesabının örnek verisi yenilenmeden önce hesabın boşta olduğu bununla anlaşılır.
	LastSessionAt(ctx context.Context, userID ID) (time.Time, error)
}
