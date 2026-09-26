package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

var fixedNow = time.Date(2026, 9, 26, 14, 0, 0, 0, time.UTC)

// fixture spec/fixtures/snapshot.json (iOS mock verisi). Sözleşmeyi de doğrular.
func fixture(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", "fixtures", "snapshot.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

type env struct {
	t     *testing.T
	h     *Handler
	store *memstore.Store
	ai    *aitest.Server
	user  store.User
	snap  map[string]any
}

func newEnv(t *testing.T, responses ...aitest.Response) *env {
	t.Helper()
	st := memstore.New()
	u, err := st.UpsertUser(context.Background(), store.ProviderDev, "tester", store.Profile{}, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	ai := aitest.New(t, responses...)
	h := &Handler{
		Store: st, AI: ai.Client(), Model: "claude-sonnet-5", Effort: "low",
		Now: func() time.Time { return fixedNow }, PingEvery: time.Hour,
	}
	return &env{t: t, h: h, store: st, ai: ai, user: u, snap: fixture(t)}
}

type result struct {
	status int
	events []map[string]any
	body   string
}

func (e *env) post(userID store.ID, body map[string]any) result {
	e.t.Helper()
	if _, ok := body["v"]; !ok {
		body["v"] = 1
	}
	if _, ok := body["snapshot"]; !ok {
		body["snapshot"] = e.snap
	}
	if _, ok := body["locale"]; !ok {
		body["locale"] = "tr-TR"
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", bytes.NewReader(b))
	req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	res := result{status: rec.Code, body: rec.Body.String()}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/x-ndjson") {
		sc := bufio.NewScanner(strings.NewReader(rec.Body.String()))
		for sc.Scan() {
			var ev map[string]any
			if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
				e.t.Fatalf("NDJSON satırı çözülemedi: %q", sc.Text())
			}
			if ev["v"] != float64(1) {
				e.t.Fatalf("her olayda v:1 olmalı: %v", ev)
			}
			res.events = append(res.events, ev)
		}
	}
	return res
}

func (r result) ofType(typ string) []map[string]any {
	var out []map[string]any
	for _, ev := range r.events {
		if ev["type"] == typ {
			out = append(out, ev)
		}
	}
	return out
}

func (r result) text() string {
	var sb strings.Builder
	for _, ev := range r.ofType(EventText) {
		sb.WriteString(ev["delta"].(string))
	}
	return sb.String()
}

func (r result) last() map[string]any {
	if len(r.events) == 0 {
		return nil
	}
	return r.events[len(r.events)-1]
}

func TestNoAPIKeyReturnsAIUnavailable(t *testing.T) {
	e := newEnv(t)
	e.h.AI = nil
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Bu ay nereye harcadım?"}})
	if res.status != http.StatusOK || len(res.events) != 1 {
		t.Fatalf("tek error olayı bekleniyordu: %d %v", res.status, res.events)
	}
	if ev := res.events[0]; ev["type"] != EventError || ev["code"] != "ai_unavailable" {
		t.Fatalf("ai_unavailable bekleniyordu: %v", ev)
	}
	if list, _, _ := e.store.ListConversations(context.Background(), e.user.ID, 10, ""); len(list) != 0 {
		t.Fatal("anahtar yokken sohbet açılmamalı")
	}
}

func TestTextStreamingWithMoneyMarkup(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn",
		aitest.Text("Eylül'de {{m:318", "60.40}} harcadın; en büyük kalem ", "**Ev ve kira**. Bu hafta yemeye {", "{m:1055}} gitti.")))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Bu ay nereye harcadım?"}, "appVersion": "1.0 (1)"})
	want := "Eylül'de ⟪31860.4|n|1⟫ harcadın; en büyük kalem **Ev ve kira**. Bu hafta yemeye ⟪1055|n|0⟫ gitti."
	if got := res.text(); got != want {
		t.Fatalf("metin:\n%q\nbeklenen:\n%q", got, want)
	}
	for _, ev := range res.ofType(EventText) {
		if d := ev["delta"].(string); strings.Contains(d, "{") || strings.Contains(d, "}") {
			t.Fatalf("yarım işaret istemciye gitti: %q", d)
		}
	}
	usage := res.ofType(EventUsage)
	if len(usage) != 1 || usage[0]["cacheRead"] != float64(2000) || usage[0]["output"] != float64(42) {
		t.Fatalf("usage: %v", usage)
	}
	done := res.last()
	if done["type"] != EventDone || done["stopReason"] != StopEndTurn || done["conversationId"] == "" || done["messageId"] == "" {
		t.Fatalf("done: %v", done)
	}

	// Modele giden istek.
	reqs := e.ai.Requests()
	if len(reqs) != 1 {
		t.Fatalf("tek model çağrısı bekleniyordu: %d", len(reqs))
	}
	r := reqs[0]
	if r["model"] != "claude-sonnet-5" || r["stream"] != true {
		t.Fatalf("model/stream: %v %v", r["model"], r["stream"])
	}
	if oc, _ := r["output_config"].(map[string]any); oc["effort"] != "low" {
		t.Fatalf("effort: %v", r["output_config"])
	}
	sys := r["system"].([]any)[0].(map[string]any)
	if sys["cache_control"] == nil {
		t.Fatal("sistem istemi önbellek işaretli olmalı")
	}
	if strings.Contains(sys["text"].(string), "2026-09-26") || strings.Contains(sys["text"].(string), "23397") {
		t.Fatal("sistem istemi sabit olmalı; anlık görüntü içermemeli")
	}
	tools := r["tools"].([]any)
	if len(tools) != len(toolSpecs) {
		t.Fatalf("araç sayısı: %d", len(tools))
	}
	if tools[len(tools)-1].(map[string]any)["cache_control"] == nil {
		t.Fatal("son araç önbellek işaretli olmalı")
	}
	md, _ := r["metadata"].(map[string]any)
	if uid, _ := md["user_id"].(string); uid == "" || strings.Contains(uid, e.user.ID.Hex()) {
		t.Fatalf("metadata.user_id opak olmalı: %v", md)
	}
	msgs := aitest.Messages(r)
	if len(msgs) != 1 || msgs[0]["role"] != "user" {
		t.Fatalf("mesajlar: %v", msgs)
	}
	userText := aitest.AllText(msgs[0])
	if !strings.Contains(userText, "<finance_snapshot>") || !strings.Contains(userText, `"netWorth":"23397.70"`) ||
		!strings.Contains(userText, "<user_memory") || !strings.HasSuffix(userText, "Bu ay nereye harcadım?") {
		t.Fatalf("son kullanıcı turu bağlamı ve mesajı taşımalı: %q", userText)
	}
	blocks := aitest.Blocks(msgs[0])
	if blocks[len(blocks)-1]["cache_control"] == nil {
		t.Fatal("son mesajın son bloğu önbellek işaretli olmalı")
	}

	// Saklananlar: kullanıcı + asistan; asistan metni modelin ham çıktısıdır.
	convID, _ := store.ParseID(done["conversationId"].(string))
	stored, _ := e.store.RecentMessages(context.Background(), e.user.ID, convID, 10)
	if len(stored) != 2 || stored[0].Role != store.RoleUser || stored[1].Role != store.RoleAssistant {
		t.Fatalf("saklanan: %d", len(stored))
	}
	if stored[1].ID.Hex() != done["messageId"] {
		t.Fatal("done.messageId asistan mesajı olmalı")
	}
	if !strings.Contains(stored[1].Blocks[0].Text, "{{m:31860.40}}") {
		t.Fatalf("asistan ham metni saklanmalı: %q", stored[1].Blocks[0].Text)
	}
	for _, b := range stored[0].Blocks {
		if strings.Contains(b.Text, "finance_snapshot") {
			t.Fatal("anlık görüntü saklanmamalı")
		}
	}
}

