package memory

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

var now = time.Date(2026, 9, 26, 12, 0, 0, 0, time.UTC)

func TestSanitize(t *testing.T) {
	tomb := map[string]bool{store.FactHash("Evden çalışıyor"): true}
	in := []string{
		"Yaz tatili için biriktiriyor",
		"yaz tatili için biriktiriyor.",         // tekrar
		"Ayda 5.000 TL biriktiriyor",            // tutar
		"Kira artışı %25 olacak",                // oran
		"Maaşı 42500",                           // tutar (sayı)
		"2027'de evlenmeyi planlıyor",           // yıl kalabilir
		"3 çocuğu var",                          // küçük sayı kalabilir
		"Depresyon tedavisi görüyor",            // sağlık
		"Çığ yerine kartopu stratejisini seçti", // uygulama verisi
		"Evden çalışıyor",                       // silinmiş
		"  - Nakit kullanmayı <b>seviyor</b>  ",
		strings.Repeat("uzun ", 30),
		"",
	}
	got := Sanitize(in, tomb)
	want := []string{"Yaz tatili için biriktiriyor", "2027'de evlenmeyi planlıyor", "3 çocuğu var", "Nakit kullanmayı bseviyor/b"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("süzgeç:\n%v\nbeklenen:\n%v", got, want)
	}
	var many []string
	for i := 0; i < 30; i++ {
		many = append(many, "Bilgi "+string(rune('a'+i%26))+string(rune('a'+i/26)))
	}
	if n := len(Sanitize(many, nil)); n != MaxFacts {
		t.Fatalf("en çok %d bilgi: %d", MaxFacts, n)
	}
}

func seed(t *testing.T, st *memstore.Store) (store.User, store.Conversation) {
	t.Helper()
	ctx := context.Background()
	u, _ := st.UpsertUser(ctx, store.ProviderDev, "m", store.Profile{}, now)
	c, _ := st.CreateConversation(ctx, u.ID, "t", now)
	_, err := st.AppendMessages(ctx, u.ID, c.ID, []store.Message{
		{Role: store.RoleUser, Visible: true, Blocks: []store.Block{{Type: store.BlockText, Origin: store.OriginMessage, Text: "Haziranda yaz tatiline gideceğim, biriktiriyorum"}}},
		{Role: store.RoleAssistant, Visible: true, Blocks: []store.Block{{Type: store.BlockText, Text: "ASİSTAN METNİ hafızaya girmemeli"}}},
		{Role: store.RoleUser, Visible: true, Blocks: []store.Block{
			{Type: store.BlockText, Origin: store.OriginEvents, Text: "<app_events>card_confirmed</app_events>"},
			{Type: store.BlockText, Origin: store.OriginMessage, Text: "Ablam Ayşe'ye 2.800 TL borcum var"},
		}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	return u, c
}

func TestExtractUsesUserTurnsAndStructuredOutput(t *testing.T) {
	st := memstore.New()
	u, c := seed(t, st)
	ai := aitest.New(t, aitest.JSONText(`{"facts":["Haziranda yaz tatiline gidecek","Bir aile üyesine 2.800 TL borcu var","Bir aile üyesine borcu var"]}`))
	svc := &Service{Store: st, AI: ai.Client(), Model: "claude-haiku-4-5-20251001", Now: func() time.Time { return now }}
	changed, err := svc.Extract(context.Background(), u.ID, c.ID)
	if err != nil || !changed {
		t.Fatalf("çıkarım: %v %v", changed, err)
	}
	items, _ := st.ListMemory(context.Background(), u.ID)
	var texts []string
	for _, it := range items {
		texts = append(texts, it.Text)
	}
	if strings.Join(texts, "|") != "Haziranda yaz tatiline gidecek|Bir aile üyesine borcu var" {
		t.Fatalf("saklanan: %v", texts)
	}
	req := ai.Requests()[0]
	if req["model"] != "claude-haiku-4-5-20251001" {
		t.Fatalf("model: %v", req["model"])
	}
	format := req["output_config"].(map[string]any)["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil {
		t.Fatalf("yapılandırılmış çıktı: %v", format)
	}
	userText := aitest.AllText(aitest.Messages(req)[0])
	if strings.Contains(userText, "ASİSTAN METNİ") || strings.Contains(userText, "card_confirmed") {
		t.Fatal("yalnızca kullanıcının yazdığı metinler gitmeli")
	}
	if !strings.Contains(userText, "Ablam Ayşe'ye") {
		t.Fatal("kullanıcı metni modele gitmeli")
	}
	conv, _ := st.GetConversation(context.Background(), u.ID, c.ID)
	if conv.ExtractedTurns != conv.UserTurns {
		t.Fatalf("çıkarılan tur işaretlenmeli: %d/%d", conv.ExtractedTurns, conv.UserTurns)
	}
}

func TestDeletedFactNotReadded(t *testing.T) {
	st := memstore.New()
	u, c := seed(t, st)
	ctx := context.Background()
	_, _ = st.ReplaceMemory(ctx, u.ID, []string{"Haziranda yaz tatiline gidecek"}, nil, now)
	items, _ := st.ListMemory(ctx, u.ID)
	_, _ = st.DeleteMemoryItem(ctx, u.ID, items[0].ID, now)
	ai := aitest.New(t, aitest.JSONText(`{"facts":["Haziranda yaz tatiline gidecek"]}`))
	svc := &Service{Store: st, AI: ai.Client(), Model: "m"}
	changed, err := svc.Extract(ctx, u.ID, c.ID)
	if err != nil || changed {
		t.Fatalf("silinen bilgi geri gelmemeli: %v %v", changed, err)
	}
}

func TestHandler(t *testing.T) {
	st := memstore.New()
	u, c := seed(t, st)
	other, _ := st.UpsertUser(context.Background(), store.ProviderDev, "other", store.Profile{}, now)
	h := &Handler{Service: &Service{Store: st, Model: "m"}}
	call := func(userID store.ID, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/memory/extract", strings.NewReader(body))
		req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := call(u.ID, `{"conversationId":"`+c.ID.Hex()+`"}`); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("anahtarsız 503 bekleniyordu: %d", rec.Code)
	}
	ai := aitest.New(t, aitest.JSONText(`{"facts":["Nakit kullanmayı seviyor"]}`))
	h.Service.AI = ai.Client()
	if rec := call(other.ID, `{"conversationId":"`+c.ID.Hex()+`"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("başkasının sohbeti 404 olmalı: %d", rec.Code)
	}
	rec := call(u.ID, `{"conversationId":"`+c.ID.Hex()+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("durum: %d %s", rec.Code, rec.Body)
	}
	var resp struct {
		Updated bool `json:"updated"`
		Items   []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.Updated || len(resp.Items) != 1 || resp.Items[0].Text != "Nakit kullanmayı seviyor" {
		t.Fatalf("yanıt: %s", rec.Body)
	}
}
