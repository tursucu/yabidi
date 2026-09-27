package seed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/tursucu/yabidi/api/graph"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/review"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// İnceleme hesabının yenilenme kuralı (docs/launch/app-review.md §4): hesapta
// finans verisi yoksa (yeni ya da inceleyen sildi) yüklenir; son yükleme
// ReseedAfter'dan eskiyse ve hesap IdleBefore'dan beri kullanılmıyorsa
// (son oturum ya da token yenileme) hesap silinip yeniden kurulur, tarihler
// yine bugüne göre olur.
const (
	ReseedAfter = 24 * time.Hour
	IdleBefore  = 12 * time.Hour
)

// ErrHasData hesapta finans verisi var; yükleme ancak sıfırlamadan sonra yapılır.
var ErrHasData = errors.New("seed: hesapta finans verisi var; önce sıfırla (-reset)")

// Seeder veri setini uygulamanın GraphQL yollarından (süreç içinde) yükler.
type Seeder struct {
	Store   store.Store
	Library *Library
	Logger  *slog.Logger
	Now     func() time.Time

	once sync.Once
	gql  http.Handler
}

// Summary yüklemenin sunucunun hesapladığı özeti.
type Summary struct {
	UserID        string `json:"userId"`
	Dataset       string `json:"dataset"`
	ShiftDays     int    `json:"shiftDays"`
	Today         string `json:"today"`
	Accounts      int    `json:"accounts"`
	Transactions  int    `json:"transactions"`
	Budgets       int    `json:"budgets"`
	Goals         int    `json:"goals"`
	Recurring     int    `json:"recurring"`
	Notifications int    `json:"notifications"`
	NetWorth      string `json:"netWorth"`
	MonthIncome   string `json:"monthIncome"`
	MonthExpense  string `json:"monthExpense"`
}

func (s *Seeder) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Seeder) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// handler uygulamanın GraphQL sunucusudur (canlıdaki gibi: şema sorgulama kapalı). Örnek seti sunucu yazar:
// ücretsiz planın sınırları (hedef, borç planı) yüklemeyi durdurmaz; hesap sonra kendi planına göre görünür
// (inceleme hesabı ücretsiz planda, sınırları görür).
func (s *Seeder) handler() http.Handler {
	s.once.Do(func() {
		s.gql = graph.NewHandler(&graph.Resolver{Store: s.Store, Now: s.now, AllFeatures: true}, false)
	})
	return s.gql
}

// HasData hesapta kullanıcının girdiği finans kaydı var mı (sunucunun yazdığı
// bildirimler sayılmaz).
func (s *Seeder) HasData(ctx context.Context, userID store.ID) (bool, error) {
	st, err := s.Store.FinanceState(ctx, userID)
	if err != nil {
		return false, err
	}
	return len(st.Accounts)+len(st.Transactions)+len(st.Budgets)+len(st.Goals)+len(st.Recurring) > 0, nil
}

// Seed veri setini boş hesaba yükler; hesapta veri varsa ErrHasData.
func (s *Seeder) Seed(ctx context.Context, user store.User, dataset string) (Summary, error) {
	if s.Library == nil {
		return Summary{}, errors.New("seed: veri seti klasörü yok")
	}
	d, err := s.Library.Load(dataset)
	if err != nil {
		return Summary{}, err
	}
	switch has, err := s.HasData(ctx, user.ID); {
	case err != nil:
		return Summary{}, err
	case has:
		return Summary{}, ErrHasData
	}
	plan, err := d.Plan(s.now())
	if err != nil {
		return Summary{}, fmt.Errorf("seed: %s: %w", dataset, err)
	}
	// Adı olmayan hesaba veri setinin adı (Profil ekranı ve selamlama).
	if d.UserName != "" && user.GivenName == "" && user.FamilyName == "" && user.DisplayName == "" {
		if _, err := s.Store.SetUserName(ctx, user.ID, d.UserName, "", s.now()); err != nil {
			return Summary{}, err
		}
	}
	const sync = `mutation Seed($c: FinanceChanges!) { syncFinance(changes: $c) { upserted } }`
	for i, batch := range plan.Batches {
		if err := s.exec(ctx, user.ID, sync, map[string]any{"c": batch}, nil); err != nil {
			return Summary{}, fmt.Errorf("seed: syncFinance parti %d: %w", i+1, err)
		}
	}
	// İşlem mutasyonu: sunucu tabanları, takvimleri ve bu ayın net değerini türetip yazar.
	const settle = `mutation Settle($p: ProfileUpdateInput!) { updateProfile(input: $p) { today } }`
	if err := s.exec(ctx, user.ID, settle, map[string]any{"p": plan.Profile}, nil); err != nil {
		return Summary{}, fmt.Errorf("seed: updateProfile: %w", err)
	}
	sum, err := s.summary(ctx, user.ID)
	if err != nil {
		return Summary{}, err
	}
	sum.Dataset, sum.ShiftDays = dataset, plan.Days
	s.log().Info("örnek veri yüklendi", "userId", user.ID.Hex(), "dataset", dataset, "shiftDays", plan.Days,
		"accounts", sum.Accounts, "transactions", sum.Transactions)
	return sum, nil
}

