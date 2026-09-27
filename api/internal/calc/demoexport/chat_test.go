package demoexport

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
)

// lookup görünümde yol: "financeView.spending[category=food].amount". Nokta
// alanları ayırır; köşeli parantez dizide seçer: [alan=değer] ilk eşleşen
// öğe, [n] sıra.
func lookup(v any, path string) (any, error) {
	for len(path) > 0 {
		end := strings.IndexAny(path, ".[")
		key := path
		if end >= 0 {
			key = path[:end]
		}
		if key != "" {
			m, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%q nesne değil", key)
			}
			if v, ok = m[key]; !ok {
				return nil, fmt.Errorf("%q yok", key)
			}
		}
		if end < 0 {
			return v, nil
		}
		path = path[end:]
		switch path[0] {
		case '.':
			path = path[1:]
		case '[':
			close := strings.IndexByte(path, ']')
			if close < 0 {
				return nil, fmt.Errorf("kapanmayan [ %q", path)
			}
			sel := path[1:close]
			path = strings.TrimPrefix(path[close+1:], ".")
			list, ok := v.([]any)
			if !ok {
				return nil, fmt.Errorf("[%s] dizi değil", sel)
			}
			if n, err := strconv.Atoi(sel); err == nil {
				if n < 0 || n >= len(list) {
					return nil, fmt.Errorf("[%d] dizinin dışında", n)
				}
				v = list[n]
				continue
			}
			field, want, ok := strings.Cut(sel, "=")
			if !ok {
				return nil, fmt.Errorf("seçici %q", sel)
			}
			v = nil
			for _, it := range list {
				if m, ok := it.(map[string]any); ok && fmt.Sprint(m[field]) == want {
					v = m
					break
				}
			}
			if v == nil {
				return nil, fmt.Errorf("[%s] eşleşen öğe yok", sel)
			}
		}
	}
	return v, nil
}

// localDay RFC 3339 zamanın saat dilimindeki günü ("2029-02-26").
func localDay(t *testing.T, ts string, loc *time.Location) string {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		t.Fatalf("zaman %q: %v", ts, err)
	}
	return v.In(loc).Format("2006-01-02")
}

