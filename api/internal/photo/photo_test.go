package photo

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
	"strings"
	"testing"
	"time"
)

// solid w×h resim; left ve right genişliğindeki kenar şeritleri edge renginde.
func banded(w, h, band int, center, edge color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := center
			if x < band || x >= w-band {
				c = edge
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodeJPEG(t *testing.T, data []byte) image.Image {
	t.Helper()
	if Sniff(data) != "image/jpeg" {
		t.Fatalf("çıktı JPEG olmalı: %q", Sniff(data))
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func near(c color.Color, r, g, b uint8) bool {
	cr, cg, cb, _ := c.RGBA()
	d := func(a uint32, want uint8) bool { v := int(a>>8) - int(want); return v > -24 && v < 24 }
	return d(cr, r) && d(cg, g) && d(cb, b)
}

func TestNormalizeCropsScalesAndReencodes(t *testing.T) {
	blue, red := color.RGBA{0, 0, 255, 255}, color.RGBA{255, 0, 0, 255}
	// 1200×900: ortadaki 900×900 kare mavi, kenarlardaki 150'şer piksel kırmızı (kırpılmalı).
	out, err := Normalize(encodeJPEG(t, banded(1200, 900, 150, blue, red)))
	if err != nil {
		t.Fatal(err)
	}
	img := decodeJPEG(t, out)
	if img.Bounds().Dx() != Size || img.Bounds().Dy() != Size {
		t.Fatalf("boyut: %v", img.Bounds())
	}
	for _, p := range []image.Point{{0, 0}, {Size - 1, 0}, {Size / 2, Size / 2}, {0, Size - 1}, {Size - 1, Size - 1}} {
		if c := img.At(p.X, p.Y); !near(c, 0, 0, 255) {
			t.Fatalf("%v kırpılmış karede mavi olmalı: %v", p, c)
		}
	}
	// Tam katlı (1024) ve kesirli (700) küçültme de Size verir.
	for _, side := range []int{1024, 700, 4096} {
		out, err := Normalize(encodePNG(t, banded(side, side, 0, blue, red)))
		if err != nil {
			t.Fatalf("%d: %v", side, err)
		}
		if b := decodeJPEG(t, out).Bounds(); b.Dx() != Size || b.Dy() != Size {
			t.Fatalf("%d: %v", side, b)
		}
	}
	// Küçük resim büyütülmez; saydam alan beyaz olur.
	small := image.NewNRGBA(image.Rect(0, 0, 100, 80))
	out, err = Normalize(encodePNG(t, small))
	if err != nil {
		t.Fatal(err)
	}
	img = decodeJPEG(t, out)
	if img.Bounds().Dx() != 80 || img.Bounds().Dy() != 80 || !near(img.At(40, 40), 255, 255, 255) {
		t.Fatalf("küçük saydam resim: %v %v", img.Bounds(), img.At(40, 40))
	}
}

func TestNormalizeStripsMetadata(t *testing.T) {
	src := encodeJPEG(t, banded(600, 600, 0, color.RGBA{10, 200, 10, 255}, color.Black))
	// SOI'den hemen sonra konum bilgisi taşıyan bir APP1 (Exif) bölümü.
	payload := []byte("Exif\x00\x00GPSLatitude 41.0082 GPSLongitude 28.9784")
	seg := append([]byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	withExif := append(append(append([]byte{}, src[:2]...), seg...), src[2:]...)
	out, err := Normalize(withExif)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("Exif")) || bytes.Contains(out, []byte("GPS")) {
		t.Fatal("yeniden kodlanan resim EXIF ve konum taşımamalı")
	}
}

func TestNormalizeRejects(t *testing.T) {
	var gifBuf bytes.Buffer
	if err := gif.Encode(&gifBuf, image.NewPaletted(image.Rect(0, 0, 64, 64), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	good := encodeJPEG(t, banded(64, 64, 0, color.White, color.White))
	cases := map[string]struct {
		data []byte
		want error
	}{
		"gif":            {gifBuf.Bytes(), ErrUnsupported},
		"metin":          {[]byte("merhaba, ben resim değilim"), ErrUnsupported},
		"boş":            {nil, ErrUnsupported},
		"çok küçük":      {encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 20, 20))), ErrInvalid},
		"çok geniş":      {encodePNG(t, image.NewGray(image.Rect(0, 0, MaxSide+1, 40))), ErrInvalid},
		"yarım jpeg":     {good[:len(good)/2], ErrInvalid},
		"1 MB'tan büyük": {append(append([]byte{}, good...), make([]byte, MaxBytes)...), ErrTooLarge},
	}
	for name, c := range cases {
		if _, err := Normalize(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, beklenen %v", name, err, c.want)
		}
	}
}

func TestGooglePictureURL(t *testing.T) {
	ok := []string{
		"https://lh3.googleusercontent.com/a/ACg8ocJ_x-Y=s96-c",
		" https://lh5.googleusercontent.com/-abc/AAAA/photo.jpg ",
		"https://LH3.GoogleUserContent.com:443/a/x",
	}
	for _, u := range ok {
		if _, valid := GooglePictureURL(u); !valid {
			t.Errorf("%q kabul edilmeli", u)
		}
	}
	bad := []string{
		"", "http://lh3.googleusercontent.com/a/x", "https://evil.example/a.jpg", "https://googleusercontent.com/a",
		"https://lh3.googleusercontent.com.evil.example/a", "https://lh3.googleusercontent.com:8443/a",
		"https://user:pw@lh3.googleusercontent.com/a", "javascript:alert(1)", "//lh3.googleusercontent.com/a",
		"https://lh3.googleusercontent.com/" + strings.Repeat("a", 2100),
	}
	for _, u := range bad {
		if got, valid := GooglePictureURL(u); valid {
			t.Errorf("%q reddedilmeli: %q", u, got)
		}
	}
	sized := map[string]string{
		"https://lh3.googleusercontent.com/a/ACg8=s96-c":        "https://lh3.googleusercontent.com/a/ACg8=s512-c",
		"https://lh3.googleusercontent.com/a/ACg8=s96":          "https://lh3.googleusercontent.com/a/ACg8=s512-c",
		"https://lh3.googleusercontent.com/a/ACg8":              "https://lh3.googleusercontent.com/a/ACg8",
		"https://lh3.googleusercontent.com/x/photo.jpg?sz=50":   "https://lh3.googleusercontent.com/x/photo.jpg?sz=50",
		"https://lh3.googleusercontent.com/a/ACg8=w100-h100-rw": "https://lh3.googleusercontent.com/a/ACg8=w100-h100-rw",
	}
	for in, want := range sized {
		if got := sizedURL(in); got != want {
			t.Errorf("sizedURL(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

// roundTrip sahte HTTP taşıyıcısı.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func respond(status int, contentType string, body []byte, header ...string) *http.Response {
	h := http.Header{}
	if contentType != "" {
		h.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(header); i += 2 {
		h.Set(header[i], header[i+1])
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body))}
}

func TestFetcher(t *testing.T) {
	jpegData := encodeJPEG(t, banded(96, 96, 0, color.White, color.White))
	const pic = "https://lh3.googleusercontent.com/a/ACg8ocJ=s96-c"
	var asked []string
	f := &Fetcher{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		asked = append(asked, r.URL.String())
		if !strings.Contains(r.Header.Get("Accept"), "image/jpeg") {
			t.Errorf("Accept: %q", r.Header.Get("Accept"))
		}
		return respond(http.StatusOK, "image/jpeg", jpegData), nil
	})}
	got, err := f.Fetch(context.Background(), pic)
	if err != nil || !bytes.Equal(got, jpegData) {
		t.Fatalf("indirme: %v", err)
	}
	if len(asked) != 1 || asked[0] != "https://lh3.googleusercontent.com/a/ACg8ocJ=s512-c" {
		t.Fatalf("512 piksellik adres istenmeli: %v", asked)
	}
	// Google dışı adres hiç istenmez.
	asked = nil
	if _, err := f.Fetch(context.Background(), "https://evil.example/a.jpg"); !errors.Is(err, ErrBadURL) || len(asked) != 0 {
		t.Fatalf("Google dışı adres: %v %v", err, asked)
	}
	fail := func(name string, rt roundTrip, want error) {
		t.Helper()
		_, err := (&Fetcher{Transport: rt, Timeout: 200 * time.Millisecond}).Fetch(context.Background(), pic)
		if err == nil || (want != nil && !errors.Is(err, want)) {
			t.Errorf("%s: %v, beklenen %v", name, err, want)
		}
	}
	fail("404", func(*http.Request) (*http.Response, error) {
		return respond(http.StatusNotFound, "text/html", nil), nil
	}, nil)
	fail("resim değil", func(*http.Request) (*http.Response, error) {
		return respond(http.StatusOK, "text/html", []byte("<html>")), nil
	}, ErrUnsupported)
	fail("çok büyük", func(*http.Request) (*http.Response, error) {
		return respond(http.StatusOK, "image/jpeg", make([]byte, MaxBytes+1)), nil
	}, ErrTooLarge)
	fail("uzunluğu bilinmeyen büyük gövde", func(*http.Request) (*http.Response, error) {
		r := respond(http.StatusOK, "image/jpeg", make([]byte, MaxBytes+10))
		r.ContentLength = -1
		return r, nil
	}, ErrTooLarge)
	fail("Google dışına yönlendirme", func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "evil.example" {
			return respond(http.StatusOK, "image/jpeg", jpegData), nil
		}
		return respond(http.StatusFound, "", nil, "Location", "https://evil.example/a.jpg"), nil
	}, ErrBadURL)
	fail("zaman aşımı", func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}, context.DeadlineExceeded)
	// Google içinde yönlendirme izlenir.
	hop := &Fetcher{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "lh3.googleusercontent.com" {
			return respond(http.StatusFound, "", nil, "Location", "https://lh6.googleusercontent.com/b"), nil
		}
		return respond(http.StatusOK, "image/jpeg", jpegData), nil
	})}
	if _, err := hop.Fetch(context.Background(), pic); err != nil {
		t.Fatalf("Google içi yönlendirme: %v", err)
	}
}
