package demoexport

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
)

var update = flag.Bool("update", false, "spec/mock-view*.json dosyalarını yeniden yaz")

func specPath(name string) string { return filepath.Join("..", "..", "..", "..", "spec", name) }

// setFor pazarın seti (tr, us, ca).
func setFor(t *testing.T, market string) Set {
	t.Helper()
	for _, s := range Sets() {
		if s.Market == market {
			return s
		}
	}
	t.Fatalf("%s seti yok", market)
	return Set{}
}

func build(t *testing.T, set Set) []byte {
	t.Helper()
	mock, err := os.ReadFile(specPath(set.Data))
	if err != nil {
		t.Fatal(err)
	}
	query, err := os.ReadFile(filepath.Join("testdata", "financeview.graphql"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Build(set, mock, string(query))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestMockView her setin görünüm dosyası (spec/mock-view.json, mock-view.us.json,
// mock-view.ca.json) güncel mi (üretim deterministik: saat sabit, anahtarlar
// sıralı). Güncellemek için: go test ./internal/calc/demoexport -update
func TestMockView(t *testing.T) {
	for _, set := range Sets() {
		t.Run(set.Market, func(t *testing.T) {
			got := build(t, set)
			path := specPath(set.View)
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				t.Logf("yazıldı: %s (%d bayt)", path, len(got))
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%s yok: go test ./internal/calc/demoexport -update", path)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("spec/%s güncel değil: go test ./internal/calc/demoexport -update", set.View)
			}
		})
	}
}

// TestMockViewUnlocked örnek görünüm (ekran görüntüleri) her özelliği gösterir: örnek setlerde iki açık hedef ve
// birden çok borç olsa da yeni hedef açılır ve borç planı kilitli değildir (graph.Resolver.AllFeatures).
func TestMockViewUnlocked(t *testing.T) {
	for _, set := range Sets() {
		var v map[string]any
		if err := json.Unmarshal(build(t, set), &v); err != nil {
			t.Fatal(err)
		}
		fv := v["financeView"].(map[string]any)
		goals, debts := fv["goalsOverview"].(map[string]any), fv["debts"].(map[string]any)
		if goals["canAddGoal"] != true || goals["activeCount"].(float64) < 2 {
			t.Errorf("%s: hedef kapısı açık olmalı: %v", set.Market, goals["canAddGoal"])
		}
		if debts["planLocked"] != false || debts["plan"] == nil || debts["avalanche"] == nil {
			t.Errorf("%s: borç planı açık olmalı: %v", set.Market, debts["planLocked"])
		}
	}
}

// TestMockViewMatchesSwift dışa aktarılan görünüm, uygulamanın bugünkü Swift
// hesaplarıyla üretilmiş görünümle (calc/testdata/ios-mock-view.json) aynı:
// tutarlar ve metinler birebir, oranlar 1e-9 payla, tarihler İstanbul gününe
// göre; serverTime karşılaştırılmaz.
func TestMockViewMatchesSwift(t *testing.T) {
	var got, want map[string]any
	if err := json.Unmarshal(build(t, setFor(t, "tr")), &got); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "ios-mock-view.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	delete(got["financeView"].(map[string]any), "serverTime")
	delete(want["financeView"].(map[string]any), "serverTime")
	// Pazar kuralları yalnızca sunucudadır (Swift'te karşılığı yok); ayrıca denetlenir (TestMarketRules).
	delete(got["financeView"].(map[string]any), "marketRules")
	// Ücretsiz planın kapıları da yalnızca sunucudadır; örnek görünümde açıktır (TestMockViewUnlocked).
	delete(got["financeView"].(map[string]any)["goalsOverview"].(map[string]any), "canAddGoal")
	delete(got["financeView"].(map[string]any)["debts"].(map[string]any), "planLocked")
	// Borç planı önizlemeleri Swift görünümünde yok; ayrıca denetlenir.
	previews := got["previews"].(map[string]any)
	plans, _ := previews["debtPlan"].([]any)
	delete(previews, "debtPlan")
	var out []string
	compare("", got, want, &out)
	checkDebtPlans(t, got["financeView"].(map[string]any), plans, &out)
	sort.Strings(out)
	if len(out) > 60 {
		out = append(out[:60], fmt.Sprintf("… %d fark daha", len(out)-60))
	}
	for _, line := range out {
		t.Error(line)
	}
}

// checkDebtPlans borç planı önizlemeleri (previews.debtPlan: bütçe +500, +1.000,
// +2.000 ₺): +1.000 ₺ olan Swift'in hesabıyla (swift-golden.json
// demo.debtPlanAvalanchePlus1000) aynı; fazla arttıkça süre ve faiz artmaz.
func checkDebtPlans(t *testing.T, view map[string]any, plans []any, out *[]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "swift-golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Demo struct {
			Plus1000 map[string]any `json:"debtPlanAvalanchePlus1000"`
		} `json:"demo"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, a := range view["accounts"].([]any) {
		m := a.(map[string]any)
		names[fmt.Sprint(m["id"])] = fmt.Sprint(m["name"])
	}
	extras := []string{"500.00", "1000.00", "2000.00"}
	if len(plans) != len(extras) {
		*out = append(*out, fmt.Sprintf("previews.debtPlan: %d plan, beklenen %d", len(plans), len(extras)))
		return
	}
	months, interest := math.Inf(1), math.Inf(1)
	for i, p := range plans {
		path := fmt.Sprintf("previews.debtPlan[%d]", i)
		entry, _ := p.(map[string]any)
		plan, _ := entry["result"].(map[string]any)
		if entry["extraMonthly"] != extras[i] || plan == nil {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen fazla %s", path, short(p), extras[i]))
			continue
		}
		budget, _ := strconv.ParseFloat(fmt.Sprint(plan["monthlyBudget"]), 64)
		extra, _ := strconv.ParseFloat(extras[i], 64)
		m, _ := plan["months"].(float64)
		ti, _ := strconv.ParseFloat(fmt.Sprint(plan["totalInterest"]), 64)
		if budget != 7500+extra || plan["strategy"] != "avalanche" || plan["isFeasible"] != true || m > months || ti > interest {
			*out = append(*out, fmt.Sprintf("%s: bütçe %v, yöntem %v, süre %v, faiz %v", path, plan["monthlyBudget"],
				plan["strategy"], plan["months"], plan["totalInterest"]))
		}
		months, interest = m, ti
		if extras[i] == "1000.00" {
			compare(path, swiftPlan(plan, names), golden.Demo.Plus1000, out)
		}
	}
}

// swiftPlan planı Swift altın dosyasının biçimine çevirir: hesaplar adlarıyla,
// ilk ay ödemeleri ve kapanışlar ada göre.
func swiftPlan(plan map[string]any, names map[string]string) map[string]any {
	s := map[string]any{}
	for _, k := range []string{"strategy", "monthlyBudget", "months", "debtFreeDate", "totalInterest", "isFeasible",
		"cumulativeInterest", "totalBalance"} {
		s[k] = plan[k]
	}
	var order []any
	for _, id := range asList(plan["order"]) {
		order = append(order, names[fmt.Sprint(id)])
	}
	first, dates, months := map[string]any{}, map[string]any{}, map[string]any{}
	for _, f := range asList(plan["firstMonthPayments"]) {
		m, _ := f.(map[string]any)
		first[names[fmt.Sprint(m["accountID"])]] = m["amount"]
	}
	for _, f := range asList(plan["payoffs"]) {
		m, _ := f.(map[string]any)
		n := names[fmt.Sprint(m["accountID"])]
		dates[n], months[n] = m["date"], m["month"]
	}
	s["order"], s["firstMonthPayments"], s["payoffDates"], s["payoffMonth"] = order, first, dates, months
	return s
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func compare(path string, got, want any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen nesne", path, short(got)))
			return
		}
		// Swift Codable boş isteğe bağlı alanı yazmaz, GraphQL null yazar: ikisi aynıdır.
		for k, wv := range w {
			gv, ok := g[k]
			if !ok && wv != nil {
				*out = append(*out, fmt.Sprintf("%s.%s: yok (beklenen %v)", path, k, short(wv)))
				continue
			}
			compare(path+"."+k, gv, wv, out)
		}
		for k, gv := range g {
			if _, ok := w[k]; !ok && gv != nil {
				*out = append(*out, fmt.Sprintf("%s.%s: fazla alan %v", path, k, short(gv)))
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, short(got), short(want)))
			return
		}
		for i := range w {
			compare(fmt.Sprintf("%s[%d]", path, i), g[i], w[i], out)
		}
	case float64:
		g, ok := got.(float64)
		if !ok || math.Abs(g-w) > 1e-9 {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
		}
	case string:
		g, ok := got.(string)
		if ok && g == w {
			return
		}
		if ok && sameDay(g, w) {
			return
		}
		*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
	default:
		if fmt.Sprint(got) != fmt.Sprint(want) {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, want))
		}
	}
}

// sameDay iki RFC 3339 zamanı İstanbul'da aynı güne düşüyorsa true.
func sameDay(a, b string) bool {
	if !strings.Contains(a, "T") || !strings.Contains(b, "T") {
		return false
	}
	ta, err1 := time.Parse(time.RFC3339Nano, a)
	tb, err2 := time.Parse(time.RFC3339Nano, b)
	if err1 != nil || err2 != nil {
		return false
	}
	loc := calc.Istanbul()
	return ta.In(loc).Format("2006-01-02") == tb.In(loc).Format("2006-01-02")
}

func short(v any) string {
	s := fmt.Sprint(v)
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}
