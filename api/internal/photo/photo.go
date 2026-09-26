// Package photo profil fotoğraflarını işler (docs/decisions/auth-and-notifications.md §1).
//
// Fotoğraf bizim veritabanımızda durur (store.Photos). Gelen her resim —
// uygulamanın yüklediği ya da girişte Google'dan indirilen — çözülür,
// ortadan kare kırpılır, en çok Size piksele küçültülür ve JPEG olarak
// yeniden kodlanır (Normalize). Yeniden kodlama EXIF'i ve konum bilgisini
// atar; saklanan her resim aynı biçimdedir. Uygulama resmi yalnızca
// GET /v1/me/photo'dan (Bearer) alır; Google'dan resim yüklemez.
package photo

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // PNG çözücüsü (image.Decode)
	"net/http"
)

// Sınırlar ve çıktı biçimi.
const (
	// Size çıktının kenarı (piksel). Daha küçük resim büyütülmez.
	Size = 512
	// MaxBytes yükleme ve indirme sınırı (1 MiB). Caddy'nin gövde sınırı 2 MiB'dir.
	MaxBytes = 1 << 20
	// MinSide ve MaxSide kabul edilen kenar aralığı (MaxSide resim bombasına karşı).
	MinSide = 32
	MaxSide = 4096
	// ContentType saklanan ve sunulan resmin türü.
	ContentType = "image/jpeg"
	jpegQuality = 85
)

var (
	// ErrUnsupported resim JPEG ya da PNG değil.
	ErrUnsupported = errors.New("photo: yalnızca JPEG ya da PNG")
	// ErrInvalid resim çözülemedi ya da boyutu kabul aralığında değil.
	ErrInvalid = errors.New("photo: resim okunamadı")
	// ErrTooLarge resim MaxBytes'tan büyük.
	ErrTooLarge = errors.New("photo: resim çok büyük")
)

// Sniff içerik türünü baytlardan bulur: "image/jpeg", "image/png" ya da "".
func Sniff(data []byte) string {
	switch ct := http.DetectContentType(data); ct {
	case "image/jpeg", "image/png":
		return ct
	}
	return ""
}

// Normalize resmi saklanacak biçime getirir: ortadan kare kırpılmış, kenarı
// en çok Size, saydam alanları beyaz, kalite 85 JPEG. Yalnızca JPEG ve PNG
// kabul edilir; kenarlar MinSide–MaxSide arasında olmalıdır (çözmeden önce
// başlıktan denetlenir).
func Normalize(data []byte) ([]byte, error) {
	if len(data) > MaxBytes {
		return nil, ErrTooLarge
	}
	if Sniff(data) == "" {
		return nil, ErrUnsupported
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	if format != "jpeg" && format != "png" {
		return nil, ErrUnsupported
	}
	if cfg.Width < MinSide || cfg.Height < MinSide || cfg.Width > MaxSide || cfg.Height > MaxSide {
		return nil, ErrInvalid
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalid
	}
	out := resize(src, centerSquare(src.Bounds()), Size)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// centerSquare dikdörtgenin ortasındaki en büyük kare.
func centerSquare(r image.Rectangle) image.Rectangle {
	side := min(r.Dx(), r.Dy())
	x := r.Min.X + (r.Dx()-side)/2
	y := r.Min.Y + (r.Dy()-side)/2
	return image.Rect(x, y, x+side, y+side)
}

// resize kare bölgeyi en çok limit kenara alan ortalamasıyla küçültür (büyütmez).
// Önce tam sayı katıyla blok ortalaması alınır: kaynak k satırlık şeritler
// hâlinde beyaz zemine çizilir, bellek şerit kadardır. Kalan kesirli oran
// (1–2 kat) alan ağırlıklı ortalamayla kapanır.
func resize(src image.Image, r image.Rectangle, limit int) *image.RGBA {
	s := r.Dx()
	side := min(s, limit)
	k := s / side
	mid := s / k // ara kenar: side ≤ mid < 2·side
	inter := image.NewRGBA(image.Rect(0, 0, mid, mid))
	strip := image.NewRGBA(image.Rect(0, 0, mid*k, k))
	white := image.NewUniform(color.White)
	n := uint32(k * k)
	for my := 0; my < mid; my++ {
		draw.Draw(strip, strip.Bounds(), white, image.Point{}, draw.Src)
		draw.Draw(strip, strip.Bounds(), src, image.Pt(r.Min.X, r.Min.Y+my*k), draw.Over)
		for mx := 0; mx < mid; mx++ {
			var sum [3]uint32
			for y := 0; y < k; y++ {
				row := strip.Pix[y*strip.Stride+mx*k*4 : y*strip.Stride+(mx+1)*k*4]
				for i := 0; i < len(row); i += 4 {
					sum[0] += uint32(row[i])
					sum[1] += uint32(row[i+1])
					sum[2] += uint32(row[i+2])
				}
			}
			o := inter.PixOffset(mx, my)
			inter.Pix[o] = uint8((sum[0] + n/2) / n)
			inter.Pix[o+1] = uint8((sum[1] + n/2) / n)
			inter.Pix[o+2] = uint8((sum[2] + n/2) / n)
			inter.Pix[o+3] = 0xff
		}
	}
	if mid == side {
		return inter
	}
	return areaAverage(inter, side)
}

// span çıktı pikselinin kaynaktaki payı: kaynak indeksi ve ağırlığı (toplam 1).
type span struct {
	i int
	w float64
}

// spans n kaynak pikseli m çıktı pikseline alan oranıyla eşler (m ≤ n).
func spans(n, m int) [][]span {
	scale := float64(n) / float64(m)
	out := make([][]span, m)
	for o := range out {
		start, end := float64(o)*scale, float64(o+1)*scale
		for i := int(start); i < n && float64(i) < end; i++ {
			lo, hi := max(start, float64(i)), min(end, float64(i+1))
			if hi > lo {
				out[o] = append(out[o], span{i, (hi - lo) / scale})
			}
		}
	}
	return out
}

// areaAverage opak kare resmi side kenara alan ağırlıklı ortalamayla küçültür.
func areaAverage(src *image.RGBA, side int) *image.RGBA {
	axis := spans(src.Rect.Dx(), side)
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	for oy, ys := range axis {
		for ox, xs := range axis {
			var acc [3]float64
			for _, y := range ys {
				for _, x := range xs {
					w := x.w * y.w
					o := src.PixOffset(x.i, y.i)
					acc[0] += w * float64(src.Pix[o])
					acc[1] += w * float64(src.Pix[o+1])
					acc[2] += w * float64(src.Pix[o+2])
				}
			}
			o := dst.PixOffset(ox, oy)
			for c := 0; c < 3; c++ {
				dst.Pix[o+c] = uint8(min(255, max(0, acc[c]+0.5)))
			}
			dst.Pix[o+3] = 0xff
		}
	}
	return dst
}
