// Package aitest testler için Anthropic Messages API'sinin senaryolu bir
// sahtesidir (httptest). Akışlı istekler SSE, akışsız istekler JSON alır.
// Gerçek SDK bu sunucuya bağlanır; böylece döngü anahtarsız test edilir.
package aitest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Response sahte sunucunun bir cevabı.
type Response struct {
	// Status 0 ya da 200 ise başarılı cevap; diğerleri API hatası döndürür.
	Status int
	Events []Event // akışlı cevap
	Body   string  // akışsız cevap (JSON)
}

// Event bir SSE olayı.
type Event struct {
	Type string
	Data any
}

// Server senaryolu sahte API.
type Server struct {
	*httptest.Server
	t        testing.TB
	mu       sync.Mutex
	script   []Response
	requests []map[string]any
}

// New sunucuyu başlatır.
func New(t testing.TB, responses ...Response) *Server {
	s := &Server{t: t, script: responses}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// Push senaryoya cevap ekler.
func (s *Server) Push(r ...Response) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.script = append(s.script, r...)
}

// Requests gelen istek gövdeleri.
func (s *Server) Requests() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.requests...)
}

// Client bu sunucuya bağlı gerçek SDK istemcisi.
func (s *Server) Client() *anthropic.Client {
	c := anthropic.NewClient(
		option.WithoutEnvironmentDefaults(),
		option.WithBaseURL(s.URL),
		option.WithAPIKey("test-key"),
		option.WithMaxRetries(0),
	)
	return &c
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v1/messages" {
		http.Error(w, "bilinmeyen yol "+r.URL.Path, http.StatusNotFound)
		return
	}
	body, _ := io.ReadAll(r.Body)
	var req map[string]any
	_ = json.Unmarshal(body, &req)
	s.mu.Lock()
	s.requests = append(s.requests, req)
	if len(s.script) == 0 {
		s.mu.Unlock()
		s.t.Errorf("aitest: beklenmeyen model çağrısı (senaryo bitti)")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"api_error","message":"script empty"}}`)
		return
	}
	resp := s.script[0]
	s.script = s.script[1:]
	s.mu.Unlock()

	if resp.Status != 0 && resp.Status != http.StatusOK {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.Status)
		_, _ = fmt.Fprintf(w, `{"type":"error","error":{"type":"overloaded_error","message":"status %d"}}`, resp.Status)
		return
	}
	if resp.Body != "" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, resp.Body)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	flusher, _ := w.(http.Flusher)
	for _, ev := range resp.Events {
		data, _ := json.Marshal(ev.Data)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, data)
		if flusher != nil {
			flusher.Flush()
		}
	}
}

// Block bir içerik bloğu tarifi.
type Block struct {
	kind      string
	chunks    []string
	id, name  string
	signature string
}

// Text parçalar hâlinde akan metin bloğu.
func Text(chunks ...string) Block { return Block{kind: "text", chunks: chunks} }

// ToolUse girdisi parçalar hâlinde (input_json_delta) akan araç çağrısı.
func ToolUse(id, name string, jsonChunks ...string) Block {
	return Block{kind: "tool_use", id: id, name: name, chunks: jsonChunks}
}

// Thinking imzalı, metni gizli (display omitted) düşünme bloğu.
func Thinking(signature string) Block { return Block{kind: "thinking", signature: signature} }

var msgCounter struct {
	sync.Mutex
	n int
}

// Message bir akışlı cevabın SSE olaylarını üretir.
func Message(stopReason string, blocks ...Block) Response {
	msgCounter.Lock()
	msgCounter.n++
	id := fmt.Sprintf("msg_test_%d", msgCounter.n)
	msgCounter.Unlock()
	events := []Event{{Type: "message_start", Data: map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id": id, "type": "message", "role": "assistant", "model": "claude-sonnet-5",
			"content": []any{}, "stop_reason": nil, "stop_sequence": nil,
			"usage": map[string]any{"input_tokens": 120, "output_tokens": 1, "cache_creation_input_tokens": 30, "cache_read_input_tokens": 2000},
		},
	}}, {Type: "ping", Data: map[string]any{"type": "ping"}}}
	for i, b := range blocks {
		switch b.kind {
		case "text":
			events = append(events, Event{"content_block_start", map[string]any{"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "text", "text": ""}}})
			for _, c := range b.chunks {
				events = append(events, Event{"content_block_delta", map[string]any{"type": "content_block_delta", "index": i,
					"delta": map[string]any{"type": "text_delta", "text": c}}})
			}
		case "tool_use":
			events = append(events, Event{"content_block_start", map[string]any{"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "tool_use", "id": b.id, "name": b.name, "input": map[string]any{}}}})
			for _, c := range b.chunks {
				events = append(events, Event{"content_block_delta", map[string]any{"type": "content_block_delta", "index": i,
					"delta": map[string]any{"type": "input_json_delta", "partial_json": c}}})
			}
		case "thinking":
			events = append(events, Event{"content_block_start", map[string]any{"type": "content_block_start", "index": i,
				"content_block": map[string]any{"type": "thinking", "thinking": "", "signature": ""}}})
			events = append(events, Event{"content_block_delta", map[string]any{"type": "content_block_delta", "index": i,
				"delta": map[string]any{"type": "signature_delta", "signature": b.signature}}})
		}
		events = append(events, Event{"content_block_stop", map[string]any{"type": "content_block_stop", "index": i}})
	}
	events = append(events,
		Event{"message_delta", map[string]any{"type": "message_delta",
			"delta": map[string]any{"stop_reason": stopReason, "stop_sequence": nil},
			"usage": map[string]any{"output_tokens": 42}}},
		Event{"message_stop", map[string]any{"type": "message_stop"}},
	)
	return Response{Events: events}
}

// JSONText akışsız, tek metin bloklu cevap (yapılandırılmış çıktı testleri için).
func JSONText(text string) Response {
	b, _ := json.Marshal(map[string]any{
		"id": "msg_json", "type": "message", "role": "assistant", "model": "claude-haiku-4-5-20251001",
		"content":     []any{map[string]any{"type": "text", "text": text}},
		"stop_reason": "end_turn", "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 50, "output_tokens": 20},
	})
	return Response{Body: string(b)}
}

// Error API hatası (ör. 529 aşırı yük).
func Error(status int) Response { return Response{Status: status} }

// Messages istek gövdesindeki mesaj dizisi.
func Messages(req map[string]any) []map[string]any {
	raw, _ := req["messages"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, m := range raw {
		if mm, ok := m.(map[string]any); ok {
			out = append(out, mm)
		}
	}
	return out
}

// Blocks bir mesajın içerik blokları.
func Blocks(msg map[string]any) []map[string]any {
	raw, _ := msg["content"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, b := range raw {
		if bb, ok := b.(map[string]any); ok {
			out = append(out, bb)
		}
	}
	return out
}

// AllText bir mesajdaki tüm metin bloklarını birleştirir.
func AllText(msg map[string]any) string {
	var sb strings.Builder
	for _, b := range Blocks(msg) {
		if b["type"] == "text" {
			sb.WriteString(fmt.Sprint(b["text"]))
		}
	}
	return sb.String()
}
