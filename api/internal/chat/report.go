package chat

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// ReportHandler POST /v1/chat/report: kullanıcı bir asistan cevabını bildirir
// (App Store 1.2 ve 4.7: yapay zeka içeriği için bildirim yolu). Mesajın
// metni gönderilmez; bildirim sohbet ve mesaj kimliğiyle yapılandırılmış
// günlüğe "sohbet bildirimi" olarak yazılır, içerik sunucudaki kayıttan
// okunur. Başka kullanıcının sohbeti "bulunamadı" döner. Yanıt 204.
type ReportHandler struct {
	Store  ReportStore
	Logger *slog.Logger
}

// ReportStore bildirimin sohbetini doğrulamak için gereken depo yöntemi.
type ReportStore interface {
	GetConversation(ctx context.Context, userID, convID store.ID) (store.Conversation, error)
}

type reportRequest struct {
	V              int    `json:"v"`
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Reason         string `json:"reason"`
	Note           string `json:"note"`
}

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
	if req.MessageID != "" {
		if _, err := store.ParseID(req.MessageID); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "messageId geçersiz.")
			return
		}
	}
	if req.ConversationID != "" {
		id, err := store.ParseID(req.ConversationID)
		if err == nil {
			_, err = h.Store.GetConversation(r.Context(), p.UserID, id)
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
	h.log().Warn("sohbet bildirimi", "userId", p.UserID.Hex(), "conversationId", req.ConversationID,
		"messageId", req.MessageID, "reason", req.Reason, "note", note, "requestId", httpx.GetRequestID(r.Context()))
	w.WriteHeader(http.StatusNoContent)
}
