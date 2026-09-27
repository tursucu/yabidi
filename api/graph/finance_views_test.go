package graph

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

// Sunucuda hesaplanan görünüm ve işlem mutasyonları. Altın rakamlar
// internal/calc/testdata/swift-golden.json "demo" (bugünkü uygulamanın
// çıktısı) ve spec/fixtures/snapshot.json ile aynıdır: 26 Eylül 2026,
// Europe/Istanbul, spec/mock-data.json.

// rawFields finance.graphqls'teki ham kayıtların bütün alanları (fikstürle karşılaştırma için).
const rawFields = `
	accounts { id name institution lastFour kind balance currency note monthChangePercent connectionBroken isManual isArchived
		cardLimit statementDay monthlyInterestPercent minimumPayment minimumPaymentPercent nextPaymentAmount nextPaymentDate
		originalBalance installmentsPaid installmentsTotal }
	transactions { id title amount kind category accountID toAccountID date note source isRecurring installmentCurrent
		installmentTotal needsReview receiptMatched currency approxTRY }
	budgets { id category limit isFixed }
	goals { id name symbol target saved deadline savedThisMonth completedAt accountID }
	recurring { id title amount category accountID frequency nextDate isSubscription isIncome isPaused }
	notifications { id title body date kind isRead tone link }`

// viewFragment görünümün hesaplanan bloklarının tamamı (sorgu ve mutasyon yanıtında aynı).
const viewFragment = `
fragment Budget on BudgetOverview {
	month limitTotal spentTotal remaining progress state daysLeft
	lines { budgetID category limit spent remaining progress usedPercent state isFixed suggestedLimit }
	topAlert { over { category usedPercent spent limit } warning { category usedPercent spent limit } }
	suggestion { category months average limit suggestedLimit }
}
fragment Plan on DebtPlan {
	strategy monthlyBudget months debtFreeDate totalInterest isFeasible order
	payoffs { accountID month date } firstMonthPayments { accountID amount } cumulativeInterest totalBalance
}
fragment Month on MonthSummary { month income expense net savingsRate expenseChange netWorth }
fragment V on FinanceView {
	serverTime timeZone today currentMonth daysLeftInMonth
	profile { userName onboarded debtStrategy debtMonthlyBudget amountsHidden baseCurrency netWorthSnapshots { month value } }
	` + rawFields + `
	txExtras: transactions { id installmentTotalAmount }
	annualRates: accounts { id annualInterestPercent }
	marketRules { country interestBasis weekStart }
	dashboard {
		netWorth { value assets liabilities changeThisMonth }
		month { ...Month }
		budget { ...Budget }
		upcomingPayments { accountID title institution kind amount date daysLeft isSoon }
		todayTransactionIDs todayTotal unreadNotificationCount
	}
	netWorth { value assets liabilities changeThisMonth }
	history { ...Month }
	monthSummary { ...Month }
	spending { category amount previousAmount change share }
	budget { ...Budget }
	goalsOverview { items { goalID progress progressPercent remaining savedThisMonth isCompleted monthsLeft monthlyNeeded deadlinePassed }
		totalSaved savedThisMonth activeCount completedCount nextGoalID canAddGoal }
	debts {
		items { accountID isClosed owed paidRatio cardUtilization cardAvailable monthlyInterest installmentsLeft dueDaysLeft dueTone
			plannedThisMonth payoffMonth payoffDate order nextInstallments { number date amount daysLeft }
			statement { cutDate isCut amount } lastPaymentAmount closedAmount }
		liabilitiesTotal originalTotal paidRatio minimumTotal budgetMin budgetMax budgetStep closedCount planLocked
		plan { ...Plan } avalanche { ...Plan } snowball { ...Plan } interestDifference quickWinAccountID
	}
	accountStats { accountID monthIn monthOut monthStartValue monthChange dueDaysLeft dueTone assetShare }
	accountGroups { kind kinds accountIDs total isLiability }
	recurringOverview { monthlyTotal incomeSharePercent activeCount paidTotal
		items { recurringID state paidTransactionID daysLeft dueTone priceChange { previousAmount newAmount difference yearlyDifference } } }
	dayTotals { day total count }
}`

const financeViewQuery = viewFragment + `
query { financeView { ...V } }`

