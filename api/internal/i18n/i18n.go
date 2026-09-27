// Package i18n sunucunun kullanıcıya yazdığı metinlerin dilidir:
// hatırlatmalar (anlık ve uygulama içi bildirim), giriş e-postası ve API
// metinleri (boş başlıklı hareketin gösterilen başlığı, kategori adları).
// Karar: docs/decisions/markets-and-localization.md §1 ve §3.
//
// Metinler i18n/strings.json'dan üretilen messages.gen.json'dadır (push, email
// ve api yüzeyleri; en, tr, fr, fr-CA). Üretmek için:
//
//	python3 i18n/tools/to_server.py            # yazar
//	python3 i18n/tools/to_server.py --check    # güncel mi
//
// strings.json'da henüz olmayan sunucu metinleri messages.extra.json'dadır;
// strings.json'a eklenince oradan silinir (aynı kimlik iki dosyada olamaz).
//
// Dil seçimi (LangOf): "tr…" Türkçe, "fr-CA" Kanada Fransızcası, diğer "fr…"
// Fransızca, gerisi ve boş İngilizce. Eksik metin ya da dil İngilizceye düşer
// (fr-CA önce fr'ye). Yer tutucular {ad} biçimindedir: tutar, yüzde ve tarih
// önce kullanıcının yerel ayarıyla biçimlenir (format.go), sonra yerine konur.
// Çoğul: CLDR (en: 1 tekil; fr: 0 ve 1 tekil, "many" yalnızca büyük yuvarlak
// sayılarda olduğu için "other" sayılır; tr tek biçim).
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lang sunucu metinlerinin dilidir (katalogdaki anahtar).
type Lang string

// Diller.
const (
	EN   Lang = "en"
	TR   Lang = "tr"
	FR   Lang = "fr"
	FRCA Lang = "fr-CA"
)

// Locale metnin dili ve biçimlerin bölgesidir (BCP 47 etiketinden, Parse).
// Sıfır değeri İngilizcedir (ABD biçimleri).
type Locale struct {
	Lang Lang
	// Region ISO 3166-1 alfa-2 bölge (büyük harf, ör. "CA"); yoksa boş.
	Region string
}

// Parse BCP 47 etiketini çözer: "_" "-" sayılır, büyük/küçük harf fark etmez,
// yazı alt etiketi ("Latn") atlanır. Dil: birincil alt etiket "tr" ise tr,
// "fr" ve bölge CA ise fr-CA, "fr" ise fr, gerisi (boş ve bozuk dahil) en.
func Parse(tag string) Locale {
	parts := strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 {
		return Locale{Lang: EN}
	}
	out := Locale{Lang: EN}
	for _, p := range parts[1:] {
		if isRegion(p) {
			out.Region = strings.ToUpper(p)
			break
		}
		if len(p) != 4 { // yazı (Latn) dışında bir alt etiket: bölge gelmedi
			break
		}
	}
	switch strings.ToLower(parts[0]) {
	case "tr":
		out.Lang = TR
	case "fr":
		out.Lang = FR
		if out.Region == "CA" {
			out.Lang = FRCA
		}
	}
	return out
}

// isRegion iki harf ya da üç rakam (BCP 47 bölge alt etiketi).
func isRegion(s string) bool {
	switch len(s) {
	case 2:
		return isLetter(s[0]) && isLetter(s[1])
	case 3:
		return isDigit(s[0]) && isDigit(s[1]) && isDigit(s[2])
	}
	return false
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// LangOf etiketin metin dilidir (Parse).
func LangOf(tag string) Lang { return Parse(tag).Lang }

// ---- Katalog ----

//go:embed messages.gen.json messages.extra.json
var files embed.FS

// form bir dildeki metin: düz metin ya da çoğul biçimleri (CLDR kategorisi → metin).
type form struct {
	text   string
	plural map[string]string
}

func (f *form) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &f.text)
	}
	return json.Unmarshal(b, &f.plural)
}

// catalog kimlik → dil → metin.
var catalog = mustLoad()

func mustLoad() map[string]map[Lang]form {
	out, err := load()
	if err != nil {
		panic(err)
	}
	return out
}

