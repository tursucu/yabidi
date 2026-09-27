// Package chat POST /v1/chat uç noktasıdır: kullanıcı mesajını Claude'a
// yollar ve cevabı application/x-ndjson olarak akıtır.
//
// Akış: istek → geçmiş (son ~20 mesaj) + yeni kullanıcı turu (anlık görüntü
// ve hafıza yalnızca bu turda) → model. Arayüz araçları (öneri kartları,
// özet kartları, çipler) istemciye "tool" olayıyla gider ve modele hemen
// {"status":"shown..."} sonucu verilir; model cümlesini bitirir. Veri araçları
// (query_transactions, simulate_debt_extra) akışı "tool_request" ile durdurur;
// istemci hesaplar ve toolResults ile yeniden çağırır.
//
// Finans bağlamı (anlık görüntü) sunucuda, kullanıcının saklanan verisinden
// ve saat diliminden kurulur (snapshot.go); istemcinin gönderdiği snapshot yok
// sayılır. Veri araçları da sunucuda hesaplanır (data_tools.go).
//
// Ekler (attachments.go): mesaj fiş ya da ekstrenin telefonda okunup
// maskelenmiş metnini taşıyabilir; metin kullanıcı turunda <document> bloğu
// olarak, güvenilmeyen veri diye işaretli gider.
//
// Kota: kullanıcının yazdığı her mesaj sayılır, ücretsiz planda aylık sınır
// vardır (quota.go); kapsam dışı mesajlar da kotadan düşer. Ekli mesaj da tek
// mesajdır.
package chat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tursucu/yabidi/api/internal/calc"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/ledger"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/textfmt"
)

// Store sohbetin ihtiyaç duyduğu depo yöntemleri: sohbetler, hafıza, finans
// verisi (bağlam ve veri araçları için), kota sayacı, yapay zeka onayı ve
// kurulumdaki örnek mesaj.
type Store interface {
	store.Chats
	ListMemory(ctx context.Context, userID store.ID) ([]store.MemoryItem, error)
	LedgerState(ctx context.Context, userID store.ID) (store.LedgerState, error)
	AssistantSettings(ctx context.Context, userID store.ID) (store.AssistantSettings, error)
	ClaimAIIntro(ctx context.Context, userID store.ID, now time.Time) (bool, error)
	quotaStore
}

// MemoryExtractor konuşmadan kısa bilgiler çıkarır (internal/memory).
type MemoryExtractor interface {
	Extract(ctx context.Context, userID, convID store.ID) (bool, error)
}

// Handler POST /v1/chat.
type Handler struct {
	Store     Store
	AI        *anthropic.Client // nil ise ai_unavailable
	Model     string
	Effort    string // boşsa gönderilmez
	MaxTokens int64
	Memory    MemoryExtractor
	// MemoryEvery kaç yeni kullanıcı turunda bir hafıza çıkarılır (0: kapalı).
	MemoryEvery  int64
	Logger       *slog.Logger
	Now          func() time.Time
	PingEvery    time.Duration
	MaxSteps     int
	HistoryLimit int
	LockTTL      time.Duration
	TurnTimeout  time.Duration
	// Rates kur tablosu; nil ise calc.PhoneRates (GraphQL görünümleriyle aynı).
	// Toplamlar kullanıcının taban para biriminde hesaplanır: Rates.In(profile.baseCurrency).
	Rates calc.Rates
	// Quota ücretsiz planın aylık mesaj sınırı; nil ise sayılmaz (testler, eval).
	Quota *Quota
}

const (
	// maxChatBody üç ekin (her biri en çok 30.000 karakter) kaçışlı JSON'una yeter.
	maxChatBody     = 1 << 20
	maxMessageRunes = 4000
	maxToolResults  = 8
	maxEvents       = 16
	maxEventDetail  = 2 << 10
	maxMemoryRunes  = 100
)

func (h *Handler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *Handler) log() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