// op bir işlem mutasyonu çalıştırır: doc "addTransaction(input: $input)" gibi
// alan çağrısıdır; yanıt görünümün tamamıdır.
func op(t *testing.T, h http.Handler, userID store.ID, call, varDecl string, vars map[string]any) map[string]any {
	t.Helper()
	res := query(t, h, userID, opDoc(call, varDecl), vars)
	if len(res.Errors) > 0 {
		t.Fatalf("%s: %+v", call, res.Errors)
	}
	for _, v := range res.Data {
		return v.(map[string]any)
	}
	t.Fatalf("%s: yanıt boş", call)
	return nil
}

func opDoc(call, varDecl string) string {
	if varDecl != "" {
		varDecl = "(" + varDecl + ")"
	}
	return viewFragment + "\nmutation" + varDecl + " { r: " + call + " { ...V } }"
}

// opFails işlemin hata kodunu ve alanını döndürür (hata beklenir).
func opFails(t *testing.T, h http.Handler, userID store.ID, call, varDecl string, vars map[string]any) (code, field string) {
	t.Helper()
	res := query(t, h, userID, opDoc(call, varDecl), vars)
	if len(res.Errors) == 0 {
		t.Fatalf("%s: hata bekleniyordu", call)
	}
	e := res.Errors[0]
	code, _ = e.Extensions["code"].(string)
	field, _ = e.Extensions["field"].(string)
	return code, field
}

func view(t *testing.T, h http.Handler, userID store.ID) map[string]any {
	t.Helper()
	res := query(t, h, userID, financeViewQuery, nil)
	if len(res.Errors) > 0 {
		t.Fatalf("financeView: %+v", res.Errors)
	}
	return res.Data["financeView"].(map[string]any)
}

// get iç içe alanı yol ile okur: get(v, "dashboard", "netWorth", "value").
func get(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = m[k]
		case int:
			l, ok := v.([]any)
			if !ok || k >= len(l) {
				return nil
			}
			v = l[k]
		}
	}
	return v
}

func expect(t *testing.T, v any, want any, path ...any) {
	t.Helper()
	got := get(v, path...)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%v: %v, beklenen %v", path, got, want)
	}
}

// find listedeki kimliği key olan kaydı döndürür.
func find(list any, key, id string) map[string]any {
	l, _ := list.([]any)
	for _, x := range l {
		m := x.(map[string]any)
		if m[key] == id {
			return m
		}
	}
	return nil
}

