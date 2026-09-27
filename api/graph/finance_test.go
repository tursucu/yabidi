package graph

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

const syncMutation = `mutation($c: FinanceChanges!) { syncFinance(changes: $c) { upserted deleted serverTime } }`

const financeQuery = `{ finance {
	profile { userName onboarded debtStrategy debtMonthlyBudget aiMessagesUsed amountsHidden netWorthSnapshots { month value } }
	accounts { id name institution lastFour kind balance currency note monthChangePercent connectionBroken isManual isArchived
		cardLimit statementDay monthlyInterestPercent minimumPayment minimumPaymentPercent nextPaymentAmount nextPaymentDate
		originalBalance installmentsPaid installmentsTotal }
	transactions { id title amount kind category accountID toAccountID date note source isRecurring installmentCurrent
		installmentTotal needsReview receiptMatched currency approxTRY }
	budgets { id category limit isFixed }
	goals { id name symbol target saved deadline savedThisMonth completedAt accountID }
	recurring { id title amount category accountID frequency nextDate isSubscription isIncome isPaused }
	notifications { id title body date kind isRead tone }
	serverTime
} }`

// entityLists fikstürdeki liste adı → partideki upsert alanı.
var entityLists = [][2]string{
	{"accounts", "upsertAccounts"},
	{"transactions", "upsertTransactions"},
	{"budgets", "upsertBudgets"},
	{"goals", "upsertGoals"},
	{"recurring", "upsertRecurring"},
	{"notifications", "upsertNotifications"},
}

var timeFields = map[string]bool{"date": true, "nextPaymentDate": true, "deadline": true, "completedAt": true, "nextDate": true}

// mockData spec/mock-data.json'u her çağrıda yeniden okur (testler serbestçe değiştirir).
func mockData(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "spec", "mock-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// mockChanges fikstürün tamamını tek partiye koyar. Profil: userName ve geçmişin
// net değerleri (ay "2026-04" gibi, değer netWorth).
func mockChanges(t *testing.T) (map[string]any, map[string]any) {
	t.Helper()
	fx := mockData(t)
	changes := map[string]any{}
	for _, l := range entityLists {
		changes[l[1]] = fx[l[0]]
	}
	var snaps []any
	for _, h := range fx["history"].([]any) {
		m := h.(map[string]any)
		snaps = append(snaps, map[string]any{"month": m["month"].(string)[:7], "value": m["netWorth"]})
	}
	changes["profile"] = map[string]any{"userName": fx["userName"], "netWorthSnapshots": snaps}
	return fx, changes
}

func sync(t *testing.T, h http.Handler, userID store.ID, changes map[string]any) gqlResp {
	t.Helper()
	return query(t, h, userID, syncMutation, map[string]any{"c": changes})
}

func mustSync(t *testing.T, h http.Handler, userID store.ID, changes map[string]any) map[string]any {
	t.Helper()
	res := sync(t, h, userID, changes)
	if len(res.Errors) > 0 {
		t.Fatalf("syncFinance: %+v", res.Errors)
	}
	return res.Data["syncFinance"].(map[string]any)
}

func finance(t *testing.T, h http.Handler, userID store.ID) map[string]any {
	t.Helper()
	res := query(t, h, userID, financeQuery, nil)
	if len(res.Errors) > 0 {
		t.Fatalf("finance: %+v", res.Errors)
	}
	return res.Data["finance"].(map[string]any)
}

func listLen(fin map[string]any, name string) int { return len(fin[name].([]any)) }

func emptyLists(t *testing.T, fin map[string]any) {
	t.Helper()
	for _, l := range entityLists {
		if n := listLen(fin, l[0]); n != 0 {
			t.Fatalf("%s boş olmalı: %d", l[0], n)
		}
	}
}

// sameRecord dönen kaydın her alanı fikstürdekiyle aynı olmalı: ondalıklar
// metin olarak birebir, zamanlar aynı an (UTC), fikstürde olmayan alan null.
func sameRecord(t *testing.T, kind string, want, got map[string]any) {
	t.Helper()
	id := want["id"]
	for key, w := range want {
		g, ok := got[key]
		if !ok {
			t.Fatalf("%s %v: %s sorguda seçilmemiş", kind, id, key)
		}
		if timeFields[key] {
			gs, _ := g.(string)
			wt, err1 := time.Parse(time.RFC3339, w.(string))
			gt, err2 := time.Parse(time.RFC3339Nano, gs)
			if err1 != nil || err2 != nil || !wt.Equal(gt) || !strings.HasSuffix(gs, "Z") {
				t.Fatalf("%s %v.%s: %v, beklenen %v (UTC)", kind, id, key, g, w)
			}
			continue
		}
		if !reflect.DeepEqual(g, w) {
			t.Fatalf("%s %v.%s: %#v, beklenen %#v", kind, id, key, g, w)
		}
	}
	for key, g := range got {
		if _, ok := want[key]; !ok && g != nil {
			t.Fatalf("%s %v.%s: fikstürde yok ama %#v döndü", kind, id, key, g)
		}
	}
}

// shown fikstür kaydının API'deki hâli: hesapların eski Türkçe varsayılanları
// temizlenir (ledger.StripLegacyDefaults); diğer kayıtlar aynen.
func shown(list string, m map[string]any) map[string]any {
	if list != "accounts" {
		return m
	}
	a := store.Account{Kind: m["kind"].(string)}
	a.Institution, _ = m["institution"].(string)
	if n, ok := m["note"].(string); ok {
		a.Note = &n
	}
	a = ledger.StripLegacyDefaults(a)
	out := maps.Clone(m)
	out["institution"] = a.Institution
	delete(out, "note")
	if a.Note != nil {
		out["note"] = *a.Note
	}
	return out
}

func TestFinanceRoundTripsMockData(t *testing.T) {
	h, _, u, _ := setup(t, false)
	roundTripMockData(t, h, u.ID)
}

// Aynı gidiş-dönüş gerçek Mongo'da: fikstürdeki her kayıt şema doğrulayıcılarından
// geçmeli. MONGO_TEST_URI (varsayılan mongodb://127.0.0.1:27017) yoksa atlanır.
func TestFinanceRoundTripsMockDataMongo(t *testing.T) {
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
	u, err := st.UpsertUser(context.Background(), store.ProviderApple, "sub", store.Profile{DisplayName: "Ayşe"}, now)
	if err != nil {
		t.Fatal(err)
	}
	roundTripMockData(t, NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }, AllFeatures: true}, false), u.ID)
}

