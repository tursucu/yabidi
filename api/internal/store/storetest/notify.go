package storetest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Giriş kodları, telefon, cihazlar ve hatırlatmalar.

func sampleDevice(token string) store.Device {
	return store.Device{Token: token, Platform: store.PlatformIOS, Environment: store.PushSandbox, Locale: "tr-TR"}
}

func sampleCode(purpose, target string, userID *store.ID) store.VerificationCode {
	return store.VerificationCode{
		Purpose: purpose, Target: target, UserID: userID, CodeHash: strings.Repeat("a", 64),
		SentAt: t0, Sends: []time.Time{t0}, ExpiresAt: t0.Add(10 * time.Minute), PurgeAt: t0.Add(time.Hour),
	}
}

func testCodes(t *testing.T, s store.Store) {
	ctx := context.Background()
	if _, err := s.VerificationCode(ctx, store.CodeEmail, "ayse@ornek.com"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan kod: %v", err)
	}
	first := sampleCode(store.CodeEmail, "ayse@ornek.com", nil)
	first.SentAt = time.Date(2026, 9, 26, 12, 0, 0, 123456789, istanbul)
	if ok, err := s.SaveVerificationCode(ctx, first, nil); !ok || err != nil {
		t.Fatalf("ilk kayıt: %v %v", ok, err)
	}
	if ok, _ := s.SaveVerificationCode(ctx, first, nil); ok {
		t.Fatal("aynı hedefe ikinci kayıt eklenmemeli")
	}
	// Aynı hedef başka amaçla ayrı kayıttır.
	if ok, err := s.SaveVerificationCode(ctx, sampleCode(store.CodePhone, "ayse@ornek.com", nil), nil); !ok || err != nil {
		t.Fatalf("başka amaç: %v %v", ok, err)
	}
	got, err := s.VerificationCode(ctx, store.CodeEmail, "ayse@ornek.com")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID.IsZero() || got.UserID != nil || got.Attempts != 0 || len(got.Sends) != 1 || !got.Sends[0].Equal(t0) {
		t.Fatalf("kayıt: %+v", got)
	}
	if want := first.SentAt.UTC().Truncate(time.Millisecond); !got.SentAt.Equal(want) || got.SentAt.Location() != time.UTC {
		t.Fatalf("zaman UTC milisaniye olmalı: %v", got.SentAt)
	}

	// Deneme: yalnızca kayıt aynıysa ve sınırın altındaysa artar.
	for i := 1; i <= 3; i++ {
		n, ok, err := s.AddCodeAttempt(ctx, got, 3)
		if err != nil || !ok || n != i {
			t.Fatalf("deneme %d: %d %v %v", i, n, ok, err)
		}
	}
	if _, ok, _ := s.AddCodeAttempt(ctx, got, 3); ok {
		t.Fatal("sınırda deneme artmamalı")
	}

	// Yeni kod: eski kayıtla (aynı _id ve codeHash) değiştirilir, deneme sıfırlanır.
	next := got
	next.CodeHash, next.Attempts = strings.Repeat("b", 64), 0
	next.Sends = append(next.Sends, t0.Add(time.Minute))
	if ok, err := s.SaveVerificationCode(ctx, next, &got); !ok || err != nil {
		t.Fatalf("değiştirme: %v %v", ok, err)
	}
	if ok, _ := s.SaveVerificationCode(ctx, next, &got); ok {
		t.Fatal("eskimiş kayıtla değiştirme reddedilmeli")
	}
	if _, ok, _ := s.AddCodeAttempt(ctx, got, 5); ok {
		t.Fatal("eski kodun denemesi yeni koda yazılmamalı")
	}
	if ok, _ := s.DeleteVerificationCode(ctx, got); ok {
		t.Fatal("eski kodla silme yeni kodu silmemeli")
	}
	cur, _ := s.VerificationCode(ctx, store.CodeEmail, "ayse@ornek.com")
	if cur.ID != got.ID || cur.CodeHash != next.CodeHash || cur.Attempts != 0 || len(cur.Sends) != 2 {
		t.Fatalf("yeni kod: %+v", cur)
	}
	if ok, err := s.DeleteVerificationCode(ctx, cur); !ok || err != nil {
		t.Fatalf("silme: %v %v", ok, err)
	}
	if ok, _ := s.DeleteVerificationCode(ctx, cur); ok {
		t.Fatal("kod ikinci kez silinmemeli")
	}
	if _, err := s.VerificationCode(ctx, store.CodeEmail, "ayse@ornek.com"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("silinen kod: %v", err)
	}
	if _, err := s.VerificationCode(ctx, store.CodePhone, "ayse@ornek.com"); err != nil {
		t.Fatalf("diğer amaç kalmalı: %v", err)
	}

	// Telefon kodu isteyen kullanıcıyı taşır.
	u := mustUser(t, s, "code-user")
	if ok, err := s.SaveVerificationCode(ctx, sampleCode(store.CodePhone, "+905321234567", &u.ID), nil); !ok || err != nil {
		t.Fatalf("telefon kodu: %v %v", ok, err)
	}
	pc, _ := s.VerificationCode(ctx, store.CodePhone, "+905321234567")
	if pc.UserID == nil || *pc.UserID != u.ID {
		t.Fatalf("kullanıcı: %+v", pc.UserID)
	}
}