func floatOf(t *testing.T, s string) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func pick(m map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

func mockID(prefix string, n int) string {
	return fmt.Sprintf("%s000000-0000-0000-0000-%012X", prefix, n)
}

// ---- Örnek verinin işlemlerle kurulması ----

// openingBalances fikstürdeki son bakiyeden hareketlerin etkisi çıkarılınca
// kalan açılış bakiyeleri (kimlik → bakiye).
func openingBalances(t *testing.T, fx map[string]any) map[string]decimal.Decimal {
	t.Helper()
	var accounts []store.Account
	for _, x := range fx["accounts"].([]any) {
		m := x.(map[string]any)
		accounts = append(accounts, store.Account{ID: m["id"].(string), Kind: m["kind"].(string), Currency: m["currency"].(string), Balance: "0"})
	}
	ledger := calc.NewBalances(accounts, nil)
	for _, x := range fx["transactions"].([]any) {
		m := x.(map[string]any)
		tx := store.Transaction{Kind: m["kind"].(string), Amount: decimal.Decimal(m["amount"].(string)), Currency: m["currency"].(string)}
		if v, ok := m["accountID"].(string); ok {
			tx.AccountID = &v
		}
		if v, ok := m["toAccountID"].(string); ok {
			tx.ToAccountID = &v
		}
		if err := ledger.Apply(tx, 1); err != nil {
			t.Fatal(err)
		}
	}
	out := map[string]decimal.Decimal{}
	for _, x := range fx["accounts"].([]any) {
		m := x.(map[string]any)
		effect, _ := ledger.Balance(m["id"].(string))
		out[m["id"].(string)] = calc.Sub(decimal.Decimal(m["balance"].(string)), effect)
	}
	return out
}

// replayMockData spec/mock-data.json'daki hâli yalnızca işlem mutasyonlarıyla
// kurar: hesaplar açılış bakiyesiyle açılır, hareketler eklenince bakiyeler
// fikstürdeki son değere gelir. Bildirimleri sunucu ürettiği için depoya
// doğrudan yazılır.
func replayMockData(t *testing.T, h http.Handler, st store.Store, userID store.ID) map[string]any {
	t.Helper()
	fx := mockData(t)
	opening := openingBalances(t, fx)

	op(t, h, userID, `updateProfile(input: {userName: "Ayşe", onboarded: true})`, "", nil)
	op(t, h, userID, `setDebtStrategy(strategy: avalanche, monthlyBudget: "7500.00")`, "", nil)

	// Banka ve nakit hesap formuyla; diğerleri (kart, kredi ve kişi kayıtlı ek bilgileriyle) restoreAccount ile.
	for _, x := range fx["accounts"].([]any) {
		m := x.(map[string]any)
		id := m["id"].(string)
		switch m["kind"] {
		case "bank", "cash":
			in := pick(m, "id", "kind", "name", "institution", "lastFour", "currency")
			in["balance"] = string(opening[id])
			op(t, h, userID, `addAccount(input: $in)`, "$in: AccountFormInput!", map[string]any{"in": in})
		default:
			acc := map[string]any{}
			for k, v := range m {
				acc[k] = v
			}
			acc["balance"] = string(opening[id])
			op(t, h, userID, `restoreAccount(account: $a)`, "$a: AccountInput!", map[string]any{"a": acc})
		}
	}

	// Tekrarlayanlar hareketlerden önce: tekrarlayan işaretli hareketler var olan seriyle eşleşir.
	for _, x := range fx["recurring"].([]any) {
		m := x.(map[string]any)
		in := pick(m, "id", "title", "amount", "category", "accountID", "frequency", "nextDate", "isSubscription", "isIncome")
		op(t, h, userID, `addRecurring(input: $in)`, "$in: RecurringFormInput!", map[string]any{"in": in})
	}

	for _, x := range fx["budgets"].([]any) {
		m := x.(map[string]any)
		op(t, h, userID, `setBudget(category: $c, limit: $l, isFixed: $f)`, "$c: CategoryKey!, $l: Decimal!, $f: Boolean",
			map[string]any{"c": m["category"], "l": m["limit"], "f": m["isFixed"]})
	}

	for i, x := range fx["goals"].([]any) {
		m := x.(map[string]any)
		in := pick(m, "id", "name", "symbol", "target", "accountID")
		completed := m["completedAt"] != nil
		if !completed {
			in["deadline"] = m["deadline"]
		}
		op(t, h, userID, `addGoal(input: $in)`, "$in: GoalFormInput!", map[string]any{"in": in})
		op(t, h, userID, `addMoneyToGoal(goalID: $g, contributionID: $c, amount: $a)`, "$g: ID!, $c: ID!, $a: Decimal!",
			map[string]any{"g": m["id"], "c": mockID("0C", 0x100+i), "a": m["saved"]})
		if completed {
			// Geçmiş tarih yeni hedefte verilemez; tamamlanan hedefin tarihi sonradan yazılır.
			in["deadline"] = m["deadline"]
			op(t, h, userID, `updateGoal(input: $in)`, "$in: GoalFormInput!", map[string]any{"in": in})
		}
	}

	for _, x := range fx["transactions"].([]any) {
		m := x.(map[string]any)
		if m["title"] == "Garanti Bonus ödemesi" {
			in := map[string]any{"id": m["id"], "debtID": m["toAccountID"], "amount": m["amount"], "fromAccountID": m["accountID"], "date": m["date"]}
			op(t, h, userID, `recordDebtPayment(input: $in)`, "$in: DebtPaymentInput!", map[string]any{"in": in})
			continue
		}
		in := pick(m, "id", "title", "amount", "kind", "category", "accountID", "toAccountID", "date", "note", "source",
			"isRecurring", "installmentCurrent", "installmentTotal", "currency")
		op(t, h, userID, `addTransaction(input: $in)`, "$in: TransactionFormInput!", map[string]any{"in": in})
		if m["receiptMatched"] == true {
			op(t, h, userID, `setReceiptMatched(id: $id, matched: true)`, "$id: ID!", map[string]any{"id": m["id"]})
		}
	}

	var notifications []store.Notification
	for _, x := range fx["notifications"].([]any) {
		m := x.(map[string]any)
		date, _ := time.Parse(time.RFC3339, m["date"].(string))
		notifications = append(notifications, store.Notification{ID: m["id"].(string), Title: m["title"].(string),
			Body: m["body"].(string), Date: date, Kind: m["kind"].(string), IsRead: m["isRead"].(bool), Tone: m["tone"].(string)})
	}
	if _, _, err := st.ApplyFinanceChanges(context.Background(), userID, store.FinanceChanges{UpsertNotifications: notifications}, now); err != nil {
		t.Fatal(err)
	}
	return fx
}

// checkMockView işlemlerle kurulan hâlin fikstürle ve bugünkü uygulamanın
// rakamlarıyla aynı olduğunu denetler.
func checkMockView(t *testing.T, fx, v map[string]any) {
	t.Helper()
	// Ham kayıtlar: hesaplar (bakiyeler türetilmiş), hareketler ve tekrarlayanlar fikstürle birebir.
	for _, list := range []string{"accounts", "transactions", "recurring"} {
		want := fx[list].([]any)
		got := v[list].([]any)
		if len(got) != len(want) {
			t.Fatalf("%s: %d kayıt, beklenen %d", list, len(got), len(want))
		}
		for i := range want {
			sameRecord(t, list, shown(list, want[i].(map[string]any)), got[i].(map[string]any))
		}
	}
	for i, x := range fx["budgets"].([]any) {
		m := x.(map[string]any)
		b := get(v, "budgets", i).(map[string]any)
		if b["category"] != m["category"] || b["limit"] != m["limit"] || b["isFixed"] != m["isFixed"] {
			t.Fatalf("bütçe %d: %v, beklenen %v", i, b, m)
		}
	}
	expect(t, v, "2026-09-26", "today")
	expect(t, v, "2026-09", "currentMonth")
	expect(t, v, 4, "daysLeftInMonth")
	expect(t, v, "Europe/Istanbul", "timeZone")
	expect(t, v, "2499.78", "txExtras", 8, "installmentTotalAmount") // Online mağaza 416.63 × 6

	d := v["dashboard"]
	expect(t, d, "23397.70", "netWorth", "value")
	expect(t, d, "76320.00", "netWorth", "assets")
	expect(t, d, "52922.30", "netWorth", "liabilities")
	expect(t, d, "42500.00", "month", "income")
	expect(t, d, "31860.40", "month", "expense")
	expect(t, d, "10639.60", "month", "net")
	if got := get(d, "month", "savingsRate").(float64); got != floatOf(t, "0.25034352941176474") {
		t.Fatalf("savingsRate: %v", got)
	}
	expect(t, d, "37500.00", "budget", "limitTotal")
	expect(t, d, "31860.40", "budget", "spentTotal")
	expect(t, d, "5639.60", "budget", "remaining")
	expect(t, d, "warning", "budget", "state")
	expect(t, d, 4, "budget", "daysLeft")
	if got := get(d, "budget", "progress").(float64); got != floatOf(t, "0.8496106666666667") {
		t.Fatalf("budget.progress: %v", got)
	}
	expect(t, d, "entertainment", "budget", "topAlert", "over", "category")
	expect(t, d, 115, "budget", "topAlert", "over", "usedPercent")
	expect(t, d, "food", "budget", "topAlert", "warning", "category")
	expect(t, d, 82, "budget", "topAlert", "warning", "usedPercent")
	expect(t, d, "[0B000000-0000-0000-0000-000000000001 0B000000-0000-0000-0000-000000000002 0B000000-0000-0000-0000-000000000003 0B000000-0000-0000-0000-000000000004 0B000000-0000-0000-0000-000000000005]", "todayTransactionIDs")
	expect(t, d, "-1732.40", "todayTotal")
	expect(t, d, 3, "unreadNotificationCount")
	upcoming := get(d, "upcomingPayments").([]any)
	if len(upcoming) != 2 {
		t.Fatalf("yaklaşan: %v", upcoming)
	}
	expect(t, upcoming, "İhtiyaç kredisi", 0, "title")
	expect(t, upcoming, "2130.00", 0, "amount")
	expect(t, upcoming, 5, 0, "daysLeft")
	expect(t, upcoming, true, 0, "isSoon")
	expect(t, upcoming, "2026-10-01T09:00:00Z", 0, "date")
	expect(t, upcoming, "Garanti Bonus", 1, "title")
	expect(t, upcoming, "2190.00", 1, "amount")
	expect(t, upcoming, 16, 1, "daysLeft")
	expect(t, upcoming, false, 1, "isSoon")

	// Bütçe satırları (bütçe sırasıyla).
	lines := get(v, "budget", "lines").([]any)
	wantLines := []string{"home 12500.00 done 100", "market 4210.00 normal 70", "bills 3120.00 normal 78", "shopping 3040.00 normal 76",
		"food 2460.00 warning 82", "other 2230.00 normal 74", "entertainment 1720.00 over 115", "transport 1450.00 normal 73", "health 1130.40 normal 75"}
	for i, w := range wantLines {
		l := lines[i].(map[string]any)
		if got := fmt.Sprintf("%v %v %v %v", l["category"], l["spent"], l["state"], l["usedPercent"]); got != w {
			t.Fatalf("bütçe satırı %d: %s, beklenen %s", i, got, w)
		}
	}
	expect(t, lines, "1750.00", 6, "suggestedLimit") // eğlence 1720 → 250'ye yukarı
	expect(t, lines, nil, 4, "suggestedLimit")

	// Borç planı: çığ, ayda 7.500.
	debts := v["debts"]
	expect(t, debts, 9, "plan", "months")
	expect(t, debts, "7442.76", "plan", "totalInterest")
	expect(t, debts, "2027-06-25T21:00:00Z", "plan", "debtFreeDate") // 26 Haziran 2027, İstanbul
	expect(t, debts, true, "plan", "isFeasible")
	expect(t, debts, "[0A000000-0000-0000-0000-000000000006 0A000000-0000-0000-0000-000000000005 0A000000-0000-0000-0000-000000000007 0A000000-0000-0000-0000-000000000008]", "plan", "order")
	expect(t, debts, "[0.00 1725.28 3214.80 4458.83 5482.22 6299.00 6902.59 7286.18 7442.76 7442.76]", "plan", "cumulativeInterest")
	expect(t, debts, "8105.68", "snowball", "totalInterest")
	expect(t, debts, "662.92", "interestDifference")
	expect(t, debts, "0A000000-0000-0000-0000-000000000008", "quickWinAccountID") // Ablam: kartopunda 2. ay, çığda 9.
	expect(t, debts, "64500.00", "originalTotal")
	if got := get(debts, "paidRatio").(float64); got != floatOf(t, "0.17949922480620167") {
		t.Fatalf("debts.paidRatio: %v", got)
	}
	expect(t, debts, "4514.46", "minimumTotal")
	expect(t, debts, "5000.00", "budgetMin")
	garanti := find(get(debts, "items"), "accountID", "0A000000-0000-0000-0000-000000000005")
	expect(t, garanti, "2054.85", "plannedThisMonth")
	expect(t, garanti, 3, "payoffMonth")
	expect(t, garanti, 2, "order")
	expect(t, garanti, "371.55", "monthlyInterest") // 8742.30 × %4,25
	expect(t, garanti, "31257.70", "cardAvailable")
	expect(t, garanti, 16, "dueDaysLeft")
	expect(t, garanti, "warning", "dueTone")
	expect(t, garanti, "3000.00", "lastPaymentAmount")
	loan := find(get(debts, "items"), "accountID", "0A000000-0000-0000-0000-000000000007")
	expect(t, loan, 18, "installmentsLeft")
	if n := len(get(loan, "nextInstallments").([]any)); n != 6 {
		t.Fatalf("sıradaki taksit sayısı: %d", n)
	}
	expect(t, loan, 19, "nextInstallments", 0, "number")
	expect(t, loan, 5, "nextInstallments", 0, "daysLeft")

	// Hedefler (birikim işlemlerle bu ay eklendi).
	goals := v["goalsOverview"]
	expect(t, goals, "3844.00", "items", 0, "monthlyNeeded")
	expect(t, goals, "1333.00", "items", 1, "monthlyNeeded")
	expect(t, goals, nil, "items", 2, "monthlyNeeded")
	expect(t, goals, true, "items", 2, "isCompleted")
	expect(t, goals, "33400.00", "totalSaved")
	expect(t, goals, 2, "activeCount")
	expect(t, goals, 1, "completedCount")
	expect(t, goals, "0C000000-0000-0000-0000-000000000001", "nextGoalID")

	// Tekrarlayan ödemeler.
	rec := v["recurringOverview"]
	expect(t, rec, "14966.08", "monthlyTotal")
	expect(t, rec, 35, "incomeSharePercent")
	expect(t, rec, 7, "activeCount")
	elektrik := find(get(rec, "items"), "recurringID", "0E000000-0000-0000-0000-000000000003")
	expect(t, elektrik, "paid", "state")
	expect(t, elektrik, "0B000000-0000-0000-0000-000000000002", "paidTransactionID")

	// Hesaplar ve gruplar.
	groups := v["accountGroups"].([]any)
	expect(t, groups, "bank", 0, "kind")
	expect(t, groups, "42480.00", 0, "total")
	expect(t, groups, "creditCard", 3, "kind")
	expect(t, groups, "50122.30", 3, "total")
	investment := find(v["accountStats"], "accountID", "0A000000-0000-0000-0000-000000000004")
	expect(t, investment, "31835.94", "monthStartValue") // 32.600 / 1,024
	expect(t, investment, "764.06", "monthChange")
	maas := find(v["accountStats"], "accountID", "0A000000-0000-0000-0000-000000000001")
	expect(t, maas, "42500.00", "monthIn")
	expect(t, maas, "18236.20", "monthOut")

	// Bu ayın net değer kaydı sunucuda yazıldı.
	snaps := get(v, "profile", "netWorthSnapshots").([]any)
	expect(t, snaps, "2026-09", len(snaps)-1, "month")
	expect(t, snaps, "23397.70", len(snaps)-1, "value")
}

const reportQuery = `query($p: ReportPeriod!) { financeView { report(period: $p) {
	period from to income expense net savingsRate xMax categoryTotal
	bars { key income expense isCurrent }
	categories { category amount share }
	series { id points { x key value } }
	merchants { title category count total latestTransactionID }
} } }`

func report(t *testing.T, h http.Handler, userID store.ID, period string) map[string]any {
	t.Helper()
	res := query(t, h, userID, reportQuery, map[string]any{"p": period})
	if len(res.Errors) > 0 {
		t.Fatalf("report(%s): %+v", period, res.Errors)
	}
	return get(res.Data, "financeView", "report").(map[string]any)
}

func TestFinanceViewReplaysMockData(t *testing.T) {
	h, st, u, _ := setup(t, false)
	fx := replayMockData(t, h, st, u.ID)
	v := view(t, h, u.ID)
	checkMockView(t, fx, v)

	// Gerçek kullanıcıda geçmiş hareketlerden: fikstürde Eylül'den önce hareket yok.
	expect(t, v, "[]", "history")
	expect(t, v, "0.00", "dashboard", "netWorth", "changeThisMonth")
	expect(t, v, 0, "dashboard", "month", "expenseChange")

	// Aylık rapor: dilimler other hariç en büyük 4 kategori ve kalanlar.
	r := report(t, h, u.ID, "month")
	expect(t, r, "2026-09-01", "from")
	expect(t, r, "2026-09-26", "to")
	expect(t, r, "31860.40", "expense")
	expect(t, r, "31860.40", "categoryTotal")
	cats := r["categories"].([]any)
	for i, w := range []string{"home 12500.00", "market 4210.00", "bills 3120.00", "shopping 3040.00", "<nil> 8990.40"} {
		if got := fmt.Sprintf("%v %v", get(cats, i, "category"), get(cats, i, "amount")); got != w {
			t.Fatalf("dilim %d: %s, beklenen %s", i, got, w)
		}
	}
	expect(t, r, "[map[expense:31860.40 income:42500.00 isCurrent:true key:2026-09]]", "bars")
	expect(t, r, 30, "xMax")
	if n := len(r["series"].([]any)); n != 1 {
		t.Fatalf("geçen ay harcama yokken tek çizgi olmalı: %d", n)
	}
	expect(t, r, "main", "series", 0, "id")
	expect(t, r, "31860.40", "series", 0, "points", 25, "value")
	expect(t, r, "Kira", "merchants", 0, "title")
	expect(t, r, "Mahalle Market", "merchants", 1, "title")
	expect(t, r, 7, "merchants", 1, "count")
	expect(t, r, "1940.00", "merchants", 1, "total")

	w := report(t, h, u.ID, "week")
	expect(t, w, "2026-09-20", "from")
	expect(t, w, 7, "xMax")
	expect(t, w, "2026-09-26", "bars", 6, "key")
	expect(t, w, true, "bars", 6, "isCurrent")
	y := report(t, h, u.ID, "year")
	expect(t, y, "2026-01-01", "from")
	expect(t, y, "2026-09", "bars", 0, "key")
	expect(t, y, "23397.70", "series", 0, "points", 0, "value")
}

// Hiç verisi olmayan yeni kullanıcıda bütün bloklar boş ya da sıfırdır (kurulum ekranı öncesi).
func TestFinanceViewEmptyUser(t *testing.T) {
	st := memstore.New()
	u, _ := st.UpsertUser(context.Background(), store.ProviderDev, "dev", store.Profile{}, now)
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }, AllFeatures: true}, false)
	v := view(t, h, u.ID)
	expect(t, v, "0.00", "dashboard", "netWorth", "value")
	expect(t, v, "[]", "dashboard", "upcomingPayments")
	expect(t, v, "0.00", "dashboard", "todayTotal")
	expect(t, v, "normal", "budget", "state")
	expect(t, v, 0, "debts", "plan", "months")
	expect(t, v, "[]", "debts", "items")
	expect(t, v, "[]", "accountGroups")
	expect(t, v, "0.00", "recurringOverview", "monthlyTotal")
	expect(t, v, nil, "recurringOverview", "incomeSharePercent")
	expect(t, v, false, "profile", "onboarded")
	for _, p := range []string{"week", "month", "year"} {
		r := report(t, h, u.ID, p)
		expect(t, r, "0.00", "expense")
		expect(t, r, nil, "savingsRate")
	}
	// Salt okuma: görünüm hiçbir şey yazmaz.
	if ls, _ := st.LedgerState(context.Background(), u.ID); len(ls.Profile.NetWorthSnapshots) != 0 {
		t.Fatalf("görünüm yazmamalı: %+v", ls.Profile)
	}
}

