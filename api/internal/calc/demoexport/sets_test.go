package demoexport

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/decimal"
)

// ABD ve Kanada setlerinin hikâyesi (spec/README.md): sağlıklı, orta gelirli bir
// hane; tek sorun olarak bir bütçe sınırına yakın (yeme-içme, uyarı) ve bir kart
// kapatılıyor (0A…05: başlangıç borcu bugünkünden büyük, bu ay ödeme var).
// Görünüm setin saat diliminde ve para birimindedir; toplamlar kayıtlarla tutarlı.

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// at iç içe nesne ve dizide yol: anahtar (string) ya da sıra (int).
func at(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			l, _ := v.([]any)
			if k < 0 || k >= len(l) {
				return nil
			}
			v = l[k]
		}
	}
	return v
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func dec(v any) decimal.Decimal { return decimal.Decimal(str(v)) }

func TestMarketViews(t *testing.T) {
	for _, set := range Sets() {
		if set.Market == "tr" {
			continue
		}
		t.Run(set.Market, func(t *testing.T) {
			var data, out map[string]any
			readJSON(t, specPath(set.Data), &data)
			if err := json.Unmarshal(build(t, set), &out); err != nil {
				t.Fatal(err)
			}
			fv := at(out, "financeView")
			currency, zone := str(at(data, "profile", "baseCurrency")), str(at(data, "timeZone"))
			check := func(what string, ok bool, got ...any) {
				t.Helper()
				if !ok {
					t.Errorf("%s: %v", what, got)
				}
			}

			// Takvim ve para birimi.
			check("saat dilimi", str(at(fv, "timeZone")) == zone && str(at(fv, "profile", "timeZone")) == zone, at(fv, "timeZone"))
			check("gün", str(at(fv, "today")) == "2026-09-26" && str(at(fv, "currentMonth")) == "2026-09" &&
				at(fv, "daysLeftInMonth") == 4.0, at(fv, "today"), at(fv, "daysLeftInMonth"))
			check("taban", str(at(fv, "profile", "baseCurrency")) == currency && currency != "TRY", currency)
			var assets, liabilities, income, expense []decimal.Decimal
			for _, a := range at(fv, "accounts").([]any) {
				check("hesap para birimi", str(at(a, "currency")) == currency, at(a, "name"), at(a, "currency"))
				if calc.IsLiability(str(at(a, "kind"))) {
					liabilities = append(liabilities, dec(at(a, "balance")))
				} else {
					assets = append(assets, dec(at(a, "balance")))
				}
			}
			for _, tx := range at(fv, "transactions").([]any) {
				check("hareket para birimi", str(at(tx, "currency")) == currency && at(tx, "approxTRY") == nil, at(tx, "title"))
				switch at(tx, "kind") {
				case "income":
					income = append(income, dec(at(tx, "amount")))
				case "expense":
					expense = append(expense, dec(at(tx, "amount")))
				}
			}

			// Toplamlar kayıtlarla tutarlı; bu ayki değişim Ağustos kaydına göre.
			nw := at(fv, "dashboard", "netWorth")
			check("varlık", calc.Cmp(dec(at(nw, "assets")), calc.Sum(assets...)) == 0, at(nw, "assets"))
			check("borç", calc.Cmp(dec(at(nw, "liabilities")), calc.Sum(liabilities...)) == 0, at(nw, "liabilities"))
			check("net değer", calc.Cmp(dec(at(nw, "value")), calc.Sub(calc.Sum(assets...), calc.Sum(liabilities...))) == 0, at(nw, "value"))
			history := at(data, "history").([]any)
			august := history[len(history)-1]
			check("bu ay değişim", calc.Cmp(dec(at(nw, "changeThisMonth")), calc.Sub(dec(at(nw, "value")), dec(at(august, "netWorth")))) == 0 &&
				calc.Sign(dec(at(nw, "changeThisMonth"))) > 0, at(nw, "changeThisMonth"))
			month := at(fv, "dashboard", "month")
			check("gelir", calc.Cmp(dec(at(month, "income")), calc.Sum(income...)) == 0, at(month, "income"))
			check("gider", calc.Cmp(dec(at(month, "expense")), calc.Sum(expense...)) == 0, at(month, "expense"))
			check("gider geçen aydan az", at(month, "expenseChange").(float64) < 0, at(month, "expenseChange"))
			check("geçmiş", len(at(fv, "history").([]any)) == len(history), len(at(fv, "history").([]any)))
			for i, h := range at(fv, "history").([]any) {
				want := history[i]
				check("geçmiş ayı", calc.Cmp(dec(at(h, "income")), dec(at(want, "income"))) == 0 &&
					calc.Cmp(dec(at(h, "expense")), dec(at(want, "expense"))) == 0 &&
					calc.Cmp(dec(at(h, "netWorth")), dec(at(want, "netWorth"))) == 0, at(h, "month"))
			}

			// Bütçe: tek uyarı yeme-içmede, aşım yok, toplam normal.
			budget := at(fv, "dashboard", "budget")
			var warnings []string
			for _, l := range at(budget, "lines").([]any) {
				switch at(l, "state") {
				case "warning":
					warnings = append(warnings, str(at(l, "category")))
				case "over":
					t.Errorf("aşılan bütçe: %v", at(l, "category"))
				}
			}
			check("bütçe uyarısı", len(warnings) == 1 && warnings[0] == calc.CategoryFood, warnings)
			check("bütçe toplamı", at(budget, "state") == "normal" && at(budget, "suggestion") == nil, at(budget, "state"))

			// Borç: 0A…05 kapatılıyor, plan uygulanabilir ve kayıtlı bütçeyle.
			var card any
			for _, a := range at(fv, "accounts").([]any) {
				if at(a, "id") == paymentDebtID {
					card = a
				}
			}
			check("kapatılan kart", at(card, "kind") == calc.AccountCreditCard &&
				calc.Cmp(dec(at(card, "originalBalance")), dec(at(card, "balance"))) > 0, at(card, "name"))
			paid := false
			for _, tx := range at(fv, "transactions").([]any) {
				paid = paid || (at(tx, "kind") == calc.KindTransfer && at(tx, "toAccountID") == paymentDebtID)
			}
			check("kart ödemesi", paid)
			plan := at(fv, "debts", "plan")
			check("plan", at(plan, "isFeasible") == true && calc.Cmp(dec(at(plan, "monthlyBudget")), dec(at(data, "profile", "debtMonthlyBudget"))) == 0,
				at(plan, "isFeasible"), at(plan, "monthlyBudget"))
			months, interest := at(plan, "months").(float64), dec(at(plan, "totalInterest"))
			for i, p := range at(out, "previews", "debtPlan").([]any) {
				r := at(p, "result")
				extra := dec(at(p, "extraMonthly"))
				check("fazla ödeme", str(at(p, "extraMonthly")) == set.DebtExtras[i] &&
					calc.Cmp(dec(at(r, "monthlyBudget")), calc.Add(dec(at(plan, "monthlyBudget")), extra)) == 0 &&
					at(r, "isFeasible") == true && at(r, "months").(float64) < months && calc.Cmp(dec(at(r, "totalInterest")), interest) < 0,
					at(p, "extraMonthly"), at(r, "months"), at(r, "totalInterest"))
				months, interest = at(r, "months").(float64), dec(at(r, "totalInterest"))
			}

			// Önizlemeler: ödeme kartı kapatır ve bakiye yeter; hareket formu setin para biriminde.
			payment := at(out, "previews", "payment", 0, "result")
			check("ödeme önizlemesi", at(payment, "closesDebt") == true && at(payment, "insufficientFunds") == false, payment)
			tp := at(out, "previews", "transaction", 0)
			check("hareket önizlemesi", str(at(tp, "input", "currency")) == currency && at(tp, "result", "approxTRY") == nil &&
				at(tp, "result", "fxRate") == nil, tp)
		})
	}
}

