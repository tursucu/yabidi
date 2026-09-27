import Foundation
import Testing
@testable import Yabidi

/// Tutar belirteçlerinin sesli okunuşu, gizli mod, akışta cümle ayırma ve konuşmanın bitişi.
@MainActor
@Suite struct AssistantSpeechTests {
    @Test func moneyTokensAreSpokenNaturally() {
        let source = "Toplam ⟪1748.46|n|1⟫, kira ⟪1500|n|0⟫; iade ⟪-640.5|a|1⟫, maaş ⟪42500|s|0⟫."
        let output = AsstSpeech.speakable(source, hidden: false, language: "tr")
        #expect(output.text == "Toplam 1748 lira 46 kuruş, kira 1500 lira; iade eksi 640 lira 50 kuruş, maaş artı 42500 lira.")
        #expect(output.maskedAmounts == 0)
    }

    @Test func singleAmounts() {
        #expect(AsstSpeech.amount(Decimal(string: "31860.4")!, sign: .never, decimals: true, language: "tr") == "31860 lira 40 kuruş")
        #expect(AsstSpeech.amount(Decimal(string: "0.5")!, sign: .never, decimals: true, language: "tr") == "0 lira 50 kuruş")
        #expect(AsstSpeech.amount(Decimal(string: "7442.76")!, sign: .never, decimals: false, language: "tr") == "7443 lira")
        #expect(AsstSpeech.amount(-85, sign: .always, decimals: true, language: "tr") == "eksi 85 lira")
        #expect(AsstSpeech.amount(0, sign: .always, decimals: false, language: "tr") == "0 lira")
    }

    @Test func hiddenAmountsAreNotSpoken() {
        let source = "Eylül’de ⟪31860.4|n|1⟫ harcadın; kira 12.500,00 ₺ ve dolar 100,50 $."
        let output = AsstSpeech.speakable(source, hidden: true, language: "tr")
        #expect(output.text == "Eylül’de gizli tutar harcadın; kira gizli tutar ve dolar gizli tutar.")
        #expect(output.maskedAmounts == 3)
        let hasDigits = output.text.contains { $0.isNumber }
        #expect(!hasDigits)
        #expect(AsstSpeech.hiddenNotice("tr") == "Tutarlar gizli olduğu için onları okumadım.")
    }

    @Test func markdownBulletsAndSymbolsBecomeSentences() {
        let source = "**Eylül** bütçen ⟪37500|n|0⟫.\n- Market ⟪450|n|0⟫ kaldı\n- Eğlence aştı\nTahmini faiz ≈ ⟪7443|n|0⟫ · son ödeme 12 Eki’de"
        let output = AsstSpeech.speakable(source, hidden: false, language: "tr")
        #expect(output.text == "Eylül bütçen 37500 lira. Market 450 lira kaldı, Eğlence aştı. Tahmini faiz yaklaşık 7443 lira, son ödeme 12 Ekim’de")
    }

    @Test func looseTurkishAmountsAreSpokenLikeTokens() {
        let output = AsstSpeech.speakable("Bu hafta 2.242,50 ₺ harcadın, en çok Market (1.842,50 ₺).", hidden: false, language: "tr")
        #expect(output.text == "Bu hafta 2242 lira 50 kuruş harcadın, en çok Market (1842 lira 50 kuruş).")
    }

    @Test func screenMasksLooseAmountsWhenHidden() {
        #expect(AsstText.resolve("Kira 12.500,00 ₺, market ⟪450|n|0⟫.", hidden: true) == "Kira ••••, market ••••.")
        #expect(AsstText.resolve("Kira 12.500,00 ₺.", hidden: false) == "Kira 12.500,00 ₺.")
        #expect(AsstText.resolve("⟪450|n|0⟫", hidden: true, spoken: true) == "gizli tutar")
    }

    @Test func streamingTextHidesPartialTokenAndClosesBold() {
        #expect(AsstText.resolve("Toplam ⟪1748.4", hidden: false, streaming: true) == "Toplam ")
        #expect(AsstText.resolve("en büyük kalem **Ev ve", hidden: false, streaming: true) == "en büyük kalem **Ev ve**")
        // Akış bitince yarım belirteç olduğu gibi kalır (sunucu bozuk belirteç göndermez).
        #expect(AsstText.resolve("Toplam ⟪1748.4", hidden: false) == "Toplam ⟪1748.4")
    }