// TestDemoChats örnek sohbetler (spec/demo-chat.<pazar>.json) setin görünümüyle
// tutarlı: her rakamın (facts) görünümdeki değeri ve metindeki yazımı, araç
// girdileri (propose_transactions, query_transactions, simulate_debt_extra).
func TestDemoChats(t *testing.T) {
	for _, set := range Sets() {
		t.Run(set.Market, func(t *testing.T) {
			var chat, view map[string]any
			readJSON(t, specPath("demo-chat."+set.Market+".json"), &chat)
			readJSON(t, specPath(set.View), &view)
			fv := at(view, "financeView")
			loc, err := time.LoadLocation(str(at(fv, "timeZone")))
			if err != nil {
				t.Fatal(err)
			}
			currency := str(at(fv, "profile", "baseCurrency"))
			if at(chat, "market") != set.Market || at(chat, "view") != set.View {
				t.Fatalf("sohbetin seti %v %v", at(chat, "market"), at(chat, "view"))
			}
			turns, _ := at(chat, "turns").([]any)
			if len(turns) < 3 || len(turns) > 5 {
				t.Fatalf("%d tur, 3–5 olmalı", len(turns))
			}
			var texts []string
			tools := map[string]map[string]any{}
			for i, turn := range turns {
				user, assistant := str(at(turn, "user")), str(at(turn, "assistant"))
				if user == "" || assistant == "" {
					t.Errorf("tur %d boş", i)
				}
				texts = append(texts, user, assistant)
				if tool, ok := at(turn, "tool").(map[string]any); ok {
					tools[str(tool["name"])] = tool
				}
			}
			all := strings.Join(texts, "\n")

			for _, f := range at(chat, "facts").([]any) {
				path, want := str(at(f, "path")), at(f, "value")
				got, err := lookup(view, path)
				if err != nil {
					t.Errorf("%s: %v", path, err)
					continue
				}
				switch at(f, "kind") {
				case "percent":
					v, _ := got.(float64)
					if w, _ := want.(float64); math.Round(math.Abs(v)*100) != w {
						t.Errorf("%s: %v → %%%v, beklenen %%%v", path, got, math.Round(math.Abs(v)*100), want)
					}
				case "day":
					if day := localDay(t, str(got), loc); day != want {
						t.Errorf("%s: %s günü, beklenen %v", path, day, want)
					}
				default:
					if fmt.Sprint(got) != fmt.Sprint(want) {
						t.Errorf("%s: %v, beklenen %v", path, got, want)
					}
				}
				if text := str(at(f, "text")); text != "" && !strings.Contains(all, text) {
					t.Errorf("%s: %q sohbette geçmiyor", path, text)
				}
			}

			// Asistanın eklediği hareket görünümde (kaynağı ai).
			ai, err := lookup(view, "financeView.transactions[source=ai]")
			if err != nil {
				t.Fatal(err)
			}
			account, _ := lookup(view, "financeView.accounts[id="+str(at(ai, "accountID"))+"]")
			item := at(tools["propose_transactions"], "input", "items", 0)
			hint := map[string]string{"creditCard": "card", "cash": "cash", "bank": "bank"}[str(at(account, "kind"))]
			if at(item, "title") != at(ai, "title") || calc.Cmp(dec(at(item, "amount")), dec(at(ai, "amount"))) != 0 ||
				at(item, "categoryKey") != at(ai, "category") || at(item, "currency") != currency ||
				at(item, "date") != localDay(t, str(at(ai, "date")), loc) || at(item, "accountHint") != hint {
				t.Errorf("propose_transactions %v, hareket %v", item, ai)
			}

			// Yeme-içme sorusu: veri aracının sonucu bu ayın harcamasıdır.
			query := tools["query_transactions"]
			food, _ := lookup(view, "financeView.spending[category=food]")
			count := 0
			for _, tx := range at(fv, "transactions").([]any) {
				if at(tx, "kind") == calc.KindExpense && at(tx, "category") == calc.CategoryFood {
					count++
				}
			}
			result := at(query, "result")
			if calc.Cmp(dec(at(result, "expenseTotal")), dec(at(food, "amount"))) != 0 || at(result, "count") != float64(count) ||
				at(result, "currency") != currency || calc.Cmp(dec(at(result, "groups", 0, "expense")), dec(at(food, "amount"))) != 0 {
				t.Errorf("query_transactions %v, yeme-içme %v (%d hareket)", result, at(food, "amount"), count)
			}

			// Borç simülasyonu: bugünkü plan ve "ayda X fazla" önizlemesi.
			sim := at(tools["simulate_debt_extra"], "input")
			extra := str(at(sim, "extraMonthly"))
			proposed, err := lookup(view, "previews.debtPlan[extraMonthly="+extra+"].result")
			if err != nil {
				t.Fatal(err)
			}
			current := at(fv, "debts", "plan")
			for _, c := range []struct {
				name      string
				got, plan any
			}{{"current", at(sim, "current"), current}, {"proposed", at(sim, "proposed"), proposed}} {
				if calc.Cmp(dec(at(c.got, "monthlyBudget")), dec(at(c.plan, "monthlyBudget"))) != 0 || at(c.got, "months") != at(c.plan, "months") ||
					at(c.got, "isFeasible") != at(c.plan, "isFeasible") || calc.Cmp(dec(at(c.got, "totalInterest")), dec(at(c.plan, "totalInterest"))) != 0 ||
					at(c.got, "debtFreeDate") != localDay(t, str(at(c.plan, "debtFreeDate")), loc) {
					t.Errorf("simulate_debt_extra %s %v, plan %v", c.name, c.got, c.plan)
				}
			}
			if at(sim, "monthsSaved") != at(current, "months").(float64)-at(proposed, "months").(float64) ||
				calc.Cmp(dec(at(sim, "interestSaved")), calc.Sub(dec(at(current, "totalInterest")), dec(at(proposed, "totalInterest")))) != 0 ||
				at(sim, "strategy") != at(current, "strategy") || at(sim, "currency") != currency ||
				fmt.Sprint(at(sim, "balances", "current")) != fmt.Sprint(at(current, "totalBalance")) ||
				fmt.Sprint(at(sim, "balances", "proposed")) != fmt.Sprint(at(proposed, "totalBalance")) {
				t.Errorf("simulate_debt_extra kazanç ve seriler %v", sim)
			}
		})
	}
}
