package store

import (
	"context"
	"time"
)

// Zamanlı işlerin (internal/jobs) ve sohbet kotasının (internal/chat) depo
// yöntemleri. Her yöntem tek belgeye koşullu ve atomik yazar, tekrar
// çağrılabilir; belgenin başka alanlarına (işlem katmanının tabanları, hedef
// eklemeleri) dokunmaz. Tam belge yazmak yerine hedefli güncelleme kullanılır:
// aynı anda bir işlem mutasyonu çalışsa da ikisi birbirinin yazdığını silmez.

// MaxNetWorthSnapshots profilde tutulan en çok ay sonu net değer kaydıdır
// (calc.NetWorthSnapshotLimit ve Mongo şema doğrulayıcısıyla aynı).
const MaxNetWorthSnapshots = 120

// RecurringRebase tekrarlayan ödemenin yeni sonraki tarih tabanıdır (işlem
// katmanının nextDateBase ve reflected alanları, finance_ops.go). Ödenmeden
// tarihi geçen seri böyle ileri alınır.
type RecurringRebase struct {
	// ID serinin kimliği.
	ID string
	// ExpectNextDate ve ExpectBase okunan hâldir: belge hâlâ böyleyse yazılır.
	// ExpectBase nil ise belgede taban olmamalıdır (eski kayıt).
	ExpectNextDate time.Time
	ExpectBase     *time.Time
	// NextDate yeni taban ve sonraki tarih (ikisi aynı yazılır).
	NextDate time.Time
	// Reflected seriyle eşleşen bütün hareketlerin kimlikleri: tabana yansımış
	// sayılırlar, tarihi bir daha ilerletmezler.
	Reflected []string
}

// Jobs zamanlı işlerin ve sohbet kotasının depo yöntemleridir.
type Jobs interface {
	// IncrementAIMessages bir kullanıcı mesajını month (YYYY-MM, kullanıcının
	// saat dilimi) sayacına ekler. Sayaç başka aya aitse (ya da ayı yazılmamışsa)
	// 1'den başlar. Bu ayın sayacı limit'e ulaştıysa yazmaz ve ok false döner;
	// limit ≤ 0 ise hiç yazmaz. used yazmadan sonraki ya da sınırdaki değerdir.
	IncrementAIMessages(ctx context.Context, userID ID, month string, limit int, now time.Time) (used int, ok bool, err error)
	// RefundAIMessage bir sayımı geri alır (model cevap veremedi): sayaç
	// month'a aitse ve sıfırdan büyükse bir azalır.
	RefundAIMessage(ctx context.Context, userID ID, month string, now time.Time) error
	// ResetAIMessages ay başı sıfırlamasıdır: sayaç sıfırdan büyük ve başka aya
	// aitse 0 olur, ayı month olur. Değiştiyse true.
	ResetAIMessages(ctx context.Context, userID ID, month string, now time.Time) (bool, error)
	// ResetGoalsSavedThisMonth ay başı sıfırlamasıdır: "bu ay biriktirilen"i
	// sıfır olmayan ve başka aya ait hedeflerde savedThisMonth 0, savedMonth
	// month olur. Başka aya ait: savedMonth month değil; savedMonth yoksa (eski
	// kayıt) son yazma monthStart'tan önce. Sıfırlanan hedef sayısını döndürür.
	ResetGoalsSavedThisMonth(ctx context.Context, userID ID, month string, monthStart, now time.Time) (int, error)
	// AddNetWorthSnapshot ayın kaydı yoksa ekler: liste aya göre sıralı kalır,
	// en yeni MaxNetWorthSnapshots kayıt tutulur. Profil yoksa açılır. Eklendiyse true.
	AddNetWorthSnapshot(ctx context.Context, userID ID, snap NetWorthSnapshot, now time.Time) (bool, error)
	// RebaseRecurring serinin sonraki tarih tabanını yazar (nextDateBase,
	// reflected ve nextDate). Belge okunduğu hâlden değiştiyse ya da yoksa
	// yazmaz ve false döner.
	RebaseRecurring(ctx context.Context, userID ID, r RecurringRebase, now time.Time) (bool, error)
}
