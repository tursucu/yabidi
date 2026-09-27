package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/billing/billingtest"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/seed"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

type billingEnv struct {
	h      http.Handler
	box    *inbox
	store  *memstore.Store
	signer *billingtest.Signer
	ai     *aitest.Server
}

// newBillingServer gerçek yönlendirici: abonelik servisi test zinciriyle, sohbet sahte modelle ve ayda 1 ücretsiz mesajla.
// İnceleme hesabı (reviewAddr) sabit koduyla girer (review_test.go).
func newBillingServer(t *testing.T) billingEnv {
	t.Helper()
	st := memstore.New()
	secret := []byte(strings.Repeat("s", 40))
	box := &inbox{}
	entry := review.Entry{Email: reviewAddr, CodeHMAC: review.CodeHMAC(review.Key(secret), reviewAddr, reviewCode), Dataset: "us"}
	authSvc := &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour,
		Codes: otp.NewService(st, secret), Mailer: box, DevToken: devToken,
		Review: review.NewAllowlist(secret, []review.Entry{entry})}
	// İnceleme hesabı girişte ABD örnek setiyle dolar (iki açık hedef, dört borç).
	dir, err := seed.FindDataDir("")
	if err != nil {
		t.Fatal(err)
	}
	authSvc.ReviewSeeder = &seed.Seeder{Store: st, Library: &seed.Library{Dir: dir}}
	signer := billingtest.New(t)
	billingSvc := &billing.Service{Store: st, FreeAIMessagesPerMonth: 1,
		Verifier: &billing.Verifier{Roots: signer.Roots(), BundleID: billingtest.BundleID,
			Environments: []string{store.StoreEnvProduction, store.StoreEnvSandbox}}}
	ai := aitest.New(t)
	s := &server{
		dev: true, store: st, auth: authSvc,
		chat: &chat.Handler{Store: st, AI: ai.Client(), Model: "claude-sonnet-5",
			Quota: chatQuota(billingSvc, 1)},
		memory:    &memory.Service{Store: st},
		graphql:   graph.NewHandler(&graph.Resolver{Store: st, Billing: billingSvc}, true),
		reminders: &reminder.Scheduler{Store: st, Push: &pushLog{}},
		billing:   billingSvc,
	}
	return billingEnv{h: s.routes(), box: box, store: st, signer: signer, ai: ai}
}

