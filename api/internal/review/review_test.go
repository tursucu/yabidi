package review

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// Yalnızca testte kullanılan sır; gerçek sırlar ~/yabidi-secrets'ta durur.
const testSecret = "unit-fixture-k7Qp2vX9mZ4rT8wB1nL6yC3hF5jD0sGa"

// Değerler Python'un hmac ve hashlib modülleriyle, RFC 5869 HKDF elle
// yazılarak bağımsız hesaplandı: formül değişirse bu test kırılır.
func TestCodeHMACVector(t *testing.T) {
	key := Key([]byte(testSecret))
	if got := hex.EncodeToString(key); got != "69e50bd4c5c80b3716c55532387d73342fc60b3975b362c9c1f0fe3b40104fbd" {
		t.Fatalf("anahtar: %s", got)
	}
	if got := CodeHMAC(key, "review-us@yabidi.com", "482913"); got != "5f44aee674cfb1b8005100fcd112b1381f6cdb09109228bc8005ac58b2d81f33" {
		t.Fatalf("codeHMAC: %s", got)
	}
	if got := AccountKey("review-us@yabidi.com"); got != "ca9b515c33a8bb0a" {
		t.Fatalf("hesap anahtarı: %s", got)
	}
}

func entryJSON(email, hmac, dataset string) string {
	return fmt.Sprintf(`{"email":%q,"codeHMAC":%q,"dataset":%q}`, email, hmac, dataset)
}

func TestParseAccounts(t *testing.T) {
	h := strings.Repeat("ab", 32)
	got, err := ParseAccounts(`[` + entryJSON(" Review-US@Yabidi.com ", strings.ToUpper(h), "US") + `,` + entryJSON("review-limit@yabidi.com", h, "us") + `]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Email != "review-us@yabidi.com" || got[0].CodeHMAC != h || got[0].Dataset != "us" {
		t.Fatalf("kayıtlar: %+v", got)
	}

	bad := map[string]string{
		"JSON değil":          `review-us@yabidi.com:123456`,
		"boş dizi":            `[]`,
		"bilinmeyen alan":     `[{"email":"review-us@yabidi.com","codeHMAC":"` + h + `","dataset":"us","code":"482913"}]`,
		"başka alan adı":      `[` + entryJSON("review@gmail.com", h, "us") + `]`,
		"alt alan adı":        `[` + entryJSON("review@mail.yabidi.com", h, "us") + `]`,
		"yerel kısım boş":     `[` + entryJSON("@yabidi.com", h, "us") + `]`,
		"boşluklu adres":      `[` + entryJSON("rev iew@yabidi.com", h, "us") + `]`,
		"çift nokta":          `[` + entryJSON("rev..iew@yabidi.com", h, "us") + `]`,
		"tekrarlı adres":      `[` + entryJSON("a@yabidi.com", h, "us") + `,` + entryJSON("A@yabidi.com", h, "us") + `]`,
		"kısa özet":           `[` + entryJSON("review-us@yabidi.com", "abcd", "us") + `]`,
		"hex olmayan özet":    `[` + entryJSON("review-us@yabidi.com", strings.Repeat("zz", 32), "us") + `]`,
		"veri seti yok":       `[` + entryJSON("review-us@yabidi.com", h, "") + `]`,
		"veri seti yolu":      `[` + entryJSON("review-us@yabidi.com", h, "../us") + `]`,
		"iki dizi":            `[` + entryJSON("review-us@yabidi.com", h, "us") + `] []`,
		"altıdan fazla adres": "[" + strings.Join(sixEntries(h), ",") + "]",
	}
	for name, raw := range bad {
		if _, err := ParseAccounts(raw); err == nil {
			t.Errorf("%s: reddedilmeli", name)
		}
	}
}

func sixEntries(h string) []string {
	var out []string
	for i := 0; i < MaxAccounts+1; i++ {
		out = append(out, entryJSON(fmt.Sprintf("review-%d@yabidi.com", i), h, "us"))
	}
	return out
}

func TestWeakCodes(t *testing.T) {
	for _, code := range []string{"000000", "111111", "999999", "012345", "123456", "456789", "987654", "543210", "654321"} {
		if !WeakCode(code) {
			t.Errorf("%s zayıf sayılmalı", code)
		}
	}
	for _, code := range []string{"482913", "567890", "135791", "246810", "090909"} {
		if WeakCode(code) {
			t.Errorf("%s zayıf sayılmamalı", code)
		}
	}
	// Test sunucusunun sabit kodu inceleme kodu olamaz.
	if !WeakCode("246810", "246810") {
		t.Error("OTP_TEST_CODE zayıf sayılmalı")
	}
	for i := 0; i < 200; i++ {
		code, err := NewCode()
		if err != nil || !SixDigits(code) || WeakCode(code) {
			t.Fatalf("NewCode: %q %v", code, err)
		}
	}
}

func TestWeakEntries(t *testing.T) {
	key := Key([]byte(testSecret))
	entries := []Entry{
		{Email: "review-us@yabidi.com", CodeHMAC: CodeHMAC(key, "review-us@yabidi.com", "482913"), Dataset: "us"},
		{Email: "review-limit@yabidi.com", CodeHMAC: CodeHMAC(key, "review-limit@yabidi.com", "123456"), Dataset: "us"},
		{Email: "review-ca@yabidi.com", CodeHMAC: CodeHMAC(key, "review-ca@yabidi.com", "246810"), Dataset: "us"},
	}
	if got := fmt.Sprint(WeakEntries(key, entries)); got != "[1]" {
		t.Fatalf("zayıf: %s", got)
	}
	if got := fmt.Sprint(WeakEntries(key, entries, "246810")); got != "[1 2]" {
		t.Fatalf("test koduyla zayıf: %s", got)
	}
}

func TestAllowlistMatch(t *testing.T) {
	key := Key([]byte(testSecret))
	e := Entry{Email: "review-us@yabidi.com", CodeHMAC: CodeHMAC(key, "review-us@yabidi.com", "482913"), Dataset: "us"}
	l := NewAllowlist([]byte(testSecret), []Entry{e})
	got, ok := l.Lookup("review-us@yabidi.com")
	if !ok || got != e || l.Len() != 1 {
		t.Fatalf("lookup: %+v %t", got, ok)
	}
	if _, ok := l.Lookup("other@yabidi.com"); ok {
		t.Fatal("listede olmayan adres bulunmamalı")
	}
	if !l.Match(e, "482913") || !l.Match(e, " 482913 ") {
		t.Fatal("doğru kod geçmeli")
	}
	for _, bad := range []string{"482914", "48291", "4829130", "abcdef", ""} {
		if l.Match(e, bad) {
			t.Errorf("%q geçmemeli", bad)
		}
	}
	// Aynı kod başka adrese bağlı değildir: özet adresi de içerir.
	other := Entry{Email: "review-limit@yabidi.com", CodeHMAC: e.CodeHMAC}
	if l.Match(other, "482913") {
		t.Fatal("kod başka adreste geçmemeli")
	}
	// Başka sırla kurulan liste aynı kodu kabul etmez (JWT_SECRET değişince yeniden üretilir).
	if NewAllowlist([]byte(testSecret+"x"), []Entry{e}).Match(e, "482913") {
		t.Fatal("başka sırla geçmemeli")
	}
	var nilList *Allowlist
	if _, ok := nilList.Lookup("review-us@yabidi.com"); ok || nilList.Match(e, "482913") || nilList.Len() != 0 {
		t.Fatal("nil liste boş davranmalı")
	}
}
