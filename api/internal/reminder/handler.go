package reminder

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/jobs"
)

// DevHandler POST /v1/dev/notifications/run: çağıranın zamanlı işlerini ve
// hatırlatmalarını hemen çalıştırır, yapılanı döndürür. Yalnızca APP_ENV=dev'de
// bağlanır, oturum ister. Gövde isteğe bağlıdır:
// {"now":"2026-10-09T09:05:00+03:00"} ("şimdi" yerine geçer). Tekillik
// geçerlidir: aynı an ikinci kez boş döner.
type DevHandler struct {
	Scheduler *Scheduler
}

type devRequest struct {
	Now string `json:"now"`
}

type devReminder struct {
	Key            string    `json:"key"`
	At             time.Time `json:"at"`
	Kind           string    `json:"kind"`
	Tone           string    `json:"tone"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Link           string    `json:"link"`
	NotificationID string    `json:"notificationId"`
	Devices        int       `json:"devices"`
	Pushed         int       `json:"pushed"`
}

type devResponse struct {
	Now       time.Time     `json:"now"`
	Generated []devReminder `json:"generated"`
	Jobs      []jobs.Done   `json:"jobs"`
}

func (h *DevHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "İstek gövdesi okunamadı.")
		return
	}
	now := h.Scheduler.now()
	if strings.TrimSpace(string(raw)) != "" {
		var req devRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "İstek gövdesi geçerli JSON değil.")
			return
		}
		if req.Now != "" {
			t, err := time.Parse(time.RFC3339, req.Now)
			if err != nil {
				httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "now RFC 3339 zaman olmalı.")
				return
			}
			now = t
		}
	}
	results, done, err := h.Scheduler.runUser(r.Context(), p.UserID, now)
	if err != nil {
		h.Scheduler.log().Error("dev hatırlatma", "err", err, "requestId", httpx.GetRequestID(r.Context()))
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
		return
	}
	resp := devResponse{Now: now.UTC(), Generated: []devReminder{}, Jobs: done}
	if resp.Jobs == nil {
		resp.Jobs = []jobs.Done{}
	}
	for _, res := range results {
		resp.Generated = append(resp.Generated, devReminder{
			Key: res.Key, At: res.At.UTC(), Kind: res.Kind, Tone: res.Tone, Title: res.Title, Body: res.Body, Link: res.Link,
			NotificationID: res.NotificationID, Devices: res.Devices, Pushed: res.Pushed,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
