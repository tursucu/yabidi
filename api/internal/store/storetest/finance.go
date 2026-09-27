package storetest

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

var istanbul = time.FixedZone("Europe/Istanbul", 3*3600)

func ptr[T any](v T) *T { return &v }

func dec(s string) decimal.Decimal { return decimal.MustParse(s) }

func uuid(prefix string, n int) string {
	return prefix + "000000-0000-0000-0000-" + strings.Repeat("0", 11) + string(rune('0'+n))
}

func sampleAccount(id string) store.Account {
	return store.Account{
		ID: id, Name: "Garanti Bonus", Institution: "Garanti BBVA", LastFour: ptr("4821"), Kind: "creditCard",
		Balance: dec("8742.30"), Currency: "TRY", Note: ptr("Ana kart"), MonthChangePercent: ptr(2.4),
		CardLimit: dec("40000.00").Ptr(), StatementDay: ptr(30), MonthlyInterestPercent: dec("4.25").Ptr(),
		AnnualInterestPercent: dec("51.00").Ptr(), MinimumPayment: dec("1748.46").Ptr(), MinimumPaymentPercent: dec("20.00").Ptr(),
		NextPaymentAmount: dec("2190.00").Ptr(), NextPaymentDate: ptr(time.Date(2026, 10, 12, 12, 0, 0, 0, istanbul)),
		OriginalBalance: dec("12000.00").Ptr(), InstallmentsPaid: ptr(0), InstallmentsTotal: ptr(36),
	}
}

func sampleTransaction(id, accountID string) store.Transaction {
	return store.Transaction{
		ID: id, Title: "Mahalle Market", Amount: dec("642.50"), Kind: "expense", Category: "market",
		AccountID: ptr(accountID), Date: time.Date(2026, 9, 26, 14, 32, 0, 0, istanbul), Note: ptr("Haftalık alışveriş"),
		Source: "receipt", ReceiptMatched: true, Currency: "TRY",
	}
}

// fullChanges her türden birer kayıt içerir.
func fullChanges() store.FinanceChanges {
	acc := uuid("0A", 1)
	return store.FinanceChanges{
		UpsertAccounts:     []store.Account{sampleAccount(acc)},
		UpsertTransactions: []store.Transaction{sampleTransaction(uuid("0B", 1), acc)},
		UpsertBudgets:      []store.Budget{{ID: uuid("0D", 1), Category: "home", Limit: dec("12500.00"), IsFixed: true}},
		UpsertGoals: []store.Goal{{ID: uuid("0C", 1), Name: "Acil durum fonu", Symbol: "lifepreserver",
			Target: dec("60000.00"), Saved: dec("25400.00"), SavedThisMonth: dec("2000.00"),
			Deadline: ptr(time.Date(2027, 6, 30, 12, 0, 0, 0, istanbul)), AccountID: ptr(acc)}},
		UpsertRecurring: []store.RecurringPayment{{ID: uuid("0E", 1), Title: "Kira", Amount: dec("12500.00"),
			Category: "home", AccountID: ptr(acc), Frequency: "monthly", NextDate: time.Date(2026, 10, 5, 12, 0, 0, 0, istanbul)}},
		UpsertNotifications: []store.Notification{{ID: uuid("0F", 1), Title: "Maaş yattı", Body: "+42.500,00 ₺",
			Date: time.Date(2026, 9, 25, 9, 0, 0, 0, istanbul), Kind: "income", IsRead: true, Tone: "normal"}},
		Profile: &store.FinanceProfilePatch{Onboarded: ptr(true), DebtMonthlyBudget: ptr(dec("1500.00"))},
	}
}

func apply(t *testing.T, s store.Store, userID store.ID, ch store.FinanceChanges) (int, int) {
	t.Helper()
	up, del, err := s.ApplyFinanceChanges(context.Background(), userID, ch, t0)
	if err != nil {
		t.Fatal(err)
	}
	return up, del
}