// summary yüklenen hesabın sunucuda hesaplanan özeti (financeView).
func (s *Seeder) summary(ctx context.Context, userID store.ID) (Summary, error) {
	const q = `query { financeView { today accounts { id } transactions { id } budgets { id } goals { id } recurring { id }
		notifications { id } netWorth { value } monthSummary { income expense } } }`
	var out struct {
		FinanceView struct {
			Today         string            `json:"today"`
			Accounts      []json.RawMessage `json:"accounts"`
			Transactions  []json.RawMessage `json:"transactions"`
			Budgets       []json.RawMessage `json:"budgets"`
			Goals         []json.RawMessage `json:"goals"`
			Recurring     []json.RawMessage `json:"recurring"`
			Notifications []json.RawMessage `json:"notifications"`
			NetWorth      struct {
				Value string `json:"value"`
			} `json:"netWorth"`
			MonthSummary struct {
				Income  string `json:"income"`
				Expense string `json:"expense"`
			} `json:"monthSummary"`
		} `json:"financeView"`
	}
	if err := s.exec(ctx, userID, q, nil, &out); err != nil {
		return Summary{}, fmt.Errorf("seed: financeView: %w", err)
	}
	v := out.FinanceView
	return Summary{UserID: userID.Hex(), Today: v.Today, Accounts: len(v.Accounts), Transactions: len(v.Transactions),
		Budgets: len(v.Budgets), Goals: len(v.Goals), Recurring: len(v.Recurring), Notifications: len(v.Notifications),
		NetWorth: v.NetWorth.Value, MonthIncome: v.MonthSummary.Income, MonthExpense: v.MonthSummary.Expense}, nil
}

// Reset e-posta hesabını bütün verisiyle siler (store.DeleteUserData) ve aynı
// adresle yeniden açar; inceleme işareti korunur. Oturumlar da silinir.
func (s *Seeder) Reset(ctx context.Context, user store.User) (store.User, error) {
	if user.Provider != store.ProviderEmail {
		return store.User{}, errors.New("seed: yalnızca e-posta hesabı sıfırlanır")
	}
	if err := s.Store.DeleteUserData(ctx, user.ID); err != nil {
		return store.User{}, err
	}
	flag := user.ReviewAccount
	return s.Store.UpsertUser(ctx, store.ProviderEmail, user.ProviderSub,
		store.Profile{Email: user.ProviderSub, EmailVerified: true, ReviewAccount: &flag}, s.now())
}

// Audit yüklemeyi inceleme denetim kaydına yazar (son yükleme buradan okunur).
func (s *Seeder) Audit(ctx context.Context, email string, user store.User, sum Summary) error {
	return s.Store.AddReviewLogin(ctx, store.ReviewLogin{At: s.now(), Account: review.AccountKey(email),
		Email: sender.Mask(email), UserID: &user.ID, Result: store.ReviewLoginSeeded,
		Detail: fmt.Sprintf("dataset=%s shiftDays=%d", sum.Dataset, sum.ShiftDays)})
}

// EnsureSeeded inceleme hesabıyla girişte çağrılır (auth.ReviewSeeder). Döndürülen
// kullanıcı her zaman geçerli kayıttır (hesap yeniden kurulduysa yenisi); hata
// girişi bozmaz, çağıran günlüğe yazar.
func (s *Seeder) EnsureSeeded(ctx context.Context, user store.User, entry review.Entry) (store.User, error) {
	has, err := s.HasData(ctx, user.ID)
	if err != nil {
		return user, err
	}
	if has {
		stale, err := s.stale(ctx, user, entry)
		if err != nil || !stale {
			return user, err
		}
		fresh, err := s.Reset(ctx, user)
		if err != nil {
			return user, err
		}
		user = fresh
	}
	sum, err := s.Seed(ctx, user, entry.Dataset)
	if err != nil {
		return user, err
	}
	return user, s.Audit(ctx, entry.Email, user, sum)
}

// stale hesabı biz yükledik, yükleme ReseedAfter'dan eski ve hesap IdleBefore'dan beri boşta.
func (s *Seeder) stale(ctx context.Context, user store.User, entry review.Entry) (bool, error) {
	last, err := s.Store.LatestReviewLogin(ctx, review.AccountKey(entry.Email), store.ReviewLoginSeeded)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return false, nil // biz yüklemedik: dokunma
	case err != nil:
		return false, err
	case last.UserID == nil || *last.UserID != user.ID || s.now().Sub(last.At) < ReseedAfter:
		return false, nil
	}
	active, err := s.Store.LastSessionAt(ctx, user.ID)
	if err != nil {
		return false, err
	}
	return s.now().Sub(active) >= IdleBefore, nil
}

// exec GraphQL isteğini süreç içinde, kullanıcının oturumuyla çalıştırır.
func (s *Seeder) exec(ctx context.Context, userID store.ID, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return err
	}
	ctx = httpx.WithPrincipal(ctx, httpx.Principal{UserID: userID, Provider: store.ProviderEmail})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/graphql", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	rec := &recorder{header: http.Header{}}
	s.handler().ServeHTTP(rec, req)
	var resp struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message    string         `json:"message"`
			Extensions map[string]any `json:"extensions"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.body.Bytes(), &resp); err != nil {
		return fmt.Errorf("yanıt çözülemedi (HTTP %d): %w", rec.status, err)
	}
	if len(resp.Errors) > 0 {
		e := resp.Errors[0]
		return fmt.Errorf("%s (%v)", e.Message, e.Extensions["code"])
	}
	if out != nil {
		return json.Unmarshal(resp.Data, out)
	}
	return nil
}

// recorder süreç içi GraphQL yanıtını toplar.
type recorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(b)
}

func (r *recorder) WriteHeader(code int) { r.status = code }