func (h *Handler) withDefaults() Handler {
	c := *h
	if c.MaxTokens == 0 {
		c.MaxTokens = 8192
	}
	if c.PingEvery == 0 {
		c.PingEvery = 10 * time.Second
	}
	if c.MaxSteps == 0 {
		c.MaxSteps = 4
	}
	if c.HistoryLimit == 0 {
		c.HistoryLimit = 20
	}
	if c.TurnTimeout == 0 {
		c.TurnTimeout = 120 * time.Second
	}
	if c.LockTTL == 0 {
		c.LockTTL = c.TurnTimeout + time.Minute
	}
	return c
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cfg := h.withDefaults()
	h = &cfg
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req Request
	if err := httpx.DecodeJSON(w, r, &req, maxChatBody); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if code, msg := validateRequest(&req); code != "" {
		httpx.WriteError(w, http.StatusBadRequest, code, msg)
		return
	}
	locale := normalizeLocale(req.Locale)
	r = r.WithContext(withLocale(r.Context(), locale))
	tx := textsFor(locale)
	// Yapay zeka veri paylaşımı onayı yoksa hiçbir şey kaydedilmez, model çağrılmaz (consent.go).
	settings, err := h.Store.AssistantSettings(r.Context(), p.UserID)
	if err != nil {
		h.internal(w, r, "yapay zeka onayı okunamadı", err)
		return
	}
	if !consentValid(settings) {
		writeConsentRequired(w, locale)
		return
	}
	needsModel := req.Message != nil || len(req.ToolResults) > 0
	if needsModel && h.AI == nil {
		st := startStream(w)
		st.error("ai_unavailable", tx.AIUnavailable)
		return
	}

	ctx := r.Context()
	now := h.now()
	// Model çağrılacaksa bağlam kullanıcının saklanan verisinden kurulur; mesaj
	// sayılır (sınır dolduysa akış başlamadan 402).
	var book *calc.Book
	var charge *quotaCharge
	if needsModel {
		var err error
		if book, err = h.loadBook(ctx, p.UserID, now); err != nil {
			h.internal(w, r, "finans verisi okunamadı", err)
			return
		}
		// Plan (App Store aboneliği): Premium kotadan muaftır; ücretsiz planda Premium'a ait hesaplar kapalıdır
		// (birden çok borcun planı: anlık görüntü ve simulate_debt_extra; calc/limits.go). Kota yoksa (testler,
		// eval) plan da yoktur. Hak okunamazsa 500; ücretsiz sayılıp sessizce kilitlenmez.
		premium, err := h.Quota.premium(ctx, p.UserID)
		if err != nil {
			h.internal(w, r, "abonelik okunamadı", err)
			return
		}
		book.FreePlan = h.Quota != nil && !premium
		// Kurulumdaki örnek mesaj (ilk çalıştırma çipi, intro) kullanıcı başına bir kez kotadan düşmez.
		free := false
		if req.Message != nil && h.Quota != nil && req.Intro && settings.IntroUsedAt == nil {
			if free, err = h.Store.ClaimAIIntro(ctx, p.UserID, now); err != nil {
				h.internal(w, r, "örnek mesaj yazılamadı", err)
				return
			}
		}
		if req.Message != nil && h.Quota != nil && !free {
			if charge, ok = h.charge(w, r, p.UserID, book.Clock, locale, premium); !ok {
				return
			}
			defer func() { charge.settle(ctx, h) }()
		}
	}
	var conv store.Conversation
	if req.ConversationID != "" {
		id, err := store.ParseID(req.ConversationID)
		if err == nil {
			conv, err = h.Store.GetConversation(ctx, p.UserID, id)
		}
		if errors.Is(err, store.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "not_found", message(locale, "error.notFound"))
			return
		}
		if err != nil {
			h.internal(w, r, "sohbet okunamadı", err)
			return
		}
	} else {
		if len(req.ToolResults) > 0 || !needsModel {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "toolResults ve events için conversationId gerekli.")
			return
		}
		title := ""
		if req.Message != nil {
			title = store.Title(req.Message.Text)
		}
		var err error
		if conv, err = h.Store.CreateConversation(ctx, p.UserID, title, now); err != nil {
			h.internal(w, r, "sohbet açılamadı", err)
			return
		}
	}
	if err := h.Store.LockConversation(ctx, p.UserID, conv.ID, now.Add(h.LockTTL), now); err != nil {
		if errors.Is(err, store.ErrBusy) {
			httpx.WriteError(w, http.StatusConflict, "conversation_busy", message(locale, "error.conversationBusy"))
			return
		}
		h.internal(w, r, "sohbet kilitlenemedi", err)
		return
	}
	defer func() {
		_ = h.Store.UnlockConversation(context.WithoutCancel(ctx), p.UserID, conv.ID)
	}()

	history, err := h.Store.RecentMessages(ctx, p.UserID, conv.ID, h.HistoryLimit)
	if err != nil {
		h.internal(w, r, "geçmiş okunamadı", err)
		return
	}
	turn, err := buildUserTurn(history, &req, tx.DocumentNote)
	var te *turnError
	if errors.As(err, &te) {
		httpx.WriteError(w, http.StatusBadRequest, te.code, te.message)
		return
	}

	st := startStream(w)
	defer st.close()
	stopPing := make(chan struct{})
	defer close(stopPing)
	go st.pingLoop(h.PingEvery, stopPing)

	if !needsModel {
		// Yalnızca kart olayları: kaydet, model çağırma (kotadan düşmez).
		saved, err := h.Store.AppendMessages(ctx, p.UserID, conv.ID, []store.Message{turn}, now)
		if err != nil {
			h.log().Error("olay kaydedilemedi", "err", err)
			st.error("internal", message(locale, "error.saveFailed"))
			return
		}
		st.done(saved[0].ID.Hex(), StopRecorded, conv.ID.Hex())
		return
	}

	memory, err := h.Store.ListMemory(ctx, p.UserID)
	if err != nil {
		h.log().Warn("hafıza okunamadı", "err", err)
		memory = nil
	}
	snap := BuildSnapshot(book)
	specs := allowedTools(req.Tools)
	run := &turnRun{
		h: h, st: st, userID: p.UserID, conv: conv, locale: locale, tx: tx,
		currency: book.Rates.Base(),
		allowed:  map[string]bool{},
		cards:    cardTools(req.Tools),
		book:     book,
		vc:       vctx{Currency: snap.Currency, Locale: locale, Accounts: snapshotAccountNames(&snap)},
		system:   []anthropic.TextBlockParam{{Text: tx.System, CacheControl: anthropic.NewCacheControlEphemeralParam()}},
		tools:    toolParams(specs),
	}
	for _, s := range specs {
		run.allowed[s.Name] = true
	}
	for _, tu := range pendingToolUses(history) {
		for _, tr := range req.ToolResults {
			if tr.ToolUseID == tu.ID && projectionTools[tu.Name] {
				run.projection = true
			}
		}
	}
	runCtx, cancel := context.WithTimeout(ctx, h.TurnTimeout)
	defer cancel()
	attachments := 0
	if req.Message != nil {
		attachments = len(req.Message.Attachments)
	}
	h.log().Info("sohbet turu", "userId", p.UserID.Hex(), "conversationId", conv.ID.Hex(),
		"appVersion", req.AppVersion, "toolResults", len(req.ToolResults), "events", len(req.Events),
		"attachments", attachments)
	run.execute(runCtx, history, turn, &snap, memory)
	// Model hiç cevap veremediyse (hiçbir şey kaydedilmedi) sayım geri alınır.
	if !run.failed || !run.lastID.IsZero() {
		charge.keep()
	}
}

