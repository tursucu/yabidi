package seed

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

// Testler depodaki spec/mock-data.json'u ("tr") kullanır; ABD seti
// (spec/mock-data.us.json) gelince aynı yoldan yüklenir.

var istanbul, _ = time.LoadLocation("Europe/Istanbul")

// seedNow veri setinin gününden (26 Eylül 2026) 19 gün sonra, Ekim ortası.
var seedNow = time.Date(2026, 10, 15, 10, 0, 0, 0, istanbul)

func library(t *testing.T) *Library {
	t.Helper()
	dir, err := FindDataDir("")
	if err != nil {
		t.Fatal(err)
	}
	return &Library{Dir: dir}
}

// testStores bellek deposu ve (ulaşılabilirse) Mongo: MONGO_TEST_URI, varsayılan
// mongodb://127.0.0.1:27017; her test rastgele bir veritabanı açar ve siler.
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

func TestLibrary(t *testing.T) {
	lib := library(t)
	d, err := lib.Load("tr")
	if err != nil {
		t.Fatal(err)
	}
	if d.ReferenceDay != "2026-09-26" || d.TimeZone != "Europe/Istanbul" || len(d.Accounts) != 8 || len(d.Transactions) != 42 || d.Records() != 76 {
		t.Fatalf("tr seti: %s %s %d %d", d.ReferenceDay, d.TimeZone, len(d.Accounts), len(d.Transactions))
	}
	for _, bad := range []string{"", "US", "../tr", "tr.json", "zz"} {
		if _, err := lib.Load(bad); err == nil {
			t.Errorf("%q yüklenmemeli", bad)
		}
	}
	if _, err := (&Library{Dir: t.TempDir()}).Load("us"); err == nil || !strings.Contains(err.Error(), "mock-data.us.json") {
		t.Fatalf("eksik set açık hata vermeli: %v", err)
	}
	if _, err := FindDataDir(filepath.Join(t.TempDir(), "yok")); err == nil {
		t.Fatal("olmayan klasör hata vermeli")
	}
	// demo/<ad>.json da okunur.
	dir := t.TempDir()
	raw, _ := os.ReadFile(filepath.Join(lib.Dir, "mock-data.json"))
	_ = os.MkdirAll(filepath.Join(dir, "demo"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "demo", "ca.json"), raw, 0o644)
	if d, err := (&Library{Dir: dir}).Load("ca"); err != nil || d.Name != "ca" {
		t.Fatalf("demo/ca.json: %v", err)
	}
}

func TestPlanShiftsDatesToToday(t *testing.T) {
	d, err := library(t).Load("tr")
	if err != nil {
		t.Fatal(err)
	}
	p, err := d.Plan(seedNow)
	if err != nil {
		t.Fatal(err)
	}
	if p.Days != 19 || p.Months != 1 || p.Today != "2026-10-15" || len(p.Batches) != 1 {
		t.Fatalf("kayma: %+v", p)
	}
	b := p.Batches[0]
	txs := b["upsertTransactions"].([]map[string]any)
	if txs[0]["date"] != "2026-10-15T14:32:00+03:00" {
		t.Fatalf("hareket tarihi: %v", txs[0]["date"])
	}
	accounts := b["upsertAccounts"].([]map[string]any)
	if accounts[4]["nextPaymentDate"] != "2026-10-31T12:00:00+03:00" || accounts[4]["balance"] != "8742.30" {
		t.Fatalf("kart: %v %v", accounts[4]["nextPaymentDate"], accounts[4]["balance"])
	}
	// Veri seti değişmez (kopyalar kaydırılır).
	if d.Transactions[0]["date"] != "2026-09-26T14:32:00+03:00" {
		t.Fatal("veri setinin kendisi değişmemeli")
	}
	profile := b["profile"].(map[string]any)
	if profile["onboarded"] != true || profile["timeZone"] != "Europe/Istanbul" || profile["userName"] != "Ayşe" {
		t.Fatalf("profil: %v", profile)
	}
	if _, ok := profile["aiMessagesUsed"]; ok {
		t.Fatal("kota sayacı yazılmamalı")
	}
	snaps, _ := json.Marshal(profile["netWorthSnapshots"])
	if string(snaps) != `[{"month":"2026-05","value":"15200.00"},{"month":"2026-06","value":"17050.00"},{"month":"2026-07","value":"18900.00"},{"month":"2026-08","value":"20400.00"},{"month":"2026-09","value":"22160.00"}]` {
		t.Fatalf("net değer geçmişi (Nisan–Ağustos bir ay kayar): %s", snaps)
	}
	// Aynı gün: kayma yok.
	same, _ := d.Plan(time.Date(2026, 9, 26, 23, 0, 0, 0, istanbul))
	if same.Days != 0 || same.Batches[0]["upsertTransactions"].([]map[string]any)[0]["date"] != "2026-09-26T14:32:00+03:00" {
		t.Fatalf("aynı gün: %+v", same.Days)
	}
	// Başka saat diliminde gece yarısından sonra da gün veri setinin saat dilimine göre sayılır.
	utc, _ := d.Plan(time.Date(2026, 9, 26, 22, 30, 0, 0, time.UTC)) // İstanbul'da 27 Eylül 01:30
	if utc.Days != 1 {
		t.Fatalf("saat dilimi: %d", utc.Days)
	}
}

