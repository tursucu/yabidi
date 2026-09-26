package calc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/decimal"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Testlerin ortak yardımcıları: spec/ fikstürleri (depo kökü) ve Swift'ten
// üretilmiş altın değerler (testdata/swift-golden.json).

// refNow örnek verinin günü: 26 Eylül 2026 Cumartesi, İstanbul (spec referenceDay).
var refNow = time.Date(2026, 9, 26, 12, 0, 0, 0, Istanbul())

func refClock() Clock { return NewClock(refNow, Istanbul()) }

func specPath(name string) string { return filepath.Join("..", "..", "..", "spec", name) }

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// swiftGolden testdata/swift-golden.json; testdata/swiftgolden/main.swift ile
// iOS model dosyalarından üretilir.
type swiftGolden struct {
	Demo                    map[string]json.RawMessage `json:"demo"`
	Live                    map[string]json.RawMessage `json:"live"`
	LiveInput               json.RawMessage            `json:"liveInput"`
	LiveSnapshotsAfterSync  []map[string]string        `json:"liveSnapshotsAfterSync"`
	Mutations               []json.RawMessage          `json:"mutations"`
	GoalOps                 []map[string]any           `json:"goalOps"`
	DefaultBudgets          []budgetCase               `json:"defaultBudgets"`
	RescaleBudgets          []budgetCase               `json:"rescaleBudgets"`
	MinimumPayment          []map[string]string        `json:"minimumPayment"`
	RecurringTotal          string                     `json:"recurringTotal"`
	GoalCases               []goalCase                 `json:"goalCases"`
	MockLastMonthCumulative []string                   `json:"mockLastMonthCumulative"`
	Calendar                []calendarCase             `json:"calendar"`
	AddMonths               []addMonthsCase            `json:"addMonths"`
	Axis                    []map[string]string        `json:"axis"`
}

type budgetCase struct {
	Total  json.RawMessage `json:"total"`
	Input  string          `json:"input"`
	Result []struct {
		Category string `json:"category"`
		Limit    string `json:"limit"`
	} `json:"budgets"`
}

type goalCase struct {
	Deadline      string  `json:"deadline"`
	Target        string  `json:"target"`
	Saved         string  `json:"saved"`
	MonthlyNeeded *string `json:"monthlyNeeded"`
	Progress      string  `json:"progress"`
	IsCompleted   bool    `json:"isCompleted"`
}

type calendarCase struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Months int    `json:"months"`
	Days   int    `json:"days"`
}

type addMonthsCase struct {
	From     string `json:"from"`
	N        int    `json:"n"`
	Expected string `json:"expected"`
}

func loadGolden(t *testing.T) swiftGolden {
	t.Helper()
	var g swiftGolden
	readJSON(t, filepath.Join("testdata", "swift-golden.json"), &g)
	return g
}

func field[T any](t *testing.T, m map[string]json.RawMessage, key string) T {
	t.Helper()
	var v T
	raw, ok := m[key]
	if !ok {
		t.Fatalf("altın değerde %q yok", key)
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	return v
}

func isoTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatalf("tarih %q: %v", s, err)
	}
	return v
}

func isoPtr(t *testing.T, s *string) *time.Time {
	if s == nil {
		return nil
	}
	v := isoTime(t, *s)
	return &v
}

func decPtr(s *string) *decimal.Decimal {
	if s == nil {
		return nil
	}
	d := decimal.Decimal(*s)
	return &d
}