// load üretilen katalogu ve ek metinleri okur. Aynı kimlik iki dosyada olamaz.
func load() (map[string]map[Lang]form, error) {
	out := map[string]map[Lang]form{}
	for _, name := range []string{"messages.gen.json", "messages.extra.json"} {
		raw, err := files.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var m map[string]map[Lang]form
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("i18n: %s: %w", name, err)
		}
		for id, langs := range m {
			if _, dup := out[id]; dup {
				return nil, fmt.Errorf("i18n: %s iki dosyada var", id)
			}
			if _, ok := langs[EN]; !ok {
				return nil, fmt.Errorf("i18n: %s İngilizce metni yok", id)
			}
			out[id] = langs
		}
	}
	return out, nil
}

// lookup kimliğin dildeki metni; yoksa fr-CA için fr, sonra en.
func lookup(id string, lang Lang) (form, bool) {
	m, ok := catalog[id]
	if !ok {
		return form{}, false
	}
	if f, ok := m[lang]; ok {
		return f, true
	}
	if lang == FRCA {
		if f, ok := m[FR]; ok {
			return f, true
		}
	}
	f, ok := m[EN]
	return f, ok
}

// Has kimlik katalogda var mı.
func Has(id string) bool {
	_, ok := catalog[id]
	return ok
}

// Category kategorinin adıdır (api.category.<anahtar>; anahtarlar iOS
// Category.rawValue); bilinmeyen anahtar aynen döner (calc.CategoryTitle gibi).
func (l Locale) Category(key string) string {
	id := "api.category." + key
	if !Has(id) {
		return key
	}
	return l.Text(id, nil)
}

// pluralCategory n'nin CLDR tam sayı kategorisidir: fr'de 0 ve 1, diğerlerinde
// 1 "one"; gerisi "other" (fr "many" yalnızca büyük yuvarlak sayılarda, "other" sayılır).
func pluralCategory(lang Lang, n int) string {
	if n < 0 {
		n = -n
	}
	switch lang {
	case FR, FRCA:
		if n <= 1 {
			return "one"
		}
	default:
		if n == 1 {
			return "one"
		}
	}
	return "other"
}

// pick biçimi seçer: düz metin ya da n'nin kategorisi (yoksa other).
func (f form) pick(lang Lang, n int) string {
	if f.plural == nil {
		return f.text
	}
	if s, ok := f.plural[pluralCategory(lang, n)]; ok {
		return s
	}
	return f.plural["other"]
}

// Args yer tutucuların değerleri: {"name": "Chase Freedom"} → {name}.
type Args map[string]string

// Template kimliğin şablonu (yer tutucular doldurulmamış); çoğulda n'nin
// biçimi. Kimlik yoksa kimliğin kendisi.
func (l Locale) Template(id string, n int) string {
	f, ok := lookup(id, l.lang())
	if !ok {
		return id
	}
	return f.pick(l.lang(), n)
}

// Text kimliğin metni, yer tutucular args ile doldurulmuş; çoğul metinde
// "other" biçimi. Kimlik yoksa kimliğin kendisi.
func (l Locale) Text(id string, args Args) string { return fill(l.Template(id, 2), args) }

// Plural n'ye göre çoğul biçimi seçer ve doldurur (tekil metinde Text gibi).
func (l Locale) Plural(id string, n int, args Args) string { return fill(l.Template(id, n), args) }

func (l Locale) lang() Lang {
	if l.Lang == "" {
		return EN
	}
	return l.Lang
}

// fill {ad} yer tutucularını değerleriyle değiştirir. Değeri verilmeyen yer
// tutucu olduğu gibi kalır; konan değerler yeniden taranmaz.
func fill(tmpl string, args Args) string {
	if len(args) == 0 || !strings.Contains(tmpl, "{") {
		return tmpl
	}
	var b strings.Builder
	for {
		i := strings.IndexByte(tmpl, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(tmpl[i:], '}')
		if j < 0 {
			break
		}
		if v, ok := args[tmpl[i+1:i+j]]; ok {
			b.WriteString(tmpl[:i])
			b.WriteString(v)
		} else {
			b.WriteString(tmpl[:i+j+1])
		}
		tmpl = tmpl[i+j+1:]
	}
	b.WriteString(tmpl)
	return b.String()
}

// LowerFirst metnin ilk harfini dilin kuralıyla küçültür ("Bu hafta" → "bu
// hafta"; Türkçede I → ı, İ → i).
func (l Locale) LowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || r == utf8.RuneError {
		return s
	}
	lower := unicode.ToLower(r)
	if l.lang() == TR {
		lower = unicode.TurkishCase.ToLower(r)
	}
	if lower == r {
		return s
	}
	return string(lower) + s[size:]
}
