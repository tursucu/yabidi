package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

var (
	istanbul = calc.Istanbul()
	// seedAt örnek verinin yazıldığı an: 26 Eylül 2026 12:00, İstanbul.
	seedAt = time.Date(2026, 9, 26, 12, 0, 0, 0, istanbul)
)

// testStores bellek deposu ve (ulaşılabilirse) Mongo: MONGO_TEST_URI, varsayılan
// mongodb://127.0.0.1:27017; her çağrı rastgele bir veritabanı açar ve siler.
func testStores(t *testing.T) map[string]store.Store {
	t.Helper()
	out := map[string]store.Store{"bellek": memstore.New()}
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		uri = "mongodb://127.0.0.1:27017"
	}
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s, err := mongostore.Connect(ctx, uri, "yabidi_test_"+hex.EncodeToString(buf))
	if err != nil {
		t.Logf("MongoDB'ye ulaşılamadı (%s), yalnızca bellek deposu: %v", uri, err)
		return out
	}
	if err := s.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = s.DropDatabase(context.Background())
		_ = s.Close(context.Background())
	})
	out["mongo"] = s
	return out
}

// eachStore testi iki depoda da çalıştırır.
func eachStore(t *testing.T, fn func(t *testing.T, st store.Store)) {
	for name, st := range testStores(t) {
		t.Run(name, func(t *testing.T) { fn(t, st) })
	}
}

// mockData spec/mock-data.json; JSON alan adları depo modelleriyle aynı.
type mockData struct {
	Accounts     []store.Account          `json:"accounts"`
	Transactions []store.Transaction      `json:"transactions"`
	Goals        []store.Goal             `json:"goals"`
	Recurring    []store.RecurringPayment `json:"recurring"`
}