// Telefonun tek belgede isteyebileceği her şey (bütün bloklar, üç rapor, başka ayın bütçesi, toplamlar,
// önizlemeler) karmaşıklık ve derinlik sınırlarının içinde kalır.
func TestFinanceViewFullDocumentWithinLimits(t *testing.T) {
	h, st, u, _ := setup(t, false)
	replayMockData(t, h, st, u.ID)
	doc := viewFragment + `
fragment R on Report { period from to income expense net savingsRate xMax categoryTotal
	bars { key income expense isCurrent } categories { category amount share }
	series { id points { x key value } } merchants { title category count total latestTransactionID } }
query($ids: [ID!]!) {
	financeView { ...V
		reportWeek: report(period: week) { ...R } reportMonth: report(period: month) { ...R } reportYear: report(period: year) { ...R }
		budgetAug: budget(month: "2026-08") { ...Budget } augSummary: monthSummary(month: "2026-08") { ...Month }
		augSpending: spending(month: "2026-08") { category amount }
		transactionTotals(ids: $ids) { count total income expense days { day total count } }
	}
	debtPlan(extraMonthly: "1000") { ...Plan }
	goalPreview(target: "1000", deadline: "2027-06-30T12:00:00+03:00") { months monthlyNeeded }
}`
	res := query(t, h, u.ID, doc, map[string]any{"ids": []any{"0B000000-0000-0000-0000-000000000001"}})
	if len(res.Errors) > 0 {
		t.Fatalf("%+v", res.Errors)
	}
	// Asistanın "ayda 1.000 fazla" kartı: 8.500 ile 7 ay (calc/testdata/swift-golden.json debtPlanAvalanchePlus1000).
	expect(t, res.Data, 7, "debtPlan", "months")
	expect(t, res.Data, "8500.00", "debtPlan", "monthlyBudget")
	expect(t, res.Data, "6543.21", "debtPlan", "totalInterest")
	expect(t, res.Data, "-642.50", "financeView", "transactionTotals", "total")
}

