package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/memory"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/reminder"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/seed"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// İnceleme hesabıyla giriş (docs/launch/app-review.md §4), canlıdaki gibi:
// dev yüzeyi kapalı, sabit test kodu yok, Resend yok.

const (
	reviewAddr = "review-us@yabidi.com"
	reviewCode = "482913"
)

// syncBuffer eşzamanlı yazılabilen günlük arabelleği.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type reviewServer struct {
	h    http.Handler
	st   *memstore.Store
	auth *auth.Service
	box  *inbox
	logs *syncBuffer
	now  *time.Time
	ip   int
}

// newReviewServer canlı sunucuyu main'deki gibi kurar; mailer false ise Resend yoktur.
func newReviewServer(t *testing.T, st *memstore.Store, mailer bool) *reviewServer {
	t.Helper()
	secret := []byte("unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa")
	now := time.Date(2026, 10, 5, 15, 0, 0, 0, time.UTC)
	rs := &reviewServer{st: st, box: &inbox{}, logs: &syncBuffer{}, now: &now}
	clock := func() time.Time { return *rs.now }
	codes := otp.NewService(st, secret)
	codes.Now = clock
	// Veri seti "tr": depodaki spec/mock-data.json (ABD seti gelince "us").
	entry := review.Entry{Email: reviewAddr, CodeHMAC: review.CodeHMAC(review.Key(secret), reviewAddr, reviewCode), Dataset: "tr"}
	authSvc := &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour, Codes: codes,
		Review: review.NewAllowlist(secret, []review.Entry{entry}), Now: clock,
		Logger: slog.New(slog.NewJSONHandler(rs.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	if mailer {
		authSvc.Mailer = rs.box
	}
	rs.auth = authSvc
	s := &server{
		dev: false, store: st, auth: authSvc,
		chat:      &chat.Handler{Store: st},
		memory:    &memory.Service{Store: st},
		graphql:   graph.NewHandler(&graph.Resolver{Store: st, Now: clock}, false),
		reminders: &reminder.Scheduler{Store: st, Push: &pushLog{}},
	}
	rs.h = s.routes()
	return rs
}

// post her istekte başka bir IP'den gelir: IP sınırları değil, inceleme sınırları denenir.
func (rs *reviewServer) post(t *testing.T, path, token string, body any) reply {
	t.Helper()
	rs.ip++
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.RemoteAddr = fmt.Sprintf("198.51.%d.%d:40000", rs.ip/250, rs.ip%250+1)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Yabidi/42 CFNetwork/3860 Darwin/27.0.0")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	rs.h.ServeHTTP(rec, req)
	return reply{status: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}
}

func (rs *reviewServer) verify(t *testing.T, email, code string) reply {
	t.Helper()
	return rs.post(t, "/v1/auth/email/verify", "", map[string]any{"email": email, "code": code})
}

func (rs *reviewServer) advance(d time.Duration) { *rs.now = rs.now.Add(d) }

func TestReviewLoginInProduction(t *testing.T) {
	st := memstore.New()
	rs := newReviewServer(t, st, false)

	// Kod isteği: hiçbir şey üretilmez ve gönderilmez, yanıt diğer adreslerdeki gibi 204.
	if r := rs.post(t, "/v1/auth/email/start", "", map[string]any{"email": " Review-US@Yabidi.com "}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	// Resend yokken başka adres 503 alır (inceleme hesabı Resend'e bağlı değil).
	if r := rs.post(t, "/v1/auth/email/start", "", map[string]any{"email": "kisi@ornek.com"}); r.errCode(t) != "unavailable" {
		t.Fatalf("başka adres: %d %s", r.status, r.body)
	}
	// Başka adresler inceleme koduyla giremez (listede olmayan yabidi.com adresi de).
	for _, other := range []string{"kisi@ornek.com", "review-ca@yabidi.com"} {
		if r := rs.verify(t, other, reviewCode); r.errCode(t) != "code_invalid" {
			t.Fatalf("%s inceleme koduyla girmemeli: %d %s", other, r.status, r.body)
		}
	}
	if r := rs.verify(t, reviewAddr, "482914"); r.errCode(t) != "code_invalid" {
		t.Fatalf("yanlış kod: %d %s", r.status, r.body)
	}
	r := rs.verify(t, "Review-US@yabidi.com", reviewCode)
	if r.status != http.StatusOK {
		t.Fatalf("inceleme girişi: %d %s", r.status, r.body)
	}
	tok := r.json(t)["accessToken"].(string)
	me := gql(t, rs.h, tok, `{ me { id provider email emailVerified } }`, nil)["data"].(map[string]any)["me"].(map[string]any)
	if me["provider"] != "EMAIL" || me["email"] != reviewAddr || me["emailVerified"] != true {
		t.Fatalf("me: %v", me)
	}
	id, _ := store.ParseID(me["id"].(string))
	if u, err := st.GetUser(context.Background(), id); err != nil || !u.ReviewAccount {
		t.Fatalf("reviewAccount işaretlenmeli: %+v %v", u, err)
	}
	// Aynı kod yeniden kullanılabilir (sabit kod; App Store Connect'teki değer).
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusOK || r.json(t)["user"].(map[string]any)["id"] != me["id"] {
		t.Fatalf("ikinci giriş aynı hesaba: %d %s", r.status, r.body)
	}

	// Canlı yüzey: playground ve şema sorgulama kapalı.
	rec := httptest.NewRecorder()
	rs.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/playground", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("playground kapalı olmalı: %d", rec.Code)
	}
	if res := gql(t, rs.h, tok, `{ __schema { queryType { name } } }`, nil); res["errors"] == nil {
		t.Fatalf("şema sorgulama kapalı olmalı: %v", res)
	}

	// İnceleme hesabının adresi değişmez; başka hesap da inceleme adresini alamaz.
	if r := rs.post(t, "/v1/me/email/start", tok, map[string]any{"email": "reviewer@example.com"}); r.status != http.StatusForbidden ||
		r.errCode(t) != "forbidden_for_review_account" {
		t.Fatalf("inceleme hesabında e-posta değişikliği: %d %s", r.status, r.body)
	}
	other := newReviewServer(t, st, true)
	if r := other.post(t, "/v1/auth/email/start", "", map[string]any{"email": "ayse@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	r = other.verify(t, "ayse@ornek.com", other.box.get("ayse@ornek.com"))
	if r.status != http.StatusOK {
		t.Fatalf("normal giriş: %d %s", r.status, r.body)
	}
	if r := other.post(t, "/v1/me/email/start", r.json(t)["accessToken"].(string), map[string]any{"email": reviewAddr}); r.errCode(t) != "forbidden_for_review_account" {
		t.Fatalf("inceleme adresi alınamamalı: %d %s", r.status, r.body)
	}

	// Denetim kaydı ve günlük: kod ve tam adres yazılmaz.
	rows, err := st.ReviewLoginsSince(context.Background(), review.AccountKey(reviewAddr), rs.now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	var results []string
	for _, row := range rows {
		results = append(results, row.Result)
		if row.Email != "r***@yabidi.com" || row.IP == "" || !strings.HasPrefix(row.UserAgent, "Yabidi/42") {
			t.Fatalf("denetim satırı: %+v", row)
		}
	}
	if strings.Join(results, ",") != "wrong_code,ok,ok" || rows[1].UserID == nil || *rows[1].UserID != id {
		t.Fatalf("denetim satırları: %v %+v", results, rows)
	}
	logs := rs.logs.String()
	if !strings.Contains(logs, `"msg":"review login"`) || !strings.Contains(logs, `"event":"review_login_start"`) {
		t.Fatalf("günlük satırı yok: %s", logs)
	}
	for _, secret := range []string{reviewCode, reviewAddr, "Review-US"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("günlükte %q olmamalı: %s", secret, logs)
		}
	}
	if len(rs.box.codes) != 0 {
		t.Fatalf("inceleme adresine e-posta gitmemeli: %v", rs.box.codes)
	}
}

// Resend bağlıyken de inceleme adresine e-posta gitmez; diğer adresler normal kodla girer.
func TestReviewLoginSendsNoEmail(t *testing.T) {
	rs := newReviewServer(t, memstore.New(), true)
	if r := rs.post(t, "/v1/auth/email/start", "", map[string]any{"email": reviewAddr}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	if rs.box.get(reviewAddr) != "" {
		t.Fatal("inceleme adresine kod gönderilmemeli")
	}
	// Normal adres: e-postadaki kod geçer, inceleme kodu geçmez.
	const addr = "can@ornek.com"
	if r := rs.post(t, "/v1/auth/email/start", "", map[string]any{"email": addr}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	if code := rs.box.get(addr); code != reviewCode {
		if r := rs.verify(t, addr, reviewCode); r.errCode(t) != "code_invalid" {
			t.Fatalf("inceleme kodu başka adreste geçmemeli: %d %s", r.status, r.body)
		}
	}
	if r := rs.verify(t, addr, rs.box.get(addr)); r.status != http.StatusOK {
		t.Fatalf("normal giriş: %d %s", r.status, r.body)
	}
}

func retryAfter(t *testing.T, r reply) int {
	t.Helper()
	n, err := strconv.Atoi(r.header.Get("Retry-After"))
	if err != nil {
		t.Fatalf("Retry-After yok: %v %s", r.header, r.body)
	}
	return n
}

// 15 dakikada 5 yanlış koddan sonra 429; günde 20 yanlışta kilit, elle açılana kadar sürer.
// Her istek başka IP'den gelir: sınır adres başınadır.
func TestReviewLoginLimits(t *testing.T) {
	st := memstore.New()
	rs := newReviewServer(t, st, false)
	for i := 1; i <= 5; i++ {
		if r := rs.verify(t, reviewAddr, fmt.Sprintf("%06d", 100000+i)); r.errCode(t) != "code_invalid" {
			t.Fatalf("yanlış kod %d: %d %s", i, r.status, r.body)
		}
		rs.advance(time.Minute)
	}
	r := rs.verify(t, reviewAddr, reviewCode)
	if r.status != http.StatusTooManyRequests || r.errCode(t) != "too_many_requests" {
		t.Fatalf("6. deneme doğru kodla da 429 olmalı: %d %s", r.status, r.body)
	}
	if wait := retryAfter(t, r); wait < 9*60 || wait > 11*60 {
		t.Fatalf("Retry-After ilk yanlıştan 15 dakika sonrası olmalı: %d", wait)
	}
	rs.advance(11 * time.Minute)
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusOK {
		t.Fatalf("pencere geçince doğru kod geçmeli: %d %s", r.status, r.body)
	}

	// Günde 20 yanlış: adres kilitlenir (5 zaten var; pencereleri aşarak 15 daha).
	for i := 6; i <= 20; i++ {
		if (i-1)%5 == 0 {
			rs.advance(16 * time.Minute)
		}
		if r := rs.verify(t, reviewAddr, fmt.Sprintf("%06d", 200000+i)); r.errCode(t) != "code_invalid" {
			t.Fatalf("yanlış kod %d: %d %s", i, r.status, r.body)
		}
	}
	rs.advance(2 * time.Hour)
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusTooManyRequests {
		t.Fatalf("kilitli adres doğru kodla da girmemeli: %d %s", r.status, r.body)
	}
	if !strings.Contains(rs.logs.String(), `"event":"locked"`) || !strings.Contains(rs.logs.String(), `"alert":true`) {
		t.Fatalf("kilit uyarısı günlükte olmalı: %s", rs.logs.String())
	}
	// Kilit elle açılır (cmd/review unlock); sayaçlar sıfırdan başlar.
	if err := auth.UnlockReview(context.Background(), st, reviewAddr, *rs.now); err != nil {
		t.Fatal(err)
	}
	rs.advance(time.Second)
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusOK {
		t.Fatalf("kilit açılınca girmeli: %d %s", r.status, r.body)
	}
}

// Günde en çok 50 başarılı inceleme girişi.
func TestReviewLoginDailyCap(t *testing.T) {
	rs := newReviewServer(t, memstore.New(), false)
	for i := 1; i <= 50; i++ {
		if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusOK {
			t.Fatalf("giriş %d: %d %s", i, r.status, r.body)
		}
		rs.advance(10 * time.Minute)
	}
	r := rs.verify(t, reviewAddr, reviewCode)
	if r.status != http.StatusTooManyRequests {
		t.Fatalf("51. giriş 429 olmalı: %d %s", r.status, r.body)
	}
	// Pencere kayar: ilk girişten 24 saat sonra bir hak açılır (Retry-After o ana kadardır).
	wait := time.Duration(retryAfter(t, r)) * time.Second
	if wait < 15*time.Hour || wait > 16*time.Hour {
		t.Fatalf("Retry-After ilk girişten 24 saat sonrası olmalı: %s", wait)
	}
	rs.advance(wait - time.Minute)
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusTooManyRequests {
		t.Fatalf("süre dolmadan açılmamalı: %d %s", r.status, r.body)
	}
	rs.advance(2 * time.Minute)
	if r := rs.verify(t, reviewAddr, reviewCode); r.status != http.StatusOK {
		t.Fatalf("ilk girişten 24 saat sonra açılmalı: %d %s", r.status, r.body)
	}
}

// İnceleme girişi hesaba örnek veriyi yükler (tarihler bugüne göre). İnceleyen
// hesabı silerse aynı adres ve kodla giriş hesabı yeniden kurar ve yükler.
func TestReviewLoginSeedsAndReseedsAfterDeletion(t *testing.T) {
	st := memstore.New()
	rs := newReviewServer(t, st, false)
	dir, err := seed.FindDataDir("")
	if err != nil {
		t.Fatal(err)
	}
	rs.auth.ReviewSeeder = &seed.Seeder{Store: st, Library: &seed.Library{Dir: dir}, Now: func() time.Time { return *rs.now }}

	login := func() (string, string) {
		t.Helper()
		r := rs.verify(t, reviewAddr, reviewCode)
		if r.status != http.StatusOK {
			t.Fatalf("inceleme girişi: %d %s", r.status, r.body)
		}
		body := r.json(t)
		return body["accessToken"].(string), body["user"].(map[string]any)["id"].(string)
	}
	view := func(tok string) map[string]any {
		t.Helper()
		res := gql(t, rs.h, tok, `{ financeView { today accounts { name balance } transactions { date } profile { onboarded } } }`, nil)
		if gqlCode(res) != nil {
			t.Fatalf("financeView: %v", res)
		}
		return res["data"].(map[string]any)["financeView"].(map[string]any)
	}

	tok, id := login()
	v := view(tok)
	accounts := v["accounts"].([]any)
	if len(accounts) != 8 || accounts[0].(map[string]any)["balance"] != "17080.00" || v["profile"].(map[string]any)["onboarded"] != true {
		t.Fatalf("örnek veri yüklenmeli: %v", v)
	}
	// Son hareket bugündedir (veri setinin günü bugüne kayar).
	if last := v["transactions"].([]any)[0].(map[string]any)["date"].(string); !strings.HasPrefix(
		mustParse(t, last).In(time.FixedZone("TRT", 3*3600)).Format("2006-01-02"), v["today"].(string)) {
		t.Fatalf("tarihler bugüne göre olmalı: %s / %s", last, v["today"])
	}
	// İkinci giriş veriyi yeniden yüklemez.
	if _, id2 := login(); id2 != id {
		t.Fatalf("aynı hesap: %s %s", id, id2)
	}

	// İnceleyen hesabı siler (5.1.1(v)); aynı kodla giriş hesabı yeniden kurar.
	if res := gql(t, rs.h, tok, `mutation { deleteMyAccount }`, nil); res["data"].(map[string]any)["deleteMyAccount"] != true {
		t.Fatalf("silme: %v", res)
	}
	tok, id3 := login()
	if id3 == id || len(view(tok)["accounts"].([]any)) != 8 {
		t.Fatalf("silinen hesap yeniden kurulup yüklenmeli: %s", id3)
	}
	seeded := 0
	rows, _ := st.ReviewLoginsSince(context.Background(), review.AccountKey(reviewAddr), rs.now.Add(-time.Hour))
	for _, row := range rows {
		if row.Result == store.ReviewLoginSeeded {
			seeded++
		}
	}
	if seeded != 2 {
		t.Fatalf("iki yükleme denetim kaydında olmalı: %d", seeded)
	}
}

func mustParse(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Adres listeden çıkınca normal kodla giren kullanıcının işareti kalkar.
func TestReviewFlagClearedWhenRemovedFromList(t *testing.T) {
	st := memstore.New()
	rs := newReviewServer(t, st, false)
	r := rs.verify(t, reviewAddr, reviewCode)
	if r.status != http.StatusOK {
		t.Fatalf("inceleme girişi: %d %s", r.status, r.body)
	}
	id, _ := store.ParseID(r.json(t)["user"].(map[string]any)["id"].(string))

	// Liste boş, Resend var: aynı adres normal kodla girer.
	secret := []byte("unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa")
	codes := otp.NewService(st, secret)
	box := &inbox{}
	authSvc := &auth.Service{Store: st, Secret: secret, AccessTTL: 15 * time.Minute, RefreshTTL: time.Hour, Codes: codes, Mailer: box}
	s := &server{store: st, auth: authSvc, chat: &chat.Handler{Store: st}, memory: &memory.Service{Store: st},
		graphql: graph.NewHandler(&graph.Resolver{Store: st}, false), reminders: &reminder.Scheduler{Store: st, Push: &pushLog{}}}
	h := s.routes()
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": reviewAddr}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": reviewAddr, "code": box.get(reviewAddr)}); r.status != http.StatusOK {
		t.Fatalf("normal giriş: %d %s", r.status, r.body)
	}
	if u, err := st.GetUser(context.Background(), id); err != nil || u.ReviewAccount {
		t.Fatalf("işaret kalkmalı: %+v %v", u, err)
	}
}