func roundTripMockData(t *testing.T, h http.Handler, userID store.ID) {
	t.Helper()
	fx, changes := mockChanges(t)
	total := 0
	for _, l := range entityLists {
		total += len(fx[l[0]].([]any))
	}
	res := sync(t, h, userID, changes)
	if len(res.Errors) > 0 {
		t.Fatalf("syncFinance: %+v", res.Errors)
	}
	out := res.Data["syncFinance"].(map[string]any)
	if out["upserted"] != float64(total) || out["deleted"] != float64(0) || out["serverTime"] != "2026-09-26T12:00:00Z" {
		t.Fatalf("sonuç: %v (beklenen upserted %d)", out, total)
	}

	fin := finance(t, h, userID)
	for _, l := range entityLists {
		want, got := fx[l[0]].([]any), fin[l[0]].([]any)
		if len(got) != len(want) {
			t.Fatalf("%s: %d kayıt, beklenen %d", l[0], len(got), len(want))
		}
		// Tek partide gönderilenler aynı sırayla döner (eklenme sırası).
		for i := range want {
			sameRecord(t, l[0], shown(l[0], want[i].(map[string]any)), got[i].(map[string]any))
		}
	}
	profile := fin["profile"].(map[string]any)
	wantProfile := map[string]any{
		"userName": "Ayşe", "onboarded": false, "debtStrategy": "avalanche", "debtMonthlyBudget": "0",
		"aiMessagesUsed": float64(0), "amountsHidden": false,
		"netWorthSnapshots": []any{
			map[string]any{"month": "2026-04", "value": "15200.00"},
			map[string]any{"month": "2026-05", "value": "17050.00"},
			map[string]any{"month": "2026-06", "value": "18900.00"},
			map[string]any{"month": "2026-07", "value": "20400.00"},
			map[string]any{"month": "2026-08", "value": "22160.00"},
		},
	}
	if !reflect.DeepEqual(profile, wantProfile) {
		t.Fatalf("profil:\n%v\n%v", profile, wantProfile)
	}
	if fin["serverTime"] != "2026-09-26T12:00:00Z" {
		t.Fatalf("serverTime: %v", fin["serverTime"])
	}

	// Aynı parti tekrar gelirse sonuç değişmez.
	if res := sync(t, h, userID, changes); len(res.Errors) > 0 || res.Data["syncFinance"].(map[string]any)["upserted"] != float64(total) {
		t.Fatalf("tekrar: %+v", res)
	}
	if again := finance(t, h, userID); !reflect.DeepEqual(again, fin) {
		t.Fatal("aynı parti sonucu değiştirmemeli")
	}
}