// Örnek veri modu (Resolver.DemoFixed): geçmişten gelen rakamlar bugünkü uygulamanın örnek görünümüyle aynı.
func TestFinanceViewDemoFixedHistory(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderApple, "sub", store.Profile{DisplayName: "Ayşe"}, now)
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }, DemoFixed: calc.DemoFixed(calc.NewClock(now, nil)), AllFeatures: true}, false)
	replayMockData(t, h, st, u.ID)
	v := view(t, h, u.ID)
	expect(t, v, "1237.70", "dashboard", "netWorth", "changeThisMonth")
	if got := get(v, "dashboard", "month", "expenseChange").(float64); got != floatOf(t, "-0.06840935672514621") {
		t.Fatalf("expenseChange: %v", got)
	}
	if n := len(v["history"].([]any)); n != 5 {
		t.Fatalf("geçmiş: %d ay", n)
	}
	expect(t, v, "2026-08", "history", 4, "month")
	expect(t, v, "22160.00", "history", 4, "netWorth")

	// Örnek modun önerisi ve raporu (PlanBudgetSection 3.240 → 3.500; ReportView 6 ay ve geçen ayın çizgisi).
	expect(t, v, "food", "budget", "suggestion", "category")
	expect(t, v, "3240.00", "budget", "suggestion", "average")
	expect(t, v, "3500.00", "budget", "suggestion", "suggestedLimit")
	r := report(t, h, u.ID, "month")
	if n := len(r["bars"].([]any)); n != 6 {
		t.Fatalf("aylık rapor çubukları: %d", n)
	}
	expect(t, r, 31, "xMax")
	expect(t, r, "alt", "series", 0, "id")
	expect(t, r, "34200.00", "series", 0, "points", 30, "value")

	// Kurulumun bütçe adımı (OnbBudgetStep): Haziran–Ağustos ortalaması ve seçenekler.
	res := query(t, h, u.ID, `{ financeView { budgetStart { averageExpense averageMonths suggestedTotal presets } } }`, nil)
	if len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	s := get(res.Data, "financeView", "budgetStart")
	expect(t, s, "35200.00", "averageExpense")
	expect(t, s, 3, "averageMonths")
	expect(t, s, "37500.00", "suggestedTotal")
	expect(t, s, "[30000.00 35000.00 37500.00]", "presets")
}