// iOS modellerinin Codable biçimi (spec/mock-data.json, FinanceState).
type jsonState struct {
	Profile *struct {
		UserName          string `json:"userName"`
		Onboarded         bool   `json:"onboarded"`
		DebtStrategy      string `json:"debtStrategy"`
		DebtMonthlyBudget string `json:"debtMonthlyBudget"`
		AIMessagesUsed    int    `json:"aiMessagesUsed"`
		AmountsHidden     bool   `json:"amountsHidden"`
		NetWorthSnapshots []struct {
			Month string `json:"month"`
			Value string `json:"value"`
		} `json:"netWorthSnapshots"`
	} `json:"profile"`
	Accounts []struct {
		ID                     string   `json:"id"`
		Name                   string   `json:"name"`
		Institution            string   `json:"institution"`
		LastFour               *string  `json:"lastFour"`
		Kind                   string   `json:"kind"`
		Balance                string   `json:"balance"`
		Currency               string   `json:"currency"`
		Note                   *string  `json:"note"`
		MonthChangePercent     *float64 `json:"monthChangePercent"`
		ConnectionBroken       bool     `json:"connectionBroken"`
		IsManual               bool     `json:"isManual"`
		IsArchived             bool     `json:"isArchived"`
		CardLimit              *string  `json:"cardLimit"`
		StatementDay           *int     `json:"statementDay"`
		MonthlyInterestPercent *string  `json:"monthlyInterestPercent"`
		MinimumPayment         *string  `json:"minimumPayment"`
		MinimumPaymentPercent  *string  `json:"minimumPaymentPercent"`
		NextPaymentAmount      *string  `json:"nextPaymentAmount"`
		NextPaymentDate        *string  `json:"nextPaymentDate"`
		OriginalBalance        *string  `json:"originalBalance"`
		InstallmentsPaid       *int     `json:"installmentsPaid"`
		InstallmentsTotal      *int     `json:"installmentsTotal"`
	} `json:"accounts"`
	Transactions []struct {
		ID                 string  `json:"id"`
		Title              string  `json:"title"`
		Amount             string  `json:"amount"`
		Kind               string  `json:"kind"`
		Category           string  `json:"category"`
		AccountID          *string `json:"accountID"`
		ToAccountID        *string `json:"toAccountID"`
		Date               string  `json:"date"`
		Note               *string `json:"note"`
		Source             string  `json:"source"`
		IsRecurring        bool    `json:"isRecurring"`
		InstallmentCurrent *int    `json:"installmentCurrent"`
		InstallmentTotal   *int    `json:"installmentTotal"`
		NeedsReview        bool    `json:"needsReview"`
		ReceiptMatched     bool    `json:"receiptMatched"`
		Currency           string  `json:"currency"`
		ApproxTRY          *string `json:"approxTRY"`
	} `json:"transactions"`
	Budgets []struct {
		ID       string `json:"id"`
		Category string `json:"category"`
		Limit    string `json:"limit"`
		IsFixed  bool   `json:"isFixed"`
	} `json:"budgets"`
	Goals []struct {
		ID             string  `json:"id"`
		Name           string  `json:"name"`
		Symbol         string  `json:"symbol"`
		Target         string  `json:"target"`
		Saved          string  `json:"saved"`
		Deadline       *string `json:"deadline"`
		SavedThisMonth string  `json:"savedThisMonth"`
		CompletedAt    *string `json:"completedAt"`
		AccountID      *string `json:"accountID"`
	} `json:"goals"`
	Recurring []struct {
		ID             string  `json:"id"`
		Title          string  `json:"title"`
		Amount         string  `json:"amount"`
		Category       string  `json:"category"`
		AccountID      *string `json:"accountID"`
		Frequency      string  `json:"frequency"`
		NextDate       string  `json:"nextDate"`
		IsSubscription bool    `json:"isSubscription"`
		IsIncome       bool    `json:"isIncome"`
		IsPaused       bool    `json:"isPaused"`
	} `json:"recurring"`
	Notifications []struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Date   string `json:"date"`
		Kind   string `json:"kind"`
		IsRead bool   `json:"isRead"`
		Tone   string `json:"tone"`
	} `json:"notifications"`
	History []struct {
		Month    string `json:"month"`
		Income   string `json:"income"`
		Expense  string `json:"expense"`
		NetWorth string `json:"netWorth"`
	} `json:"history"`
}