// TestDemoFixedSets setlerin sabit serileri (calc.DemoFixedFor) veri dosyasıyla
// tutarlı: geçmiş aynı, Ağustos kategori harcamaları ve birikimli serinin son
// günü Ağustos gideri, seri azalmaz, önceki fiyatı olan tekrarlayan ödeme var.
func TestDemoFixedSets(t *testing.T) {
	for _, set := range Sets() {
		t.Run(set.Market, func(t *testing.T) {
			var data map[string]any
			readJSON(t, specPath(set.Data), &data)
			loc, err := time.LoadLocation(str(at(data, "timeZone")))
			if err != nil {
				t.Fatal(err)
			}
			clk := calc.NewClock(Now(loc), loc)
			f := calc.DemoFixedFor(set.Market, clk)
			history := at(data, "history").([]any)
			if f == nil || len(f.History) != len(history) {
				t.Fatalf("geçmiş %v", f)
			}
			for i, h := range history {
				month, err := time.Parse(time.RFC3339, str(at(h, "month")))
				if err != nil {
					t.Fatal(err)
				}
				got := f.History[i]
				if got.Key != clk.MonthKey(month) || calc.Cmp(got.Income, dec(at(h, "income"))) != 0 ||
					calc.Cmp(got.Expense, dec(at(h, "expense"))) != 0 || calc.Cmp(got.NetWorth, dec(at(h, "netWorth"))) != 0 {
					t.Errorf("geçmiş %d: %+v, veri %v", i, got, h)
				}
			}
			august := f.History[len(f.History)-1].Expense
			var parts []decimal.Decimal
			for _, c := range f.LastMonthByCategory {
				parts = append(parts, c.Amount)
			}
			if calc.Cmp(calc.Sum(parts...), august) != 0 {
				t.Errorf("Ağustos kategorileri %s, gider %s", calc.Sum(parts...), august)
			}
			cum := f.LastMonthCumulative
			if len(cum) != 31 || calc.Cmp(cum[len(cum)-1], august) != 0 {
				t.Fatalf("birikimli seri %d gün, son %v", len(cum), cum[len(cum)-1])
			}
			for i := 1; i < len(cum); i++ {
				if calc.Cmp(cum[i], cum[i-1]) < 0 {
					t.Errorf("birikimli seri %d. günde azalıyor", i+1)
				}
			}
			titles := map[string]bool{}
			for _, r := range at(data, "recurring").([]any) {
				titles[calc.RecurringKey(str(at(r, "title")))] = true
			}
			for key := range f.RecurringPreviousAmounts {
				if !titles[key] {
					t.Errorf("önceki fiyat %q için tekrarlayan ödeme yok", key)
				}
			}
		})
	}
}

