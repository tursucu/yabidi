package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Vakaların finans verisi: spec/mock-data.json her vakanın kullanıcısına
// eşitleme yoluyla yazılır; sohbet ucu bağlamı sunucuda bu veriden kurar
// (spec/fixtures/snapshot.json'daki rakamlar). Saat örnek verinin gününe
// (referenceDay 12:00, timeZone) sabitlenir.

// mockFile spec/mock-data.json; JSON alan adları depo modelleriyle aynı.
type mockFile struct {
	ReferenceDay  string                   `json:"referenceDay"`
	TimeZone      string                   `json:"timeZone"`
	UserName      string                   `json:"userName"`
	Accounts      []store.Account          `json:"accounts"`
	Transactions  []store.Transaction      `json:"transactions"`
	Budgets       []store.Budget           `json:"budgets"`
	Goals         []store.Goal             `json:"goals"`
	Recurring     []store.RecurringPayment `json:"recurring"`
	Notifications []store.Notification     `json:"notifications"`
}

// loadMock örnek veriyi okur: yazılacak kayıtlar (profil örnek modunkidir:
// çığ, aylık 7.500 ₺ borç bütçesi) ve örnek verinin anı.
func loadMock(path string) (store.FinanceChanges, time.Time, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return store.FinanceChanges{}, time.Time{}, err
	}
	var m mockFile
	if err := json.Unmarshal(raw, &m); err != nil {
		return store.FinanceChanges{}, time.Time{}, err
	}
	loc, err := time.LoadLocation(m.TimeZone)
	if err != nil {
		return store.FinanceChanges{}, time.Time{}, fmt.Errorf("timeZone: %w", err)
	}
	day, err := time.ParseInLocation("2006-01-02", m.ReferenceDay, loc)
	if err != nil {
		return store.FinanceChanges{}, time.Time{}, fmt.Errorf("referenceDay: %w", err)
	}
	onboarded, strategy, budget := true, "avalanche", decimal.Decimal("7500.00")
	return store.FinanceChanges{
		UpsertAccounts: m.Accounts, UpsertTransactions: m.Transactions, UpsertBudgets: m.Budgets,
		UpsertGoals: m.Goals, UpsertRecurring: m.Recurring, UpsertNotifications: m.Notifications,
		Profile: &store.FinanceProfilePatch{UserName: &m.UserName, Onboarded: &onboarded, DebtStrategy: &strategy,
			DebtMonthlyBudget: &budget, TimeZone: &m.TimeZone},
	}, day.Add(12 * time.Hour), nil
}