// seedUser kullanıcı açar ve örnek veriyi eşitleme yoluyla yazar.
func seedUser(t *testing.T, st store.Store, sub, timeZone string) store.ID {
	t.Helper()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderDev, sub, store.Profile{}, seedAt)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", "mock-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m mockData
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	ch := store.FinanceChanges{UpsertAccounts: m.Accounts, UpsertTransactions: m.Transactions, UpsertGoals: m.Goals,
		UpsertRecurring: m.Recurring, Profile: &store.FinanceProfilePatch{TimeZone: &timeZone}}
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, ch, seedAt); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// run zamanlayıcının yaptığı gibi hatırlatma verisini okuyup işleri çalıştırır.
func run(t *testing.T, r *Runner, st store.Store, userID store.ID, now time.Time) []Done {
	t.Helper()
	ctx := context.Background()
	data, err := st.ReminderData(ctx, userID, now.Add(-40*24*time.Hour), now.Add(32*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	done, err := r.RunUser(ctx, userID, now, data)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func keys(done []Done) string {
	var out []string
	for _, d := range done {
		out = append(out, d.Key)
	}
	return strings.Join(out, " ")
}

func finance(t *testing.T, st store.Store, userID store.ID) store.FinanceState {
	t.Helper()
	fs, err := st.FinanceState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func ledgerState(t *testing.T, st store.Store, userID store.ID) store.LedgerState {
	t.Helper()
	ls, err := st.LedgerState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return ls
}

// Ay başı: ayın ilk turunda başka aya ait birikim ve sohbet sayacı sıfırlanır;
// aynı ay içinde (ya da yeniden açılışta) bir daha çalışmaz.
func TestMonthStart(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		ctx := context.Background()
		userID := seedUser(t, st, "month", "Europe/Istanbul")
		for i := 0; i < 7; i++ {
			if _, _, err := st.IncrementAIMessages(ctx, userID, "2026-09", 10, seedAt); err != nil {
				t.Fatal(err)
			}
		}
		r := &Runner{Store: st}
		// Eylül içinde: bu ay yazılan birikim ve bu ayın sayacı kalır.
		if done := run(t, r, st, userID, time.Date(2026, 9, 28, 9, 0, 0, 0, istanbul)); keys(done) != "job:month:2026-09" ||
			done[0].Detail != "hedef=0 sohbetSayacı=false" {
			t.Fatalf("eylül: %+v", done)
		}
		fs := finance(t, st, userID)
		if fs.Goals[0].SavedThisMonth != "2000.00" || fs.Profile.AIMessagesUsed != 7 {
			t.Fatalf("eylülde sıfırlanmamalı: %+v %d", fs.Goals[0], fs.Profile.AIMessagesUsed)
		}
		// New York'ta 1 Ekim 01:00Z hâlâ Eylül; İstanbul'da Ekim.
		ny := seedUser(t, st, "month-ny", "America/New_York")
		if k := keys(run(t, r, st, ny, time.Date(2026, 10, 1, 1, 0, 0, 0, time.UTC))); !strings.Contains(k, "job:month:2026-09") || strings.Contains(k, "2026-10") {
			t.Fatalf("new york: %s", k)
		}
		oct := time.Date(2026, 10, 1, 0, 5, 0, 0, istanbul)
		done := run(t, r, st, userID, oct)
		if keys(done) != "job:month:2026-10" || done[0].Detail != "hedef=2 sohbetSayacı=true" {
			t.Fatalf("ekim: %+v", done)
		}
		fs = finance(t, st, userID)
		if fs.Goals[0].SavedThisMonth != "0.00" || fs.Goals[1].SavedThisMonth != "0.00" || fs.Profile.AIMessagesUsed != 0 {
			t.Fatalf("ekimde sıfırlanmalı: %+v %d", fs.Goals, fs.Profile.AIMessagesUsed)
		}
		if g := ledgerState(t, st, userID).Goals[0]; g.SavedMonth != "2026-10" || g.Saved != "25400.00" {
			t.Fatalf("hedefin ayı yazılmalı, birikim kalmalı: %+v", g)
		}
		// Aynı ay: bu süreçte (bellekten) ve yeniden açılışta (anahtardan) çalışmaz.
		if done := run(t, r, st, userID, oct.Add(5*time.Minute)); len(done) != 0 {
			t.Fatalf("ikinci tur: %+v", done)
		}
		if done := run(t, &Runner{Store: st}, st, userID, oct.Add(10*time.Minute)); len(done) != 0 {
			t.Fatalf("yeniden açılış: %+v", done)
		}
	})
}

// Ödenmeden günü biten tekrarlayan ödeme bir sonraki tarihe geçer.
func TestOverdueRecurringRollsForward(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		userID := seedUser(t, st, "recurring", "Europe/Istanbul")
		r := &Runner{Store: st}
		const gym = "0E000000-0000-0000-0000-000000000001" // Spor salonu, aylık, 1 Ekim
		// Son gün bitmeden geçmez.
		if done := run(t, r, st, userID, time.Date(2026, 10, 1, 23, 30, 0, 0, istanbul)); strings.Contains(keys(done), "recurring") {
			t.Fatalf("gün bitmeden: %+v", done)
		}
		now := time.Date(2026, 10, 2, 0, 5, 0, 0, istanbul)
		done := run(t, r, st, userID, now)
		if keys(done) != "job:recurring:"+gym+":2026-10-01" || done[0].Detail != "sonraki 2026-11-01" {
			t.Fatalf("tekrarlayan: %+v", done)
		}
		var got store.LedgerRecurring
		for _, x := range ledgerState(t, st, userID).Recurring {
			if x.ID == gym {
				got = x
			}
		}
		next := time.Date(2026, 11, 1, 12, 0, 0, 0, istanbul)
		if !got.NextDate.Equal(next) || got.NextDateBase == nil || !got.NextDateBase.Equal(next) || len(got.Reflected) != 0 {
			t.Fatalf("yeni taban: %+v", got)
		}
		// Kira (5 Ekim) henüz gelmedi; ikinci tur bir şey yapmaz.
		if done := run(t, r, st, userID, now.Add(time.Hour)); len(done) != 0 {
			t.Fatalf("ikinci tur: %+v", done)
		}
	})
}

