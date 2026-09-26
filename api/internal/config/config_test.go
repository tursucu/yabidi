package config

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func base() map[string]string {
	return map[string]string{
		"APP_ENV":    "dev",
		"MONGO_URI":  "mongodb://mongo:27017/yabidi",
		"JWT_SECRET": strings.Repeat("s", 40),
	}
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(base()))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.MongoDatabase != "yabidi" || c.ChatModel != "claude-sonnet-5" {
		t.Fatalf("varsayılanlar yanlış: %+v", c)
	}
	if c.AIEnabled() {
		t.Fatal("anahtar yokken AI açık olmamalı")
	}
	if c.ChatEffort != "low" {
		t.Fatalf("effort: %q", c.ChatEffort)
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	m := base()
	m["JWT_SECRET"] = "short"
	if _, err := Load(env(m)); err == nil {
		t.Fatal("kısa JWT_SECRET reddedilmeli")
	}
}

func TestPlaceholderSecretOnlyInDev(t *testing.T) {
	m := base()
	m["JWT_SECRET"] = PlaceholderJWTSecret
	c, err := Load(env(m))
	if err != nil {
		t.Fatalf("dev'de yer tutucu uyarıyla kabul edilmeli: %v", err)
	}
	if len(c.Warnings) == 0 {
		t.Fatal("uyarı bekleniyordu")
	}
	m["APP_ENV"] = "prod"
	if _, err := Load(env(m)); err == nil {
		t.Fatal("prod'da yer tutucu reddedilmeli")
	}
}

func TestDevTokenIgnoredOutsideDev(t *testing.T) {
	m := base()
	m["APP_ENV"] = "prod"
	m["DEV_TOKEN"] = strings.Repeat("d", 20)
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if c.DevTokenEnabled() || c.DevToken != "" {
		t.Fatal("prod'da dev token kapalı olmalı")
	}
}

func TestGoogleClientIDs(t *testing.T) {
	m := base()
	m["GOOGLE_CLIENT_IDS"] = " a.apps.googleusercontent.com, ,b.apps.googleusercontent.com "
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.GoogleClientIDs) != 2 || c.GoogleClientIDs[1] != "b.apps.googleusercontent.com" {
		t.Fatalf("client id listesi: %v", c.GoogleClientIDs)
	}
}

func TestStringHidesSecrets(t *testing.T) {
	m := base()
	m["ANTHROPIC_API_KEY"] = "sk-ant-secret-value"
	c, err := Load(env(m))
	if err != nil {
		t.Fatal(err)
	}
	s := c.String()
	if strings.Contains(s, "sk-ant") || strings.Contains(s, string(c.JWTSecret)) {
		t.Fatalf("String sır sızdırıyor: %s", s)
	}
}
