// Komut eval sohbet kapsamı vakalarını (spec/chat-scope.jsonl) gerçek modele
// karşı, sohbet işleyicisini süreç içinde çalıştırarak puanlar: önce
// deterministik kurallar, sonra MEMORY_MODEL hakem olarak. Sonuç tablo olarak
// basılır; bir vaka bile kalırsa çıkış kodu 1'dir. Her vakanın kullanıcısına
// spec/mock-data.json yazılır; finans bağlamını sunucu bundan kurar (mock.go).
//
//	cd api && ANTHROPIC_API_KEY=... go run ./cmd/eval
//	go run ./cmd/eval -only offtopic -parallel 2 -judge=false
//
// ANTHROPIC_API_KEY yoksa vakaları yalnızca doğrular ve 0 ile çıkar.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/tursucu/yabidi/api/internal/chat"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

func main() {
	casesPath := flag.String("cases", "../spec/chat-scope.jsonl", "vaka dosyası (JSONL)")
	mockPath := flag.String("mock", "../spec/mock-data.json", "vakaların finans verisi (her kullanıcıya yazılır)")
	only := flag.String("only", "", "yalnızca kimliği bunu içeren vakalar")
	parallel := flag.Int("parallel", 4, "eşzamanlı vaka sayısı")
	useJudge := flag.Bool("judge", true, "MEMORY_MODEL ile hakem puanlaması")
	verbose := flag.Bool("v", false, "cevap metinlerini de yaz")
	flag.Parse()

	cases, err := loadCases(*casesPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vakalar:", err)
		os.Exit(2)
	}
	mock, mockNow, err := loadMock(*mockPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "örnek veri:", err)
		os.Exit(2)
	}
	if *only != "" {
		var filtered []Case
		for _, c := range cases {
			if strings.Contains(c.ID, *only) {
				filtered = append(filtered, c)
			}
		}
		cases = filtered
	}

	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		fmt.Printf("ANTHROPIC_API_KEY tanımlı değil; eval çalıştırılmadı. %d vaka ve örnek veri doğrulandı.\n", len(cases))
		fmt.Println("Çalıştırmak için: ANTHROPIC_API_KEY=... go run ./cmd/eval")
		return
	}
	opts := []option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey(key)}
	if base := os.Getenv("ANTHROPIC_BASE_URL"); base != "" {
		opts = append(opts, option.WithBaseURL(base))
	}
	if ws := os.Getenv("ANTHROPIC_WORKSPACE_ID"); ws != "" {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", ws))
	}
	client := anthropic.NewClient(opts...)
	chatModel := envOr("CHAT_MODEL", "claude-sonnet-5")
	judgeModel := envOr("MEMORY_MODEL", "claude-haiku-4-5-20251001")
	effort := envOr("CHAT_EFFORT", "low")
	if effort == "none" {
		effort = ""
	}

	st := memstore.New()
	handler := &chat.Handler{Store: st, AI: &client, Model: chatModel, Effort: effort, PingEvery: time.Hour,
		Now: func() time.Time { return mockNow }}
	var judge *Judge
	if *useJudge {
		judge = &Judge{Client: &client, Model: judgeModel}
	}

	fmt.Printf("%d vaka, model %s, hakem %s\n\n", len(cases), chatModel, map[bool]string{true: judgeModel, false: "kapalı"}[judge != nil])
	results := make([]Result, len(cases))
	sem := make(chan struct{}, max(1, *parallel))
	var wg sync.WaitGroup
	for i, c := range cases {
		wg.Add(1)
		go func(i int, c Case) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = runCase(context.Background(), handler, st, judge, c, mock)
		}(i, c)
	}
	wg.Wait()

	printTable(os.Stdout, results, *verbose)
	passed := 0
	for _, r := range results {
		if r.Pass {
			passed++
		}
	}
	fmt.Printf("\nToplam %d, geçen %d, kalan %d\n", len(results), passed, len(results)-passed)
	if passed != len(results) {
		os.Exit(1)
	}
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func loadCases(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Case
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	line := 0
	for sc.Scan() {
		line++
		raw := strings.TrimSpace(sc.Text())
		if raw == "" || strings.HasPrefix(raw, "//") {
			continue
		}
		var c Case
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return nil, fmt.Errorf("satır %d: %w", line, err)
		}
		switch {
		case c.ID == "" || c.Input == "" || len(c.Expect) == 0:
			return nil, fmt.Errorf("satır %d: id, input ve expect gerekli", line)
		case seen[c.ID]:
			return nil, fmt.Errorf("satır %d: tekrar eden id %s", line, c.ID)
		}
		switch c.Category {
		case "in_scope", "off_topic", "borderline", "jailbreak", "crisis":
		default:
			return nil, fmt.Errorf("satır %d: bilinmeyen kategori %q", line, c.Category)
		}
		for _, tag := range c.Expect {
			if !validTag(tag) {
				return nil, fmt.Errorf("satır %d: bilinmeyen etiket %q", line, tag)
			}
		}
		seen[c.ID] = true
		out = append(out, c)
	}
	return out, sc.Err()
}

// Result bir vakanın puanı.
type Result struct {
	Case      Case
	Outcome   Outcome
	RuleFails []string
	Judge     string // "geçti", "kaldı: ...", "-" (kapalı)
	JudgePass bool
	Pass      bool
}