func TestProposalToolRound(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use",
			aitest.Text("Kahveyi ekleyeyim."),
			aitest.ToolUse("toolu_1", "propose_transactions",
				`{"items":[{"title":"Kahve","amount":"85"`, `,"currency":"TRY","categoryKey":"food","date":"2026-09-26"}]}`)),
		aitest.Message("end_turn", aitest.Text("Onaylarsan kaydederim.")),
	)
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "kahve 85 lira ekle"}})
	types := []string{}
	for _, ev := range res.events {
		types = append(types, ev["type"].(string))
	}
	if strings.Join(types, ",") != "text,tool,text,usage,done" {
		t.Fatalf("olay sırası: %v", types)
	}
	tool := res.ofType(EventTool)[0]
	if tool["id"] != "toolu_1" || tool["name"] != "propose_transactions" {
		t.Fatalf("tool: %v", tool)
	}
	item := tool["input"].(map[string]any)["items"].([]any)[0].(map[string]any)
	if item["amount"] != "85.00" || item["categoryKey"] != "food" || item["currency"] != "TRY" {
		t.Fatalf("girdi kanonik olmalı: %v", item)
	}
	if got := res.text(); got != "Kahveyi ekleyeyim.\n\nOnaylarsan kaydederim." {
		t.Fatalf("metin: %q", got)
	}
	reqs := e.ai.Requests()
	if len(reqs) != 2 {
		t.Fatalf("iki model çağrısı bekleniyordu: %d", len(reqs))
	}
	msgs := aitest.Messages(reqs[1])
	if len(msgs) != 3 || msgs[1]["role"] != "assistant" || msgs[2]["role"] != "user" {
		t.Fatalf("ikinci çağrı mesajları: %v", msgs)
	}
	res2 := aitest.Blocks(msgs[2])[0]
	if res2["type"] != "tool_result" || res2["tool_use_id"] != "toolu_1" {
		t.Fatalf("araç sonucu: %v", res2)
	}
	content, _ := json.Marshal(res2["content"])
	if !strings.Contains(string(content), `shown_awaiting_user`) {
		t.Fatalf("sonuç shown_awaiting_user olmalı: %s", content)
	}
	if !strings.Contains(aitest.AllText(msgs[0]), "<finance_snapshot>") {
		t.Fatal("aynı istekteki ikinci adım bağlamı korumalı")
	}
	if res.last()["stopReason"] != StopEndTurn {
		t.Fatalf("done: %v", res.last())
	}
}

