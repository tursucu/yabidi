package chat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Bir tool_use için sonuç hiç gelmediyse modele verilen yer tutucular.
const (
	resultCancelled   = `{"status":"cancelled","reason":"user_sent_new_message"}`
	resultMissing     = `{"status":"missing_result"}`
	resultUnavailable = `{"status":"unavailable"}`
)

// maxToolResultBytes istemcinin bir veri aracı sonucu için gönderebileceği en çok bayt.
const maxToolResultBytes = 16 << 10

// pendingToolUses geçmişin son mesajı tool_use içeren bir asistan mesajıysa
// o blokları döndürür (sonuçları henüz verilmemiş araçlar).
func pendingToolUses(history []store.Message) []store.Block {
	if len(history) == 0 {
		return nil
	}
	last := history[len(history)-1]
	if last.Role != store.RoleAssistant {
		return nil
	}
	var out []store.Block
	for _, b := range last.Blocks {
		if b.Type == store.BlockToolUse {
			out = append(out, b)
		}
	}
	return out
}

// turnError kullanıcı turunu kurarken çıkan istemci hatası (400).
type turnError struct {
	code, message string
}

func (e *turnError) Error() string { return e.code + ": " + e.message }

// buildUserTurn isteği saklanacak kullanıcı mesajına çevirir. Bekleyen
// tool_use varsa hepsinin sonucunu (istemciden, sunucunun kendi verdiğinden
// ya da iptal olarak) mesajın başına koyar. Ekler kullanıcının metninden önce
// <document> blokları olarak gelir (docNote bloğun veri notudur).
func buildUserTurn(history []store.Message, req *Request, docNote string) (store.Message, error) {
	pending := pendingToolUses(history)
	pendingByID := map[string]store.Block{}
	for _, b := range pending {
		pendingByID[b.ID] = b
	}
	results := map[string]ToolResult{}
	for _, tr := range req.ToolResults {
		b, ok := pendingByID[tr.ToolUseID]
		switch {
		case len(pending) == 0:
			return store.Message{}, &turnError{"no_pending_tool", "Bu sohbette sonuç bekleyen bir araç yok."}
		case !ok || b.ToolKind != KindData:
			return store.Message{}, &turnError{"unknown_tool_use", "toolUseId bekleyen bir veri aracına ait değil: " + tr.ToolUseID}
		case len(tr.Content) > maxToolResultBytes:
			return store.Message{}, &turnError{"tool_result_too_large", "Araç sonucu çok büyük."}
		}
		results[tr.ToolUseID] = tr
	}

	var blocks []store.Block
	for _, tu := range pending {
		res := store.Block{Type: store.BlockToolResult, ToolUseID: tu.ID}
		switch tr, ok := results[tu.ID]; {
		case ok:
			res.Content = compactJSON(tr.Content)
			res.IsError = tr.IsError
		case tu.AutoResult != "":
			res.Content, res.IsError = tu.AutoResult, tu.AutoIsError
		case len(req.ToolResults) > 0:
			res.Content, res.IsError = resultMissing, true
		default:
			res.Content = resultCancelled
		}
		blocks = append(blocks, res)
	}
	if ev := renderEvents(req.Events, history); ev != "" {
		blocks = append(blocks, store.Block{Type: store.BlockText, Text: ev, Origin: store.OriginEvents})
	}
	visible := false
	if req.Message != nil {
		// Uzun belge önce, kullanıcının cümlesi sonda.
		blocks = append(blocks, documentBlocks(req.Message.Attachments, docNote)...)
		if req.Message.Text != "" {
			blocks = append(blocks, store.Block{Type: store.BlockText, Text: req.Message.Text, Origin: store.OriginMessage})
		}
		visible = true
	}
	return store.Message{Role: store.RoleUser, Blocks: blocks, Visible: visible}, nil
}

func compactJSON(raw json.RawMessage) string {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil || buf.Len() == 0 {
		return "null"
	}
	return buf.String()
}

// renderEvents kart olaylarını modele okunur, veri olarak işaretli bir blok yapar.
func renderEvents(events []AppEvent, history []store.Message) string {
	if len(events) == 0 {
		return ""
	}
	names := map[string]string{}
	for _, m := range history {
		for _, b := range m.Blocks {
			if b.Type == store.BlockToolUse {
				names[b.ID] = b.Name
			}
		}
	}
	var sb strings.Builder
	sb.WriteString("<app_events>\n")
	for _, e := range events {
		sb.WriteString("- ")
		sb.WriteString(e.Type)
		if e.ToolUseID != "" {
			name := names[e.ToolUseID]
			if name == "" {
				name = "unknown"
			}
			fmt.Fprintf(&sb, " tool=%s id=%s", name, cleanName(e.ToolUseID))
		}
		if len(e.Detail) > 0 {
			var buf bytes.Buffer
			// HTML kaçışı: veri içindeki "<" etiket taklit edemez.
			if json.Compact(&buf, e.Detail) == nil {
				var v any
				if json.Unmarshal(buf.Bytes(), &v) == nil {
					if b, err := json.Marshal(v); err == nil {
						sb.WriteString(" detail=")
						sb.Write(b)
					}
				}
			}
		}
		sb.WriteString("\n")
	}
	sb.WriteString("</app_events>")
	return sb.String()
}

