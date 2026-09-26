package calc

import (
	"sort"
	"strconv"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// DueTone son ödeme rozetinin tonu (iOS DueTone). Arayüz kendi tonuna çevirir:
// rozet için nötr / uyarı / negatif, tarih karosu için normal / uyarı / aşım.
type DueTone string

// Rozet tonları.
const (
	DueNeutral  DueTone = "neutral"
	DueWarning  DueTone = "warning"
	DueNegative DueTone = "negative"
)

// Rozet pencereleri (DueRule).
const (
	// DebtWindow kart ve kredi son ödemesi: 30 gün ve daha yakınsa uyarı.
	DebtWindow = 30
	// SoonWindow tekrarlayan ödeme, taksit ve Özet'teki yaklaşan ödeme: 7 gün.
	SoonWindow = 7
	// UpcomingWindow Özet'teki yaklaşan ödemelerin ufku (AppStore.upcomingPayments).
	UpcomingWindow = 30
)

// DueDaysLeft bugünden date'e kalan takvim günü; geçmişse eksi (DueRule.daysLeft):
// 26 Eyl → 12 Eki = 16, dün = −1.
func DueDaysLeft(date time.Time, clk Clock) int { return clk.DaysBetween(clk.Today(), date) }

// DueToneFor rozet tonu (DueRule.tone): geçtiyse negative; bugünden window
// güne kadar (ikisi dahil) warning; daha uzaksa neutral.
func DueToneFor(daysLeft, window int) DueTone {
	if daysLeft < 0 {
		return DueNegative
	}
	if daysLeft <= window {
		return DueWarning
	}
	return DueNeutral
}

// DueText rozet metni (DueRule.text): "Gecikti", "Bugün", "Yarın", "16 gün".
func DueText(daysLeft int) string {
	switch {
	case daysLeft < 0:
		return "Gecikti"
	case daysLeft == 0:
		return "Bugün"
	case daysLeft == 1:
		return "Yarın"
	}
	return strconv.Itoa(daysLeft) + " gün"
}

// DueSymbol rozet sembolü (DueRule.symbol): geçtiyse "exclamationmark.circle.fill", değilse "calendar".
func DueSymbol(daysLeft int) string {
	if daysLeft < 0 {
		return "exclamationmark.circle.fill"
	}
	return "calendar"
}

// UpcomingPayment yaklaşan borç ödemesi (iOS UpcomingPayment): kart son
// ödemesi ya da kredi taksiti.
type UpcomingPayment struct {
	AccountID   string
	Title       string
	Institution string
	// Kind hesabın türü (creditCard, loan, person).
	Kind string
	// Amount hesabın para birimindedir (Currency).
	Amount   decimal.Decimal
	Currency string
	Date     time.Time
	// DaysLeft bugünden son güne kalan takvim günü (0…30).
	DaysLeft int
	// IsSoon 7 gün ve daha yakınsa true (UpcomingPayment.isSoon).
	IsSoon bool
	// Tone DueToneFor(DaysLeft, SoonWindow): Özet'teki tarih karosunun tonu.
	Tone DueTone
}

// UpcomingPayments 30 gün içindeki borç ödemeleri, tarihe göre (eşitse hesap
// sırasıyla; AppStore.upcomingPayments): arşivlenmemiş borç hesabı, sonraki
// ödeme tarihi ve tutarı dolu, bakiye > 0, kalan gün 0…30. Tekrarlayan
// ödemeler dahil değildir.
func UpcomingPayments(accounts []store.Account, clk Clock) []UpcomingPayment {
	var out []UpcomingPayment
	for _, a := range DebtAccounts(accounts) {
		if a.NextPaymentDate == nil || a.NextPaymentAmount == nil || num(a.Balance).Sign() <= 0 {
			continue
		}
		days := DueDaysLeft(*a.NextPaymentDate, clk)
		if days < 0 || days > UpcomingWindow {
			continue
		}
		out = append(out, UpcomingPayment{
			AccountID: a.ID, Title: a.Name, Institution: a.Institution, Kind: a.Kind,
			Amount: Canonical(*a.NextPaymentAmount), Currency: CurrencyOf(a.Currency),
			Date: *a.NextPaymentDate, DaysLeft: days, IsSoon: days <= SoonWindow,
			Tone: DueToneFor(days, SoonWindow),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}