// loadBook kullanıcının türetilmiş finans hâlini (bakiyeler, borç takvimleri,
// tekrarlayanın sonraki tarihi, bu ayki birikim) ve saat dilimindeki takvimini
// kurar; GraphQL görünümleriyle aynı türetme (internal/ledger).
func (h *Handler) loadBook(ctx context.Context, userID store.ID, now time.Time) (*calc.Book, error) {
	raw, err := h.Store.LedgerState(ctx, userID)
	if err != nil {
		return nil, err
	}
	derived := ledger.Derive(userID, raw, now, h.Rates)
	// Toplamlar, anlık görüntü ve veri araçları kullanıcının taban para biriminde
	// (profile.baseCurrency; boşsa TRY). Bakiyeler hesabın kendi biriminde kalır.
	return calc.NewBook(derived.State, derived.Clock, h.Rates.In(derived.State.Profile.BaseCurrency)), nil
}

func (h *Handler) internal(w http.ResponseWriter, r *http.Request, what string, err error) {
	h.log().Error(what, "err", err, "requestId", httpx.GetRequestID(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", message(localeFrom(r.Context()), "error.internal"))
}

// validateRequest istemci hatalarını yakalar; boş kod geçerli demektir.
func validateRequest(req *Request) (string, string) {
	if req.V != ProtocolVersion {
		return "unsupported_version", "v 1 olmalı."
	}
	if req.Message == nil && len(req.ToolResults) == 0 && len(req.Events) == 0 {
		return "invalid_request", "message, toolResults ya da events gerekli."
	}
	if req.Message != nil {
		req.Message.Text = strings.TrimSpace(strings.ToValidUTF8(req.Message.Text, ""))
		n := utf8.RuneCountInString(req.Message.Text)
		if code, msg := validateAttachments(req.Message.Attachments); code != "" {
			return code, msg
		}
		// Ekli mesajda metin isteğe bağlıdır.
		if n == 0 && len(req.Message.Attachments) == 0 {
			return "invalid_request", "message.text boş olamaz."
		}
		if n > maxMessageRunes {
			return "message_too_long", "Mesaj en çok 4000 karakter olabilir."
		}
	}
	if len(req.ToolResults) > maxToolResults {
		return "invalid_request", "En çok 8 araç sonucu gönderilebilir."
	}
	for _, tr := range req.ToolResults {
		if tr.ToolUseID == "" || len(tr.ToolUseID) > 128 {
			return "invalid_request", "toolResults[].toolUseId gerekli."
		}
	}
	if len(req.Events) > maxEvents {
		return "invalid_request", "En çok 16 olay gönderilebilir."
	}
	for _, e := range req.Events {
		switch e.Type {
		case "card_confirmed", "card_cancelled", "undo":
		default:
			return "invalid_request", "events[].type card_confirmed, card_cancelled ya da undo olmalı."
		}
		if len(e.Detail) > maxEventDetail || len(e.ToolUseID) > 128 {
			return "invalid_request", "Olay çok büyük."
		}
	}
	if len(req.Tools) > 64 || len(req.AppVersion) > 64 || len(req.Locale) > 35 || len(req.ConversationID) > 64 {
		return "invalid_request", "Alan çok uzun."
	}
	return "", ""
}

// turnRun bir isteğin model döngüsüdür.
type turnRun struct {
	h      *Handler
	st     *stream
	userID store.ID
	conv   store.Conversation
	locale string
	tx     texts
	// currency kullanıcının taban para birimi (profil); tutar belirteçleri bununla.
	currency string
	allowed  map[string]bool
	// cards istemcinin kartını çizebildiği araçlar (veri aracının kartı yalnızca bunlara gider).
	cards map[string]bool
	// book kullanıcının finans hâli: veri araçları sunucuda bununla hesaplanır.
	book *calc.Book
	// failed tur bir hatayla bitti (istemcinin ayrılması sayılmaz).
	failed     bool
	vc         vctx
	system     []anthropic.TextBlockParam
	tools      []anthropic.ToolUnionParam
	transcript []store.Message // modele giden (bağlamlı)
	toSave     []store.Message // sonraki asistan mesajıyla birlikte saklanacaklar
	usage      store.Usage
	projection bool
	emitted    strings.Builder
	needSep    bool
	lastID     store.ID
}

func (t *turnRun) execute(ctx context.Context, history []store.Message, turn store.Message, snap *Snapshot, memory []store.MemoryItem) {
	transcript := sanitizeTranscript(append(append([]store.Message{}, history...), turn))
	last := len(transcript) - 1
	transcript[last] = withContext(transcript[last], t.contextBlock(snap, memory))
	t.transcript = transcript
	t.toSave = []store.Message{turn}

	for step := 0; step < t.h.MaxSteps; step++ {
		msg, err := t.streamStep(ctx)
		if err != nil {
			t.fail(ctx, err)
			return
		}
		u := store.Usage{
			Input:      msg.Usage.InputTokens,
			Output:     msg.Usage.OutputTokens,
			CacheRead:  msg.Usage.CacheReadInputTokens,
			CacheWrite: msg.Usage.CacheCreationInputTokens,
		}
		t.usage.Input += u.Input
		t.usage.Output += u.Output
		t.usage.CacheRead += u.CacheRead
		t.usage.CacheWrite += u.CacheWrite
		assistant := store.Message{
			Role:       store.RoleAssistant,
			Blocks:     fromMessage(msg),
			StopReason: string(msg.StopReason),
			Model:      string(msg.Model),
			Usage:      &u,
		}
		var results []store.Block
		// max_tokens ya da refusal ile kesilen turda araç çalıştırılmaz.
		if msg.StopReason == anthropic.StopReasonToolUse {
			results = t.handleTools(&assistant)
		}
		final := msg.StopReason != anthropic.StopReasonToolUse || len(results) == 0
		if final {
			t.finishText(&assistant, msg.StopReason)
		}
		assistant.Visible = hasText(assistant) || assistant.Appendix != "" || hasUITool(assistant)
		saved, err := t.h.Store.AppendMessages(ctx, t.userID, t.conv.ID, append(t.toSave, assistant), t.h.now())
		if err != nil {
			t.fail(ctx, err)
			return
		}
		t.lastID = saved[len(saved)-1].ID
		t.toSave = nil
		if final {
			t.finish(ctx, stopReason(msg.StopReason))
			return
		}
		resultMsg := store.Message{Role: store.RoleUser, Blocks: results}
		t.transcript = append(t.transcript, assistant, resultMsg)
		t.toSave = []store.Message{resultMsg}
	}
	t.finish(ctx, StopMaxSteps)
}

func stopReason(r anthropic.StopReason) string {
	switch {
	case r == anthropic.StopReasonMaxTokens:
		return StopMaxTokens
	case r == anthropic.StopReasonRefusal:
		return StopRefusal
	default:
		return StopEndTurn
	}
}

func hasUITool(m store.Message) bool {
	for _, b := range m.Blocks {
		if b.Type == store.BlockToolUse && (b.ToolKind == KindProposal || b.ToolKind == KindDisplay) && !b.AutoIsError {
			return true
		}
	}
	return false
}

// streamStep modeli bir kez çağırır ve metni süzgeçten geçirerek akıtır.
func (t *turnRun) streamStep(ctx context.Context) (anthropic.Message, error) {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(t.h.Model),
		MaxTokens: t.h.MaxTokens,
		System:    t.system,
		Tools:     t.tools,
		Messages:  toParams(t.transcript),
		Metadata:  anthropic.MetadataParam{UserID: anthropic.String(opaqueUserID(t.userID))},
	}
	if t.h.Effort != "" {
		params.OutputConfig = anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(t.h.Effort)}
	}
	stream := t.h.AI.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	var msg anthropic.Message
	filter := textfmt.NewFilterFor(t.locale, t.currency)
	kinds := map[int64]string{}
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return msg, err
		}
		switch ev.Type {
		case "content_block_start":
			kinds[ev.Index] = ev.ContentBlock.Type
		case "content_block_delta":
			if ev.Delta.Type == "text_delta" {
				t.emit(filter.Push(ev.Delta.Text))
			}
		case "content_block_stop":
			if kinds[ev.Index] == "text" {
				t.emit(filter.Flush())
				t.needSep = true
			}
		}
	}
	if err := stream.Err(); err != nil {
		return msg, err
	}
	t.emit(filter.Flush())
	return msg, nil
}

