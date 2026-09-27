package graph

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// İşlem mutasyonlarının iş kuralları. Referans an graph_test.go'daki now:
// 26 Eylül 2026 12:00 UTC (15:00 İstanbul).

// opsUser boş bir kullanıcı ve istenen ana göre çalışan sunucu açar.
type opsUser struct {
	t   *testing.T
	h   http.Handler
	st  store.Store
	id  store.ID
	now time.Time
}

func newOpsUser(t *testing.T) *opsUser { return newOpsUserOn(t, memstore.New()) }

// newOpsUserOn verilen depoda telefonu doğrulanmış yeni kullanıcı açar.
func newOpsUserOn(t *testing.T, st store.Store) *opsUser {
	t.Helper()
	u, err := st.UpsertUser(context.Background(), store.ProviderApple, "ops", store.Profile{DisplayName: "Ayşe Yılmaz"}, now)
	if err != nil {
		t.Fatal(err)
	}
	o := &opsUser{t: t, st: st, id: u.ID, now: now}
	// İş kuralı testleri birden çok hedef ve borç açar: ücretsiz planın sınırları limits_test.go'da.
	o.h = NewHandler(&Resolver{Store: st, Now: func() time.Time { return o.now }, AllFeatures: true}, false)
	return o
}

// opsCases iş kuralı testleri: bellek deposunda ve (ulaşılabiliyorsa) Mongo'da koşar.
var opsCases = []struct {
	name string
	run  func(t *testing.T, o *opsUser)
}{
	{"BakiyeEtkisi", testOpsBalanceEffects},
	{"TekrarlananIstek", testOpsIdempotentRetries},
	{"KullaniciYalitimi", testOpsUserIsolation},
	{"HedefTamamlanmaVeAy", testOpsGoalCompletionAndMonths},
	{"BorcOdemesiKapatir", testOpsDebtPaymentClosesDebt},
	{"HesapFormlari", testOpsAccountForms},
	{"HareketFormu", testOpsTransactionForm},
	{"TekrarlayanBaglantisi", testOpsRecurringLink},
	{"TekrarlayanVeBildirim", testOpsRecurringAndNotifications},
	{"Butceler", testOpsBudgets},
	{"AyArgumaniVeGecmis", testOpsMonthArgsAndHistory},
	{"ProfilPlanOnizleme", testOpsProfileStrategyAndPreviews},
	{"NetDegerKaydiVeToplamlar", testOpsNetWorthSnapshotAndTotals},
	{"KrediTakvimiIlerler", testOpsLoanSchedule},
	{"KartTakvimiIlerler", testOpsCardSchedule},
	{"TekrarlayanTarihiIlerler", testOpsRecurringAdvance},
	{"IkiHaftalikVeAydaIkiKez", testOpsRecurringNewFrequencies},
	{"FaizTabani", testOpsInterestBasis},
	{"AsgariOdemeUlkeKurali", testOpsMinimumPaymentRules},
	{"TutarAdimlariParaBirimine", testOpsCurrencySteps},
	{"KurDegisseDeBakiyeKaymaz", testOpsEffectPersisted},
}

func TestOps(t *testing.T) {
	for _, c := range opsCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newOpsUser(t)) })
	}
}

// Aynı kurallar gerçek Mongo'da (her durum için atılan bir yabidi_test_* veritabanı).
func TestOpsMongo(t *testing.T) {
	testMongo(t) // Mongo yoksa atlar
	for _, c := range opsCases {
		t.Run(c.name, func(t *testing.T) { c.run(t, newOpsUserOn(t, testMongo(t))) })
	}
}

// do işlemi çalıştırır; vars "ad: Tür" → değer.
func (o *opsUser) do(call string, vars ...any) map[string]any {
	o.t.Helper()
	decl, values := opVars(vars)
	return op(o.t, o.h, o.id, call, decl, values)
}

// fails işlemin hata kodunu ve alanını döndürür.
func (o *opsUser) fails(call string, vars ...any) (string, string) {
	o.t.Helper()
	decl, values := opVars(vars)
	return opFails(o.t, o.h, o.id, call, decl, values)
}

func (o *opsUser) view() map[string]any {
	o.t.Helper()
	return view(o.t, o.h, o.id)
}

// opVars ("$in: TransactionFormInput!", değer, ...) çiftlerini ayırır.
func opVars(vars []any) (string, map[string]any) {
	decl := ""
	values := map[string]any{}
	for i := 0; i+1 < len(vars); i += 2 {
		d := vars[i].(string)
		if decl != "" {
			decl += ", "
		}
		decl += d
		name := d[1:]
		for j, r := range name {
			if r == ':' {
				name = name[:j]
				break
			}
		}
		values[name] = vars[i+1]
	}
	return decl, values
}

func uid(n int) string { return fmt.Sprintf("1A2B3C4D-0000-4000-8000-%012d", n) }

func balanceOf(t *testing.T, v map[string]any, id string) string {
	t.Helper()
	a := find(v["accounts"], "id", id)
	if a == nil {
		t.Fatalf("hesap yok: %s", id)
	}
	return a["balance"].(string)
}

func (o *opsUser) bank(id, name, balance string) map[string]any {
	return o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{
		"id": id, "kind": "bank", "name": name, "institution": "Ziraat", "balance": balance})
}

func (o *opsUser) card(id, name, balance string) map[string]any {
	return o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{
		"id": id, "kind": "creditCard", "name": name, "institution": "Garanti BBVA", "balance": balance,
		"cardLimit": "10000.00", "statementDay": 30, "dueDay": 12, "monthlyInterestPercent": "4.25"})
}

func txIn(id, kind, amount, account string, extra map[string]any) map[string]any {
	in := map[string]any{"id": id, "title": "Hareket", "amount": amount, "kind": kind, "date": "2026-09-20T10:00:00+03:00"}
	if account != "" {
		in["accountID"] = account
	}
	if kind == "expense" {
		in["category"] = "market"
	}
	for k, v := range extra {
		in[k] = v
	}
	return in
}

func (o *opsUser) addTx(in map[string]any) map[string]any {
	return o.do(`addTransaction(input: $in)`, "$in: TransactionFormInput!", in)
}

// rawTx görünümdeki hareketi TransactionInput olarak (geri alma için).
func rawTx(t *testing.T, v map[string]any, id string) map[string]any {
	t.Helper()
	tx := find(v["transactions"], "id", id)
	if tx == nil {
		t.Fatalf("hareket yok: %s", id)
	}
	out := map[string]any{}
	for k, val := range tx {
		if val != nil {
			out[k] = val
		}
	}
	return out
}

func testOpsBalanceEffects(t *testing.T, o *opsUser) {
	bank, card, cash := uid(1), uid(2), uid(3)
	o.bank(bank, "Maaş", "1000.00")
	o.card(card, "Kart", "0.00")
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": cash, "kind": "cash", "name": "Cüzdan", "balance": "200.00"})
	// Dile bağlı varsayılan saklanmaz: kurum boş, not yok (uygulama "Nakit"/"Cash" diye gösterir).
	expect(t, find(v["accounts"], "id", cash), "", "institution")
	expect(t, find(v["accounts"], "id", cash), nil, "note")

	t1, t2, t3, t4 := uid(11), uid(12), uid(13), uid(14)
	v = o.addTx(txIn(t1, "expense", "100.00", bank, nil))
	expect(t, balanceOf(t, v, bank), "900.00")
	v = o.addTx(txIn(t2, "expense", "250.00", card, map[string]any{"category": "food"}))
	expect(t, balanceOf(t, v, card), "250.00") // kartta gider borcu artırır
	v = o.addTx(txIn(t3, "income", "50.00", bank, nil))
	expect(t, balanceOf(t, v, bank), "950.00")
	expect(t, find(v["transactions"], "id", t3), "income", "category")
	v = o.addTx(txIn(t4, "transfer", "300.00", bank, map[string]any{"toAccountID": card, "title": ""}))
	expect(t, balanceOf(t, v, bank), "650.00")
	expect(t, balanceOf(t, v, card), "-50.00")
	expect(t, find(v["transactions"], "id", t4), "Kart ödemesi", "title")

	// Düzenleme: eski etki geri alınır, yenisi uygulanır (tutar ve hesap değişti).
	v = o.do(`updateTransaction(input: $in)`, "$in: TransactionFormInput!", txIn(t1, "expense", "150.00", cash, nil))
	expect(t, balanceOf(t, v, bank), "750.00")
	expect(t, balanceOf(t, v, cash), "50.00")

	// Silme ve geri koyma.
	original := rawTx(t, v, t2)
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", t2)
	expect(t, balanceOf(t, v, card), "-300.00")
	v = o.do(`restoreTransaction(transaction: $tx)`, "$tx: TransactionInput!", original)
	expect(t, balanceOf(t, v, card), "-50.00")
	expect(t, find(v["transactions"], "id", t2), "food", "category")

	// Bölme bakiyeyi değiştirmez; geri alma eski hâle döner.
	part := uid(15)
	v = o.do(`splitTransaction(id: $id, parts: $p)`, "$id: ID!", t2, "$p: [SplitPartInput!]!", []any{
		map[string]any{"id": t2, "category": "market", "amount": "100.00"},
		map[string]any{"id": part, "category": "food", "amount": "150.00"},
	})
	expect(t, balanceOf(t, v, card), "-50.00")
	expect(t, find(v["transactions"], "id", t2), "100.00", "amount")
	expect(t, find(v["transactions"], "id", t2), "market", "category")
	expect(t, find(v["transactions"], "id", part), "150.00", "amount")
	expect(t, find(v["transactions"], "id", part), card, "accountID")
	v = o.do(`revertSplit(original: $o, partIDs: $ids)`, "$o: TransactionInput!", original, "$ids: [ID!]!", []any{part})
	expect(t, find(v["transactions"], "id", t2), "250.00", "amount")
	if find(v["transactions"], "id", part) != nil {
		t.Fatal("parça silinmeli")
	}
	expect(t, balanceOf(t, v, card), "-50.00")

	// Kopya bugünün tarihiyle.
	dup := uid(16)
	v = o.do(`duplicateTransaction(id: $id, newID: $n)`, "$id: ID!", t3, "$n: ID!", dup)
	expect(t, balanceOf(t, v, bank), "800.00")
	expect(t, find(v["transactions"], "id", dup), "2026-09-26T12:00:00Z", "date")
	expect(t, find(v["transactions"], "id", dup), "manual", "source")

	// Düzeltme tabanı kaydırır; sonraki hareketler üstüne işler.
	v = o.do(`adjustBalance(id: $id, balance: "1234.56")`, "$id: ID!", bank)
	expect(t, balanceOf(t, v, bank), "1234.56")
	if n := len(v["transactions"].([]any)); n != 5 {
		t.Fatalf("düzeltme hareket açmamalı: %d hareket", n)
	}
	v = o.addTx(txIn(uid(17), "expense", "34.56", bank, nil))
	expect(t, balanceOf(t, v, bank), "1200.00")

	// Hareketi olan hesap silinemez; olmayan silinir.
	if code, field := o.fails(`deleteAccount(id: $id)`, "$id: ID!", bank); code != "INVALID_INPUT" || field != "id" {
		t.Fatalf("hareketli hesap: %s %s", code, field)
	}
	empty := uid(4)
	o.bank(empty, "Boş", "10.00")
	v = o.do(`deleteAccount(id: $id)`, "$id: ID!", empty)
	if find(v["accounts"], "id", empty) != nil {
		t.Fatal("hesap silinmeli")
	}
	o.do(`deleteAccount(id: $id)`, "$id: ID!", empty) // tekrar: değişiklik yok

	// Arşivlenen hesap net değere girmez.
	before := get(v, "netWorth", "value")
	v = o.do(`setAccountArchived(id: $id, archived: true)`, "$id: ID!", cash)
	expect(t, find(v["accounts"], "id", cash), true, "isArchived")
	if get(v, "netWorth", "value") == before {
		t.Fatal("arşivlenen hesap net değerden çıkmalı")
	}
}

