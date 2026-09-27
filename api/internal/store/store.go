// Package store kalıcı veri modellerini ve depo arayüzlerini tanımlar.
//
// Kural: kullanıcı verisine dokunan her yöntem ilk argüman olarak userID alır
// ve bunu her filtreye ekler. userID almadan kullanıcı verisi okuyan bir yol
// yoktur. İstisnalar kimlik doğrulama ilkelleridir: UpsertUser (sağlayıcı +
// sub ile kimliği bulur), SessionByTokenHash (yenileme token'ının özetiyle
// oturumu bulur), WidgetTokenByHash (widget token'ının özetiyle kaydı bulur)
// ve doğrulama kodları (amaç + hedefle bulunur, bkz. Codes).
// Ayrıca RegisterDevice aynı token'ı başka kullanıcıdan siler,
// ReminderUserIDs zamanlayıcı için yalnızca kimlikleri sayfalar ve
// PurgeDocumentBlocks saklama süresi dolan belge metinlerini zamana göre bütün
// kullanıcılarda yer tutucuyla değiştirir (hiçbir şey okumaz, döndürmez).
package store

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var (
	// ErrNotFound kayıt yok ya da bu kullanıcıya ait değil. İkisi ayırt edilmez.
	ErrNotFound = errors.New("store: kayıt bulunamadı")
	// ErrBusy konuşmada başka bir istek sürüyor.
	ErrBusy = errors.New("store: konuşma meşgul")
	// ErrTaken e-posta adresi başka bir e-posta hesabının giriş adresi.
	ErrTaken = errors.New("store: adres başka hesapta")
)

// ID Mongo ObjectID'sidir; bellek deposu da aynısını kullanır.
type ID = bson.ObjectID

// NewID yeni kimlik üretir.
func NewID() ID { return bson.NewObjectID() }

// ParseID hex metni çözer; geçersizse ErrNotFound döner (varlık sızdırmamak için).
func ParseID(s string) (ID, error) {
	id, err := bson.ObjectIDFromHex(s)
	if err != nil {
		return ID{}, ErrNotFound
	}
	return id, nil
}

// Kimlik sağlayıcıları.
const (
	ProviderApple  = "apple"
	ProviderGoogle = "google"
	// ProviderEmail e-postayla kodlu giriştir; sub küçük harfe çevrilmiş adrestir.
	ProviderEmail = "email"
	ProviderDev   = "dev"
)

// User sağlayıcı + sub ile anahtarlanır. E-postaya göre otomatik hesap
// birleştirme yoktur: aynı adresle Google'dan ve e-postadan giren iki ayrı
// kullanıcıdır.
//
// Ad (docs/decisions/auth-and-notifications.md §1): GivenName ve FamilyName
// Apple'dan (yalnızca ilk yetkilendirmede) ya da Google'dan gelir;
// DisplayName ikisinin birleşimidir ("Ayşe Yılmaz"). Eski kayıtlarda yalnızca
// DisplayName olabilir (bkz. NameParts). NameSetByUser: kullanıcı adını
// uygulamada değiştirdi; girişler adı bir daha yazmaz. EmailSetByUser: Apple
// ya da Google kullanıcısı iletişim adresini kodla doğrulayıp değiştirdi;
// girişteki adres bir daha yazılmaz.
//
// Telefon doğrulaması v1'den kaldırıldı (26 Eylül 2026): eski belgelerde kalan
// phone, phoneVerified ve phoneVerifiedAt alanları okunmaz.
//
// ReviewAccount: App Review inceleme hesabı (docs/launch/app-review.md §4).
// İzin listesindeki (REVIEW_ACCOUNTS) bir adresle sabit kodla girişte true
// olur; aynı adresle normal kodlu girişte (adres listeden çıkarılınca) false
// olur. İnceleme hesapları Premium sayılır (docs/decisions/launch-v1.md §10).
type User struct {
	ID             ID        `bson:"_id"`
	Provider       string    `bson:"provider"`
	ProviderSub    string    `bson:"providerSub"`
	Email          string    `bson:"email,omitempty"`
	EmailVerified  bool      `bson:"emailVerified,omitempty"`
	EmailSetByUser bool      `bson:"emailSetByUser,omitempty"`
	DisplayName    string    `bson:"displayName,omitempty"`
	GivenName      string    `bson:"givenName,omitempty"`
	FamilyName     string    `bson:"familyName,omitempty"`
	NameSetByUser  bool      `bson:"nameSetByUser,omitempty"`
	ReviewAccount  bool      `bson:"reviewAccount,omitempty"`
	CreatedAt      time.Time `bson:"createdAt"`
	UpdatedAt      time.Time `bson:"updatedAt"`
	LastLoginAt    time.Time `bson:"lastLoginAt"`
}