// İnceleme hesabı sabit koduyla girer (users.reviewAccount işaretlenir) ve ücretsiz plandadır: me.plan FREE, satın
// alma ekranlarına götüren kapıları görür (örnek sette iki açık hedef ve dört borç: yeni hedef ve borç planı
// Premium'da). Yalnızca sohbet kotasından muaftır (aiQuota.limit null, 402 yok). Sandbox satın almayla herkes gibi
// Premium olur. Başka hesap kotaya takılır.
func TestReviewAccountRoutes(t *testing.T) {
	e := newBillingServer(t)
	r := call(t, e.h, "/v1/auth/email/verify", "", map[string]any{"email": reviewAddr, "code": reviewCode})
	if r.status != http.StatusOK {
		t.Fatalf("inceleme girişi: %d %s", r.status, r.body)
	}
	reviewer := r.json(t)["accessToken"].(string)
	other := emailLogin(t, e.h, e.box, "kisi@ornek.com")
	e.consent(t, reviewer)
	e.consent(t, other)

	me := e.me(t, reviewer)
	if me["plan"] != "FREE" || me["subscription"] != nil || me["aiQuota"].(map[string]any)["limit"] != nil {
		t.Fatalf("inceleme hesabı: %v", me)
	}
	for i := 0; i < 3; i++ {
		if r := e.chat(t, reviewer, true); r.status != http.StatusOK {
			t.Fatalf("inceleme hesabında kota olmamalı (%d. mesaj): %d %s", i+1, r.status, r.body)
		}
	}
	gates := func() map[string]any {
		t.Helper()
		res := gql(t, e.h, reviewer, `{ financeView { goalsOverview { activeCount canAddGoal } debts { planLocked plan { months } } } }`, nil)
		if gqlCode(res) != nil {
			t.Fatalf("financeView: %v", res)
		}
		return res["data"].(map[string]any)["financeView"].(map[string]any)
	}
	fv := gates()
	goals, debts := fv["goalsOverview"].(map[string]any), fv["debts"].(map[string]any)
	if goals["canAddGoal"] != false || goals["activeCount"].(float64) < 2 || debts["planLocked"] != true || debts["plan"] != nil {
		t.Fatalf("inceleme hesabı kapıları görmeli: %v", fv)
	}
	res := gql(t, e.h, reviewer, `{ debtPlan(extraMonthly: "250") { months } }`, nil)
	if code := gqlCode(res); code != "PREMIUM_REQUIRED" {
		t.Fatalf("simülasyon Premium'da: %v", res)
	}

	// Sandbox satın alma: plan PREMIUM, kapılar açılır.
	now := time.Now()
	txPayload := billingtest.Tx("Sandbox", "3000000001", "3000000001", billing.ProductMonthly, now.Add(-time.Minute), now.Add(30*24*time.Hour))
	txPayload["appAccountToken"] = me["appAccountToken"]
	if r := call(t, e.h, "/v1/billing/transactions", reviewer, map[string]any{"signedTransaction": e.signer.Sign(t, txPayload)}); r.status != http.StatusOK {
		t.Fatalf("sandbox satın alma: %d %s", r.status, r.body)
	}
	if e.me(t, reviewer)["plan"] != "PREMIUM" {
		t.Fatal("satın almadan sonra Premium olmalı")
	}
	fv = gates()
	if fv["goalsOverview"].(map[string]any)["canAddGoal"] != true || fv["debts"].(map[string]any)["planLocked"] != false {
		t.Fatalf("Premium'da kapılar açık: %v", fv)
	}

	if e.me(t, other)["plan"] != "FREE" {
		t.Fatal("başka hesap ücretsiz kalmalı")
	}
	if r := e.chat(t, other, true); r.status != http.StatusOK {
		t.Fatalf("ilk ücretsiz mesaj: %d", r.status)
	}
	if r := e.chat(t, other, false); r.status != http.StatusPaymentRequired {
		t.Fatalf("ücretsiz kota: %d", r.status)
	}
}

const billingMe = `{ me { id plan appAccountToken aiQuota { used limit resetsAt }
	subscription { productId status expiresAt isTrial trialUsed willRenew autoRenewProductId environment } } }`

func (e billingEnv) me(t *testing.T, token string) map[string]any {
	t.Helper()
	res := gql(t, e.h, token, billingMe, nil)
	if gqlCode(res) != nil {
		t.Fatalf("me: %v", res)
	}
	return res["data"].(map[string]any)["me"].(map[string]any)
}

// consent yapay zeka onayını verir (sohbet onaysız 403 ai_consent_required).
func (e billingEnv) consent(t *testing.T, token string) {
	t.Helper()
	if r := call(t, e.h, "/v1/me/ai-consent", token, map[string]any{"version": chat.AIConsentVersion}); r.status != http.StatusOK {
		t.Fatalf("yapay zeka onayı: %d %s", r.status, r.body)
	}
}

// chat bir mesaj gönderir; model çağrılacaksa cevabı senaryoya ekler. HTTP durumunu döndürür.
func (e billingEnv) chat(t *testing.T, token string, answered bool) reply {
	t.Helper()
	if answered {
		e.ai.Push(aitest.Message("end_turn", aitest.Text("Selam.")))
	}
	return call(t, e.h, "/v1/chat", token, map[string]any{"v": 1, "message": map[string]any{"text": "selam"}, "locale": "tr-TR"})
}

func (e billingEnv) webhook(t *testing.T, n map[string]any) reply {
	t.Helper()
	return call(t, e.h, "/v1/webhooks/appstore", "", map[string]any{"signedPayload": e.signer.Sign(t, n)})
}

