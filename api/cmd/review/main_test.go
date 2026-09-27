package main

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Yalnızca testte kullanılan sır; gerçek sırlar ~/yabidi-secrets'ta durur.
const testSecret = "unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa"

type cli struct {
	env    map[string]string
	st     *memstore.Store
	stdin  string
	stdout bytes.Buffer
	stderr bytes.Buffer
}

func newCLI() *cli {
	return &cli{env: map[string]string{"JWT_SECRET": testSecret, "MONGO_URI": "mongodb://test/yabidi"}, st: memstore.New()}
}

func (c *cli) run(args ...string) int {
	c.stdout.Reset()
	c.stderr.Reset()
	open := func(context.Context, string) (store.Store, func(), error) { return c.st, func() {}, nil }
	return run(context.Background(), args, func(k string) string { return c.env[k] }, strings.NewReader(c.stdin), &c.stdout, &c.stderr, open)
}

var entryRE = regexp.MustCompile(`(?m)^\[(\{.*\})\]$`)

func (c *cli) entry(t *testing.T) review.Entry {
	t.Helper()
	m := entryRE.FindStringSubmatch(c.stdout.String())
	if m == nil {
		t.Fatalf("kayıt yok: %s", c.stdout.String())
	}
	var e review.Entry
	if err := json.Unmarshal([]byte(m[1]), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestHMAC(t *testing.T) {
	c := newCLI()
	if code := c.run("hmac", "-email", "Review-US@yabidi.com", "-code", "482913"); code != 0 {
		t.Fatalf("çıkış %d: %s", code, c.stderr.String())
	}
	e := c.entry(t)
	if e.Email != "review-us@yabidi.com" || e.Dataset != "us" || e.CodeHMAC != review.CodeHMAC(review.Key([]byte(testSecret)), e.Email, "482913") {
		t.Fatalf("kayıt: %+v", e)
	}
	if strings.Contains(c.stdout.String(), "kod:") {
		t.Fatal("verilen kod yeniden yazılmamalı")
	}
	// Çıktı sunucunun okuduğu biçimdedir ve kod listeyle eşleşir.
	entries, err := review.ParseAccounts("[" + entryRE.FindStringSubmatch(c.stdout.String())[1] + "]")
	if err != nil || !review.NewAllowlist([]byte(testSecret), entries).Match(entries[0], "482913") {
		t.Fatalf("sunucu kaydı okuyamadı: %v", err)
	}

	// Kod verilmezse üretilir ve bir kez yazılır.
	if code := c.run("hmac", "-email", "review-limit@yabidi.com", "-dataset", "ca"); code != 0 {
		t.Fatalf("çıkış %d: %s", code, c.stderr.String())
	}
	m := regexp.MustCompile(`kod: (\d{6})`).FindStringSubmatch(c.stdout.String())
	if m == nil || review.WeakCode(m[1]) {
		t.Fatalf("üretilen kod: %s", c.stdout.String())
	}
	if e := c.entry(t); e.Dataset != "ca" || e.CodeHMAC != review.CodeHMAC(review.Key([]byte(testSecret)), e.Email, m[1]) {
		t.Fatalf("üretilen kodun kaydı: %+v", e)
	}

	// Kod standart girdiden (kabuk geçmişine girmez).
	c.stdin = "135792\n"
	if code := c.run("hmac", "-email", "review-us@yabidi.com", "-code", "-"); code != 0 ||
		c.entry(t).CodeHMAC != review.CodeHMAC(review.Key([]byte(testSecret)), "review-us@yabidi.com", "135792") {
		t.Fatalf("stdin: %d %s", code, c.stderr.String())
	}

	c.env["OTP_TEST_CODE"] = "246810"
	for name, args := range map[string][]string{
		"zayıf kod":      {"hmac", "-email", "review-us@yabidi.com", "-code", "123456"},
		"test kodu":      {"hmac", "-email", "review-us@yabidi.com", "-code", "246810"},
		"kısa kod":       {"hmac", "-email", "review-us@yabidi.com", "-code", "12345"},
		"başka alan adı": {"hmac", "-email", "review@gmail.com", "-code", "482913"},
	} {
		if code := c.run(args...); code != 1 {
			t.Errorf("%s: 1 bekleniyordu, %d", name, code)
		}
	}
	delete(c.env, "JWT_SECRET")
	if code := c.run("hmac", "-email", "review-us@yabidi.com", "-code", "482913"); code != 1 || !strings.Contains(c.stderr.String(), "JWT_SECRET") {
		t.Fatalf("sır yokken: %d %s", code, c.stderr.String())
	}
	if code := c.run("bilinmeyen"); code != 2 {
		t.Fatalf("bilinmeyen komut: %d", code)
	}
}

func TestSeedCommand(t *testing.T) {
	c := newCLI()
	h := review.CodeHMAC(review.Key([]byte(testSecret)), "review-us@yabidi.com", "482913")
	c.env["REVIEW_LOGIN_ENABLED"] = "true"
	c.env["REVIEW_ACCOUNTS"] = `[{"email":"review-us@yabidi.com","codeHMAC":"` + h + `","dataset":"tr"}]`

	if code := c.run("seed", "-email", "review-us@yabidi.com"); code != 0 {
		t.Fatalf("seed: %d %s", code, c.stderr.String())
	}
	if !strings.Contains(c.stdout.String(), `"accounts": 8`) || !strings.Contains(c.stdout.String(), `"dataset": "tr"`) {
		t.Fatalf("özet: %s", c.stdout.String())
	}
	ctx := context.Background()
	rows, _ := c.st.ReviewLoginsSince(ctx, review.AccountKey("review-us@yabidi.com"), time.Now().Add(-time.Hour))
	if len(rows) != 1 || rows[0].Result != store.ReviewLoginSeeded {
		t.Fatalf("denetim satırı: %+v", rows)
	}
	users := func() []store.User {
		var out []store.User
		for _, r := range rows {
			if u, err := c.st.GetUser(ctx, *r.UserID); err == nil {
				out = append(out, u)
			}
		}
		return out
	}
	if u := users(); len(u) != 1 || !u[0].ReviewAccount {
		t.Fatalf("hesap inceleme hesabı olmalı: %+v", u)
	}

	// Veri varken durur; -reset silip yeniden yükler.
	if code := c.run("seed", "-email", "review-us@yabidi.com"); code != 1 || !strings.Contains(c.stderr.String(), "-reset") {
		t.Fatalf("ikinci yükleme: %d %s", code, c.stderr.String())
	}
	if code := c.run("reset", "-email", "review-us@yabidi.com"); code != 0 || !strings.Contains(c.stdout.String(), "hesap sıfırlandı") {
		t.Fatalf("reset: %d %s %s", code, c.stdout.String(), c.stderr.String())
	}

	// Listede olmayan adrese yükleme yapılmaz; -force yalnızca production dışında.
	if code := c.run("seed", "-email", "kisi@ornek.com", "-dataset", "tr"); code != 1 || !strings.Contains(c.stderr.String(), "REVIEW_ACCOUNTS") {
		t.Fatalf("listede olmayan: %d %s", code, c.stderr.String())
	}
	if code := c.run("seed", "-email", "kisi@ornek.com", "-dataset", "tr", "-force"); code != 0 {
		t.Fatalf("dev'de -force: %d %s", code, c.stderr.String())
	}
	c.env["APP_ENV"] = "production"
	if code := c.run("seed", "-email", "baska@ornek.com", "-dataset", "tr", "-force"); code != 1 || !strings.Contains(c.stderr.String(), "production") {
		t.Fatalf("production'da -force: %d %s", code, c.stderr.String())
	}
	// Olmayan veri seti açık hata verir.
	if code := c.run("reset", "-email", "review-us@yabidi.com", "-market", "zz"); code != 1 || !strings.Contains(c.stderr.String(), "zz") {
		t.Fatalf("olmayan set: %d %s", code, c.stderr.String())
	}

	// Kilit açma denetim kaydına yazılır.
	if code := c.run("unlock", "-email", "review-us@yabidi.com"); code != 0 {
		t.Fatalf("unlock: %d %s", code, c.stderr.String())
	}
	if last, err := c.st.LatestReviewLogin(ctx, review.AccountKey("review-us@yabidi.com"), store.ReviewLoginUnlocked); err != nil || last.Email != "r***@yabidi.com" {
		t.Fatalf("kilit açma satırı: %+v %v", last, err)
	}
}