// Eşleşen ödeme girilmişse (işlem katmanının türettiği tarih ilerlemiştir)
// seri ertelenmez; eski kayıtta o güne kadarki eşleşmeler tabana yansır.
func TestRecurringPaidIsNotRolled(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		ctx := context.Background()
		userID := seedUser(t, st, "paid", "Europe/Istanbul")
		oct1 := time.Date(2026, 10, 1, 12, 0, 0, 0, istanbul)
		gym := store.RecurringPayment{ID: "0E000000-0000-0000-0000-0000000000A1", Title: "Pilates", Amount: "900.00",
			Category: "health", Frequency: "monthly", NextDate: oct1}
		// İşlem katmanının yazdığı tabanlı seri; ödeme (1 Ekim) tabana yansımamış.
		if err := st.PutLedgerRecurring(ctx, userID, []store.LedgerRecurring{{RecurringPayment: gym, NextDateBase: &oct1}}, seedAt); err != nil {
			t.Fatal(err)
		}
		pay := store.Transaction{ID: "0B000000-0000-0000-0000-0000000000A1", Title: "Pilates dersi", Amount: "900.00", Kind: "expense",
			Category: "health", Date: oct1.Add(-2 * time.Hour), Source: "manual", Currency: "TRY"}
		if _, _, err := st.ApplyFinanceChanges(ctx, userID, store.FinanceChanges{UpsertTransactions: []store.Transaction{pay}}, seedAt); err != nil {
			t.Fatal(err)
		}
		r := &Runner{Store: st}
		now := time.Date(2026, 10, 2, 9, 0, 0, 0, istanbul)
		for _, d := range run(t, r, st, userID, now) {
			if strings.Contains(d.Key, gym.ID) {
				t.Fatalf("ödenmiş seri ertelenmemeli: %+v", d)
			}
		}
		// Ödeme silinince (geri alma) seri ödenmemiş sayılır ve ertelenir.
		if _, _, err := st.ApplyFinanceChanges(ctx, userID, store.FinanceChanges{DeleteTransactions: []string{pay.ID}}, seedAt); err != nil {
			t.Fatal(err)
		}
		if k := keys(run(t, r, st, userID, now)); k != "job:recurring:"+gym.ID+":2026-10-01" {
			t.Fatalf("ödemesiz seri ertelenmeli: %s", k)
		}
	})
}

// Sunucu kapalı kaldıysa bugünden sonraki ilk tarihe geçer; aylıkta gün
// tabandan korunur (31 Ocak → 28 Şubat → 31 Mart); duraklatılmış ve bilinmeyen
// sıklıktaki seri ertelenmez.
func TestRecurringCatchUpAndAnchoring(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderDev, "anchor", store.Profile{}, seedAt)
	if err != nil {
		t.Fatal(err)
	}
	jan31 := time.Date(2026, 1, 31, 12, 0, 0, 0, istanbul)
	sep1 := time.Date(2026, 9, 1, 12, 0, 0, 0, istanbul)
	items := []store.RecurringPayment{
		{ID: "0E000000-0000-0000-0000-0000000000B1", Title: "Aidat", Amount: "300.00", Category: "home", Frequency: "monthly", NextDate: jan31},
		{ID: "0E000000-0000-0000-0000-0000000000B2", Title: "Kurs", Amount: "50.00", Category: "education", Frequency: "weekly", NextDate: sep1},
		{ID: "0E000000-0000-0000-0000-0000000000B3", Title: "Durdu", Amount: "10.00", Category: "other", Frequency: "monthly", NextDate: sep1, IsPaused: true},
		{ID: "0E000000-0000-0000-0000-0000000000B4", Title: "Garip", Amount: "10.00", Category: "other", Frequency: "daily", NextDate: sep1},
		{ID: "0E000000-0000-0000-0000-0000000000B5", Title: "Sigorta", Amount: "1200.00", Category: "bills", Frequency: "yearly", NextDate: time.Date(2024, 2, 29, 12, 0, 0, 0, istanbul)},
	}
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{UpsertRecurring: items}, seedAt); err != nil {
		t.Fatal(err)
	}
	r := &Runner{Store: st}
	run(t, r, st, u.ID, time.Date(2026, 3, 5, 9, 0, 0, 0, istanbul))
	got := map[string]time.Time{}
	for _, x := range ledgerState(t, st, u.ID).Recurring {
		got[x.ID] = x.NextDate
	}
	if want := time.Date(2026, 3, 31, 12, 0, 0, 0, istanbul); !got[items[0].ID].Equal(want) {
		t.Fatalf("aylık gün korunmalı: %v", got[items[0].ID])
	}
	// Yıllık: 29 Şubat 2024 → 28 Şubat 2025 → 28 Şubat 2026 (5 Mart'tan önce) → 28 Şubat 2027.
	if want := time.Date(2027, 2, 28, 12, 0, 0, 0, istanbul); !got[items[4].ID].Equal(want) {
		t.Fatalf("yıllık: %v", got[items[4].ID])
	}
	// Eylül: haftalık seri 26 Eylül'den sonraki ilk Salı'ya geçer.
	run(t, r, st, u.ID, time.Date(2026, 9, 26, 9, 0, 0, 0, istanbul))
	for _, x := range ledgerState(t, st, u.ID).Recurring {
		switch x.ID {
		case items[1].ID:
			if want := time.Date(2026, 9, 29, 12, 0, 0, 0, istanbul); !x.NextDate.Equal(want) {
				t.Fatalf("haftalık: %v", x.NextDate)
			}
		case items[2].ID, items[3].ID:
			if !x.NextDate.Equal(sep1) || x.NextDateBase != nil {
				t.Fatalf("%s ertelenmemeli: %+v", x.Title, x)
			}
		}
	}
}