func TestFinanceDefaultsAndAuth(t *testing.T) {
	h, _, u, _ := setup(t, false)
	fin := finance(t, h, u.ID)
	emptyLists(t, fin)
	profile := fin["profile"].(map[string]any)
	if profile["userName"] != "Ayşe" || profile["debtStrategy"] != "avalanche" || profile["debtMonthlyBudget"] != "0" ||
		len(profile["netWorthSnapshots"].([]any)) != 0 {
		t.Fatalf("varsayılan profil (ad girişteki addan): %v", profile)
	}
	for _, q := range []string{financeQuery, `mutation { deleteMyAccount }`} {
		if res := query(t, h, store.ID{}, q, nil); len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
			t.Fatalf("oturumsuz: %+v", res)
		}
	}
	if res := sync(t, h, store.ID{}, map[string]any{}); len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("oturumsuz eşitleme: %+v", res)
	}
}

func TestSyncFinanceProfilePatch(t *testing.T) {
	h, _, u, _ := setup(t, false)
	profile := func() map[string]any { return finance(t, h, u.ID)["profile"].(map[string]any) }
	snaps := []any{map[string]any{"month": "2026-08", "value": "22160.00"}, map[string]any{"month": "2026-09", "value": "23397.70"}}
	mustSync(t, h, u.ID, map[string]any{"profile": map[string]any{"netWorthSnapshots": snaps, "debtStrategy": "snowball"}})
	// Gönderilmeyen alan (ve açık null) değişmez.
	mustSync(t, h, u.ID, map[string]any{"profile": map[string]any{"onboarded": true, "userName": nil}})
	p := profile()
	if p["onboarded"] != true || p["debtStrategy"] != "snowball" || p["userName"] != "Ayşe" || !reflect.DeepEqual(p["netWorthSnapshots"], snaps) {
		t.Fatalf("yalnızca gönderilen alan yazılmalı: %v", p)
	}
	// Boş liste listeyi boşaltır.
	mustSync(t, h, u.ID, map[string]any{"profile": map[string]any{"netWorthSnapshots": []any{}}})
	if p := profile(); len(p["netWorthSnapshots"].([]any)) != 0 || p["onboarded"] != true {
		t.Fatalf("boş liste listeyi boşaltmalı: %v", p)
	}
}

func TestFinanceIsolatedBetweenUsers(t *testing.T) {
	h, st, a, _ := setup(t, false)
	b, _ := st.UpsertUser(context.Background(), store.ProviderGoogle, "other", store.Profile{}, now)
	fx, changes := mockChanges(t)
	if res := sync(t, h, a.ID, changes); len(res.Errors) > 0 {
		t.Fatal(res.Errors)
	}
	emptyLists(t, finance(t, h, b.ID))

	first := fx["accounts"].([]any)[0].(map[string]any)
	id := first["id"].(string)
	mine := map[string]any{}
	for k, v := range first {
		mine[k] = v
	}
	mine["id"], mine["name"] = strings.ToLower(id), "B'nin hesabı"
	res := sync(t, h, b.ID, map[string]any{"upsertAccounts": []any{mine}, "deleteTransactions": []any{fx["transactions"].([]any)[0].(map[string]any)["id"]}})
	if len(res.Errors) > 0 || res.Data["syncFinance"].(map[string]any)["deleted"] != float64(0) {
		t.Fatalf("B, A'nın hareketini silmemeli: %+v", res)
	}
	finA, finB := finance(t, h, a.ID), finance(t, h, b.ID)
	if listLen(finA, "transactions") != len(fx["transactions"].([]any)) {
		t.Fatal("A'nın hareketleri kalmalı")
	}
	if got := finA["accounts"].([]any)[0].(map[string]any)["name"]; got != first["name"] {
		t.Fatalf("B, A'nın hesabını değiştirmemeli: %v", got)
	}
	accB := finB["accounts"].([]any)
	if len(accB) != 1 || accB[0].(map[string]any)["name"] != "B'nin hesabı" || accB[0].(map[string]any)["id"] != id {
		t.Fatalf("B'nin kendi kaydı (büyük harf kimlikle): %v", accB)
	}
	if finB["profile"].(map[string]any)["userName"] != "" {
		t.Fatal("A'nın profili B'ye geçmemeli")
	}
	if out := mustSync(t, h, b.ID, map[string]any{"deleteAccounts": []any{id}}); out["deleted"] != float64(1) {
		t.Fatalf("B kendi kaydını silmeli: %v", out)
	}
	if listLen(finance(t, h, a.ID), "accounts") != len(fx["accounts"].([]any)) {
		t.Fatal("B'nin silmesi A'yı etkilememeli")
	}
}

