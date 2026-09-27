package billing

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/billing/billingtest"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustUnmarshal(t *testing.T, b []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// fixture bellek deposu, test zinciri, iki kullanıcı ve ayarlanabilir saat.
type fixture struct {
	t      *testing.T
	signer *billingtest.Signer
	store  *memstore.Store
	svc    *Service
	now    time.Time
	a, b   store.User
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, signer: billingtest.New(t), store: memstore.New(), now: t0}
	clock := func() time.Time { return f.now }
	f.svc = &Service{Store: f.store, Verifier: testVerifier(f.signer), FreeAIMessagesPerMonth: 10, Now: clock}
	f.svc.Verifier.Now = clock
	var err error
	if f.a, err = f.store.UpsertUser(context.Background(), store.ProviderApple, "sub-a", store.Profile{}, t0); err != nil {
		t.Fatal(err)
	}
	if f.b, err = f.store.UpsertUser(context.Background(), store.ProviderApple, "sub-b", store.Profile{}, t0); err != nil {
		t.Fatal(err)
	}
	return f
}

// tx kullanıcının token'ıyla imzalı işlem (owner nil: token'sız).
func (f *fixture) tx(owner *store.User, orig, id, product string, purchase, expires time.Time, edit ...func(map[string]any)) string {
	p := billingtest.Tx("Sandbox", orig, id, product, purchase, expires)
	p["signedDate"] = purchase.Add(time.Second).UnixMilli()
	if owner != nil {
		p["appAccountToken"] = store.AppAccountToken(owner.ID)
	}
	for _, e := range edit {
		e(p)
	}
	return f.signer.Sign(f.t, p)
}

func (f *fixture) renewal(orig, product string, autoRenew bool, signed time.Time, edit ...func(map[string]any)) string {
	p := billingtest.Renewal("Sandbox", orig, product, autoRenew, signed)
	for _, e := range edit {
		e(p)
	}
	return f.signer.Sign(f.t, p)
}

func (f *fixture) notify(uuid, typ, subtype, signedTx, signedRenewal string) (string, error) {
	f.t.Helper()
	raw := f.signer.Sign(f.t, billingtest.Notification(uuid, typ, subtype, "Sandbox", signedTx, signedRenewal, f.now))
	result, _, err := f.svc.HandleNotification(context.Background(), raw)
	return result, err
}

func (f *fixture) mustNotify(uuid, typ, subtype, signedTx, signedRenewal string) {
	f.t.Helper()
	if result, err := f.notify(uuid, typ, subtype, signedTx, signedRenewal); err != nil || result != NotificationProcessed {
		f.t.Fatalf("%s: %s %v", typ, result, err)
	}
}

func (f *fixture) ent(u store.User) Entitlement {
	f.t.Helper()
	e, err := f.svc.Entitlement(context.Background(), u.ID)
	if err != nil {
		f.t.Fatal(err)
	}
	return e
}

func (f *fixture) expect(u store.User, plan, status string) Entitlement {
	f.t.Helper()
	e := f.ent(u)
	got := ""
	if e.Subscription != nil {
		got = e.Subscription.Status
	}
	if e.Plan != plan || got != status {
		f.t.Fatalf("hak: %s/%s bekleniyordu, %s/%s (%+v)", plan, status, e.Plan, got, e.Subscription)
	}
	return e
}

const day = 24 * time.Hour

