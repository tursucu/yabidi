// Package httpx ortak HTTP ara katmanlarını ve yardımcılarını içerir:
// istek kimliği, panik kurtarma, erişim logu, güvenlik başlıkları, kimlik
// doğrulama, basit hız sınırı ve JSON yardımcıları. CORS kapalıdır: hiçbir
// CORS başlığı yazılmaz, tarayıcıdan başka kökenli çağrı yapılamaz.
package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

type ctxKey int

const (
	requestIDKey ctxKey = iota
	principalKey
)

// Principal doğrulanmış çağırandır.
type Principal struct {
	UserID    store.ID
	Provider  string
	SessionID store.ID // dev token'da boş
}

// Authenticator Bearer token'ı doğrular.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (Principal, error)
}

// ErrAuthUnavailable token doğrulanamadı çünkü depo yanıt vermedi (token
// geçersiz değil). RequireAuth bunu 401 yerine 503 unavailable yapar.
var ErrAuthUnavailable = errors.New("httpx: kimlik şu an doğrulanamıyor")

// Chain ara katmanları dıştan içe sarar: Chain(h, a, b) = a(b(h)).
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// RequestID gelen X-Request-ID uygunsa onu, değilse yenisini kullanır.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validRequestID(id) {
			buf := make([]byte, 12)
			_, _ = rand.Read(buf)
			id = hex.EncodeToString(buf)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// GetRequestID bağlamdaki istek kimliği.
func GetRequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// Recover paniği 500'e çevirir ve yığınla loglar.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					if v == http.ErrAbortHandler {
						panic(v)
					}
					logger.Error("panik", "requestId", GetRequestID(r.Context()), "panic", v, "stack", string(debug.Stack()))
					WriteError(w, http.StatusInternalServerError, "internal", "Beklenmeyen bir hata oldu.")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// statusWriter durumu ve yazılan baytı yakalar; Unwrap sayesinde
// http.ResponseController (Flush, SetWriteDeadline) alttaki yazıcıya ulaşır.
type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// AccessLog yöntem, yol, durum ve süreyi loglar. Başlık ve gövde loglanmaz
// (token ve kişisel veri sızmasın diye).
func AccessLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			holder := &principalHolder{}
			next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), principalHolderKey{}, holder)))
			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"bytes", sw.bytes,
				"durationMs", time.Since(start).Milliseconds(),
				"requestId", GetRequestID(r.Context()),
			}
			if !holder.p.UserID.IsZero() {
				attrs = append(attrs, "userId", holder.p.UserID.Hex())
			}
			logger.Info("istek", attrs...)
		})
	}
}

type principalHolderKey struct{}

type principalHolder struct{ p Principal }

// SecurityHeaders API yanıtları için temel başlıklar.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// RequireAuth "Authorization: Bearer <token>" ister.
func RequireAuth(a Authenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r)
			if !ok {
				w.Header().Set("WWW-Authenticate", `Bearer realm="yabidi"`)
				WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum gerekli.")
				return
			}
			p, err := a.Authenticate(r.Context(), token)
			if errors.Is(err, ErrAuthUnavailable) {
				WriteError(w, http.StatusServiceUnavailable, "unavailable", "Şu an doğrulanamıyor. Biraz sonra tekrar dene.")
				return
			}
			if err != nil {
				w.Header().Set("WWW-Authenticate", `Bearer realm="yabidi", error="invalid_token"`)
				WriteError(w, http.StatusUnauthorized, "unauthorized", "Oturum geçersiz ya da süresi dolmuş.")
				return
			}
			if holder, ok := r.Context().Value(principalHolderKey{}).(*principalHolder); ok {
				holder.p = p
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}

// BearerToken başlıktan token'ı çıkarır.
func BearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 4096 {
		return "", false
	}
	return token, true
}

// WithPrincipal bağlama çağıranı ekler (testler ve eval de kullanır).
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

// PrincipalFrom bağlamdaki çağıranı döndürür.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok && !p.UserID.IsZero()
}

// ClientIP bağlantının uzak adresidir. Vekil başlıklarına güvenilmez
// (v0'da ters vekil yok; eklenirse burası güncellenir).
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ErrorBody hata yanıtı biçimidir: {"error":{"code":"...","message":"..."}}.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail hata kodu ve açıklaması.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON JSON yanıt yazar.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// WriteError standart hata yanıtı yazar.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// ErrBodyTooLarge gövde sınırı aşıldı.
var ErrBodyTooLarge = errors.New("gövde çok büyük")

// DecodeJSON gövdeyi sınırla okur ve tek bir JSON değeri bekler.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return ErrBodyTooLarge
		}
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("gövdede fazladan veri var")
	}
	return nil
}

// WriteDecodeError DecodeJSON hatasını uygun yanıta çevirir.
func WriteDecodeError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrBodyTooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, "too_large", "İstek gövdesi çok büyük.")
		return
	}
	WriteError(w, http.StatusBadRequest, "invalid_request", "İstek gövdesi geçerli JSON değil.")
}
