// Komut review App Review inceleme hesaplarını yönetir (docs/launch/app-review.md §4).
//
//	review hmac   -email review-us@yabidi.com [-code 482913|-] [-dataset us]
//	review seed   -email review-us@yabidi.com [-dataset us] [-reset] [-force]
//	review reset  -email review-us@yabidi.com [-dataset us]      (seed -reset)
//	review unlock -email review-us@yabidi.com
//
// hmac REVIEW_ACCOUNTS'a yazılacak kaydı üretir: -code yoksa zayıf olmayan
// rastgele bir kod üretir ve bir kez yazar; "-" ise kodu standart girdiden
// okur (kabuk geçmişine girmez). JWT_SECRET sunucununkiyle aynı olmalı
// (özet ondan türetilen anahtarla hesaplanır).
//
// seed örnek veri setini hesaba yükler; hesap yoksa açar. Hesapta veri varsa
// durur; -reset hesabı bütün verisiyle silip yeniden kurar, sonra yükler.
// Yalnızca REVIEW_ACCOUNTS'taki adreslere yüklenir; -force başka adrese de
// yükler (production'da değil). unlock, günde 20 yanlış kodla kilitlenen
// adresi açar.
//
// Ortam sunucudakiyle aynıdır: MONGO_URI, APP_ENV, REVIEW_LOGIN_ENABLED,
// REVIEW_ACCOUNTS, REVIEW_DATA_DIR. Sunucuda API konteynerinde çalıştır:
//
//	docker compose -f docker-compose.prod.yml exec api /review seed -email review-us@yabidi.com -reset
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/auth"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/seed"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/mongostore"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr, openMongo))
}

// opener MONGO_URI'deki depoyu açar; testler bellek deposu verir.
type opener func(ctx context.Context, uri string) (store.Store, func(), error)

func openMongo(ctx context.Context, uri string) (store.Store, func(), error) {
	u, err := url.Parse(uri)
	if err != nil || (u.Scheme != "mongodb" && u.Scheme != "mongodb+srv") {
		return nil, nil, errors.New("MONGO_URI mongodb:// ya da mongodb+srv:// ile başlamalı")
	}
	db := strings.Trim(u.Path, "/")
	if db == "" {
		db = "yabidi"
	}
	st, err := mongostore.Connect(ctx, uri, db)
	if err != nil {
		return nil, nil, err
	}
	// Boş veritabanında da koleksiyonlar ve doğrulayıcılar hazır olsun (API'nin yaptığı gibi).
	if err := st.EnsureSchema(ctx); err != nil {
		_ = st.Close(context.Background())
		return nil, nil, err
	}
	return st, func() { _ = st.Close(context.Background()) }, nil
}