// Profile girişte gelen isteğe bağlı bilgiler; kurallar ApplyProfile'dadır.
// Boş alanlar yazılmaz. Adlar yalnızca kayıtta boşsa ve kullanıcı adını
// uygulamada değiştirmediyse yazılır (Apple adı yalnızca ilk yetkilendirmede
// verir). DisplayName yalnızca ad parçaları bilinmiyorsa kullanılır (tam ad).
// EmailVerified yalnızca Email doluyken, onunla birlikte yazılır; kullanıcı
// iletişim adresini kendisi seçtiyse girişteki adres yazılmaz.
type Profile struct {
	Email         string
	EmailVerified bool
	GivenName     string
	FamilyName    string
	DisplayName   string
	// ReviewAccount nil ise dokunulmaz; değilse User.ReviewAccount'a yazılır
	// (e-postayla girişte: izin listesindeki adres true, diğerleri false).
	ReviewAccount *bool
}

// Session bir yenileme token'ıdır. Her yenilemede yeni kayıt açılır; aynı
// FamilyID'yi taşır. Döndürülmüş (RotatedAt dolu) token tekrar gelirse tüm
// aile iptal edilir.
type Session struct {
	ID        ID         `bson:"_id"`
	UserID    ID         `bson:"userId"`
	FamilyID  ID         `bson:"familyId"`
	TokenHash string     `bson:"tokenHash"`
	CreatedAt time.Time  `bson:"createdAt"`
	ExpiresAt time.Time  `bson:"expiresAt"`
	RotatedAt *time.Time `bson:"rotatedAt,omitempty"`
	RevokedAt *time.Time `bson:"revokedAt,omitempty"`
	UserAgent string     `bson:"userAgent,omitempty"`
}

// Conversation sohbet başlığıdır. Seq mesaj sırası sayacıdır.
type Conversation struct {
	ID             ID         `bson:"_id"`
	UserID         ID         `bson:"userId"`
	Title          string     `bson:"title,omitempty"`
	CreatedAt      time.Time  `bson:"createdAt"`
	UpdatedAt      time.Time  `bson:"updatedAt"`
	Seq            int64      `bson:"seq"`
	MessageCount   int64      `bson:"messageCount"`
	UserTurns      int64      `bson:"userTurns"`
	ExtractedTurns int64      `bson:"extractedTurns"`
	LockedUntil    *time.Time `bson:"lockedUntil,omitempty"`
}

// Mesaj rolleri.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Blok türleri (Anthropic içerik bloklarıyla aynı adlar).
const (
	BlockText             = "text"
	BlockThinking         = "thinking"
	BlockRedactedThinking = "redacted_thinking"
	BlockToolUse          = "tool_use"
	BlockToolResult       = "tool_result"
)

// Kullanıcı metin bloğunun kaynağı.
const (
	OriginMessage  = "message"  // kullanıcının yazdığı metin
	OriginEvents   = "events"   // uygulama olayları (kart onayı, vazgeçme, geri alma)
	OriginDocument = "document" // ekin (fiş, ekstre) telefonda okunup maskelenmiş metni
)

// DocumentTextTTL ek belgenin metninin (OriginDocument,
// internal/chat/attachments.go) saklanma süresi: mesajdan bu kadar sonra
// PurgeDocumentBlocks metni PurgedDocumentText yapar, bloğu Purged işaretler.
// Blok silinmez: yalnızca belge taşıyan kullanıcı turu boş kalmaz (Anthropic
// API boş içeriği reddeder) ve model geçmişte belgenin silindiğini görür.
const DocumentTextTTL = 24 * time.Hour