// emit metni gönderir; yeni bir metin bloğu önceki metinden paragrafla ayrılır.
func (t *turnRun) emit(s string) {
	if s == "" {
		return
	}
	if t.needSep {
		prev := t.emitted.String()
		if prev != "" && !endsWithSpace(prev) && !startsWithSpace(s) {
			s = "\n\n" + s
		}
		t.needSep = false
	}
	t.emitted.WriteString(s)
	t.st.text(s)
}

func startsWithSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

func endsWithSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}

// handleTools araç çağrılarını doğrular: arayüz araçlarını istemciye yollar,
// veri araçlarını sunucuda hesaplar ve modele gidecek sonuçları hazırlar.
func (t *turnRun) handleTools(assistant *store.Message) []store.Block {
	var results []store.Block
	for i := range assistant.Blocks {
		b := &assistant.Blocks[i]
		if b.Type != store.BlockToolUse {
			continue
		}
		spec, known := toolByName[b.Name]
		if !known || !t.allowed[b.Name] {
			b.ToolKind, b.AutoResult, b.AutoIsError = "unknown", resultUnsupported, true
			results = append(results, resultFor(*b))
			continue
		}
		b.ToolKind = spec.Kind
		normalized, errs := spec.normalize(json.RawMessage(b.Input), t.vc)
		if len(errs) > 0 {
			payload, _ := json.Marshal(map[string]any{"status": "invalid_input", "errors": errs})
			b.AutoResult, b.AutoIsError = string(payload), true
			results = append(results, resultFor(*b))
			t.h.log().Warn("araç girdisi geçersiz", "tool", b.Name, "errors", errs)
			continue
		}
		payload, err := json.Marshal(normalized)
		if err != nil {
			payload = []byte("{}")
		}
		b.ClientInput = string(payload)
		if spec.Kind == KindData {
			// Veri aracı sunucuda hesaplanır; sonuç modele hemen gider. Kartı
			// olan araç (simülasyon) istemci destekliyorsa tool olayıyla çizilir.
			result, card := runDataTool(t.book, b.Name, payload)
			b.AutoResult = result
			if card != nil && t.cards[b.Name] {
				if cardJSON, err := json.Marshal(card); err == nil {
					b.ClientInput = string(cardJSON)
					t.st.tool(EventTool, b.ID, b.Name, cardJSON)
				}
			}
			results = append(results, resultFor(*b))
			// Premium kapısındaki araç projeksiyon göstermez: uyarı cümlesi eklenmez.
			if _, locked := card.(premiumRequired); projectionTools[b.Name] && !locked {
				t.projection = true
			}
			continue
		}
		t.st.tool(EventTool, b.ID, b.Name, payload)
		b.AutoResult = resultShown
		if spec.Kind == KindProposal {
			b.AutoResult = resultAwaitingUser
		}
		results = append(results, resultFor(*b))
		// Borç kartı plan kilitliyken (ücretsiz plan, birden çok borç) projeksiyon göstermez.
		lockedPlan := b.Name == "show_debts" && t.book != nil && t.book.DebtPlanLocked()
		if projectionTools[b.Name] && !lockedPlan {
			t.projection = true
		}
	}
	return results
}