// Yıllık deneme: uygulama işlemi gönderir; Premium, deneme ve yenileme görünür. Aynı işlem tekrar gelirse değişmez.
func TestSubmitYearlyTrial(t *testing.T) {
	f := newFixture(t)
	f.expect(f.a, PlanFree, "")
	signedTx := f.tx(&f.a, "1000", "1000", ProductYearly, t0, t0.Add(7*day), func(p map[string]any) {
		p["offerType"], p["offerDiscountType"] = 1, "FREE_TRIAL"
	})
	signedRenewal := f.renewal("1000", ProductYearly, true, t0.Add(time.Minute))
	for i := 0; i < 2; i++ {
		e, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, signedTx, signedRenewal)
		if err != nil {
			t.Fatal(err)
		}
		s := e.Subscription
		if e.Plan != PlanPremium || s.Status != "ACTIVE" || !s.IsTrial || !s.TrialUsed || !s.WillRenew ||
			s.ProductID != ProductYearly || !s.ExpiresAt.Equal(t0.Add(7*day)) || s.Environment != "SANDBOX" ||
			s.AutoRenewProductID == nil || *s.AutoRenewProductID != ProductYearly {
			t.Fatalf("%d. gönderim: %+v %+v", i+1, e, s)
		}
	}
	// B bu aboneliği göremez.
	f.expect(f.b, PlanFree, "")
	premium, err := f.svc.IsPremium(context.Background(), f.a.ID)
	if err != nil || !premium {
		t.Fatalf("IsPremium: %v %v", premium, err)
	}
	// Deneme bitince (yenileme gelmeden) plan düşer; bildirim gelmese de.
	f.now = t0.Add(7*day + time.Second)
	f.expect(f.a, PlanFree, "EXPIRED")
}

// Başka bir hesabın token'ıyla gelen işlem reddedilir; kayıt yazılmaz.
func TestSubmitAccountTokenMismatch(t *testing.T) {
	f := newFixture(t)
	aTx := f.tx(&f.a, "2000", "2000", ProductMonthly, t0, t0.Add(30*day))
	if _, err := f.svc.SubmitTransaction(context.Background(), f.b.ID, aTx, ""); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("token uyuşmazlığı: %v", err)
	}
	if _, err := f.store.Subscription(context.Background(), "Sandbox", "2000"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("reddedilen işlem yazılmamalı: %v", err)
	}
	f.expect(f.b, PlanFree, "")
	// Sahibi gönderince geçer.
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, aTx, ""); err != nil {
		t.Fatal(err)
	}
	f.expect(f.a, PlanPremium, "ACTIVE")
	// Büyük harfle gelen token da aynı token'dır.
	upper := f.tx(nil, "2000", "2001", ProductMonthly, t0.Add(30*day), t0.Add(60*day), func(p map[string]any) {
		p["appAccountToken"] = "  " + store.AppAccountToken(f.a.ID)
	})
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, upper, ""); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("boşluklu token geçmemeli: %v", err)
	}
}

// Token'sız işlem (App Store'da kod kullanımı) ilk gönderen kullanıcıya bağlanır; başkası alamaz.
func TestSubmitTokenlessClaim(t *testing.T) {
	f := newFixture(t)
	tx := f.tx(nil, "3000", "3000", ProductMonthly, t0, t0.Add(30*day))
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, tx, ""); err != nil {
		t.Fatal(err)
	}
	f.expect(f.a, PlanPremium, "ACTIVE")
	if _, err := f.svc.SubmitTransaction(context.Background(), f.b.ID, tx, ""); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("başkasına bağlı token'sız kayıt: %v", err)
	}
	f.expect(f.b, PlanFree, "")
}

// Eski işlem yenisinin yerini almaz; yenileme bilgisi imza sırasıyla uygulanır.
func TestOutOfOrder(t *testing.T) {
	f := newFixture(t)
	first := f.tx(&f.a, "4000", "4000", ProductMonthly, t0, t0.Add(30*day))
	second := f.tx(&f.a, "4000", "4001", ProductMonthly, t0.Add(30*day), t0.Add(60*day))
	for _, raw := range []string{second, first} {
		if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, raw, ""); err != nil {
			t.Fatal(err)
		}
	}
	e := f.expect(f.a, PlanPremium, "ACTIVE")
	if !e.Subscription.ExpiresAt.Equal(t0.Add(60 * day)) {
		t.Fatalf("en yeni dönem kalmalı: %v", e.Subscription.ExpiresAt)
	}
	newer := f.renewal("4000", ProductMonthly, false, t0.Add(2*time.Hour))
	older := f.renewal("4000", ProductMonthly, true, t0.Add(time.Hour))
	for _, r := range []string{newer, older} {
		if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, second, r); err != nil {
			t.Fatal(err)
		}
	}
	if f.ent(f.a).Subscription.WillRenew {
		t.Fatal("eski yenileme bilgisi yenisini ezmemeli")
	}
}