// PurgedDocumentText silinen belge metninin yerine yazılan sabit not. İki
// istem de (internal/chat/prompt_tr.go, prompt_en.go) bu notu anar.
const PurgedDocumentText = "[Belge metni 24 saat sonra silindi. / Document text deleted after 24 hours.]"

// Block SDK'dan bağımsız içerik bloğudur. Ham JSON alanları (Input,
// Content, AutoResult) metin olarak saklanır; böylece tutarlar hiçbir zaman
// BSON double'a dönüşmez.
type Block struct {
	Type   string `bson:"type"`
	Text   string `bson:"text,omitempty"`
	Origin string `bson:"origin,omitempty"`
	// Purged belge bloğunun metni saklama süresi dolunca silindi; Text artık
	// PurgedDocumentText'tir.
	Purged bool `bson:"purged,omitempty"`

	// tool_use
	ID          string `bson:"id,omitempty"`
	Name        string `bson:"name,omitempty"`
	Input       string `bson:"input,omitempty"`
	ToolKind    string `bson:"toolKind,omitempty"`
	ClientInput string `bson:"clientInput,omitempty"` // istemciye giden kanonik girdi (kartı yeniden çizmek için)
	AutoResult  string `bson:"autoResult,omitempty"`
	AutoIsError bool   `bson:"autoIsError,omitempty"`

	// tool_result
	ToolUseID string `bson:"toolUseId,omitempty"`
	Content   string `bson:"content,omitempty"`
	IsError   bool   `bson:"isError,omitempty"`

	// thinking / redacted_thinking (aynen geri gönderilir)
	Thinking  string `bson:"thinking,omitempty"`
	Signature string `bson:"signature,omitempty"`
	Data      string `bson:"data,omitempty"`
}

// Usage model kullanım sayaçları.
type Usage struct {
	Input      int64 `bson:"input"`
	Output     int64 `bson:"output"`
	CacheRead  int64 `bson:"cacheRead"`
	CacheWrite int64 `bson:"cacheWrite"`
}

// Message sohbetteki tek tur. Visible false ise (yalnızca araç sonucu
// taşıyan kullanıcı turu gibi) geçmiş listesinde gösterilmez.
type Message struct {
	ID             ID        `bson:"_id"`
	UserID         ID        `bson:"userId"`
	ConversationID ID        `bson:"conversationId"`
	Seq            int64     `bson:"seq"`
	Role           string    `bson:"role"`
	Blocks         []Block   `bson:"blocks"`
	Visible        bool      `bson:"visible"`
	StopReason     string    `bson:"stopReason,omitempty"`
	Model          string    `bson:"model,omitempty"`
	Usage          *Usage    `bson:"usage,omitempty"`
	Appendix       string    `bson:"appendix,omitempty"`
	CreatedAt      time.Time `bson:"createdAt"`
}

// HasUserText kullanıcının yazdığı metin bloğu varsa true.
func (m Message) HasUserText() bool {
	if m.Role != RoleUser {
		return false
	}
	for _, b := range m.Blocks {
		if b.Type == BlockText && b.Origin == OriginMessage && strings.TrimSpace(b.Text) != "" {
			return true
		}
	}
	return false
}

// MemoryItem kullanıcı hakkında kısa bir bilgidir ("Yaz tatili için biriktiriyor").
type MemoryItem struct {
	ID             ID        `bson:"_id"`
	UserID         ID        `bson:"userId"`
	Text           string    `bson:"text"`
	Hash           string    `bson:"hash"`
	ConversationID *ID       `bson:"conversationId,omitempty"`
	CreatedAt      time.Time `bson:"createdAt"`
	UpdatedAt      time.Time `bson:"updatedAt"`
}

// MaxMemoryItems kullanıcı başına en çok bilgi.
const MaxMemoryItems = 15