func TestPlanBatches(t *testing.T) {
	d, err := library(t).Load("tr")
	if err != nil {
		t.Fatal(err)
	}
	base := d.Transactions[0]
	d.Transactions = nil
	for i := 0; i < 1100; i++ {
		tx := map[string]any{}
		for k, v := range base {
			tx[k] = v
		}
		tx["id"] = fmt.Sprintf("0B000000-0000-0000-0000-%012d", i)
		d.Transactions = append(d.Transactions, tx)
	}
	p, err := d.Plan(seedNow)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for i, b := range p.Batches {
		n := 0
		for k, v := range b {
			if k != "profile" {
				n += len(v.([]map[string]any))
			}
		}
		if n > maxBatch {
			t.Fatalf("parti %d: %d kayıt", i, n)
		}
		if _, ok := b["profile"]; ok != (i == 0) {
			t.Fatalf("profil yalnızca ilk partide: %d", i)
		}
		total += n
	}
	if len(p.Batches) != 3 || total != 1100+34 {
		t.Fatalf("partiler: %d %d", len(p.Batches), total)
	}
}

func newSeeder(st store.Store, lib *Library, now *time.Time) *Seeder {
	return &Seeder{Store: st, Library: lib, Now: func() time.Time { return *now }}
}

func emailUser(t *testing.T, st store.Store, addr string, now time.Time) store.User {
	t.Helper()
	yes := true
	u, err := st.UpsertUser(context.Background(), store.ProviderEmail, addr, store.Profile{Email: addr, EmailVerified: true, ReviewAccount: &yes}, now)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// Yükleme uygulamanın yollarından geçer: bakiyeler veri setindekiyle aynıdır,
// tabanları ve takvimleri sunucu türetir, bu ayın net değeri kaydedilir.
func TestSeedThroughOperations(t *testing.T) {
	lib := library(t)
	for name, st := range testStores(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			now := seedNow
			s := newSeeder(st, lib, &now)
			u := emailUser(t, st, "review-us@yabidi.com", now)
			sum, err := s.Seed(ctx, u, "tr")
			if err != nil {
				t.Fatal(err)
			}
			if sum.Accounts != 8 || sum.Transactions != 42 || sum.Budgets != 9 || sum.Goals != 3 || sum.Recurring != 8 ||
				sum.Notifications != 6 || sum.ShiftDays != 19 || sum.Today != "2026-10-15" || sum.NetWorth == "" {
				t.Fatalf("özet: %+v", sum)
			}
			raw, err := st.LedgerState(ctx, u.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !raw.Profile.Onboarded || raw.Profile.TimeZone != "Europe/Istanbul" || raw.Profile.UserName != "Ayşe" {
				t.Fatalf("profil: %+v", raw.Profile)
			}
			// Sunucu tabanları ve takvimleri kurdu; bakiyeler veri setindeki bugünkü değerler.
			for _, a := range raw.Accounts {
				if a.BaseBalance == nil {
					t.Fatalf("taban kurulmalı: %s", a.Name)
				}
				if (a.Kind == "creditCard" || a.Kind == "loan") && a.Schedule == nil {
					t.Fatalf("takvim kurulmalı: %s", a.Name)
				}
			}
			if a := raw.Accounts[0]; a.Name != "Maaş hesabı" || a.Balance != "17080.00" {
				t.Fatalf("bakiye veri setindeki gibi kalmalı: %s %s", a.Name, a.Balance)
			}
			for _, r := range raw.Recurring {
				if r.NextDateBase == nil || r.NextDate.Before(seedNow.Add(-24*time.Hour)) {
					t.Fatalf("tekrarlayanın sonraki tarihi bugüne göre olmalı: %+v", r)
				}
			}
			var months []string
			for _, sn := range raw.Profile.NetWorthSnapshots {
				months = append(months, sn.Month)
			}
			if strings.Join(months, ",") != "2026-05,2026-06,2026-07,2026-08,2026-09,2026-10" {
				t.Fatalf("net değer geçmişi ve bu ay: %v", months)
			}
			// Bu ayın hareketleri var (Ekim ortası; veri seti Eylül sonuna aitti).
			if sum.MonthExpense == "0" || sum.MonthExpense == "0.00" || sum.MonthExpense == "" {
				t.Fatalf("bu ay boş kalmamalı: %+v", sum)
			}
			user, _ := st.GetUser(ctx, u.ID)
			if user.GivenName != "Ayşe" || !user.ReviewAccount {
				t.Fatalf("kullanıcı: %+v", user)
			}

			// Veri varken yeniden yükleme yapılmaz; sıfırlama hesabı yeniden kurar.
			if _, err := s.Seed(ctx, user, "tr"); !errors.Is(err, ErrHasData) {
				t.Fatalf("ErrHasData bekleniyordu: %v", err)
			}
			fresh, err := s.Reset(ctx, user)
			if err != nil || fresh.ID == user.ID || !fresh.ReviewAccount || fresh.ProviderSub != "review-us@yabidi.com" {
				t.Fatalf("sıfırlama: %+v %v", fresh, err)
			}
			if has, _ := s.HasData(ctx, fresh.ID); has {
				t.Fatal("sıfırlanan hesap boş olmalı")
			}
			if _, err := s.Seed(ctx, fresh, "tr"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Depodaki bütün setler (ABD, Kanada, Türkiye) aynı yoldan yüklenir: sunucu
// doğrulaması geçer, bakiyeler setteki gibi kalır, bu ay boş değildir.
func TestSeedAllDatasets(t *testing.T) {
	lib := library(t)
	for _, name := range []string{"us", "ca", "tr"} {
		t.Run(name, func(t *testing.T) {
			d, err := lib.Load(name)
			if err != nil {
				t.Fatal(err)
			}
			st := memstore.New()
			now := time.Date(2026, 10, 15, 11, 0, 0, 0, d.loc)
			s := newSeeder(st, lib, &now)
			u := emailUser(t, st, "review-"+name+"@yabidi.com", now)
			sum, err := s.Seed(context.Background(), u, name)
			if err != nil {
				t.Fatal(err)
			}
			if sum.Accounts != len(d.Accounts) || sum.Transactions != len(d.Transactions) || sum.Budgets != len(d.Budgets) ||
				sum.Goals != len(d.Goals) || sum.Recurring != len(d.Recurring) || sum.Notifications != len(d.Notifications) {
				t.Fatalf("sayılar: %+v", sum)
			}
			// Net değer kullanıcının taban para birimindedir: arşivsiz varlıklar − borçlar,
			// setin kendi birimiyle (kur çevirisi yok; ABD'de $23.921,68, TRY'ye çevrilmiş değil).
			base, _ := d.Profile["baseCurrency"].(string)
			if base == "" {
				base = "TRY"
			}
			want := decimal.Decimal("0")
			for _, a := range d.Accounts {
				if a["currency"] != base {
					t.Fatalf("%s: set tek para birimli olmalı (%v, taban %s)", name, a["currency"], base)
				}
				if archived, _ := a["isArchived"].(bool); archived {
					continue
				}
				bal := decimal.Decimal(a["balance"].(string))
				switch a["kind"] {
				case "bank", "cash", "investment":
					want = calc.Add(want, bal)
				default:
					want = calc.Sub(want, bal)
				}
			}
			if calc.Cmp(decimal.Decimal(sum.NetWorth), want) != 0 {
				t.Fatalf("%s net değeri %s, beklenen %s %s", name, sum.NetWorth, want, base)
			}
			if calc.Sign(decimal.Decimal(sum.MonthExpense)) <= 0 {
				t.Fatalf("%s bu ayın gideri sunucuda hesaplanmalı: %+v", name, sum)
			}
			fin, _ := st.FinanceState(context.Background(), u.ID)
			// Bu ayın hareketleri var (tarih kaymasıyla).
			thisMonth := 0
			for _, tx := range fin.Transactions {
				if tx.Date.In(d.loc).Format("2006-01") == now.Format("2006-01") && !tx.Date.After(now.Add(24*time.Hour)) {
					thisMonth++
				}
			}
			if thisMonth < 5 {
				t.Fatalf("bu ay boş kalmamalı: %d hareket", thisMonth)
			}
			for i, a := range fin.Accounts {
				if want := d.Accounts[i]["balance"]; string(a.Balance) != want {
					t.Fatalf("%s bakiyesi %s, setteki %v", a.Name, a.Balance, want)
				}
			}
			if cur, _ := d.Profile["baseCurrency"].(string); cur != "" && fin.Profile.BaseCurrency != cur {
				t.Fatalf("taban para birimi: %s", fin.Profile.BaseCurrency)
			}
			if fin.Profile.TimeZone != d.TimeZone {
				t.Fatalf("saat dilimi: %s", fin.Profile.TimeZone)
			}
		})
	}
}

// Girişte: veri yoksa yüklenir; son yükleme 24 saatten eski ve hesap 12 saattir
// kullanılmıyorsa yeniden kurulur; kullanılıyorsa ya da biz yüklemediysek dokunulmaz.
func TestEnsureSeeded(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	now := seedNow
	s := newSeeder(st, library(t), &now)
	entry := review.Entry{Email: "review-us@yabidi.com", Dataset: "tr"}
	u := emailUser(t, st, entry.Email, now)

	got, err := s.EnsureSeeded(ctx, u, entry)
	if err != nil || got.ID != u.ID {
		t.Fatalf("ilk yükleme: %+v %v", got, err)
	}
	if last, err := st.LatestReviewLogin(ctx, review.AccountKey(entry.Email), store.ReviewLoginSeeded); err != nil ||
		*last.UserID != u.ID || !strings.Contains(last.Detail, "dataset=tr") {
		t.Fatalf("denetim satırı: %+v %v", last, err)
	}
	session := func(at time.Time) {
		sum := sha256.Sum256([]byte(at.String()))
		if err := st.CreateSession(ctx, store.Session{ID: store.NewID(), UserID: u.ID, FamilyID: store.NewID(),
			TokenHash: hex.EncodeToString(sum[:]), CreatedAt: at, ExpiresAt: at.Add(24 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	session(now)

	// Yeni yükleme: dokunulmaz.
	now = now.Add(time.Hour)
	if got, err := s.EnsureSeeded(ctx, u, entry); err != nil || got.ID != u.ID {
		t.Fatalf("taze hesap: %+v %v", got, err)
	}
	// Eski yükleme ama hesap kullanılıyor (son oturum 1 saat önce): dokunulmaz.
	now = now.Add(25 * time.Hour)
	session(now.Add(-time.Hour))
	if got, err := s.EnsureSeeded(ctx, u, entry); err != nil || got.ID != u.ID {
		t.Fatalf("kullanılan hesap: %+v %v", got, err)
	}
	// Eski yükleme ve 13 saattir boşta: yeniden kurulur, tarihler yeni bugüne göre.
	now = now.Add(12 * time.Hour)
	got, err = s.EnsureSeeded(ctx, u, entry)
	if err != nil || got.ID == u.ID || !got.ReviewAccount {
		t.Fatalf("yeniden kurulmalı: %+v %v", got, err)
	}
	if _, err := st.GetUser(ctx, u.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("eski kayıt silinmeli: %v", err)
	}
	fin, _ := st.FinanceState(ctx, got.ID)
	if len(fin.Accounts) != 8 || fin.Transactions[0].Date.In(istanbul).Format("2006-01-02") != now.In(istanbul).Format("2006-01-02") {
		t.Fatalf("yeni tarihler: %d %v", len(fin.Accounts), fin.Transactions[0].Date)
	}

	// Biz yüklemediysek (kullanıcı kendisi girdi) dokunulmaz.
	other := emailUser(t, st, "review-ca@yabidi.com", now)
	if _, _, err := st.ApplyFinanceChanges(ctx, other.ID, store.FinanceChanges{UpsertBudgets: []store.Budget{
		{ID: "0D000000-0000-0000-0000-00000000000A", Category: "food", Limit: "100.00"}}}, now); err != nil {
		t.Fatal(err)
	}
	now = now.Add(72 * time.Hour)
	if got, err := s.EnsureSeeded(ctx, other, review.Entry{Email: other.ProviderSub, Dataset: "tr"}); err != nil || got.ID != other.ID {
		t.Fatalf("elle girilen veri korunmalı: %+v %v", got, err)
	}
	if fin, _ := st.FinanceState(ctx, other.ID); len(fin.Budgets) != 1 || len(fin.Accounts) != 0 {
		t.Fatalf("elle girilen veri değişmemeli: %+v", fin)
	}
}
