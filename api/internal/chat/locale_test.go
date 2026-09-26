package chat

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tursucu/yabidi/api/internal/aitest"
	"github.com/tursucu/yabidi/api/internal/store"
)

func TestNormalizeLocale(t *testing.T) {
	cases := map[string]string{
		"":           "en-US",
		"  ":         "en-US",
		"tr-TR":      "tr-TR",
		"tr":         "tr",
		"fr_CA":      "fr-CA",
		"en-CA":      "en-CA",
		"de-DE":      "de-DE",
		"x":          "en-US",
		"<script>":   "en-US",
		"fr--CA":     "en-US",
		"-fr":        "en-US",
		"zh-Hant-TW": "zh-Hant-TW",
	}
	for in, want := range cases {
		if got := normalizeLocale(in); got != want {
			t.Errorf("normalizeLocale(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

func TestTextsFollowLanguage(t *testing.T) {
	for locale, want := range map[string]struct{ prompt, disclaimer, unavailable string }{
		"tr-TR": {systemPromptTR, "Simülasyondur, tavsiye değildir.", aiUnavailableTR},
		"en-US": {systemPromptEN, "Simulation, not advice.", "The assistant isn’t available right now. Try again in a moment."},
		"en-CA": {systemPromptEN, "Simulation, not advice.", "The assistant isn’t available right now. Try again in a moment."},
		"fr-CA": {systemPromptEN, "Simulation, pas un conseil.", "L’assistant n’est pas disponible pour le moment. Réessayez dans un instant."},
		"de-DE": {systemPromptEN, "Simulation, not advice.", "The assistant isn’t available right now. Try again in a moment."},
	} {
		tx := textsFor(locale)
		if tx.System != want.prompt || tx.Disclaimer != want.disclaimer || tx.AIUnavailable != want.unavailable {
			t.Errorf("%s: istem, uyarı ya da hata metni yanlış: %q / %q", locale, tx.Disclaimer, tx.AIUnavailable)
		}
	}
	// Tutar işareti kuralı iki istemde de en başta.
	for name, prompt := range map[string]string{"tr": systemPromptTR, "en": systemPromptEN} {
		money := strings.Index(prompt, "{{m:1748.46}}")
		voice := strings.Index(prompt, "## ")
		if money < 0 || money > strings.Index(prompt[voice+3:], "## ")+voice+3 {
			t.Errorf("%s: para kuralı ilk bölümde olmalı", name)
		}
	}
}

func TestFrenchCanadianGetsEnglishPromptWithReplyLanguage(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Vous avez dépensé {{m:31860.40}} ce mois-ci, dont **12500** pour le loyer.")))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Combien ai-je dépensé ?"}, "locale": "fr-CA"})
	// Tutar kuralları her dilde: işaret ve işaretsiz kalın tutar belirtece çevrilir.
	if got := res.text(); got != "Vous avez dépensé ⟪31860.4|n|1⟫ ce mois-ci, dont **⟪12500|n|0⟫** pour le loyer." {
		t.Fatalf("metin: %q", got)
	}
	req := e.ai.Requests()[0]
	sys := req["system"].([]any)[0].(map[string]any)["text"].(string)
	if sys != systemPromptEN {
		t.Fatal("fr-CA İngilizce istemle konuşmalı")
	}
	msgs := aitest.Messages(req)
	last := aitest.AllText(msgs[len(msgs)-1])
	for _, want := range []string{"<reply_language>fr-CA</reply_language>", "<disclaimer>Simulation, pas un conseil.</disclaimer>"} {
		if !strings.Contains(last, want) {
			t.Fatalf("kullanıcı turunda %s yok", want)
		}
	}
}

func TestMissingLocaleDefaultsToEnglish(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Hi.")))
	req := map[string]any{"v": 1, "message": map[string]any{"text": "hi"}, "locale": ""}
	res := e.post(e.user.ID, req)
	if res.text() != "Hi." {
		t.Fatalf("metin: %q", res.text())
	}
	sent := e.ai.Requests()[0]
	if sent["system"].([]any)[0].(map[string]any)["text"].(string) != systemPromptEN {
		t.Fatal("dil yoksa İngilizce istem bekleniyordu")
	}
	msgs := aitest.Messages(sent)
	if !strings.Contains(aitest.AllText(msgs[len(msgs)-1]), "<reply_language>en-US</reply_language>") {
		t.Fatal("varsayılan cevap dili en-US olmalı")
	}
}

func TestTurkishTurnHasNoLanguageTags(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("Tamam.")))
	e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "merhaba"}, "locale": "tr-TR"})
	msgs := aitest.Messages(e.ai.Requests()[0])
	if strings.Contains(aitest.AllText(msgs[len(msgs)-1]), "<reply_language>") {
		t.Fatal("Türkçe turda dil etiketi olmamalı (istem Türkçe)")
	}
}