// Uçtan uca: ücretsiz kota dolar, uygulama yıllık denemeyi gönderir, me.plan PREMIUM olur ve kota kalkar;
// bildirimle yenileme kapanır, iadeyle Premium biter; başka hesap aynı işlemi kullanamaz; hesap silme kayıtları siler.
func TestBillingFlow(t *testing.T) {
	e := newBillingServer(t)
	me := e.me(t, devToken)
	quota := me["aiQuota"].(map[string]any)
	if me["plan"] != "FREE" || me["subscription"] != nil || quota["limit"] != float64(1) || quota["used"] != float64(0) {
		t.Fatalf("başlangıç: %v", me)
	}
	token := me["appAccountToken"].(string)
	userID, _ := store.ParseID(me["id"].(string))
	if token != store.AppAccountToken(userID) {
		t.Fatalf("appAccountToken: %s", token)
	}
	e.consent(t, devToken)

	// Ücretsiz planda ayda 1 mesaj: ikincisi 402.
	if r := e.chat(t, devToken, true); r.status != http.StatusOK || !strings.Contains(string(r.body), `"stopReason":"end_turn"`) {
		t.Fatalf("ilk mesaj: %d %s", r.status, r.body)
	}
	if r := e.chat(t, devToken, false); r.status != http.StatusPaymentRequired || r.errCode(t) != "ai_quota_exceeded" {
		t.Fatalf("kota: %d %s", r.status, r.body)
	}

	// Uygulama işlemi oturumla gönderir; oturumsuz 401.
	now := time.Now().UTC()
	txPayload := billingtest.Tx("Sandbox", "2000000001", "2000000001", billing.ProductYearly, now.Add(-time.Minute), now.Add(7*24*time.Hour))
	txPayload["appAccountToken"], txPayload["offerType"], txPayload["offerDiscountType"] = token, 1, "FREE_TRIAL"
	signedTx := e.signer.Sign(t, txPayload)
	signedRenewal := e.signer.Sign(t, billingtest.Renewal("Sandbox", "2000000001", billing.ProductYearly, true, now))
	body := map[string]any{"signedTransaction": signedTx, "signedRenewalInfo": signedRenewal}
	if r := call(t, e.h, "/v1/billing/transactions", "", body); r.status != http.StatusUnauthorized {
		t.Fatalf("oturumsuz işlem: %d", r.status)
	}
	r := call(t, e.h, "/v1/billing/transactions", devToken, body)
	if r.status != http.StatusOK {
		t.Fatalf("işlem: %d %s", r.status, r.body)
	}
	ent := r.json(t)
	sub := ent["subscription"].(map[string]any)
	if ent["plan"] != "PREMIUM" || sub["status"] != "ACTIVE" || sub["isTrial"] != true || sub["environment"] != "SANDBOX" ||
		sub["productId"] != billing.ProductYearly || sub["willRenew"] != true {
		t.Fatalf("işlem yanıtı: %s", r.body)
	}
	me = e.me(t, devToken)
	sub, quota = me["subscription"].(map[string]any), me["aiQuota"].(map[string]any)
	if me["plan"] != "PREMIUM" || sub["isTrial"] != true || sub["trialUsed"] != true || quota["limit"] != nil || quota["used"] != float64(1) {
		t.Fatalf("Premium me: %v", me)
	}
	// Kota kalktı: ikinci mesaj geçer.
	if r := e.chat(t, devToken, true); r.status != http.StatusOK {
		t.Fatalf("Premium'da kota olmamalı: %d %s", r.status, r.body)
	}

	// Başka hesap aynı işlemi gönderemez.
	other := emailLogin(t, e.h, e.box, "baska@ornek.com")
	if r := call(t, e.h, "/v1/billing/transactions", other, body); r.status != http.StatusForbidden || r.errCode(t) != "account_mismatch" {
		t.Fatalf("başka hesap: %d %s", r.status, r.body)
	}
	if e.me(t, other)["plan"] != "FREE" {
		t.Fatal("başka hesap Premium olmamalı")
	}
	if r := call(t, e.h, "/v1/billing/transactions", devToken, map[string]any{"signedTransaction": "a.b.c"}); r.status != http.StatusBadRequest || r.errCode(t) != "invalid_transaction" {
		t.Fatalf("bozuk işlem: %d %s", r.status, r.body)
	}

	// Bildirimler kimliksiz gelir (Caddy'de de anahtarsız): TEST, yenileme kapatma, sonra iade.
	if r := e.webhook(t, billingtest.Notification("w-0", "TEST", "", "Sandbox", "", "", now)); r.status != http.StatusOK {
		t.Fatalf("TEST: %d %s", r.status, r.body)
	}
	off := e.signer.Sign(t, billingtest.Renewal("Sandbox", "2000000001", billing.ProductYearly, false, now.Add(time.Second)))
	if r := e.webhook(t, billingtest.Notification("w-1", "DID_CHANGE_RENEWAL_STATUS", "AUTO_RENEW_DISABLED", "Sandbox", signedTx, off, now)); r.status != http.StatusOK {
		t.Fatalf("yenileme kapatma: %d %s", r.status, r.body)
	}
	// Aynı bildirim ikinci kez: 200, değişiklik yok.
	if r := e.webhook(t, billingtest.Notification("w-1", "DID_CHANGE_RENEWAL_STATUS", "AUTO_RENEW_DISABLED", "Sandbox", signedTx, off, now)); r.status != http.StatusOK {
		t.Fatalf("tekrar: %d", r.status)
	}
	if sub := e.me(t, devToken)["subscription"].(map[string]any); sub["willRenew"] != false {
		t.Fatalf("yenileme kapalı olmalı: %v", sub)
	}
	refund := billingtest.Tx("Sandbox", "2000000001", "2000000001", billing.ProductYearly, now.Add(-time.Minute), now.Add(7*24*time.Hour))
	refund["appAccountToken"], refund["signedDate"], refund["revocationDate"], refund["revocationReason"] =
		token, now.Add(time.Minute).UnixMilli(), now.UnixMilli(), 0
	if r := e.webhook(t, billingtest.Notification("w-2", "REFUND", "", "Sandbox", e.signer.Sign(t, refund), "", now)); r.status != http.StatusOK {
		t.Fatalf("iade: %d %s", r.status, r.body)
	}
	me = e.me(t, devToken)
	if me["plan"] != "FREE" || me["subscription"].(map[string]any)["status"] != "REVOKED" {
		t.Fatalf("iade sonrası: %v", me)
	}
	if r := e.chat(t, devToken, false); r.status != http.StatusPaymentRequired {
		t.Fatalf("iade sonrası kota geri gelmeli: %d %s", r.status, r.body)
	}

	// Sahte imza ve bozuk gövde 400.
	forged := billingtest.New(t).Sign(t, billingtest.Notification("w-3", "SUBSCRIBED", "INITIAL_BUY", "Sandbox", signedTx, "", now))
	if r := call(t, e.h, "/v1/webhooks/appstore", "", map[string]any{"signedPayload": forged}); r.status != http.StatusBadRequest || r.errCode(t) != "invalid_notification" {
		t.Fatalf("sahte imza: %d %s", r.status, r.body)
	}
	if r := call(t, e.h, "/v1/webhooks/appstore", "", map[string]any{"signedPayload": 1}); r.status != http.StatusBadRequest {
		t.Fatalf("bozuk gövde: %d", r.status)
	}
	// GET yok.
	if r := send(t, e.h, http.MethodGet, "/v1/webhooks/appstore", "", "", nil); r.status != http.StatusMethodNotAllowed {
		t.Fatalf("GET: %d", r.status)
	}

	// Hesap silme abonelik ve bildirim kayıtlarını siler.
	if res := gql(t, e.h, devToken, `mutation { deleteMyAccount }`, nil); gqlCode(res) != nil {
		t.Fatalf("hesap silme: %v", res)
	}
	if subs, _ := e.store.UserSubscriptions(context.Background(), userID, token); len(subs) != 0 {
		t.Fatalf("abonelik kaydı silinmeli: %d", len(subs))
	}
	if seen, _ := e.store.AppStoreNotificationSeen(context.Background(), "w-2"); seen {
		t.Fatal("aboneliğin bildirim kaydı silinmeli")
	}
}