const usage = `kullanım:
  review hmac   -email <adres> [-code <6 rakam>|-] [-dataset us]
  review seed   -email <adres> [-dataset us] [-reset] [-force]
  review reset  -email <adres> [-dataset us]
  review unlock -email <adres>`

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer, open opener) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet("review "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	email := fs.String("email", "", "inceleme adresi (ör. review-us@yabidi.com)")
	dataset := fs.String("dataset", "", "örnek veri seti (us, tr…; boşsa REVIEW_ACCOUNTS'taki ya da us)")
	fs.StringVar(dataset, "market", "", "-dataset ile aynı")
	var code *string
	var reset, force *bool
	switch cmd {
	case "hmac":
		code = fs.String("code", "", "6 haneli kod; boşsa üretilir, - ise standart girdiden okunur")
	case "seed", "reset":
		reset = fs.Bool("reset", cmd == "reset", "hesabı bütün verisiyle silip yeniden kur, sonra yükle")
		force = fs.Bool("force", false, "REVIEW_ACCOUNTS'ta olmayan adrese de yükle (production'da değil)")
	case "unlock":
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	addr, ok := auth.NormalizeEmail(*email)
	if !ok {
		fmt.Fprintln(stderr, "HATA: -email geçerli bir adres olmalı")
		return 2
	}

	var err error
	switch cmd {
	case "hmac":
		err = runHMAC(addr, *code, *dataset, getenv, stdin, stdout)
	case "seed", "reset":
		err = runSeed(ctx, addr, *dataset, *reset, *force, getenv, stdout, open)
	case "unlock":
		err = runUnlock(ctx, addr, getenv, stdout, open)
	}
	if err != nil {
		fmt.Fprintln(stderr, "HATA:", err)
		return 1
	}
	return 0
}

// runHMAC REVIEW_ACCOUNTS kaydını üretir.
func runHMAC(addr, code, dataset string, getenv func(string) string, stdin io.Reader, stdout io.Writer) error {
	if !strings.HasSuffix(addr, "@"+review.Domain) {
		return fmt.Errorf("inceleme adresi @%s ile bitmeli", review.Domain)
	}
	secret := strings.TrimSpace(getenv("JWT_SECRET"))
	if len(secret) < 32 {
		return errors.New("JWT_SECRET gerekli (sunucununkiyle aynı; en az 32 karakter)")
	}
	if dataset == "" {
		dataset = "us"
	}
	generated := false
	switch code {
	case "":
		c, err := review.NewCode()
		if err != nil {
			return err
		}
		code, generated = c, true
	case "-":
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		code = strings.TrimSpace(line)
	}
	if !review.SixDigits(code) {
		return errors.New("kod tam 6 rakam olmalı")
	}
	if review.WeakCode(code, strings.TrimSpace(getenv("OTP_TEST_CODE"))) {
		return errors.New("kod zayıf (tekrar eden ya da ardışık rakamlar ya da OTP_TEST_CODE); başka kod seç")
	}
	entry := review.Entry{Email: addr, CodeHMAC: review.CodeHMAC(review.Key([]byte(secret)), addr, code), Dataset: dataset}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	if generated {
		fmt.Fprintf(stdout, "kod: %s\n(App Store Connect › App Review Information › Password alanına ve parola yöneticisine yaz; bir daha gösterilmez)\n", code)
	}
	fmt.Fprintf(stdout, "REVIEW_ACCOUNTS kaydı (birden çok adres varsa aynı diziye virgülle ekle):\n[%s]\n", raw)
	return nil
}

// reviewEntry adres REVIEW_ACCOUNTS'ta mı (REVIEW_LOGIN_ENABLED açıkken).
func reviewEntry(addr string, getenv func(string) string) (review.Entry, bool, error) {
	enabled, _ := strconv.ParseBool(strings.TrimSpace(getenv("REVIEW_LOGIN_ENABLED")))
	raw := strings.TrimSpace(getenv("REVIEW_ACCOUNTS"))
	if !enabled || raw == "" {
		return review.Entry{}, false, nil
	}
	entries, err := review.ParseAccounts(raw)
	if err != nil {
		return review.Entry{}, false, fmt.Errorf("REVIEW_ACCOUNTS: %w", err)
	}
	for _, e := range entries {
		if e.Email == addr {
			return e, true, nil
		}
	}
	return review.Entry{}, false, nil
}

// runSeed veri setini hesaba yükler; -reset önce hesabı yeniden kurar.
func runSeed(ctx context.Context, addr, dataset string, reset, force bool, getenv func(string) string, stdout io.Writer, open opener) error {
	entry, listed, err := reviewEntry(addr, getenv)
	if err != nil {
		return err
	}
	appEnv := strings.TrimSpace(getenv("APP_ENV"))
	switch {
	case listed:
	case force && appEnv == "production":
		return errors.New("-force production'da kullanılamaz; adresi REVIEW_ACCOUNTS'a ekle")
	case !force:
		return errors.New("adres REVIEW_ACCOUNTS'ta değil (REVIEW_LOGIN_ENABLED=true olmalı); gerçek bir hesaba yükleme yapılmaz. Denemek için (production dışında) -force")
	}
	if dataset == "" {
		dataset = entry.Dataset
	}
	if dataset == "" {
		dataset = "us"
	}
	uri := strings.TrimSpace(getenv("MONGO_URI"))
	if uri == "" {
		return errors.New("MONGO_URI gerekli")
	}
	dir, err := seed.FindDataDir(strings.TrimSpace(getenv("REVIEW_DATA_DIR")))
	if err != nil {
		return err
	}
	lib := &seed.Library{Dir: dir}
	if _, err := lib.Load(dataset); err != nil {
		return err
	}
	st, closeStore, err := open(ctx, uri)
	if err != nil {
		return err
	}
	defer closeStore()

	// Hesabı bul ya da aç (e-postayla girişteki gibi); inceleme işareti yalnızca listedeki adrese.
	profile := store.Profile{Email: addr, EmailVerified: true}
	if listed {
		profile.ReviewAccount = &listed
	}
	user, err := st.UpsertUser(ctx, store.ProviderEmail, addr, profile, time.Now())
	if err != nil {
		return err
	}
	s := &seed.Seeder{Store: st, Library: lib}
	if reset {
		if user, err = s.Reset(ctx, user); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "hesap sıfırlandı (veri, sohbetler ve oturumlar silindi)")
	}
	sum, err := s.Seed(ctx, user, dataset)
	if errors.Is(err, seed.ErrHasData) {
		return errors.New("hesapta veri var; silip yeniden yüklemek için -reset")
	}
	if err != nil {
		return err
	}
	if err := s.Audit(ctx, addr, user, sum); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(sum, "", "  ")
	fmt.Fprintf(stdout, "örnek veri yüklendi:\n%s\n", raw)
	return nil
}

// runUnlock kilitli inceleme adresini açar.
func runUnlock(ctx context.Context, addr string, getenv func(string) string, stdout io.Writer, open opener) error {
	uri := strings.TrimSpace(getenv("MONGO_URI"))
	if uri == "" {
		return errors.New("MONGO_URI gerekli")
	}
	st, closeStore, err := open(ctx, uri)
	if err != nil {
		return err
	}
	defer closeStore()
	if err := auth.UnlockReview(ctx, st, addr, time.Now()); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "kilit açıldı; yanlış kod sayacı sıfırlandı")
	return nil
}
