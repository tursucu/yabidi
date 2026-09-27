package chat

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// ReportHandler POST /v1/chat/report: kullanıcı bir asistan cevabını bildirir
// (App Store 1.2 ve 4.7.1: yapay zeka içeriği için bildirim yolu). Mesajın
// metni gönderilmez; bildirim chatReports koleksiyonuna inceleme kuyruğu olarak
// yazılır (durum open) ve cevabın metni sunucudaki kayıttan kopyalanır.
// Ayrıca günlüğe "sohbet bildirimi" satırı düşer (uyarı için). Başka
// kullanıcının sohbeti "bulunamadı" döner. Yanıt 204.
type ReportHandler struct {
	Store  ReportStore
	Logger *slog.Logger
	Now    func() time.Time
}

// ReportStore bildirimin sohbetini doğrulamak, cevabın metnini okumak ve
// bildirimi yazmak için gereken depo yöntemleri.
type ReportStore interface {
	GetConversation(ctx context.Context, userID, convID store.ID) (store.Conversation, error)
	RecentMessages(ctx context.Context, userID, convID store.ID, limit int) ([]store.Message, error)
	CreateChatReport(ctx context.Context, r store.ChatReport) (store.ChatReport, error)
}

type reportRequest struct {
	V              int    `json:"v"`
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Reason         string `json:"reason"`
	Note           string `json:"note"`
	Locale         string `json:"locale"`
	AppVersion     string `json:"appVersion"`
}

// reportTextLimit bildirilen cevabın aranacağı son mesaj sayısı.
const reportTextLimit = 200

// ReportReasons bildirim nedenleri: yanlış bilgi, tavsiye, zararlı içerik, diğer.
var ReportReasons = map[string]bool{"wrong": true, "advice": true, "harmful": true, "other": true}

const maxReportNoteRunes = 500

func (h *ReportHandler) log() *slog.Logger {
	if h.Logger != nil {
		return h.Logger
	}
	return slog.Default()
}

func (h *ReportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req reportRequest
	if err := httpx.DecodeJSON(w, r, &req, 8<<10); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	if req.V != ProtocolVersion {
		httpx.WriteError(w, http.StatusBadRequest, "unsupported_version", "v 1 olmalı.")
		return
	}
	if !ReportReasons[req.Reason] {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "reason wrong, advice, harmful ya da other olmalı.")
		return
	}
	note := strings.TrimSpace(strings.ToValidUTF8(req.Note, ""))
	if utf8.RuneCountInString(note) > maxReportNoteRunes {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "Not en çok 500 karakter olabilir.")
		return
	}
	report := store.ChatReport{UserID: p.UserID, Reason: req.Reason, Note: note, Locale: normalizeLocale(req.Locale),
		AppVersion: clip(strings.TrimSpace(req.AppVersion), 64), CreatedAt: h.now()}
	if req.MessageID != "" {
		id, err := store.ParseID(req.MessageID)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "messageId geçersiz.")
			return
		}
		report.MessageID = &id
	}
	if req.ConversationID != "" {
		id, err := store.ParseID(req.ConversationID)
		if err == nil {
			_, err = h.Store.GetConversation(r.Context(), p.UserID, id)
		}
		if err == nil {
			report.ConversationID = &id
			report.Text = h.reportedText(r.Context(), p.UserID, id, report.MessageID)
		}
		switch {
		case err == nil:
		case errors.Is(err, store.ErrNotFound) || id.IsZero():
			httpx.WriteError(w, http.StatusNotFound, "not_found", "Sohbet bulunamadı.")
			return
		default:
			h.log().Error("bildirimin sohbeti okunamadı", "err", err, "requestId", httpx.GetRequestID(r.Context()))
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
			return
		}
	}
	saved, err := h.Store.CreateChatReport(r.Context(), report)
	if err != nil {
		h.log().Error("bildirim kaydedilemedi", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
		return
	}
	h.log().Warn("sohbet bildirimi", "reportId", saved.ID.Hex(), "userId", p.UserID.Hex(), "conversationId", req.ConversationID,
		"messageId", req.MessageID, "reason", req.Reason, "note", note, "requestId", httpx.GetRequestID(r.Context()))
	w.WriteHeader(http.StatusNoContent)
}

func (h *ReportHandler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// reportedText bildirilen cevabın metni: mesaj kimliğinin (done.messageId,
// turun son mesajı) bulunduğu turdaki asistan metinleri; kimlik yoksa son tur.
// Tur, kullanıcının yazdığı mesajdan sonraki asistan mesajlarıdır (araç
// sonuçları arada kalır). Okunamazsa boş; bildirim yine kaydedilir.
func (h *ReportHandler) reportedText(ctx context.Context, userID, convID store.ID, messageID *store.ID) string {
	msgs, err := h.Store.RecentMessages(ctx, userID, convID, reportTextLimit)
	if err != nil {
		h.log().Warn("bildirilen cevap okunamadı", "err", err)
		return ""
	}
	end := len(msgs) - 1
	if messageID != nil {
		end = slices.IndexFunc(msgs, func(m store.Message) bool { return m.ID == *messageID })
		if end < 0 {
			return ""
		}
	}
	var parts []string
	for i := end; i >= 0; i-- {
		m := msgs[i]
		// Turu kullanıcının mesajı başlatır: yazdığı metin ya da metinsiz eki (belge).
		if m.Role == store.RoleUser && slices.ContainsFunc(m.Blocks, func(b store.Block) bool {
			return b.Origin == store.OriginMessage || b.Origin == store.OriginDocument
		}) {
			break
		}
		if m.Role != store.RoleAssistant {
			continue
		}
		for j := len(m.Blocks) - 1; j >= 0; j-- {
			if b := m.Blocks[j]; b.Type == store.BlockText && strings.TrimSpace(b.Text) != "" {
				parts = append(parts, b.Text)
			}
		}
	}
	slices.Reverse(parts)
	return clip(strings.Join(parts, "\n\n"), 20000)
}

// clip metni en çok n karaktere keser.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