func testOpsIdempotentRetries(t *testing.T, o *opsUser) {
	bank, card := uid(1), uid(2)
	o.bank(bank, "Maaş", "1000.00")
	o.card(card, "Kart", "500.00")
	// Aynı hesap ikinci kez: değişiklik yok (bakiye ilk değerde kalır).
	v := o.bank(bank, "Maaş", "99999.00")
	expect(t, balanceOf(t, v, bank), "1000.00")

	tx := txIn(uid(11), "expense", "100.00", bank, nil)
	o.addTx(tx)
	v = o.addTx(tx)
	expect(t, balanceOf(t, v, bank), "900.00")
	v = o.do(`addTransactions(inputs: $in)`, "$in: [TransactionFormInput!]!", []any{tx, txIn(uid(12), "expense", "1.00", bank, nil)})
	expect(t, balanceOf(t, v, bank), "899.00")

	pay := map[string]any{"id": uid(13), "debtID": card, "amount": "200.00", "fromAccountID": bank}
	o.do(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", pay)
	v = o.do(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", pay)
	expect(t, balanceOf(t, v, bank), "699.00")
	expect(t, balanceOf(t, v, card), "300.00")

	goal := map[string]any{"id": uid(21), "name": "Tatil", "symbol": "sun.max", "target": "1000.00"}
	o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goal)
	o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", goal)
	add := func() map[string]any {
		return o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "250.00")`, "$g: ID!", uid(21), "$c: ID!", uid(22))
	}
	add()
	v = add()
	expect(t, find(v["goals"], "id", uid(21)), "250.00", "saved")
	if n := len(v["goals"].([]any)); n != 1 {
		t.Fatalf("hedef çoğalmamalı: %d", n)
	}

	o.do(`createDefaultBudgets(total: "10000.00")`)
	v = o.do(`createDefaultBudgets(total: "50000.00")`)
	if n := len(v["budgets"].([]any)); n != 10 {
		t.Fatalf("varsayılan bütçe: %d", n)
	}
	expect(t, v, "10000.00", "budget", "limitTotal")

	parts := []any{
		map[string]any{"id": uid(11), "category": "market", "amount": "40.00"},
		map[string]any{"id": uid(14), "category": "food", "amount": "60.00"},
	}
	o.do(`splitTransaction(id: $id, parts: $p)`, "$id: ID!", uid(11), "$p: [SplitPartInput!]!", parts)
	v = o.do(`splitTransaction(id: $id, parts: $p)`, "$id: ID!", uid(11), "$p: [SplitPartInput!]!", parts)
	if n := len(v["transactions"].([]any)); n != 4 {
		t.Fatalf("bölme tekrarı hareket eklememeli: %d", n)
	}
	expect(t, balanceOf(t, v, bank), "699.00")

	o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(12))
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(12))
	expect(t, balanceOf(t, v, bank), "700.00")
	o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(99)) // hiç olmayan

	rec := map[string]any{"id": uid(31), "title": "Kira", "amount": "100.00", "category": "home", "frequency": "monthly", "nextDate": "2026-10-05T12:00:00+03:00"}
	o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", rec)
	v = o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", rec)
	if n := len(v["recurring"].([]any)); n != 1 {
		t.Fatalf("tekrarlayan çoğalmamalı: %d", n)
	}
}

func testOpsUserIsolation(t *testing.T, a *opsUser) {
	b := &opsUser{t: t, st: a.st, h: a.h}
	ub, _ := a.st.UpsertUser(context.Background(), store.ProviderGoogle, "other", store.Profile{}, now)
	b.id, b.now = ub.ID, now

	bank, tx, goal := uid(1), uid(11), uid(21)
	a.bank(bank, "A'nın hesabı", "1000.00")
	a.addTx(txIn(tx, "expense", "100.00", bank, nil))
	a.do(`addGoal(input: $in)`, "$in: GoalFormInput!", map[string]any{"id": goal, "name": "Hedef", "symbol": "star", "target": "500.00"})

	v := b.view()
	for _, list := range []string{"accounts", "transactions", "goals"} {
		if n := len(v[list].([]any)); n != 0 {
			t.Fatalf("B, A'nın %s kaydını görmemeli: %d", list, n)
		}
	}
	for _, c := range []struct{ call, decl string }{
		{`updateTransaction(input: $x)`, "$x: TransactionFormInput!"},
		{`setTransactionCategory(id: $x, category: food)`, "$x: ID!"},
		{`adjustBalance(id: $x, balance: "1.00")`, "$x: ID!"},
		{`addMoneyToGoal(goalID: $x, contributionID: "` + uid(22) + `", amount: "1.00")`, "$x: ID!"},
	} {
		var arg any = map[string]any{"id": tx, "title": "", "amount": "1.00", "kind": "expense", "category": "food", "date": "2026-09-20T10:00:00+03:00"}
		switch c.decl {
		case "$x: ID!":
			arg = map[string]string{"setTransactionCategory": tx, "adjustBalance": bank, "addMoneyToGoal": goal}[c.call[:len(c.call)-len(c.call[indexOf(c.call, '('):])]]
		}
		if code, _ := b.fails(c.call, c.decl, arg); code != "NOT_FOUND" {
			t.Fatalf("%s: %s, NOT_FOUND bekleniyordu", c.call, code)
		}
	}
	b.do(`deleteTransaction(id: $id)`, "$id: ID!", tx)
	b.do(`deleteAccount(id: $id)`, "$id: ID!", bank)
	// Aynı UUID B için ayrı kayıt.
	vb := b.bank(bank, "B'nin hesabı", "5.00")
	expect(t, balanceOf(t, vb, bank), "5.00")

	va := a.view()
	expect(t, balanceOf(t, va, bank), "900.00")
	expect(t, find(va["accounts"], "id", bank), "A'nın hesabı", "name")
	if n := len(va["transactions"].([]any)); n != 1 {
		t.Fatalf("A'nın hareketi silinmemeli: %d", n)
	}
}

func indexOf(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return len(s)
}

func testOpsGoalCompletionAndMonths(t *testing.T, o *opsUser) {
	goal := uid(21)
	o.do(`addGoal(input: $in)`, "$in: GoalFormInput!", map[string]any{"id": goal, "name": "Telefon", "symbol": "iphone",
		"target": "1000.00", "deadline": "2027-03-31T12:00:00+03:00"})
	v := o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "600.00")`, "$g: ID!", goal, "$c: ID!", uid(22))
	g := find(v["goals"], "id", goal)
	expect(t, g, "600.00", "saved")
	expect(t, g, nil, "completedAt")
	st := find(get(v, "goalsOverview", "items"), "goalID", goal)
	expect(t, st, false, "isCompleted")
	expect(t, st, 6, "monthsLeft")          // 26 Eyl → 31 Mar
	expect(t, st, "67.00", "monthlyNeeded") // 400 / 6 = 66,67 → 67
	expect(t, st, 60, "progressPercent")

	v = o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "400.00")`, "$g: ID!", goal, "$c: ID!", uid(23))
	g = find(v["goals"], "id", goal)
	expect(t, g, "2026-09-26T12:00:00Z", "completedAt")
	expect(t, find(get(v, "goalsOverview", "items"), "goalID", goal), true, "isCompleted")
	expect(t, v, 1, "goalsOverview", "completedCount")

	// Geri alma: hedef artık tamam değil.
	v = o.do(`removeGoalContribution(goalID: $g, contributionID: $c)`, "$g: ID!", goal, "$c: ID!", uid(23))
	g = find(v["goals"], "id", goal)
	expect(t, g, "600.00", "saved")
	expect(t, g, nil, "completedAt")
	expect(t, g, "600.00", "savedThisMonth")
	o.do(`removeGoalContribution(goalID: $g, contributionID: $c)`, "$g: ID!", goal, "$c: ID!", uid(23)) // tekrar

	// Ay değişince bu ayki birikim 0'dan başlar; eski aydaki eklemeyi geri almak bu ayı etkilemez.
	o.now = time.Date(2026, 10, 3, 12, 0, 0, 0, time.UTC)
	v = o.view()
	expect(t, find(v["goals"], "id", goal), "0.00", "savedThisMonth")
	expect(t, v, "0.00", "goalsOverview", "savedThisMonth")
	v = o.do(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "100.00")`, "$g: ID!", goal, "$c: ID!", uid(24))
	expect(t, find(v["goals"], "id", goal), "100.00", "savedThisMonth")
	v = o.do(`removeGoalContribution(goalID: $g, contributionID: $c)`, "$g: ID!", goal, "$c: ID!", uid(22))
	g = find(v["goals"], "id", goal)
	expect(t, g, "100.00", "saved")
	expect(t, g, "100.00", "savedThisMonth")

	// Doğrulama.
	if code, field := o.fails(`addGoal(input: $in)`, "$in: GoalFormInput!", map[string]any{"id": uid(25), "name": "X", "symbol": "x",
		"target": "10.00", "deadline": "2026-10-03T20:00:00+03:00"}); code != "INVALID_INPUT" || field != "input.deadline" {
		t.Fatalf("bugünkü tarih: %s %s", code, field)
	}
	if code, field := o.fails(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "0")`, "$g: ID!", goal, "$c: ID!", uid(26)); code != "INVALID_INPUT" || field != "amount" {
		t.Fatalf("sıfır ekleme: %s %s", code, field)
	}
	if code, field := o.fails(`addMoneyToGoal(goalID: $g, contributionID: $c, amount: "1")`, "$g: ID!", uid(99), "$c: ID!", uid(26)); code != "NOT_FOUND" || field != "goalID" {
		t.Fatalf("olmayan hedef: %s %s", code, field)
	}
	v = o.do(`deleteGoal(id: $id)`, "$id: ID!", goal)
	if len(v["goals"].([]any)) != 0 {
		t.Fatal("hedef silinmeli")
	}
}

func testOpsDebtPaymentClosesDebt(t *testing.T, o *opsUser) {
	bank, person := uid(1), uid(2)
	o.bank(bank, "Maaş", "10000.00")
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": person, "kind": "person", "name": "Ablam", "balance": "3000.00"})
	a := find(v["accounts"], "id", person)
	expect(t, a, "", "institution")
	expect(t, a, nil, "note")
	expect(t, a, "3000.00", "originalBalance")

	res := query(t, o.h, o.id, `query($d: ID!, $f: ID!) { paymentPreview(debtID: $d, amount: "3000.00", fromAccountID: $f) {
		debtRemaining closesDebt sourceRemaining insufficientFunds } }`, map[string]any{"d": person, "f": bank})
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	p := res.Data["paymentPreview"]
	expect(t, p, "0.00", "debtRemaining")
	expect(t, p, true, "closesDebt")
	expect(t, p, "7000.00", "sourceRemaining")
	expect(t, p, false, "insufficientFunds")

	pay := uid(11)
	v = o.do(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", map[string]any{"id": pay, "debtID": person, "amount": "3000.00", "fromAccountID": bank})
	expect(t, balanceOf(t, v, person), "0.00")
	expect(t, balanceOf(t, v, bank), "7000.00")
	tx := find(v["transactions"], "id", pay)
	expect(t, tx, "Ablam ödemesi", "title")
	expect(t, tx, "transfer", "kind")
	expect(t, tx, "other", "category")
	d := find(get(v, "debts", "items"), "accountID", person)
	expect(t, d, true, "isClosed")
	expect(t, d, "3000.00", "closedAmount")
	expect(t, d, 1.0, "paidRatio")
	expect(t, v, 1, "debts", "closedCount")
	expect(t, v, "0.00", "debts", "liabilitiesTotal")

	// Geri alma: ödeme hareketi silinir, borç yeniden açılır.
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", pay)
	expect(t, balanceOf(t, v, person), "3000.00")
	expect(t, find(get(v, "debts", "items"), "accountID", person), false, "isClosed")

	if code, field := o.fails(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", map[string]any{"id": uid(12), "debtID": bank, "amount": "1.00"}); code != "INVALID_INPUT" || field != "input.debtID" {
		t.Fatalf("varlığa ödeme: %s %s", code, field)
	}
}

func testOpsAccountForms(t *testing.T, o *opsUser) {
	card := uid(1)
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": card, "kind": "creditCard", "name": "Bonus",
		"institution": "Garanti BBVA", "lastFour": "4821", "balance": "5000.00", "cardLimit": "20000.00", "dueDay": 12})
	a := find(v["accounts"], "id", card)
	expect(t, a, "1000.00", "minimumPayment") // oran yazılmadı: Türkiye kuralı, limit 50.000'e kadar %20
	expect(t, a, nil, "minimumPaymentPercent")
	expect(t, a, "5000.00", "nextPaymentAmount")
	expect(t, a, "5000.00", "originalBalance")
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate") // 12'si, bugünden sonraki ilk
	expect(t, a, 1, "statementDay")

	// Düzenleme: bakiye ve oran değişti, son ödeme günü aynı kaldı.
	edit := map[string]any{"id": card, "kind": "creditCard", "name": "Bonus", "institution": "Garanti BBVA", "lastFour": "4821",
		"balance": "7000.00", "cardLimit": "20000.00", "dueDay": 12, "minimumPaymentPercent": "10", "statementDay": 30}
	v = o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", edit)
	a = find(v["accounts"], "id", card)
	expect(t, a, "7000.00", "balance")
	expect(t, a, "700.00", "minimumPayment")
	expect(t, a, "7000.00", "nextPaymentAmount")
	expect(t, a, "7000.00", "originalBalance")
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, 30, "statementDay")
	edit["balance"] = "6000.00"
	v = o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", edit)
	expect(t, find(v["accounts"], "id", card), "7000.00", "originalBalance") // en büyüğü kalır
	expect(t, find(v["accounts"], "id", card), "600.00", "minimumPayment")

	loan := uid(2)
	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": loan, "kind": "loan", "name": "İhtiyaç",
		"institution": "Akbank", "balance": "30000.00", "remainingInstallments": 12, "installmentAmount": "2750.00", "dueDay": 5,
		"monthlyInterestPercent": "3.19"})
	a = find(v["accounts"], "id", loan)
	expect(t, a, 0, "installmentsPaid")
	expect(t, a, 12, "installmentsTotal")
	expect(t, a, "2750.00", "minimumPayment")
	expect(t, a, "2750.00", "nextPaymentAmount")
	expect(t, a, "2026-10-05T09:00:00Z", "nextPaymentDate")
	expect(t, a, "30000.00", "originalBalance")

	inv := uid(3)
	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": inv, "kind": "investment", "name": "Fon", "balance": "1000.00"})
	expect(t, find(v["accounts"], "id", inv), "", "institution")
	expect(t, find(v["accounts"], "id", inv), true, "isManual")

	// Yatırım değeri: bu ayki değişim ay başı değerine göre yeniden hesaplanır.
	restore := map[string]any{"id": inv, "name": "Fon", "institution": "Aracı kurum", "kind": "investment", "balance": "32600.00",
		"currency": "TRY", "monthChangePercent": 2.4, "connectionBroken": false, "isManual": true, "isArchived": false}
	o.do(`restoreAccount(account: $a)`, "$a: AccountInput!", restore)
	v = o.do(`adjustBalance(id: $id, balance: "33000.00")`, "$id: ID!", inv)
	a = find(v["accounts"], "id", inv)
	expect(t, a, "33000.00", "balance")
	if pct := a["monthChangePercent"].(float64); math.Abs(pct-3.6564336) > 1e-6 { // 33.000 / 31.835,94 − 1
		t.Fatalf("monthChangePercent: %v", pct)
	}
	expect(t, find(v["accountStats"], "accountID", inv), "31835.94", "monthStartValue")
	// Geri alma bakiye ve yüzdeyi birebir koyar.
	v = o.do(`restoreAccount(account: $a)`, "$a: AccountInput!", restore)
	expect(t, find(v["accounts"], "id", inv), 2.4, "monthChangePercent")
	expect(t, find(v["accounts"], "id", inv), "32600.00", "balance")

	// Bağlantı ve arşiv.
	restoreBroken := map[string]any{"id": uid(4), "name": "Kredi", "institution": "Akbank", "kind": "bank", "balance": "1.00",
		"currency": "TRY", "connectionBroken": true, "isManual": false, "isArchived": false}
	o.do(`restoreAccount(account: $a)`, "$a: AccountInput!", restoreBroken)
	v = o.do(`reconnectAccount(id: $id)`, "$id: ID!", uid(4))
	expect(t, find(v["accounts"], "id", uid(4)), false, "connectionBroken")

	// Doğrulama.
	for _, c := range []struct {
		in    map[string]any
		field string
	}{
		{map[string]any{"id": uid(5), "kind": "creditCard", "name": "K", "institution": "B", "balance": "30000.00", "cardLimit": "20000.00"}, "input.balance"},
		{map[string]any{"id": uid(5), "kind": "creditCard", "name": "K", "institution": "B", "balance": "1.00"}, "input.cardLimit"},
		{map[string]any{"id": uid(5), "kind": "creditCard", "name": "K", "institution": "B", "balance": "1.00", "cardLimit": "10.00", "minimumPaymentPercent": "0"}, "input.minimumPaymentPercent"},
		{map[string]any{"id": uid(5), "kind": "bank", "name": "K", "balance": "1.00"}, "input.institution"},
		{map[string]any{"id": uid(5), "kind": "bank", "name": " ", "institution": "B", "balance": "1.00"}, "input.name"},
		{map[string]any{"id": uid(5), "kind": "bank", "name": "K", "institution": "B", "lastFour": "12a4", "balance": "1.00"}, "input.lastFour"},
		{map[string]any{"id": uid(5), "kind": "cash", "name": "K", "balance": "-1.00"}, "input.balance"},
		{map[string]any{"id": uid(5), "kind": "loan", "name": "K", "institution": "B", "balance": "100.00", "installmentAmount": "10.00"}, "input.remainingInstallments"},
		{map[string]any{"id": uid(5), "kind": "loan", "name": "K", "institution": "B", "balance": "100.00", "remainingInstallments": 2, "installmentAmount": "10.00", "monthlyInterestPercent": "25"}, "input.monthlyInterestPercent"},
		{map[string]any{"id": uid(5), "kind": "person", "name": "K", "balance": "0.00"}, "input.balance"},
		{map[string]any{"id": "yok", "kind": "cash", "name": "K", "balance": "1.00"}, "input.id"},
	} {
		if code, field := o.fails(`addAccount(input: $in)`, "$in: AccountFormInput!", c.in); code != "INVALID_INPUT" || field != c.field {
			t.Fatalf("%v: %s %s, beklenen %s", c.in, code, field, c.field)
		}
	}
	edit["kind"] = "bank"
	if code, field := o.fails(`updateAccount(input: $in)`, "$in: AccountFormInput!", edit); code != "INVALID_INPUT" || field != "input.kind" {
		t.Fatalf("tür değişimi: %s %s", code, field)
	}
	if code, field := o.fails(`adjustBalance(id: $id, balance: "-5")`, "$id: ID!", inv); code != "INVALID_INPUT" || field != "balance" {
		t.Fatalf("eksi düzeltme: %s %s", code, field)
	}
}

func testOpsTransactionForm(t *testing.T, o *opsUser) {
	bank, card, loan := uid(1), uid(2), uid(3)
	o.bank(bank, "Maaş", "1000.00")
	o.card(card, "Bonus", "0.00")
	o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": loan, "kind": "loan", "name": "Kredi",
		"institution": "Akbank", "balance": "5000.00", "remainingInstallments": 10, "installmentAmount": "500.00"})

	// Taksit: toplam taksite bölünür, düzenleme formu için toplam geri döner.
	inst := uid(11)
	v := o.addTx(txIn(inst, "expense", "1000.00", card, map[string]any{"installments": 3}))
	tx := find(v["transactions"], "id", inst)
	expect(t, tx, "333.33", "amount")
	expect(t, tx, 1, "installmentCurrent")
	expect(t, tx, 3, "installmentTotal")
	expect(t, find(v["txExtras"], "id", inst), "999.99", "installmentTotalAmount")
	expect(t, balanceOf(t, v, card), "333.33")

	// Boş başlık ve zorunlu kategori.
	v = o.addTx(txIn(uid(12), "expense", "10.00", bank, map[string]any{"title": " ", "category": "food"}))
	expect(t, find(v["transactions"], "id", uid(12)), "Yeme-içme", "title")
	v = o.addTx(txIn(uid(13), "income", "10.00", bank, map[string]any{"title": "", "category": "food"}))
	expect(t, find(v["transactions"], "id", uid(13)), "Gelir", "title")
	expect(t, find(v["transactions"], "id", uid(13)), "income", "category")
	v = o.addTx(txIn(uid(14), "transfer", "10.00", bank, map[string]any{"title": "", "toAccountID": loan}))
	expect(t, find(v["transactions"], "id", uid(14)), "Kredi ödemesi", "title")
	expect(t, find(v["transactions"], "id", uid(14)), "other", "category")
	o.bank(uid(4), "Birikim", "0.00")
	v = o.addTx(txIn(uid(15), "transfer", "10.00", bank, map[string]any{"title": "", "toAccountID": uid(4)}))
	expect(t, find(v["transactions"], "id", uid(15)), "Birikim transferi", "title")

	// Döviz: TL karşılığı sunucu kuruyla (USD 46,20), bakiyeye TL girer.
	v = o.addTx(txIn(uid(16), "expense", "10.00", bank, map[string]any{"currency": "USD"}))
	expect(t, find(v["transactions"], "id", uid(16)), "462.00", "approxTRY")
	expect(t, balanceOf(t, v, bank), "518.00") // 1000 − 10 + 10 − 10 − 10 − 462

	// Doğrulama.
	for _, c := range []struct {
		in    map[string]any
		field string
	}{
		{txIn(uid(20), "expense", "10.00", bank, map[string]any{"installments": 3}), "input.installments"},
		{txIn(uid(20), "expense", "10.00", bank, map[string]any{"category": nil}), "input.category"},
		{txIn(uid(20), "expense", "0", bank, nil), "input.amount"},
		{txIn(uid(20), "transfer", "10.00", bank, map[string]any{"toAccountID": bank}), "input.toAccountID"},
		{txIn(uid(20), "transfer", "10.00", "", map[string]any{"toAccountID": bank}), "input.accountID"},
		{txIn(uid(20), "income", "10.00", card, nil), "input.accountID"},
		{txIn(uid(20), "expense", "10.00", loan, nil), "input.accountID"},
		{txIn(uid(20), "expense", "10.00", uid(98), nil), "input.accountID"},
		{txIn(uid(20), "expense", "10.00", bank, map[string]any{"currency": "XYZ"}), "input.currency"},
		{txIn(uid(20), "expense", "10.00", card, map[string]any{"installmentCurrent": 4, "installmentTotal": 3}), "input.installmentCurrent"},
	} {
		if code, field := o.fails(`addTransaction(input: $in)`, "$in: TransactionFormInput!", c.in); code != "INVALID_INPUT" || field != c.field {
			t.Fatalf("%v: %s %s, beklenen %s", c.in, code, field, c.field)
		}
	}
	// Skaler hatası da INVALID_INPUT ve alan adıyla döner.
	if code, field := o.fails(`addTransaction(input: $in)`, "$in: TransactionFormInput!", txIn(uid(20), "expense", "12,5", bank, nil)); code != "INVALID_INPUT" || field != "input.amount" {
		t.Fatalf("ondalık biçimi: %s %s", code, field)
	}
	if code, field := o.fails(`adjustBalance(id: $id, balance: "abc")`, "$id: ID!", bank); code != "INVALID_INPUT" || field != "balance" {
		t.Fatalf("argüman biçimi: %s %s", code, field)
	}
	// Arşivdeki hesap yeni harekette seçilemez; eski hareketin düzenlemesinde kalabilir.
	o.do(`setAccountArchived(id: $id, archived: true)`, "$id: ID!", uid(4))
	if code, field := o.fails(`addTransaction(input: $in)`, "$in: TransactionFormInput!", txIn(uid(21), "income", "1.00", uid(4), nil)); code != "INVALID_INPUT" || field != "input.accountID" {
		t.Fatalf("arşivdeki hesap: %s %s", code, field)
	}
	o.do(`updateTransaction(input: $in)`, "$in: TransactionFormInput!", txIn(uid(15), "transfer", "11.00", bank, map[string]any{"toAccountID": uid(4)}))

	// Kategori, gözden geçirme, fiş.
	v = o.do(`setTransactionCategory(id: $id, category: health)`, "$id: ID!", uid(12))
	expect(t, find(v["transactions"], "id", uid(12)), "health", "category")
	if code, _ := o.fails(`setTransactionCategory(id: $id, category: food)`, "$id: ID!", uid(13)); code != "INVALID_INPUT" {
		t.Fatalf("gelirin kategorisi: %s", code)
	}
	v = o.do(`setReceiptMatched(id: $id, matched: true)`, "$id: ID!", uid(12))
	expect(t, find(v["transactions"], "id", uid(12)), true, "receiptMatched")
	v = o.do(`markTransactionReviewed(id: $id)`, "$id: ID!", uid(12))
	expect(t, find(v["transactions"], "id", uid(12)), false, "needsReview")

	// Önizleme: taksit, TL karşılığı, ekstre ayı.
	res := query(t, o.h, o.id, `query($c: ID!) { transactionPreview(input: {kind: expense, amount: "1000.00", accountID: $c,
		date: "2026-09-26T10:00:00+03:00", installments: 3, currency: "EUR"}) { installments installmentAmount approxTRY fxRate statementMonth } }`,
		map[string]any{"c": card})
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	p := res.Data["transactionPreview"]
	expect(t, p, 3, "installments")
	expect(t, p, "333.33", "installmentAmount")
	expect(t, p, "16699.83", "approxTRY") // 333,33 × 50,10
	expect(t, p, "50.10", "fxRate")
	expect(t, p, "2026-10", "statementMonth") // 26 ≤ kesim 30: Eylül kesimi, Ekim ekstresi
	res = query(t, o.h, o.id, `query($c: ID!) { transactionPreview(input: {kind: expense, accountID: $c, date: "2026-09-26T10:00:00+03:00"}) {
		installmentAmount statementMonth } }`, map[string]any{"c": card})
	expect(t, res.Data["transactionPreview"], "0.00", "installmentAmount")
}

func testOpsRecurringLink(t *testing.T, o *opsUser) {
	bank := uid(1)
	o.bank(bank, "Maaş", "1000.00")

	// Tekrarlayan işaretli hareket: eşleşen seri yoksa aylık seri açılır (kimliği istemciden).
	tx, series := uid(11), uid(31)
	in := txIn(tx, "expense", "450.00", bank, map[string]any{"title": "İnternet", "category": "bills", "isRecurring": true, "recurringID": series,
		"date": "2026-09-15T09:00:00+03:00"})
	v := o.addTx(in)
	r := find(v["recurring"], "id", series)
	if r == nil {
		t.Fatalf("seri açılmalı: %v", v["recurring"])
	}
	expect(t, r, "İnternet", "title")
	expect(t, r, "450.00", "amount")
	expect(t, r, "monthly", "frequency")
	expect(t, r, "2026-10-15T06:00:00Z", "nextDate") // bugünden sonraki ilk aylık tekrar
	expect(t, find(get(v, "recurringOverview", "items"), "recurringID", series), "paid", "state")

	// İşareti kaldırmak seriyi siler; geri almak aynı kimlikle açar.
	v = o.do(`setTransactionRecurring(id: $id, isRecurring: false)`, "$id: ID!", tx)
	if len(v["recurring"].([]any)) != 0 {
		t.Fatal("seri silinmeli")
	}
	v = o.do(`setTransactionRecurring(id: $id, isRecurring: true, recurringID: $r)`, "$id: ID!", tx, "$r: ID!", series)
	expect(t, find(v["recurring"], "id", series), "İnternet", "title")

	// Başlığı seriyle eşleşen ikinci işaretli hareket yeni seri açmaz.
	in2 := txIn(uid(12), "expense", "450.00", bank, map[string]any{"title": "İnternet faturası", "category": "bills", "isRecurring": true, "recurringID": uid(32)})
	v = o.addTx(in2)
	if len(v["recurring"].([]any)) != 1 {
		t.Fatalf("eşleşen seri varken yenisi açılmamalı: %v", v["recurring"])
	}

	// Düzenlemede işaret kalkarsa eşleşen seri silinir.
	in["isRecurring"] = false
	v = o.do(`updateTransaction(input: $in)`, "$in: TransactionFormInput!", in)
	if len(v["recurring"].([]any)) != 0 {
		t.Fatal("düzenlemede seri silinmeli")
	}
}

func testOpsRecurringAndNotifications(t *testing.T, o *opsUser) {
	base := map[string]any{"title": "Spor", "amount": "100.00", "category": "health", "frequency": "monthly", "nextDate": "2026-09-28T12:00:00+03:00"}
	add := func(id string, over map[string]any) map[string]any {
		in := map[string]any{"id": id}
		for k, v := range base {
			in[k] = v
		}
		for k, v := range over {
			in[k] = v
		}
		return o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", in)
	}
	add(uid(1), nil)
	add(uid(2), map[string]any{"title": "Temizlik", "amount": "50.00", "category": "home", "frequency": "weekly"})
	v := add(uid(3), map[string]any{"title": "Sigorta", "amount": "1200.00", "category": "other", "frequency": "yearly", "isSubscription": true})
	expect(t, v, "400.00", "recurringOverview", "monthlyTotal") // 100 + 50 × 4 + 1200 / 12
	expect(t, v, 3, "recurringOverview", "activeCount")
	s := find(get(v, "recurringOverview", "items"), "recurringID", uid(1))
	expect(t, s, "upcoming", "state")
	expect(t, s, 2, "daysLeft")
	expect(t, s, "warning", "dueTone")

	v = o.do(`setRecurringPaused(id: $id, paused: true)`, "$id: ID!", uid(3))
	expect(t, v, "300.00", "recurringOverview", "monthlyTotal")
	expect(t, find(get(v, "recurringOverview", "items"), "recurringID", uid(3)), "paused", "state")

	original := find(v["recurring"], "id", uid(1))
	upd := map[string]any{"id": uid(1)}
	for k, val := range base {
		upd[k] = val
	}
	upd["amount"] = "120.00"
	v = o.do(`updateRecurring(input: $in)`, "$in: RecurringFormInput!", upd)
	expect(t, find(v["recurring"], "id", uid(1)), "120.00", "amount")
	v = o.do(`restoreRecurring(recurring: $r)`, "$r: RecurringPaymentInput!", original)
	expect(t, find(v["recurring"], "id", uid(1)), "100.00", "amount")
	v = o.do(`deleteRecurring(id: $id)`, "$id: ID!", uid(2))
	if find(v["recurring"], "id", uid(2)) != nil {
		t.Fatal("silinmeli")
	}
	if code, field := o.fails(`addRecurring(input: $in)`, "$in: RecurringFormInput!", map[string]any{"id": uid(4), "title": "Maaş", "amount": "1.00",
		"category": "market", "frequency": "monthly", "nextDate": "2026-10-01T09:00:00+03:00", "isIncome": true}); code != "INVALID_INPUT" || field != "input.category" {
		t.Fatalf("gelir kategorisi: %s %s", code, field)
	}

	// Bildirimler (sunucu üretir; bağlantı taşır).
	link := "yabidi://budget"
	n1, n2 := store.Notification{ID: uid(51), Title: "Bütçe", Body: "%80", Date: now, Kind: "budget", Tone: "warning", Link: &link},
		store.Notification{ID: uid(52), Title: "Ödeme", Body: "Yarın", Date: now, Kind: "payment", Tone: "warning"}
	if _, _, err := o.st.ApplyFinanceChanges(context.Background(), o.id, store.FinanceChanges{UpsertNotifications: []store.Notification{n1, n2}}, now); err != nil {
		t.Fatal(err)
	}
	v = o.view()
	expect(t, v, 2, "dashboard", "unreadNotificationCount")
	expect(t, find(v["notifications"], "id", uid(51)), link, "link")
	v = o.do(`markNotificationRead(id: $id)`, "$id: ID!", uid(51))
	expect(t, v, 1, "dashboard", "unreadNotificationCount")
	v = o.do(`markAllNotificationsRead`)
	expect(t, v, 0, "dashboard", "unreadNotificationCount")
	v = o.do(`deleteNotification(id: $id)`, "$id: ID!", uid(52))
	if len(v["notifications"].([]any)) != 1 {
		t.Fatal("bildirim silinmeli")
	}
	o.do(`markNotificationRead(id: $id)`, "$id: ID!", uid(52)) // silinmiş: değişiklik yok
}

func testOpsBudgets(t *testing.T, o *opsUser) {
	v := o.do(`createDefaultBudgets(total: "37500.00")`)
	lines := get(v, "budget", "lines").([]any)
	if len(lines) != 10 {
		t.Fatalf("varsayılan bütçe sayısı: %d", len(lines))
	}
	expect(t, v, "37500.00", "budget", "limitTotal")
	expect(t, lines, "home", 0, "category")
	expect(t, lines, "11200.00", 0, "limit") // pay 50'ye yuvarlanır, kalan eve
	expect(t, lines, "1900.00", 6, "limit")  // eğlence %5 = 1.875 → 1.900

	v = o.do(`setBudget(category: market, limit: "5000")`)
	expect(t, find(get(v, "budget", "lines"), "category", "market"), "5000.00", "limit")
	v = o.do(`setBudget(category: home, limit: "11200.00", isFixed: true)`)
	expect(t, find(get(v, "budget", "lines"), "category", "home"), true, "isFixed")
	v = o.do(`deleteBudget(category: education)`)
	if find(get(v, "budget", "lines"), "category", "education") != nil {
		t.Fatal("bütçe silinmeli")
	}
	v = o.do(`setBudget(category: education, limit: "900")`)
	expect(t, find(get(v, "budget", "lines"), "category", "education"), "900.00", "limit")

	// Kurulumda toplam değişince sabitler korunarak dağıtılır.
	v = o.do(`rescaleBudgets(total: "40000")`)
	expect(t, v, "40000.00", "budget", "limitTotal")
	expect(t, find(get(v, "budget", "lines"), "category", "home"), "11200.00", "limit")

	if code, field := o.fails(`setBudget(category: income, limit: "1")`); code != "INVALID_INPUT" || field != "category" {
		t.Fatalf("gelir bütçesi: %s %s", code, field)
	}
	if code, field := o.fails(`setBudget(category: food, limit: "0")`); code != "INVALID_INPUT" || field != "limit" {
		t.Fatalf("sıfır limit: %s %s", code, field)
	}
	if code, field := o.fails(`createDefaultBudgets(total: "-1")`); code != "INVALID_INPUT" || field != "total" {
		t.Fatalf("eksi toplam: %s %s", code, field)
	}
}

func testOpsMonthArgsAndHistory(t *testing.T, o *opsUser) {
	bank := uid(1)
	o.bank(bank, "Maaş", "1000.00")
	o.do(`setBudget(category: market, limit: "500")`)
	o.addTx(txIn(uid(11), "expense", "400.00", bank, map[string]any{"date": "2026-08-10T10:00:00+03:00"}))
	o.addTx(txIn(uid(12), "income", "2000.00", bank, map[string]any{"date": "2026-08-01T10:00:00+03:00", "category": "income"}))
	o.addTx(txIn(uid(13), "expense", "100.00", bank, map[string]any{"date": "2026-09-10T10:00:00+03:00"}))

	res := query(t, o.h, o.id, `{ financeView {
		aug: budget(month: "2026-08") { month spentTotal daysLeft lines { spent state } }
		oct: budget(month: "2026-10") { daysLeft spentTotal }
		augSummary: monthSummary(month: "2026-08") { month income expense net savingsRate netWorth }
		sep: spending { category amount previousAmount change share }
		history { month income expense netWorth }
		monthSummary { expenseChange }
	} }`, nil)
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	v := res.Data["financeView"]
	expect(t, v, "400.00", "aug", "spentTotal")
	expect(t, v, "warning", "aug", "lines", 0, "state") // 400 / 500 = %80
	expect(t, v, 0, "aug", "daysLeft")
	expect(t, v, 31, "oct", "daysLeft")
	expect(t, v, "2000.00", "augSummary", "income")
	expect(t, v, "1600.00", "augSummary", "net")
	expect(t, v, 0.8, "augSummary", "savingsRate")
	expect(t, v, "2600.00", "augSummary", "netWorth") // bugünkü 2.500 − Eylül akışı (−100)
	market := find(get(v, "sep"), "category", "market")
	expect(t, market, "100.00", "amount")
	expect(t, market, "400.00", "previousAmount")
	expect(t, market, -0.75, "change")
	expect(t, market, 1.0, "share")
	expect(t, v, "2026-08", "history", 0, "month")
	expect(t, v, "2600.00", "history", 0, "netWorth")
	expect(t, v, -0.75, "monthSummary", "expenseChange")

	res = query(t, o.h, o.id, `{ financeView { budget(month: "2026-13") { month } } }`, nil)
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "INVALID_INPUT" || res.Errors[0].Extensions["field"] != "month" {
		t.Fatalf("geçersiz ay: %+v", res.Errors)
	}
}

func testOpsProfileStrategyAndPreviews(t *testing.T, o *opsUser) {
	v := o.view()
	expect(t, v, "Ayşe", "profile", "userName") // girişteki adın ilk kelimesi
	expect(t, v, "TRY", "profile", "baseCurrency")

	v = o.do(`updateProfile(input: {userName: " Ayşe Y. ", amountsHidden: true, baseCurrency: "EUR", onboarded: true, timeZone: "Europe/Berlin"})`)
	expect(t, v, "Ayşe Y.", "profile", "userName")
	expect(t, v, true, "profile", "amountsHidden")
	expect(t, v, "EUR", "profile", "baseCurrency")
	expect(t, v, "Europe/Berlin", "timeZone")
	for _, c := range []struct{ call, field string }{
		{`updateProfile(input: {timeZone: "Mars/Olympus"})`, "input.timeZone"},
		{`updateProfile(input: {paymentReminderDays: 9})`, "input.paymentReminderDays"},
		{`updateProfile(input: {baseCurrency: "try"})`, "input.baseCurrency"},
		{`setDebtStrategy(monthlyBudget: "1500.50")`, "monthlyBudget"},
		{`setDebtStrategy`, "strategy"},
	} {
		if code, field := o.fails(c.call); code != "INVALID_INPUT" || field != c.field {
			t.Fatalf("%s: %s %s", c.call, code, field)
		}
	}
	v = o.do(`setDebtStrategy(strategy: snowball, monthlyBudget: "1500")`)
	expect(t, v, "snowball", "profile", "debtStrategy")
	expect(t, v, "1500.00", "profile", "debtMonthlyBudget")

	// Borç planı önizlemesi: ek ödeme bütçeye eklenir, yöntem verilirse o.
	// Toplamlar taban para biriminde hesaplanır; plan TRY kartla TRY tabanda denenir
	// (EUR tabanda 3000 TRY borç ≈ 59,88 EUR olur ve bütçeyle ilk ayda kapanırdı).
	v = o.do(`updateProfile(input: {baseCurrency: "TRY"})`)
	expect(t, v, "TRY", "profile", "baseCurrency")
	card := uid(1)
	o.card(card, "Kart", "3000.00")
	res := query(t, o.h, o.id, `{ a: debtPlan { strategy monthlyBudget months } b: debtPlan(strategy: avalanche, extraMonthly: "1500") { strategy monthlyBudget months } }`, nil)
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	expect(t, res.Data, "snowball", "a", "strategy")
	expect(t, res.Data, "1500.00", "a", "monthlyBudget")
	expect(t, res.Data, "avalanche", "b", "strategy")
	expect(t, res.Data, "3000.00", "b", "monthlyBudget")
	expect(t, res.Data, 2, "b", "months")

	res = query(t, o.h, o.id, `{ goalPreview(target: "12000", deadline: "2027-06-30T12:00:00+03:00") { months monthlyNeeded }
		none: goalPreview(target: "12000") { months monthlyNeeded } }`, nil)
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	expect(t, res.Data, 9, "goalPreview", "months")
	expect(t, res.Data, "1333.00", "goalPreview", "monthlyNeeded")
	expect(t, res.Data, nil, "none", "months")
}

func TestOpsLegacySyncAnchor(t *testing.T) {
	h, _, u, _ := setup(t, false)
	acc := uid(1)
	// Eski telefon: bakiyeyi kendisi hesaplayıp yazıyor (100'lük gider dahil 1.000).
	mustSync(t, h, u.ID, map[string]any{
		"upsertAccounts": []any{map[string]any{"id": acc, "name": "Maaş", "institution": "Ziraat", "kind": "bank", "balance": "1000.00",
			"currency": "TRY", "connectionBroken": false, "isManual": false, "isArchived": false}},
		"upsertTransactions": []any{map[string]any{"id": uid(11), "title": "Market", "amount": "100.00", "kind": "expense", "category": "market",
			"accountID": acc, "date": "2026-09-20T10:00:00+03:00", "source": "manual", "isRecurring": false, "needsReview": false,
			"receiptMatched": false, "currency": "TRY"}},
	})
	v := view(t, h, u.ID)
	expect(t, balanceOf(t, v, acc), "1000.00")

	v = op(t, h, u.ID, `addTransaction(input: $in)`, "$in: TransactionFormInput!", map[string]any{"in": txIn(uid(12), "expense", "50.00", acc, nil)})
	expect(t, balanceOf(t, v, acc), "950.00")
	expect(t, get(finance(t, h, u.ID), "accounts", 0, "balance"), "950.00") // eski sorgu da görür

	// Eski telefon hesabı yeniden yazarsa onun bakiyesi esas alınır, sonraki işlem üstüne ekler.
	mustSync(t, h, u.ID, map[string]any{
		"upsertAccounts": []any{map[string]any{"id": acc, "name": "Maaş", "institution": "Ziraat", "kind": "bank", "balance": "500.00",
			"currency": "TRY", "connectionBroken": false, "isManual": false, "isArchived": false}},
	})
	v = view(t, h, u.ID)
	expect(t, balanceOf(t, v, acc), "500.00")
	v = op(t, h, u.ID, `deleteTransaction(id: $id)`, "$id: ID!", map[string]any{"id": uid(12)})
	expect(t, balanceOf(t, v, acc), "550.00")
}

func TestOpsAuth(t *testing.T) {
	st := memstore.New()
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }, AllFeatures: true}, false)
	// Silinmiş hesabın token'ı (kullanıcı yok) ve oturumsuz istek UNAUTHENTICATED alır.
	gone := store.NewID()
	for _, doc := range []string{financeViewQuery, opDoc(`markAllNotificationsRead`, ""), `{ debtPlan { months } }`} {
		for _, id := range []store.ID{gone, {}} {
			res := query(t, h, id, doc, nil)
			if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
				t.Fatalf("oturum istenmeli: %+v", res.Errors)
			}
		}
	}
	// Silinmiş hesaba hiçbir şey yazılmadı.
	ls, _ := st.LedgerState(context.Background(), gone)
	if len(ls.Profile.NetWorthSnapshots) != 0 || len(ls.Accounts) != 0 {
		t.Fatalf("yazılmamalı: %+v", ls)
	}
}

func testOpsNetWorthSnapshotAndTotals(t *testing.T, o *opsUser) {
	bank := uid(1)
	v := o.bank(bank, "Maaş", "1000.00")
	expect(t, v, "2026-09", "profile", "netWorthSnapshots", 0, "month")
	expect(t, v, "1000.00", "profile", "netWorthSnapshots", 0, "value")
	o.addTx(txIn(uid(11), "expense", "100.00", bank, map[string]any{"date": "2026-09-26T10:00:00+03:00"}))
	v = o.addTx(txIn(uid(12), "income", "30.00", bank, map[string]any{"date": "2026-09-25T10:00:00+03:00"}))
	expect(t, v, "930.00", "profile", "netWorthSnapshots", 0, "value")
	expect(t, v, "2026-09-26", "dayTotals", 0, "day")
	expect(t, v, "-100.00", "dayTotals", 0, "total")
	expect(t, v, "30.00", "dayTotals", 1, "total")

	res := query(t, o.h, o.id, `query($ids: [ID!]!) { financeView { transactionTotals(ids: $ids) { count total income expense days { day total count } } } }`,
		map[string]any{"ids": []any{uid(11), uid(12), uid(99)}})
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	tt := get(res.Data, "financeView", "transactionTotals")
	expect(t, tt, 2, "count")
	expect(t, tt, "-70.00", "total")
	expect(t, tt, "30.00", "income")
	expect(t, tt, "100.00", "expense")
	if n := len(get(tt, "days").([]any)); n != 2 {
		t.Fatalf("günler: %d", n)
	}
}

func (o *opsUser) pay(id, debt, from, amount, date string) map[string]any {
	in := map[string]any{"id": id, "debtID": debt, "amount": amount, "fromAccountID": from}
	if date != "" {
		in["date"] = date
	}
	return o.do(`recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", in)
}

