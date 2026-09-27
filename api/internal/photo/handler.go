package photo

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Store uçların depo ihtiyacı: fotoğraflar ve kullanıcının hâlâ var olduğu.
type Store interface {
	store.Photos
	GetUser(ctx context.Context, userID store.ID) (store.User, error)
}

// Handler oturumdaki kullanıcının fotoğraf uçlarıdır (RequireAuth arkasında):
//
//	GET    /v1/me/photo  200 image/jpeg, ETag "<sürüm>"; If-None-Match eşleşirse 304; fotoğraf yoksa 404
//	PUT    /v1/me/photo  gövde JPEG ya da PNG (Content-Type), en çok 1 MB → 200 {"photoVersion"}
//	DELETE /v1/me/photo  204; fotoğraf yoksa da
//
// Başka kullanıcının fotoğrafına giden yol yoktur. Yanıt önbelleğe yazılmaz
// (Cache-Control: private, no-store); uygulama resmi yalnızca bellekte tutar
// ve me.photoVersion değişince yeniden indirir.
type Handler struct {
	Store  Store
	Now    func() time.Time
	Logger *slog.Logger
}

// UploadResponse PUT yanıtı.
type UploadResponse struct {
	PhotoVersion string `json:"photoVersion"`
}

// Get resmi sunar.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := h.principal(w, r)
	if !ok {
		return
	}
	photo, err := h.Store.Photo(r.Context(), p.UserID, true)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !photo.HasImage()) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Profil fotoğrafı yok.")
		return
	}
	if err != nil {
		h.internal(w, r, "fotoğraf okunamadı", err)
		return
	}
	etag := `"` + photo.Version + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-store")
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(photo.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(photo.Data)
}

// Put yüklenen resmi kare JPEG'e çevirip saklar; kullanıcının seçimidir (Google'ın fotoğrafı bir daha yazılmaz).
func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	p, ok := h.principal(w, r)
	if !ok {
		return
	}
	declared, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if declared != "image/jpeg" && declared != "image/png" {
		unsupported(w)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			tooLarge(w)
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "Fotoğraf okunamadı.")
		return
	}
	if Sniff(data) != declared {
		unsupported(w)
		return
	}
	img, err := Normalize(data)
	switch {
	case errors.Is(err, ErrUnsupported):
		unsupported(w)
		return
	case errors.Is(err, ErrTooLarge):
		tooLarge(w)
		return
	case errors.Is(err, ErrInvalid):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_image",
			"Fotoğraf okunamadı. Kenarları 32 ile 4096 piksel arasında bir JPEG ya da PNG seç.")
		return
	case err != nil:
		h.internal(w, r, "fotoğraf kodlanamadı", err)
		return
	}
	photo := store.Photo{UserID: p.UserID, Data: img, ContentType: ContentType, Version: store.PhotoVersion(img),
		Source: store.PhotoSourceUser, UpdatedAt: h.now()}
	if _, err := h.Store.PutPhoto(r.Context(), photo); err != nil {
		h.internal(w, r, "fotoğraf yazılamadı", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, UploadResponse{PhotoVersion: photo.Version})
}

// Delete fotoğrafı kaldırır; karar saklanır (Google'ın fotoğrafı bir daha yazılmaz).
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	p, ok := h.principal(w, r)
	if !ok {
		return
	}
	if err := h.Store.RemovePhoto(r.Context(), p.UserID, h.now()); err != nil {
		h.internal(w, r, "fotoğraf silinemedi", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// principal çağıranı ve kaydının hâlâ var olduğunu denetler: silinmiş hesabın
// süresi dolmamış erişim token'ı 401 alır (istemci oturumu kapatır).
func (h *Handler) principal(w http.ResponseWriter, r *http.Request) (httpx.Principal, bool) {
	p, ok := httpx.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		return httpx.Principal{}, false
	}
	if _, err := h.Store.GetUser(r.Context(), p.UserID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
		} else {
			h.internal(w, r, "kullanıcı okunamadı", err)
		}
		return httpx.Principal{}, false
	}
	return p, true
}

func unsupported(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusUnsupportedMediaType, "unsupported_image", "Fotoğraf JPEG ya da PNG olmalı.")
}

func tooLarge(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusRequestEntityTooLarge, "too_large", "Fotoğraf en çok 1 MB olabilir.")
}

func (h *Handler) internal(w http.ResponseWriter, r *http.Request, msg string, err error) {
	h.log().Error(msg, "err", err, "requestId", httpx.GetRequestID(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
}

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
