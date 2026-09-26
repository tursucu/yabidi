package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

var now = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

type gqlResp struct {
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Path       []any          `json:"path"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func query(t *testing.T, h http.Handler, userID store.ID, q string, vars map[string]any) gqlResp {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if !userID.IsZero() {
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out gqlResp
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("yanıt çözülemedi: %d %s", rec.Code, rec.Body)
	}
	return out
}

// verifyPhone kullanıcının numarasını doğrulanmış yazar.
func verifyPhone(t *testing.T, st interface {
	SetUserPhone(ctx context.Context, userID store.ID, phone string, now time.Time) (store.User, error)
}, userID store.ID, phone string) store.User {
	t.Helper()
	u, err := st.SetUserPhone(context.Background(), userID, phone, now)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func setup(t *testing.T, dev bool) (http.Handler, *memstore.Store, store.User, store.Conversation) {
	t.Helper()
	st := memstore.New()
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderApple, "sub", store.Profile{DisplayName: "Ayşe"}, now)
	u = verifyPhone(t, st, u.ID, "+905321234567") // finance ve syncFinance doğrulanmış telefon ister
	c, _ := st.CreateConversation(ctx, u.ID, "Bu ay nereye harcadım?", now)
	_, err := st.AppendMessages(ctx, u.ID, c.ID, []store.Message{
		{Role: store.RoleUser, Visible: true, Blocks: []store.Block{{Type: store.BlockText, Origin: store.OriginMessage, Text: "kahve 85 ekle"}}},
		{Role: store.RoleAssistant, Visible: true, Appendix: "Simülasyondur, tavsiye değildir.", Blocks: []store.Block{
			{Type: store.BlockThinking, Signature: "sig"},
			{Type: store.BlockText, Text: "Kahve {{m:85}} için kart hazır."},
			{Type: store.BlockToolUse, ID: "toolu_1", Name: "propose_transactions", ToolKind: "proposal",
				Input: `{"items":[{"amount":"85"}]}`, ClientInput: `{"items":[{"amount":"85.00"}]}`, AutoResult: `{"status":"shown_awaiting_user"}`},
			{Type: store.BlockToolUse, ID: "toolu_bad", Name: "show_debts", ToolKind: "display", AutoIsError: true},
		}},
		{Role: store.RoleUser, Visible: false, Blocks: []store.Block{{Type: store.BlockToolResult, ToolUseID: "toolu_1"}}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	return NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }}, dev), st, u, c
}

func TestMe(t *testing.T) {
	h, _, u, _ := setup(t, false)
	res := query(t, h, u.ID, `{ me { id displayName provider email } }`, nil)
	me := res.Data["me"].(map[string]any)
	if me["id"] != u.ID.Hex() || me["displayName"] != "Ayşe" || me["provider"] != "APPLE" || me["email"] != nil {
		t.Fatalf("me: %v", me)
	}
	res = query(t, h, store.ID{}, `{ me { id } }`, nil)
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("oturumsuz hata bekleniyordu: %+v", res)
	}
}

func TestConversationsAndMessages(t *testing.T) {
	h, _, u, c := setup(t, false)
	res := query(t, h, u.ID, `{ conversations(first: 10) { edges { cursor node { id title messageCount } } pageInfo { hasNextPage endCursor } } }`, nil)
	edges := res.Data["conversations"].(map[string]any)["edges"].([]any)
	if len(edges) != 1 {
		t.Fatalf("sohbetler: %v", res)
	}
	node := edges[0].(map[string]any)["node"].(map[string]any)
	if node["id"] != c.ID.Hex() || node["messageCount"] != float64(3) {
		t.Fatalf("sohbet: %v", node)
	}
	res = query(t, h, u.ID, `query($id: ID!) { messages(conversationId: $id, first: 10) {
		edges { node { id role text toolCalls { id name kind input } } } pageInfo { hasNextPage } } }`, map[string]any{"id": c.ID.Hex()})
	if len(res.Errors) > 0 {
		t.Fatalf("hata: %+v", res.Errors)
	}
	msgs := res.Data["messages"].(map[string]any)["edges"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("yalnızca görünür mesajlar: %d", len(msgs))
	}
	assistant := msgs[0].(map[string]any)["node"].(map[string]any)
	if assistant["role"] != "ASSISTANT" || assistant["text"] != "Kahve ⟪85|n|0⟫ için kart hazır.\n\nSimülasyondur, tavsiye değildir." {
		t.Fatalf("asistan metni belirteçli olmalı: %q", assistant["text"])
	}
	calls := assistant["toolCalls"].([]any)
	if len(calls) != 1 {
		t.Fatalf("hatalı araç gösterilmemeli: %v", calls)
	}
	call := calls[0].(map[string]any)
	if call["kind"] != "PROPOSAL" || call["input"] != `{"items":[{"amount":"85.00"}]}` {
		t.Fatalf("araç: %v", call)
	}
	user := msgs[1].(map[string]any)["node"].(map[string]any)
	if user["role"] != "USER" || user["text"] != "kahve 85 ekle" {
		t.Fatalf("kullanıcı mesajı: %v", user)
	}
}

func TestOtherUserCannotReadMessages(t *testing.T) {
	h, st, _, c := setup(t, false)
	other, _ := st.UpsertUser(context.Background(), store.ProviderGoogle, "x", store.Profile{}, now)
	res := query(t, h, other.ID, `query($id: ID!) { messages(conversationId: $id) { edges { node { text } } } }`, map[string]any{"id": c.ID.Hex()})
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "NOT_FOUND" {
		t.Fatalf("başkasının mesajları NOT_FOUND olmalı: %+v", res)
	}
	res = query(t, h, other.ID, `{ conversations { edges { node { id } } } }`, nil)
	if edges := res.Data["conversations"].(map[string]any)["edges"].([]any); len(edges) != 0 {
		t.Fatal("başkasının sohbet listesi boş olmalı")
	}
}

func TestMemoryAndDeletes(t *testing.T) {
	h, st, u, _ := setup(t, false)
	ctx := context.Background()
	_, _ = st.ReplaceMemory(ctx, u.ID, []string{"Yaz tatili için biriktiriyor", "Evden çalışıyor"}, nil, now)
	res := query(t, h, u.ID, `{ memory { id text } }`, nil)
	items := res.Data["memory"].([]any)
	if len(items) != 2 {
		t.Fatalf("hafıza: %v", res)
	}
	id := items[0].(map[string]any)["id"].(string)
	res = query(t, h, u.ID, `mutation($id: ID!) { deleteMemoryItem(id: $id) }`, map[string]any{"id": id})
	if res.Data["deleteMemoryItem"] != true {
		t.Fatalf("silme: %+v", res)
	}
	res = query(t, h, u.ID, `mutation { deleteAllMemory }`, nil)
	if res.Data["deleteAllMemory"] != float64(1) {
		t.Fatalf("hepsini sil: %+v", res)
	}
	res = query(t, h, u.ID, `mutation { deleteChatHistory }`, nil)
	if res.Data["deleteChatHistory"] != float64(1) {
		t.Fatalf("geçmişi sil: %+v", res)
	}
	if list, _, _ := st.ListConversations(ctx, u.ID, 10, ""); len(list) != 0 {
		t.Fatal("sohbetler silinmeli")
	}
}

func TestLimits(t *testing.T) {
	h, _, u, _ := setup(t, false)
	deep := `{ conversations { edges { node { id } } } ` + `a: me { id } }`
	if res := query(t, h, u.ID, deep, nil); len(res.Errors) > 0 {
		t.Fatalf("normal sorgu geçmeli: %+v", res.Errors)
	}
	// Parçalarla derinlik: sınır 8.
	frag := `query { conversations { edges { node { ...C } } } } fragment C on Conversation { id }`
	if res := query(t, h, u.ID, frag, nil); len(res.Errors) > 0 {
		t.Fatalf("parçalı sorgu geçmeli: %+v", res.Errors)
	}
	var sb strings.Builder
	sb.WriteString("{ ")
	for i := 0; i < 40; i++ {
		sb.WriteString("m" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `: messages(conversationId: "x", first: 100) { edges { node { id text toolCalls { id input } } } } `)
	}
	sb.WriteString("}")
	res := query(t, h, u.ID, sb.String(), nil)
	if len(res.Errors) == 0 || !strings.Contains(res.Errors[0].Message, "complexity") {
		t.Fatalf("karmaşıklık sınırı aşılmalı: %+v", res.Errors)
	}
	res = query(t, h, u.ID, `{ __schema { types { name } } }`, nil)
	if len(res.Errors) == 0 {
		t.Fatal("prod'da şema sorgulama kapalı olmalı")
	}
	hDev, _, uDev, _ := setup(t, true)
	if res := query(t, hDev, uDev.ID, `{ __schema { queryType { name } } }`, nil); len(res.Errors) > 0 {
		t.Fatalf("dev'de şema sorgulama açık olmalı: %+v", res.Errors)
	}
}

func TestDepthLimit(t *testing.T) {
	// Şema özyinelemesiz; sınırın çalıştığını düşük bir eşikle doğrula.
	h2 := NewHandler(&Resolver{Store: memstore.New()}, false)
	h2.Use(DepthLimit{Max: 2})
	res := query(t, h2, store.NewID(), `{ conversations { edges { node { id } } } }`, nil)
	if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "DEPTH_LIMIT_EXCEEDED" {
		t.Fatalf("derinlik sınırı: %+v", res.Errors)
	}
}
