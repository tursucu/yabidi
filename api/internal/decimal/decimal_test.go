package decimal

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestParseKeepsText(t *testing.T) {
	for _, s := range []string{
		"0", "-0", "0.00", "-0.00", "0.10", "8742.30", "3.195", "-640.00", "12500.00", "4.25", "20",
		"0.0000001",                                // Decimal128.String bunu "1E-7" yazar
		"9999999999999999999999999999999999",       // 34 basamak
		"123456789012345678901234567890.1234",      // 34 anlamlı basamak
		"1000000000000000000000000000000000000000", // 40 karakter, sondaki sıfırlar üsse gider
	} {
		d, err := Parse(s)
		if err != nil || d.String() != s {
			t.Fatalf("%q: %q %v", s, d, err)
		}
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]error{
		"":                                    ErrFormat,
		"12,50":                               ErrFormat,
		"1.748,46":                            ErrFormat,
		"1e5":                                 ErrFormat,
		"+5":                                  ErrFormat,
		".5":                                  ErrFormat,
		"5.":                                  ErrFormat,
		" 5":                                  ErrFormat,
		"NaN":                                 ErrFormat,
		"Infinity":                            ErrFormat,
		"٣":                                   ErrFormat, // ASCII dışı rakam
		strings.Repeat("1", 41):               ErrFormat,
		"99999999999999999999999999999999999": ErrPrecision, // 35 basamak
		"0.33333333333333333333333333333333333333": ErrPrecision,
	}
	for s, want := range cases {
		if _, err := Parse(s); !errors.Is(err, want) {
			t.Fatalf("%q: %v, beklenen %v", s, err, want)
		}
	}
}

func TestParseDropsLeadingZeros(t *testing.T) {
	for in, want := range map[string]string{"007.5": "7.5", "-007.50": "-7.50", "000": "0"} {
		if d, err := Parse(in); err != nil || d.String() != want {
			t.Fatalf("%q: %q %v", in, d, err)
		}
	}
}

func TestGraphQL(t *testing.T) {
	var d Decimal
	if err := d.UnmarshalGQL("8742.30"); err != nil || d != "8742.30" {
		t.Fatalf("metin: %q %v", d, err)
	}
	if err := d.UnmarshalGQL(json.Number("8742.3")); !errors.Is(err, ErrFormat) {
		t.Fatalf("sayı reddedilmeli: %v", err)
	}
	if err := d.UnmarshalGQL(8742.3); !errors.Is(err, ErrFormat) {
		t.Fatalf("float reddedilmeli: %v", err)
	}
	var buf bytes.Buffer
	MustParse("-640.00").MarshalGQL(&buf)
	if buf.String() != `"-640.00"` {
		t.Fatalf("çıktı: %s", buf.String())
	}
}

func TestBSONIsDecimal128(t *testing.T) {
	type doc struct {
		A Decimal  `bson:"a"`
		B *Decimal `bson:"b,omitempty"`
		C *Decimal `bson:"c,omitempty"`
	}
	raw, err := bson.Marshal(doc{A: MustParse("0.10"), B: MustParse("0").Ptr()})
	if err != nil {
		t.Fatal(err)
	}
	r := bson.Raw(raw)
	if r.Lookup("a").Type != bson.TypeDecimal128 || r.Lookup("b").Type != bson.TypeDecimal128 {
		t.Fatalf("Decimal128 bekleniyordu: %v", r)
	}
	if _, err := r.LookupErr("c"); err == nil {
		t.Fatal("nil alan yazılmamalı")
	}
	var out doc
	if err := bson.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.A != "0.10" || out.B == nil || *out.B != "0" || out.C != nil {
		t.Fatalf("geri okuma: %+v", out)
	}
	for _, s := range []string{"-0.00", "0.0000001", "1000000000000000000000000000000000000000", "3.195"} {
		raw, err := bson.Marshal(doc{A: MustParse(s)})
		if err != nil {
			t.Fatal(err)
		}
		var back doc
		if err := bson.Unmarshal(raw, &back); err != nil || back.A.String() != s {
			t.Fatalf("%q: %q %v", s, back.A, err)
		}
	}
	// Double gelirse (elle yazılmış belge) sessizce çevrilmez.
	bad, _ := bson.Marshal(bson.D{{Key: "a", Value: 12.5}})
	if err := bson.Unmarshal(bad, &out); err == nil {
		t.Fatal("double okunmamalı")
	}
	if _, err := bson.Marshal(doc{A: "12,5"}); err == nil {
		t.Fatal("geçersiz metin yazılmamalı")
	}
}