func testPhone(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "phone-a")
	b := mustUser(t, s, "phone-b")
	if a.PhoneVerified || a.Phone != "" || a.PhoneVerifiedAt != nil || a.PhoneOK() {
		t.Fatalf("yeni kullanıcının numarası olmamalı: %+v", a)
	}
	when := time.Date(2026, 9, 26, 14, 32, 5, 999999999, istanbul)
	got, err := s.SetUserPhone(ctx, a.ID, "+905321234567", when)
	if err != nil {
		t.Fatal(err)
	}
	if got.Phone != "+905321234567" || !got.PhoneVerified || got.PhoneVerifiedAt == nil || !got.PhoneOK() ||
		!got.PhoneVerifiedAt.Equal(when.UTC().Truncate(time.Millisecond)) {
		t.Fatalf("numara yazılmalı: %+v", got)
	}
	if read, _ := s.GetUser(ctx, a.ID); read.Phone != "+905321234567" || !read.PhoneVerified || read.PhoneVerifiedAt == nil {
		t.Fatalf("okunan kayıt: %+v", read)
	}
	if _, err := s.SetUserPhone(ctx, b.ID, "+905321234567", when); !errors.Is(err, store.ErrPhoneInUse) {
		t.Fatalf("doğrulanmış numara başka hesaba yazılmamalı: %v", err)
	}
	if u, _ := s.GetUser(ctx, b.ID); u.PhoneVerified || u.Phone != "" {
		t.Fatalf("B değişmemeli: %+v", u)
	}
	if _, err := s.SetUserPhone(ctx, a.ID, "+905321234567", when); err != nil {
		t.Fatalf("aynı kullanıcı aynı numarayı yeniden doğrulayabilmeli: %v", err)
	}
	// A numarasını değiştirince eskisi boşa çıkar.
	if _, err := s.SetUserPhone(ctx, a.ID, "+905559876543", when); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetUserPhone(ctx, b.ID, "+905321234567", when); err != nil {
		t.Fatalf("boşalan numara alınabilmeli: %v", err)
	}
	if _, err := s.SetUserPhone(ctx, store.NewID(), "+905550000000", when); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan kullanıcı: %v", err)
	}
	// Silinen kullanıcının numarası boşa çıkar.
	if err := s.DeleteUserData(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	c := mustUser(t, s, "phone-c")
	if _, err := s.SetUserPhone(ctx, c.ID, "+905321234567", when); err != nil {
		t.Fatalf("silinen hesabın numarası alınabilmeli: %v", err)
	}
	dev, _ := s.UpsertUser(ctx, store.ProviderDev, "dev-user", store.Profile{}, t0)
	if !dev.PhoneOK() || dev.PhoneVerified {
		t.Fatalf("geliştirici kullanıcısı doğrulanmış sayılmalı: %+v", dev)
	}
}

