package tr

import (
	"strconv"
	"strings"
	"unicode"
)

// Türkçe hâl ve iyelik ekleri (iOS TurkishSuffix): büyük ünlü uyumu, ünsüz
// benzeşmesi, kaynaştırma. Ek, son kelimenin okunuşuna göre seçilir; sayılar
// okunuşlarının son kelimesine göre ("2027" → yedi, "%82" → iki, "1.250" →
// elli, "2,5" → beş), ay kısaltmaları tam adına göre ("Kas" → Kasım). Özel ad
// ve sayılara kesme işaretiyle bağlanır. "…Suffix" fonksiyonları yalnızca eki döner.

// Apostrophe ekleri özel ad ve sayılara bağlayan kesme işareti (U+2019).
const Apostrophe = "’"

var monthAbbreviations = map[string]string{
	"oca": "ocak", "şub": "şubat", "mar": "mart", "nis": "nisan", "may": "mayıs", "haz": "haziran",
	"tem": "temmuz", "ağu": "ağustos", "eyl": "eylül", "eki": "ekim", "kas": "kasım", "ara": "aralık",
}

func isFrontVowel(r rune) bool { return r == 'e' || r == 'i' || r == 'ö' || r == 'ü' }

func isBackVowel(r rune) bool { return r == 'a' || r == 'ı' || r == 'o' || r == 'u' }

func isVowel(r rune) bool { return isFrontVowel(r) || isBackVowel(r) }

// Sert ünsüzler ("fıstıkçı şahap"): ardından gelen d → t.
func isHard(r rune) bool { return strings.ContainsRune("çfhkpsşt", r) }

// Locative bulunma hâli: "Eylül’de", "Mayıs’ta", "12 Eki’de", "%85’te".
func Locative(text string) string { return text + Apostrophe + LocativeSuffix(text) }

// LocativeSuffix "de", "da", "te", "ta".
func LocativeSuffix(text string) string {
	word := SpokenTail(text)
	return consonantD(word) + vowelE(word)
}

// Ablative ayrılma hâli: "Ağustos’tan", "Ekim’den", "%12’den".
func Ablative(text string) string { return text + Apostrophe + AblativeSuffix(text) }

// AblativeSuffix "den", "dan", "ten", "tan".
func AblativeSuffix(text string) string { return LocativeSuffix(text) + "n" }

// Dative yönelme hâli: "Ablam’a", "Ayşe’ye", "Mehmet’e", "5’e".
func Dative(text string) string { return text + Apostrophe + DativeSuffix(text) }

// DativeSuffix "a", "e", "ya", "ye".
func DativeSuffix(text string) string {
	word := SpokenTail(text)
	y := ""
	if endsWithVowel(word) {
		y = "y"
	}
	return y + vowelE(word)
}

// LocativeKi bulunma + "ki": "Market’teki", "Kira’daki".
func LocativeKi(text string) string { return Locative(text) + "ki" }

// PossessiveNumber sayıya 3. tekil iyelik eki: "1’i", "2’si", "6’sı", "1.000’i".
func PossessiveNumber(n int64) string {
	return NumberInt(n) + Apostrophe + PossessiveNumberSuffix(n)
}

// PossessiveNumberSuffix sayının iyelik eki: "i", "ı", "u", "ü", "si", "sı", "su", "sü".
func PossessiveNumberSuffix(n int64) string { return possessiveWord(NumberWord(n)) }

// Possessive metne 3. tekil iyelik eki: "%82’si", "%35’i", "Ayşe’si".
func Possessive(text string) string { return text + Apostrophe + PossessiveSuffix(text) }

// PossessiveSuffix metnin iyelik eki.
func PossessiveSuffix(text string) string { return possessiveWord(SpokenTail(text)) }

func possessiveWord(word string) string {
	s := ""
	if endsWithVowel(word) {
		s = "s"
	}
	return s + fourWayVowel(word)
}

// AblativeNoun cins isim gibi yazılan hesap adının ayrılma hâli, kesmesiz:
// "Maaş hesabından", "Cüzdandan", "Nakitten". Son kelime sayıysa kesmeyle:
// "Kart 4821’den".
func AblativeNoun(name string) string {
	word := SpokenTail(name)
	vowel, consonant := vowelE(word), consonantD(word)
	if _, ok := numericReading(lastToken(name)); ok {
		return name + Apostrophe + consonant + vowel + "n"
	}
	// "Maaş hesabı" gibi iyelikli tamlama: araya "n" girer.
	if len(strings.Fields(name)) > 1 {
		if r, ok := lastRune(word); ok && (r == 'ı' || r == 'i' || r == 'u' || r == 'ü') {
			return name + "nd" + vowel + "n"
		}
	}
	return name + consonant + vowel + "n"
}

