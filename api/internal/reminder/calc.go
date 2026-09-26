package reminder

import (
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Hatırlatmaların ihtiyaç duyduğu küçük hesaplar. iOS kurallarının aynısıdır
// (AppStore.spent, BudgetState.classify, AppClock, FinanceSnapshotBuilder) ve
// ortak spec/ fikstürleriyle denenir. Sunucunun tam hesap motoru
// (internal/calc) gelince bunların yerini o alacak; bu yüzden paket dışına açılmaz.
//
// Tutarlar kayan nokta kullanılmadan hesaplanır: ondalık metin big.Rat'a
// çevrilir. Gün hesapları takvim günüyledir (yaz saatinde de doğru).

// defaultTimeZone profilde saat dilimi yoksa ya da tanınmıyorsa.
const defaultTimeZone = "Europe/Istanbul"

var locations sync.Map // ad → *time.Location

// location IANA saat dilimini yükler (önbellekli); geçersizse İstanbul, o da
// yüklenemezse sabit UTC+3.
func location(name string) *time.Location {
	if name == "" || name == "Local" {
		name = defaultTimeZone
	}
	if l, ok := locations.Load(name); ok {
		return l.(*time.Location)
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		if name != defaultTimeZone {
			return location(defaultTimeZone)
		}
		l = time.FixedZone(defaultTimeZone, 3*3600)
	}
	locations.Store(name, l)
	return l
}

// ---- Takvim (iOS AppClock; hafta Pazartesi başlar) ----

func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// addDays takvim günü ekler; saat aynı kalır.
func addDays(t time.Time, n int, loc *time.Location) time.Time {
	l := t.In(loc)
	y, m, d := l.Date()
	return time.Date(y, m, d+n, l.Hour(), l.Minute(), l.Second(), l.Nanosecond(), loc)
}

func startOfMonth(t time.Time, loc *time.Location) time.Time {
	y, m, _ := t.In(loc).Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, loc)
}

// daysBetween a'nın gününden b'nin gününe takvim günü (b önceyse eksi): 26 Eyl → 12 Eki = 16.
func daysBetween(a, b time.Time, loc *time.Location) int {
	day := func(t time.Time) int {
		y, m, d := t.In(loc).Date()
		return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
	}
	return day(b) - day(a)
}

// startOfWeek haftanın ilk günü (Pazartesi), 00:00.
func startOfWeek(t time.Time, loc *time.Location) time.Time {
	day := startOfDay(t, loc)
	return addDays(day, -((int(day.Weekday()) + 6) % 7), loc)
}

// daysLeftInMonth bugünden sonra ayda kalan gün (iOS daysLeftInMonth): 26 Eylül → 4.
func daysLeftInMonth(today time.Time, loc *time.Location) int {
	first := startOfMonth(today, loc)
	next := time.Date(first.Year(), first.Month()+1, 1, 0, 0, 0, 0, loc)
	return max(0, daysBetween(today, next, loc)-1)
}

// ---- Tutarlar ----

// rat ondalık metni kesirli sayıya çevirir; depodaki değerler doğrulanmıştır, geçersiz metin sıfır sayılır.
func rat(d decimal.Decimal) *big.Rat {
	r, ok := new(big.Rat).SetString(string(d))
	if !ok {
		return new(big.Rat)
	}
	return r
}

// scale ondalık metnin kesir basamağı sayısı.
func scale(d decimal.Decimal) int {
	if i := strings.IndexByte(string(d), '.'); i >= 0 {
		return len(d) - i - 1
	}
	return 0
}

// sum tutarları tam toplar; sonuç en az 2, en çok girdilerdeki kadar kesir basamağı taşır.
type sum struct {
	r    *big.Rat
	prec int
}

func newSum() *sum { return &sum{r: new(big.Rat), prec: 2} }

func (s *sum) add(d decimal.Decimal) {
	s.r.Add(s.r, rat(d))
	s.prec = max(s.prec, scale(d))
}

func (s *sum) value() decimal.Decimal { return toDecimal(s.r, s.prec) }

func toDecimal(r *big.Rat, prec int) decimal.Decimal {
	s := r.FloatString(prec)
	if strings.HasPrefix(s, "-") && strings.Trim(s[1:], "0.") == "" {
		s = s[1:]
	}
	return decimal.Decimal(s)
}

// ---- Bütçe (iOS AppStore.spent, BudgetState.classify) ----

