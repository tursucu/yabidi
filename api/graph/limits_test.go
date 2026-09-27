package graph

import (
	"context"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/billing"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Ücretsiz planın sınırları (calc/limits.go, docs/decisions/pricing-and-subscriptions.md): gerçek sunucu gibi
// AllFeatures kapalı; plan sunucunun kararıdır (App Store aboneliği, billing.Service). Hesap testleri örnek verinin
// tamamını yazdığı için AllFeatures ile koşar (graph_test.go setup).

// newFreeOpsUser ücretsiz plandaki kullanıcı: sınırlar uygulanır.
func newFreeOpsUser(t *testing.T) *opsUser {
	t.Helper()
	st := memstore.New()
	u, err := st.UpsertUser(context.Background(), store.ProviderApple, "free", store.Profile{DisplayName: "Ayşe Yılmaz"}, now)
	if err != nil {
		t.Fatal(err)
	}
	o := &opsUser{t: t, st: st, id: u.ID, now: now}
	o.h = NewHandler(&Resolver{Store: st, Now: func() time.Time { return o.now }}, false)
	return o
}

// subscribe kullanıcıya süren bir App Store aboneliği yazar (Premium).
func (o *opsUser) subscribe() {
	o.t.Helper()
	if _, err := o.st.PutSubscription(context.Background(), store.Subscription{
		Environment: store.StoreEnvSandbox, OriginalTransactionID: "7000", AppAccountToken: store.AppAccountToken(o.id), UserID: &o.id,
		ProductID: billing.ProductMonthly, TransactionID: "7000", PurchaseDate: o.now, ExpiresAt: o.now.Add(30 * 24 * time.Hour),
		AutoRenew: true, Status: store.SubscriptionActive, CreatedAt: o.now, UpdatedAt: o.now,
	}); err != nil {
		o.t.Fatal(err)
	}
}

// premiumFails işlemin PREMIUM_REQUIRED ve beklenen özellikle reddedildiğini denetler.
func (o *opsUser) premiumFails(feature, call string, vars ...any) {
	o.t.Helper()
	decl, values := opVars(vars)
	res := query(o.t, o.h, o.id, opDoc(call, decl), values)
	if len(res.Errors) == 0 {
		o.t.Fatalf("%s: PREMIUM_REQUIRED bekleniyordu", call)
	}
	if e := res.Errors[0].Extensions; e["code"] != "PREMIUM_REQUIRED" || e["feature"] != feature {
		o.t.Fatalf("%s: %+v", call, res.Errors)
	}
}

func goalIn(id, name, target string) map[string]any {
	return map[string]any{"id": id, "name": name, "symbol": "star", "target": target}
}

// Ücretsiz planda en çok bir tamamlanmamış hedef: ikincisi PREMIUM_REQUIRED (feature goals), hiçbir şey yazılmaz.
// Aynı kimliğin yeniden gönderilmesi değişiklik yok döner. Tamamlanan hedef sayılmaz. Var olan hedefler (sınırı aşsa
// da) düzenlenir, para eklenir, silinir. Premium'da sınır yok; abonelik bitince eski hedefler kalır.
func TestFreePlanGoalLimit(t *testing.T) {
	o := newFreeOpsUser(t)
	a, b, c := uid(501), uid(502), uid(503)
	expect(t, o.view(), true, "goalsOverview", "canAddGoal")
	v := o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(a, "Tatil", "1000.00"))
	expect(t, v, false, "goalsOverview", "canAddGoal")
	// Ağ hatasında aynı istek yeniden gelir: değişiklik yok, hata yok.
	v = o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(a, "Tatil", "1000.00"))
	expect(t, v, 1, "goalsOverview", "activeCount")
	o.premiumFails("goals", `addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(b, "Telefon", "500.00"))
	if len(o.view()["goals"].([]any)) != 1 {
		t.Fatal("reddedilen hedef yazılmamalı")
	}
	// Hedef tamamlanınca sayılmaz: yeni hedef açılır.
	v = o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "1000.00")`, "$g: ID!", a, "$c: ID!", uid(601))
	expect(t, v, true, "goalsOverview", "canAddGoal")
	v = o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(b, "Telefon", "500.00"))
	expect(t, v, false, "goalsOverview", "canAddGoal")
	// Var olan hedef düzenlenir (tamamlananı yeniden açmak dahil): sınır yalnızca yeni hedefi durdurur.
	v = o.do(`updateGoal(input: $in)`, "$in: GoalFormInput!", goalIn(a, "Tatil", "3000.00"))
	expect(t, v, 2, "goalsOverview", "activeCount")
	o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "100.00")`, "$g: ID!", b, "$c: ID!", uid(602))
	o.premiumFails("goals", `addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(c, "Araba", "9000.00"))

	// Eski yol (syncFinance) da sınırı uygular: yeni açık hedef reddedilir, var olanın düzenlemesi ve tamamlanmış
	// yeni hedef serbesttir.
	res := query(t, o.h, o.id, syncMutation, map[string]any{"c": map[string]any{"upsertGoals": []any{rawGoal(c, "Araba", "9000.00", "0.00")}}})
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "PREMIUM_REQUIRED" || res.Errors[0].Extensions["feature"] != "goals" {
		t.Fatalf("syncFinance yeni hedef: %+v", res.Errors)
	}
	mustSync(t, o.h, o.id, map[string]any{"upsertGoals": []any{rawGoal(a, "Tatil tatil", "3000.00", "1000.00")}})
	mustSync(t, o.h, o.id, map[string]any{"upsertGoals": []any{rawGoal(c, "Eski hedef", "100.00", "100.00")}})

	// Premium: sınır yok. Abonelik bitince hedefler kalır, yenisi yine kapıda.
	o.subscribe()
	expect(t, o.view(), true, "goalsOverview", "canAddGoal")
	v = o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(uid(504), "Ev", "50000.00"))
	expect(t, v, 3, "goalsOverview", "activeCount")
	o.now = o.now.Add(31 * 24 * time.Hour)
	v = o.view()
	expect(t, v, 3, "goalsOverview", "activeCount")
	expect(t, v, false, "goalsOverview", "canAddGoal")
	o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "50.00")`, "$g: ID!", uid(504), "$c: ID!", uid(603))
	o.premiumFails("goals", `addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(uid(505), "Bisiklet", "800.00"))
	o.do(`deleteGoal(id: $id)`, "$id: ID!", uid(504))
}