func resultFor(b store.Block) store.Block {
	return store.Block{Type: store.BlockToolResult, ToolUseID: b.ID, Content: b.AutoResult, IsError: b.AutoIsError}
}

// finishText son adımda sunucunun sabit eklerini yazar: kesilen (refusal)
// turda kısa bir yönlendirme, projeksiyon içeren turda uyarı cümlesi.
// Ekler modelin bloklarını değiştirmez; Appendix alanında saklanır.
func (t *turnRun) finishText(assistant *store.Message, reason anthropic.StopReason) {
	var appendix []string
	if reason == anthropic.StopReasonRefusal && strings.TrimSpace(t.emitted.String()) == "" {
		t.needSep = true
		t.emit(t.tx.Refusal)
		appendix = append(appendix, t.tx.Refusal)
	}
	if t.projection && reason != anthropic.StopReasonRefusal && !strings.Contains(t.emitted.String(), t.tx.Disclaimer) {
		t.needSep = true
		t.emit(t.tx.Disclaimer)
		appendix = append(appendix, t.tx.Disclaimer)
	}
	assistant.Appendix = strings.Join(appendix, "\n\n")
}

func (t *turnRun) finish(ctx context.Context, reason string) {
	t.maybeExtractMemory(ctx)
	t.st.usage(usageEvent{Input: t.usage.Input, Output: t.usage.Output, CacheRead: t.usage.CacheRead, CacheWrite: t.usage.CacheWrite})
	t.st.done(t.lastID.Hex(), reason, t.conv.ID.Hex())
}

