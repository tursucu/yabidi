package store

import (
	"testing"
	"time"
)

// Taban para birimi: kullanıcı yazdıysa o; yazmadıysa ülkeden (US USD, CA CAD,
// TR TRY, başka ülke USD); ülke de yoksa eski kullanıcının TRY'si.
func TestResolveBaseCurrency(t *testing.T) {
	ptr := func(s string) *string { return &s }
	cases := []struct {
		country, currency *string
		want              string
	}{
		{nil, nil, "TRY"},
		{ptr("US"), nil, "USD"},
		{ptr("CA"), nil, "CAD"},
		{ptr("TR"), nil, "TRY"},
		{ptr("DE"), nil, "USD"},
		{ptr("GB"), nil, "USD"},
		{ptr("US"), ptr("EUR"), "EUR"},
		{nil, ptr("CAD"), "CAD"},
		{ptr("CA"), ptr("TRY"), "TRY"},
	}
	for _, c := range cases {
		p := FinanceProfilePatch{Country: c.country, BaseCurrency: c.currency}.Resolve("")
		if p.BaseCurrency != c.want {
			t.Errorf("ülke %v, seçim %v: %s, beklenen %s", deref(c.country), deref(c.currency), p.BaseCurrency, c.want)
		}
	}
	if BaseCurrencyFor("") != DefaultBaseCurrency || BaseCurrencyFor("ca") != "CAD" {
		t.Error("BaseCurrencyFor")
	}
	p := FinanceProfilePatch{Country: ptr("CA"), Locale: ptr("fr-CA")}.Resolve("Ayşe")
	if p.Country != "CA" || p.Locale != "fr-CA" || p.UserName != "Ayşe" {
		t.Errorf("ülke ve dil: %+v", p)
	}
	if (FinanceProfilePatch{Country: ptr("US")}).Empty() || (FinanceProfilePatch{Locale: ptr("en-US")}).Empty() {
		t.Error("ülke ya da dil yazılan yama boş sayılmamalı")
	}
}

func deref(s *string) string {
	if s == nil {
		return "<yok>"
	}
	return *s
}

func TestNewestLocale(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 9, 27, h, 0, 0, 0, time.UTC) }
	devices := []Device{
		{Token: "a", Locale: "tr-TR", CreatedAt: at(1), UpdatedAt: at(5)},
		{Token: "b", Locale: "en-US", CreatedAt: at(2), UpdatedAt: at(9)},
		{Token: "c", Locale: "", CreatedAt: at(3), UpdatedAt: at(10)},
		{Token: "d", Locale: "fr-CA", CreatedAt: at(4), UpdatedAt: at(8)},
	}
	if got := NewestLocale(devices); got != "en-US" {
		t.Fatalf("en son güncellenen: %q", got)
	}
	// Güncelleme anı eşitse ilk kaydı yeni olan.
	devices[3].UpdatedAt = at(9)
	if got := NewestLocale(devices); got != "fr-CA" {
		t.Fatalf("eşitlikte yeni kayıt: %q", got)
	}
	if NewestLocale(nil) != "" || NewestLocale([]Device{{Token: "x"}}) != "" {
		t.Fatal("cihazsız ya da dilsiz: boş")
	}
}