// toState iOS JSON'unu depo modellerine çevirir. Profil yoksa örnek modun
// profili kullanılır (AppStore(mode: .demo): çığ, aylık 7.500 ₺).
func (j jsonState) toState(t *testing.T) store.FinanceState {
	t.Helper()
	st := store.FinanceState{Profile: store.FinanceProfile{
		UserName: "Ayşe", Onboarded: true, DebtStrategy: "avalanche", DebtMonthlyBudget: "7500.00", AIMessagesUsed: 7,
		NetWorthSnapshots: []store.NetWorthSnapshot{},
	}}
	if p := j.Profile; p != nil {
		st.Profile = store.FinanceProfile{
			UserName: p.UserName, Onboarded: p.Onboarded, DebtStrategy: p.DebtStrategy,
			DebtMonthlyBudget: decimal.Decimal(p.DebtMonthlyBudget), AIMessagesUsed: p.AIMessagesUsed,
			AmountsHidden: p.AmountsHidden, NetWorthSnapshots: []store.NetWorthSnapshot{},
		}
		for _, s := range p.NetWorthSnapshots {
			st.Profile.NetWorthSnapshots = append(st.Profile.NetWorthSnapshots, store.NetWorthSnapshot{Month: s.Month, Value: decimal.Decimal(s.Value)})
		}
	}
	for _, a := range j.Accounts {
		st.Accounts = append(st.Accounts, store.Account{
			ID: a.ID, Name: a.Name, Institution: a.Institution, LastFour: a.LastFour, Kind: a.Kind,
			Balance: decimal.Decimal(a.Balance), Currency: a.Currency, Note: a.Note, MonthChangePercent: a.MonthChangePercent,
			ConnectionBroken: a.ConnectionBroken, IsManual: a.IsManual, IsArchived: a.IsArchived,
			CardLimit: decPtr(a.CardLimit), StatementDay: a.StatementDay,
			MonthlyInterestPercent: decPtr(a.MonthlyInterestPercent), MinimumPayment: decPtr(a.MinimumPayment),
			MinimumPaymentPercent: decPtr(a.MinimumPaymentPercent), NextPaymentAmount: decPtr(a.NextPaymentAmount),
			NextPaymentDate: isoPtr(t, a.NextPaymentDate), OriginalBalance: decPtr(a.OriginalBalance),
			InstallmentsPaid: a.InstallmentsPaid, InstallmentsTotal: a.InstallmentsTotal,
		})
	}
	for _, x := range j.Transactions {
		st.Transactions = append(st.Transactions, store.Transaction{
			ID: x.ID, Title: x.Title, Amount: decimal.Decimal(x.Amount), Kind: x.Kind, Category: x.Category,
			AccountID: x.AccountID, ToAccountID: x.ToAccountID, Date: isoTime(t, x.Date), Note: x.Note, Source: x.Source,
			IsRecurring: x.IsRecurring, InstallmentCurrent: x.InstallmentCurrent, InstallmentTotal: x.InstallmentTotal,
			NeedsReview: x.NeedsReview, ReceiptMatched: x.ReceiptMatched, Currency: x.Currency, ApproxTRY: decPtr(x.ApproxTRY),
		})
	}
	for _, b := range j.Budgets {
		st.Budgets = append(st.Budgets, store.Budget{ID: b.ID, Category: b.Category, Limit: decimal.Decimal(b.Limit), IsFixed: b.IsFixed})
	}
	for _, g := range j.Goals {
		st.Goals = append(st.Goals, store.Goal{
			ID: g.ID, Name: g.Name, Symbol: g.Symbol, Target: decimal.Decimal(g.Target), Saved: decimal.Decimal(g.Saved),
			Deadline: isoPtr(t, g.Deadline), SavedThisMonth: decimal.Decimal(g.SavedThisMonth),
			CompletedAt: isoPtr(t, g.CompletedAt), AccountID: g.AccountID,
		})
	}
	for _, r := range j.Recurring {
		st.Recurring = append(st.Recurring, store.RecurringPayment{
			ID: r.ID, Title: r.Title, Amount: decimal.Decimal(r.Amount), Category: r.Category, AccountID: r.AccountID,
			Frequency: r.Frequency, NextDate: isoTime(t, r.NextDate), IsSubscription: r.IsSubscription,
			IsIncome: r.IsIncome, IsPaused: r.IsPaused,
		})
	}
	for _, n := range j.Notifications {
		st.Notifications = append(st.Notifications, store.Notification{
			ID: n.ID, Title: n.Title, Body: n.Body, Date: isoTime(t, n.Date), Kind: n.Kind, IsRead: n.IsRead, Tone: n.Tone,
		})
	}
	return st
}

// mockHistory mock-data.json'daki sabit geçmiş (MockData.history).
func (j jsonState) mockHistory(t *testing.T, clk Clock) []MonthSummary {
	var out []MonthSummary
	for _, h := range j.History {
		m := clk.StartOfMonth(isoTime(t, h.Month))
		out = append(out, MonthSummary{Month: m, Key: clk.MonthKey(m), Income: decimal.Decimal(h.Income),
			Expense: decimal.Decimal(h.Expense), NetWorth: decimal.Decimal(h.NetWorth)})
	}
	return out
}

func loadMock(t *testing.T) (jsonState, store.FinanceState) {
	t.Helper()
	var j jsonState
	readJSON(t, specPath("mock-data.json"), &j)
	return j, j.toState(t)
}

func eqDec(t *testing.T, what string, got decimal.Decimal, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("%s: %q, beklenen %q", what, got, want)
	}
}

func eqFloat(t *testing.T, what string, got float64, want string) {
	t.Helper()
	var w float64
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%s: %q float değil", what, want)
	}
	if got != w {
		t.Errorf("%s: %v, beklenen %v", what, got, w)
	}
}