// at fikstür partisinde bir kaydı değiştirmek içindir: at(ch, "upsertAccounts", 2).
func at(changes map[string]any, list string, i int) map[string]any {
	return changes[list].([]any)[i].(map[string]any)
}

func TestSyncFinanceInvalidInputWritesNothing(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	cases := []struct {
		name   string
		mutate func(ch map[string]any)
		want   string // mesaj
	}{
		{"lastFour", func(ch map[string]any) { at(ch, "upsertAccounts", 2)["lastFour"] = "12a4" }, "upsertAccounts[2].lastFour: 4 rakam olmalı"},
		{"kimlik", func(ch map[string]any) { at(ch, "upsertTransactions", 0)["id"] = "abc" }, "upsertTransactions[0].id: UUID olmalı"},
		{"hesap kimliği", func(ch map[string]any) { at(ch, "upsertTransactions", 1)["accountID"] = "1" }, "upsertTransactions[1].accountID: UUID olmalı"},
		{"hedef hesap", func(ch map[string]any) { at(ch, "upsertTransactions", 25)["toAccountID"] = "x" }, "upsertTransactions[25].toAccountID: UUID olmalı"},
		{"para birimi", func(ch map[string]any) { at(ch, "upsertAccounts", 0)["currency"] = "try" }, "upsertAccounts[0].currency: 3 büyük harf olmalı (ör. TRY)"},
		{"kesim günü", func(ch map[string]any) { at(ch, "upsertAccounts", 4)["statementDay"] = 32 }, "upsertAccounts[4].statementDay: 1 ile 31 arasında olmalı"},
		{"kesim günü 0", func(ch map[string]any) { at(ch, "upsertAccounts", 4)["statementDay"] = 0 }, "upsertAccounts[4].statementDay: 1 ile 31 arasında olmalı"},
		{"taksit", func(ch map[string]any) { at(ch, "upsertAccounts", 6)["installmentsPaid"] = -1 }, "upsertAccounts[6].installmentsPaid: negatif olamaz"},
		{"hareket taksiti", func(ch map[string]any) { at(ch, "upsertTransactions", 8)["installmentTotal"] = -6 }, "upsertTransactions[8].installmentTotal: negatif olamaz"},
		{"ad", func(ch map[string]any) { at(ch, "upsertAccounts", 0)["name"] = long(201) }, "upsertAccounts[0].name: en çok 200 karakter olabilir"},
		{"kurum", func(ch map[string]any) { at(ch, "upsertAccounts", 1)["institution"] = long(201) }, "upsertAccounts[1].institution: en çok 200 karakter olabilir"},
		{"not", func(ch map[string]any) { at(ch, "upsertTransactions", 0)["note"] = long(1001) }, "upsertTransactions[0].note: en çok 1000 karakter olabilir"},
		{"sembol", func(ch map[string]any) { at(ch, "upsertGoals", 0)["symbol"] = long(201) }, "upsertGoals[0].symbol: en çok 200 karakter olabilir"},
		{"başlık", func(ch map[string]any) { at(ch, "upsertRecurring", 0)["title"] = long(201) }, "upsertRecurring[0].title: en çok 200 karakter olabilir"},
		{"bildirim", func(ch map[string]any) { at(ch, "upsertNotifications", 0)["body"] = long(1001) }, "upsertNotifications[0].body: en çok 1000 karakter olabilir"},
		{"aynı kimlik", func(ch map[string]any) { at(ch, "upsertBudgets", 1)["id"] = at(ch, "upsertBudgets", 0)["id"] }, "upsertBudgets[1].id: aynı kimlik partide iki kez var"},
		{"aynı kimlik küçük harfle", func(ch map[string]any) {
			at(ch, "upsertBudgets", 1)["id"] = strings.ToLower(at(ch, "upsertBudgets", 0)["id"].(string))
		}, "upsertBudgets[1].id: aynı kimlik partide iki kez var"},
		{"upsert ve delete", func(ch map[string]any) { ch["deleteBudgets"] = []any{at(ch, "upsertBudgets", 3)["id"]} }, "deleteBudgets[0]: aynı kimlik aynı partide hem upsert hem delete olamaz"},
		{"silinecek kimlik", func(ch map[string]any) { ch["deleteGoals"] = []any{"0C000000-0000-0000-0000-00000000000G"} }, "deleteGoals[0]: UUID olmalı"},
		{"ay biçimi", func(ch map[string]any) {
			ch["profile"].(map[string]any)["netWorthSnapshots"].([]any)[0].(map[string]any)["month"] = "2026-13"
		}, "profile.netWorthSnapshots[0].month: YYYY-MM biçiminde olmalı"},
		{"aynı ay", func(ch map[string]any) {
			ch["profile"].(map[string]any)["netWorthSnapshots"].([]any)[1].(map[string]any)["month"] = "2026-04"
		}, "profile.netWorthSnapshots[1].month: 2026-04 iki kez var"},
		{"çok anlık değer", func(ch map[string]any) {
			var snaps []any
			for i := 0; i < 121; i++ {
				snaps = append(snaps, map[string]any{"month": fmt.Sprintf("%04d-%02d", 2000+i/12, i%12+1), "value": "1.00"})
			}
			ch["profile"].(map[string]any)["netWorthSnapshots"] = snaps
		}, "profile.netWorthSnapshots: en çok 120 kayıt olabilir"},
		{"sayaç", func(ch map[string]any) { ch["profile"].(map[string]any)["aiMessagesUsed"] = -1 }, "profile.aiMessagesUsed: negatif olamaz"},
		{"kullanıcı adı", func(ch map[string]any) { ch["profile"].(map[string]any)["userName"] = long(201) }, "profile.userName: en çok 200 karakter olabilir"},
		{"boş zaman", func(ch map[string]any) { at(ch, "upsertTransactions", 3)["date"] = "" }, "upsertTransactions[3].date: RFC 3339 zaman olmalı"},
		// Skaler hataları (çözücüden önce) de INVALID_INPUT olur ve alanı söyler.
		{"virgüllü tutar", func(ch map[string]any) { at(ch, "upsertAccounts", 0)["balance"] = "17.080,00" }, `upsertAccounts[0].balance: ondalık metin olmalı ("8742.30")`},
		{"sayı tutar", func(ch map[string]any) { at(ch, "upsertTransactions", 2)["amount"] = 268.7 }, `upsertTransactions[2].amount: ondalık metin olmalı ("8742.30")`},
		{"üslü tutar", func(ch map[string]any) { at(ch, "upsertBudgets", 0)["limit"] = "1.25E4" }, `upsertBudgets[0].limit: ondalık metin olmalı ("8742.30")`},
		{"uzun tutar", func(ch map[string]any) { at(ch, "upsertGoals", 1)["saved"] = "0." + strings.Repeat("3", 38) }, "upsertGoals[1].saved: en çok 34 anlamlı basamak olabilir"},
		{"profil tutarı", func(ch map[string]any) { ch["profile"].(map[string]any)["debtMonthlyBudget"] = "1 500" }, `profile.debtMonthlyBudget: ondalık metin olmalı ("8742.30")`},
		{"anlık değer tutarı", func(ch map[string]any) {
			ch["profile"].(map[string]any)["netWorthSnapshots"].([]any)[2].(map[string]any)["value"] = "-"
		}, `profile.netWorthSnapshots[2].value: ondalık metin olmalı ("8742.30")`},
		{"bozuk zaman", func(ch map[string]any) { at(ch, "upsertRecurring", 1)["nextDate"] = "yarın" }, "upsertRecurring[1].nextDate: geçersiz değer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, _, u, _ := setup(t, false)
			_, changes := mockChanges(t)
			changes["profile"].(map[string]any)["onboarded"] = true
			tc.mutate(changes)
			res := sync(t, h, u.ID, changes)
			if len(res.Errors) != 1 || res.Errors[0].Extensions["code"] != "INVALID_INPUT" || res.Errors[0].Message != tc.want {
				t.Fatalf("beklenen INVALID_INPUT %q: %+v", tc.want, res.Errors)
			}
			field, _, _ := strings.Cut(tc.want, ":")
			if res.Errors[0].Extensions["field"] != field {
				t.Fatalf("extensions.field: %v", res.Errors[0].Extensions)
			}
			if res.Data["syncFinance"] != nil {
				t.Fatalf("sonuç dönmemeli: %v", res.Data)
			}
			fin := finance(t, h, u.ID)
			emptyLists(t, fin)
			if p := fin["profile"].(map[string]any); p["onboarded"] != false || len(p["netWorthSnapshots"].([]any)) != 0 {
				t.Fatalf("profil de yazılmamalı: %v", p)
			}
		})
	}
}