func state(t *testing.T, s store.Store, userID store.ID) store.FinanceState {
	t.Helper()
	st, err := s.FinanceState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func counts(st store.FinanceState) [6]int {
	return [6]int{len(st.Accounts), len(st.Transactions), len(st.Budgets), len(st.Goals), len(st.Recurring), len(st.Notifications)}
}

func testFinanceIsolation(t *testing.T, s store.Store) {
	a := mustUser(t, s, "fin-a")
	b := mustUser(t, s, "fin-b")
	id := uuid("0A", 1)
	apply(t, s, a.ID, fullChanges())

	if _, del := apply(t, s, b.ID, store.FinanceChanges{DeleteAccounts: []string{id}, DeleteTransactions: []string{uuid("0B", 1)}}); del != 0 {
		t.Fatalf("B, A'nın kaydını silmemeli: %d", del)
	}
	if st := state(t, s, b.ID); counts(st) != [6]int{} {
		t.Fatalf("B, A'nın verisini görmemeli: %v", counts(st))
	}
	other := sampleAccount(id)
	other.Name, other.Balance = "B'nin hesabı", dec("1.00")
	if up, _ := apply(t, s, b.ID, store.FinanceChanges{UpsertAccounts: []store.Account{other}}); up != 1 {
		t.Fatalf("B'nin upsert'i: %d", up)
	}
	stA, stB := state(t, s, a.ID), state(t, s, b.ID)
	if len(stA.Accounts) != 1 || stA.Accounts[0].Name != "Garanti Bonus" || stA.Accounts[0].Balance != "8742.30" {
		t.Fatalf("B, A'nın kaydını değiştirmemeli: %+v", stA.Accounts)
	}
	if len(stB.Accounts) != 1 || stB.Accounts[0].Name != "B'nin hesabı" || stB.Accounts[0].UserID != b.ID {
		t.Fatalf("aynı UUID B için ayrı kayıt olmalı: %+v", stB.Accounts)
	}
	if counts(stA) != [6]int{1, 1, 1, 1, 1, 1} || stA.Accounts[0].UserID != a.ID {
		t.Fatalf("A'nın verisi: %v", counts(stA))
	}
	if _, del := apply(t, s, b.ID, store.FinanceChanges{DeleteAccounts: []string{id}}); del != 1 {
		t.Fatalf("B kendi kaydını silebilmeli: %d", del)
	}
	if st := state(t, s, a.ID); len(st.Accounts) != 1 {
		t.Fatal("B'nin silmesi A'nın kaydını silmemeli")
	}
	if st := state(t, s, b.ID); st.Profile.Onboarded || st.Profile.DebtMonthlyBudget != "0" {
		t.Fatalf("A'nın profili B'ye geçmemeli: %+v", st.Profile)
	}
}

func testFinanceIdempotent(t *testing.T, s store.Store) {
	u := mustUser(t, s, "fin-idem")
	ch := fullChanges()
	ch.DeleteBudgets = []string{uuid("0D", 9)}
	up1, del1 := apply(t, s, u.ID, ch)
	first := state(t, s, u.ID)
	up2, del2 := apply(t, s, u.ID, ch)
	second := state(t, s, u.ID)
	if up1 != 6 || up2 != 6 || del1 != 0 || del2 != 0 {
		t.Fatalf("sayılar: %d/%d %d/%d", up1, up2, del1, del2)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("aynı parti sonucu değiştirmemeli:\n%+v\n%+v", first, second)
	}
	if counts(second) != [6]int{1, 1, 1, 1, 1, 1} {
		t.Fatalf("kayıtlar çoğalmamalı: %v", counts(second))
	}
	if !second.Accounts[0].UpdatedAt.Equal(t0) {
		t.Fatalf("updatedAt: %v", second.Accounts[0].UpdatedAt)
	}
}

func testFinanceReplace(t *testing.T, s store.Store) {
	u := mustUser(t, s, "fin-replace")
	id := uuid("0A", 1)
	apply(t, s, u.ID, store.FinanceChanges{UpsertAccounts: []store.Account{sampleAccount(id)}})
	bare := store.Account{ID: id, Name: "Nakit", Institution: "Cüzdan", Kind: "cash", Balance: dec("1240.00"), Currency: "TRY", IsManual: true}
	apply(t, s, u.ID, store.FinanceChanges{UpsertAccounts: []store.Account{bare}})
	st := state(t, s, u.ID)
	if len(st.Accounts) != 1 {
		t.Fatalf("tek kayıt kalmalı: %d", len(st.Accounts))
	}
	got := st.Accounts[0]
	got.UserID, got.UpdatedAt = store.ID{}, time.Time{}
	if !reflect.DeepEqual(got, bare) {
		t.Fatalf("verilmeyen alanlar silinmeli:\n%+v\n%+v", got, bare)
	}

	g := fullChanges().UpsertGoals[0]
	apply(t, s, u.ID, store.FinanceChanges{UpsertGoals: []store.Goal{g}})
	g.Deadline, g.AccountID, g.CompletedAt = nil, nil, ptr(time.Date(2026, 8, 20, 12, 0, 0, 0, istanbul))
	apply(t, s, u.ID, store.FinanceChanges{UpsertGoals: []store.Goal{g}})
	goal := state(t, s, u.ID).Goals[0]
	if goal.Deadline != nil || goal.AccountID != nil || goal.CompletedAt == nil {
		t.Fatalf("hedef tamamen değişmeli: %+v", goal)
	}
}

func testFinanceDeleteMissing(t *testing.T, s store.Store) {
	u := mustUser(t, s, "fin-del")
	missing := []string{uuid("0A", 7)}
	_, del := apply(t, s, u.ID, store.FinanceChanges{
		DeleteAccounts: missing, DeleteTransactions: missing, DeleteBudgets: missing,
		DeleteGoals: missing, DeleteRecurring: missing, DeleteNotifications: missing,
	})
	if del != 0 {
		t.Fatalf("olmayan kimlik sayılmamalı: %d", del)
	}
	apply(t, s, u.ID, fullChanges())
	// Küçük harfli kimlik de aynı kaydı bulur; aynı kimlik iki kez verilse de bir kez sayılır.
	lower := strings.ToLower(uuid("0A", 1))
	_, del = apply(t, s, u.ID, store.FinanceChanges{DeleteAccounts: []string{lower, uuid("0A", 1)}, DeleteGoals: missing})
	if del != 1 {
		t.Fatalf("yalnızca gerçekten silinen sayılmalı: %d", del)
	}
	if st := state(t, s, u.ID); counts(st) != [6]int{0, 1, 1, 1, 1, 1} {
		t.Fatalf("kalanlar: %v", counts(st))
	}
}

func testFinanceRoundTrip(t *testing.T, s store.Store) {
	u := mustUser(t, s, "fin-round")
	values := []string{"0.10", "8742.30", "3.195", "-640.00", "12500.00"}
	acc := sampleAccount(strings.ToLower(uuid("0A", 1)))
	acc.Balance, acc.CardLimit, acc.MonthlyInterestPercent = dec(values[1]), dec(values[4]).Ptr(), dec(values[2]).Ptr()
	acc.MinimumPayment, acc.OriginalBalance = dec(values[0]).Ptr(), dec(values[3]).Ptr()
	// Nanosaniyeli, İstanbul saatli zaman: UTC ve milisaniyeye iner.
	when := time.Date(2026, 9, 26, 14, 32, 5, 123456789, istanbul)
	acc.NextPaymentDate = &when
	var txs []store.Transaction
	var snaps []store.NetWorthSnapshot
	for i, v := range values {
		tx := sampleTransaction(uuid("0B", i+1), strings.ToLower(uuid("0A", 1)))
		tx.Amount, tx.ApproxTRY, tx.Date = dec(v), dec(v).Ptr(), when
		txs = append(txs, tx)
		snaps = append(snaps, store.NetWorthSnapshot{Month: "2026-0" + string(rune('1'+i)), Value: dec(v)})
	}
	apply(t, s, u.ID, store.FinanceChanges{
		UpsertAccounts: []store.Account{acc}, UpsertTransactions: txs,
		Profile: &store.FinanceProfilePatch{DebtMonthlyBudget: ptr(dec("0.10")), NetWorthSnapshots: &snaps},
	})
	st := state(t, s, u.ID)
	a := st.Accounts[0]
	if a.Balance != "8742.30" || *a.CardLimit != "12500.00" || *a.MonthlyInterestPercent != "3.195" ||
		*a.MinimumPayment != "0.10" || *a.OriginalBalance != "-640.00" || *a.MinimumPaymentPercent != "20.00" ||
		a.AnnualInterestPercent == nil || *a.AnnualInterestPercent != "51.00" {
		t.Fatalf("hesap tutarları aynen dönmeli: %+v", a)
	}
	if a.ID != uuid("0A", 1) || *st.Transactions[0].AccountID != uuid("0A", 1) {
		t.Fatalf("kimlikler büyük harf olmalı: %s %s", a.ID, *st.Transactions[0].AccountID)
	}
	want := when.UTC().Truncate(time.Millisecond)
	if !a.NextPaymentDate.Equal(want) || a.NextPaymentDate.Location() != time.UTC || a.NextPaymentDate.Nanosecond() != 123000000 {
		t.Fatalf("zaman UTC milisaniye olmalı: %v", a.NextPaymentDate)
	}
	for i, tx := range st.Transactions {
		if tx.Amount.String() != values[i] || tx.ApproxTRY.String() != values[i] {
			t.Fatalf("hareket %d: %q %q, beklenen %q", i, tx.Amount, *tx.ApproxTRY, values[i])
		}
		if !tx.Date.Equal(want) || tx.Date.Location() != time.UTC {
			t.Fatalf("hareket zamanı: %v", tx.Date)
		}
	}
	p := st.Profile
	if p.DebtMonthlyBudget != "0.10" || len(p.NetWorthSnapshots) != len(values) {
		t.Fatalf("profil: %+v", p)
	}
	for i, sn := range p.NetWorthSnapshots {
		if sn.Value.String() != values[i] || sn.Month != snaps[i].Month {
			t.Fatalf("anlık değer %d: %+v", i, sn)
		}
	}
}

func testFinanceOrder(t *testing.T, s store.Store) {
	u := mustUser(t, s, "fin-order")
	b := func(n int, limit string) store.Budget {
		return store.Budget{ID: uuid("0D", n), Category: "market", Limit: dec(limit)}
	}
	apply(t, s, u.ID, store.FinanceChanges{UpsertBudgets: []store.Budget{b(3, "1.00"), b(1, "1.00"), b(2, "1.00")}})
	apply(t, s, u.ID, store.FinanceChanges{UpsertBudgets: []store.Budget{b(1, "9.00"), b(4, "1.00")}})
	ids := func() string {
		var out []string
		for _, x := range state(t, s, u.ID).Budgets {
			out = append(out, x.ID[len(x.ID)-1:]+"="+x.Limit.String())
		}
		return strings.Join(out, " ")
	}
	if got := ids(); got != "3=1.00 1=9.00 2=1.00 4=1.00" {
		t.Fatalf("eklenme sırası korunmalı, upsert yer değiştirmemeli: %s", got)
	}
	apply(t, s, u.ID, store.FinanceChanges{DeleteBudgets: []string{uuid("0D", 3)}})
	apply(t, s, u.ID, store.FinanceChanges{UpsertBudgets: []store.Budget{b(3, "2.00")}})
	if got := ids(); got != "1=9.00 2=1.00 4=1.00 3=2.00" {
		t.Fatalf("silinip yeniden eklenen sona gelmeli: %s", got)
	}
}

func testFinanceProfile(t *testing.T, s store.Store) {
	ctx := context.Background()
	u, err := s.UpsertUser(ctx, store.ProviderApple, "fin-profile", store.Profile{DisplayName: "  Ayşe  Yılmaz "}, t0)
	if err != nil {
		t.Fatal(err)
	}
	other := mustUser(t, s, "fin-profile-2")
	want := withNotifyDefaults(store.FinanceProfile{UserName: "Ayşe", DebtStrategy: "avalanche", DebtMonthlyBudget: "0", NetWorthSnapshots: []store.NetWorthSnapshot{}})
	if p := state(t, s, u.ID).Profile; !reflect.DeepEqual(p, want) {
		t.Fatalf("varsayılan profil:\n%+v\n%+v", p, want)
	}
	if p := state(t, s, other.ID).Profile; p.UserName != "" {
		t.Fatalf("adı olmayanın userName'i boş olmalı: %q", p.UserName)
	}

	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{Onboarded: ptr(true)}})
	want.Onboarded = true
	if p := state(t, s, u.ID).Profile; !reflect.DeepEqual(p, want) {
		t.Fatalf("yalnızca onboarded değişmeli:\n%+v\n%+v", p, want)
	}

	three := []store.NetWorthSnapshot{{Month: "2026-06", Value: dec("18900.00")}, {Month: "2026-07", Value: dec("20400.00")}, {Month: "2026-08", Value: dec("22160.00")}}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{
		UserName: ptr("Ayşe Y."), DebtStrategy: ptr("snowball"), DebtMonthlyBudget: ptr(dec("1500.00")),
		AIMessagesUsed: ptr(7), AmountsHidden: ptr(true), NetWorthSnapshots: &three,
	}})
	want = withNotifyDefaults(store.FinanceProfile{UserName: "Ayşe Y.", Onboarded: true, DebtStrategy: "snowball", DebtMonthlyBudget: "1500.00",
		AIMessagesUsed: 7, AmountsHidden: true, NetWorthSnapshots: three})
	if p := state(t, s, u.ID).Profile; !reflect.DeepEqual(p, want) {
		t.Fatalf("tüm alanlar:\n%+v\n%+v", p, want)
	}

	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{AIMessagesUsed: ptr(0), AmountsHidden: ptr(false)}})
	want.AIMessagesUsed, want.AmountsHidden = 0, false
	if p := state(t, s, u.ID).Profile; !reflect.DeepEqual(p, want) {
		t.Fatalf("sıfır ve false da yazılmalı, liste değişmemeli:\n%+v\n%+v", p, want)
	}

	one := []store.NetWorthSnapshot{{Month: "2026-09", Value: dec("23397.70")}}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &one}})
	if p := state(t, s, u.ID).Profile; !reflect.DeepEqual(p.NetWorthSnapshots, one) {
		t.Fatalf("liste tamamen değişmeli: %+v", p.NetWorthSnapshots)
	}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &[]store.NetWorthSnapshot{}, UserName: ptr("")}})
	p := state(t, s, u.ID).Profile
	if p.NetWorthSnapshots == nil || len(p.NetWorthSnapshots) != 0 || p.UserName != "" {
		t.Fatalf("boş liste listeyi boşaltmalı, boş ad yazılmalı: %+v", p)
	}
	if p := state(t, s, other.ID).Profile; p.Onboarded || p.DebtStrategy != "avalanche" {
		t.Fatalf("başka kullanıcının profili değişmemeli: %+v", p)
	}

	// Bildirim tercihleri: yalnızca gönderilen yazılır; false ve 0 da yazılır.
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{
		NotifyPayments: ptr(false), PaymentReminderDays: ptr(0), NotifyWeekly: ptr(true), TimeZone: ptr("America/New_York"),
	}})
	p = state(t, s, u.ID).Profile
	if p.NotifyPayments || p.PaymentReminderDays != 0 || !p.NotifyBudget || !p.NotifyWeekly || p.TimeZone != "America/New_York" {
		t.Fatalf("tercihler: %+v", p)
	}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NotifyBudget: ptr(false)}})
	p = state(t, s, u.ID).Profile
	if p.NotifyBudget || p.NotifyPayments || p.TimeZone != "America/New_York" || p.UserName != "" {
		t.Fatalf("yalnızca notifyBudget değişmeli: %+v", p)
	}
	if p := state(t, s, other.ID).Profile; !p.NotifyPayments || p.PaymentReminderDays != 3 || p.TimeZone != "Europe/Istanbul" {
		t.Fatalf("başka kullanıcının tercihleri varsayılan kalmalı: %+v", p)
	}

	// Ülke ve dil: yazılmamışsa boş; taban para birimi yazılmadıysa ülkeden gelir
	// (ülke de yoksa TRY), yazıldıysa kullanıcının seçimidir.
	if p := state(t, s, u.ID).Profile; p.Country != "" || p.Locale != "" || p.BaseCurrency != "TRY" {
		t.Fatalf("ülkesiz profil: %+v", p)
	}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{Country: ptr("CA"), Locale: ptr("fr-CA")}})
	p = state(t, s, u.ID).Profile
	if p.Country != "CA" || p.Locale != "fr-CA" || p.BaseCurrency != "CAD" || p.TimeZone != "America/New_York" {
		t.Fatalf("ülke ve dil: %+v", p)
	}
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{BaseCurrency: ptr("USD")}})
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{Country: ptr("TR"), Locale: ptr("tr-TR")}})
	p = state(t, s, u.ID).Profile
	if p.Country != "TR" || p.Locale != "tr-TR" || p.BaseCurrency != "USD" {
		t.Fatalf("seçilen taban para birimi ülke değişince kalmalı: %+v", p)
	}
	if p := state(t, s, other.ID).Profile; p.Country != "" || p.Locale != "" || p.BaseCurrency != "TRY" {
		t.Fatalf("başka kullanıcının ülkesi boş kalmalı: %+v", p)
	}
	// Yalnızca profil: FinanceState'teki profille aynı (ad dahil); profili olmayan kullanıcıda varsayılanlar.
	for _, id := range []store.ID{u.ID, other.ID, store.NewID()} {
		got, err := s.FinanceProfile(ctx, id)
		if err != nil || !reflect.DeepEqual(got, state(t, s, id).Profile) {
			t.Fatalf("FinanceProfile: %+v %v", got, err)
		}
	}
}

