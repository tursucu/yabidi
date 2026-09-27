package textfmt

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tursucu/yabidi/api/internal/money"
)

// Model tutarı {{m:…}} ile işaretlemeyi unutup çıplak yazabilir ("**31860.40**",
// "**12500**", "1.748,46"). Böyle tutar istemcide biçimlenmez ve gizli modda
// gizlenmez. bare bunları kullanıcının taban para biriminin belirtecine çevirir;
// temkinlidir, yanlışlıkla tutar sanılan sayı bozulmasın diye yalnızca:
//
//   - kalın yazılmış sayılar: iki ondalıklı (tam kısmı en az 10) ya da en az üç
//     basamaklı tam sayı ("**12500**", "**4.210**"); yıl gibi görünen dört
//     basamaklı sayılar (1900–2100) hariç,
//   - kalın olmasa da iki ondalıklı ve tam kısmı en az 100 olan sayılar
//     ("31860.40", "31.860,40", "31,860.40").
//
// Yüzde ("%82", "82%"), tarih ve saat ("26.09", "12.10.2026", "14:30"), kesir
// ("18/36"), adet ve süre ("**120** hareket", "12 ay") ve para birimi zaten
// yazılmış tutarlar ("1.748,46 ₺", "$85.00") dokunulmaz. Belirteçlerin içine
// girilmez. Akışta sayının devamı ya da ardından gelen kelime henüz gelmediyse
// o kısım bir sonraki parçaya kadar bekletilir.

// Ardından gelince sayıyı tutar saymayan kelimeler: adet, süre, birim ve para
// birimi adları (para birimi yazılmış tutar zaten düz metin kalır).
var notAmountWords = map[string]bool{
	// tr
	"ay": true, "aylık": true, "ayda": true, "aydır": true, "gün": true, "günlük": true, "günde": true, "gündür": true,
	"yıl": true, "yıllık": true, "yılda": true, "yıldır": true, "hafta": true, "haftalık": true, "haftada": true,
	"taksit": true, "taksitte": true, "taksitle": true, "adet": true, "kez": true, "kere": true, "kişi": true,
	"hareket": true, "işlem": true, "kalem": true, "fatura": true, "kategori": true, "hedef": true, "saat": true,
	"dakika": true, "saniye": true, "sayfa": true, "puan": true, "gram": true, "kg": true, "km": true, "lt": true,
	"litre": true, "yaş": true, "yaşında": true, "numara": true, "gece": true, "kat": true, "abonelik": true,
	"tl": true, "try": true, "lira": true, "liraya": true, "liralık": true, "liradan": true, "kuruş": true,
	"dolar": true, "dolarlık": true, "avro": true, "euro": true, "sterlin": true,
	// en
	"month": true, "months": true, "monthly": true, "day": true, "days": true, "daily": true, "year": true,
	"years": true, "yearly": true, "week": true, "weeks": true, "weekly": true, "times": true, "installment": true,
	"installments": true, "item": true, "items": true, "transaction": true, "transactions": true, "payment": true,
	"payments": true, "people": true, "hour": true, "hours": true, "minute": true, "minutes": true, "page": true,
	"pages": true, "point": true, "points": true, "percent": true, "usd": true, "cad": true, "eur": true,
	"gbp": true, "dollar": true, "dollars": true, "cent": true, "cents": true, "pound": true, "pounds": true,
}

// Önünde ya da ardında olunca sayıyı olduğu gibi bırakan para simgeleri.
func currencySymbol(r rune) bool {
	switch r {
	case '₺', '$', '€', '£', '¥':
		return true
	}
	return false
}

// number çıplak sayının çözümlenmiş hâli.
type number struct {
	start, end   int // sayının (işaretle) başı ve sonu, in[start:end]
	negative     bool
	intPart      string // ayırıcısız tam kısım
	frac         string // "" ya da iki basamak
	grouped      bool   // binlik ayırıcılı
	bold         bool   // **…** içinde
	blocked      bool   // yüzde, tarih, birim, para birimi ya da harf bitişiği
	needsContext bool   // karar için metnin devamı gerekiyor
}

