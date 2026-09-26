package store

import (
	"context"
	"time"
)

// ReminderData zamanlayıcının bir kullanıcı için okuduğu veridir: profil
// (bildirim tercihleri, saat dilimi, selamlama adı; FinanceState'teki gibi
// çözülür), hesaplar, bütçeler, tekrarlayanlar ve yalnızca [from, to)
// aralığındaki hareketler. Listeler eklenme sırasındadır.
type ReminderData struct {
	Profile      FinanceProfile
	Accounts     []Account
	Budgets      []Budget
	Recurring    []RecurringPayment
	Transactions []Transaction
}

// SentReminderTTL gönderilmiş hatırlatma kaydının saklanma süresi. Anahtarlar
// tarih taşır (payment:<id>:2026-10-12:d3, budget:food:2026-10:80); bu süreden
// sonra aynı anahtar bir daha üretilmez.
const SentReminderTTL = 90 * 24 * time.Hour

// Reminders otomatik hatırlatmaların deposu (sentReminders koleksiyonu).
type Reminders interface {
	// ReminderUserIDs kullanıcı kimliklerini artan sırayla sayfalar; after
	// sıfırsa baştan başlar. Yalnızca zamanlayıcı çağırır; kullanıcı verisi okumaz.
	ReminderUserIDs(ctx context.Context, after ID, limit int) ([]ID, error)
	// ReminderData kullanıcının hatırlatma verisini döndürür; hareketler [from, to) ile sınırlıdır.
	ReminderData(ctx context.Context, userID ID, from, to time.Time) (ReminderData, error)
	// ClaimReminder (userId, key) kaydını açar; zaten varsa false döner
	// (hatırlatma gitmiş). Aynı hatırlatma böylece bir kez gider.
	ClaimReminder(ctx context.Context, userID ID, key string, now time.Time) (bool, error)
	// ReleaseReminder kaydı siler: bildirim yazılamadıysa sonraki tur yeniden dener.
	ReleaseReminder(ctx context.Context, userID ID, key string) error
}
