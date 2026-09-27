package chat

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc/tr"
)

type localeKey struct{}

// withLocale isteğin dilini bağlama yazar (hata metinleri için).
func withLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// localeFrom bağlamdaki dil; yoksa en-US.
func localeFrom(ctx context.Context) string {
	if l, ok := ctx.Value(localeKey{}).(string); ok && l != "" {
		return l
	}
	return defaultLocale
}

// Sohbetin dili isteğin locale alanından gelir (BCP 47, ör. "tr-TR", "en-US",
// "fr-CA"). İlk pazarlar ABD, Kanada ve Türkiye:
//   - "tr" ile başlayan: Türkçe istem (prompt_tr.go).
//   - diğer her dil: İngilizce istem (prompt_en.go); kullanıcının dili ve o dildeki
//     uyarı cümlesi kullanıcı turunun bağlamına <reply_language> ve <disclaimer>
//     olarak girer (sistem istemi önbellek için bayt bayt sabit kalır).
//   - locale yoksa ya da bozuksa en-US.
// Sunucunun kullanıcıya gösterdiği metinler (hata, kota, uyarı, ret) tr, en ve
// fr'dir (i18n/strings.json › api.chat.*); başka diller İngilizce metni alır.

const defaultLocale = "en-US"

// normalizeLocale istemcinin locale değerini temizler: "_" → "-", boş ya da
// geçersizse en-US.
func normalizeLocale(l string) string {
	l = strings.ReplaceAll(strings.TrimSpace(l), "_", "-")
	if len(l) < 2 || len(l) > 35 {
		return defaultLocale
	}
	for _, r := range l {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return defaultLocale
		}
	}
	if l[0] == '-' || strings.Contains(l, "--") {
		return defaultLocale
	}
	return l
}

// isTurkish Türkçe istem ve metinler.
func isTurkish(locale string) bool {
	return strings.HasPrefix(strings.ToLower(locale), "tr")
}

// msgLang sunucu metinlerinin dili.
type msgLang int

const (
	langEN msgLang = iota
	langTR
	langFR
)

func langOf(locale string) msgLang {
	l := strings.ToLower(locale)
	switch {
	case strings.HasPrefix(l, "tr"):
		return langTR
	case strings.HasPrefix(l, "fr"):
		return langFR
	default:
		return langEN
	}
}

// chatMessages kullanıcıya giden sunucu metinleri: {en, tr, fr} (i18n/strings.json).
var chatMessages = map[string][3]string{
	"disclaimer": {"Simulation, not advice.", "Simülasyondur, tavsiye değildir.", "Simulation, pas un conseil."},
	"refusal": {"I can’t help with that. Want to look at this month’s spending instead?",
		"Bu konuda yardımcı olamıyorum. İstersen bu ayki harcamalarına bakalım.",
		"Je ne peux pas vous aider sur ce point. Voulez-vous plutôt regarder vos dépenses de ce mois-ci ?"},
	"error.unavailable": {"The assistant isn’t available right now. Try again in a moment.",
		"Asistan şu an kullanılamıyor. Biraz sonra tekrar dene.",
		"L’assistant n’est pas disponible pour le moment. Réessayez dans un instant."},
	"error.busy": {"The assistant is busy right now. Try again in a moment.",
		"Asistan şu an çok yoğun. Biraz sonra tekrar dene.",
		"L’assistant est très sollicité en ce moment. Réessayez dans un instant."},
	"error.timeout": {"The reply took too long. Try again.", "Cevap zaman aşımına uğradı. Tekrar dene.",
		"La réponse a pris trop de temps. Réessayez."},
	"error.failed": {"The assistant couldn’t reply. Try again.", "Asistan cevap veremedi. Tekrar dene.",
		"L’assistant n’a pas pu répondre. Réessayez."},
	"error.internal": {"Something went wrong. Try again.", "Beklenmeyen bir hata oldu. Tekrar dene.",
		"Un problème est survenu. Réessayez."},
	"error.conversationBusy": {"The assistant is still replying in this chat. Try again when it’s done.",
		"Bu sohbette bir cevap sürüyor. Bitince tekrar dene.",
		"L’assistant est encore en train de répondre dans cette discussion. Réessayez une fois sa réponse terminée."},
	"error.notFound":   {"Couldn’t find that chat.", "Sohbet bulunamadı.", "Discussion introuvable."},
	"error.saveFailed": {"Couldn’t save that.", "Kaydedilemedi.", "Impossible d’enregistrer."},
	"error.consentRequired": {"To use the assistant, allow it to use your data first.",
		"Asistanı kullanmak için önce verilerini kullanmasına izin ver.",
		"Pour utiliser l’assistant, autorisez-le d’abord à utiliser vos données."},
}

// message locale'in dilindeki metin (bilinmeyen anahtarda anahtarın kendisi).
func message(locale, key string) string {
	m, ok := chatMessages[key]
	if !ok {
		return key
	}
	switch langOf(locale) {
	case langTR:
		return m[1]
	case langFR:
		return m[2]
	default:
		return m[0]
	}
}

var frenchMonths = [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août",
	"septembre", "octobre", "novembre", "décembre"}

// quotaText 402 metni: "Bu ayki 10 ücretsiz mesaj hakkın doldu. Hakların 1 Eki’de yenilenir."
// (i18n › api.chat.quotaExceeded; İngilizce ve Fransızcada tekil/çoğul).
func quotaText(limit int, resets time.Time, locale string) string {
	switch langOf(locale) {
	case langTR:
		return fmt.Sprintf("Bu ayki %d ücretsiz mesaj hakkın doldu. Hakların %s yenilenir.", limit,
			tr.Locative(tr.DayMonth(resets, resets.Location())))
	case langFR:
		day := fmt.Sprintf("%d", resets.Day())
		if resets.Day() == 1 {
			day = "1er"
		}
		date := day + " " + frenchMonths[resets.Month()-1]
		if limit <= 1 {
			return fmt.Sprintf("Vous avez utilisé votre %d message gratuit de ce mois-ci. Il sera renouvelé le %s.", limit, date)
		}
		return fmt.Sprintf("Vous avez utilisé vos %d messages gratuits de ce mois-ci. Ils seront renouvelés le %s.", limit, date)
	default:
		date := resets.Format("Jan 2")
		if limit == 1 {
			return fmt.Sprintf("You’ve used your %d free message for this month. It renews on %s.", limit, date)
		}
		return fmt.Sprintf("You’ve used your %d free messages for this month. They renew on %s.", limit, date)
	}
}

// languageContext İngilizce istemle konuşulan dillerde kullanıcı turuna giden
// satırlar: cevap dili ve projeksiyon uyarısının o dildeki tam metni.
func languageContext(locale string) string {
	if isTurkish(locale) {
		return ""
	}
	return "<reply_language>" + locale + "</reply_language>\n<disclaimer>" + message(locale, "disclaimer") + "</disclaimer>\n"
}
