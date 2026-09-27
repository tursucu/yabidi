package calc

import "github.com/tursucu/yabidi/api/internal/store"

// Ücretsiz planın sınırları (kurucu kararı, 27 Eylül 2026; docs/decisions/pricing-and-subscriptions.md). Karar
// sunucudadır: GraphQL görünümü ve işlemleri (graph) ile sohbetin anlık görüntüsü ve veri araçları (chat) buradan
// okur, uygulama yalnızca gösterir. Premium'da sınır yoktur.
//
//   - Hedefler: ücretsiz planda en çok FreeActiveGoals tamamlanmamış hedef. Tamamlanan hedef sayılmaz (hedeflerin
//     arşivi yoktur). Sınır yalnızca yeni hedef açmayı durdurur: Premium'u biten kullanıcının hedefleri kalır,
//     düzenlenir, para eklenir ve silinir.
//   - Borç planı: plana en çok FreePlanDebts borç giriyorsa ücretsiz (DebtPlanInputs: arşivsiz, bakiyesi > 0 kart,
//     kredi ve kişi borcu). Daha çok borcu birlikte planlamak (yöntem, ödeme sırası, zaman çizelgesi ve grafik,
//     borçsuz olma tarihi, "ek ödersem" simülasyonları, planın aylık bütçesi) Premium'dur. Borç listesi (bakiyeler,
//     son ödeme tarihleri, asgari ödemeler, ödemeler ve hatırlatmalar) ücretsizdir.
//
// Book.FreePlan sınırları açar; sıfır değeri (false) her özelliği gösterir: Premium, örnek görünüm ve sunucunun
// kendi hesapları (hatırlatmalar, widget).

// FreeActiveGoals ücretsiz planda tamamlanmamış hedef sınırı: yeni hedef ancak bunun altındayken açılır.
const FreeActiveGoals = 1

// FreePlanDebts ücretsiz planda borç planına girebilen en çok borç.
const FreePlanDebts = 1

// ActiveGoalCount tamamlanmamış hedef sayısı (GoalIsCompleted değil).
func ActiveGoalCount(goals []store.Goal) int {
	n := 0
	for _, g := range goals {
		if !GoalIsCompleted(g) {
			n++
		}
	}
	return n
}

// GoalLimitReached ücretsiz planda yeni hedef açılamaz: tamamlanmamış hedef sayısı sınıra ulaştı.
func GoalLimitReached(goals []store.Goal) bool { return ActiveGoalCount(goals) >= FreeActiveGoals }

// DebtPlanNeedsPremium plana ücretsiz planın sınırından çok borç giriyor (birden çok borcu birlikte planlamak).
func DebtPlanNeedsPremium(debts []DebtInput) bool { return len(debts) > FreePlanDebts }

// CanAddGoal yeni hedef açılabilir mi: Premium'da her zaman, ücretsiz planda sınırın altındaysa.
func (b *Book) CanAddGoal() bool { return !b.FreePlan || !GoalLimitReached(b.State.Goals) }

// DebtPlanLocked borç planı Premium kapısında: ücretsiz planda plana birden çok borç giriyor. Kilitliyken plan
// hesaplanmaz (Debts, Overview).
func (b *Book) DebtPlanLocked() bool { return b.FreePlan && DebtPlanNeedsPremium(b.DebtInputs()) }
