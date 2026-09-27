package seed

import (
	"encoding/json"
	"fmt"
	"maps"
	"time"
)

// maxBatch bir syncFinance partisinde en çok kayıt (sunucunun sınırı 500).
const maxBatch = 500

// dateFields kayıt türüne göre kaydırılan tarih alanları (RFC 3339).
var dateFields = map[string][]string{
	"accounts":      {"nextPaymentDate"},
	"transactions":  {"date"},
	"goals":         {"deadline", "completedAt"},
	"recurring":     {"nextDate"},
	"notifications": {"date"},
}

// profileFields syncFinance'in profil girdisinden (FinanceProfileInput) yazılanlar.
// aiMessagesUsed yazılmaz (kotayı sunucu sayar); netWorthSnapshots ayrıca kurulur.
var profileFields = []string{"userName", "onboarded", "debtStrategy", "debtMonthlyBudget", "amountsHidden",
	"notifyPayments", "paymentReminderDays", "notifyBudget", "notifyWeekly", "timeZone", "baseCurrency"}

// Plan bir yüklemenin kayıtları: tarihler bugüne kaydırılmış syncFinance partileri.
type Plan struct {
	// Days tarihlerin kayması (gün), Months geçmiş ayların kayması.
	Days, Months int
	// Today veri setinin saat dilimindeki bugün (YYYY-MM-DD).
	Today string
	// Batches syncFinance değişiklikleri; ilki profili taşır.
	Batches []map[string]any
	// Profile updateProfile işlem mutasyonunun girdisi (sunucu türetmeyi burada yapar).
	Profile map[string]any
}

// Plan veri setini now'a göre kaydırır: referenceDay bugün olur.
func (d Dataset) Plan(now time.Time) (Plan, error) {
	today := now.In(d.loc)
	days := int(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC).
		Sub(time.Date(d.ref.Year(), d.ref.Month(), d.ref.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24)
	months := (today.Year()-d.ref.Year())*12 + int(today.Month()) - int(d.ref.Month())
	p := Plan{Days: days, Months: months, Today: today.Format("2006-01-02")}

	shift := func(kind string, recs []map[string]any) ([]map[string]any, error) {
		out := make([]map[string]any, len(recs))
		for i, r := range recs {
			c := maps.Clone(r)
			for _, f := range dateFields[kind] {
				s, ok := c[f].(string)
				if !ok || s == "" {
					continue
				}
				t, err := time.Parse(time.RFC3339, s)
				if err != nil {
					return nil, fmt.Errorf("%s[%d].%s: RFC 3339 değil: %q", kind, i, f, s)
				}
				c[f] = t.In(d.loc).AddDate(0, 0, days).Format(time.RFC3339)
			}
			out[i] = c
		}
		return out, nil
	}

	profile := map[string]any{}
	for _, f := range profileFields {
		if v, ok := d.Profile[f]; ok {
			profile[f] = v
		}
	}
	profile["onboarded"] = true
	profile["timeZone"] = d.TimeZone
	if _, ok := profile["userName"]; !ok && d.UserName != "" {
		profile["userName"] = d.UserName
	}
	snaps, err := d.snapshots(months, today)
	if err != nil {
		return Plan{}, err
	}
	profile["netWorthSnapshots"] = snaps

	// Sıra: hesaplar, bütçeler, hedefler, tekrarlayanlar, bildirimler, hareketler.
	type rec struct {
		list string
		v    map[string]any
	}
	var all []rec
	for _, g := range []struct {
		kind, list string
		recs       []map[string]any
	}{
		{"accounts", "upsertAccounts", d.Accounts},
		{"budgets", "upsertBudgets", d.Budgets},
		{"goals", "upsertGoals", d.Goals},
		{"recurring", "upsertRecurring", d.Recurring},
		{"notifications", "upsertNotifications", d.Notifications},
		{"transactions", "upsertTransactions", d.Transactions},
	} {
		shifted, err := shift(g.kind, g.recs)
		if err != nil {
			return Plan{}, err
		}
		for _, r := range shifted {
			all = append(all, rec{g.list, r})
		}
	}
	for start := 0; start < len(all) || start == 0; start += maxBatch {
		batch := map[string]any{}
		if start == 0 {
			batch["profile"] = profile
		}
		for _, r := range all[start:min(start+maxBatch, len(all))] {
			list, _ := batch[r.list].([]map[string]any)
			batch[r.list] = append(list, r.v)
		}
		p.Batches = append(p.Batches, batch)
		if len(all) == 0 {
			break
		}
	}

	p.Profile = map[string]any{"onboarded": true, "timeZone": d.TimeZone}
	if bc, ok := profile["baseCurrency"]; ok {
		p.Profile["baseCurrency"] = bc
	}
	return p, nil
}

// snapshots geçmiş ayların net değeri (history ya da profildeki netWorthSnapshots),
// ay kaydırılarak; bu ay ve sonrası yazılmaz (bu ayı sunucu kaydeder).
func (d Dataset) snapshots(months int, today time.Time) ([]map[string]any, error) {
	current := today.Format("2006-01")
	shiftMonth := func(y int, m time.Month) string {
		return time.Date(y, m+time.Month(months), 1, 12, 0, 0, 0, time.UTC).Format("2006-01")
	}
	out := []map[string]any{}
	add := func(month string, value any) {
		if month < current {
			out = append(out, map[string]any{"month": month, "value": decimalText(value)})
		}
	}
	if list, ok := d.Profile["netWorthSnapshots"].([]any); ok && len(list) > 0 {
		for i, item := range list {
			m, _ := item.(map[string]any)
			key, _ := m["month"].(string)
			t, err := time.Parse("2006-01", key)
			if err != nil {
				return nil, fmt.Errorf("profile.netWorthSnapshots[%d].month YYYY-MM değil: %q", i, key)
			}
			add(shiftMonth(t.Year(), t.Month()), m["value"])
		}
		return out, nil
	}
	for i, h := range d.History {
		s, _ := h["month"].(string)
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return nil, fmt.Errorf("history[%d].month RFC 3339 değil: %q", i, s)
		}
		if v, ok := h["netWorth"]; ok {
			local := t.In(d.loc)
			add(shiftMonth(local.Year(), local.Month()), v)
		}
	}
	return out, nil
}

// decimalText tutarı ondalık metne çevirir ("15200.00" ya da json.Number).
func decimalText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	default:
		return fmt.Sprint(x)
	}
}