func TestUnavailableAndRefusalFollowLocale(t *testing.T) {
	for locale, want := range map[string]string{
		"fr-CA": "L’assistant n’est pas disponible pour le moment. Réessayez dans un instant.",
		"en-US": "The assistant isn’t available right now. Try again in a moment.",
		"tr-TR": aiUnavailableTR,
	} {
		e := newEnv(t)
		e.h.AI = nil
		res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "?"}, "locale": locale})
		if len(res.events) != 1 || res.events[0]["message"] != want {
			t.Errorf("%s: %v", locale, res.events)
		}
	}
	e := newEnv(t, aitest.Message("refusal"))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "..."}, "locale": "fr-CA"})
	if !strings.HasPrefix(res.text(), "Je ne peux pas vous aider sur ce point.") {
		t.Fatalf("ret metni Fransızca olmalı: %q", res.text())
	}
}

func TestProjectionDisclaimerInFrench(t *testing.T) {
	e := newEnv(t,
		aitest.Message("tool_use", aitest.Text("Voici vos dettes."), aitest.ToolUse("toolu_d", "show_debts", `{}`)),
		aitest.Message("end_turn", aitest.Text("Vous pourriez être sans dette en juin 2027.")))
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "Mes dettes ?"}, "locale": "fr-CA"})
	if !strings.HasSuffix(res.text(), "Simulation, pas un conseil.") {
		t.Fatalf("uyarı Fransızca eklenmeli: %q", res.text())
	}
}

func TestErrorTextsFollowLocale(t *testing.T) {
	cases := []struct {
		err    error
		locale string
		code   string
		text   string
	}{
		{context.DeadlineExceeded, "fr-CA", "timeout", "La réponse a pris trop de temps. Réessayez."},
		{context.DeadlineExceeded, "en-US", "timeout", "The reply took too long. Try again."},
		{context.DeadlineExceeded, "tr-TR", "timeout", "Cevap zaman aşımına uğradı. Tekrar dene."},
		{&anthropic.Error{StatusCode: 529}, "fr-CA", "ai_overloaded", "L’assistant est très sollicité en ce moment. Réessayez dans un instant."},
		{&anthropic.Error{StatusCode: 400}, "en-CA", "ai_error", "The assistant couldn’t reply. Try again."},
		{errors.New("x"), "fr", "internal", "Un problème est survenu. Réessayez."},
	}
	for _, c := range cases {
		code, text := classify(c.err, c.locale)
		if code != c.code || text != c.text {
			t.Errorf("classify(%v, %s) = %s %q", c.err, c.locale, code, text)
		}
	}
}

func TestQuotaTextFollowsLocale(t *testing.T) {
	loc, _ := time.LoadLocation("Europe/Istanbul")
	resets := time.Date(2026, 10, 1, 0, 0, 0, 0, loc)
	cases := []struct {
		limit  int
		locale string
		want   string
	}{
		{10, "tr-TR", "Bu ayki 10 ücretsiz mesaj hakkın doldu. Hakların 1 Eki’de yenilenir."},
		{10, "en-US", "You’ve used your 10 free messages for this month. They renew on Oct 1."},
		{1, "en-CA", "You’ve used your 1 free message for this month. It renews on Oct 1."},
		{10, "fr-CA", "Vous avez utilisé vos 10 messages gratuits de ce mois-ci. Ils seront renouvelés le 1er octobre."},
		{1, "fr-CA", "Vous avez utilisé votre 1 message gratuit de ce mois-ci. Il sera renouvelé le 1er octobre."},
	}
	for _, c := range cases {
		if got := quotaMessage(c.limit, resets, c.locale); got != c.want {
			t.Errorf("%s/%d: %q", c.locale, c.limit, got)
		}
	}
}

func TestTokensUseProfileBaseCurrency(t *testing.T) {
	e := newEnv(t, aitest.Message("end_turn", aitest.Text("You spent {{m:1500}} on rent and **2,418.06** in total; {{m:100|TRY}} was in lira.")))
	usd := "USD"
	if _, _, err := e.store.ApplyFinanceChanges(context.Background(), e.user.ID,
		store.FinanceChanges{Profile: &store.FinanceProfilePatch{BaseCurrency: &usd}}, fixedNow); err != nil {
		t.Fatal(err)
	}
	res := e.post(e.user.ID, map[string]any{"message": map[string]any{"text": "spending?"}, "locale": "en-US"})
	want := "You spent ⟪1500|n|0|USD⟫ on rent and **⟪2418.06|n|1|USD⟫** in total; ₺100 was in lira."
	if res.text() != want {
		t.Fatalf("metin:\n%q\nbeklenen\n%q", res.text(), want)
	}
}