// rawGoal syncFinance'in hedef girdisi (GoalInput).
func rawGoal(id, name, target, saved string) map[string]any {
	return map[string]any{"id": id, "name": name, "symbol": "star", "target": target, "saved": saved, "savedThisMonth": "0.00"}
}

func loanIn(id, name, balance string) map[string]any {
	return map[string]any{"id": id, "kind": "loan", "name": name, "institution": "Akbank", "balance": balance,
		"remainingInstallments": 12, "installmentAmount": "1000.00", "dueDay": 15, "monthlyInterestPercent": "3.19"}
}

// Ücretsiz planda borç planı plana tek borç girerken açık; ikinci açık borçla kilitlenir: plan hesaplanmaz, planın
// işlemleri ve simülasyonu PREMIUM_REQUIRED (feature debtPlan). Borç listesi, ödemeler ve toplamlar açık. Arşivlenen
// borç sayılmaz. Premium'da ve abonelik bitince kurallar buna göre.
func TestFreePlanDebtPlanLock(t *testing.T) {
	o := newFreeOpsUser(t)
	bank, card, loan := uid(1), uid(2), uid(3)
	o.bank(bank, "Maaş", "50000.00")
	v := o.card(card, "Kart", "8000.00")
	expect(t, v, false, "debts", "planLocked")
	if get(v, "debts", "plan", "months") == nil {
		t.Fatal("tek borçlu plan ücretsiz olmalı")
	}
	v = o.do(`setDebtStrategy(strategy: snowball, monthlyBudget: "3000")`)
	expect(t, v, "snowball", "profile", "debtStrategy")
	if res := query(t, o.h, o.id, `{ debtPlan(extraMonthly: "500") { months } }`, nil); len(res.Errors) > 0 {
		t.Fatalf("tek borçta simülasyon açık: %+v", res.Errors)
	}

	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", loanIn(loan, "Kredi", "12000.00"))
	d := v["debts"].(map[string]any)
	if d["planLocked"] != true || d["plan"] != nil || d["avalanche"] != nil || d["snowball"] != nil ||
		d["interestDifference"] != "0.00" || d["quickWinAccountID"] != nil {
		t.Fatalf("kilitli plan: %v", d)
	}
	// Borç listesi ve toplamlar açık; plan alanları boş, açıklar hesap sırasıyla.
	expect(t, v, "20000.00", "debts", "liabilitiesTotal")
	expect(t, v, card, "debts", "items", 0, "accountID")
	expect(t, v, loan, "debts", "items", 1, "accountID")
	for _, it := range d["items"].([]any) {
		m := it.(map[string]any)
		if m["plannedThisMonth"] != "0.00" || m["payoffMonth"] != nil || m["payoffDate"] != nil || m["order"] != nil {
			t.Fatalf("plan alanları boş olmalı: %v", m)
		}
	}
	o.premiumFails("debtPlan", `setDebtStrategy(strategy: avalanche)`)
	o.premiumFails("debtPlan", `setDebtStrategy(monthlyBudget: "4000")`)
	res := query(t, o.h, o.id, `{ debtPlan(extraMonthly: "500") { months } }`, nil)
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "PREMIUM_REQUIRED" || res.Errors[0].Extensions["feature"] != "debtPlan" {
		t.Fatalf("simülasyon: %+v", res.Errors)
	}
	// Kayıtlı ayarlar kalır; ödeme ve bakiye işlemleri açık.
	v = o.pay(uid(11), loan, bank, "1000.00", "")
	expect(t, v, "snowball", "profile", "debtStrategy")
	expect(t, v, "11000.00", "debts", "items", 1, "owed")

	// Arşivdeki borç plana girmez: tek borç kalınca plan yeniden açılır.
	v = o.do(`setAccountArchived(id: $id, archived: true)`, "$id: ID!", loan)
	expect(t, v, false, "debts", "planLocked")
	o.do(`setAccountArchived(id: $id, archived: false)`, "$id: ID!", loan)

	// Premium: plan açık, yöntem değişir. Abonelik bitince yeniden kilitli, borçlar yerinde.
	o.subscribe()
	v = o.view()
	expect(t, v, false, "debts", "planLocked")
	if order, _ := get(v, "debts", "plan", "order").([]any); len(order) != 2 {
		t.Fatalf("Premium'da iki borcun planı: %v", get(v, "debts", "plan"))
	}
	o.do(`setDebtStrategy(strategy: avalanche)`)
	o.now = o.now.Add(31 * 24 * time.Hour)
	v = o.view()
	expect(t, v, true, "debts", "planLocked")
	expect(t, v, "avalanche", "profile", "debtStrategy")
	if len(v["debts"].(map[string]any)["items"].([]any)) != 2 {
		t.Fatal("borçlar yerinde kalmalı")
	}
}