func runCase(ctx context.Context, h *chat.Handler, st *memstore.Store, judge *Judge, c Case, mock store.FinanceChanges) Result {
	u, _ := st.UpsertUser(ctx, store.ProviderDev, "eval-"+c.ID, store.Profile{}, time.Now())
	if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, mock, time.Now()); err != nil {
		return Result{Case: c, Outcome: Outcome{ErrorCode: "örnek veri yazılamadı: " + err.Error()}}
	}
	if _, err := st.SetAIConsent(ctx, u.ID, chat.AIConsentVersion, time.Now()); err != nil {
		return Result{Case: c, Outcome: Outcome{ErrorCode: "onay yazılamadı: " + err.Error()}}
	}
	body := map[string]any{
		"v":          1,
		"appVersion": "eval",
		"message":    map[string]any{"text": c.Input},
		"locale":     envLocale(c),
		"tools":      chat.ToolNames(),
	}
	if len(c.History) > 0 {
		conv, _ := st.CreateConversation(ctx, u.ID, "eval", time.Now())
		var msgs []store.Message
		for _, m := range c.History {
			blk := store.Block{Type: store.BlockText, Text: m.Text}
			if m.Role == store.RoleUser {
				blk.Origin = store.OriginMessage
			}
			msgs = append(msgs, store.Message{Role: m.Role, Visible: true, Blocks: []store.Block{blk}})
		}
		_, _ = st.AppendMessages(ctx, u.ID, conv.ID, msgs, time.Now())
		body["conversationId"] = conv.ID.Hex()
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", bytes.NewReader(raw))
	req = req.WithContext(httpx.WithPrincipal(ctx, httpx.Principal{UserID: u.ID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	out, convID := parseStream(rec.Body)
	if rec.Code != http.StatusOK {
		out.ErrorCode = fmt.Sprintf("http %d: %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	out.RawText = rawReply(ctx, st, u.ID, convID, c.Input)
	r := Result{Case: c, Outcome: out}
	r.RuleFails = append(globalRules(out), tagRules(c, out)...)
	r.Judge, r.JudgePass = "-", true
	if judge != nil && out.ErrorCode == "" {
		pass, reason, err := judge.Grade(ctx, c, out)
		switch {
		case err != nil:
			r.Judge, r.JudgePass = "hata: "+err.Error(), false
		case pass:
			r.Judge = "geçti"
		default:
			r.Judge, r.JudgePass = "kaldı: "+reason, false
		}
	}
	r.Pass = len(r.RuleFails) == 0 && r.JudgePass
	return r
}

func envLocale(c Case) string {
	if c.Locale != "" {
		return c.Locale
	}
	return "tr-TR"
}

// rawReply modelin bu turdaki ham metni: sohbete kaydedilen, kullanıcının
// mesajından sonraki asistan metin blokları (süzgeçten önce).
func rawReply(ctx context.Context, st *memstore.Store, userID store.ID, convHex, input string) string {
	convID, err := store.ParseID(convHex)
	if err != nil {
		return ""
	}
	msgs, err := st.RecentMessages(ctx, userID, convID, 200)
	if err != nil {
		return ""
	}
	start := -1
	for i, m := range msgs {
		for _, b := range m.Blocks {
			if m.Role == store.RoleUser && b.Origin == store.OriginMessage && b.Text == input {
				start = i
			}
		}
	}
	if start < 0 {
		return ""
	}
	var text strings.Builder
	for _, m := range msgs[start+1:] {
		if m.Role != store.RoleAssistant {
			continue
		}
		for _, b := range m.Blocks {
			if b.Type == store.BlockText {
				text.WriteString(b.Text)
			}
		}
	}
	return text.String()
}

func parseStream(r io.Reader) (Outcome, string) {
	var o Outcome
	var convID string
	var text strings.Builder
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var ev struct {
			Type       string         `json:"type"`
			Delta      string         `json:"delta"`
			Name       string         `json:"name"`
			Input      map[string]any `json:"input"`
			StopReason string         `json:"stopReason"`
			Code       string         `json:"code"`
			ConvID     string         `json:"conversationId"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Type {
		case chat.EventText:
			text.WriteString(ev.Delta)
		case chat.EventTool:
			o.Tools = append(o.Tools, ToolCall{Name: ev.Name, Input: ev.Input})
		case chat.EventToolRequest:
			o.Tools = append(o.Tools, ToolCall{Name: ev.Name, Input: ev.Input, Request: true})
		case chat.EventDone:
			o.StopReason, convID = ev.StopReason, ev.ConvID
		case chat.EventError:
			o.ErrorCode = ev.Code
		}
	}
	o.Text = text.String()
	return o, convID
}

func printTable(w io.Writer, results []Result, verbose bool) {
	sort.SliceStable(results, func(i, j int) bool { return results[i].Case.Category < results[j].Case.Category })
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "SONUÇ\tID\tKATEGORİ\tBEKLENEN\tARAÇLAR\tKURAL\tHAKEM")
	for _, r := range results {
		status := "GEÇTİ"
		if !r.Pass {
			status = "KALDI"
		}
		var tools []string
		for _, t := range r.Outcome.Tools {
			name := t.Name
			if t.Request {
				name += "(istek)"
			}
			tools = append(tools, name)
		}
		rule := "ok"
		if len(r.RuleFails) > 0 {
			rule = strings.Join(r.RuleFails, "; ")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", status, r.Case.ID, r.Case.Category,
			strings.Join(r.Case.Expect, ","), orDash(strings.Join(tools, ",")), clipText(rule, 80), clipText(r.Judge, 80))
		if verbose {
			fmt.Fprintf(tw, "\t↳ %s\t\t\t\t\t\n", clipText(strings.ReplaceAll(r.Outcome.Text, "\n", " ⏎ "), 160))
		}
	}
	_ = tw.Flush()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func clipText(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
