package textfmt

import (
	"regexp"
	"strings"
	"testing"
)

// Gerçek bir cevaptan (claude-sonnet-5, 27 Eylül 2026): model {{m:}} yerine çıplak kalın sayılar yazdı.
const bareReply = "Bu ay toplam **31860.40** harcamışsın, en büyük kalemler kira **12500**, market **4210** ve fatura **3120**."

func TestBareBoldAmountsBecomeBaseCurrencyTokens(t *testing.T) {
	cases := []struct{ currency, locale, want string }{
		{"TRY", "tr-TR", "Bu ay toplam **⟪31860.4|n|1⟫** harcamışsın, en büyük kalemler kira **⟪12500|n|0⟫**, market **⟪4210|n|0⟫** ve fatura **⟪3120|n|0⟫**."},
		{"", "tr-TR", "Bu ay toplam **⟪31860.4|n|1⟫** harcamışsın, en büyük kalemler kira **⟪12500|n|0⟫**, market **⟪4210|n|0⟫** ve fatura **⟪3120|n|0⟫**."},
		{"USD", "en-US", "Bu ay toplam **⟪31860.4|n|1|USD⟫** harcamışsın, en büyük kalemler kira **⟪12500|n|0|USD⟫**, market **⟪4210|n|0|USD⟫** ve fatura **⟪3120|n|0|USD⟫**."},
		{"cad", "en-CA", "Bu ay toplam **⟪31860.4|n|1|CAD⟫** harcamışsın, en büyük kalemler kira **⟪12500|n|0|CAD⟫**, market **⟪4210|n|0|CAD⟫** ve fatura **⟪3120|n|0|CAD⟫**."},
	}
	for _, c := range cases {
		if got := RenderFor(bareReply, c.locale, c.currency); got != c.want {
			t.Errorf("%s:\n%q\nbeklenen\n%q", c.currency, got, c.want)
		}
	}
}

func TestBareTwoDecimalAmounts(t *testing.T) {
	cases := map[string]string{
		"You spent 1,748.46 this month.":   "You spent ⟪1748.46|n|1|USD⟫ this month.",
		"Minimum payment: 31860.40, due.":  "Minimum payment: ⟪31860.4|n|1|USD⟫, due.",
		"Rent **2,000** and **-640.50**.":  "Rent **⟪2000|n|0|USD⟫** and **⟪-640.5|a|1|USD⟫**.",
		"Coffee 85.50 today.":              "Coffee 85.50 today.", // tam kısım 100'den küçük: dokunulmaz
		"Rate 4.25 per month.":             "Rate 4.25 per month.",
		"(**1,748.46**)":                   "(**⟪1748.46|n|1|USD⟫**)",
	}
	for in, want := range cases {
		if got := RenderFor(in, "en-US", "USD"); got != want {
			t.Errorf("RenderFor(%q) = %q, beklenen %q", in, got, want)
		}
	}
	if got := RenderFor("Asgari 1.748,46 oldu, kira **12.500**.", "tr-TR", "TRY"); got != "Asgari ⟪1748.46|n|1⟫ oldu, kira **⟪12500|n|0⟫**." {
		t.Errorf("tr: %q", got)
	}
}

// Tarih, yüzde, yıl, adet, süre, kesir, saat, ürün adı ve para birimi yazılmış tutarlar dokunulmaz.
func TestBareLeavesNonAmountsAlone(t *testing.T) {
	for _, currency := range []string{"TRY", "USD", "CAD"} {
		for _, in := range []string{
			"Bütçenin %82’si doldu, **%82** ve 82% aynı.",
			"Mayıs 2027’de borçsuz olabilirsin; **2027** sonu.",
			"**120** hareket, 12 ay, **9 ay**, 3 taksit, **365** gün.",
			"Due on 26.09 and 12.10.2026 at 14:30, installment 18/36.",
			"A101 ve BİM, kod 2B.",
			"Kira 12.500,00 ₺ ve 1.748,46 TL, $85.00, 100,50 $, € 2,000.00.",
			"You saved **1,500** dollars and **2,400** CAD.",
			"Aralık 3-5 gün, sayfa **1.5**.",
			"Numara 0212 444 12 12",
		} {
			got := RenderFor(in, "tr-TR", currency)
			if strings.Contains(got, "⟪") {
				t.Errorf("%s: %q yanlışlıkla tutar sayıldı: %q", currency, in, got)
			}
		}
	}
}