// Bildirim türleri sırayla: abonelik, yenileme kapatma, yenileme, ödeme sorunu ve ek süre, bitiş; iade ve geri alma.
func TestNotificationLifecycle(t *testing.T) {
	f := newFixture(t)
	orig := "5000"
	// SUBSCRIBED uygulamanın işlemi gelmeden: kayıt token'la kullanıcıya görünür.
	buy := f.tx(&f.a, orig, "5000", ProductMonthly, t0, t0.Add(30*day))
	f.mustNotify("n-1", NotifySubscribed, "INITIAL_BUY", buy, f.renewal(orig, ProductMonthly, true, t0))
	e := f.expect(f.a, PlanPremium, "ACTIVE")
	if !e.Subscription.WillRenew || e.Subscription.IsTrial {
		t.Fatalf("abonelik: %+v", e.Subscription)
	}
	// Aynı bildirim yeniden gelirse (Apple yeniden denedi) işlenmez: farklı veriyle gelse de.
	if result, err := f.notify("n-1", NotifyExpired, "VOLUNTARY", buy, ""); err != nil || result != NotificationDuplicate {
		t.Fatalf("tekrar: %s %v", result, err)
	}
	f.expect(f.a, PlanPremium, "ACTIVE")

	// DID_CHANGE_RENEWAL_STATUS: yenilemeyi kapattı, dönem sonuna kadar Premium.
	f.now = t0.Add(day)
	f.mustNotify("n-2", NotifyDidChangeRenewalStatus, "AUTO_RENEW_DISABLED", buy, f.renewal(orig, ProductMonthly, false, f.now))
	if e := f.expect(f.a, PlanPremium, "ACTIVE"); e.Subscription.WillRenew {
		t.Fatal("yenileme kapalı olmalı")
	}
	f.now = t0.Add(2 * day)
	f.mustNotify("n-3", NotifyDidChangeRenewalStatus, "AUTO_RENEW_ENABLED", buy, f.renewal(orig, ProductMonthly, true, f.now))

	// DID_RENEW: yeni dönem.
	renew := f.tx(&f.a, orig, "5001", ProductMonthly, t0.Add(30*day), t0.Add(60*day))
	f.now = t0.Add(30 * day)
	f.mustNotify("n-4", NotifyDidRenew, "", renew, f.renewal(orig, ProductMonthly, true, f.now))
	if e := f.expect(f.a, PlanPremium, "ACTIVE"); !e.Subscription.ExpiresAt.Equal(t0.Add(60 * day)) {
		t.Fatalf("yenileme: %v", e.Subscription.ExpiresAt)
	}

	// DID_FAIL_TO_RENEW/GRACE_PERIOD: dönem bitti, ek süre sürüyor: Premium sürer.
	f.now = t0.Add(60*day + time.Hour)
	grace := f.renewal(orig, ProductMonthly, true, f.now, func(p map[string]any) {
		p["isInBillingRetryPeriod"], p["gracePeriodExpiresDate"] = true, t0.Add(66*day).UnixMilli()
	})
	f.mustNotify("n-5", NotifyDidFailToRenew, "GRACE_PERIOD", renew, grace)
	if e := f.expect(f.a, PlanPremium, "GRACE_PERIOD"); e.Subscription.GracePeriodExpiresAt == nil {
		t.Fatal("ek süre görünmeli")
	}
	// Ek süre bitince ödeme yeniden deneniyor: Premium yok.
	f.now = t0.Add(66*day + time.Hour)
	f.expect(f.a, PlanFree, "BILLING_RETRY")

	// EXPIRED: Apple denemeyi bıraktı.
	f.mustNotify("n-6", NotifyExpired, "BILLING_RETRY", renew, f.renewal(orig, ProductMonthly, false, f.now, func(p map[string]any) {
		p["expirationIntent"] = 2
	}))
	if e := f.expect(f.a, PlanFree, "EXPIRED"); e.Subscription.WillRenew {
		t.Fatal("biten abonelik yenilenmez")
	}

	// Yeniden abone oldu (SUBSCRIBED/RESUBSCRIBE), sonra iade (REFUND): geri alınır.
	f.now = t0.Add(70 * day)
	resub := f.tx(&f.a, orig, "5002", ProductYearly, f.now, f.now.Add(365*day))
	f.mustNotify("n-7", NotifySubscribed, "RESUBSCRIBE", resub, f.renewal(orig, ProductYearly, true, f.now))
	f.expect(f.a, PlanPremium, "ACTIVE")
	f.now = t0.Add(75 * day)
	refunded := f.tx(&f.a, orig, "5002", ProductYearly, t0.Add(70*day), t0.Add(435*day), func(p map[string]any) {
		p["signedDate"], p["revocationDate"], p["revocationReason"] = f.now.UnixMilli(), f.now.UnixMilli(), 0
	})
	f.mustNotify("n-8", NotifyRefund, "", refunded, "")
	f.expect(f.a, PlanFree, "REVOKED")
	// Uygulama eski (iadesiz) imzalı işlemi yeniden gönderse de iade geri alınmaz.
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, resub, ""); err != nil {
		t.Fatal(err)
	}
	f.expect(f.a, PlanFree, "REVOKED")
}