// withNotifyDefaults profile bildirim tercihlerinin varsayılanlarını yazar.
func withNotifyDefaults(p store.FinanceProfile) store.FinanceProfile {
	p.NotifyPayments, p.PaymentReminderDays = store.DefaultNotifyPayments, store.DefaultPaymentReminderDays
	p.NotifyBudget, p.NotifyWeekly, p.TimeZone = store.DefaultNotifyBudget, store.DefaultNotifyWeekly, store.DefaultTimeZone
	p.BaseCurrency = store.DefaultBaseCurrency
	return p
}

func testDeleteUserData(t *testing.T, s store.Store) {
	ctx := context.Background()
	type seeded struct {
		user store.User
		conv store.Conversation
		hash string
	}
	seed := func(sub, phone string) seeded {
		u, err := s.UpsertUser(ctx, store.ProviderGoogle, sub, store.Profile{DisplayName: "Ali Veli"}, t0)
		if err != nil {
			t.Fatal(err)
		}
		apply(t, s, u.ID, fullChanges())
		c, err := s.CreateConversation(ctx, u.ID, "t", t0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AppendMessages(ctx, u.ID, c.ID, []store.Message{userText("soru"), assistantText("cevap")}, t0); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReplaceMemory(ctx, u.ID, []string{"Evden çalışıyor", "Yaz tatili için biriktiriyor"}, nil, t0); err != nil {
			t.Fatal(err)
		}
		items, _ := s.ListMemory(ctx, u.ID)
		if ok, err := s.DeleteMemoryItem(ctx, u.ID, items[0].ID, t0); !ok || err != nil {
			t.Fatalf("mezar taşı: %v", err)
		}
		h := hash64(sub)
		if err := s.CreateSession(ctx, store.Session{ID: store.NewID(), UserID: u.ID, FamilyID: store.NewID(), TokenHash: h,
			CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if err := s.RegisterDevice(ctx, u.ID, sampleDevice("tok-"+sub), t0); err != nil {
			t.Fatal(err)
		}
		if ok, err := s.SaveVerificationCode(ctx, sampleCode(store.CodePhone, phone, &u.ID), nil); !ok || err != nil {
			t.Fatalf("telefon kodu: %v %v", ok, err)
		}
		if ok, err := s.ClaimReminder(ctx, u.ID, "weekly:2026-09-27", t0); !ok || err != nil {
			t.Fatalf("hatırlatma: %v %v", ok, err)
		}
		return seeded{user: u, conv: c, hash: h}
	}
	a, b := seed("del-a", "+905320000001"), seed("del-b", "+905320000002")

	if err := s.DeleteUserData(ctx, a.user.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUserData(ctx, a.user.ID); err != nil {
		t.Fatalf("tekrar silmek hata vermemeli: %v", err)
	}
	st := state(t, s, a.user.ID)
	if counts(st) != [6]int{} || st.Profile.Onboarded || st.Profile.UserName != "" || st.Profile.DebtMonthlyBudget != "0" {
		t.Fatalf("A'nın finans verisi ve profili silinmeli: %v %+v", counts(st), st.Profile)
	}
	if list, _, _ := s.ListConversations(ctx, a.user.ID, 10, ""); len(list) != 0 {
		t.Fatal("A'nın sohbetleri silinmeli")
	}
	if msgs, _ := s.RecentMessages(ctx, a.user.ID, a.conv.ID, 10); len(msgs) != 0 {
		t.Fatal("A'nın mesajları silinmeli")
	}
	if items, _ := s.ListMemory(ctx, a.user.ID); len(items) != 0 {
		t.Fatal("A'nın hafızası silinmeli")
	}
	if tomb, _ := s.MemoryTombstones(ctx, a.user.ID); len(tomb) != 0 {
		t.Fatal("A'nın mezar taşları silinmeli")
	}
	if _, err := s.SessionByTokenHash(ctx, a.hash); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("A'nın oturumları silinmeli: %v", err)
	}
	if _, err := s.GetUser(ctx, a.user.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("A'nın kullanıcı kaydı silinmeli: %v", err)
	}
	if list, _ := s.ListDevices(ctx, a.user.ID); len(list) != 0 {
		t.Fatal("A'nın cihazları silinmeli")
	}
	if _, err := s.VerificationCode(ctx, store.CodePhone, "+905320000001"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("A'nın telefon kodu silinmeli: %v", err)
	}
	if ok, _ := s.ClaimReminder(ctx, a.user.ID, "weekly:2026-09-27", t0); !ok {
		t.Fatal("A'nın hatırlatma kayıtları silinmeli")
	}

	stB := state(t, s, b.user.ID)
	if counts(stB) != [6]int{1, 1, 1, 1, 1, 1} || !stB.Profile.Onboarded || stB.Profile.UserName != "Ali" {
		t.Fatalf("B'nin finans verisi kalmalı: %v %+v", counts(stB), stB.Profile)
	}
	if msgs, _ := s.RecentMessages(ctx, b.user.ID, b.conv.ID, 10); len(msgs) != 2 {
		t.Fatal("B'nin mesajları kalmalı")
	}
	if items, _ := s.ListMemory(ctx, b.user.ID); len(items) != 1 {
		t.Fatal("B'nin hafızası kalmalı")
	}
	if tomb, _ := s.MemoryTombstones(ctx, b.user.ID); len(tomb) != 1 {
		t.Fatal("B'nin mezar taşı kalmalı")
	}
	if _, err := s.SessionByTokenHash(ctx, b.hash); err != nil {
		t.Fatalf("B'nin oturumu kalmalı: %v", err)
	}
	if _, err := s.GetUser(ctx, b.user.ID); err != nil {
		t.Fatalf("B'nin kaydı kalmalı: %v", err)
	}
	if list, _ := s.ListDevices(ctx, b.user.ID); len(list) != 1 {
		t.Fatal("B'nin cihazı kalmalı")
	}
	if _, err := s.VerificationCode(ctx, store.CodePhone, "+905320000002"); err != nil {
		t.Fatalf("B'nin telefon kodu kalmalı: %v", err)
	}
	if ok, _ := s.ClaimReminder(ctx, b.user.ID, "weekly:2026-09-27", t0); ok {
		t.Fatal("B'nin hatırlatma kaydı kalmalı")
	}

	// E-posta kullanıcısı: adresine giden giriş kodu da silinir, başka adresinki kalır.
	e, err := s.UpsertUser(ctx, store.ProviderEmail, "sil@ornek.com", store.Profile{Email: "sil@ornek.com", EmailVerified: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"sil@ornek.com", "kal@ornek.com"} {
		if ok, err := s.SaveVerificationCode(ctx, sampleCode(store.CodeEmail, target, nil), nil); !ok || err != nil {
			t.Fatalf("e-posta kodu: %v %v", ok, err)
		}
	}
	if err := s.DeleteUserData(ctx, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.VerificationCode(ctx, store.CodeEmail, "sil@ornek.com"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("silinen kullanıcının giriş kodu silinmeli: %v", err)
	}
	if _, err := s.VerificationCode(ctx, store.CodeEmail, "kal@ornek.com"); err != nil {
		t.Fatalf("başka adresin kodu kalmalı: %v", err)
	}
}
