package reminder

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/push"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// fakePusher gönderilenleri tutar; gone token'larına ErrDeviceGone döner.
type fakePusher struct {
	mu   sync.Mutex
	sent []string // token + " " + başlık
	gone map[string]bool
}

func (f *fakePusher) Send(_ context.Context, d store.Device, m push.Message) error {
	if d.Platform != store.PlatformIOS {
		return push.ErrUnsupported
	}
	if f.gone[d.Token] {
		return push.ErrDeviceGone
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, d.Token+" "+m.Title+" "+m.Link)
	return nil
}

var (
	istanbul = func() *time.Location { l, _ := time.LoadLocation("Europe/Istanbul"); return l }()
	// Sal 29 Eyl 2026 09:05 İstanbul: kart son ödeme (2 Eki) üç gün önce; bütçeler bu ay.
	runAt = time.Date(2026, 9, 29, 9, 5, 0, 0, istanbul)
)

func seed(t *testing.T, st *memstore.Store, sub string) store.User {
	t.Helper()
	ctx := context.Background()
	u, err := st.UpsertUser(ctx, store.ProviderApple, sub, store.Profile{}, runAt)
	if err != nil {
		t.Fatal(err)
	}
	due := time.Date(2026, 10, 2, 12, 0, 0, 0, istanbul)
	ch := store.FinanceChanges{
		UpsertAccounts: []store.Account{card(due)},
		UpsertBudgets:  []store.Budget{{ID: "0D000000-0000-0000-0000-000000000005", Category: "food", Limit: dec("3000.00")}},
		UpsertTransactions: []store.Transaction{{ID: "0B000000-0000-0000-0000-000000000001", Title: "Restoran", Amount: dec("2460.00"),
			Kind: "expense", Category: "food", Date: time.Date(2026, 9, 20, 20, 0, 0, 0, istanbul), Source: "manual", Currency: "TRY"}},
	}
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, ch, runAt); err != nil {
		t.Fatal(err)
	}
	return u
}

func register(t *testing.T, st *memstore.Store, userID store.ID, token, platform string) {
	t.Helper()
	if err := st.RegisterDevice(context.Background(), userID, store.Device{Token: token, Platform: platform,
		Environment: store.PushSandbox, Locale: "tr-TR"}, runAt); err != nil {
		t.Fatal(err)
	}
}

