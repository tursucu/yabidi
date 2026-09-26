package demoexport

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/calc"
)

var update = flag.Bool("update", false, "spec/mock-view.json dosyasını yeniden yaz")

func specPath(name string) string { return filepath.Join("..", "..", "..", "..", "spec", name) }

func build(t *testing.T) []byte {
	t.Helper()
	mock, err := os.ReadFile(specPath("mock-data.json"))
	if err != nil {
		t.Fatal(err)
	}
	query, err := os.ReadFile(filepath.Join("testdata", "financeview.graphql"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Build(mock, string(query))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestMockView spec/mock-view.json güncel mi (üretim deterministik: saat sabit,
// anahtarlar sıralı). Güncellemek için: go test ./internal/calc/demoexport -update
func TestMockView(t *testing.T) {
	got := build(t)
	path := specPath("mock-view.json")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("yazıldı: %s (%d bayt)", path, len(got))
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s yok: go test ./internal/calc/demoexport -update", path)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("spec/mock-view.json güncel değil: go test ./internal/calc/demoexport -update")
	}
}

// TestMockViewMatchesSwift dışa aktarılan görünüm, uygulamanın bugünkü Swift
// hesaplarıyla üretilmiş görünümle (calc/testdata/ios-mock-view.json) aynı:
// tutarlar ve metinler birebir, oranlar 1e-9 payla, tarihler İstanbul gününe
// göre; serverTime karşılaştırılmaz.
func TestMockViewMatchesSwift(t *testing.T) {
	var got, want map[string]any
	if err := json.Unmarshal(build(t), &got); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "ios-mock-view.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	delete(got["financeView"].(map[string]any), "serverTime")
	delete(want["financeView"].(map[string]any), "serverTime")
	var out []string
	compare("", got, want, &out)
	sort.Strings(out)
	if len(out) > 60 {
		out = append(out[:60], fmt.Sprintf("… %d fark daha", len(out)-60))
	}
	for _, line := range out {
		t.Error(line)
	}
}

func compare(path string, got, want any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen nesne", path, short(got)))
			return
		}
		// Swift Codable boş isteğe bağlı alanı yazmaz, GraphQL null yazar: ikisi aynıdır.
		for k, wv := range w {
			gv, ok := g[k]
			if !ok && wv != nil {
				*out = append(*out, fmt.Sprintf("%s.%s: yok (beklenen %v)", path, k, short(wv)))
				continue
			}
			compare(path+"."+k, gv, wv, out)
		}
		for k, gv := range g {
			if _, ok := w[k]; !ok && gv != nil {
				*out = append(*out, fmt.Sprintf("%s.%s: fazla alan %v", path, k, short(gv)))
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, short(got), short(want)))
			return
		}
		for i := range w {
			compare(fmt.Sprintf("%s[%d]", path, i), g[i], w[i], out)
		}
	case float64:
		g, ok := got.(float64)
		if !ok || math.Abs(g-w) > 1e-9 {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
		}
	case string:
		g, ok := got.(string)
		if ok && g == w {
			return
		}
		if ok && sameDay(g, w) {
			return
		}
		*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, w))
	default:
		if fmt.Sprint(got) != fmt.Sprint(want) {
			*out = append(*out, fmt.Sprintf("%s: %v, beklenen %v", path, got, want))
		}
	}
}

// sameDay iki RFC 3339 zamanı İstanbul'da aynı güne düşüyorsa true.
func sameDay(a, b string) bool {
	if !strings.Contains(a, "T") || !strings.Contains(b, "T") {
		return false
	}
	ta, err1 := time.Parse(time.RFC3339Nano, a)
	tb, err2 := time.Parse(time.RFC3339Nano, b)
	if err1 != nil || err2 != nil {
		return false
	}
	loc := calc.Istanbul()
	return ta.In(loc).Format("2006-01-02") == tb.In(loc).Format("2006-01-02")
}

func short(v any) string {
	s := fmt.Sprint(v)
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}