    @Test func chunkerSplitsFinishedSentencesOnly() {
        var chunker = AsstSpeechChunker()
        #expect(chunker.next(in: "Eylül’de ⟪31860.4", final: false) == nil)
        #expect(chunker.next(in: "Eylül’de ⟪31860.4|n|1⟫ harcadın. En büyük", final: false) == "Eylül’de ⟪31860.4|n|1⟫ harcadın.")
        #expect(chunker.next(in: "Eylül’de ⟪31860.4|n|1⟫ harcadın. En büyük kalem kira.", final: false) == nil)
        #expect(chunker.next(in: "Eylül’de ⟪31860.4|n|1⟫ harcadın. En büyük kalem kira.", final: true) == " En büyük kalem kira.")
        #expect(chunker.next(in: "Eylül’de ⟪31860.4|n|1⟫ harcadın. En büyük kalem kira.", final: true) == nil)
    }

    @Test func chunkerTreatsNewlinesAsBoundaries() {
        var chunker = AsstSpeechChunker()
        #expect(chunker.next(in: "Toplam borcun ⟪52922.3|n|1⟫\n- Sıradaki", final: false) == "Toplam borcun ⟪52922.3|n|1⟫\n")
    }

    @Test func endOfSpeechAfterSilence() {
        var detector = EndOfSpeechDetector(silence: 1.2)
        detector.observe(level: 0.05, at: 0)
        detector.observe(level: 0.6, at: 0.2)
        // Metin gelmeden ses (gürültü) göndermez.
        #expect(!detector.shouldFinish(at: 5))
        detector.observe(text: "kahve", at: 1)
        #expect(!detector.shouldFinish(at: 2.1))
        #expect(detector.shouldFinish(at: 2.2))
        // Sürüp giden konuşma bitişi erteler.
        detector.observe(level: 0.7, at: 2.3)
        #expect(!detector.shouldFinish(at: 3.4))
        detector.observe(text: "kahve 85 lira", at: 3.0)
        #expect(!detector.shouldFinish(at: 4.1))
        #expect(detector.shouldFinish(at: 4.3))
        // Ortam gürültüsü (tabana yakın düzey) konuşma sayılmaz.
        detector.observe(level: 0.08, at: 4.4)
        #expect(detector.shouldFinish(at: 4.5))
    }

    @Test func sameTextDoesNotExtendListening() {
        var detector = EndOfSpeechDetector(silence: 1.2)
        detector.observe(text: "bütçem nasıl", at: 0)
        detector.observe(text: "bütçem nasıl ", at: 1)
        #expect(detector.shouldFinish(at: 1.2))
    }

    // MARK: Dil