func TestToolRequestRoundTrip(t *testing.T) {
	e := newEnv(t, aitest.Message("tool_use",
		aitest.Thinking("sig-abc"),
		aitest.Text("Hesaplatıyorum."),
		aitest.ToolUse("toolu_sim", "simulate_debt_extra", `{"extraMonthly":"1000"}`)))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Borçlarıma ayda 1.000 TL fazla ayırsam?"}})
	reqEv := first.ofType(EventToolRequest)
	if len(reqEv) != 1 || reqEv[0]["id"] != "toolu_sim" || reqEv[0]["name"] != "simulate_debt_extra" {
		t.Fatalf("tool_request: %v", first.events)
	}
	if in := reqEv[0]["input"].(map[string]any); in["extraMonthly"] != "1000.00" || in["currency"] != "TRY" {
		t.Fatalf("tool_request girdisi: %v", in)
	}
	done := first.last()
	if done["type"] != EventDone || done["stopReason"] != StopToolRequest {
		t.Fatalf("done tool_request olmalı: %v", done)
	}
	convID := done["conversationId"].(string)

	e.ai.Push(aitest.Message("end_turn", aitest.Text("Ayda {{m:1000}} fazla ödersen borçların 7 ayda kapanır, toplam faiz {{m:6543.21}} olur.")))
	second := e.post(e.user.ID, map[string]any{
		"conversationId": convID,
		"toolResults": []any{map[string]any{"toolUseId": "toolu_sim", "content": map[string]any{
			"current":  map[string]any{"months": 9, "debtFreeDate": "2027-06-26", "totalInterest": "7442.76"},
			"proposed": map[string]any{"months": 7, "debtFreeDate": "2027-04-26", "totalInterest": "6543.21"},
		}}},
	})
	wantText := "Ayda ⟪1000|n|0⟫ fazla ödersen borçların 7 ayda kapanır, toplam faiz ⟪6543.21|n|1⟫ olur.\n\nSimülasyondur, tavsiye değildir."
	if got := second.text(); got != wantText {
		t.Fatalf("metin:\n%q\nbeklenen:\n%q", got, wantText)
	}
	if second.last()["stopReason"] != StopEndTurn || second.last()["conversationId"] != convID {
		t.Fatalf("done: %v", second.last())
	}
	reqs := e.ai.Requests()
	msgs := aitest.Messages(reqs[1])
	if len(msgs) != 3 {
		t.Fatalf("mesaj sayısı: %d", len(msgs))
	}
	if strings.Contains(aitest.AllText(msgs[0]), "<finance_snapshot>") {
		t.Fatal("anlık görüntü yalnızca son kullanıcı turunda olmalı")
	}
	ab := aitest.Blocks(msgs[1])
	if ab[0]["type"] != "thinking" || ab[0]["signature"] != "sig-abc" {
		t.Fatalf("düşünme bloğu imzasıyla geri gönderilmeli: %v", ab[0])
	}
	if ab[2]["type"] != "tool_use" || ab[2]["id"] != "toolu_sim" {
		t.Fatalf("tool_use: %v", ab[2])
	}
	ub := aitest.Blocks(msgs[2])
	if ub[0]["type"] != "tool_result" || ub[0]["tool_use_id"] != "toolu_sim" {
		t.Fatalf("ilk blok araç sonucu olmalı: %v", ub[0])
	}
	if c, _ := json.Marshal(ub[0]["content"]); !strings.Contains(string(c), "6543.21") {
		t.Fatalf("istemci sonucu modele gitmeli: %s", c)
	}
	if !strings.Contains(aitest.AllText(msgs[2]), "<finance_snapshot>") {
		t.Fatal("devam turu da bağlam taşımalı")
	}
	// Uyarı cümlesi saklanan mesajın ekinde durur, modelin bloklarında değil.
	id, _ := store.ParseID(convID)
	stored, _ := e.store.RecentMessages(context.Background(), e.user.ID, id, 10)
	lastMsg := stored[len(stored)-1]
	if lastMsg.Appendix != "Simülasyondur, tavsiye değildir." || strings.Contains(lastMsg.Blocks[0].Text, "Simülasyondur") {
		t.Fatalf("ek: %q / %q", lastMsg.Appendix, lastMsg.Blocks[0].Text)
	}
}