// Kredi: taksit tutarına ulaşan ödeme takvimi bir ay ilerletir; geri alma geri
// döndürür; borç kapanınca tarih ve tutar boşalır.
func testOpsLoanSchedule(t *testing.T, o *opsUser) {
	bank, loan := uid(1), uid(2)
	o.bank(bank, "Maaş", "50000.00")
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": loan, "kind": "loan", "name": "Kredi",
		"institution": "Akbank", "balance": "6000.00", "remainingInstallments": 3, "installmentAmount": "2000.00", "dueDay": 31})
	a := find(v["accounts"], "id", loan)
	expect(t, a, "2026-09-30T09:00:00Z", "nextPaymentDate") // 31'i Eylül'de 30'a kırpılır
	expect(t, a, 0, "installmentsPaid")

	v = o.pay(uid(11), loan, bank, "2000.00", "")
	a = find(v["accounts"], "id", loan)
	expect(t, a, 1, "installmentsPaid")
	expect(t, a, "2026-10-31T09:00:00Z", "nextPaymentDate") // gün korunur: 31 Ekim
	expect(t, a, "2000.00", "nextPaymentAmount")
	expect(t, a, "4000.00", "balance")

	v = o.pay(uid(12), loan, bank, "500.00", "") // taksitten az: takvim aynı
	expect(t, find(v["accounts"], "id", loan), 1, "installmentsPaid")

	// Geri alma: ödeme silinince takvim geri döner.
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(11))
	a = find(v["accounts"], "id", loan)
	expect(t, a, 0, "installmentsPaid")
	expect(t, a, "2026-09-30T09:00:00Z", "nextPaymentDate")
	o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(12))

	// Hatırlatmalar saklanan alanı okur: depodaki belge de güncel.
	o.pay(uid(13), loan, bank, "2000.00", "")
	ls, err := o.st.LedgerState(context.Background(), o.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, acc := range ls.Accounts {
		if acc.ID == loan && (acc.InstallmentsPaid == nil || *acc.InstallmentsPaid != 1 || acc.NextPaymentDate == nil ||
			!acc.NextPaymentDate.Equal(time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)) || acc.Schedule == nil || *acc.Schedule.InstallmentsPaid != 0) {
			t.Fatalf("saklanan kredi: %+v %+v", acc.Account, acc.Schedule)
		}
	}

	// Kalanın tamamı: borç kapanır, sıradaki ödeme boşalır.
	v = o.pay(uid(14), loan, bank, "4000.00", "")
	a = find(v["accounts"], "id", loan)
	expect(t, a, "0.00", "balance")
	expect(t, a, 2, "installmentsPaid")
	expect(t, a, nil, "nextPaymentDate")
	expect(t, a, nil, "nextPaymentAmount")
	expect(t, find(get(v, "debts", "items"), "accountID", loan), true, "isClosed")
}