func notifications(t *testing.T, st store.Store, userID store.ID) []store.Notification {
	t.Helper()
	fs, err := st.FinanceState(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return fs.Notifications
}

func TestRunUserWritesPushesAndDedupes(t *testing.T) {
	st := memstore.New()
	u := seed(t, st, "a")
	good, gone := strings.Repeat("aa", 32), strings.Repeat("bb", 32)
	register(t, st, u.ID, good, store.PlatformIOS)
	register(t, st, u.ID, gone, store.PlatformIOS)
	register(t, st, u.ID, "fcm-token-"+strings.Repeat("x", 30), store.PlatformAndroid)
	p := &fakePusher{gone: map[string]bool{gone: true}}
	s := &Scheduler{Store: st, Push: p}

	res, err := s.RunUser(context.Background(), u.ID, runAt)
	if err != nil {
		t.Fatal(err)
	}
	if keys(resultsToReminders(res)) != "payment:"+cardID+":2026-10-02:d3 budget:food:2026-09:80" {
		t.Fatalf("hatırlatmalar: %s", keys(resultsToReminders(res)))
	}
	// İlk hatırlatma: iki iOS cihaz denenir, biri geçersiz; Android atlanır.
	if res[0].Devices != 2 || res[0].Pushed != 1 || res[1].Devices != 1 || res[1].Pushed != 1 {
		t.Fatalf("gönderim: %+v %+v", res[0], res[1])
	}
	if len(p.sent) != 2 || !strings.HasPrefix(p.sent[0], good+" Garanti Bonus son ödeme 3 gün sonra yabidi://debt/"+cardID) {
		t.Fatalf("iletilen: %v", p.sent)
	}
	devices, _ := st.ListDevices(context.Background(), u.ID)
	if len(devices) != 2 || devices[0].Token != good {
		t.Fatalf("geçersiz token'lı cihaz silinmeli: %+v", devices)
	}
	// Bildirim listesine yazıldı (finance bunları döndürür).
	ns := notifications(t, st, u.ID)
	if len(ns) != 2 {
		t.Fatalf("bildirimler: %+v", ns)
	}
	n := ns[0]
	if n.ID != res[0].NotificationID || !uuidOK(n.ID) || n.Kind != "payment" || n.Tone != "warning" || n.IsRead ||
		n.Title != "Garanti Bonus son ödeme 3 gün sonra" || n.Body != "Asgari 1.748,46\u00a0₺ · son gün 2 Eki" || !n.Date.Equal(runAt) {
		t.Fatalf("bildirim: %+v", n)
	}
	if ns[1].Kind != "budget" || ns[1].Tone != "warning" || ns[1].Title != "Yeme-içme bütçesinin %82’si doldu" {
		t.Fatalf("bütçe bildirimi: %+v", ns[1])
	}
	// Uygulama içi bildirim de dokununca aynı yere gider.
	if n.Link == nil || !strings.HasPrefix(*n.Link, "yabidi://debt/") || ns[1].Link == nil || *ns[1].Link != "yabidi://budget" {
		t.Fatalf("bildirim bağlantısı: %v %v", n.Link, ns[1].Link)
	}

	// Aynı hatırlatma bir kez gider: sonraki turlar boş.
	for _, at := range []time.Time{runAt, runAt.Add(5 * time.Minute), runAt.Add(3 * time.Hour)} {
		if res, err := s.RunUser(context.Background(), u.ID, at); err != nil || len(res) != 0 {
			t.Fatalf("%v: tekrar gitmemeli: %+v %v", at, res, err)
		}
	}
	if len(notifications(t, st, u.ID)) != 2 || len(p.sent) != 2 {
		t.Fatal("tekrar yazılmamalı ve iletilmemeli")
	}
	// Harcama %100'ü geçince aynı ay ikinci eşik gider.
	over := store.Transaction{ID: "0B000000-0000-0000-0000-000000000002", Title: "Market", Amount: dec("600.00"), Kind: "expense",
		Category: "food", Date: runAt, Source: "manual", Currency: "TRY"}
	if _, _, err := st.ApplyFinanceChanges(context.Background(), u.ID, store.FinanceChanges{UpsertTransactions: []store.Transaction{over}}, runAt); err != nil {
		t.Fatal(err)
	}
	res, _ = s.RunUser(context.Background(), u.ID, runAt.Add(5*time.Minute))
	if keys(resultsToReminders(res)) != "budget:food:2026-09:100" || res[0].Body != "3.060 / 3.000\u00a0₺" {
		t.Fatalf("aşım: %+v", res)
	}
}

// Bildirim metni kullanıcı kaydındaki adla başlar (Google'dan gelen ad; uygulamada
// değiştirilen ad; ayrıca yazılmış selamlama adı), ad yoksa adsızdır.
func TestRunUserGreetsByName(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	s := &Scheduler{Store: st}
	title := func(sub string, name store.Profile, change func(store.User)) string {
		t.Helper()
		u, err := st.UpsertUser(ctx, store.ProviderGoogle, sub, name, runAt)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{
			UpsertAccounts: []store.Account{card(time.Date(2026, 10, 2, 12, 0, 0, 0, istanbul))}}, runAt); err != nil {
			t.Fatal(err)
		}
		if change != nil {
			change(u)
		}
		res, err := s.RunUser(ctx, u.ID, runAt)
		if err != nil || len(res) != 1 {
			t.Fatalf("%s: %+v %v", sub, res, err)
		}
		return notifications(t, st, u.ID)[0].Title
	}
	if got := title("adli", store.Profile{GivenName: "Ayşe", FamilyName: "Yılmaz"}, nil); got != "Ayşe, Garanti Bonus son ödeme 3 gün sonra" {
		t.Fatalf("Google adı: %q", got)
	}
	if got := title("adsiz", store.Profile{}, nil); got != "Garanti Bonus son ödeme 3 gün sonra" {
		t.Fatalf("adsız: %q", got)
	}
	renamed := title("degisti", store.Profile{GivenName: "Ayşe"}, func(u store.User) {
		if _, err := st.SetUserName(ctx, u.ID, "Mehmet", "Tursucu", runAt); err != nil {
			t.Fatal(err)
		}
	})
	if renamed != "Mehmet, Garanti Bonus son ödeme 3 gün sonra" {
		t.Fatalf("uygulamada değişen ad: %q", renamed)
	}
	custom := title("hitap", store.Profile{GivenName: "Mehmet"}, func(u store.User) {
		name := "Memo"
		if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{UserName: &name}}, runAt); err != nil {
			t.Fatal(err)
		}
	})
	if custom != "Memo, Garanti Bonus son ödeme 3 gün sonra" {
		t.Fatalf("ayrıca yazılmış selamlama adı: %q", custom)
	}
}