// Identity kimlik doğrulama ilkeleri.
type Identity interface {
	// UpsertUser sağlayıcı + sub ile kullanıcıyı bulur ya da açar; girişte
	// gelen bilgiler ApplyProfile kurallarıyla yazılır.
	UpsertUser(ctx context.Context, provider, sub string, p Profile, now time.Time) (User, error)
	GetUser(ctx context.Context, userID ID) (User, error)
	// SetUserName kullanıcının uygulamada yazdığı adı saklar (temizlenmiş,
	// CleanName) ve NameSetByUser'ı işaretler: girişler adı bir daha
	// değiştirmez. Selamlama adı ayrıca yazılmışsa (financeProfiles.userName)
	// silinir; selamlama yeniden adı izler (FinanceProfilePatch.Resolve).
	SetUserName(ctx context.Context, userID ID, given, family string, now time.Time) (User, error)
	// SetUserEmail kodla doğrulanmış yeni adresi yazar (emailVerified true).
	// E-posta kullanıcısında adres giriş kimliğidir: sub da değişir; adres
	// başka bir e-posta hesabının girişiyse ErrTaken döner. Apple ve Google
	// kullanıcısında yalnızca iletişim adresidir (EmailSetByUser); giriş değişmez.
	SetUserEmail(ctx context.Context, userID ID, email string, now time.Time) (User, error)
	CreateSession(ctx context.Context, s Session) error
	// SessionByTokenHash yenileme akışının giriş noktasıdır; sonraki her
	// işlem dönen oturumun UserID'siyle yapılır.
	SessionByTokenHash(ctx context.Context, tokenHash string) (Session, error)
	// MarkSessionRotated oturumu yalnızca döndürülmemiş ve iptal edilmemişse
	// işaretler; başka bir istek önce davrandıysa false döner.
	MarkSessionRotated(ctx context.Context, userID, sessionID ID, now time.Time) (bool, error)
	// RevokeSessionFamily ailenin oturumlarını iptal eder ve widget token'larını siler.
	RevokeSessionFamily(ctx context.Context, userID, familyID ID, now time.Time) error
	// SessionActive erişim token'ındaki oturum iptal edilmemiş ve süresi
	// dolmamışsa true.
	SessionActive(ctx context.Context, userID, sessionID ID, now time.Time) (bool, error)
	WidgetTokens
}

// Chats sohbet ve mesaj deposu.
type Chats interface {
	CreateConversation(ctx context.Context, userID ID, title string, now time.Time) (Conversation, error)
	GetConversation(ctx context.Context, userID, convID ID) (Conversation, error)
	// ListConversations en son güncellenenden eskiye sıralar.
	ListConversations(ctx context.Context, userID ID, limit int, cursor string) ([]Conversation, string, error)
	// LockConversation kısa süreli kiralık kilit alır; doluysa ErrBusy.
	LockConversation(ctx context.Context, userID, convID ID, until, now time.Time) error
	UnlockConversation(ctx context.Context, userID, convID ID) error
	// AppendMessages sıra numarası atar ve mesajları ekler.
	AppendMessages(ctx context.Context, userID, convID ID, msgs []Message, now time.Time) ([]Message, error)
	// RecentMessages son limit mesajı eskiden yeniye döndürür.
	RecentMessages(ctx context.Context, userID, convID ID, limit int) ([]Message, error)
	// ListVisibleMessages görünür mesajları yeniden eskiye sayfalar.
	ListVisibleMessages(ctx context.Context, userID, convID ID, limit int, cursor string) ([]Message, string, error)
	// UserTexts kullanıcının yazdığı metinleri eskiden yeniye döndürür (hafıza için).
	UserTexts(ctx context.Context, userID, convID ID, limit int) ([]string, error)
	MarkExtracted(ctx context.Context, userID, convID ID, turns int64) error
	// DeleteAllConversations kullanıcının tüm sohbetlerini ve mesajlarını siler.
	DeleteAllConversations(ctx context.Context, userID ID) (int64, error)
	// PurgeDocumentBlocks before'dan önce yazılmış mesajlardaki silinmemiş
	// belge bloklarının (OriginDocument) metnini PurgedDocumentText yapar ve
	// blokları Purged işaretler; başka bloklara, alanlara ve sohbet kaydına
	// dokunmaz. userID almaz: zamanlayıcı içindir, zamana göre bütün
	// kullanıcılarda çalışır. Tekrar çağrılabilir; değişen mesaj sayısını döndürür.
	PurgeDocumentBlocks(ctx context.Context, before time.Time) (int, error)
}