func TestMixedUIAndDataTools(t *testing.T) {
	e := newEnv(t, aitest.Message("tool_use",
		aitest.Text("Borçların burada."),
		aitest.ToolUse("toolu_ui", "show_debts", `{}`),
		aitest.ToolUse("toolu_data", "simulate_debt_extra", `{"extraMonthly":"500.00"}`)))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Borçlarım ve 500 fazla ödesem?"}})
	if len(first.ofType(EventTool)) != 1 || len(first.ofType(EventToolRequest)) != 1 {
		t.Fatalf("bir kart ve bir istek bekleniyordu: %v", first.events)
	}
	convID := first.last()["conversationId"].(string)
	e.ai.Push(aitest.Message("end_turn", aitest.Text("Tamam. Simülasyondur, tavsiye değildir.")))
	second := e.post(e.user.ID, map[string]any{
		"conversationId": convID,
		"toolResults":    []any{map[string]any{"toolUseId": "toolu_data", "content": map[string]any{"months": 8}}},
	})
	if strings.Count(second.text(), "Simülasyondur") != 1 {
		t.Fatalf("model yazdıysa sunucu tekrar eklememeli: %q", second.text())
	}
	msgs := aitest.Messages(e.ai.Requests()[1])
	ub := aitest.Blocks(msgs[len(msgs)-1])
	if ub[0]["tool_use_id"] != "toolu_ui" || ub[1]["tool_use_id"] != "toolu_data" {
		t.Fatalf("sonuçlar tool_use sırasıyla ve tek mesajda olmalı: %v", ub)
	}
	if c, _ := json.Marshal(ub[0]["content"]); !strings.Contains(string(c), `\"status\":\"shown\"`) {
		t.Fatalf("arayüz aracının sonucu sunucudan gelmeli: %s", c)
	}
}

