package memory

import (
	"errors"
	"net/http"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Handler POST /v1/chat/memory/extract.
//
// Gövde {conversationId}. Yanıt {updated, items:[{id,text}]}. İstemci bunu
// sohbetten çıkarken çağırabilir; sohbet ucu da birkaç turda bir kendisi çalıştırır.
type Handler struct {
	Service *Service
}

type extractRequest struct {
	ConversationID string `json:"conversationId"`
}

type itemJSON struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

type extractResponse struct {
	Updated bool       `json:"updated"`
	Items   []itemJSON `json:"items"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	var req extractRequest
	if err := httpx.DecodeJSON(w, r, &req, 4<<10); err != nil {
		httpx.WriteDecodeError(w, err)
		return
	}
	convID, err := store.ParseID(req.ConversationID)
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Sohbet bulunamadı.")
		return
	}
	updated, err := h.Service.Extract(r.Context(), p.UserID, convID)
	switch {
	case errors.Is(err, ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "ai_unavailable", "Asistan şu an kullanılamıyor.")
		return
	case errors.Is(err, store.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Sohbet bulunamadı.")
		return
	case err != nil:
		h.Service.log().Error("hafıza çıkarımı", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusBadGateway, "ai_error", "Hafıza şu an güncellenemedi.")
		return
	}
	items, err := h.Service.Store.ListMemory(r.Context(), p.UserID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
		return
	}
	resp := extractResponse{Updated: updated, Items: []itemJSON{}}
	for _, it := range items {
		resp.Items = append(resp.Items, itemJSON{ID: it.ID.Hex(), Text: it.Text, CreatedAt: it.CreatedAt})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