// Yenileme bilgisi olmadan gelen yeni dönem: eski "yenileme kapalı" bilgisi yeni satın almayı yenilenmez göstermez.
func TestNewPeriodWithoutRenewalInfo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	orig := "6500"
	first := f.tx(&f.a, orig, "6500", ProductYearly, t0, t0.Add(7*day))
	if _, err := f.svc.SubmitTransaction(ctx, f.a.ID, first, f.renewal(orig, ProductYearly, false, t0.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	if f.ent(f.a).Subscription.WillRenew {
		t.Fatal("yenileme kapalıydı")
	}
	f.now = t0.Add(8 * day)
	monthly := f.tx(&f.a, orig, "6501", ProductMonthly, f.now, f.now.Add(30*day))
	if _, err := f.svc.SubmitTransaction(ctx, f.a.ID, monthly, ""); err != nil {
		t.Fatal(err)
	}
	e := f.expect(f.a, PlanPremium, "ACTIVE")
	if !e.Subscription.WillRenew || e.Subscription.AutoRenewProductID == nil || *e.Subscription.AutoRenewProductID != ProductMonthly {
		t.Fatalf("yeni satın almada yenileme açık ve ürün aylık olmalı: %+v", e.Subscription)
	}
	// Daha yeni yenileme bilgisi yine yerini alır.
	if _, err := f.svc.SubmitTransaction(ctx, f.a.ID, monthly, f.renewal(orig, ProductMonthly, false, f.now.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	if f.ent(f.a).Subscription.WillRenew {
		t.Fatal("yeni yenileme bilgisi uygulanmalı")
	}
}

// REVOKE (Aile Paylaşımı geri alındı) ve geç gelen eski EXPIRED yeni dönemi bozmaz.
func TestRevokeAndStaleExpired(t *testing.T) {
	f := newFixture(t)
	orig := "6000"
	old := f.tx(&f.a, orig, "6000", ProductMonthly, t0, t0.Add(30*day))
	cur := f.tx(&f.a, orig, "6001", ProductMonthly, t0.Add(30*day), t0.Add(60*day))
	f.now = t0.Add(31 * day)
	f.mustNotify("r-1", NotifyDidRenew, "", cur, f.renewal(orig, ProductMonthly, true, f.now))
	// Eski dönemin EXPIRED'ı geç geldi: ek süreyi kapatmaz, dönem sürer.
	f.mustNotify("r-2", NotifyExpired, "VOLUNTARY", old, "")
	f.expect(f.a, PlanPremium, "ACTIVE")
	revoked := f.tx(&f.a, orig, "6001", ProductMonthly, t0.Add(30*day), t0.Add(60*day), func(p map[string]any) {
		p["signedDate"], p["revocationDate"], p["revocationReason"] = f.now.Add(time.Hour).UnixMilli(), f.now.UnixMilli(), 0
	})
	f.mustNotify("r-3", NotifyRevoke, "", revoked, "")
	f.expect(f.a, PlanFree, "REVOKED")
}

func TestNotificationEdgeCases(t *testing.T) {
	f := newFixture(t)
	// TEST bildirimi yalnızca kaydedilir.
	test := f.signer.Sign(t, billingtest.Notification("t-1", NotifyTest, "", "Sandbox", "", "", t0))
	if result, _, err := f.svc.HandleNotification(context.Background(), test); err != nil || result != NotificationTest {
		t.Fatalf("TEST: %s %v", result, err)
	}
	if seen, _ := f.store.AppStoreNotificationSeen(context.Background(), "t-1"); !seen {
		t.Fatal("TEST de işlendi sayılmalı")
	}
	// Kabul edilmeyen ortam: imza geçerli, yok sayılır (Apple yeniden denemesin).
	prodOnly := *f.svc
	prodOnly.Verifier = testVerifier(f.signer, store.StoreEnvProduction)
	buy := f.tx(&f.a, "7000", "7000", ProductMonthly, t0, t0.Add(30*day))
	sandbox := f.signer.Sign(t, billingtest.Notification("e-1", NotifySubscribed, "INITIAL_BUY", "Sandbox", buy, "", t0))
	if result, _, err := prodOnly.HandleNotification(context.Background(), sandbox); err != nil || result != NotificationIgnored {
		t.Fatalf("ortam: %s %v", result, err)
	}
	f.expect(f.a, PlanFree, "")
	// Başka imzacı (sahte Apple): reddedilir.
	forged := billingtest.New(t).Sign(t, billingtest.Notification("f-1", NotifySubscribed, "INITIAL_BUY", "Sandbox", buy, "", t0))
	if _, _, err := f.svc.HandleNotification(context.Background(), forged); !errors.Is(err, ErrInvalid) {
		t.Fatalf("sahte imza: %v", err)
	}
	// Başka uygulamanın bildirimi reddedilir.
	other := billingtest.Notification("o-1", NotifySubscribed, "INITIAL_BUY", "Sandbox", buy, "", t0)
	other["data"].(map[string]any)["bundleId"] = "com.example.other"
	if _, _, err := f.svc.HandleNotification(context.Background(), f.signer.Sign(t, other)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("başka uygulama: %v", err)
	}
	// Bildirim ile içindeki işlemin ortamı aynı olmalı.
	mixed := f.signer.Sign(t, billingtest.Notification("m-1", NotifySubscribed, "INITIAL_BUY", "Production", buy, "", t0))
	if _, _, err := f.svc.HandleNotification(context.Background(), mixed); !errors.Is(err, ErrInvalid) {
		t.Fatalf("karışık ortam: %v", err)
	}
	// Bilinmeyen ürün yok sayılır.
	unknown := f.tx(&f.a, "7100", "7100", "com.yabidi.app.other", t0, t0.Add(30*day))
	if result, err := f.notify("u-1", NotifySubscribed, "INITIAL_BUY", unknown, ""); err != nil || result != NotificationIgnored {
		t.Fatalf("bilinmeyen ürün: %s %v", result, err)
	}
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, unknown, ""); !errors.Is(err, ErrUnknownProduct) {
		t.Fatalf("uygulamadan bilinmeyen ürün: %v", err)
	}
	f.expect(f.a, PlanFree, "")
}

// Aynı Apple hesabıyla abonelik başka bir yabidi hesabına geçerse (süre bitti, B yeniden abone oldu) sahip B olur.
func TestChainMovesToNewToken(t *testing.T) {
	f := newFixture(t)
	orig := "8000"
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, f.tx(&f.a, orig, "8000", ProductMonthly, t0, t0.Add(30*day)), ""); err != nil {
		t.Fatal(err)
	}
	f.now = t0.Add(40 * day)
	bTx := f.tx(&f.b, orig, "8001", ProductMonthly, f.now, f.now.Add(30*day))
	if _, err := f.svc.SubmitTransaction(context.Background(), f.b.ID, bTx, ""); err != nil {
		t.Fatal(err)
	}
	f.expect(f.b, PlanPremium, "ACTIVE")
	f.expect(f.a, PlanFree, "")
	// A eski işlemini yeniden gönderse de zinciri geri alamaz.
	if _, err := f.svc.SubmitTransaction(context.Background(), f.a.ID, f.tx(&f.a, orig, "8000", ProductMonthly, t0, t0.Add(30*day)), ""); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("eski işlem: %v", err)
	}
}