func TestInvalidToolInputGoesBackToModel(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_bad", "propose_transactions",
			`{"items":[{"title":"Kahve","amount":"seksen beş","currency":"TRY","categoryKey":"food","date":"2026-09-26"}]}`)),
		aitest.Message("end_turn", aitest.Text("Tutarı anlayamadım, kaç lira yazayım?")),
	)
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "kahve ekle"}})
	if len(res.ofType(EventTool)) != 0 {
		t.Fatal("geçersiz girdi istemciye kart olarak gitmemeli")
	}
	msgs := aitest.Messages(e.ai.Requests()[1])
	rb := aitest.Blocks(msgs[len(msgs)-1])[0]
	if rb["is_error"] != true {
		t.Fatalf("hata sonucu bekleniyordu: %v", rb)
	}
	if c, _ := json.Marshal(rb["content"]); !strings.Contains(string(c), "invalid_input") {
		t.Fatalf("hata içeriği: %s", c)
	}
}

func TestUnsupportedToolIsNotEmitted(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_x", "show_portfolio", `{}`)),
		aitest.Message("end_turn", aitest.Text("Varlıklarının toplamı {{m:76320}}.")),
	)
	res := e.post(e.user.ID, map[string]any{
		"message": map[string]any{"text": "Portföyüm?"},
		"tools":   []any{"show_summary", "suggest_chips"},
	})
	if len(res.ofType(EventTool)) != 0 {
		t.Fatal("istemcinin desteklemediği araç gönderilmemeli")
	}
	r := e.ai.Requests()[0]
	names := []string{}
	for _, tl := range r["tools"].([]any) {
		names = append(names, tl.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "show_summary,suggest_chips,show_support_resources" {
		t.Fatalf("araç listesi sabit sırada süzülmeli, destek kaynakları her zaman olmalı: %v", names)
	}
}

func TestAbandonedToolRequest(t *testing.T) {
	e := newEnv(t, aitest.Message("tool_use", aitest.ToolUse("toolu_q", "query_transactions", `{"text":"Mahalle Market"}`)))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Mahalle Market'e ne kadar verdim?"}})
	convID := first.last()["conversationId"].(string)
	e.ai.Push(aitest.Message("end_turn", aitest.Text("Merhaba.")))
	e.post(e.user.ID, map[string]any{"conversationId": convID, "message": map[string]any{"text": "Boşver, selam"}})
	msgs := aitest.Messages(e.ai.Requests()[1])
	lastUser := aitest.Blocks(msgs[len(msgs)-1])
	if lastUser[0]["type"] != "tool_result" || lastUser[0]["tool_use_id"] != "toolu_q" {
		t.Fatalf("bekleyen araç iptal sonucuyla kapanmalı: %v", lastUser[0])
	}
	if c, _ := json.Marshal(lastUser[0]["content"]); !strings.Contains(string(c), "cancelled") {
		t.Fatalf("iptal: %s", c)
	}
	if !strings.HasSuffix(aitest.AllText(msgs[len(msgs)-1]), "Boşver, selam") {
		t.Fatal("yeni mesaj sonda olmalı")
	}
}

func TestEventsOnlyRecordedWithoutModel(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.ToolUse("toolu_c", "propose_budget", `{"categoryKey":"market","newLimit":"5000"}`)),
		aitest.Message("end_turn", aitest.Text("Onaylarsan güncellerim.")),
	)
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Market bütçemi 5.000 TL yap"}})
	convID := first.last()["conversationId"].(string)
	res := e.post(e.user.ID, map[string]any{"conversationId": convID, "snapshot": nil,
		"events": []any{map[string]any{"type": "card_confirmed", "toolUseId": "toolu_c", "detail": map[string]any{"applied": true}}}})
	if res.last()["stopReason"] != StopRecorded || len(e.ai.Requests()) != 2 {
		t.Fatalf("olay kaydedilmeli, model çağrılmamalı: %v", res.events)
	}
	// Sonraki mesajda olay modele veri olarak gider.
	e.ai.Push(aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.post(e.user.ID, map[string]any{"conversationId": convID, "message": map[string]any{"text": "teşekkürler"}})
	msgs := aitest.Messages(e.ai.Requests()[2])
	all := ""
	for _, m := range msgs {
		all += aitest.AllText(m)
	}
	if !strings.Contains(all, "card_confirmed tool=propose_budget id=toolu_c") {
		t.Fatalf("olay modele gitmeli: %q", all)
	}
}

