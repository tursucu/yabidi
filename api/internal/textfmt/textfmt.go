// Package textfmt model metnini istemciye gitmeden önce dönüştürür.
//
// 1) Para işaretleri: model tutarları düz ASCII ile yazar, sunucu bunları iOS'un
// gizli-tutar belirtecine çevirir (AssistantSupport.swift, AsstText.money):
//
//	{{m:1748.46}}      → ⟪1748.46|n|1⟫   işaretsiz, kuruşlu
//	{{m:1500}}         → ⟪1500|n|0⟫      kuruşsuz (ondalık yazılmadıysa)
//	{{m:-640.50}}      → ⟪-640.5|a|1⟫    eksi ise işaret gösterilir (a)
//	{{m+:42500}}       → ⟪42500|s|0⟫     her zaman işaretli (+/−)
//	{{m:100.50|USD}}   → "100,50 $"      taban para biriminden farklı: düz metin
//
// Para birimi yazılmayan tutar kullanıcının taban para birimindedir (profildeki
// baseCurrency, NewFilterFor). Taban TRY ise belirteç üç alanlıdır (eski
// istemcilerle aynı); başka taban para biriminde dördüncü alan para birimidir:
// {{m:1500}} → ⟪1500|n|0|USD⟫. Belirteçteki değer Swift Decimal açıklamasıyla
// aynıdır (sondaki sıfırlar atılır: 31860.40 → 31860.4). İşaretler akışta
// parçalı gelebilir; kapanana kadar tamponlanır.
//
// 2) Çıplak tutar koruması (bare.go): model işareti unutup "**31860.40**" gibi
// yazarsa kalın ya da iki ondalıklı sayılar temkinli biçimde belirtece çevrilir.
//
// 3) Telefon koruması: model telefon numarası üretmemeli. Güvenlik ağı olarak
// boşluk/tire ile ayrılmış en az 7 haneli rakam dizileri kaldırılır.
package textfmt

import (
	"strings"

	"github.com/tursucu/yabidi/api/internal/money"
)

const (
	tokenOpen  = "⟪"
	tokenClose = "⟫"
	maxMarkup  = 48
	phoneMin   = 7
)

// Filter akışta gelen metni dönüştürür. Eşzamanlı kullanım için değildir.
type Filter struct {
	Locale string
	// Currency kullanıcının taban para birimi (ISO 4217); boş ya da geçersizse TRY.
	Currency string
	// Plain true ise tutarlar belirteç yerine düz metin olur (çipler için).
	Plain   bool
	pending string
	tail    string
	prev    string
	run     string
}

// NewFilter TRY tabanlı süzgeç.
func NewFilter(locale string) *Filter { return &Filter{Locale: locale} }

// NewFilterFor kullanıcının taban para birimiyle süzgeç.
func NewFilterFor(locale, currency string) *Filter {
	return &Filter{Locale: locale, Currency: currency}
}

// Push yeni parçayı alır, güvenle gönderilebilecek metni döndürür.
func (f *Filter) Push(s string) string {
	return f.guard(f.bare(f.markup(s, false), false), false)
}

// Flush tampondaki her şeyi döndürür (blok ya da akış sonunda).
func (f *Filter) Flush() string {
	return f.guard(f.bare(f.markup("", true), true), true)
}

// currency taban para birimi.
func (f *Filter) currency() string {
	if c := strings.ToUpper(strings.TrimSpace(f.Currency)); money.ValidCurrency(c) {
		return c
	}
	return "TRY"
}

// Render bütün bir metni dönüştürür (TRY tabanı).
func Render(s, locale string) string {
	return RenderFor(s, locale, "")
}

// RenderFor bütün bir metni verilen taban para birimiyle dönüştürür.
func RenderFor(s, locale, currency string) string {
	f := NewFilterFor(locale, currency)
	return f.Push(s) + f.Flush()
}

// RenderPlain para işaretlerini düz metne çevirir (belirteçsiz).
func RenderPlain(s, locale string) string {
	f := &Filter{Locale: locale, Plain: true}
	return f.Push(s) + f.Flush()
}

func (f *Filter) markup(s string, final bool) string {
	p := f.pending + s
	var out strings.Builder
	for len(p) > 0 {
		i := strings.IndexByte(p, '{')
		if i < 0 {
			out.WriteString(p)
			p = ""
			break
		}
		out.WriteString(p[:i])
		p = p[i:]
		if len(p) == 1 {
			if final {
				out.WriteString(p)
				p = ""
			}
			break
		}
		if p[1] != '{' {
			out.WriteByte('{')
			p = p[1:]
			continue
		}
		// p "{{" ile başlıyor: işaret karakterlerini tara.
		j := 2
		for j < len(p) && j < maxMarkup && markupChar(p[j]) {
			j++
		}
		inner := p[2:j]
		switch {
		case j+1 < len(p) && p[j] == '}' && p[j+1] == '}':
			if rendered, ok := f.renderToken(inner); ok {
				out.WriteString(rendered)
			} else {
				out.WriteString(p[:j+2])
			}
			p = p[j+2:]
		case !final && j < maxMarkup && prefixOK(inner) && (j == len(p) || (p[j] == '}' && j+1 == len(p))):
			// İşaret henüz kapanmadı; sonraki parçayı bekle.
			f.pending = p
			return out.String()
		default:
			// Geçerli işaret değil: tek "{" yaz, sonraki "{{" işaret olabilir.
			out.WriteByte('{')
			p = p[1:]
		}
	}
	f.pending = p
	return out.String()
}

