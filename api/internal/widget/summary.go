// Package widget ana ekran ve kilit ekranı widget'larının özetidir
// (GET /v1/widget/summary; docs/decisions/data-on-server.md › Widget'lar).
//
// Widget yalnızca gösterir. Rakamlar finans görünümünün Özet bloğuyla
// (graph › financeView.dashboard) aynı internal/calc hesaplarından gelir;
// dikkat isteyen bütçelerin ve sıradaki ödemenin seçimi de burada yapılır.
// Kullanıcı tutarları gizlediyse (amountsHidden) tutar alanları null gelir.
package widget

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
)

// MaxCritical orta boy Bütçe widget'ındaki dikkat isteyen bütçe satırı sayısı.
const MaxCritical = 2

// Summary widget'ların gösterdiği her şey. Tutarlar ondalık metindir; gizli
// modda null. Günler ve aylar kullanıcının saat dilimindedir.
type Summary struct {
	ServerTime time.Time `json:"serverTime"`
	// Today "2026-09-27".
	Today string `json:"today"`
	// Currency toplamların para birimi: hesap defterinin kurlarının tabanı (financeView ile aynı).
	Currency      string           `json:"currency"`
	AmountsHidden bool             `json:"amountsHidden"`
	TodayTotal    *decimal.Decimal `json:"todayTotal"` // bugünün gelir − gideri (transfer 0)
	TodayCount    int              `json:"todayCount"`
	Budget        Budget           `json:"budget"`
	NetWorth      NetWorth         `json:"netWorth"`
	// NextPayment 30 gün içindeki ilk borç ödemesi; yoksa null.
	NextPayment *Payment `json:"nextPayment"`
}

// Budget bu ayın bütçesi (Özet'teki halka).
type Budget struct {
	// Month "2026-09".
	Month string `json:"month"`
	// Count kategori bütçesi sayısı; 0 ise bütçe kurulmamış.
	Count     int              `json:"count"`
	Limit     *decimal.Decimal `json:"limit"`
	Spent     *decimal.Decimal `json:"spent"`
	Remaining *decimal.Decimal `json:"remaining"` // aşımda eksi
	Progress  float64          `json:"progress"`
	State     string           `json:"state"`
	// DaysLeft ay sonuna kalan gün, bugün hariç.
	DaysLeft int `json:"daysLeft"`
	// Critical aşılan ya da %80'i geçen bütçeler, doluluğu yüksekten düşüğe, en çok MaxCritical.
	Critical []BudgetLine `json:"critical"`
}

// BudgetLine bir kategori bütçesi.
type BudgetLine struct {
	Category string           `json:"category"`
	Spent    *decimal.Decimal `json:"spent"`
	Limit    *decimal.Decimal `json:"limit"`
	Progress float64          `json:"progress"`
	State    string           `json:"state"`
}

// NetWorth varlıklar − borçlar ve bu ayki değişim.
type NetWorth struct {
	Value           *decimal.Decimal `json:"value"`
	ChangeThisMonth *decimal.Decimal `json:"changeThisMonth"`
}

// Payment yaklaşan borç ödemesi (kart ya da kredi).
type Payment struct {
	AccountID string `json:"accountId"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	// Currency tutarın para birimi (hesabınki).
	Currency string    `json:"currency"`
	Date     time.Time `json:"date"`
	// DaysLeft bugünden son güne kalan takvim günü (0 = bugün).
	DaysLeft int              `json:"daysLeft"`
	Amount   *decimal.Decimal `json:"amount"`
}

// Build kullanıcının hesap defterinden özeti kurar. Hesaplar graph'ın
// dashboardBlock'uyla aynıdır: bugünün hareketleri ve net toplamı, bu ayın
// bütçe durumları ve toplamı, net değer ve bu ayki değişimi, yaklaşan ödemeler.
func Build(bk *calc.Book, now time.Time) Summary {
	clk := bk.Clock
	hidden := bk.State.Profile.AmountsHidden
	amount := func(d decimal.Decimal) *decimal.Decimal {
		if hidden {
			return nil
		}
		return &d
	}

	today := calc.TodaysTransactions(bk.State.Transactions, clk)
	todayTotal, _ := calc.NetTotal(today, bk.Rates)
	month := clk.CurrentMonth()
	statuses := bk.Budgets(month)
	totals := calc.SumBudgets(statuses)
	nw := bk.NetWorth()

	s := Summary{
		ServerTime:    now.UTC(),
		Today:         clk.Today().In(clk.Location()).Format("2006-01-02"),
		Currency:      bk.Rates.Base(),
		AmountsHidden: hidden,
		TodayTotal:    amount(todayTotal),
		TodayCount:    len(today),
		Budget: Budget{
			Month: clk.MonthKey(month), Count: len(statuses),
			Limit: amount(totals.Limit), Spent: amount(totals.Spent), Remaining: amount(totals.Remaining),
			Progress: totals.Progress, State: string(totals.State), DaysLeft: calc.DaysLeftInMonth(clk),
			Critical: critical(statuses, amount),
		},
		NetWorth: NetWorth{Value: amount(nw.Net), ChangeThisMonth: amount(bk.NetWorthChangeThisMonth())},
	}
	if upcoming := bk.Upcoming(); len(upcoming) > 0 {
		u := upcoming[0]
		s.NextPayment = &Payment{AccountID: u.AccountID, Title: u.Title, Kind: u.Kind, Currency: u.Currency,
			Date: u.Date.UTC(), DaysLeft: u.DaysLeft, Amount: amount(u.Amount)}
	}
	return s
}

// critical aşılan ve uyarıdaki bütçeleri doluluğa göre sıralar (eşitse bütçe sırası).
func critical(statuses []calc.BudgetStatus, amount func(decimal.Decimal) *decimal.Decimal) []BudgetLine {
	var picked []calc.BudgetStatus
	for _, s := range statuses {
		if s.State == calc.BudgetOver || s.State == calc.BudgetWarning {
			picked = append(picked, s)
		}
	}
	sort.SliceStable(picked, func(i, j int) bool { return picked[i].Progress > picked[j].Progress })
	out := make([]BudgetLine, 0, MaxCritical)
	for _, s := range picked {
		if len(out) == MaxCritical {
			break
		}
		out = append(out, BudgetLine{Category: s.Category, Spent: amount(s.Spent), Limit: amount(s.Limit),
			Progress: s.Progress, State: string(s.State)})
	}
	return out
}

// Source özetin okunduğu depo (store.FinanceOps'un parçası).
type Source interface {
	LedgerState(ctx context.Context, userID store.ID) (store.LedgerState, error)
}

// Handler GET /v1/widget/summary. Yalnızca widget token'ıyla (auth.WidgetAuthenticator)
// bağlanır; depoya yazmaz.
type Handler struct {
	Store Source
	// Rates graph.Resolver.Rates ile aynı olmalı; nil ise calc.PhoneRates.
	Rates  calc.Rates
	Now    func() time.Time
	Logger *slog.Logger
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	now := time.Now()
	if h.Now != nil {
		now = h.Now()
	}
	raw, err := h.Store.LedgerState(r.Context(), p.UserID)
	if err != nil {
		h.log().Error("widget özeti", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Özet şu an hazırlanamıyor.")
		return
	}
	b := ledger.Derive(p.UserID, raw, now, h.Rates)
	// Toplamlar kullanıcının taban para biriminde (financeView ve sohbetle aynı).
	httpx.WriteJSON(w, http.StatusOK, Build(calc.NewBook(b.State, b.Clock, h.Rates.In(raw.Profile.BaseCurrency)), now))
}

func (h *Handler) log() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}
