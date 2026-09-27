package chat

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// ProtocolVersion istek ve olaylardaki "v" alanı.
const ProtocolVersion = 1

// Request POST /v1/chat gövdesi.
type Request struct {
	V              int          `json:"v"`
	AppVersion     string       `json:"appVersion"`
	ConversationID string       `json:"conversationId,omitempty"`
	Message        *MessageIn   `json:"message,omitempty"`
	ToolResults    []ToolResult `json:"toolResults,omitempty"`
	Events         []AppEvent   `json:"events,omitempty"`
	// Snapshot eski istemcilerin gönderdiği finans özeti: artık yok sayılır,
	// bağlamı sunucu kullanıcının verisinden kurar (geriye uyumluluk için
	// herhangi bir JSON kabul edilir).
	Snapshot json.RawMessage `json:"snapshot,omitempty"`
	Locale   string          `json:"locale"`
	// Tools istemcinin çizebildiği araç adları. Boşsa hepsi desteklenir sayılır.
	Tools []string `json:"tools"`
	// Intro kurulumdaki örnek mesaj (ilk çalıştırma çipi): kullanıcı başına bir
	// kez ücretsiz kotadan düşmez; sonrakiler normal sayılır.
	Intro bool `json:"intro,omitempty"`
}

// MessageIn kullanıcının yazdığı mesaj. Ek (fiş, ekstre) varsa metin boş
// olabilir; mesaj yine bir mesaj sayılır (kota).
type MessageIn struct {
	Text        string       `json:"text"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// Attachment kullanıcının eklediği belgenin telefonda okunmuş ve maskelenmiş
// metnidir (attachments.go). Görsel ya da dosya sunucuya hiç gelmez.
type Attachment struct {
	Kind   string `json:"kind"`   // document
	Source string `json:"source"` // camera | photo | file
	Pages  int    `json:"pages"`  // 1…10
	Text   string `json:"text"`   // en çok 30.000 karakter (rune)
}

// ToolResult bekleyen bir veri aracının sonucu (tool_request cevabı). Veri
// araçlarını artık sunucu hesaplar; yalnızca eski sürümde başlamış bir turu
// sürdüren istemciler gönderir.
type ToolResult struct {
	ToolUseID string          `json:"toolUseId"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"isError,omitempty"`
}

// AppEvent kullanıcının kartla yaptığı işlem.
type AppEvent struct {
	Type      string          `json:"type"` // card_confirmed | card_cancelled | undo
	ToolUseID string          `json:"toolUseId,omitempty"`
	Detail    json.RawMessage `json:"detail,omitempty"`
}

// Olay türleri (NDJSON, her satır bir JSON nesnesi, hepsinde v:1).
const (
	EventText        = "text"
	EventTool        = "tool"
	EventToolRequest = "tool_request"
	EventMemory      = "memory"
	EventUsage       = "usage"
	EventPing        = "ping"
	EventDone        = "done"
	EventError       = "error"
)

// done.stopReason değerleri.
const (
	StopEndTurn     = "end_turn"
	StopToolRequest = "tool_request"
	StopMaxTokens   = "max_tokens"
	StopRefusal     = "refusal"
	StopMaxSteps    = "max_steps"
	StopRecorded    = "recorded" // yalnızca olay kaydedildi, model çağrılmadı
	// StopToolRequest eski sürümün durma nedenidir: veri araçlarını artık sunucu
	// hesapladığı için yeni turlarda gelmez.
)

type textEvent struct {
	V     int    `json:"v"`
	Type  string `json:"type"`
	Delta string `json:"delta"`
}

type toolEvent struct {
	V     int             `json:"v"`
	Type  string          `json:"type"`
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type memoryEvent struct {
	V       int    `json:"v"`
	Type    string `json:"type"`
	Updated bool   `json:"updated"`
}

type usageEvent struct {
	V          int    `json:"v"`
	Type       string `json:"type"`
	Input      int64  `json:"input"`
	Output     int64  `json:"output"`
	CacheRead  int64  `json:"cacheRead"`
	CacheWrite int64  `json:"cacheWrite"`
}

type pingEvent struct {
	V    int    `json:"v"`
	Type string `json:"type"`
}

type doneEvent struct {
	V              int    `json:"v"`
	Type           string `json:"type"`
	MessageID      string `json:"messageId"`
	StopReason     string `json:"stopReason"`
	ConversationID string `json:"conversationId"`
}

type errorEvent struct {
	V       int    `json:"v"`
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// stream NDJSON yazıcısıdır: her olay tek satır, her satırdan sonra flush.
// Ping gorutini de yazdığı için kilitlidir.
type stream struct {
	mu     sync.Mutex
	w      http.ResponseWriter
	rc     *http.ResponseController
	last   time.Time
	failed bool
	closed bool
}

func startStream(w http.ResponseWriter) *stream {
	h := w.Header()
	h.Set("Content-Type", "application/x-ndjson; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	s := &stream{w: w, rc: http.NewResponseController(w), last: time.Now()}
	_ = s.rc.Flush()
	return s
}

// send bir olay yazar. Bağlantı koptuysa sessizce false döner.
func (s *stream) send(v any) bool {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed || s.closed {
		return false
	}
	_ = s.rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
	if _, err := s.w.Write(buf.Bytes()); err != nil {
		s.failed = true
		return false
	}
	if err := s.rc.Flush(); err != nil {
		s.failed = true
		return false
	}
	s.last = time.Now()
	return true
}

func (s *stream) text(delta string) bool {
	return s.send(textEvent{V: ProtocolVersion, Type: EventText, Delta: delta})
}

func (s *stream) tool(kind, id, name string, input json.RawMessage) bool {
	return s.send(toolEvent{V: ProtocolVersion, Type: kind, ID: id, Name: name, Input: input})
}

func (s *stream) memory() bool {
	return s.send(memoryEvent{V: ProtocolVersion, Type: EventMemory, Updated: true})
}

func (s *stream) usage(u usageEvent) bool {
	u.V, u.Type = ProtocolVersion, EventUsage
	return s.send(u)
}

func (s *stream) done(messageID, stopReason, conversationID string) bool {
	return s.send(doneEvent{V: ProtocolVersion, Type: EventDone, MessageID: messageID, StopReason: stopReason, ConversationID: conversationID})
}

func (s *stream) error(code, message string) bool {
	return s.send(errorEvent{V: ProtocolVersion, Type: EventError, Code: code, Message: message})
}

// pingLoop bağlantı sessiz kaldıkça ping yollar (düşünme sırasında da).
func (s *stream) pingLoop(every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every / 2)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.mu.Lock()
			idle := time.Since(s.last) >= every
			s.mu.Unlock()
			if idle {
				s.send(pingEvent{V: ProtocolVersion, Type: EventPing})
			}
		}
	}
}

func (s *stream) close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
}

func (s *stream) broken() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}
