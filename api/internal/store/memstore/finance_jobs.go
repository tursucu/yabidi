package memstore

import (
	"context"
	"math/big"
	"slices"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Zamanlı işlerin ve sohbet kotasının hedefli yazmaları (store.Jobs). Belgeler
// BSON üzerinde güncellenir: verilmeyen alanlar (işlem katmanının tabanları,
// hedef eklemeleri) korunur; Mongo'daki koşullu $set ile aynı davranış.

// profileLocked kullanıcının saklanan profilidir (kilit tutulurken).
func profileLocked(f financeData) (store.FinanceProfilePatch, error) {
	var p store.FinanceProfilePatch
	if f.profile == nil {
		return p, nil
	}
	err := bson.Unmarshal(f.profile, &p)
	return p, err
}

// aiMessagesIn sayacın month'taki değeri: sayaç başka aya aitse 0.
func aiMessagesIn(p store.FinanceProfilePatch, month string) int {
	if p.AIMessagesUsed == nil || p.AIMessagesMonth == nil || *p.AIMessagesMonth != month {
		return 0
	}
	return *p.AIMessagesUsed
}

func (s *Store) IncrementAIMessages(_ context.Context, userID store.ID, month string, limit int, _ time.Time) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	p, err := profileLocked(f)
	if err != nil {
		return 0, false, err
	}
	used := aiMessagesIn(p, month)
	if limit <= 0 || used >= limit {
		return used, false, nil
	}
	used++
	p.AIMessagesUsed, p.AIMessagesMonth = &used, &month
	if f.profile, err = bson.Marshal(p); err != nil {
		return 0, false, err
	}
	s.finance[userID] = f
	return used, true, nil
}

func (s *Store) RefundAIMessage(_ context.Context, userID store.ID, month string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	p, err := profileLocked(f)
	if err != nil {
		return err
	}
	used := aiMessagesIn(p, month)
	if used <= 0 {
		return nil
	}
	used--
	p.AIMessagesUsed = &used
	if f.profile, err = bson.Marshal(p); err != nil {
		return err
	}
	s.finance[userID] = f
	return nil
}

func (s *Store) ResetAIMessages(_ context.Context, userID store.ID, month string, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	if f.profile == nil {
		return false, nil
	}
	p, err := profileLocked(f)
	if err != nil {
		return false, err
	}
	if p.AIMessagesUsed == nil || *p.AIMessagesUsed <= 0 || (p.AIMessagesMonth != nil && *p.AIMessagesMonth == month) {
		return false, nil
	}
	zero := 0
	p.AIMessagesUsed, p.AIMessagesMonth = &zero, &month
	if f.profile, err = bson.Marshal(p); err != nil {
		return false, err
	}
	s.finance[userID] = f
	return true, nil
}

// decimalIsZero ondalık metin sayısal olarak sıfır mı ("0", "0.00").
func decimalIsZero(d decimal.Decimal) bool {
	r, ok := new(big.Rat).SetString(string(d))
	return !ok || r.Sign() == 0
}

func (s *Store) ResetGoalsSavedThisMonth(_ context.Context, userID store.ID, month string, monthStart, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	goals := slices.Clone(f.goals)
	n := 0
	for i, d := range goals {
		var g struct {
			SavedThisMonth decimal.Decimal `bson:"savedThisMonth"`
			SavedMonth     string          `bson:"savedMonth"`
			UpdatedAt      time.Time       `bson:"updatedAt"`
		}
		if err := bson.Unmarshal(d.raw, &g); err != nil {
			return 0, err
		}
		stale := g.SavedMonth != month
		if g.SavedMonth == "" {
			stale = g.UpdatedAt.Before(monthStart)
		}
		if decimalIsZero(g.SavedThisMonth) || !stale {
			continue
		}
		raw, err := setFields(d.raw, bson.D{
			{Key: "savedThisMonth", Value: decimal.Decimal("0.00")},
			{Key: "savedMonth", Value: month},
			{Key: "updatedAt", Value: ms(now)},
		})
		if err != nil {
			return 0, err
		}
		goals[i].raw = raw
		n++
	}
	if n > 0 {
		f.goals = goals
		s.finance[userID] = f
	}
	return n, nil
}

func (s *Store) AddNetWorthSnapshot(_ context.Context, userID store.ID, snap store.NetWorthSnapshot, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	p, err := profileLocked(f)
	if err != nil {
		return false, err
	}
	var list []store.NetWorthSnapshot
	if p.NetWorthSnapshots != nil {
		list = slices.Clone(*p.NetWorthSnapshots)
	}
	for _, x := range list {
		if x.Month == snap.Month {
			return false, nil
		}
	}
	list = append(list, snap)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Month < list[j].Month })
	if len(list) > store.MaxNetWorthSnapshots {
		list = list[len(list)-store.MaxNetWorthSnapshots:]
	}
	p.NetWorthSnapshots = &list
	if f.profile, err = bson.Marshal(p); err != nil {
		return false, err
	}
	s.finance[userID] = f
	return true, nil
}

func (s *Store) RebaseRecurring(_ context.Context, userID store.ID, r store.RecurringRebase, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.finance[userID]
	id := strings.ToUpper(r.ID)
	i := slices.IndexFunc(f.recurring, func(d memDoc) bool { return d.id == id })
	if i < 0 {
		return false, nil
	}
	var cur struct {
		NextDate     time.Time  `bson:"nextDate"`
		NextDateBase *time.Time `bson:"nextDateBase"`
	}
	if err := bson.Unmarshal(f.recurring[i].raw, &cur); err != nil {
		return false, err
	}
	sameBase := (cur.NextDateBase == nil) == (r.ExpectBase == nil) &&
		(cur.NextDateBase == nil || cur.NextDateBase.Equal(ms(*r.ExpectBase)))
	if !cur.NextDate.Equal(ms(r.ExpectNextDate)) || !sameBase {
		return false, nil
	}
	reflected := make(bson.A, 0, len(r.Reflected))
	for _, x := range r.Reflected {
		reflected = append(reflected, strings.ToUpper(x))
	}
	next := ms(r.NextDate)
	raw, err := setFields(f.recurring[i].raw, bson.D{
		{Key: "nextDateBase", Value: next},
		{Key: "reflected", Value: reflected},
		{Key: "nextDate", Value: next},
		{Key: "updatedAt", Value: ms(now)},
	})
	if err != nil {
		return false, err
	}
	docs := slices.Clone(f.recurring)
	docs[i].raw = raw
	f.recurring = docs
	s.finance[userID] = f
	return true, nil
}

// setFields belgenin verilen alanlarını değiştirir ya da sona ekler; diğer
// alanlar ve sırası korunur ($set gibi).
func setFields(raw bson.Raw, fields bson.D) (bson.Raw, error) {
	var doc bson.D
	if err := bson.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	for _, field := range fields {
		if i := slices.IndexFunc(doc, func(e bson.E) bool { return e.Key == field.Key }); i >= 0 {
			doc[i].Value = field.Value
		} else {
			doc = append(doc, field)
		}
	}
	return bson.Marshal(doc)
}