// Memory hafıza deposu.
type Memory interface {
	ListMemory(ctx context.Context, userID ID) ([]MemoryItem, error)
	// ReplaceMemory listeyi verilenle eşitler; değişiklik olduysa true.
	ReplaceMemory(ctx context.Context, userID ID, texts []string, convID *ID, now time.Time) (bool, error)
	// DeleteMemoryItem siler ve aynı bilginin yeniden çıkarılmaması için
	// yalnızca özetini (metni değil) mezar taşı olarak saklar.
	DeleteMemoryItem(ctx context.Context, userID, itemID ID, now time.Time) (bool, error)
	DeleteAllMemory(ctx context.Context, userID ID, now time.Time) (int64, error)
	MemoryTombstones(ctx context.Context, userID ID) (map[string]bool, error)
}

// Store tüm depo arayüzü.
type Store interface {
	Identity
	Photos
	Codes
	Chats
	Memory
	Assistant
	Finance
	FinanceOps
	Devices
	Reminders
	Jobs
	ReviewLogins
	AppleTokens
	Billing
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}

// NormalizeFact karşılaştırma için metni sadeleştirir.
func NormalizeFact(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if unicode.IsPunct(r) {
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// FactHash bilginin normalleştirilmiş SHA-256 özetidir.
func FactHash(s string) string {
	sum := sha256.Sum256([]byte(NormalizeFact(s)))
	return hex.EncodeToString(sum[:])
}

// Sayfalama imleçleri opaktır.

// EncodeConvCursor sohbet listesi imleci.
func EncodeConvCursor(updatedAt time.Time, id ID) string {
	raw := fmt.Sprintf("%d:%s", updatedAt.UnixNano(), id.Hex())
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeConvCursor sohbet listesi imlecini çözer.
func DecodeConvCursor(c string) (time.Time, ID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return time.Time{}, ID{}, errors.New("geçersiz imleç")
	}
	nanos, hexID, ok := strings.Cut(string(raw), ":")
	if !ok {
		return time.Time{}, ID{}, errors.New("geçersiz imleç")
	}
	n, err := strconv.ParseInt(nanos, 10, 64)
	if err != nil {
		return time.Time{}, ID{}, errors.New("geçersiz imleç")
	}
	id, err := bson.ObjectIDFromHex(hexID)
	if err != nil {
		return time.Time{}, ID{}, errors.New("geçersiz imleç")
	}
	return time.Unix(0, n).UTC(), id, nil
}

// EncodeSeqCursor mesaj listesi imleci.
func EncodeSeqCursor(seq int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(seq, 10)))
}

// DecodeSeqCursor mesaj listesi imlecini çözer.
func DecodeSeqCursor(c string) (int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return 0, errors.New("geçersiz imleç")
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New("geçersiz imleç")
	}
	return n, nil
}

// ClampLimit sayfa boyutunu sınırlar.
func ClampLimit(n, def, max int) int {
	if n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// Title konuşma başlığını ilk mesajdan üretir (en çok 60 karakter).
func Title(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	r := []rune(text)
	if len(r) > 60 {
		return strings.TrimSpace(string(r[:59])) + "…"
	}
	return text
}

// ReplacePlan hafıza listesini eşitlemek için silinecek ve eklenecekler.
type ReplacePlan struct {
	Remove []ID
	Add    []string
}

// PlanReplace mevcut listeyi istenen listeye eşitler; toplam en çok max olur.
// Aynı bilgi (normalleştirilmiş özeti aynı) iki kez eklenmez.
func PlanReplace(existing []MemoryItem, texts []string, max int) ReplacePlan {
	want := map[string]string{}
	var order []string
	for _, t := range texts {
		h := FactHash(t)
		if _, ok := want[h]; ok {
			continue
		}
		want[h] = t
		order = append(order, h)
	}
	have := map[string]bool{}
	var p ReplacePlan
	for _, it := range existing {
		if _, ok := want[it.Hash]; ok && !have[it.Hash] {
			have[it.Hash] = true
			continue
		}
		p.Remove = append(p.Remove, it.ID)
	}
	kept := len(have)
	for _, h := range order {
		if have[h] {
			continue
		}
		if kept+len(p.Add) >= max {
			break
		}
		p.Add = append(p.Add, want[h])
	}
	return p
}