// sanitizeTranscript geçmişi API kurallarına uydurur: ilk mesaj kullanıcı,
// roller sırayla, her tool_use'un hemen ardından sonucu, yetim sonuç yok.
// Hata ya da yarım kalmış akışlardan sonra da geçerli bir dizi üretir.
func sanitizeTranscript(msgs []store.Message) []store.Message {
	// 1) Baştaki asistan mesajlarını ve yalnızca araç sonucu taşıyan kullanıcı mesajlarını at.
	start := -1
	for i, m := range msgs {
		if m.Role == store.RoleUser && hasText(m) {
			start = i
			break
		}
	}
	if start < 0 {
		// Pencerede kullanıcı metni yok (uzun araç döngüsü): geçerli bir
		// başlangıç için yer tutucu kullanıcı mesajı ekle.
		msgs = append([]store.Message{{Role: store.RoleUser,
			Blocks: []store.Block{{Type: store.BlockText, Text: "(önceki konuşma)"}}}}, msgs...)
		start = 0
	}
	var merged []store.Message
	for _, m := range msgs[start:] {
		if len(m.Blocks) == 0 {
			// Ör. yalnızca sunucu eki taşıyan (refusal) asistan mesajı: modele gitmez.
			continue
		}
		m.Blocks = append([]store.Block(nil), m.Blocks...)
		if n := len(merged); n > 0 && merged[n-1].Role == m.Role {
			merged[n-1].Blocks = mergeBlocks(merged[n-1], m)
			continue
		}
		merged = append(merged, m)
	}
	// 2) tool_use / tool_result eşlemesi.
	out := make([]store.Message, 0, len(merged))
	for i := 0; i < len(merged); i++ {
		m := merged[i]
		if m.Role == store.RoleUser {
			var prevUses []store.Block
			if n := len(out); n > 0 && out[n-1].Role == store.RoleAssistant {
				prevUses = toolUses(out[n-1])
			}
			m.Blocks = pairResults(prevUses, m.Blocks)
			if len(m.Blocks) == 0 {
				continue
			}
			if n := len(out); n > 0 && out[n-1].Role == store.RoleUser {
				out[n-1].Blocks = mergeBlocks(out[n-1], m)
				continue
			}
			out = append(out, m)
			continue
		}
		if n := len(out); n > 0 && out[n-1].Role == store.RoleAssistant {
			out[n-1].Blocks = mergeBlocks(out[n-1], m)
		} else {
			out = append(out, m)
		}
		// Ardından kullanıcı mesajı yoksa ve tool_use varsa sonuçları uydur.
		if uses := toolUses(out[len(out)-1]); len(uses) > 0 && (i+1 >= len(merged) || merged[i+1].Role != store.RoleUser) {
			out = append(out, store.Message{Role: store.RoleUser, Blocks: pairResults(uses, nil)})
		}
	}
	return out
}

func hasText(m store.Message) bool {
	for _, b := range m.Blocks {
		if b.Type == store.BlockText && strings.TrimSpace(b.Text) != "" {
			return true
		}
	}
	return false
}

func toolUses(m store.Message) []store.Block {
	var out []store.Block
	for _, b := range m.Blocks {
		if b.Type == store.BlockToolUse {
			out = append(out, b)
		}
	}
	return out
}

// pairResults kullanıcı bloklarını düzenler: önce önceki asistanın her
// tool_use'u için tam bir sonuç (sırasıyla), sonra diğer bloklar. Eşi
// olmayan sonuçlar atılır; eksik sonuçlar sunucunun verdiğiyle ya da
// "unavailable" ile doldurulur.
func pairResults(uses []store.Block, blocks []store.Block) []store.Block {
	byID := map[string]store.Block{}
	var rest []store.Block
	for _, b := range blocks {
		if b.Type == store.BlockToolResult {
			if _, dup := byID[b.ToolUseID]; !dup {
				byID[b.ToolUseID] = b
			}
			continue
		}
		rest = append(rest, b)
	}
	out := make([]store.Block, 0, len(uses)+len(rest))
	for _, u := range uses {
		if r, ok := byID[u.ID]; ok {
			out = append(out, r)
			continue
		}
		r := store.Block{Type: store.BlockToolResult, ToolUseID: u.ID, Content: resultUnavailable}
		if u.AutoResult != "" {
			r.Content, r.IsError = u.AutoResult, u.AutoIsError
		}
		out = append(out, r)
	}
	return append(out, rest...)
}