func resultsToReminders(rs []Result) []Reminder {
	out := make([]Reminder, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Reminder)
	}
	return out
}

func TestRunUserStaleAndPreferences(t *testing.T) {
	st := memstore.New()
	u := seed(t, st, "a")
	s := &Scheduler{Store: st}
	// Sunucu 25 saat kapalı kaldı: son ödeme hatırlatması gönderilmez; bütçe (her turda denetlenir) gider.
	res, err := s.RunUser(context.Background(), u.ID, runAt.Add(25*time.Hour))
	if err != nil || keys(resultsToReminders(res)) != "budget:food:2026-09:80" {
		t.Fatalf("eski hatırlatma: %s %v", keys(resultsToReminders(res)), err)
	}
	// Tercih kapalıysa hiçbir şey gitmez.
	v := seed(t, st, "b")
	off := false
	if _, _, err := st.ApplyFinanceChanges(context.Background(), v.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{
		NotifyPayments: &off, NotifyBudget: &off}}, runAt); err != nil {
		t.Fatal(err)
	}
	if res, err := s.RunUser(context.Background(), v.ID, runAt); err != nil || len(res) != 0 {
		t.Fatalf("kapalı tercihler: %+v %v", res, err)
	}
}

// failingStore bildirim yazmayı bir kez bozar.
type failingStore struct {
	*memstore.Store
	fail bool
}

func (f *failingStore) ApplyFinanceChanges(ctx context.Context, userID store.ID, ch store.FinanceChanges, now time.Time) (int, int, error) {
	if f.fail {
		f.fail = false
		return 0, 0, errors.New("mongo kapalı")
	}
	return f.Store.ApplyFinanceChanges(ctx, userID, ch, now)
}

func TestRunUserReleasesClaimOnWriteFailure(t *testing.T) {
	mem := memstore.New()
	u := seed(t, mem, "a")
	fs := &failingStore{Store: mem, fail: true}
	s := &Scheduler{Store: fs}
	if _, err := s.RunUser(context.Background(), u.ID, runAt); err == nil {
		t.Fatal("yazma hatası dönmeli")
	}
	if n := notifications(t, mem, u.ID); len(n) != 0 {
		t.Fatalf("bildirim yazılmamalı: %+v", n)
	}
	res, err := s.RunUser(context.Background(), u.ID, runAt.Add(5*time.Minute))
	if err != nil || len(res) != 2 {
		t.Fatalf("sonraki tur yeniden denemeli: %d %v", len(res), err)
	}
}