// parseRun "31.860,40", "31860.40", "12.500", "12500" gibi rakam ve ayırıcı
// dizisini çözer. Tanınmayan biçim (ör. "4.2.1", "1.5") ok=false.
func parseRun(run string) (intPart, frac string, grouped, ok bool) {
	var seps []int
	for i := 0; i < len(run); i++ {
		if run[i] == '.' || run[i] == ',' {
			seps = append(seps, i)
		}
	}
	if len(seps) == 0 {
		return run, "", false, true
	}
	strip := strings.NewReplacer(".", "", ",", "").Replace
	// threes: ayırıcılar aynı karakter, ilk grup 1–3, sonrakiler tam 3 basamak.
	threes := func(idx []int, c byte) bool {
		prev := -1
		for n, p := range idx {
			size := p - prev - 1
			if run[p] != c || (n == 0 && (size < 1 || size > 3)) || (n > 0 && size != 3) {
				return false
			}
			prev = p
		}
		return true
	}
	last := seps[len(seps)-1]
	switch len(run) - last - 1 {
	case 2: // iki ondalıklı: "31860.40", "31.860,40", "1,748.46"
		if len(seps) == 1 {
			return run[:last], run[last+1:], false, true
		}
		head := seps[:len(seps)-1]
		c := run[head[0]]
		if c != run[last] && threes(head, c) && last-head[len(head)-1]-1 == 3 {
			return strip(run[:last]), run[last+1:], true, true
		}
	case 3: // binlik ayırıcılı tam sayı: "12.500", "1,234,567"
		if threes(seps, run[seps[0]]) {
			return strip(run), "", true, true
		}
	}
	return "", "", false, false
}

// scanNumber in[i] rakamken sayıyı ve çevresini inceler.
func scanNumber(in string, i int, final bool) number {
	j := i
	for j < len(in) {
		if isDigit(in[j]) {
			j++
			continue
		}
		if (in[j] == '.' || in[j] == ',') && j+1 < len(in) && isDigit(in[j+1]) {
			j++
			continue
		}
		break
	}
	n := number{start: i, end: j}
	// Devamı gelebilir: rakam ya da ayırıcıyla biten parça.
	if !final && (j == len(in) || ((in[j] == '.' || in[j] == ',') && j+1 == len(in))) {
		n.needsContext = true
		return n
	}
	var ok bool
	n.intPart, n.frac, n.grouped, ok = parseRun(in[i:j])
	if !ok {
		n.blocked = true
	}
	// Önceki karakter: işaret, kalın, harf, rakam, ayırıcı, yüzde, simge.
	before := i
	if before >= 1 && in[before-1] == '-' {
		n.negative, before = true, before-1
	} else if before >= len("−") && in[before-len("−"):before] == "−" {
		n.negative, before = true, before-len("−")
	}
	if n.negative {
		// "3-5" gibi aralık: eksi değil.
		if r, _ := utf8.DecodeLastRuneInString(in[:before]); before > 0 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			n.negative, before = false, i
		}
	}
	n.start = before
	boldOpen := before >= 2 && in[before-2:before] == "**"
	lookFrom := before
	if boldOpen {
		lookFrom = before - 2
	}
	if lookFrom > 0 {
		r, _ := utf8.DecodeLastRuneInString(in[:lookFrom])
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == ',' || r == '%' || r == '/' || r == ':' ||
			r == '#' || currencySymbol(r) {
			n.blocked = true
		}
		// "$ 85.00" gibi simge + boşluk.
		if r == ' ' || r == ' ' {
			if r2, _ := utf8.DecodeLastRuneInString(strings.TrimRight(in[:lookFrom], "  ")); currencySymbol(r2) {
				n.blocked = true
			}
		}
	}
	// Sonraki: kalın kapanışı, yüzde, harf bitişiği, birim ya da para birimi.
	k := j
	if !final && k+1 >= len(in) && k < len(in) && in[k] == '*' {
		n.needsContext = true
		return n
	}
	boldClose := strings.HasPrefix(in[k:], "**")
	if boldClose {
		k += 2
	}
	n.bold = boldOpen && boldClose
	if k < len(in) {
		r, _ := utf8.DecodeRuneInString(in[k:])
		if r == '%' || unicode.IsLetter(r) || unicode.IsDigit(r) || currencySymbol(r) || r == '/' || r == ':' {
			n.blocked = true
		}
	}
	// Boşluktan sonraki kelime ya da simge.
	w := k
	for w < len(in) {
		r, size := utf8.DecodeRuneInString(in[w:])
		if r != ' ' && r != ' ' {
			break
		}
		w += size
	}
	if w == len(in) {
		if !final && w > k {
			n.needsContext = true
		}
		return n
	}
	if w > k {
		r, _ := utf8.DecodeRuneInString(in[w:])
		if r == '%' || currencySymbol(r) {
			n.blocked = true
			return n
		}
		if unicode.IsLetter(r) {
			e := w
			for e < len(in) {
				r, size := utf8.DecodeRuneInString(in[e:])
				if !unicode.IsLetter(r) {
					break
				}
				e += size
			}
			if e == len(in) && !final {
				n.needsContext = true
				return n
			}
			if notAmountWords[strings.ToLower(in[w:e])] {
				n.blocked = true
			}
		}
	}
	return n
}

// conservative sunucu süzgecinin çevirdiği sayılar.
func (n number) conservative() bool {
	if n.blocked || n.intPart == "" {
		return false
	}
	whole, err := strconv.ParseInt(n.intPart, 10, 64)
	if err != nil {
		return false
	}
	if n.frac != "" {
		if n.bold {
			return whole >= 10
		}
		return whole >= 100
	}
	if !n.bold || len(n.intPart) < 3 {
		return false
	}
	return n.grouped || !(len(n.intPart) == 4 && whole >= 1900 && whole <= 2100)
}

