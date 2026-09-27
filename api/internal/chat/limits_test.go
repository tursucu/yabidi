package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Ücretsiz planın sınırları sohbette (calc/limits.go): örnek veride dört borç var, bu yüzden ücretsiz planda borç
// planı Premium'dadır. Anlık görüntü planı taşımaz (debtPlanLocked), simulate_debt_extra hesaplanmaz: modele ve
// istemcinin kartına {"status":"premium_required","feature":"debtPlan"} gider; uyarı cümlesi eklenmez.
func TestDebtSimulationNeedsPremium(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_sim", "simulate_debt_extra", `{"extraMonthly":"1000"}`)),
		aitest.Message("end_turn", aitest.Text("Birden çok borcu birlikte planlamak yabidi Premium'da.")),
	)
	e.h.Quota = &Quota{FreePerMonth: 10} // IsPremium yok: herkes ücretsiz planda
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Borçlarıma ayda 1.000 TL fazla ayırsam?"}})
	cards := res.ofType(EventTool)
	if len(cards) != 1 || cards[0]["name"] != "simulate_debt_extra" {
		t.Fatalf("kart: %v", res.events)
	}
	if in := cards[0]["input"].(map[string]any); len(in) != 2 || in["status"] != "premium_required" || in["feature"] != "debtPlan" {
		t.Fatalf("kilitli kart: %v", in)
	}
	if got := res.text(); got != "Birden çok borcu birlikte planlamak yabidi Premium'da." {
		t.Fatalf("uyarı cümlesi eklenmemeli: %q", got)
	}
	reqs := e.ai.Requests()
	first := aitest.AllText(aitest.Messages(reqs[0])[0])
	if !strings.Contains(first, `"debtPlanLocked":true`) || strings.Contains(first, `"debtPlan":{`) {
		t.Fatalf("anlık görüntü planı taşımamalı: %s", first)
	}
	msgs := aitest.Messages(reqs[1])
	content, _ := json.Marshal(aitest.Blocks(msgs[len(msgs)-1])[0]["content"])
	if !strings.Contains(string(content), `premium_required`) || strings.Contains(string(content), "7442.76") {
		t.Fatalf("modele giden sonuç: %s", content)
	}
}

// Premium'da plan ve simülasyon açık; kota yoksa (testler, eval) plan da yoktur, her araç açık.
func TestDebtSimulationOpenForPremium(t *testing.T) {
	for name, quota := range map[string]*Quota{
		"premium": {FreePerMonth: 10, IsPremium: func(context.Context, store.ID) (bool, error) { return true, nil }},
		"kotasız": nil,
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t,
				aitest.Message("tool_use", aitest.ToolUse("toolu_sim", "simulate_debt_extra", `{"extraMonthly":"1000"}`)),
				aitest.Message("end_turn", aitest.Text("Daha erken kapanır.")),
			)
			e.h.Quota = quota
			res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "ayda 1.000 fazla?"}})
			in := res.ofType(EventTool)[0]["input"].(map[string]any)
			if in["status"] != nil || in["current"].(map[string]any)["totalInterest"] != "7442.76" {
				t.Fatalf("simülasyon: %v", in)
			}
			if first := aitest.AllText(aitest.Messages(e.ai.Requests()[0])[0]); strings.Contains(first, "debtPlanLocked") ||
				!strings.Contains(first, `"debtPlan":{`) {
				t.Fatalf("anlık görüntünün planı olmalı: %s", first)
			}
		})
	}
}

// Kilitli planda borç kartı projeksiyon göstermez: uyarı cümlesi eklenmez.
func TestDebtsCardWithoutPlanHasNoDisclaimer(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.Text("Toplam borcun burada."), aitest.ToolUse("toolu_d", "show_debts", `{}`)),
		aitest.Message("end_turn", aitest.Text("Tamam.")),
	)
	e.h.Quota = &Quota{FreePerMonth: 10}
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Borçlarım?"}})
	if got := res.text(); strings.Contains(got, "Simülasyondur") {
		t.Fatalf("kilitli planda uyarı olmamalı: %q", got)
	}
}

// İnceleme hesabı (IsExempt) ücretsiz planda kalır ama kotaya takılmaz: mesajları sayılır, borç planı yine kilitli.
// Muafiyet okunamazsa 500.
func TestQuotaExemptAccount(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")), aitest.Message("end_turn", aitest.Text("Selam.")),
		aitest.Message("end_turn", aitest.Text("Selam.")))
	exempt := true
	e.h.Quota = &Quota{FreePerMonth: 1, IsExempt: func(context.Context, store.ID) (bool, error) { return exempt, nil }}
	for i := 1; i <= 3; i++ {
		if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusOK || e.aiUsed() != i {
			t.Fatalf("muaf %d. mesaj: %d %d", i, res.status, e.aiUsed())
		}
	}
	if first := aitest.AllText(aitest.Messages(e.ai.Requests()[0])[0]); !strings.Contains(first, `"debtPlanLocked":true`) {
		t.Fatalf("muaf hesap yine ücretsiz planda: %s", first)
	}
	exempt = false
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusPaymentRequired {
		t.Fatalf("muafiyet bitince sınır: %d", res.status)
	}
	e.h.Quota.IsExempt = func(context.Context, store.ID) (bool, error) { return false, errors.New("kullanıcılar okunamadı") }
	if res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}}); res.status != http.StatusInternalServerError {
		t.Fatalf("muafiyet okunamazsa 500: %d", res.status)
	}
}