// Premium'da sınır yok; ücretsizde FREE_AI_MESSAGES_PER_MONTH. Sayaç başka aya aitse 0.
func TestAIQuota(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	month := "2026-09"
	for i := 0; i < 3; i++ {
		if _, ok, err := f.store.IncrementAIMessages(ctx, f.a.ID, month, 10, t0); err != nil || !ok {
			t.Fatal(err)
		}
	}
	q, err := f.svc.AIQuota(ctx, f.a.ID, false)
	if err != nil || q.Used != 3 || q.Limit == nil || *q.Limit != 10 ||
		!q.ResetsAt.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.FixedZone("", 3*3600))) {
		t.Fatalf("ücretsiz kota: %+v %v", q, err)
	}
	if q, _ = f.svc.AIQuota(ctx, f.a.ID, true); q.Limit != nil || q.Used != 3 {
		t.Fatalf("Premium kota: %+v", q)
	}
	f.now = time.Date(2026, 10, 2, 9, 0, 0, 0, time.UTC)
	if q, _ = f.svc.AIQuota(ctx, f.a.ID, false); q.Used != 0 {
		t.Fatalf("yeni ay: %+v", q)
	}
	if q, _ = f.svc.AIQuota(ctx, f.b.ID, false); q.Used != 0 || q.Limit == nil {
		t.Fatalf("profilsiz kullanıcı: %+v", q)
	}
}

