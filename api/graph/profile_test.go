package graph

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// Kişinin adı ve fotoğraf sürümü (docs/decisions/auth-and-notifications.md §1).

const meFields = `{ me { id displayName givenName familyName email emailVerified provider photoVersion } }`

func meOf(t *testing.T, res gqlResp) map[string]any {
	t.Helper()
	if len(res.Errors) > 0 {
		t.Fatalf("hata: %+v", res.Errors)
	}
	return res.Data["me"].(map[string]any)
}

func TestMeNamesAndPhoto(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }}, false)
	g, _ := st.UpsertUser(ctx, store.ProviderGoogle, "g", store.Profile{Email: "ayse@gmail.com", EmailVerified: true,
		GivenName: "Ayşe", FamilyName: "Yılmaz"}, now)
	me := meOf(t, query(t, h, g.ID, meFields, nil))
	if me["displayName"] != "Ayşe Yılmaz" || me["givenName"] != "Ayşe" || me["familyName"] != "Yılmaz" ||
		me["email"] != "ayse@gmail.com" || me["emailVerified"] != true || me["provider"] != "GOOGLE" || me["photoVersion"] != nil {
		t.Fatalf("me: %v", me)
	}
	if _, err := st.PutPhoto(ctx, store.Photo{UserID: g.ID, Data: []byte("jpeg"), Source: store.PhotoSourceGoogle, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if me := meOf(t, query(t, h, g.ID, meFields, nil)); me["photoVersion"] != store.PhotoVersion([]byte("jpeg")) {
		t.Fatalf("fotoğraf sürümü: %v", me["photoVersion"])
	}
	if err := st.RemovePhoto(ctx, g.ID, now); err != nil {
		t.Fatal(err)
	}
	if me := meOf(t, query(t, h, g.ID, meFields, nil)); me["photoVersion"] != nil {
		t.Fatalf("kaldırılan fotoğraf: %v", me["photoVersion"])
	}
	// Eski kayıt (yalnızca tam ad): ad ve soyadı türetilir. Adsız kullanıcıda hepsi null.
	legacy, _ := st.UpsertUser(ctx, store.ProviderApple, "legacy", store.Profile{DisplayName: "Ali Rıza Kaya"}, now)
	if me := meOf(t, query(t, h, legacy.ID, meFields, nil)); me["givenName"] != "Ali Rıza" || me["familyName"] != "Kaya" {
		t.Fatalf("eski kayıt: %v", me)
	}
	anon, _ := st.UpsertUser(ctx, store.ProviderApple, "anon", store.Profile{}, now)
	if me := meOf(t, query(t, h, anon.ID, meFields, nil)); me["givenName"] != nil || me["familyName"] != nil || me["displayName"] != nil {
		t.Fatalf("adsız: %v", me)
	}
	// Silinmiş hesap: UNAUTHENTICATED (istemci oturumu kapatır).
	if err := st.DeleteUserData(ctx, anon.ID); err != nil {
		t.Fatal(err)
	}
	if res := query(t, h, anon.ID, meFields, nil); len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("silinmiş hesap: %+v", res)
	}
}

func TestUpdateMyName(t *testing.T) {
	st := memstore.New()
	ctx := context.Background()
	h := NewHandler(&Resolver{Store: st, Now: func() time.Time { return now }}, false)
	u, _ := st.UpsertUser(ctx, store.ProviderApple, "sub", store.Profile{}, now)
	const mutation = `mutation($g: String!, $f: String!) { updateMyName(givenName: $g, familyName: $f) { displayName givenName familyName } }`
	set := func(given, family string) gqlResp {
		t.Helper()
		return query(t, h, u.ID, mutation, map[string]any{"g": given, "f": family})
	}
	greeting := func() string {
		t.Helper()
		res := query(t, h, u.ID, `{ financeView { profile { userName } } }`, nil)
		if len(res.Errors) > 0 {
			t.Fatalf("görünüm: %+v", res.Errors)
		}
		return res.Data["financeView"].(map[string]any)["profile"].(map[string]any)["userName"].(string)
	}
	if greeting() != "" {
		t.Fatal("adsız kullanıcının selamlaması boş olmalı")
	}
	res := set("  Mehmet \t ", " Tursucu ")
	if len(res.Errors) > 0 {
		t.Fatalf("hata: %+v", res.Errors)
	}
	if got := res.Data["updateMyName"].(map[string]any); got["displayName"] != "Mehmet Tursucu" || got["givenName"] != "Mehmet" || got["familyName"] != "Tursucu" {
		t.Fatalf("yeni ad: %v", got)
	}
	if greeting() != "Mehmet" {
		t.Fatalf("selamlama adı izlemeli: %q", greeting())
	}
	// Eski istemcinin yazdığı selamlama adı ad değişince silinir.
	op(t, h, u.ID, `updateProfile(input: {userName: "Memo"})`, "", nil)
	if greeting() != "Memo" {
		t.Fatalf("yazılmış selamlama: %q", greeting())
	}
	if res := set("Mehmet Ali", "Tursucu"); len(res.Errors) > 0 {
		t.Fatalf("hata: %+v", res.Errors)
	}
	if greeting() != "Mehmet Ali" {
		t.Fatalf("ad değişince selamlama yeniden adı izlemeli: %q", greeting())
	}
	// Yalnızca soyadı geçerli; selamlama boş kalır.
	if res := set("", "Tursucu"); len(res.Errors) > 0 || greeting() != "" {
		t.Fatalf("yalnızca soyadı: %+v %q", res.Errors, greeting())
	}
	// Kurallar: ikisi birden boş olamaz, her biri en çok 50 karakter (içteki boşluklar teke iner).
	cases := map[string][2]string{
		"givenName: ad ve soyadı birden boş olamaz": {"  ", "\n"},
		"givenName: en çok 50 karakter olabilir":    {strings.Repeat("ş", 51), "Tursucu"},
		"familyName: en çok 50 karakter olabilir":   {"Mehmet", strings.Repeat("a", 51)},
	}
	for want, in := range cases {
		res := set(in[0], in[1])
		if len(res.Errors) == 0 || res.Errors[0].Extensions["code"] != "INVALID_INPUT" || res.Errors[0].Message != want {
			t.Errorf("%q: %+v", want, res.Errors)
		}
	}
	if res := set(strings.Repeat("ş", 50), "Ak  Su"); len(res.Errors) > 0 ||
		res.Data["updateMyName"].(map[string]any)["familyName"] != "Ak Su" {
		t.Fatalf("tam 50 karakter geçerli: %+v", res)
	}
	// Reddedilen istek yazmaz.
	if me := meOf(t, query(t, h, u.ID, meFields, nil)); me["givenName"] != strings.Repeat("ş", 50) {
		t.Fatalf("son geçerli ad kalmalı: %v", me["givenName"])
	}
	// Uygulamada değişen ad sonraki girişte ezilmez.
	if _, err := st.UpsertUser(ctx, store.ProviderApple, "sub", store.Profile{GivenName: "Apple", FamilyName: "Adı"}, now); err != nil {
		t.Fatal(err)
	}
	if me := meOf(t, query(t, h, u.ID, meFields, nil)); me["familyName"] != "Ak Su" {
		t.Fatalf("giriş kullanıcının adını ezmemeli: %v", me)
	}
	if res := query(t, h, store.ID{}, mutation, map[string]any{"g": "A", "f": "B"}); len(res.Errors) == 0 ||
		res.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("oturumsuz: %+v", res)
	}
}