func TestRunAllVisitsEveryUser(t *testing.T) {
	st := memstore.New()
	a, b := seed(t, st, "a"), seed(t, st, "b")
	s := &Scheduler{Store: st, Interval: time.Minute}
	users, sent := s.RunAll(context.Background(), runAt)
	if users != 2 || sent != 4 {
		t.Fatalf("tur: %d kullanıcı, %d hatırlatma", users, sent)
	}
	if len(notifications(t, st, a.ID)) != 2 || len(notifications(t, st, b.ID)) != 2 {
		t.Fatal("her kullanıcıya kendi bildirimleri")
	}
	// Döngü: bağlam bitince durur; kapalıyken başlamaz.
	ctx, cancel := context.WithCancel(context.Background())
	(&Scheduler{Store: st}).Start(ctx) // Interval 0: çalışmaz
	cancel()
}

func TestSchedulerWithAPNsRemovesGoneDevice(t *testing.T) {
	st := memstore.New()
	u := seed(t, st, "a")
	gone := strings.Repeat("cd", 32)
	register(t, st, u.ID, gone, store.PlatformIOS)
	var mu sync.Mutex
	var auths []string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auths = append(auths, r.Header.Get("authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusGone)
		_, _ = w.Write([]byte(`{"reason":"Unregistered","timestamp":1790000000000}`))
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	apns, err := push.NewAPNs(push.APNsConfig{KeyID: "KEY1234567", TeamID: "TEAM123456", Topic: "com.yabidi.app", Key: key,
		ProductionURL: srv.URL, SandboxURL: srv.URL, Client: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	s := &Scheduler{Store: st, Push: apns}
	res, err := s.RunUser(context.Background(), u.ID, runAt)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Devices != 1 || res[0].Pushed != 0 || res[1].Devices != 0 {
		t.Fatalf("410'dan sonra cihaz denenmemeli: %+v", res)
	}
	if devices, _ := st.ListDevices(context.Background(), u.ID); len(devices) != 0 {
		t.Fatalf("410 cihazı silmeli: %+v", devices)
	}
	if len(auths) != 1 || !strings.HasPrefix(auths[0], "bearer ey") {
		t.Fatalf("JWT başlığı: %v", auths)
	}
	// Bildirim listesine yine yazıldı.
	if len(notifications(t, st, u.ID)) != 2 {
		t.Fatal("anlık bildirim başarısız olsa da liste kaydı durmalı")
	}
}

func TestDevHandler(t *testing.T) {
	st := memstore.New()
	u := seed(t, st, "a")
	h := &DevHandler{Scheduler: &Scheduler{Store: st, Push: &fakePusher{}, Now: func() time.Time { return runAt.Add(-24 * time.Hour) }}}
	do := func(user store.ID, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/dev/notifications/run", strings.NewReader(body))
		if !user.IsZero() {
			req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: user}))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	// Gövdesiz: sunucunun saati (bir gün önce, 09:05) → yalnızca bütçe.
	rec := do(u.ID, "")
	var out devResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || len(out.Generated) != 1 ||
		out.Generated[0].Key != "budget:food:2026-09:80" {
		t.Fatalf("gövdesiz: %d %s", rec.Code, rec.Body)
	}
	rec = do(u.ID, `{"now":"2026-09-29T09:05:00+03:00"}`)
	out = devResponse{}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || len(out.Generated) != 1 {
		t.Fatalf("now ile: %d %s", rec.Code, rec.Body)
	}
	g := out.Generated[0]
	if g.Key != "payment:"+cardID+":2026-10-02:d3" || g.Kind != "payment" || g.Tone != "warning" || g.Link != "yabidi://debt/"+cardID ||
		!uuidOK(g.NotificationID) || !out.Now.Equal(runAt) || out.Now.Location() != time.UTC {
		t.Fatalf("üretilen: %+v", out)
	}
	if rec := do(u.ID, `{"now":"2026-09-29T09:05:00+03:00"}`); !strings.Contains(rec.Body.String(), `"generated":[]`) {
		t.Fatalf("ikinci çağrı boş dönmeli: %s", rec.Body)
	}
	for _, bad := range []string{`{"now":"dün"}`, `{bozuk`} {
		if rec := do(u.ID, bad); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", bad, rec.Code)
		}
	}
	if rec := do(store.ID{}, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", rec.Code)
	}
}