// Hesap silinince abonelik kayıtları ve bildirim kayıtları gider; başka kullanıcınınkiler kalır.
func TestDeleteUserDataRemovesBilling(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.mustNotify("d-1", NotifySubscribed, "INITIAL_BUY", f.tx(&f.a, "9000", "9000", ProductMonthly, t0, t0.Add(30*day)), "")
	if _, err := f.svc.SubmitTransaction(ctx, f.b.ID, f.tx(&f.b, "9100", "9100", ProductYearly, t0, t0.Add(365*day)), ""); err != nil {
		t.Fatal(err)
	}
	if err := f.store.DeleteUserData(ctx, f.a.ID); err != nil {
		t.Fatal(err)
	}
	if subs, _ := f.store.UserSubscriptions(ctx, f.a.ID, store.AppAccountToken(f.a.ID)); len(subs) != 0 {
		t.Fatalf("A'nın aboneliği silinmeli: %d", len(subs))
	}
	if seen, _ := f.store.AppStoreNotificationSeen(ctx, "d-1"); seen {
		t.Fatal("A'nın bildirim kaydı silinmeli")
	}
	f.expect(f.b, PlanPremium, "ACTIVE")
}

// usersDown kullanıcı kaydı okunamayan depo (abonelik kayıtları okunur).
type usersDown struct{ store.Store }

func (usersDown) GetUser(context.Context, store.ID) (store.User, error) {
	return store.User{}, errors.New("users okunamadı")
}