// Yeni taban yazılamazsa (kayıt bu arada değişti) anahtar bırakılır, sonraki tur yeniden dener.
type conflictStore struct {
	store.Store
	conflicts int
}

func (c *conflictStore) RebaseRecurring(ctx context.Context, userID store.ID, r store.RecurringRebase, now time.Time) (bool, error) {
	if c.conflicts > 0 {
		c.conflicts--
		return false, nil
	}
	return c.Store.RebaseRecurring(ctx, userID, r, now)
}

func TestRecurringConflictRetries(t *testing.T) {
	mem := memstore.New()
	userID := seedUser(t, mem, "conflict", "Europe/Istanbul")
	st := &conflictStore{Store: mem, conflicts: 1}
	r := &Runner{Store: st}
	now := time.Date(2026, 10, 2, 0, 5, 0, 0, istanbul)
	if done := run(t, r, st, userID, now); strings.Contains(keys(done), "recurring") {
		t.Fatalf("çakışmada yazılmamalı: %+v", done)
	}
	if done := run(t, r, st, userID, now.Add(5*time.Minute)); !strings.Contains(keys(done), "job:recurring:0E000000-0000-0000-0000-000000000001:2026-10-01") {
		t.Fatalf("sonraki tur yeniden denemeli: %+v", done)
	}
}

// Ayın son günü (yerel) ayın kaydı yoksa net değer yazılır.
func TestMonthEndNetWorth(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		ctx := context.Background()
		userID := seedUser(t, st, "networth", "Europe/Istanbul")
		r := &Runner{Store: st}
		if done := run(t, r, st, userID, time.Date(2026, 9, 29, 22, 0, 0, 0, istanbul)); strings.Contains(keys(done), "networth") {
			t.Fatalf("son gün değil: %+v", done)
		}
		done := run(t, r, st, userID, time.Date(2026, 9, 30, 10, 0, 0, 0, istanbul))
		if !strings.Contains(keys(done), "job:networth:2026-09") {
			t.Fatalf("ay sonu: %+v", done)
		}
		snaps := finance(t, st, userID).Profile.NetWorthSnapshots
		if len(snaps) != 1 || snaps[0] != (store.NetWorthSnapshot{Month: "2026-09", Value: "23397.70"}) {
			t.Fatalf("kayıt: %+v", snaps)
		}
		if done := run(t, r, st, userID, time.Date(2026, 9, 30, 23, 55, 0, 0, istanbul)); strings.Contains(keys(done), "networth") {
			t.Fatalf("ayın kaydı varken yazılmamalı: %+v", done)
		}
		// İşlem katmanının yazdığı kayıt varsa dokunulmaz; hesabı olmayan kullanıcıya yazılmaz.
		other := seedUser(t, st, "networth-settled", "Europe/Istanbul")
		settled := []store.NetWorthSnapshot{{Month: "2026-09", Value: "1.00"}}
		if _, _, err := st.ApplyFinanceChanges(ctx, other, store.FinanceChanges{Profile: &store.FinanceProfilePatch{NetWorthSnapshots: &settled}}, seedAt); err != nil {
			t.Fatal(err)
		}
		if done := run(t, r, st, other, time.Date(2026, 9, 30, 10, 0, 0, 0, istanbul)); strings.Contains(keys(done), "networth") {
			t.Fatalf("var olan kayıt: %+v", done)
		}
		empty, err := st.UpsertUser(ctx, store.ProviderDev, "networth-empty", store.Profile{}, seedAt)
		if err != nil {
			t.Fatal(err)
		}
		if done := run(t, r, st, empty.ID, time.Date(2026, 9, 30, 10, 0, 0, 0, istanbul)); strings.Contains(keys(done), "networth") {
			t.Fatalf("hesapsız kullanıcı: %+v", done)
		}
		// New York'ta 1 Ekim 02:00Z hâlâ 30 Eylül: son gün.
		ny := seedUser(t, st, "networth-ny", "America/New_York")
		if done := run(t, r, st, ny, time.Date(2026, 10, 1, 2, 0, 0, 0, time.UTC)); !strings.Contains(keys(done), "job:networth:2026-09") {
			t.Fatalf("new york: %+v", done)
		}
	})
}