// Bütçe durumları; değerler GraphQL BudgetState ile aynıdır.
const (
	stateNormal  = "normal"
	stateWarning = "warning"
	stateOver    = "over"
	stateDone    = "done"
)

// warningPercent uyarı eşiği: harcama limitin %80'ine ulaşınca.
const warningPercent = 80

// classify kategori bütçesinin durumu: sabit gider (kira) harcaması limite
// ulaştıysa done; limit 0 ya da eksiyse normal; limiti aştıysa over; limitin
// %80'i ve üstüyse warning; yoksa normal. Karşılaştırmalar kuruşta tamdır.
func classify(spent, limit decimal.Decimal, isFixed bool) string {
	s, l := rat(spent), rat(limit)
	if isFixed && s.Cmp(l) >= 0 {
		return stateDone
	}
	if l.Sign() <= 0 {
		return stateNormal
	}
	if s.Cmp(l) > 0 {
		return stateOver
	}
	if new(big.Rat).Mul(s, big.NewRat(100, 1)).Cmp(new(big.Rat).Mul(l, big.NewRat(warningPercent, 1))) >= 0 {
		return stateWarning
	}
	return stateNormal
}

// spentIn kategorinin [from, to) aralığındaki gideri: türü expense olan hareketlerin tutarı.
func spentIn(txs []store.Transaction, category string, from, to time.Time) decimal.Decimal {
	total := newSum()
	for _, t := range txs {
		if t.Kind == "expense" && t.Category == category && !t.Date.Before(from) && t.Date.Before(to) {
			total.add(t.Amount)
		}
	}
	return total.value()
}

// budgetStatus bir kategori bütçesinin ay içindeki durumu.
type budgetStatus struct {
	category    string
	limit       decimal.Decimal
	spent       decimal.Decimal
	remaining   decimal.Decimal // aşımda eksi
	state       string
	isFixed     bool
	usedPercent int // harcama / limit, yarım yukarı (72,5 → 73)
}

// budgetStatuses now'un yerel ayındaki bütçe durumları (bütçe sırasıyla).
func budgetStatuses(budgets []store.Budget, txs []store.Transaction, now time.Time, loc *time.Location) []budgetStatus {
	from := startOfMonth(now, loc)
	to := time.Date(from.Year(), from.Month()+1, 1, 0, 0, 0, 0, loc)
	out := make([]budgetStatus, 0, len(budgets))
	for _, b := range budgets {
		spent := spentIn(txs, b.Category, from, to)
		out = append(out, budgetStatus{
			category:    b.Category,
			limit:       b.Limit,
			spent:       spent,
			remaining:   toDecimal(new(big.Rat).Sub(rat(b.Limit), rat(spent)), max(scale(b.Limit), scale(spent), 2)),
			state:       classify(spent, b.Limit, b.IsFixed),
			isFixed:     b.IsFixed,
			usedPercent: usedPercent(spent, b.Limit),
		})
	}
	return out
}

// usedPercent part / whole × 100, yarım yukarı yuvarlanmış tam sayı (iOS
// FinanceSnapshotBuilder.percent), 0…10000; whole ≤ 0 ise 0.
func usedPercent(part, whole decimal.Decimal) int {
	w := rat(whole)
	if w.Sign() <= 0 {
		return 0
	}
	p := new(big.Rat).Mul(rat(part), big.NewRat(100, 1))
	p.Quo(p, w)
	if p.Sign() <= 0 {
		return 0
	}
	p.Add(p, big.NewRat(1, 2))
	n := new(big.Int).Quo(p.Num(), p.Denom())
	if !n.IsInt64() || n.Int64() > 10_000 {
		return 10_000
	}
	return int(n.Int64())
}

// ---- Sıradaki ödemeler ----

// Ödeme türleri ve tutarın ne olduğu.
const (
	dueCard      = "creditCard"
	dueLoan      = "loan"
	dueRecurring = "recurring"

	amountMinimum     = "minimum"     // kart asgari ödemesi
	amountNext        = "next"        // sıradaki ödeme tutarı
	amountInstallment = "installment" // kredi taksiti
	amountBalance     = "balance"     // tutar bilinmiyorsa kalan borç
	amountRecurring   = "recurring"   // tekrarlayan kaydın tutarı
)

