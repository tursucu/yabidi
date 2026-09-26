package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Profil fotoğrafı ve e-posta değişikliği uçları (docs/decisions/auth-and-notifications.md §1).

func send(t *testing.T, h http.Handler, method, path, token, contentType string, body []byte, header ...string) reply {
	t.Helper()
	var r io.Reader = http.NoBody
	if body != nil {
		r = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return reply{status: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}
}

// emailLogin e-postayla girer ve erişim token'ını döndürür.
func emailLogin(t *testing.T, h http.Handler, box *inbox, addr string) string {
	t.Helper()
	if r := call(t, h, "/v1/auth/email/start", "", map[string]any{"email": addr}); r.status != http.StatusNoContent {
		t.Fatalf("email/start: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/auth/email/verify", "", map[string]any{"email": addr, "code": box.get(addr)})
	if r.status != http.StatusOK {
		t.Fatalf("email/verify: %d %s", r.status, r.body)
	}
	return r.json(t)["accessToken"].(string)
}

func meOf(t *testing.T, h http.Handler, token string) map[string]any {
	t.Helper()
	res := gql(t, h, token, `{ me { id email emailVerified provider displayName givenName familyName photoVersion } }`, nil)
	if gqlCode(res) != nil {
		t.Fatalf("me: %v", res)
	}
	return res["data"].(map[string]any)["me"].(map[string]any)
}

func photoJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 180, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPhotoEndpoints(t *testing.T) {
	h, box, _, st := newTestServer(t, false)
	a := emailLogin(t, h, box, "ayse@ornek.com")
	b := emailLogin(t, h, box, "can@ornek.com")
	good := photoJPEG(t, 1000, 700)

	if r := send(t, h, http.MethodPut, "/v1/me/photo", "", "image/jpeg", good); r.status != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", r.status)
	}
	// Tür ve boyut denetimi.
	var pngBuf, gifBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 64, 64)))
	_ = gif.Encode(&gifBuf, image.NewPaletted(image.Rect(0, 0, 64, 64), color.Palette{color.Black}), nil)
	bad := []struct {
		name, contentType string
		body              []byte
		status            int
		code              string
	}{
		{"metin", "text/plain", []byte("merhaba"), http.StatusUnsupportedMediaType, "unsupported_image"},
		{"türsüz", "", good, http.StatusUnsupportedMediaType, "unsupported_image"},
		{"JPEG diye PNG", "image/jpeg", pngBuf.Bytes(), http.StatusUnsupportedMediaType, "unsupported_image"},
		{"GIF", "image/gif", gifBuf.Bytes(), http.StatusUnsupportedMediaType, "unsupported_image"},
		{"1 MB'tan büyük", "image/jpeg", append(append([]byte{}, good...), make([]byte, 1<<20)...), http.StatusRequestEntityTooLarge, "too_large"},
		{"bozuk JPEG", "image/jpeg", good[:len(good)/3], http.StatusBadRequest, "invalid_image"},
		{"çok küçük", "image/jpeg", photoJPEG(t, 16, 16), http.StatusBadRequest, "invalid_image"},
	}
	for _, c := range bad {
		if r := send(t, h, http.MethodPut, "/v1/me/photo", a, c.contentType, c.body); r.status != c.status || r.errCode(t) != c.code {
			t.Errorf("%s: %d %s", c.name, r.status, r.body)
		}
	}
	if me := meOf(t, h, a); me["photoVersion"] != nil {
		t.Fatalf("reddedilen yükleme yazılmamalı: %v", me)
	}

	// Geçerli yükleme: kare 512 JPEG, sürüm me'de.
	r := send(t, h, http.MethodPut, "/v1/me/photo", a, "image/jpeg; charset=binary", good)
	if r.status != http.StatusOK {
		t.Fatalf("yükleme: %d %s", r.status, r.body)
	}
	version, _ := r.json(t)["photoVersion"].(string)
	if len(version) != 16 || meOf(t, h, a)["photoVersion"] != version {
		t.Fatalf("sürüm: %q %v", version, meOf(t, h, a))
	}
	r = send(t, h, http.MethodGet, "/v1/me/photo", a, "", nil)
	if r.status != http.StatusOK || r.header.Get("Content-Type") != "image/jpeg" || r.header.Get("ETag") != `"`+version+`"` ||
		r.header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("indirme: %d %v", r.status, r.header)
	}
	img, err := jpeg.Decode(bytes.NewReader(r.body))
	if err != nil || img.Bounds().Dx() != 512 || img.Bounds().Dy() != 512 {
		t.Fatalf("saklanan resim kare 512 JPEG olmalı: %v %v", err, img.Bounds())
	}
	if r := send(t, h, http.MethodGet, "/v1/me/photo", a, "", nil, "If-None-Match", `"`+version+`"`); r.status != http.StatusNotModified || len(r.body) != 0 {
		t.Fatalf("304: %d", r.status)
	}
	// PNG de kabul edilir (JPEG'e çevrilir).
	var photoPNG bytes.Buffer
	_ = png.Encode(&photoPNG, image.NewRGBA(image.Rect(0, 0, 300, 300)))
	if r := send(t, h, http.MethodPut, "/v1/me/photo", b, "image/png", photoPNG.Bytes()); r.status != http.StatusOK {
		t.Fatalf("PNG: %d %s", r.status, r.body)
	}

	// Sahiplik: B yalnızca kendi fotoğrafını görür ve siler.
	if r := send(t, h, http.MethodGet, "/v1/me/photo", b, "", nil); r.status != http.StatusOK || bytes.Equal(r.body, send(t, h, http.MethodGet, "/v1/me/photo", a, "", nil).body) {
		t.Fatalf("B kendi fotoğrafını almalı: %d", r.status)
	}
	if r := send(t, h, http.MethodDelete, "/v1/me/photo", b, "", nil); r.status != http.StatusNoContent {
		t.Fatalf("B silme: %d", r.status)
	}
	if r := send(t, h, http.MethodGet, "/v1/me/photo", b, "", nil); r.status != http.StatusNotFound || r.errCode(t) != "not_found" {
		t.Fatalf("B'nin fotoğrafı silinmeli: %d", r.status)
	}
	if r := send(t, h, http.MethodGet, "/v1/me/photo", a, "", nil); r.status != http.StatusOK {
		t.Fatalf("B'nin silmesi A'yı etkilememeli: %d", r.status)
	}
	if meOf(t, h, b)["photoVersion"] != nil {
		t.Fatal("B'nin sürümü null olmalı")
	}
	// Silme tekrar çağrılabilir.
	if r := send(t, h, http.MethodDelete, "/v1/me/photo", b, "", nil); r.status != http.StatusNoContent {
		t.Fatalf("ikinci silme: %d", r.status)
	}

	// Hesap silinince fotoğraf da silinir; token artık geçmez.
	aID, _ := store.ParseID(meOf(t, h, a)["id"].(string))
	if res := gql(t, h, a, `mutation { deleteMyAccount }`, nil); gqlCode(res) != nil {
		t.Fatalf("hesap silme: %v", res)
	}
	if _, err := st.Photo(context.Background(), aID, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("hesap silinince fotoğraf silinmeli: %v", err)
	}
	if r := send(t, h, http.MethodGet, "/v1/me/photo", a, "", nil); r.status != http.StatusUnauthorized {
		t.Fatalf("silinen hesabın token'ı: %d", r.status)
	}
}