// Conjunction ayrı yazılan "de/da" bağlacı: "Yeme-içme de", "Ulaşım da".
func Conjunction(word string) string {
	if isFront(SpokenTail(word)) {
		return "de"
	}
	return "da"
}

// SpokenTail ekin bakacağı kelime (küçük harf): metnin son kelimesi; sayıysa
// okunuşunun son kelimesi, ay kısaltmasıysa ayın adı.
func SpokenTail(text string) string {
	token := lastToken(text)
	if n, ok := numericReading(token); ok {
		return NumberWord(n)
	}
	word := strings.ToLowerSpecial(unicode.TurkishCase, token)
	if full, ok := monthAbbreviations[word]; ok {
		return full
	}
	return word
}

// NumberWord sayının okunuşundaki son kelime: 7 → "yedi", 30 → "otuz",
// 200 → "yüz", 2000 → "bin", 0 → "sıfır".
func NumberWord(number int64) string {
	ones := [...]string{"", "bir", "iki", "üç", "dört", "beş", "altı", "yedi", "sekiz", "dokuz"}
	tens := [...]string{"", "on", "yirmi", "otuz", "kırk", "elli", "altmış", "yetmiş", "seksen", "doksan"}
	n := uint64(number)
	if number < 0 {
		n = uint64(-number)
	}
	switch {
	case n == 0:
		return "sıfır"
	case n%10 != 0:
		return ones[n%10]
	case n%100 != 0:
		return tens[n/10%10]
	case n%1_000 != 0:
		return "yüz"
	case n%1_000_000 != 0:
		return "bin"
	case n%1_000_000_000 != 0:
		return "milyon"
	}
	return "milyar"
}

func lastToken(text string) string {
	trimmed := strings.TrimSpace(text)
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return trimmed
	}
	return fields[len(fields)-1]
}

// numericReading sayı gibi okunan kelimenin okunacak kısmı: "%82" → 82,
// "1.250" → 1250, "2,5" → 5 (ondalık okunur), "12," → 12.
func numericReading(token string) (int64, bool) {
	body := token
	for {
		r, size := firstRune(body)
		if size == 0 || !strings.ContainsRune("%+-−", r) {
			break
		}
		body = body[size:]
	}
	body = strings.TrimRight(body, "%")
	if body == "" || body[0] < '0' || body[0] > '9' {
		return 0, false
	}
	for i := 0; i < len(body); i++ {
		c := body[i]
		if !(c >= '0' && c <= '9' || c == '.' || c == ',') {
			return 0, false
		}
	}
	digits := body
	if comma := strings.LastIndexByte(body, ','); comma >= 0 {
		fraction := onlyDigits(body[comma+1:])
		if fraction == "" {
			digits = body[:comma]
		} else {
			digits = fraction
		}
	}
	digits = onlyDigits(digits)
	if len(digits) > 18 {
		digits = digits[len(digits)-18:]
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func onlyDigits(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func firstRune(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}

func lastRune(s string) (rune, bool) {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0, false
	}
	return rs[len(rs)-1], true
}

// lastVowel kelimedeki son ünlü.
func lastVowel(word string) (rune, bool) {
	rs := []rune(word)
	for i := len(rs) - 1; i >= 0; i-- {
		if isVowel(rs[i]) {
			return rs[i], true
		}
	}
	return 0, false
}

// lastLetter kelimedeki son harf.
func lastLetter(word string) (rune, bool) {
	rs := []rune(word)
	for i := len(rs) - 1; i >= 0; i-- {
		if unicode.IsLetter(rs[i]) {
			return rs[i], true
		}
	}
	return 0, false
}

// isFront son ünlü ince mi? Ünlüsüz kelime (ör. "TL") ince sayılır.
func isFront(word string) bool {
	v, ok := lastVowel(word)
	return !ok || isFrontVowel(v)
}

func endsWithVowel(word string) bool {
	r, ok := lastLetter(word)
	return ok && isVowel(r)
}

func endsHard(word string) bool {
	r, ok := lastLetter(word)
	return ok && isHard(r)
}

func vowelE(word string) string {
	if isFront(word) {
		return "e"
	}
	return "a"
}

func consonantD(word string) string {
	if endsHard(word) {
		return "t"
	}
	return "d"
}

// fourWayVowel dörtlü ünlü uyumu: a/ı → ı, e/i → i, o/u → u, ö/ü → ü.
func fourWayVowel(word string) string {
	v, _ := lastVowel(word)
	switch v {
	case 'a', 'ı':
		return "ı"
	case 'o', 'u':
		return "u"
	case 'ö', 'ü':
		return "ü"
	}
	return "i"
}