// TestMarketMinimumPayments ABD ve Kanada kartlarında asgari ödeme oranı yazılmaz;
// setteki asgari tutar ülkenin kuralıdır (ABD en az 35 $ ya da %1 + faiz, Kanada
// en az 10 $ ya da %3). TR kartları oranı yazar (%20).
func TestMarketMinimumPayments(t *testing.T) {
	for _, set := range Sets() {
		var out map[string]any
		if err := json.Unmarshal(build(t, set), &out); err != nil {
			t.Fatal(err)
		}
		market := calc.MarketFor(set.Market)
		cards := 0
		for _, a := range at(out, "financeView", "accounts").([]any) {
			if at(a, "kind") != calc.AccountCreditCard {
				continue
			}
			cards++
			if set.Market == "tr" {
				if str(at(a, "minimumPaymentPercent")) != "20.00" {
					t.Errorf("tr %s: oran %v", at(a, "name"), at(a, "minimumPaymentPercent"))
				}
				continue
			}
			ptr := func(v any) *decimal.Decimal {
				if v == nil {
					return nil
				}
				d := dec(v)
				return &d
			}
			want := market.Minimum.Amount(dec(at(a, "balance")), ptr(at(a, "monthlyInterestPercent")), ptr(at(a, "cardLimit")), str(at(a, "currency")))
			if at(a, "minimumPaymentPercent") != nil || calc.Cmp(dec(at(a, "minimumPayment")), want) != 0 {
				t.Errorf("%s %s: asgari %v (oran %v), kural %s", set.Market, at(a, "name"), at(a, "minimumPayment"),
					at(a, "minimumPaymentPercent"), want)
			}
		}
		if cards == 0 {
			t.Errorf("%s: kart yok", set.Market)
		}
	}
}