func TestEmailChangeRoutes(t *testing.T) {
	h, box, _, _ := newTestServer(t, true)
	tok := emailLogin(t, h, box, "ayse@ornek.com")
	emailLogin(t, h, box, "dolu@ornek.com")
	id := meOf(t, h, tok)["id"]

	if r := call(t, h, "/v1/me/email/start", "", map[string]any{"email": "yeni@ornek.com"}); r.status != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", r.status)
	}
	if r := call(t, h, "/v1/me/email/start", tok, map[string]any{"email": "Yeni@Ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("başvuru: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/me/email/verify", tok, map[string]any{"email": "yeni@ornek.com", "code": "12"}); r.errCode(t) != "code_invalid" {
		t.Fatalf("yanlış kod: %d %s", r.status, r.body)
	}
	r := call(t, h, "/v1/me/email/verify", tok, map[string]any{"email": "yeni@ornek.com", "code": box.change("yeni@ornek.com")})
	if r.status != http.StatusOK || r.json(t)["email"] != "yeni@ornek.com" || r.json(t)["emailVerified"] != true {
		t.Fatalf("doğrulama: %d %s", r.status, r.body)
	}
	if me := meOf(t, h, tok); me["email"] != "yeni@ornek.com" || me["provider"] != "EMAIL" {
		t.Fatalf("me: %v", me)
	}
	// Yeni adresle giriş aynı hesaba.
	if again := emailLogin(t, h, box, "yeni@ornek.com"); meOf(t, h, again)["id"] != id {
		t.Fatal("yeni adresle giriş aynı hesap olmalı")
	}
	// Başka e-posta hesabının adresi: kod doğrulanınca 409.
	if r := call(t, h, "/v1/me/email/start", tok, map[string]any{"email": "dolu@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("başvuru: %d %s", r.status, r.body)
	}
	r = call(t, h, "/v1/me/email/verify", tok, map[string]any{"email": "dolu@ornek.com", "code": box.change("dolu@ornek.com")})
	if r.status != http.StatusConflict || r.errCode(t) != "email_taken" {
		t.Fatalf("alınmış adres: %d %s", r.status, r.body)
	}
	if r := call(t, h, "/v1/me/email/start", tok, map[string]any{"email": "yeni@ornek.com"}); r.status != http.StatusBadRequest || r.errCode(t) != "email_unchanged" {
		t.Fatalf("aynı adres: %d %s", r.status, r.body)
	}
	// Geliştirici (Apple ve Google gibi sağlayıcı) kullanıcısında yalnızca iletişim adresi değişir.
	if r := call(t, h, "/v1/me/email/start", devToken, map[string]any{"email": "iletisim@ornek.com"}); r.status != http.StatusNoContent {
		t.Fatalf("dev başvuru: %d %s", r.status, r.body)
	}
	r = call(t, h, "/v1/me/email/verify", devToken, map[string]any{"email": "iletisim@ornek.com", "code": box.change("iletisim@ornek.com")})
	if r.status != http.StatusOK {
		t.Fatalf("dev doğrulama: %d %s", r.status, r.body)
	}
	if me := meOf(t, h, devToken); me["email"] != "iletisim@ornek.com" || me["emailVerified"] != true || me["provider"] != "DEV" {
		t.Fatalf("dev me: %v", me)
	}
}