// Kart: son ödeme gününden sonra yapılan ödemeler dönem borcuna ulaşınca son
// ödeme günü bir ay ilerler; yeni dönem borcu ödeme anındaki bakiye.
func testOpsCardSchedule(t *testing.T, o *opsUser) {
	bank, card := uid(1), uid(2)
	o.bank(bank, "Maaş", "50000.00")
	v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": card, "kind": "creditCard", "name": "Bonus",
		"institution": "Garanti BBVA", "balance": "5000.00", "cardLimit": "20000.00", "dueDay": 12})
	a := find(v["accounts"], "id", card)
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, "5000.00", "nextPaymentAmount")
	o.addTx(txIn(uid(10), "expense", "1000.00", card, map[string]any{"date": "2026-09-20T10:00:00+03:00"}))

	// Önceki son ödeme gününe (12 Eylül) kadar tarihli ödeme önceki döneme ait.
	v = o.pay(uid(11), card, bank, "4000.00", "2026-09-12T18:00:00+03:00")
	expect(t, find(v["accounts"], "id", card), "2026-10-12T09:00:00Z", "nextPaymentDate")
	v = o.pay(uid(12), card, bank, "3000.00", "2026-09-21T10:00:00+03:00")
	a = find(v["accounts"], "id", card)
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate") // 3.000 < 5.000
	expect(t, a, "-1000.00", "balance")                     // 5.000 + 1.000 − 4.000 − 3.000
	// Aynı dönemde toplam 5.000'e ulaşınca ilerler; yeni dönem borcu o anki bakiye (eksi: boş).
	v = o.pay(uid(13), card, bank, "2000.00", "2026-09-22T10:00:00+03:00")
	a = find(v["accounts"], "id", card)
	expect(t, a, "2026-11-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, nil, "nextPaymentAmount")
	expect(t, a, "0.00", "minimumPayment")

	// Ödeme sonrası harcama: dönem borcu ödeme anındaki bakiyedir, sonraki harcama eklenmez.
	o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(11))
	v = o.addTx(txIn(uid(14), "expense", "700.00", card, map[string]any{"date": "2026-09-25T10:00:00+03:00"}))
	a = find(v["accounts"], "id", card)
	expect(t, a, "2026-11-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, "1000.00", "nextPaymentAmount") // 22 Eylül'de: 5.000 + 1.000 − 3.000 − 2.000
	expect(t, a, "200.00", "minimumPayment")     // %20
	expect(t, a, "1700.00", "balance")

	// Geri alma: dönemi kapatan ödeme silinince takvim geri döner.
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(13))
	a = find(v["accounts"], "id", card)
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, "5000.00", "nextPaymentAmount")
	expect(t, a, "1000.00", "minimumPayment")

	// Form düzenlemesi takvimi yeniden kurar (bakiye değişince dönem borcu bakiye olur);
	// bugünkü ödemeler yeni tabana yansımış sayılır.
	v = o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": card, "kind": "creditCard", "name": "Bonus",
		"institution": "Garanti BBVA", "balance": "4000.00", "cardLimit": "20000.00", "dueDay": 12})
	a = find(v["accounts"], "id", card)
	expect(t, a, "4000.00", "nextPaymentAmount")
	expect(t, a, "800.00", "minimumPayment")
	expect(t, a, "2026-10-12T09:00:00Z", "nextPaymentDate")
	v = o.pay(uid(15), card, bank, "4000.00", "2026-09-26T10:00:00+03:00")
	a = find(v["accounts"], "id", card)
	expect(t, a, "2026-11-12T09:00:00Z", "nextPaymentDate")
	expect(t, a, nil, "nextPaymentAmount")
}