func TestSyncFinanceTooManyChanges(t *testing.T) {
	h, _, u, _ := setup(t, false)
	fx, _ := mockChanges(t)
	accounts := fx["accounts"].([]any)
	batch := func(deletes int) map[string]any {
		ids := make([]any, deletes)
		for i := range ids {
			ids[i] = fmt.Sprintf("0B000000-0000-0000-0000-%012X", 0x1000+i)
		}
		return map[string]any{
			"upsertAccounts":     accounts,
			"deleteTransactions": ids,
			"profile":            map[string]any{"onboarded": true}, // profil sayılmaz
		}
	}
	res := sync(t, h, u.ID, batch(501-len(accounts)))
	if len(res.Errors) != 1 || res.Errors[0].Extensions["code"] != "TOO_MANY_CHANGES" {
		t.Fatalf("501 kayıt TOO_MANY_CHANGES olmalı: %+v", res)
	}
	fin := finance(t, h, u.ID)
	emptyLists(t, fin)
	if fin["profile"].(map[string]any)["onboarded"] != false {
		t.Fatal("reddedilen partiden profil de yazılmamalı")
	}
	res = sync(t, h, u.ID, batch(500-len(accounts)))
	if len(res.Errors) > 0 {
		t.Fatalf("500 kayıt geçmeli: %+v", res.Errors)
	}
	if out := res.Data["syncFinance"].(map[string]any); out["upserted"] != float64(len(accounts)) || out["deleted"] != float64(0) {
		t.Fatalf("sonuç: %v", out)
	}
}