    /// Otomatik uygulamanın dilidir (tr, en, fr, fr-CA); asistanın konuşmadığı bir dilde İngilizce. Seçim her şeyi geçer.
    @Test func languageChoiceResolvesToTurkishEnglishOrFrench() {
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "tr") == .tr)
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "en") == .en)
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "fr") == .fr)
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "fr-CA") == .fr)
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "de") == .en)
        #expect(AsstLanguage.resolve(.automatic, appLanguage: "") == .en)
        #expect(AsstLanguage.resolve(.turkish, appLanguage: "en") == .tr)
        #expect(AsstLanguage.resolve(.english, appLanguage: "tr") == .en)
        #expect(AsstLanguage.resolve(.french, appLanguage: "tr") == .fr)
    }

    /// Bölge cihazdan: İngilizce ve Fransızcada Kanada'da kanadalı çeşit, diğer bölgelerde en-US ve fr-FR; Türkçe tr-TR.
    @Test func languageVariantFollowsTheDeviceRegion() {
        #expect(AsstLanguage.locale(for: .tr, region: "TR").identifier(.bcp47) == "tr-TR")
        #expect(AsstLanguage.locale(for: .tr, region: "US").identifier(.bcp47) == "tr-TR")
        #expect(AsstLanguage.locale(for: .en, region: "US").identifier(.bcp47) == "en-US")
        #expect(AsstLanguage.locale(for: .en, region: "CA").identifier(.bcp47) == "en-CA")
        #expect(AsstLanguage.locale(for: .en, region: "TR").identifier(.bcp47) == "en-US")
        #expect(AsstLanguage.locale(for: .en, region: nil).identifier(.bcp47) == "en-US")
        #expect(AsstLanguage.locale(for: .fr, region: "CA").identifier(.bcp47) == "fr-CA")
        #expect(AsstLanguage.locale(for: .fr, region: "FR").identifier(.bcp47) == "fr-FR")
        #expect(AsstLanguage.locale(for: .fr, region: "BE").identifier(.bcp47) == "fr-FR")
    }

    /// Saklanan seçim: yoksa ya da tanınmıyorsa Otomatik. Tek çözümlenen dil tanımayı, sohbet isteğinin dilini ve yerel
    /// yedek asistanı birlikte belirler (paylaşılan ayar değiştirilmez: diğer testler aynı süreçte koşar).
    @Test func storedChoiceAndTheResolvedLanguageDriveEverything() {
        #expect(AsstLanguage.choice(stored: nil) == .automatic)
        #expect(AsstLanguage.choice(stored: "klingon") == .automatic)
        #expect(AsstLanguage.choice(stored: "fr") == .french)
        #expect(AsstLanguage.choice(stored: "automatic") == .automatic)

        let region = Locale.current.region?.identifier
        #expect(AsstLanguage.current == AsstLanguage.resolve(AsstLanguage.choice, appLanguage: L10n.language))
        #expect(AsstLanguage.locale.identifier(.bcp47) == AsstLanguage.locale(for: AsstLanguage.current, region: region).identifier(.bcp47))
        #expect(AsstLanguage.chatLocale == AsstLanguage.locale.identifier(.bcp47))
        #expect(ChatRequest(message: "x").locale == AsstLanguage.chatLocale)
        #expect(AsstLanguage.supportsLocalEngine == (AsstLanguage.current == .tr))
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        #expect(model.allowsLocalFallback == AsstLanguage.supportsLocalEngine)
        model.allowsLocalFallback = !AsstLanguage.supportsLocalEngine
        #expect(model.allowsLocalFallback != AsstLanguage.supportsLocalEngine)
    }

    /// Tanıma hazır değilse sayfa: indirilecek model ya da desteklenmeyen dil; hazırsa sayfa yok.
    @Test func speechAvailabilityMapsToTheLanguageSheet() {
        #expect(AsstSpeechIssue(.ready, voiceMode: false) == nil)
        #expect(AsstSpeechIssue(.needsDownload, voiceMode: true)?.kind == .needsDownload)
        #expect(AsstSpeechIssue(.unsupported, voiceMode: false)?.kind == .unsupported)
        #expect(AsstSpeechIssue(.unsupported, voiceMode: true)?.voiceMode == true)
    }

    /// Ayardaki seçenek adları: diller kendi dillerinde.
    @Test func languageOptionsUseEndonyms() {
        #expect(AsstLanguage.endonym(.tr) == "Türkçe")
        #expect(AsstLanguage.endonym(.en) == "English")
        #expect(AsstLanguage.endonym(.fr) == "Français")
        #expect(AsstLanguage.displayName(.fr, in: Locale(identifier: "tr_TR")) == "Fransızca")
        #expect(AsstLanguage.displayName(.en, in: Locale(identifier: "fr_CA")) == "anglais")
    }

    // MARK: Para birimli belirteç

    @Test func fourFieldTokensCarryTheCurrency() {
        let usd = AsstText.parseToken("1500|n|0|USD")
        #expect(usd == AsstText.MoneyToken(value: 1500, sign: .never, decimals: false, currency: "USD"))
        #expect(AsstText.parseToken("1748.46|a|1")?.currency == "TRY")
        #expect(AsstText.parseToken("1748.46|a|1|US") == nil)
        #expect(AsstText.parseToken("1748.46|a") == nil)
        #expect(AsstText.money(1500, decimals: false, currency: "CAD") == "⟪1500|n|0|CAD⟫")
        #expect(AsstText.money(1500, decimals: false) == "⟪1500|n|0⟫")
        // Ekranda tutar kendi para birimiyle; gizli modda gizli.
        #expect(AsstText.resolve("Kira ⟪1500|n|0|USD⟫.", hidden: false) == "Kira " + Fmt.money(1500, currency: "USD", sign: .never, decimals: false) + ".")
        #expect(AsstText.resolve("Kira ⟪1500|n|0|USD⟫.", hidden: true) == "Kira ••••.")
    }

    @Test func currenciesAreSpokenInTheirOwnWords() {
        let source = "You spent ⟪1748.46|n|1|USD⟫ and ⟪1|n|0|CAD⟫; refund ⟪-0.01|a|1|USD⟫."
        #expect(AsstSpeech.speakable(source, hidden: false, language: "en").text
                == "You spent 1748 dollars and 46 cents and 1 dollar; refund minus 0 dollars and 1 cent.")
        #expect(AsstSpeech.speakable("Loyer ⟪1500.5|n|1|CAD⟫.", hidden: false, language: "fr").text
                == "Loyer 1500 dollars et 50 cents.")
        #expect(AsstSpeech.speakable("Kira ⟪1500|n|0|USD⟫.", hidden: false, language: "tr").text == "Kira 1500 dolar.")
        #expect(AsstSpeech.amount(12, sign: .never, decimals: true, currency: "CHF", language: "en") == "12 CHF")
    }

    @Test func englishFormattedLooseAmounts() {
        // Sunucu taban dışındaki tutarı düz metin yazar: en biçimi "$1,748.46", "CAD1,500.00".
        #expect(AsstSpeech.speakable("Paid $1,748.46 and CAD1,500.00.", hidden: false, language: "en").text
                == "Paid 1748 dollars and 46 cents and 1500 dollars.")
        #expect(AsstText.resolve("Paid $1,748.46, €100.50 and CAD1,500.00.", hidden: true) == "Paid ••••, •••• and ••••.")
        #expect(AsstText.resolve("Kira 1.500,00 CAD ve −₺640,50.", hidden: true) == "Kira •••• ve ••••.")
        #expect(AsstText.resolve("Kira 1.500,00 CA$, CA$25.", hidden: true) == "Kira ••••, ••••.")
        #expect(AsstSpeech.speakable("Kira 1.500 CA$.", hidden: false, language: "en").text == "Kira 1500 dollars.")
        // "try" kelimesi para birimi değildir.
        #expect(AsstText.resolve("Let's try 100 more ideas.", hidden: true) == "Let's try 100 more ideas.")
        #expect(AsstSpeech.parseNumber("1,748.46")?.value == Decimal(string: "1748.46"))
        #expect(AsstSpeech.parseNumber("1.748,46")?.value == Decimal(string: "1748.46"))
        #expect(AsstSpeech.parseNumber("12.500")?.value == 12500)
        #expect(AsstSpeech.parseNumber("1,500")?.value == 1500)
        #expect(AsstSpeech.parseNumber("100,5")?.value == Decimal(string: "100.5"))
    }

    // MARK: Gizli mod güvenlik ağı

    @Test func bareAmountsAreHiddenOnScreenAndInSpeech() {
        let source = "Eylül’de **31860.40** harcadın; kira **12500**, faiz %4,25, 3 taksit, Haziran 2027."
        #expect(AsstText.resolve(source, hidden: true) == "Eylül’de **••••** harcadın; kira **••••**, faiz %4,25, 3 taksit, Haziran 2027.")
        #expect(AsstText.resolve(source, hidden: false) == source)
        let spoken = AsstSpeech.speakable(source, hidden: true, language: "tr")
        #expect(spoken.maskedAmounts == 2)
        #expect(!spoken.text.contains("31860") && !spoken.text.contains("12500"))
        #expect(spoken.text.contains("2027"))
    }

    @Test func streamingHiddenTextWaitsForTheNumberToFinish() {
        #expect(AsstText.resolve("Eylül’de 31.86", hidden: true, streaming: true) == "Eylül’de ")
        #expect(AsstText.resolve("Eylül’de 31.86", hidden: false, streaming: true) == "Eylül’de 31.86")
        #expect(AsstText.resolve("Eylül’de 31.860,40 harcadın", hidden: true, streaming: true) == "Eylül’de •••• harcadın")
    }
}