func (t *turnRun) maybeExtractMemory(ctx context.Context) {
	if t.h.Memory == nil || t.h.MemoryEvery <= 0 {
		return
	}
	conv, err := t.h.Store.GetConversation(ctx, t.userID, t.conv.ID)
	if err != nil || conv.UserTurns-conv.ExtractedTurns < t.h.MemoryEvery {
		return
	}
	mctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	changed, err := t.h.Memory.Extract(mctx, t.userID, t.conv.ID)
	if err != nil {
		t.h.log().Warn("hafıza çıkarılamadı", "err", err)
		return
	}
	if changed {
		t.st.memory()
	}
}

// fail hatayı sınıflandırıp error olayı yollar. İstemci ayrıldıysa sessizdir.
func (t *turnRun) fail(ctx context.Context, err error) {
	if errors.Is(err, context.Canceled) && ctx.Err() != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return
	}
	t.failed = true
	code, msg := classify(err, t.locale)
	t.h.log().Error("sohbet hatası", "code", code, "err", err, "userId", t.userID.Hex())
	t.st.error(code, msg)
}

// classify hatayı akış hata koduna ve kullanıcının dilindeki metne çevirir.
func classify(err error, locale string) (string, string) {
	var apiErr *anthropic.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout", message(locale, "error.timeout")
	case errors.As(err, &apiErr):
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "ai_unavailable", textsFor(locale).AIUnavailable
		case http.StatusTooManyRequests:
			return "ai_rate_limited", message(locale, "error.busy")
		case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, 529:
			return "ai_overloaded", message(locale, "error.busy")
		default:
			return "ai_error", message(locale, "error.failed")
		}
	default:
		return "internal", message(locale, "error.internal")
	}
}

