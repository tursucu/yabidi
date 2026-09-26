package textfmt

import (
	"strings"
	"testing"
)

func TestRenderTokens(t *testing.T) {
	cases := map[string]string{
		"Eylül'de {{m:31860.40}} harcadın.": "Eylül'de ⟪31860.4|n|1⟫ harcadın.",
		"Asgari {{m:1748.46}}.":             "Asgari ⟪1748.46|n|1⟫.",
		"Bütçe {{m:1500}}":                  "Bütçe ⟪1500|n|0⟫",
		"{{m:1500.00}}":                     "⟪1500|n|1⟫",
		"{{m:-640.50}}":                     "⟪-640.5|a|1⟫",
		"{{m+:42500}}":                      "⟪42500|s|0⟫",
		"{{m+:-640}}":                       "⟪-640|s|0⟫",
		"{{m:1.748,46}}":                    "⟪1748.46|n|1⟫",
		"{{m:0.50}}":                        "⟪0.5|n|1⟫",
		"{{m:100.50|USD}}":                  "100,50 $",
		"{{m:100.50|try}}":                  "⟪100.5|n|1⟫",
		"{{m:abc}}":                         "abc",
		"düz {süslü} {{x}} metin":           "düz {süslü} {{x}} metin",
		"{{ boşluk }}":                      "{{ boşluk }}",
		"yarım {{m:12":                      "yarım {{m:12",
		"sonda {":                           "sonda {",
		"{{{m:5}}":                          "{⟪5|n|0⟫",
	}
	for in, want := range cases {
		if got := Render(in, "tr-TR"); got != want {
			t.Errorf("Render(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

// Akışta işaret parçalara bölünse de çıktı aynı olmalı.
func TestMarkupSplitAcrossChunks(t *testing.T) {
	inputs := []string{
		"Bu hafta dışarıda yemeye {{m:640}} harcadın, geçen hafta {{m:1055.00}} idi.",
		"Kalan {{m+:-220.5}} ve {{m:100|EUR}}; {tek} {{x}} son.",
		"Numara 0212 444 12 12 ve tutar {{m:1234567.89}}.",
	}
	for _, in := range inputs {
		want := Render(in, "tr-TR")
		// Her noktadan ikiye böl.
		for cut := 0; cut <= len(in); cut++ {
			f := NewFilter("tr-TR")
			got := f.Push(in[:cut]) + f.Push(in[cut:]) + f.Flush()
			if got != want {
				t.Fatalf("kesim %d: %q, beklenen %q", cut, got, want)
			}
		}
		// Bayt bayt (UTF-8 ortasından bile).
		f := NewFilter("tr-TR")
		var b strings.Builder
		for i := 0; i < len(in); i++ {
			b.WriteString(f.Push(in[i : i+1]))
		}
		b.WriteString(f.Flush())
		if b.String() != want {
			t.Fatalf("bayt bayt: %q, beklenen %q", b.String(), want)
		}
	}
}

func TestNoPartialTokenEmitted(t *testing.T) {
	f := NewFilter("tr-TR")
	for _, chunk := range []string{"Toplam {", "{m:17", "48.4", "6}", "} oldu."} {
		out := f.Push(chunk)
		if strings.Contains(out, "{") || strings.Contains(out, "}") {
			t.Fatalf("yarım işaret gönderildi: %q", out)
		}
	}
}

func TestPhoneGuard(t *testing.T) {
	cases := map[string]string{
		"Ara 0212 444 12 12 lütfen":    "Ara [numara kaldırıldı] lütfen",
		"+90 (850) 123-45-67 hattı":    "[numara kaldırıldı] hattı",
		"444 0 632":                    "[numara kaldırıldı]",
		"2026 yılında 3 taksit, 18/36": "2026 yılında 3 taksit, 18/36",
		"42.500.000 ve 1.748,46":       "42.500.000 ve ⟪1748.46|n|1⟫", // çıplak iki ondalıklı tutar belirtece (bare.go)
		"Tutar {{m:1234567.89}} büyük": "Tutar ⟪1234567.89|n|1⟫ büyük",
		"Kısa numara 112 yok sayılır":  "Kısa numara 112 yok sayılır",
	}
	for in, want := range cases {
		if got := Render(in, "tr-TR"); got != want {
			t.Errorf("Render(%q) = %q, beklenen %q", in, got, want)
		}
	}
	for locale, want := range map[string]string{
		"en-US": "call [number removed]",
		"fr-CA": "call [numéro supprimé]",
		"de-DE": "call [number removed]",
		"":      "call [number removed]",
	} {
		if got := Render("call 0800 123 4567", locale); got != want {
			t.Errorf("%s: %q", locale, got)
		}
	}
}

func TestRenderPlain(t *testing.T) {
	if got := RenderPlain("Ayda {{m:1000}} fazla", "tr-TR"); got != "Ayda 1.000 ₺ fazla" {
		t.Errorf("plain: %q", got)
	}
	if got := RenderPlain("{{m+:42500.00}}", "en-US"); got != "+₺42,500.00" {
		t.Errorf("plain en: %q", got)
	}
}