func markupChar(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
		c == '.' || c == ',' || c == '+' || c == '-' || c == '|' || c == ':'
}

// prefixOK yarım işaretin geçerli bir işaretin başı olabileceğini söyler.
func prefixOK(inner string) bool {
	switch {
	case inner == "", inner == "m", inner == "m+":
		return true
	case strings.HasPrefix(inner, "m:"), strings.HasPrefix(inner, "m+:"):
		return true
	}
	return false
}

func (f *Filter) renderToken(inner string) (string, bool) {
	signed := false
	var val string
	switch {
	case strings.HasPrefix(inner, "m+:"):
		signed, val = true, inner[3:]
	case strings.HasPrefix(inner, "m:"):
		val = inner[2:]
	default:
		return "", false
	}
	value, cur, _ := strings.Cut(val, "|")
	cur = strings.ToUpper(strings.TrimSpace(cur))
	if cur == "" {
		cur = f.currency()
	}
	amt, decimals, err := money.ParseLoose(value, cur)
	if err != nil {
		// Bozuk işaret: kullanıcıya kıvrık parantez göstermek yerine değeri yaz.
		return value, true
	}
	if cur != f.currency() || f.Plain {
		return money.Format(amt, f.Locale, decimals, signed), true
	}
	return f.token(amt, decimals, signed), true
}

// token taban para biriminin belirteci: TRY'de ⟪değer|işaret|kuruş⟫ (eski
// istemcilerle aynı), diğer para birimlerinde ⟪değer|işaret|kuruş|USD⟫.
func (f *Filter) token(amt money.Amount, decimals, signed bool) string {
	sign := "n"
	switch {
	case signed:
		sign = "s"
	case amt.IsNegative():
		sign = "a"
	}
	d := "0"
	if decimals {
		d = "1"
	}
	t := tokenOpen + SwiftDecimal(amt) + "|" + sign + "|" + d
	if amt.Currency != "TRY" {
		t += "|" + amt.Currency
	}
	return t + tokenClose
}

// SwiftDecimal tutarı Swift'in Decimal açıklaması gibi yazar: "31860.4", "1500", "-640.5".
func SwiftDecimal(a money.Amount) string {
	s := a.String()
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// guard telefon numarasına benzeyen rakam dizilerini kaldırır. Belirteçlerin
// (⟪…⟫) içine dokunmaz.
func (f *Filter) guard(s string, final bool) string {
	in := f.run + s
	f.run = ""
	var out strings.Builder
	i := 0
	for i < len(in) {
		if strings.HasPrefix(in[i:], tokenOpen) {
			if k := strings.Index(in[i:], tokenClose); k >= 0 {
				out.WriteString(in[i : i+k+len(tokenClose)])
				i += k + len(tokenClose)
				continue
			}
		}
		c := in[i]
		if isDigit(c) || ((c == '+' || c == '(') && i+1 < len(in) && isDigit(in[i+1])) {
			j := i
			for j < len(in) && runChar(in[j]) {
				j++
			}
			if j == len(in) && !final {
				f.run = in[i:]
				return out.String()
			}
			out.WriteString(f.redact(in[i:j]))
			i = j
			continue
		}
		out.WriteByte(c)
		i++
	}
	return out.String()
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func runChar(c byte) bool {
	return isDigit(c) || c == ' ' || c == '-' || c == '(' || c == ')' || c == '+'
}

func (f *Filter) redact(run string) string {
	digits := 0
	for i := 0; i < len(run); i++ {
		if isDigit(run[i]) {
			digits++
		}
	}
	if digits < phoneMin {
		return run
	}
	core := strings.TrimRight(run, " -(+")
	trail := run[len(core):]
	return redactLabel(f.Locale) + trail
}

// redactLabel kaldırılan numaranın yerine yazılan etiket: tr, fr, diğer
// dillerde İngilizce (sohbet dilleriyle aynı, internal/chat/locale.go).
func redactLabel(locale string) string {
	switch l := strings.ToLower(locale); {
	case strings.HasPrefix(l, "tr"):
		return "[numara kaldırıldı]"
	case strings.HasPrefix(l, "fr"):
		return "[numéro supprimé]"
	default:
		return "[number removed]"
	}
}