// TestMarketRatesAreMonthlyAPR ABD ve Kanada setlerinde faiz yıllık oranla (APR)
// yazılır; görünümde aylık oran APR ÷ 12'dir (4 ondalık), yıllık oran aynen döner
// ve form yıllık sorar (marketRules.interestBasis annual). TR aylıktır.
func TestMarketRatesAreMonthlyAPR(t *testing.T) {
	aprs := map[string]map[string]string{
		"us": {"Amex Gold": "25.44", "Quicksilver": "27.24", "Car loan": "6.84", "Student loan": "4.53"},
		"ca": {"Dividend Visa": "20.99", "Car loan": "6.99"},
	}
	for market, want := range aprs {
		set := setFor(t, market)
		var data, out map[string]any
		readJSON(t, specPath(set.Data), &data)
		if err := json.Unmarshal(build(t, set), &out); err != nil {
			t.Fatal(err)
		}
		fv := at(out, "financeView")
		if at(fv, "marketRules", "interestBasis") != "annual" {
			t.Errorf("%s: faiz tabanı %v", market, at(fv, "marketRules"))
		}
		viewAccounts := map[string]any{}
		for _, a := range at(fv, "accounts").([]any) {
			viewAccounts[str(at(a, "id"))] = a
		}
		for _, a := range at(data, "accounts").([]any) {
			apr, ok := want[str(at(a, "name"))]
			if !ok {
				continue
			}
			v, _ := strconv.ParseFloat(apr, 64)
			monthly := calc.Round(decimal.Decimal(fmt.Sprintf("%.10f", v/12)), 4)
			shown := viewAccounts[str(at(a, "id"))]
			if str(at(a, "annualInterestPercent")) != apr || at(a, "monthlyInterestPercent") != nil {
				t.Errorf("%s %s: veride yalnızca APR %s olmalı: %v %v", market, at(a, "name"), apr,
					at(a, "annualInterestPercent"), at(a, "monthlyInterestPercent"))
			}
			if calc.Cmp(monthly, dec(at(shown, "monthlyInterestPercent"))) != 0 || str(at(shown, "annualInterestPercent")) != apr {
				t.Errorf("%s %s: görünümde aylık %v yıllık %v, APR %s ÷ 12 = %s", market, at(a, "name"),
					at(shown, "monthlyInterestPercent"), at(shown, "annualInterestPercent"), apr, monthly)
			}
			delete(want, str(at(a, "name")))
		}
		if len(want) > 0 {
			t.Errorf("%s: hesap yok %v", market, want)
		}
	}
	var out map[string]any
	if err := json.Unmarshal(build(t, setFor(t, "tr")), &out); err != nil {
		t.Fatal(err)
	}
	if at(out, "financeView", "marketRules", "interestBasis") != "monthly" {
		t.Errorf("TR faiz tabanı %v", at(out, "financeView", "marketRules"))
	}
	for _, a := range at(out, "financeView", "accounts").([]any) {
		if at(a, "annualInterestPercent") != nil {
			t.Errorf("TR %s: yıllık oran gösterilmez: %v", at(a, "name"), at(a, "annualInterestPercent"))
		}
	}
}
