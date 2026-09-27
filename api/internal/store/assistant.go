package store

import (
	"context"
	"time"
)

// Asistanın yapay zeka ayarları ve sohbet bildirimleri (docs/decisions/launch-v1.md §8–10).
//
// AssistantSettings kullanıcı başına tek kayıttır (Mongo'da assistantSettings,
// _id = kullanıcı):
//   - yapay zeka veri paylaşımı onayı: kabul edilen onay metninin sürümü ve anı.
//     Onay yoksa sohbet ve hafıza çıkarımı çalışmaz (App Store 5.1.2(i));
//     kullanıcı istediği an geri çeker, geri çekme anı saklanır.
//   - kurulumdaki örnek mesaj: ilk çalıştırma çipiyle gönderilen tek mesaj
//     ücretsiz kotadan düşmez; kullanıldığı an saklanır, ikinci kez muaf olmaz.
//
// ChatReport kullanıcının bir asistan cevabını bildirmesidir (App Store 1.2 ve
// 4.7.1). Bildirimler chatReports koleksiyonunda inceleme kuyruğu olarak durur;
// bildirilen cevabın metni sunucunun kendi kaydından kopyalanır.

// AssistantSettings kullanıcının asistan ayarları. Kayıt yoksa sıfır değer.
type AssistantSettings struct {
	UserID ID `bson:"_id"`
	// ConsentVersion kabul edilen onay metninin sürümü; boşsa onay yok.
	ConsentVersion string     `bson:"consentVersion,omitempty"`
	ConsentAt      *time.Time `bson:"consentAt,omitempty"`
	// ConsentWithdrawnAt onayın son geri çekildiği an.
	ConsentWithdrawnAt *time.Time `bson:"consentWithdrawnAt,omitempty"`
	// IntroUsedAt kurulumdaki örnek mesajın (kotadan düşmeyen) gönderildiği an.
	IntroUsedAt *time.Time `bson:"introUsedAt,omitempty"`
	UpdatedAt   time.Time  `bson:"updatedAt"`
}

// HasConsent onay kayıtlıysa true (sürüm denetimi çağırandadır).
func (a AssistantSettings) HasConsent() bool { return a.ConsentVersion != "" && a.ConsentAt != nil }

// Bildirim durumları.
const (
	ReportOpen     = "open"
	ReportReviewed = "reviewed"
)

// ChatReport bir asistan cevabının bildirimi.
type ChatReport struct {
	ID             ID     `bson:"_id"`
	UserID         ID     `bson:"userId"`
	ConversationID *ID    `bson:"conversationId,omitempty"`
	MessageID      *ID    `bson:"messageId,omitempty"`
	Reason         string `bson:"reason"`
	Note           string `bson:"note,omitempty"`
	// Text bildirilen cevabın metni (sunucudaki kayıttan; inceleme için).
	Text       string    `bson:"text,omitempty"`
	Locale     string    `bson:"locale,omitempty"`
	AppVersion string    `bson:"appVersion,omitempty"`
	Status     string    `bson:"status"`
	CreatedAt  time.Time `bson:"createdAt"`
}

// Assistant asistan ayarları ve bildirim deposu. Her yöntem userID ile süzer.
type Assistant interface {
	// AssistantSettings kullanıcının ayarları; kayıt yoksa sıfır değer (hata değil).
	AssistantSettings(ctx context.Context, userID ID) (AssistantSettings, error)
	// SetAIConsent onayı sürüm ve anla yazar (önceki onayın yerine).
	SetAIConsent(ctx context.Context, userID ID, version string, now time.Time) (AssistantSettings, error)
	// WithdrawAIConsent onayı siler ve geri çekme anını yazar; onay yoksa da hata vermez.
	WithdrawAIConsent(ctx context.Context, userID ID, now time.Time) (AssistantSettings, error)
	// ClaimAIIntro kurulumdaki örnek mesajı kullanır: ilk çağrıda true, sonra hep false.
	ClaimAIIntro(ctx context.Context, userID ID, now time.Time) (bool, error)
	// CreateChatReport bildirimi kaydeder (ID boşsa atanır, durum boşsa open).
	CreateChatReport(ctx context.Context, r ChatReport) (ChatReport, error)
	// ChatReports kullanıcının bildirimleri, en yeniden eskiye (testler ve inceleme).
	ChatReports(ctx context.Context, userID ID) ([]ChatReport, error)
}
