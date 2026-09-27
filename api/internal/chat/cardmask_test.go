package chat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// maskingFixture spec/document-masking.json (telefonun maskeleme kuralları).
type maskingFixture struct {
	Cases []struct {
		ID       string         `json:"id"`
		Names    []string       `json:"names"`
		Input    string         `json:"input"`
		Expected string         `json:"expected"`
		Counts   map[string]int `json:"counts"`
	} `json:"cases"`
}

// Sunucunun kart güvenlik ağı telefonun kart kuralının aynısıdır: yalnızca kart
// maskesi (ya da hiç maske) bekleyen örneklerde çıktı birebir aynıdır; bütün
// örneklerde telefonun maskelediği metin sunucuda değişmez.
func TestCardMaskMatchesPhoneRules(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "spec", "document-masking.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f maskingFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, c := range f.Cases {
		// Yarı maskeli numaranın "•••• 1234" biçimine inmesi telefonun biçim kuralıdır (numara zaten gizli).
		onlyCards := len(c.Names) == 0 && !strings.HasPrefix(c.ID, "card.partial")
		for kind := range c.Counts {
			if kind != "card" {
				onlyCards = false
			}
		}
		if onlyCards {
			got, n := maskCardNumbers(c.Input)
			if got != c.Expected || n != c.Counts["card"] {
				t.Errorf("%s: %q (%d), beklenen %q (%d)", c.ID, got, n, c.Expected, c.Counts["card"])
			}
			checked++
		}
		if got, n := maskCardNumbers(c.Expected); got != c.Expected || n != 0 {
			t.Errorf("%s: maskelenmiş metin değişmemeli: %q", c.ID, got)
		}
	}
	if checked < 20 {
		t.Fatalf("kart örnekleri eksik: %d", checked)
	}
}

// Telefon maskelemeyi atlasa da kart numarası modele ve kayda gitmez.
func TestAttachmentCardNumberMaskedOnServer(t *testing.T) {
	msg := MessageIn{Attachments: []Attachment{{"document", "photo", 1, "KART NO 4111 1111 1111 1111\nTOPLAM 244,90\nTarih 26.09.2026"}}}
	req := Request{V: 1, Message: &msg}
	if code, text := validateRequest(&req); code != "" {
		t.Fatalf("%s %s", code, text)
	}
	if got := msg.Attachments[0].Text; got != "KART NO •••• 1111\nTOPLAM 244,90\nTarih 26.09.2026" {
		t.Fatalf("metin: %q", got)
	}
}
