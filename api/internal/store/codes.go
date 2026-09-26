package store

import (
	"context"
	"time"
)

// Doğrulama kodu amaçları.
const (
	// CodeEmail e-postayla giriş kodu; hedef küçük harfli adrestir.
	CodeEmail = "email"
	// CodeEmailChange oturumdaki kullanıcının yeni e-posta adresini doğrulama
	// kodudur (auth.StartEmailChange). Hedef küçük harfli yeni adres; kod
	// isteyen kullanıcıya bağlıdır, başka hesapta geçmez.
	CodeEmailChange = "emailChange"
	// CodePhone kullanıcıya bağlı kod amacıdır (hedef E.164 numara). Telefon
	// doğrulaması v1'den kaldırıldı (26 Eylül 2026); API bu amacı kullanmaz.
	// Kullanıcıya bağlı kodlar ve amaç ayrımı depo testlerinde bununla denenir.
	CodePhone = "phone"
)

// VerificationCode tek kullanımlık doğrulama kodudur (docs/decisions/auth-and-notifications.md).
//
// Amaç + hedef başına tek kayıt vardır; yeni kod eskisinin yerine geçer ve
// deneme sayısını sıfırlar. Kod düz saklanmaz: CodeHash sunucu sırrından
// türetilen anahtarla HMAC-SHA256'dır. CodeHash kaydın sürümü gibi de
// kullanılır: her yeni kod yeni özet getirir, eşzamanlı yazmalar bununla ayrılır.
//
// Sends saatlik sınır için pencere içindeki gönderim anlarıdır. Kayıt, kod
// geçtikten sonra da pencere boyunca durur (PurgeAt, TTL); böylece bekleme
// süresi ve saatlik sınır kodun süresi dolunca sıfırlanmaz.
type VerificationCode struct {
	ID        ID          `bson:"_id"`
	Purpose   string      `bson:"purpose"`
	Target    string      `bson:"target"`
	UserID    *ID         `bson:"userId,omitempty"`
	CodeHash  string      `bson:"codeHash"`
	Attempts  int         `bson:"attempts"`
	SentAt    time.Time   `bson:"sentAt"`
	Sends     []time.Time `bson:"sends"`
	ExpiresAt time.Time   `bson:"expiresAt"`
	PurgeAt   time.Time   `bson:"purgeAt"`
}

// Codes doğrulama kodu deposu. Kodlar kullanıcı verisi değil, kimlik doğrulama
// ilkelidir: amaç + hedefle bulunur ve yalnızca otp paketinden çağrılır.
// Kullanıcıya bağlı kodlar (e-posta değişikliği, eski telefon kodları) UserID
// taşır; DeleteUserData onları da siler.
type Codes interface {
	// VerificationCode amaç ve hedefin kaydını döndürür; yoksa ErrNotFound.
	VerificationCode(ctx context.Context, purpose, target string) (VerificationCode, error)
	// SaveVerificationCode prev nil ise kaydı yalnızca hedefte kayıt yoksa ekler;
	// değilse kayıt hâlâ prev ise (aynı _id ve codeHash) yerine yazar (_id korunur).
	// Başka bir istek önce davrandıysa false döner.
	SaveVerificationCode(ctx context.Context, c VerificationCode, prev *VerificationCode) (bool, error)
	// AddCodeAttempt kayıt hâlâ c ise ve deneme sayısı max'tan azsa sayıyı bir
	// artırır ve yeni sayıyı döndürür; değilse false.
	AddCodeAttempt(ctx context.Context, c VerificationCode, max int) (int, bool, error)
	// DeleteVerificationCode kayıt hâlâ c ise siler; silindiyse true. Başarılı
	// doğrulama kodu böyle tüketir: aynı kod iki kez kullanılamaz.
	DeleteVerificationCode(ctx context.Context, c VerificationCode) (bool, error)
}