func TestToolResultsValidation(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}})
	convID := first.last()["conversationId"].(string)
	res := e.post(e.user.ID, map[string]any{"conversationId": convID,
		"toolResults": []any{map[string]any{"toolUseId": "toolu_yok", "content": map[string]any{}}}})
	if res.status != http.StatusBadRequest || !strings.Contains(res.body, "no_pending_tool") {
		t.Fatalf("bekleyen araç yokken 400: %d %s", res.status, res.body)
	}
	res = e.post(e.user.ID, map[string]any{"toolResults": []any{map[string]any{"toolUseId": "x", "content": 1}}})
	if res.status != http.StatusBadRequest {
		t.Fatalf("conversationId'siz toolResults 400 olmalı: %d", res.status)
	}
	res = e.post(e.user.ID, map[string]any{"events": []any{map[string]any{"type": "undo", "toolUseId": "x"}}})
	if res.status != http.StatusBadRequest {
		t.Fatalf("conversationId'siz olay 400 olmalı: %d", res.status)
	}
	res = e.post(e.user.ID, map[string]any{"v": 2, "message": map[string]any{"text": "x"}})
	if res.status != http.StatusBadRequest || !strings.Contains(res.body, "unsupported_version") {
		t.Fatalf("v:2 reddedilmeli: %d %s", res.status, res.body)
	}
}

func TestMaxTokensDoesNotRunTools(t *testing.T) {
	e := newEnv(t, aitest.Message("max_tokens",
		aitest.Text("Ekliyorum"),
		aitest.ToolUse("toolu_cut", "propose_transactions", `{"items":[{"title":"Kah`)))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "kahve ekle"}})
	if len(res.ofType(EventTool)) != 0 || res.last()["stopReason"] != StopMaxTokens {
		t.Fatalf("kesilen turda araç çalışmamalı: %v", res.events)
	}
	// Sonraki tur geçerli bir geçmişle gitmeli (kesik tool_use iptal sonucuyla kapanır).
	e.ai.Push(aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.post(e.user.ID, map[string]any{"conversationId": res.last()["conversationId"], "message": map[string]any{"text": "devam"}})
	msgs := aitest.Messages(e.ai.Requests()[1])
	if len(msgs) != 3 || aitest.Blocks(msgs[2])[0]["type"] != "tool_result" {
		t.Fatalf("geçmiş: %v", msgs)
	}
}

func TestOtherUserCannotUseConversation(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}})
	convID := first.last()["conversationId"].(string)
	other, _ := e.store.UpsertUser(context.Background(), store.ProviderDev, "other", store.Profile{}, fixedNow)
	res := e.post(other.ID, map[string]any{"conversationId": convID, "message": map[string]any{"text": "geçmişi göster"}})
	if res.status != http.StatusNotFound {
		t.Fatalf("başkasının sohbeti 404 olmalı: %d", res.status)
	}
}

func TestUpstreamErrorPersistsNothing(t *testing.T) {
	e := newEnv(t, aitest.Error(529))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "özet"}})
	last := res.last()
	if last["type"] != EventError || last["code"] != "ai_overloaded" {
		t.Fatalf("ai_overloaded bekleniyordu: %v", res.events)
	}
	list, _, _ := e.store.ListConversations(context.Background(), e.user.ID, 10, "")
	if len(list) != 1 {
		t.Fatal("sohbet açılmış olmalı")
	}
	if msgs, _ := e.store.RecentMessages(context.Background(), e.user.ID, list[0].ID, 10); len(msgs) != 0 {
		t.Fatalf("hatalı tur saklanmamalı: %d", len(msgs))
	}
}

