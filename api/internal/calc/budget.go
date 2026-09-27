package calc

import (
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// BudgetState kategori bütçesinin durumu (iOS BudgetState).
type BudgetState string

// Bütçe durumları.
const (
	BudgetNormal  BudgetState = "normal"
	BudgetWarning BudgetState = "warning"
	BudgetOver    BudgetState = "over"
	BudgetDone    BudgetState = "done"
)

// WarningPercent uyarı eşiğidir: harcama limitin %80'ine ulaşınca.
const WarningPercent = 80

// ClassifyBudget kategori bütçesinin durumu (BudgetState.classify(spent:limit:isFixed:)).
// Sırayla: sabit gider (kira) dolduysa done; limit aşıldıysa over; limitin
// %80'i ve üstüyse warning; yoksa normal. Limit 0 ya da eksiyse oran yoktur
// (normal; sabit giderde harcama ≥ limit ise done). Karşılaştırma kesin
// ondalıkla yapılır.
func ClassifyBudget(spent, limit decimal.Decimal, isFixed bool) BudgetState {
	return classify(num(spent), num(limit), isFixed)
}

func classify(spent, limit *apd.Decimal, isFixed bool) BudgetState {
	if isFixed && spent.Cmp(limit) >= 0 {
		return BudgetDone
	}
	if limit.Sign() <= 0 {
		return BudgetNormal
	}
	if spent.Cmp(limit) > 0 {
		return BudgetOver
	}
	if mul(spent, fromInt(100)).Cmp(mul(limit, fromInt(WarningPercent))) >= 0 {
		return BudgetWarning
	}
	return BudgetNormal
}

// ClassifyProgress yalnızca oran bilinirken durum (BudgetState.classify(progress:)):
// 1'in üstü over, 0,8 ve üstü warning, yoksa normal. Toplam bütçe halkası ve
// widget'lar bunu kullanır.
func ClassifyProgress(progress float64) BudgetState {
	if progress > 1 {
		return BudgetOver
	}
	if progress >= float64(WarningPercent)/100 {
		return BudgetWarning
	}
	return BudgetNormal
}

// BudgetStatus bir kategori bütçesinin ayki durumu (iOS BudgetStatus).
type BudgetStatus struct {
	BudgetID string
	Category string
	Limit    decimal.Decimal
	// Spent kategorideki gider hareketlerinin toplamı (TRY).
	Spent decimal.Decimal
	// Remaining = Limit − Spent (aşımda eksi).
	Remaining decimal.Decimal
	// Progress = Spent / Limit; limit ≤ 0 ise 0.
	Progress float64
	// Percent kesin ondalıkla yarım yukarı yuvarlanmış yüzde (limit ≤ 0 ise 0).
	Percent int
	State   BudgetState
	IsFixed bool
	// SuggestedLimit aşılan bütçe için asistanın önerdiği yeni limit: harcama
	// aşım adımının (Steps.OverBudget: TRY 250, USD ve CAD 25) katına yukarı
	// (AssistantModel); aşım yoksa nil.
	SuggestedLimit *decimal.Decimal
}

// SpentByCategory ayın gider hareketlerinin kategori toplamları (TRY;
// AppStore.spent(_:in:)). Gelir ve transfer sayılmaz.
func SpentByCategory(txs []store.Transaction, month time.Time, clk Clock, rates Rates) (map[string]decimal.Decimal, MissingRates) {
	sums, missing := expenseSums(TransactionsInMonth(txs, month, clk), rates)
	out := make(map[string]decimal.Decimal, len(sums))
	for k, v := range sums {
		out[k] = wire(v)
	}
	return out, missing
}

func expenseSums(txs []store.Transaction, rates Rates) (map[string]*apd.Decimal, MissingRates) {
	sums := map[string]*apd.Decimal{}
	var missing MissingRates
	for _, tx := range txs {
		if tx.Kind != KindExpense {
			continue
		}
		v, ok := rates.txBase(tx)
		if !ok {
			missing.add(CurrencyOf(tx.Currency))
			continue
		}
		if cur, ok := sums[tx.Category]; ok {
			sums[tx.Category] = add(cur, v)
		} else {
			sums[tx.Category] = v
		}
	}
	return sums, missing
}

// BudgetStatuses bütçelerin ayki durumu, bütçe sırasıyla (AppStore.budgetStatuses).
func BudgetStatuses(budgets []store.Budget, txs []store.Transaction, month time.Time, clk Clock, rates Rates) ([]BudgetStatus, MissingRates) {
	sums, missing := expenseSums(TransactionsInMonth(txs, month, clk), rates)
	overStep := StepsFor(rates.Base(), rates).OverBudget
	out := make([]BudgetStatus, 0, len(budgets))
	for _, b := range budgets {
		spent := zero()
		if v, ok := sums[b.Category]; ok {
			spent = v
		}
		limit := num(b.Limit)
		state := classify(spent, limit, b.IsFixed)
		var suggested *decimal.Decimal
		if state == BudgetOver {
			v := RoundUpToStep(wire(spent), overStep)
			suggested = &v
		}
		out = append(out, BudgetStatus{
			BudgetID:       b.ID,
			Category:       b.Category,
			Limit:          wire(limit),
			Spent:          wire(spent),
			Remaining:      wire(sub(limit, spent)),
			Progress:       ratio(spent, limit),
			Percent:        percentOf(spent, limit),
			State:          state,
			IsFixed:        b.IsFixed,
			SuggestedLimit: suggested,
		})
	}
	return out, missing
}

// BudgetTotals bütün kategori bütçelerinin toplamı.
type BudgetTotals struct {
	// Limit bütçe limitlerinin toplamı (AppStore.budgetLimitTotal).
	Limit decimal.Decimal
	// Spent yalnızca bütçesi olan kategorilerin harcaması (budgetSpentTotal).
	Spent decimal.Decimal
	// Remaining = Limit − Spent (budgetRemaining; aşımda eksi).
	Remaining decimal.Decimal
	// Progress = Spent / Limit; limit ≤ 0 ise 0 (budgetProgress).
	Progress float64
	Percent  int
	// State ClassifyProgress(Progress): Özet'teki ve Planlar'daki halka.
	State BudgetState
}

// SumBudgets bütçe durumlarının toplamı.
func SumBudgets(statuses []BudgetStatus) BudgetTotals {
	limit, spent := zero(), zero()
	for _, s := range statuses {
		limit = add(limit, num(s.Limit))
		spent = add(spent, num(s.Spent))
	}
	progress := ratio(spent, limit)
	return BudgetTotals{
		Limit: wire(limit), Spent: wire(spent), Remaining: wire(sub(limit, spent)),
		Progress: progress, Percent: percentOf(spent, limit), State: ClassifyProgress(progress),
	}
}

// BudgetAlert Özet'teki en önemli tek uyarı (AppStore.topBudgetAlert).
type BudgetAlert struct {
	// Over aşılan bütçelerden ilerlemesi en yüksek olan (eşitse ilk).
	Over *BudgetStatus
	// Warning %80'i geçenlerden ilerlemesi en yüksek olan (eşitse ilk).
	// Özet önce Over'ı gösterir; ikisi de varsa alt satırda Warning'i anar.
	Warning *BudgetStatus
}

// TopBudgetAlert en önemli uyarıyı seçer.
func TopBudgetAlert(statuses []BudgetStatus) BudgetAlert {
	pick := func(state BudgetState) *BudgetStatus {
		var best *BudgetStatus
		for i := range statuses {
			s := statuses[i]
			if s.State != state {
				continue
			}
			if best == nil || best.Progress < s.Progress {
				best = &s
			}
		}
		return best
	}
	return BudgetAlert{Over: pick(BudgetOver), Warning: pick(BudgetWarning)}
}

// BudgetLimit bir kategorinin yeni limiti.
type BudgetLimit struct {
	Category string
	Limit    decimal.Decimal
}

// defaultShares varsayılan bütçe dağılımı (%), sırasıyla.
var defaultShares = []struct {
	category string
	percent  int64
}{
	{CategoryHome, 30}, {CategoryMarket, 18}, {CategoryFood, 10}, {CategoryBills, 10}, {CategoryTransport, 8},
	{CategoryShopping, 8}, {CategoryEntertainment, 5}, {CategoryHealth, 4}, {CategoryOther, 4}, {CategoryEducation, 3},
}

// DefaultBudgets hiç kategori bütçesi yokken toplamı genel bir başlangıç
// dağılımıyla böler (AppStore.createDefaultBudgets): ev %30, market %18,
// yeme-içme %10, faturalar %10, ulaşım %8, alışveriş %8, eğlence %5, sağlık
// %4, diğer %4, eğitim %3. Her pay taban para biriminin yuvarlama adımının
// (Steps.DefaultBudget: TRY 50, USD ve CAD 5) katına yuvarlanır (yarım
// yukarı), kalan eve eklenir, sıfır limitler atılır. Toplam ≤ 0 ise nil.
// Yalnızca kullanıcının hiç bütçesi yokken çağrılır.
func DefaultBudgets(total decimal.Decimal, steps Steps) []BudgetLimit {
	t := num(total)
	if t.Sign() <= 0 {
		return nil
	}
	fifty := num(steps.DefaultBudget)
	limits := make([]*apd.Decimal, len(defaultShares))
	sum := zero()
	for i, s := range defaultShares {
		share := quo(quo(mul(t, fromInt(s.percent)), fromInt(100)), fifty)
		limits[i] = mul(roundTo(share, 0), fifty)
		sum = add(sum, limits[i])
	}
	limits[0] = add(limits[0], sub(t, sum))
	var out []BudgetLimit
	for i, s := range defaultShares {
		if limits[i].Sign() > 0 {
			out = append(out, BudgetLimit{Category: s.category, Limit: wire(limits[i])})
		}
	}
	return out
}

// RescaleBudgets kurulumda bütçe toplamı değişince kategori bütçelerini eski
// paylarına göre yeniden dağıtır (OnboardingFlow.applyBudget). Sabit giderler
// (kira) korunur; hedef sabitlerin toplamından küçük ya da eşitse veya
// sabitler zaten toplamın tamamıysa hepsi ölçeklenir. Her limit taban para
// biriminin ölçekleme adımının (Steps.Rescale: TRY 10, USD ve CAD 1) katına
// yuvarlanır (yarım yukarı), kalan en büyük limite (eşitse ilkine) eklenir,
// eksi limit 0 olur. Sonuç bütçe sırasıyla, kategori başına yeni limittir
// (setBudget ile yazılır). Bütçe yoksa DefaultBudgets kullanılır; hedef ≤ 0,
// mevcut toplam ≤ 0 ya da hedef mevcut toplama eşitse nil.
func RescaleBudgets(budgets []store.Budget, total decimal.Decimal, steps Steps) []BudgetLimit {
	if len(budgets) == 0 {
		return DefaultBudgets(total, steps)
	}
	target := num(total)
	current, fixed := zero(), zero()
	for _, b := range budgets {
		current = add(current, num(b.Limit))
		if b.IsFixed {
			fixed = add(fixed, num(b.Limit))
		}
	}
	if target.Sign() <= 0 || current.Sign() <= 0 || target.Cmp(current) == 0 {
		return nil
	}
	scaleAll := target.Cmp(fixed) <= 0 || fixed.Cmp(current) >= 0
	base, goal := current, target
	if !scaleAll {
		base, goal = sub(current, fixed), sub(target, fixed)
	}
	if base.Sign() <= 0 {
		return nil
	}
	ten := num(steps.Rescale)
	var cats []string
	var limits []*apd.Decimal
	sum := zero()
	for _, b := range budgets {
		if !scaleAll && b.IsFixed {
			continue
		}
		v := mul(roundTo(quo(quo(mul(num(b.Limit), goal), base), ten), 0), ten)
		cats = append(cats, b.Category)
		limits = append(limits, v)
		sum = add(sum, v)
	}
	if len(limits) > 0 {
		best := 0
		for i := range limits {
			if limits[best].Cmp(limits[i]) < 0 {
				best = i
			}
		}
		limits[best] = add(limits[best], sub(goal, sum))
	}
	out := make([]BudgetLimit, len(limits))
	for i := range limits {
		out[i] = BudgetLimit{Category: cats[i], Limit: wire(maxNum(zero(), limits[i]))}
	}
	return out
}