// Tekrarlayan: eşleşen hareket, tarihi o anki dönemdeyse sonraki tarihi bir dönem ilerletir.
func testOpsRecurringAdvance(t *testing.T, o *opsUser) {
	bank := uid(1)
	o.bank(bank, "Maaş", "50000.00")
	rent := map[string]any{"id": uid(31), "title": "Kira", "amount": "12500.00", "category": "home", "accountID": bank,
		"frequency": "monthly", "nextDate": "2026-10-05T12:00:00+03:00"}
	o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", rent)
	o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", map[string]any{"id": uid(32), "title": "Temizlik", "amount": "500.00",
		"category": "home", "frequency": "weekly", "nextDate": "2026-09-30T12:00:00+03:00"})

	// Önceki dönemin günü (5 Eylül) sayılmaz.
	v := o.addTx(txIn(uid(11), "expense", "12500.00", bank, map[string]any{"title": "Kira", "category": "home", "date": "2026-09-05T10:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-10-05T09:00:00Z", "nextDate")
	// Dönem içinde (6 Eylül – 5 Ekim) ödeme: bir ay ilerler.
	v = o.addTx(txIn(uid(12), "expense", "12500.00", bank, map[string]any{"title": "Kira ödemesi", "category": "home", "date": "2026-09-26T10:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-11-05T09:00:00Z", "nextDate")
	expect(t, find(get(v, "recurringOverview", "items"), "recurringID", uid(31)), 40, "daysLeft")
	// Haftalık: 30 Eylül'e kadar ödeme 7 Ekim'e taşır.
	v = o.addTx(txIn(uid(13), "expense", "500.00", bank, map[string]any{"title": "Temizlik", "category": "home", "date": "2026-09-26T11:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(32)), "2026-10-07T09:00:00Z", "nextDate")

	// Geri alma geri döndürür.
	v = o.do(`deleteTransaction(id: $id)`, "$id: ID!", uid(12))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-10-05T09:00:00Z", "nextDate")
	// Duraklatılmış seri ilerlemez.
	o.do(`setRecurringPaused(id: $id, paused: true)`, "$id: ID!", uid(31))
	v = o.addTx(txIn(uid(14), "expense", "12500.00", bank, map[string]any{"title": "Kira", "category": "home", "date": "2026-09-26T12:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-10-05T09:00:00Z", "nextDate")
	v = o.do(`setRecurringPaused(id: $id, paused: false)`, "$id: ID!", uid(31))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-11-05T09:00:00Z", "nextDate")
	// Formla düzenleme tabanı yeniden kurar (bugünkü ödemeler yansımış sayılır).
	rent["nextDate"] = "2026-10-06T12:00:00+03:00"
	v = o.do(`updateRecurring(input: $in)`, "$in: RecurringFormInput!", rent)
	expect(t, find(v["recurring"], "id", uid(31)), "2026-10-06T09:00:00Z", "nextDate")

	// Hatırlatmalar saklanan tarihi okur.
	ls, err := o.st.LedgerState(context.Background(), o.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ls.Recurring {
		if r.ID == uid(32) && !r.NextDate.Equal(time.Date(2026, 10, 7, 9, 0, 0, 0, time.UTC)) {
			t.Fatalf("saklanan sonraki tarih: %v", r.NextDate)
		}
	}
}

// İki haftalık ve ayda iki kez: hareketten seri açma, form, ilerleme ve aylık toplam.
func testOpsRecurringNewFrequencies(t *testing.T, o *opsUser) {
	bank := uid(1)
	o.bank(bank, "Checking", "5000.00")

	// İki haftalık maaş: 25 Eylül'den 14 gün sonrası (9 Ekim), bugünü geçene kadar.
	pay := txIn(uid(11), "income", "3146.20", bank, map[string]any{"title": "Paycheck", "isRecurring": true, "recurringID": uid(31),
		"recurrenceFrequency": "biweekly", "date": "2026-09-25T09:00:00+03:00"})
	v := o.addTx(pay)
	r := find(v["recurring"], "id", uid(31))
	if r == nil {
		t.Fatalf("seri açılmalı: %v", v["recurring"])
	}
	expect(t, r, "biweekly", "frequency")
	expect(t, r, true, "isIncome")
	expect(t, r, "2026-10-09T06:00:00Z", "nextDate")
	// Sonraki maaş (9 Eki, dönemin son günü) seriyi 23 Ekim'e taşır.
	v = o.addTx(txIn(uid(12), "income", "3146.20", bank, map[string]any{"title": "Paycheck", "date": "2026-10-09T09:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(31)), "2026-10-23T06:00:00Z", "nextDate")

	// Ayda iki kez (15'i ve ay sonu): 29 Eylül'deki ödeme 15 Ekim'e taşır.
	half := map[string]any{"id": uid(32), "title": "Bakıcı", "amount": "1250.00", "category": "home", "accountID": bank,
		"frequency": "semimonthly", "nextDate": "2026-09-30T12:00:00+03:00"}
	v = o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", half)
	expect(t, find(v["recurring"], "id", uid(32)), "semimonthly", "frequency")
	v = o.addTx(txIn(uid(13), "expense", "1250.00", bank, map[string]any{"title": "Bakıcı", "category": "home", "date": "2026-09-26T10:00:00+03:00"}))
	expect(t, find(v["recurring"], "id", uid(32)), "2026-10-15T09:00:00Z", "nextDate")
	// İki haftalık gider: aylık karşılığı 100 × 26 / 12 = 216,67; ayda iki kez × 2.
	v = o.do(`addRecurring(input: $in)`, "$in: RecurringFormInput!", map[string]any{"id": uid(33), "title": "Temizlik", "amount": "100.00",
		"category": "home", "frequency": "biweekly", "nextDate": "2026-10-02T12:00:00+03:00"})
	expect(t, v, "2716.67", "recurringOverview", "monthlyTotal")
	expect(t, v, 2, "recurringOverview", "activeCount")

	// Tekrarlayan yap (liste menüsü) aylık açar; var olan serinin sıklığı formla değişmez.
	o.addTx(txIn(uid(14), "expense", "64.99", bank, map[string]any{"title": "Verizon", "category": "bills", "date": "2026-09-15T09:00:00+03:00"}))
	v = o.do(`setTransactionRecurring(id: $id, isRecurring: true, recurringID: $r)`, "$id: ID!", uid(14), "$r: ID!", uid(34))
	expect(t, find(v["recurring"], "id", uid(34)), "monthly", "frequency")
	v = o.addTx(txIn(uid(15), "income", "3146.20", bank, map[string]any{"title": "Paycheck", "isRecurring": true, "recurrenceFrequency": "semimonthly",
		"recurringID": uid(35), "date": "2026-10-23T09:00:00+03:00"}))
	if find(v["recurring"], "id", uid(35)) != nil {
		t.Fatalf("eşleşen seri varken yenisi açılmamalı: %v", v["recurring"])
	}
	expect(t, find(v["recurring"], "id", uid(31)), "biweekly", "frequency")
}

// Faiz tabanı pazara göre: Türkiye aylık, ABD ve Kanada yıllık (APR). Form yıllık oranı
// alır, aylığa çevirir (÷ 12, 4 ondalık) ve yıllık oranı aynen döndürür.
func testOpsInterestBasis(t *testing.T, o *opsUser) {
	v := o.view()
	expect(t, v, "TR", "marketRules", "country")
	expect(t, v, "monthly", "marketRules", "interestBasis")
	expect(t, v, "monday", "marketRules", "weekStart")
	card := uid(1)
	o.card(card, "Bonus", "1000.00") // aylık 4.25
	v = o.view()
	if a := find(v["annualRates"], "id", card); a["annualInterestPercent"] != nil {
		t.Fatalf("aylık tabanda yıllık oran gösterilmez: %v", a)
	}

	// ABD: taban para birimi USD → yıllık taban; aylık girilmiş kartın yıllığı aylık × 12.
	v = o.do(`updateProfile(input: {baseCurrency: "USD"})`)
	expect(t, v, "US", "marketRules", "country")
	expect(t, v, "annual", "marketRules", "interestBasis")
	expect(t, v, "sunday", "marketRules", "weekStart")
	expect(t, find(v["annualRates"], "id", card), "51.00", "annualInterestPercent")

	quick := uid(2)
	in := map[string]any{"id": quick, "kind": "creditCard", "name": "Quicksilver", "institution": "Capital One", "balance": "2860.00",
		"cardLimit": "6000.00", "dueDay": 19, "annualInterestPercent": "20.99", "currency": "USD"}
	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", in)
	expect(t, find(v["accounts"], "id", quick), "1.7492", "monthlyInterestPercent")
	expect(t, find(v["annualRates"], "id", quick), "20.99", "annualInterestPercent")
	expect(t, find(get(v, "debts", "items"), "accountID", quick), "50.03", "monthlyInterest") // 2860 × 1,7492 / 100

	// Düzenlemede aylık girilirse saklanan yıllık oran silinir.
	delete(in, "annualInterestPercent")
	in["monthlyInterestPercent"] = "2.27"
	v = o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", in)
	expect(t, find(v["annualRates"], "id", quick), "27.24", "annualInterestPercent")
	ls, err := o.st.LedgerState(context.Background(), o.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range ls.Accounts {
		if a.ID == quick && a.AnnualInterestPercent != nil {
			t.Fatalf("aylık girilince yıllık saklanmaz: %v", *a.AnnualInterestPercent)
		}
	}

	// Kredi de yıllık alır; 3 ondalıklı oran aynen döner.
	loan := uid(3)
	v = o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": loan, "kind": "loan", "name": "Mortgage",
		"institution": "Chase", "balance": "300000.00", "remainingInstallments": 300, "installmentAmount": "1950.00", "dueDay": 1,
		"annualInterestPercent": "6.125", "currency": "USD"})
	expect(t, find(v["accounts"], "id", loan), "0.5104", "monthlyInterestPercent")
	expect(t, find(v["annualRates"], "id", loan), "6.125", "annualInterestPercent")

	// Geri alma (restoreAccount) yıllık oranı taşır; yalnızca yıllık verilirse aylık türetilir.
	restore := map[string]any{"id": uid(4), "name": "Amex", "institution": "American Express", "kind": "creditCard", "balance": "100.00",
		"currency": "USD", "connectionBroken": false, "isManual": false, "isArchived": false, "annualInterestPercent": "25.44"}
	v = o.do(`restoreAccount(account: $a)`, "$a: AccountInput!", restore)
	expect(t, find(v["accounts"], "id", uid(4)), "2.12", "monthlyInterestPercent")
	expect(t, find(v["annualRates"], "id", uid(4)), "25.44", "annualInterestPercent")

	// Doğrulama: ikisi birden verilmez; yıllık 0–240.
	bad := map[string]any{"id": uid(5), "kind": "creditCard", "name": "K", "institution": "B", "balance": "1.00", "cardLimit": "10.00",
		"annualInterestPercent": "20", "monthlyInterestPercent": "1.5"}
	if code, field := o.fails(`addAccount(input: $in)`, "$in: AccountFormInput!", bad); code != "INVALID_INPUT" || field != "input.annualInterestPercent" {
		t.Fatalf("ikisi birden: %s %s", code, field)
	}
	delete(bad, "monthlyInterestPercent")
	bad["annualInterestPercent"] = "241"
	if code, field := o.fails(`addAccount(input: $in)`, "$in: AccountFormInput!", bad); code != "INVALID_INPUT" || field != "input.annualInterestPercent" {
		t.Fatalf("üst sınır: %s %s", code, field)
	}
}

// Kartın asgari ödemesi: oran yazılmadıysa ülkenin kuralı (TR limit dilimi, ABD en az
// 35 $ ya da %1 + faiz, Kanada en az 10 $ ya da %3); oran yazıldıysa borç × oran.
func testOpsMinimumPaymentRules(t *testing.T, o *opsUser) {
	card := func(id, balance, limit, currency string, extra map[string]any) map[string]any {
		in := map[string]any{"id": id, "kind": "creditCard", "name": "Kart " + id[len(id)-2:], "institution": "Banka",
			"balance": balance, "cardLimit": limit, "dueDay": 19, "currency": currency}
		for k, v := range extra {
			in[k] = v
		}
		return in
	}
	add := func(in map[string]any) map[string]any {
		v := o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", in)
		return find(v["accounts"], "id", in["id"].(string))
	}

	// Türkiye: limit 50.000'e kadar %20, üstü %40; yazılan oran saklanır.
	expect(t, add(card(uid(1), "10000.00", "50000.00", "TRY", nil)), "2000.00", "minimumPayment")
	high := card(uid(2), "10000.00", "60000.00", "TRY", nil)
	a := add(high)
	expect(t, a, "4000.00", "minimumPayment")
	expect(t, a, nil, "minimumPaymentPercent")
	a = add(card(uid(3), "10000.00", "60000.00", "TRY", map[string]any{"minimumPaymentPercent": "25"}))
	expect(t, a, "2500.00", "minimumPayment")
	expect(t, a, "25.00", "minimumPaymentPercent")
	// Limit dilim değiştirince (bakiye aynı) kural yeniden uygulanır.
	high["cardLimit"] = "45000.00"
	v := o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", high)
	expect(t, find(v["accounts"], "id", uid(2)), "2000.00", "minimumPayment")

	// ABD: en az 35 $ ya da bakiyenin %1'i + o ayın faizi; borç tabandan küçükse tamamı.
	o.do(`updateProfile(input: {baseCurrency: "USD"})`)
	quick := card(uid(11), "2860.00", "6000.00", "USD", map[string]any{"annualInterestPercent": "27.24"})
	expect(t, add(quick), "93.52", "minimumPayment") // 28,60 + 64,92
	expect(t, add(card(uid(12), "1000.00", "5000.00", "USD", map[string]any{"annualInterestPercent": "22.15"})), "35.00", "minimumPayment")
	expect(t, add(card(uid(13), "20.00", "5000.00", "USD", map[string]any{"annualInterestPercent": "22.15"})), "20.00", "minimumPayment")
	expect(t, add(card(uid(14), "0.00", "5000.00", "USD", nil)), "0.00", "minimumPayment")
	// Faiz değişince kural yeniden uygulanır.
	quick["annualInterestPercent"] = "0"
	v = o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", quick)
	expect(t, find(v["accounts"], "id", uid(11)), "35.00", "minimumPayment") // %1 = 28,60 < 35
	quick["annualInterestPercent"] = "27.24"
	o.do(`updateAccount(input: $in)`, "$in: AccountFormInput!", quick)
	// Dönem ödenince yeni asgari kuralla: 1.500 × %1 + 1.500 × %2,27 = 15,00 + 34,05.
	bank := uid(20)
	o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": bank, "kind": "bank", "name": "Checking",
		"institution": "Chase", "balance": "10000.00", "currency": "USD"})
	o.addTx(txIn(uid(21), "expense", "1500.00", uid(11), map[string]any{"date": "2026-09-21T10:00:00+03:00", "currency": "USD"}))
	v = o.addTx(txIn(uid(22), "transfer", "2860.00", bank, map[string]any{"toAccountID": uid(11), "currency": "USD",
		"date": "2026-09-26T10:00:00+03:00"}))
	a = find(v["accounts"], "id", uid(11))
	expect(t, a, "1500.00", "nextPaymentAmount")
	expect(t, a, "49.05", "minimumPayment")

	// Kanada: en az 10 $ ya da bakiyenin %3'ü.
	o.do(`updateProfile(input: {baseCurrency: "CAD"})`)
	expect(t, add(card(uid(31), "3677.17", "7500.00", "CAD", map[string]any{"annualInterestPercent": "20.99"})), "110.32", "minimumPayment")
	expect(t, add(card(uid(32), "200.00", "7500.00", "CAD", nil)), "10.00", "minimumPayment")
	// Kanada kuralı yabancı para birimli kartta tabansız: 200 × %3.
	expect(t, add(card(uid(33), "200.00", "7500.00", "USD", nil)), "6.00", "minimumPayment")
}

// Tutar adımları taban para biriminden: TRY 500 · 250 · 5.000, USD ve CAD 50 · 25 · 500.
func testOpsCurrencySteps(t *testing.T, o *opsUser) {
	v := o.view()
	expect(t, v, "500.00", "debts", "budgetStep")
	expect(t, v, "100000.00", "debts", "budgetMax")

	o.do(`updateProfile(input: {baseCurrency: "USD"})`)
	o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": uid(1), "kind": "creditCard", "name": "Quicksilver",
		"institution": "Capital One", "balance": "2860.00", "cardLimit": "6000.00", "dueDay": 19, "annualInterestPercent": "27.24",
		"currency": "USD"})
	o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": uid(2), "kind": "bank", "name": "Checking",
		"institution": "Chase", "balance": "5000.00", "currency": "USD"})
	// Varsayılan bütçeler 5 $'a yuvarlanır: market %18 = 720 (TRY'de 50'ye: 700).
	v = o.do(`createDefaultBudgets(total: "4000.00")`)
	expect(t, find(get(v, "budget", "lines"), "category", "market"), "720.00", "limit")
	expect(t, v, "93.52", "debts", "minimumTotal")
	expect(t, v, "100.00", "debts", "budgetMin") // 93,52 → 50'nin katına yukarı
	expect(t, v, "10000.00", "debts", "budgetMax")
	expect(t, v, "50.00", "debts", "budgetStep")
	// Aşılan bütçenin önerisi 25 $'a yukarı: yeme-içme 400, harcama 412,35 → 425.
	v = o.addTx(txIn(uid(11), "expense", "412.35", uid(2), map[string]any{"category": "food", "currency": "USD"}))
	line := find(get(v, "budget", "lines"), "category", "food")
	expect(t, line, "over", "state")
	expect(t, line, "425.00", "suggestedLimit")
}

// Hesabınkinden farklı para birimindeki hareketin etkisi yazıldığı anda saklanır:
// kur sonradan değişse de bakiye kaymaz.
func testOpsEffectPersisted(t *testing.T, o *opsUser) {
	usd := uid(1)
	o.do(`addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"id": usd, "kind": "bank", "name": "Dolar",
		"institution": "Ziraat", "balance": "100.00", "currency": "USD"})
	v := o.addTx(txIn(uid(11), "expense", "462.00", usd, nil)) // 462 TL = 10 USD (46,20)
	expect(t, balanceOf(t, v, usd), "90.00")

	moved := NewHandler(&Resolver{Store: o.st, Now: func() time.Time { return o.now }, Rates: calc.NewRates(map[string]decimal.Decimal{"USD": "50.00"}), AllFeatures: true}, false)
	vv := view(t, moved, o.id)
	expect(t, balanceOf(t, vv, usd), "90.00")
	expect(t, vv, "4500.00", "netWorth", "value") // toplam yeni kurla: 90 × 50
	// Yeni hareket yeni kurla yazılır.
	vv = op(t, moved, o.id, `addTransaction(input: $in)`, "$in: TransactionFormInput!", map[string]any{"in": txIn(uid(12), "expense", "50.00", usd, nil)})
	expect(t, balanceOf(t, vv, usd), "89.00")
}
