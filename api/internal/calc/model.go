package calc

import (
	"sort"
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Hareket türleri (iOS TransactionKind).
const (
	KindExpense  = "expense"
	KindIncome   = "income"
	KindTransfer = "transfer"
)

// Hesap türleri (iOS AccountKind).
const (
	AccountBank       = "bank"
	AccountCash       = "cash"
	AccountInvestment = "investment"
	AccountCreditCard = "creditCard"
	AccountLoan       = "loan"
	AccountPerson     = "person"
)

// Kategoriler (iOS Category).
const (
	CategoryMarket        = "market"
	CategoryFood          = "food"
	CategoryTransport     = "transport"
	CategoryHome          = "home"
	CategoryBills         = "bills"
	CategoryHealth        = "health"
	CategoryShopping      = "shopping"
	CategoryEntertainment = "entertainment"
	CategoryEducation     = "education"
	CategoryOther         = "other"
	CategoryIncome        = "income"
)

// Tekrar sıklıkları (iOS RecurrenceFrequency). Adımlar RecurringStep'tedir.
const (
	FrequencyWeekly = "weekly"
	// FrequencyBiweekly iki haftada bir (yılda 26): ABD'de maaşların en yaygın sıklığı.
	FrequencyBiweekly = "biweekly"
	// FrequencySemimonthly ayda iki kez (yılda 24): ayın D ve D + 15. günü (SemimonthlyDays).
	FrequencySemimonthly = "semimonthly"
	FrequencyMonthly     = "monthly"
	FrequencyYearly      = "yearly"
)

// KnownFrequency sıklık uygulamanın desteklediklerinden mi.
func KnownFrequency(frequency string) bool {
	switch frequency {
	case FrequencyWeekly, FrequencyBiweekly, FrequencySemimonthly, FrequencyMonthly, FrequencyYearly:
		return true
	}
	return false
}

// ExpenseCategories gider kategorileri, uygulamadaki sırasıyla (Category.expenseCases).
func ExpenseCategories() []string {
	return []string{CategoryMarket, CategoryFood, CategoryTransport, CategoryHome, CategoryBills,
		CategoryHealth, CategoryShopping, CategoryEntertainment, CategoryEducation, CategoryOther}
}

// Categories bütün kategoriler, uygulamadaki sırasıyla (Category.allCases; gelir en sonda).
func Categories() []string { return append(ExpenseCategories(), CategoryIncome) }

// CategoryTitle kategorinin Türkçe adı (Category.title); bilinmeyen anahtar aynen döner.
func CategoryTitle(category string) string {
	switch category {
	case CategoryMarket:
		return "Market"
	case CategoryFood:
		return "Yeme-içme"
	case CategoryTransport:
		return "Ulaşım"
	case CategoryHome:
		return "Ev ve kira"
	case CategoryBills:
		return "Faturalar"
	case CategoryHealth:
		return "Sağlık"
	case CategoryShopping:
		return "Alışveriş"
	case CategoryEntertainment:
		return "Eğlence"
	case CategoryEducation:
		return "Eğitim"
	case CategoryOther:
		return "Diğer"
	case CategoryIncome:
		return "Gelir"
	}
	return category
}

// IsLiability hesap türü borç mu (kart, kredi, kişiye borç; AccountKind.isLiability).
func IsLiability(kind string) bool {
	return kind == AccountCreditCard || kind == AccountLoan || kind == AccountPerson
}

// sameID kimlikleri harf büyüklüğüne bakmadan karşılaştırır (UUID değer eşitliği).
func sameID(a, b string) bool { return strings.EqualFold(a, b) }

func idEq(p *string, id string) bool { return p != nil && sameID(*p, id) }

// SignedAmount hareketin net değere etkisi: gelir +, gider −, transfer 0
// (Transaction.signedAmount). Tutar hareketin kendi para birimindedir.
func SignedAmount(tx store.Transaction) decimal.Decimal { return wire(signed(num(tx.Amount), tx.Kind)) }

func signed(amount *apd.Decimal, kind string) *apd.Decimal {
	switch kind {
	case KindIncome:
		return amount
	case KindExpense:
		return neg(amount)
	}
	return zero()
}

// MissingRates kuru bilinmediği için toplama girmeyen para birimleridir (sıralı, tekil).
type MissingRates []string

func (m *MissingRates) add(currency string) {
	for _, c := range *m {
		if c == currency {
			return
		}
	}
	*m = append(*m, currency)
	sort.Strings(*m)
}

func (m *MissingRates) merge(other MissingRates) {
	for _, c := range other {
		m.add(c)
	}
}