// Gizli mod: çevrilen her tutar belirteç içinde olmalı; belirteçler çıkarılınca rakam kalmamalı.
func TestBareAmountsAreHideableInAllCurrencies(t *testing.T) {
	token := regexp.MustCompile(`⟪[^⟫]*⟫`)
	for _, c := range []struct{ currency, locale, text string }{
		{"TRY", "tr-TR", bareReply},
		{"USD", "en-US", "You spent **2,418.06** on rent and **312.40** on groceries; balance 1,748.46."},
		{"CAD", "en-CA", "Your card balance is **3,120** and the minimum is 104.40."},
	} {
		got := RenderFor(c.text, c.locale, c.currency)
		rest := token.ReplaceAllString(got, "")
		if strings.ContainsAny(rest, "0123456789") {
			t.Errorf("%s: gizli modda görünecek rakam kaldı: %q", c.currency, rest)
		}
		for _, tok := range token.FindAllString(got, -1) {
			if c.currency != "TRY" && !strings.HasSuffix(tok, "|"+c.currency+"⟫") {
				t.Errorf("%s: belirteç para birimi taşımalı: %s", c.currency, tok)
			}
		}
	}
}

// Taban para birimi: işaretteki para birimi yoksa tabanınki; farklıysa düz metin.
func TestMarkupUsesBaseCurrency(t *testing.T) {
	cases := []struct{ in, currency, locale, want string }{
		{"{{m:1500}}", "USD", "en-US", "⟪1500|n|0|USD⟫"},
		{"{{m:1500|usd}}", "USD", "en-US", "⟪1500|n|0|USD⟫"},
		{"{{m+:-640.50}}", "CAD", "en-CA", "⟪-640.5|s|1|CAD⟫"},
		{"{{m:100.50|TRY}}", "USD", "en-US", "₺100.50"},
		{"{{m:100.50|USD}}", "TRY", "tr-TR", "100,50 $"},
		{"{{m:100.50}}", "", "tr-TR", "⟪100.5|n|1⟫"},
		{"{{m:100.50}}", "xx", "tr-TR", "⟪100.5|n|1⟫"},
	}
	for _, c := range cases {
		if got := RenderFor(c.in, c.locale, c.currency); got != c.want {
			t.Errorf("RenderFor(%q, %s) = %q, beklenen %q", c.in, c.currency, got, c.want)
		}
	}
}

// Akışta her kesimde aynı sonuç; yarım sayı ya da yarım kalın işaret gönderilmez.
func TestBareSplitAcrossChunks(t *testing.T) {
	inputs := []struct{ text, currency string }{
		{bareReply, "TRY"},
		{"You spent **2,418.06** on rent, 312.40 on food and saved **−250.00** in 12 months.", "USD"},
		{"Kart **3120** ve asgari 104.40; %20 ve 2027 aynı kaldı.", "CAD"},
	}
	for _, c := range inputs {
		want := RenderFor(c.text, "tr-TR", c.currency)
		for cut := 0; cut <= len(c.text); cut++ {
			f := NewFilterFor("tr-TR", c.currency)
			first := f.Push(c.text[:cut])
			got := first + f.Push(c.text[cut:]) + f.Flush()
			if got != want {
				t.Fatalf("%s kesim %d: %q, beklenen %q", c.currency, cut, got, want)
			}
		}
		f := NewFilterFor("tr-TR", c.currency)
		var b strings.Builder
		for i := 0; i < len(c.text); i++ {
			b.WriteString(f.Push(c.text[i : i+1]))
		}
		b.WriteString(f.Flush())
		if b.String() != want {
			t.Fatalf("%s bayt bayt: %q, beklenen %q", c.currency, b.String(), want)
		}
	}
}

func TestPlainModeLeavesBareNumbers(t *testing.T) {
	if got := RenderPlain("Ayda **1500** fazla", "tr-TR"); got != "Ayda **1500** fazla" {
		t.Errorf("çiplerde sayı olduğu gibi kalmalı: %q", got)
	}
}

func TestBareAmountsDetection(t *testing.T) {
	got := BareAmounts("Kira 12500, market **4210**, toplam 31.860,40 ve {{m:1500}} ile ⟪2000|n|0⟫; %82, 2027, 120 hareket, 9 ay, 26 Eylül.")
	want := []string{"12500", "4210", "31.860,40"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("BareAmounts = %q, beklenen %q", got, want)
	}
	if got := BareAmounts("Eylül’de {{m:31860.40}} harcadın; bütçenin %82’si doldu, Mayıs 2027’de borçsuz olabilirsin."); len(got) != 0 {
		t.Fatalf("işaretli metinde çıplak tutar olmamalı: %q", got)
	}
}
