package chat

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Sohbet kotası: kullanıcının yazdığı her mesaj (message alanı olan istek)
// profilin aiMessagesUsed sayacına, kullanıcının saat dilimindeki ayın
// sayacı olarak yazılır. Ücretsiz planda sayaç FreePerMonth'a ulaşınca istek
// akış başlamadan 402 ai_quota_exceeded ile döner. Kapsam dışı mesajlar da
// sayılır; yalnızca araç sonucu ya da kart olayı taşıyan istekler sayılmaz.
// Model hiç cevap veremezse (sağlayıcı hatası, zaman aşımı, kayıt hatası)
// sayım geri alınır; istemci bağlantıyı kendisi keserse alınmaz. Sayaç ayın
// başında zamanlı işle sıfırlanır (internal/jobs); sayım zaten ay ay tutulduğu
// için iş gecikse de yeni ayın ilk mesajı 1'den başlar.

// DefaultFreeMessagesPerMonth ücretsiz planın aylık mesaj sınırıdır.
const DefaultFreeMessagesPerMonth = 10

// Quota sohbet kotasının ve planın ayarlarıdır. Quota nil ise (testler, eval)
// ne kota ne ücretsiz planın sınırları vardır: her araç açıktır.
type Quota struct {
	// FreePerMonth ücretsiz planda ayda en çok kullanıcı mesajı
	// (FREE_AI_MESSAGES_PER_MONTH). 0 ise ücretsiz planda sohbet kapalıdır.
	FreePerMonth int
	// IsPremium ücretli planı olan kullanıcı: sınırdan muaftır (mesajları yine
	// sayılır) ve Premium'a ait hesaplar açıktır (birden çok borcun planı:
	// anlık görüntünün debtPlan'ı, simulate_debt_extra; calc/limits.go). nil
	// ise herkes ücretsiz plandadır. Sunucuda billing.Service.IsPremium bağlıdır
	// (App Store aboneliği, cmd/api/main.go).
	IsPremium func(ctx context.Context, userID store.ID) (bool, error)
	// IsExempt ücretsiz planda olup sınırdan muaf kullanıcı (App Review'un
	// inceleme hesabı): mesajları yine sayılır, Premium'a ait hesaplar kapalı
	// kalır. nil ise kimse muaf değil. Sunucuda billing.Service.AIQuotaExempt.
	IsExempt func(ctx context.Context, userID store.ID) (bool, error)
}

// premium kullanıcı Premium mı; Quota ya da IsPremium yoksa false. Hak
// okunamazsa hata döner (ücretsiz sayılıp sessizce kilitlenmez ya da 402 verilmez).
func (q *Quota) premium(ctx context.Context, userID store.ID) (bool, error) {
	if q == nil || q.IsPremium == nil {
		return false, nil
	}
	return q.IsPremium(ctx, userID)
}

// quotaStore kotanın depo yöntemleri (store.Jobs).
type quotaStore interface {
	IncrementAIMessages(ctx context.Context, userID store.ID, month string, limit int, now time.Time) (int, bool, error)
	RefundAIMessage(ctx context.Context, userID store.ID, month string, now time.Time) error
}

// quotaCharge bir mesajın sayımıdır; keep çağrılmazsa settle geri alır.
type quotaCharge struct {
	st     quotaStore
	userID store.ID
	month  string
	now    time.Time
	kept   bool
}

func (c *quotaCharge) keep() {
	if c != nil {
		c.kept = true
	}
}

// settle sayım tutulmadıysa geri alır; istek bağlamı bitmiş olsa da çalışır.
func (c *quotaCharge) settle(ctx context.Context, h *Handler) {
	if c == nil || c.kept {
		return
	}
	if err := c.st.RefundAIMessage(context.WithoutCancel(ctx), c.userID, c.month, c.now); err != nil {
		h.log().Error("sohbet kotası geri alınamadı", "err", err, "userId", c.userID.Hex())
	}
}

// quotaExceeded 402 gövdesi: {"error":{"code","message","limit","used","resetsAt"}}.
type quotaExceeded struct {
	Error struct {
		Code     string    `json:"code"`
		Message  string    `json:"message"`
		Limit    int       `json:"limit"`
		Used     int       `json:"used"`
		ResetsAt time.Time `json:"resetsAt"`
	} `json:"error"`
}

// charge mesajı sayar. Sınır dolduysa yanıtı yazar ve nil, false döner.
// premium isteğin başında okunan plandır; Premium ve muaf kullanıcı sınırsızdır.
func (h *Handler) charge(w http.ResponseWriter, r *http.Request, userID store.ID, clk calc.Clock, locale string, premium bool) (*quotaCharge, bool) {
	ctx := r.Context()
	limit := h.Quota.FreePerMonth
	exempt := premium
	if !exempt && h.Quota.IsExempt != nil {
		var err error
		if exempt, err = h.Quota.IsExempt(ctx, userID); err != nil {
			h.internal(w, r, "kota muafiyeti okunamadı", err)
			return nil, false
		}
	}
	if exempt {
		limit = math.MaxInt32
	}
	month := clk.MonthKey(clk.Now())
	now := clk.Now()
	used, ok, err := h.Store.IncrementAIMessages(ctx, userID, month, limit, now)
	if err != nil {
		h.internal(w, r, "sohbet kotası yazılamadı", err)
		return nil, false
	}
	if !ok {
		resets := clk.AddMonths(1, clk.CurrentMonth())
		var body quotaExceeded
		body.Error.Code, body.Error.Limit, body.Error.Used, body.Error.ResetsAt = "ai_quota_exceeded", limit, used, resets
		body.Error.Message = quotaMessage(limit, resets, locale)
		httpx.WriteJSON(w, http.StatusPaymentRequired, body)
		return nil, false
	}
	return &quotaCharge{st: h.Store, userID: userID, month: month, now: now}, true
}

// quotaMessage kullanıcıya gösterilecek metin: "Bu ayki 10 ücretsiz mesaj
// hakkın doldu. Hakların 1 Eki’de yenilenir."
func quotaMessage(limit int, resets time.Time, locale string) string {
	return quotaText(limit, resets, locale) // tr, en, fr: locale.go
}