// due kart, kredi ya da tekrarlayan giderin sıradaki ödemesi.
type due struct {
	kind           string
	id             string
	title          string
	day            time.Time // son gün, yerel 00:00
	amount         decimal.Decimal
	amountKind     string
	currency       string
	frequency      string // tekrarlayanda
	isSubscription bool
}

// debtDues kart son ödemeleri ve kredi taksitleri: arşivlenmemiş, borcu
// sıfırdan büyük, sıradaki ödeme tarihi dolu kart ve krediler. Tutar kartta
// asgari (yoksa sıradaki ödeme, o da yoksa borç), kredide taksittir.
func debtDues(accounts []store.Account, loc *time.Location) []due {
	var out []due
	for _, a := range accounts {
		if a.IsArchived || (a.Kind != dueCard && a.Kind != dueLoan) || a.NextPaymentDate == nil || rat(a.Balance).Sign() <= 0 {
			continue
		}
		d := due{kind: a.Kind, id: a.ID, title: a.Name, day: startOfDay(*a.NextPaymentDate, loc), currency: a.Currency,
			amount: a.Balance, amountKind: amountBalance}
		switch {
		case a.Kind == dueCard && a.MinimumPayment != nil:
			d.amount, d.amountKind = *a.MinimumPayment, amountMinimum
		case a.Kind == dueCard && a.NextPaymentAmount != nil:
			d.amount, d.amountKind = *a.NextPaymentAmount, amountNext
		case a.Kind == dueLoan && a.NextPaymentAmount != nil:
			d.amount, d.amountKind = *a.NextPaymentAmount, amountInstallment
		case a.Kind == dueLoan && a.MinimumPayment != nil:
			d.amount, d.amountKind = *a.MinimumPayment, amountInstallment
		}
		out = append(out, d)
	}
	return out
}

// recurringDues duraklatılmamış tekrarlayan giderler (gelir hariç). Para
// birimi bağlı hesabınkidir, hesap yoksa TRY.
func recurringDues(recurring []store.RecurringPayment, accounts []store.Account, loc *time.Location) []due {
	currency := map[string]string{}
	for _, a := range accounts {
		currency[a.ID] = a.Currency
	}
	var out []due
	for _, r := range recurring {
		if r.IsPaused || r.IsIncome {
			continue
		}
		cur := "TRY"
		if r.AccountID != nil && currency[*r.AccountID] != "" {
			cur = currency[*r.AccountID]
		}
		out = append(out, due{kind: dueRecurring, id: r.ID, title: r.Title, day: startOfDay(r.NextDate, loc),
			amount: r.Amount, amountKind: amountRecurring, currency: cur, frequency: r.Frequency, isSubscription: r.IsSubscription})
	}
	return out
}

// ---- Haftalık harcama ----

// spending bir aralığın gider özeti; top en çok harcanan kategori.
type spending struct {
	total     decimal.Decimal
	top       string
	topAmount decimal.Decimal
}

// categoryOrder eşitlikte sıra (iOS Category.allCases).
var categoryOrder = []string{"market", "food", "transport", "home", "bills", "health", "shopping", "entertainment", "education", "other", "income"}

func categoryIndex(key string) int {
	for i, k := range categoryOrder {
		if k == key {
			return i
		}
	}
	return len(categoryOrder)
}

// weekSpending at'ın haftasının (Pazartesi 00:00 – sonraki Pazartesi, yerel)
// giderleri: türü expense ve kategorisi income olmayan hareketler (iOS kuralı).
func weekSpending(txs []store.Transaction, at time.Time, loc *time.Location) spending {
	from := startOfWeek(at, loc)
	to := addDays(from, 7, loc)
	total := newSum()
	byCat := map[string]*sum{}
	for _, t := range txs {
		if t.Kind != "expense" || t.Category == "income" || t.Date.Before(from) || !t.Date.Before(to) {
			continue
		}
		total.add(t.Amount)
		if byCat[t.Category] == nil {
			byCat[t.Category] = newSum()
		}
		byCat[t.Category].add(t.Amount)
	}
	out := spending{total: total.value()}
	keys := make([]string, 0, len(byCat))
	for k, s := range byCat {
		if s.r.Sign() > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if c := byCat[keys[i]].r.Cmp(byCat[keys[j]].r); c != 0 {
			return c > 0
		}
		if a, b := categoryIndex(keys[i]), categoryIndex(keys[j]); a != b {
			return a < b
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 0 {
		out.top, out.topAmount = keys[0], byCat[keys[0]].value()
	}
	return out
}