// contextBlock anlık görüntü ve hafızayı veri olarak işaretleyen metin bloğu.
func (t *turnRun) contextBlock(snap *Snapshot, memory []store.MemoryItem) string {
	var b strings.Builder
	// İngilizce istemle konuşulan dillerde cevap dili ve uyarı cümlesi (Türkçede boş).
	b.WriteString(languageContext(t.locale))
	b.WriteString("<finance_snapshot>\n")
	b.WriteString(snap.promptJSON())
	b.WriteString("\n</finance_snapshot>\n<user_memory note=\"")
	b.WriteString(t.tx.MemoryNote)
	b.WriteString("\">\n")
	n := 0
	for _, m := range memory {
		text := cleanFact(m.Text)
		if text == "" {
			continue
		}
		b.WriteString("- ")
		b.WriteString(text)
		b.WriteString("\n")
		n++
	}
	if n == 0 {
		b.WriteString(t.tx.MemoryEmpty + "\n")
	}
	b.WriteString("</user_memory>")
	return b.String()
}

// cleanFact hafıza satırını tek satıra indirir, etiket karakterlerini atar.
func cleanFact(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '<' || r == '>' {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxMemoryRunes {
		s = string(r[:maxMemoryRunes])
	}
	return s
}

// opaqueUserID Anthropic'e giden metadata.user_id: kimlik bilgisi içermeyen özet.
func opaqueUserID(id store.ID) string {
	sum := sha256.Sum256([]byte("yabidi:" + id.Hex()))
	return hex.EncodeToString(sum[:16])
}