// İnceleme hesabı (users.reviewAccount; inceleme girişi yazar) ücretsiz plandadır: satın alma ekranlarını görür ve
// sandbox'ta satın alınca herkes gibi Premium olur. Yalnızca sohbet kotasından muaftır (AIQuotaExempt). İşaret
// kalkınca muafiyet biter. Hesap okunamazsa hata döner (ücretsiz sayılıp sessizce 402 verilmez); silinmiş kullanıcı
// muaf değildir.
func TestReviewAccountFreeButQuotaExempt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	setReview := func(on bool) {
		t.Helper()
		if _, err := f.store.UpsertUser(ctx, store.ProviderApple, "sub-a", store.Profile{ReviewAccount: &on}, f.now); err != nil {
			t.Fatal(err)
		}
	}
	setReview(true)

	e := f.expect(f.a, PlanFree, "")
	if e.Subscription != nil {
		t.Fatalf("inceleme hesabının aboneliği yok: %+v", e.Subscription)
	}
	if premium, err := f.svc.IsPremium(ctx, f.a.ID); err != nil || premium {
		t.Fatalf("inceleme hesabı Premium sayılmamalı: %v %v", premium, err)
	}
	if exempt, err := f.svc.AIQuotaExempt(ctx, f.a.ID); err != nil || !exempt {
		t.Fatalf("inceleme hesabı kotadan muaf olmalı: %v %v", exempt, err)
	}
	if q, err := f.svc.AIQuota(ctx, f.a.ID, true); err != nil || q.Limit != nil {
		t.Fatalf("muaf hesapta sınır olmamalı: %+v %v", q, err)
	}
	if exempt, err := f.svc.AIQuotaExempt(ctx, f.b.ID); err != nil || exempt {
		t.Fatalf("başka hesap muaf değil: %v %v", exempt, err)
	}
	f.expect(f.b, PlanFree, "")
	// Sandbox satın alma herkes gibi Premium verir; süre bitince yine ücretsiz.
	if _, err := f.svc.SubmitTransaction(ctx, f.a.ID, f.tx(&f.a, "9500", "9500", ProductMonthly, t0, t0.Add(30*day)), ""); err != nil {
		t.Fatal(err)
	}
	f.expect(f.a, PlanPremium, "ACTIVE")
	f.now = t0.Add(40 * day)
	f.expect(f.a, PlanFree, "EXPIRED")
	// İşaret kalkınca (adres listeden çıktı, normal kodla girdi) muafiyet biter.
	setReview(false)
	if exempt, err := f.svc.AIQuotaExempt(ctx, f.a.ID); err != nil || exempt {
		t.Fatalf("işaret kalkınca muaf olmamalı: %v %v", exempt, err)
	}
	// Kullanıcı kaydı yok: muaf değil, hata değil.
	if exempt, err := f.svc.AIQuotaExempt(ctx, store.NewID()); err != nil || exempt {
		t.Fatalf("kayıtsız kullanıcı: %v %v", exempt, err)
	}
	// Hesap okunamazsa hata.
	f.svc.Store = usersDown{f.store}
	if _, err := f.svc.AIQuotaExempt(ctx, f.b.ID); err == nil {
		t.Fatal("hata yutulmamalı")
	}
}

// Token standart UUIDv5'tir (ad alanı c60ad520-3905-4b66-ad4c-abc2ffa0ce3b, ad "yabidi:user:<hex>"); değer
// Python'un uuid.uuid5'iyle aynıdır. Değişirse yenilemeler eski token'la geleceği için abonelikler sahipsiz kalır.
func TestAppAccountToken(t *testing.T) {
	id, _ := store.ParseID("66f5a1b2c3d4e5f60718293a")
	if token := store.AppAccountToken(id); token != "0f009344-0ff2-593a-a874-fd28ae55f4f5" {
		t.Fatalf("token değişmemeli: %s", token)
	}
	other, _ := store.ParseID("66f5a1b2c3d4e5f60718293b")
	if store.AppAccountToken(other) == store.AppAccountToken(id) {
		t.Fatal("farklı kullanıcı farklı token")
	}
}