// Aynı kurulum gerçek Mongo'da (atılan yabidi_test_* veritabanı): belgeler şema
// doğrulayıcılarından geçer, taban ve eklemeler belgede kalır.
// MONGO_TEST_URI (varsayılan mongodb://127.0.0.1:27017) yoksa atlanır.
func TestFinanceViewReplaysMockDataMongo(t *testing.T) {
	st := testMongo(t)
	u, err := st.UpsertUser(context.Background(), store.ProviderApple, "sub", store.Profile{DisplayName: "Ayşe"}, now)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }, AllFeatures: true}, false)
	fx := replayMockData(t, h, st, u.ID)
	checkMockView(t, fx, view(t, h, u.ID))

	// Eski yol (finance) aynı bakiyeleri görür.
	fin := finance(t, h, u.ID)
	for i, x := range fx["accounts"].([]any) {
		if got, want := get(fin, "accounts", i, "balance"), x.(map[string]any)["balance"]; got != want {
			t.Fatalf("finance bakiyesi %d: %v, beklenen %v", i, got, want)
		}
	}
}

// testMongo atılan bir test veritabanı açar; Mongo yoksa testi atlar.
func testMongo(t *testing.T) *mongostore.Store {
	t.Helper()
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	st, err := mongostore.Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Skipf("MongoDB'ye ulaşılamadı: %v", err)
	}
	t.Cleanup(func() {
		_ = st.DropDatabase(context.Background())
		_ = st.Close(context.Background())
	})
	if err := st.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}
