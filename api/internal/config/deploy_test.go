package config

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Kurulum paketi ile yapılandırma ayrışmasın: deploy/docker-compose.prod.yml
// API'ye değişkenleri tek tek geçirir (environment listesi). config.Load'un
// okuduğu her değişken orada olmalı (yalnızca dev ve test değişkenleri hariç),
// listede Load'un okumadığı değişken kalmamalı; compose'un ${…} ile okuduğu her
// değişken de deploy/.env.production.example'da açıklanmalı.

// notDeployed sunucuya bilerek geçirilmeyenler (dev ve testler).
var notDeployed = []string{"DEV_TOKEN", "APPLE_JWKS_URL", "GOOGLE_JWKS_URL", "APPLE_AUTH_URL"}

func deployFile(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "deploy", name))
	if err != nil {
		t.Fatalf("deploy/%s okunamadı: %v", name, err)
	}
	return string(raw)
}

// loadKeys config.Load'un okuduğu bütün değişkenler.
func loadKeys(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	base := map[string]string{"MONGO_URI": "mongodb://mongo:27017/yabidi", "JWT_SECRET": strongSecret}
	if _, err := Load(func(k string) string { seen[k] = true; return base[k] }); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// composeAPIEnv compose dosyasında api hizmetinin environment anahtarları.
func composeAPIEnv(t *testing.T, compose string) []string {
	t.Helper()
	var keys []string
	inAPI, inEnv := false, false
	key := regexp.MustCompile(`^      ([A-Z0-9_]+):`)
	sc := bufio.NewScanner(strings.NewReader(compose))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "  api:":
			inAPI = true
		case inAPI && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && strings.TrimSpace(line) != "":
			inAPI, inEnv = false, false // sonraki hizmet
		case inAPI && line == "    environment:":
			inEnv = true
		case inEnv && strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     "):
			inEnv = false // environment bitti
		case inEnv:
			if m := key.FindStringSubmatch(line); m != nil {
				keys = append(keys, m[1])
			}
		}
	}
	if len(keys) == 0 {
		t.Fatal("compose'da api.environment bulunamadı")
	}
	return keys
}

func TestComposeMatchesConfig(t *testing.T) {
	compose := deployFile(t, "docker-compose.prod.yml")
	env := composeAPIEnv(t, compose)
	for _, k := range loadKeys(t) {
		if !slices.Contains(env, k) && !slices.Contains(notDeployed, k) {
			t.Errorf("%s config.go'da okunuyor ama deploy/docker-compose.prod.yml api.environment'ta yok", k)
		}
	}
	keys := loadKeys(t)
	for _, k := range env {
		if !slices.Contains(keys, k) {
			t.Errorf("%s compose api.environment'ta var ama config.Load okumuyor (eski ya da yanlış ad)", k)
		}
	}
	for _, k := range notDeployed {
		if slices.Contains(env, k) {
			t.Errorf("%s yalnızca dev ve testlerde kullanılır; sunucuya geçirilmemeli", k)
		}
	}
}

func TestEnvExampleCoversCompose(t *testing.T) {
	compose := deployFile(t, "docker-compose.prod.yml")
	example := deployFile(t, ".env.production.example")
	vars := map[string]bool{}
	for _, m := range regexp.MustCompile(`\$\{([A-Z0-9_]+)`).FindAllStringSubmatch(compose, -1) {
		vars[m[1]] = true
	}
	for v := range vars {
		if !regexp.MustCompile(`(?m)^` + v + `=`).MatchString(example) {
			t.Errorf("%s compose'da okunuyor ama deploy/.env.production.example'da yok", v)
		}
	}
	// Örnek dosya compose'un okumadığı bir API değişkeni taşımamalı (yedek değişkenleri hariç: backup.sh okur).
	for _, m := range regexp.MustCompile(`(?m)^([A-Z0-9_]+)=`).FindAllStringSubmatch(example, -1) {
		if !vars[m[1]] && !strings.HasPrefix(m[1], "BACKUP_") {
			t.Errorf("%s örnek dosyada var ama compose okumuyor", m[1])
		}
	}
}