// Bir işin hatası diğerlerini durdurmaz.
type brokenGoalsStore struct{ store.Store }

func (brokenGoalsStore) ResetGoalsSavedThisMonth(context.Context, store.ID, string, time.Time, time.Time) (int, error) {
	return 0, errors.New("depo kapalı")
}

func TestJobErrorDoesNotStopOthers(t *testing.T) {
	mem := memstore.New()
	userID := seedUser(t, mem, "broken", "Europe/Istanbul")
	st := brokenGoalsStore{mem}
	r := &Runner{Store: st}
	now := time.Date(2026, 10, 2, 0, 5, 0, 0, istanbul)
	data, err := st.ReminderData(context.Background(), userID, now.Add(-40*24*time.Hour), now.Add(32*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	done, err := r.RunUser(context.Background(), userID, now, data)
	if err == nil || !strings.Contains(err.Error(), "depo kapalı") {
		t.Fatalf("hata dönmeli: %v", err)
	}
	if keys(done) != "job:recurring:0E000000-0000-0000-0000-000000000001:2026-10-01" {
		t.Fatalf("diğer iş yine çalışmalı: %+v", done)
	}
	// Ay başı anahtarı bırakıldı: depo düzelince sonraki tur yapar.
	if done := run(t, &Runner{Store: mem}, mem, userID, now.Add(5*time.Minute)); keys(done) != "job:month:2026-10" {
		t.Fatalf("yeniden deneme: %+v", done)
	}
}

func TestNextOnOrAfter(t *testing.T) {
	clk := calc.NewClock(seedAt, istanbul)
	base := time.Date(2026, 1, 31, 12, 0, 0, 0, istanbul)
	if got, ok := nextOnOrAfter("monthly", base, clk.Today(), clk); !ok || !got.Equal(time.Date(2026, 9, 30, 12, 0, 0, 0, istanbul)) {
		t.Fatalf("aylık: %v %v", got, ok)
	}
	if got, ok := nextOnOrAfter("weekly", clk.Today(), clk.Today(), clk); !ok || !got.Equal(clk.AddDays(7, clk.Today())) {
		t.Fatalf("haftalık en az bir dönem ilerler: %v", got)
	}
	if _, ok := nextOnOrAfter("daily", base, clk.Today(), clk); ok {
		t.Fatal("bilinmeyen sıklık")
	}
	// İki haftalık: 11 Eyl tabanından 14 günlük adımlarla 26 Eyl ya da sonrası (9 Eki).
	if got, ok := nextOnOrAfter("biweekly", time.Date(2026, 9, 11, 9, 0, 0, 0, istanbul), clk.Today(), clk); !ok ||
		!got.Equal(time.Date(2026, 10, 9, 9, 0, 0, 0, istanbul)) {
		t.Fatalf("iki haftalık: %v %v", got, ok)
	}
	// Ayda iki kez (15 ve ay sonu): 31 Ağu tabanından 15 Eyl, 30 Eyl.
	if got, ok := nextOnOrAfter("semimonthly", time.Date(2026, 8, 31, 12, 0, 0, 0, istanbul), clk.Today(), clk); !ok ||
		!got.Equal(time.Date(2026, 9, 30, 12, 0, 0, 0, istanbul)) {
		t.Fatalf("ayda iki kez: %v %v", got, ok)
	}
}