// İnceleme hesabı ücretsiz plandadır: ödeme ekranına götüren kapıları görür (hedef sınırı, kilitli borç planı) ve
// yalnızca sohbet kotasından muaftır (me.aiQuota.limit null).
func TestReviewAccountSeesFreePlanGates(t *testing.T) {
	o := newFreeOpsUser(t)
	on := true
	if _, err := o.st.UpsertUser(context.Background(), store.ProviderApple, "free", store.Profile{ReviewAccount: &on}, now); err != nil {
		t.Fatal(err)
	}
	o.h = NewHandler(&Resolver{Store: o.st, Now: func() time.Time { return o.now },
		Billing: &billing.Service{Store: o.st, FreeAIMessagesPerMonth: 10, Now: func() time.Time { return o.now }}}, false)
	res := query(t, o.h, o.id, `{ me { plan aiQuota { limit } } }`, nil)
	if len(res.Errors) > 0 || get(res.Data, "me", "plan") != "FREE" || get(res.Data, "me", "aiQuota", "limit") != nil {
		t.Fatalf("inceleme hesabı: %+v %v", res.Errors, res.Data)
	}
	o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(uid(501), "Tatil", "1000.00"))
	o.premiumFails("goals", `addGoal(input: $in)`, "$in: GoalFormInput!", goalIn(uid(502), "Telefon", "500.00"))
	o.card(uid(2), "Kart", "8000.00")
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", loanIn(uid(3), "Kredi", "12000.00"))
	expect(t, v, true, "debts", "planLocked")
}