// mergeBlocks aynı roldeki iki ardışık mesajı birleştirir. Asistanda ikinci
// mesajın düşünme blokları atılır (yalnızca baştakiler geçerlidir).
func mergeBlocks(a, b store.Message) []store.Block {
	out := append([]store.Block(nil), a.Blocks...)
	for _, blk := range b.Blocks {
		if a.Role == store.RoleAssistant && (blk.Type == store.BlockThinking || blk.Type == store.BlockRedactedThinking) {
			continue
		}
		out = append(out, blk)
	}
	if a.Role == store.RoleUser {
		// Araç sonuçları her zaman önce gelir.
		var results, rest []store.Block
		for _, blk := range out {
			if blk.Type == store.BlockToolResult {
				results = append(results, blk)
			} else {
				rest = append(rest, blk)
			}
		}
		out = append(results, rest...)
	}
	return out
}

// withContext son kullanıcı mesajına bağlam bloğunu (anlık görüntü + hafıza)
// araç sonuçlarından hemen sonra ekler. Saklanan mesaj değişmez.
func withContext(m store.Message, context string) store.Message {
	blocks := make([]store.Block, 0, len(m.Blocks)+1)
	inserted := false
	for _, b := range m.Blocks {
		if !inserted && b.Type != store.BlockToolResult {
			blocks = append(blocks, store.Block{Type: store.BlockText, Text: context})
			inserted = true
		}
		blocks = append(blocks, b)
	}
	if !inserted {
		blocks = append(blocks, store.Block{Type: store.BlockText, Text: context})
	}
	m.Blocks = blocks
	return m
}

// toParams saklanan mesajları SDK parametrelerine çevirir. Son mesajın son
// bloğuna önbellek işareti konur (aynı istekteki araç döngüsü önekten okur).
func toParams(msgs []store.Message) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(msgs))
	for _, m := range msgs {
		var blocks []anthropic.ContentBlockParamUnion
		for _, b := range m.Blocks {
			switch b.Type {
			case store.BlockText:
				if strings.TrimSpace(b.Text) == "" {
					continue
				}
				blocks = append(blocks, anthropic.NewTextBlock(b.Text))
			case store.BlockThinking:
				if b.Signature == "" {
					continue
				}
				blocks = append(blocks, anthropic.NewThinkingBlock(b.Signature, b.Thinking))
			case store.BlockRedactedThinking:
				blocks = append(blocks, anthropic.NewRedactedThinkingBlock(b.Data))
			case store.BlockToolUse:
				input := json.RawMessage(b.Input)
				if !json.Valid(input) || len(bytes.TrimSpace(input)) == 0 || bytes.TrimSpace(input)[0] != '{' {
					input = json.RawMessage("{}")
				}
				blocks = append(blocks, anthropic.NewToolUseBlock(b.ID, input, b.Name))
			case store.BlockToolResult:
				blocks = append(blocks, anthropic.NewToolResultBlock(b.ToolUseID, b.Content, b.IsError))
			}
		}
		if len(blocks) == 0 {
			continue
		}
		if m.Role == store.RoleAssistant {
			out = append(out, anthropic.NewAssistantMessage(blocks...))
		} else {
			out = append(out, anthropic.NewUserMessage(blocks...))
		}
	}
	if n := len(out); n > 0 {
		content := out[n-1].Content
		if cc := content[len(content)-1].GetCacheControl(); cc != nil {
			*cc = anthropic.NewCacheControlEphemeralParam()
		}
	}
	return out
}

// fromMessage modelin cevabını saklanacak bloklara çevirir.
func fromMessage(msg anthropic.Message) []store.Block {
	var blocks []store.Block
	for _, c := range msg.Content {
		switch c.Type {
		case "text":
			if c.Text != "" {
				blocks = append(blocks, store.Block{Type: store.BlockText, Text: c.Text})
			}
		case "thinking":
			blocks = append(blocks, store.Block{Type: store.BlockThinking, Thinking: c.Thinking, Signature: c.Signature})
		case "redacted_thinking":
			blocks = append(blocks, store.Block{Type: store.BlockRedactedThinking, Data: c.Data})
		case "tool_use":
			input := string(c.Input)
			if !json.Valid(c.Input) {
				input = "{}"
			}
			blocks = append(blocks, store.Block{Type: store.BlockToolUse, ID: c.ID, Name: c.Name, Input: input})
		}
	}
	return blocks
}