func testEmailUser(t *testing.T, s store.Store) {
	ctx := context.Background()
	u, err := s.UpsertUser(ctx, store.ProviderEmail, "ayse@ornek.com", store.Profile{Email: "ayse@ornek.com", EmailVerified: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if u.Provider != store.ProviderEmail || u.ProviderSub != "ayse@ornek.com" || !u.EmailVerified {
		t.Fatalf("e-posta kullanıcısı: %+v", u)
	}
	again, _ := s.UpsertUser(ctx, store.ProviderEmail, "ayse@ornek.com", store.Profile{Email: "ayse@ornek.com", EmailVerified: true}, t0)
	if again.ID != u.ID {
		t.Fatal("aynı adres aynı kullanıcı olmalı")
	}
	g, _ := s.UpsertUser(ctx, store.ProviderGoogle, "g-1", store.Profile{Email: "ayse@ornek.com", EmailVerified: true}, t0)
	if g.ID == u.ID {
		t.Fatal("aynı adresle Google ayrı hesap olmalı (birleştirme yok)")
	}
	// E-postasız giriş doğrulama bilgisine dokunmaz; e-postayla birlikte gelen yazılır.
	g2, _ := s.UpsertUser(ctx, store.ProviderGoogle, "g-1", store.Profile{}, t0)
	if !g2.EmailVerified || g2.Email != "ayse@ornek.com" {
		t.Fatalf("e-postasız giriş değiştirmemeli: %+v", g2)
	}
	g3, _ := s.UpsertUser(ctx, store.ProviderGoogle, "g-1", store.Profile{Email: "yeni@ornek.com"}, t0)
	if g3.EmailVerified || g3.Email != "yeni@ornek.com" {
		t.Fatalf("doğrulanmamış yeni adres: %+v", g3)
	}
	if read, _ := s.GetUser(ctx, g.ID); read.EmailVerified {
		t.Fatalf("okunan kayıt: %+v", read)
	}
	a, _ := s.UpsertUser(ctx, store.ProviderApple, "a-1", store.Profile{}, t0)
	if a.EmailVerified || a.Email != "" {
		t.Fatalf("e-postasız kullanıcı: %+v", a)
	}
}

func testDevices(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "dev-a")
	b := mustUser(t, s, "dev-b")
	tokens := func(id store.ID) string {
		list, err := s.ListDevices(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, d := range list {
			out = append(out, d.Token)
		}
		return strings.Join(out, ",")
	}
	if err := s.RegisterDevice(ctx, a.ID, sampleDevice("t1"), t0); err != nil {
		t.Fatal(err)
	}
	if err := s.RegisterDevice(ctx, a.ID, sampleDevice("t2"), t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	// Aynı token yeniden: kayıt çoğalmaz, alanlar güncellenir, ilk kayıt anı korunur.
	upd := sampleDevice("t1")
	upd.Environment, upd.Locale = store.PushProduction, "en-US"
	if err := s.RegisterDevice(ctx, a.ID, upd, t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListDevices(ctx, a.ID)
	if len(list) != 2 || list[0].Token != "t1" || list[0].Environment != store.PushProduction || list[0].Locale != "en-US" ||
		!list[0].CreatedAt.Equal(t0) || !list[0].UpdatedAt.Equal(t0.Add(2*time.Minute)) || list[0].UserID != a.ID {
		t.Fatalf("cihazlar: %+v", list)
	}
	if got := tokens(b.ID); got != "" {
		t.Fatalf("B'nin cihazı olmamalı: %s", got)
	}
	// Token başka kullanıcıya geçerse eski kayıt silinir.
	if err := s.RegisterDevice(ctx, b.ID, sampleDevice("t1"), t0.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := tokens(a.ID); got != "t2" {
		t.Fatalf("A'dan taşınan token silinmeli: %s", got)
	}
	if got := tokens(b.ID); got != "t1" {
		t.Fatalf("B'nin cihazı: %s", got)
	}
	if ok, _ := s.UnregisterDevice(ctx, a.ID, "t1"); ok {
		t.Fatal("A, B'nin cihazını silememeli")
	}
	if ok, err := s.UnregisterDevice(ctx, b.ID, "t1"); !ok || err != nil {
		t.Fatalf("B kendi cihazını silebilmeli: %v %v", ok, err)
	}
	if ok, _ := s.UnregisterDevice(ctx, b.ID, "t1"); ok {
		t.Fatal("ikinci silme false olmalı")
	}
	// Sınır: en eski güncellenen silinir.
	for i := 0; i < store.MaxDevicesPerUser+2; i++ {
		if err := s.RegisterDevice(ctx, b.ID, sampleDevice(fmt.Sprintf("n%02d", i)), t0.Add(time.Duration(10+i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	list, _ = s.ListDevices(ctx, b.ID)
	if len(list) != store.MaxDevicesPerUser || list[0].Token != "n02" {
		t.Fatalf("en çok %d cihaz, en eskiler silinmeli: %s", store.MaxDevicesPerUser, tokens(b.ID))
	}
	if got := tokens(a.ID); got != "t2" {
		t.Fatalf("A etkilenmemeli: %s", got)
	}
}

func testReminders(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "rem-a")
	b := mustUser(t, s, "rem-b")
	if ok, err := s.ClaimReminder(ctx, a.ID, "payment:X:2026-10-12:d3", t0); !ok || err != nil {
		t.Fatalf("ilk açma: %v %v", ok, err)
	}
	if ok, _ := s.ClaimReminder(ctx, a.ID, "payment:X:2026-10-12:d3", t0); ok {
		t.Fatal("aynı anahtar ikinci kez açılmamalı")
	}
	if ok, _ := s.ClaimReminder(ctx, b.ID, "payment:X:2026-10-12:d3", t0); !ok {
		t.Fatal("başka kullanıcının anahtarı ayrıdır")
	}
	if err := s.ReleaseReminder(ctx, a.ID, "payment:X:2026-10-12:d3"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.ClaimReminder(ctx, a.ID, "payment:X:2026-10-12:d3", t0); !ok {
		t.Fatal("bırakılan anahtar yeniden açılabilmeli")
	}
	if ok, _ := s.ClaimReminder(ctx, b.ID, "payment:X:2026-10-12:d3", t0); ok {
		t.Fatal("A'nın bırakması B'yi etkilememeli")
	}

	// Kullanıcı kimlikleri sırayla sayfalanır.
	seen := map[store.ID]bool{}
	var after store.ID
	for page := 0; page < 10; page++ {
		ids, err := s.ReminderUserIDs(ctx, after, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) == 0 {
			break
		}
		if !after.IsZero() && ids[0].Hex() <= after.Hex() {
			t.Fatalf("artan sıra: %s ≤ %s", ids[0].Hex(), after.Hex())
		}
		seen[ids[0]] = true
		after = ids[0]
	}
	if len(seen) != 2 || !seen[a.ID] || !seen[b.ID] {
		t.Fatalf("iki kullanıcı: %v", seen)
	}

	// Hatırlatma verisi: hareketler aralıkla sınırlı, profil tercihleri dolu.
	apply(t, s, a.ID, fullChanges())
	acc := uuid("0A", 1)
	late := sampleTransaction(uuid("0B", 2), acc)
	late.Date = time.Date(2026, 10, 1, 0, 0, 0, 0, istanbul) // aralığın hemen dışı
	early := sampleTransaction(uuid("0B", 3), acc)
	early.Date = time.Date(2026, 9, 1, 0, 0, 0, 0, istanbul) // aralığın ilk anı
	apply(t, s, a.ID, store.FinanceChanges{
		UpsertTransactions: []store.Transaction{late, early},
		Profile:            &store.FinanceProfilePatch{NotifyWeekly: ptr(true), TimeZone: ptr("America/New_York")},
	})
	from := time.Date(2026, 9, 1, 0, 0, 0, 0, istanbul)
	to := time.Date(2026, 10, 1, 0, 0, 0, 0, istanbul)
	d, err := s.ReminderData(ctx, a.ID, from, to)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tx := range d.Transactions {
		got = append(got, tx.ID[len(tx.ID)-1:])
	}
	if strings.Join(got, ",") != "1,3" {
		t.Fatalf("aralıktaki hareketler (eklenme sırasıyla): %v", got)
	}
	if len(d.Accounts) != 1 || len(d.Budgets) != 1 || len(d.Recurring) != 1 || d.Accounts[0].Name != "Garanti Bonus" {
		t.Fatalf("veri: %d %d %d", len(d.Accounts), len(d.Budgets), len(d.Recurring))
	}
	p := d.Profile
	if !p.NotifyWeekly || !p.NotifyPayments || p.PaymentReminderDays != 3 || p.TimeZone != "America/New_York" || !p.Onboarded {
		t.Fatalf("profil: %+v", p)
	}
	empty, err := s.ReminderData(ctx, b.ID, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(empty.Accounts)+len(empty.Transactions) != 0 || empty.Profile.TimeZone != store.DefaultTimeZone || empty.Profile.NotifyWeekly {
		t.Fatalf("B'nin verisi boş ve varsayılan olmalı: %+v", empty)
	}
}
