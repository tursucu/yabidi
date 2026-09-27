package i18n

import (
	"sort"
	"strconv"
	"strings"
)

// Kullanıcının dili (docs/decisions/markets-and-localization.md §1): uygulama
// her açılışta profile yazar (FinanceProfile.locale). Yazılmamışsa en son
// kaydolan cihazın dili (registerDevice); o da yoksa, ülke de boşsa yeni
// uygulamanın henüz hiçbir şey yazmadığı eski (Türk) kullanıcıdır: Türkçe
// kalır, tıpkı TRY taban para biriminin kalması gibi (store.BaseCurrencyFor).
// Ülke doluysa İngilizce, biçimler o ülkenin ("en-CA").

// LegacyLocale ülkesi ve dili yazılmamış eski kullanıcının dilidir.
const LegacyLocale = "tr-TR"

// MaxTagLen dil etiketinin en çok uzunluğu.
const MaxTagLen = 35

// UserLocale kullanıcının yerel ayarı (BCP 47): profildeki locale; yoksa en
// son kaydolan cihazın locale'i; o da yoksa ülke boşsa LegacyLocale, doluysa
// "en-<ülke>".
func UserLocale(profileLocale, deviceLocale, country string) string {
	switch {
	case profileLocale != "":
		return profileLocale
	case deviceLocale != "":
		return deviceLocale
	case country == "":
		return LegacyLocale
	}
	return "en-" + country
}

// NormalizeTag dil etiketini denetler ve düzenler: "_" → "-", birincil alt
// etiket 2–3 harf, diğerleri 1–8 harf ya da rakam, toplam en çok 35
// karakter. Büyük/küçük harf BCP 47 önerisine çevrilir: dil küçük, bölge
// büyük, yazı ilk harfi büyük ("EN_us" → "en-US", "zh-hant-tw" → "zh-Hant-TW").
// Geçersizse false.
func NormalizeTag(tag string) (string, bool) {
	tag = strings.ReplaceAll(strings.TrimSpace(tag), "_", "-")
	if tag == "" || len(tag) > MaxTagLen {
		return "", false
	}
	parts := strings.Split(tag, "-")
	if n := len(parts[0]); n < 2 || n > 3 || !allLetters(parts[0]) {
		return "", false
	}
	parts[0] = strings.ToLower(parts[0])
	extension := false // "-u-…" ve "-x-…" sonrası olduğu gibi (küçük harf)
	for i := 1; i < len(parts); i++ {
		p := parts[i]
		if p == "" || len(p) > 8 || !alnum(p) {
			return "", false
		}
		switch {
		case len(p) == 1:
			extension = true
			parts[i] = strings.ToLower(p)
		case extension:
			parts[i] = strings.ToLower(p)
		case len(p) == 2 && allLetters(p):
			parts[i] = strings.ToUpper(p)
		case len(p) == 4 && allLetters(p):
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		default:
			parts[i] = strings.ToLower(p)
		}
	}
	return strings.Join(parts, "-"), true
}

func allLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isLetter(s[i]) {
			return false
		}
	}
	return true
}

func alnum(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isLetter(s[i]) && !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// FromAcceptLanguage Accept-Language başlığındaki (q sırasıyla) ilk tr, fr ya
// da en etiketidir ("de-DE, fr-CA;q=0.8" → "fr-CA"); yoksa "en".
func FromAcceptLanguage(header string) string {
	type choice struct {
		tag string
		q   float64
	}
	var choices []choice
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(part, ";")
		tag := strings.TrimSpace(fields[0])
		q := 1.0
		for _, f := range fields[1:] {
			if v, ok := strings.CutPrefix(strings.TrimSpace(f), "q="); ok {
				if x, err := strconv.ParseFloat(v, 64); err == nil {
					q = x
				}
			}
		}
		if q <= 0 {
			continue
		}
		if norm, ok := NormalizeTag(tag); ok {
			choices = append(choices, choice{norm, q})
		}
	}
	sort.SliceStable(choices, func(i, j int) bool { return choices[i].q > choices[j].q })
	for _, c := range choices {
		switch primary(c.tag) {
		case "tr", "fr", "en":
			return c.tag
		}
	}
	return "en"
}

// primary etiketin birincil alt etiketi (küçük harf).
func primary(tag string) string {
	p, _, _ := strings.Cut(tag, "-")
	return strings.ToLower(p)
}