func TestDeleteMyAccount(t *testing.T) {
	h, st, a, conv := setup(t, false)
	ctx := context.Background()
	b, _ := st.UpsertUser(ctx, store.ProviderGoogle, "other", store.Profile{DisplayName: "Can"}, now)
	bConv, _ := st.CreateConversation(ctx, b.ID, "B", now)
	_, changes := mockChanges(t)
	for _, u := range []store.ID{a.ID, b.ID} {
		if res := sync(t, h, u, changes); len(res.Errors) > 0 {
			t.Fatal(res.Errors)
		}
		if _, err := st.ReplaceMemory(ctx, u, []string{"Evden çalışıyor"}, nil, now); err != nil {
			t.Fatal(err)
		}
	}

	res := query(t, h, a.ID, `mutation { deleteMyAccount }`, nil)
	if len(res.Errors) > 0 || res.Data["deleteMyAccount"] != true {
		t.Fatalf("deleteMyAccount: %+v", res)
	}
	// Kullanıcı kaydı silindi: aynı kimlikle finance artık oturum ister.
	if res := query(t, h, a.ID, financeQuery, nil); len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("silinen kullanıcı: %+v", res)
	}
	stA, err := st.FinanceState(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(stA.Accounts) + len(stA.Transactions) + len(stA.Budgets) + len(stA.Goals) + len(stA.Recurring) + len(stA.Notifications); n != 0 {
		t.Fatalf("A'nın finans verisi silinmeli: %d", n)
	}
	if p := stA.Profile; p.UserName != "" || len(p.NetWorthSnapshots) != 0 {
		t.Fatalf("A'nın profili silinmeli: %+v", p)
	}
	if _, err := st.GetUser(ctx, a.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("A'nın kaydı silinmeli: %v", err)
	}
	if _, err := st.GetConversation(ctx, a.ID, conv.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("A'nın sohbeti silinmeli")
	}
	if items, _ := st.ListMemory(ctx, a.ID); len(items) != 0 {
		t.Fatal("A'nın hafızası silinmeli")
	}

	finB := finance(t, h, b.ID)
	fx := mockData(t)
	for _, l := range entityLists {
		if listLen(finB, l[0]) != len(fx[l[0]].([]any)) {
			t.Fatalf("B'nin %s verisi kalmalı", l[0])
		}
	}
	if finB["profile"].(map[string]any)["userName"] != "Ayşe" {
		t.Fatal("B'nin profili kalmalı")
	}
	if _, err := st.GetConversation(ctx, b.ID, bConv.ID); err != nil {
		t.Fatalf("B'nin sohbeti kalmalı: %v", err)
	}
	if items, _ := st.ListMemory(ctx, b.ID); len(items) != 1 {
		t.Fatal("B'nin hafızası kalmalı")
	}
}