// strict eval kuralının saydığı sayılar: işaretlenmemiş her tutar görünümlü sayı
// (kalın olmasa da en az üç basamaklı tam sayı ya da ondalıklı), yıl hariç.
func (n number) strict() bool {
	if n.blocked || n.intPart == "" {
		return false
	}
	whole, err := strconv.ParseInt(n.intPart, 10, 64)
	if err != nil {
		return false
	}
	if n.frac != "" {
		return whole >= 10 || n.bold
	}
	if len(n.intPart) < 3 {
		return false
	}
	return n.grouped || !(len(n.intPart) == 4 && whole >= 1900 && whole <= 2100)
}

// bare akıştaki çıplak tutarları belirtece çevirir; karar için devamı gereken
// son kısmı bir sonraki parçaya bırakır. Önceki parçalardan gönderilmiş son
// birkaç bayt (f.prev) yalnızca geriye bakmak için kullanılır ("**" ve işaret
// önceki parçada kalmış olabilir), yeniden gönderilmez.
func (f *Filter) bare(s string, final bool) string {
	if f.Plain {
		in := f.tail + s
		f.tail = ""
		return in
	}
	ctx := f.prev
	in := ctx + f.tail + s
	f.tail = ""
	var out strings.Builder
	flushed := len(ctx)
	// finish: in[flushed:end] gönderilir, in[end:] bekletilir.
	finish := func(end int) string {
		out.WriteString(in[flushed:end])
		f.tail = in[end:]
		f.prev = lastRunes(in[:end], 16)
		return out.String()
	}
	i := len(ctx)
	for i < len(in) {
		if strings.HasPrefix(in[i:], tokenOpen) {
			k := strings.Index(in[i:], tokenClose)
			if k < 0 {
				if final {
					break
				}
				return finish(i)
			}
			i += k + len(tokenClose)
			continue
		}
		if !isDigit(in[i]) {
			i++
			continue
		}
		n := scanNumber(in, i, final)
		if n.needsContext {
			// Önündeki işaret de beklesin (sayı tutarsa işaret belirtece girer).
			hold := n.start
			if hold-len("−") >= flushed && in[hold-len("−"):hold] == "−" {
				hold -= len("−")
			} else if hold-1 >= flushed && in[hold-1] == '-' {
				hold--
			}
			return finish(max(hold, flushed))
		}
		if n.conservative() && n.start >= flushed {
			amount, _, err := money.ParseLoose(bareValue(n), f.currency())
			if err == nil {
				out.WriteString(in[flushed:n.start])
				out.WriteString(f.token(amount, n.frac != "", false))
				flushed = n.end
			}
		}
		i = max(n.end, i+1)
	}
	end := len(in)
	if !final {
		// Sondaki "-" ya da "−" (ya da yarım "−"): ardından tutar gelebilir.
		switch {
		case strings.HasSuffix(in, "−"):
			end -= len("−")
		case strings.HasSuffix(in, "\xe2\x88"):
			end -= 2
		case strings.HasSuffix(in, "\xe2"):
			end--
		case strings.HasSuffix(in, "-"):
			end--
		}
		end = max(end, flushed)
	}
	return finish(end)
}

// lastRunes s'nin en çok n baytlık, karakter sınırından başlayan sonu.
func lastRunes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[len(s)-n:]
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	return s
}

func bareValue(n number) string {
	v := n.intPart
	if n.frac != "" {
		v += "." + n.frac
	}
	if n.negative {
		v = "-" + v
	}
	return v
}

// BareAmounts metinde {{m:…}} işareti ya da ⟪…⟫ belirteci olmadan yazılmış,
// tutara benzeyen sayıları döndürür (eval kuralı: model tutarı işaretlemeli).
// Yüzde, tarih, saat, yıl, adet ve süre sayılmaz.
func BareAmounts(s string) []string {
	var found []string
	i := 0
	for i < len(s) {
		switch {
		case strings.HasPrefix(s[i:], "{{"):
			if k := strings.Index(s[i:], "}}"); k >= 0 {
				i += k + 2
				continue
			}
		case strings.HasPrefix(s[i:], tokenOpen):
			if k := strings.Index(s[i:], tokenClose); k >= 0 {
				i += k + len(tokenClose)
				continue
			}
		}
		if !isDigit(s[i]) {
			i++
			continue
		}
		n := scanNumber(s, i, true)
		if n.strict() {
			found = append(found, strings.Trim(s[n.start:n.end], "*"))
		}
		i = n.end
		if i <= n.start {
			i = n.start + 1
		}
	}
	return found
}