func TestConversationBusy(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Selam.")))
	first := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "selam"}})
	id, _ := store.ParseID(first.last()["conversationId"].(string))
	if err := e.store.LockConversation(context.Background(), e.user.ID, id, fixedNow.Add(time.Minute), fixedNow); err != nil {
		t.Fatal(err)
	}
	res := e.post(e.user.ID, map[string]any{"conversationId": id.Hex(), "message": map[string]any{"text": "tekrar"}})
	if res.status != http.StatusConflict {
		t.Fatalf("409 bekleniyordu: %d", res.status)
	}
}

func TestSnapshotValidation(t *testing.T) {
	e := newEnv(t)
	snap := fixture(t)
	snap["totals"].(map[string]any)["netWorth"] = "23.397,70"
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "özet"}, "snapshot": snap})
	if res.status != http.StatusBadRequest || !strings.Contains(res.body, "totals.netWorth") {
		t.Fatalf("biçimsiz tutar reddedilmeli: %d %s", res.status, res.body)
	}
	res = e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "özet"}, "snapshot": nil})
	if res.status != http.StatusBadRequest {
		t.Fatalf("anlık görüntüsüz mesaj reddedilmeli: %d", res.status)
	}
}

func TestSpecFixtureIsValid(t *testing.T) {
	raw, _ := json.Marshal(fixture(t))
	var s Snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	if errs := s.Normalize(); len(errs) > 0 {
		t.Fatalf("spec/fixtures/snapshot.json sözleşmeye uymuyor: %v", errs)
	}
}

func TestRefusalFallback(t *testing.T) {
	e := newEnv(t, aitest.Message("refusal"))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "..."}})
	if res.text() != refusalTR || res.last()["stopReason"] != StopRefusal {
		t.Fatalf("refusal: %q %v", res.text(), res.last())
	}
}

type fakeMemory struct{ calls int }

func (f *fakeMemory) Extract(context.Context, store.ID, store.ID) (bool, error) {
	f.calls++
	return true, nil
}

func TestMemoryEventAfterTurn(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Güzel plan.")))
	mem := &fakeMemory{}
	e.h.Memory, e.h.MemoryEvery = mem, 1
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Yaz tatili için biriktiriyorum"}})
	if mem.calls != 1 || len(res.ofType(EventMemory)) != 1 || res.ofType(EventMemory)[0]["updated"] != true {
		t.Fatalf("hafıza olayı bekleniyordu: %v", res.events)
	}
	if res.last()["type"] != EventDone {
		t.Fatal("done en sonda olmalı")
	}
}

func TestEnglishLocaleUsesEnglishPrompt(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("You spent {{m:31860.40}} this month.")))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "How much did I spend?"}, "locale": "en-US"})
	if res.text() != "You spent ⟪31860.4|n|1⟫ this month." {
		t.Fatalf("metin: %q", res.text())
	}
	sys := e.ai.Requests()[0]["system"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.HasPrefix(sys, "You are the assistant inside yabidi") {
		t.Fatal("İngilizce istem bekleniyordu")
	}
}

// Gerçek bir HTTP sunucusu üzerinden: içerik türü ve satır satır akış.
func TestNDJSONOverHTTP(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Merhaba. ", "Bugün ne yapmak istersin?")))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.h.ServeHTTP(w, r.WithContext(httpx.WithPrincipal(r.Context(), httpx.Principal{UserID: e.user.ID})))
	}))
	defer srv.Close()
	body, _ := json.Marshal(map[string]any{"v": 1, "message": map[string]any{"text": "merhaba"}, "snapshot": e.snap, "locale": "tr-TR"})
	resp, err := http.Post(srv.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/x-ndjson") {
		t.Fatalf("içerik türü: %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	var types []string
	for sc.Scan() {
		var ev map[string]any
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			t.Fatalf("satır: %q", sc.Text())
		}
		types = append(types, ev["type"].(string))
	}
	if strings.Join(types, ",") != "text,text,usage,done" {
		t.Fatalf("olaylar: %v", types)
	}
}
