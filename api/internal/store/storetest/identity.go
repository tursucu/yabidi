package storetest

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Ad, e-posta ve profil fotoğrafı kuralları (docs/decisions/auth-and-notifications.md §1).

func runIdentity(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("AdKurallari", func(t *testing.T) { testNameRules(t, newStore(t)) })
	t.Run("AdDegistir", func(t *testing.T) { testSetUserName(t, newStore(t)) })
	t.Run("EpostaDegistir", func(t *testing.T) { testSetUserEmail(t, newStore(t)) })
	t.Run("Fotograf", func(t *testing.T) { testPhotos(t, newStore(t)) })
}

func upsert(t *testing.T, s store.Store, provider, sub string, p store.Profile) store.User {
	t.Helper()
	u, err := s.UpsertUser(context.Background(), provider, sub, p, t0)
	if err != nil {
		t.Fatal(err)
	}
	read, err := s.GetUser(context.Background(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.GivenName != u.GivenName || read.FamilyName != u.FamilyName || read.DisplayName != u.DisplayName ||
		read.Email != u.Email || read.EmailVerified != u.EmailVerified {
		t.Fatalf("dönen kayıt saklananla aynı olmalı: %+v / %+v", u, read)
	}
	return u
}

func testNameRules(t *testing.T, s store.Store) {
	// Yeni kullanıcı her şeyi alır; ad temizlenir, 50 karaktere kısalır.
	g := upsert(t, s, store.ProviderGoogle, "g-name", store.Profile{Email: "ayse@gmail.com", EmailVerified: true,
		GivenName: "  Ayşe \n Nur ", FamilyName: "Yılmaz" + strings.Repeat("z", 60), DisplayName: "yok sayılır"})
	if g.GivenName != "Ayşe Nur" || len([]rune(g.FamilyName)) != store.MaxNameLen || !strings.HasPrefix(g.FamilyName, "Yılmaz") ||
		g.DisplayName != "Ayşe Nur "+g.FamilyName {
		t.Fatalf("yeni kullanıcı: %+v", g)
	}
	// Dolu ad sağlayıcıdaki değişiklikle ezilmez; e-posta her girişte yenilenir.
	g = upsert(t, s, store.ProviderGoogle, "g-name", store.Profile{Email: "yeni@gmail.com", EmailVerified: true,
		GivenName: "Başka", FamilyName: "Ad"})
	if g.GivenName != "Ayşe Nur" || !strings.HasPrefix(g.FamilyName, "Yılmaz") || g.Email != "yeni@gmail.com" {
		t.Fatalf("dolu ad korunmalı, e-posta yenilenmeli: %+v", g)
	}
	// Boş parça doldurulur (yalnızca adı gelmiş hesap sonra soyadıyla gelir).
	h := upsert(t, s, store.ProviderGoogle, "g-part", store.Profile{GivenName: "Can"})
	if h.GivenName != "Can" || h.FamilyName != "" || h.DisplayName != "Can" {
		t.Fatalf("yalnızca ad: %+v", h)
	}
	h = upsert(t, s, store.ProviderGoogle, "g-part", store.Profile{GivenName: "Cem", FamilyName: "Demir"})
	if h.GivenName != "Can" || h.FamilyName != "Demir" || h.DisplayName != "Can Demir" {
		t.Fatalf("boş soyadı dolmalı, ad korunmalı: %+v", h)
	}
	// Parçalar yoksa tam ad ayrılır (Google'ın yalnızca name verdiği hesap).
	n := upsert(t, s, store.ProviderGoogle, "g-full", store.Profile{DisplayName: "Ali Rıza Kaya"})
	if n.GivenName != "Ali Rıza" || n.FamilyName != "Kaya" {
		t.Fatalf("tam ad: %+v", n)
	}
	// Apple adı yalnızca ilk yetkilendirmede verir: sonraki adsız giriş adı silmez.
	a := upsert(t, s, store.ProviderApple, "a-name", store.Profile{GivenName: "Zeynep", FamilyName: "Ak"})
	a = upsert(t, s, store.ProviderApple, "a-name", store.Profile{})
	if a.GivenName != "Zeynep" || a.FamilyName != "Ak" || a.DisplayName != "Zeynep Ak" {
		t.Fatalf("adsız giriş adı korumalı: %+v", a)
	}
	// Eski kayıt (yalnızca tam ad): parçalar türetilir; yeni gelen yalnızca boş parçayı doldurur.
	legacy := upsert(t, s, store.ProviderApple, "a-legacy", store.Profile{DisplayName: "Deniz"})
	if given, family := legacy.NameParts(); given != "Deniz" || family != "" || legacy.FirstName() != "Deniz" {
		t.Fatalf("eski kayıt: %+v", legacy)
	}
	legacy = upsert(t, s, store.ProviderApple, "a-legacy", store.Profile{GivenName: "Başka", FamilyName: "Yıldız"})
	if legacy.GivenName != "Deniz" || legacy.FamilyName != "Yıldız" || legacy.DisplayName != "Deniz Yıldız" {
		t.Fatalf("eski kayıtta boş soyadı dolmalı: %+v", legacy)
	}
}

func testSetUserName(t *testing.T, s store.Store) {
	ctx := context.Background()
	u := upsert(t, s, store.ProviderGoogle, "g-rename", store.Profile{GivenName: "Ayşe", FamilyName: "Yılmaz"})
	if p := state(t, s, u.ID).Profile; p.UserName != "Ayşe" {
		t.Fatalf("selamlama adı Google'daki ad olmalı: %q", p.UserName)
	}
	// Eski istemcinin yazdığı selamlama adı; ad değişince silinir, selamlama adı izler.
	custom := "Ayşecik"
	apply(t, s, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{UserName: &custom}})
	if p := state(t, s, u.ID).Profile; p.UserName != "Ayşecik" {
		t.Fatalf("yazılmış selamlama adı: %q", p.UserName)
	}
	renamed, err := s.SetUserName(ctx, u.ID, "  Mehmet  ", " Tursucu ", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if renamed.GivenName != "Mehmet" || renamed.FamilyName != "Tursucu" || renamed.DisplayName != "Mehmet Tursucu" || !renamed.NameSetByUser {
		t.Fatalf("yeni ad: %+v", renamed)
	}
	if p := state(t, s, u.ID).Profile; p.UserName != "Mehmet" {
		t.Fatalf("selamlama yeni adı izlemeli: %q", p.UserName)
	}
	// Sonraki Google girişi kullanıcının adını değiştirmez; soyadını silse de doldurmaz.
	if _, err := s.SetUserName(ctx, u.ID, "Mehmet", "", t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	again := upsert(t, s, store.ProviderGoogle, "g-rename", store.Profile{GivenName: "Ayşe", FamilyName: "Yılmaz"})
	if again.GivenName != "Mehmet" || again.FamilyName != "" || again.DisplayName != "Mehmet" {
		t.Fatalf("girişler kullanıcının adını ezmemeli: %+v", again)
	}
	// Yalnızca soyadı.
	if only, err := s.SetUserName(ctx, u.ID, "", "Tursucu", t0); err != nil || only.DisplayName != "Tursucu" || only.FirstName() != "" {
		t.Fatalf("yalnızca soyadı: %+v %v", only, err)
	}
	if _, err := s.SetUserName(ctx, store.NewID(), "Yok", "", t0); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan kullanıcı: %v", err)
	}
}

func testSetUserEmail(t *testing.T, s store.Store) {
	ctx := context.Background()
	// E-posta kullanıcısı: adres giriş kimliğidir.
	e := upsert(t, s, store.ProviderEmail, "eski@ornek.com", store.Profile{Email: "eski@ornek.com", EmailVerified: true})
	other := upsert(t, s, store.ProviderEmail, "dolu@ornek.com", store.Profile{Email: "dolu@ornek.com", EmailVerified: true})
	if _, err := s.SetUserEmail(ctx, e.ID, "dolu@ornek.com", t0); !errors.Is(err, store.ErrTaken) {
		t.Fatalf("başka e-posta hesabının adresi: %v", err)
	}
	if read, _ := s.GetUser(ctx, e.ID); read.ProviderSub != "eski@ornek.com" || read.Email != "eski@ornek.com" {
		t.Fatalf("reddedilen değişiklik yazılmamalı: %+v", read)
	}
	changed, err := s.SetUserEmail(ctx, e.ID, "yeni@ornek.com", t0)
	if err != nil || changed.ProviderSub != "yeni@ornek.com" || changed.Email != "yeni@ornek.com" || !changed.EmailVerified {
		t.Fatalf("e-posta kullanıcısı: %+v %v", changed, err)
	}
	// Yeni adresle giriş aynı kullanıcıyı bulur; eski adres yeni hesap açar.
	if again := upsert(t, s, store.ProviderEmail, "yeni@ornek.com", store.Profile{Email: "yeni@ornek.com", EmailVerified: true}); again.ID != e.ID {
		t.Fatal("yeni adresle giriş aynı hesap olmalı")
	}
	if fresh := upsert(t, s, store.ProviderEmail, "eski@ornek.com", store.Profile{Email: "eski@ornek.com", EmailVerified: true}); fresh.ID == e.ID || fresh.ID == other.ID {
		t.Fatal("eski adres artık başka (yeni) hesap olmalı")
	}
	// Apple kullanıcısı: yalnızca iletişim adresi; aynı adres başka hesapta olabilir, giriş ezmez.
	a := upsert(t, s, store.ProviderApple, "a-mail", store.Profile{Email: "x@privaterelay.appleid.com", EmailVerified: true})
	contact, err := s.SetUserEmail(ctx, a.ID, "dolu@ornek.com", t0)
	if err != nil || contact.Email != "dolu@ornek.com" || !contact.EmailVerified || !contact.EmailSetByUser || contact.ProviderSub != "a-mail" {
		t.Fatalf("iletişim adresi: %+v %v", contact, err)
	}
	if again := upsert(t, s, store.ProviderApple, "a-mail", store.Profile{Email: "x@privaterelay.appleid.com", EmailVerified: true}); again.Email != "dolu@ornek.com" {
		t.Fatalf("giriş kullanıcının seçtiği adresi ezmemeli: %+v", again)
	}
	if _, err := s.SetUserEmail(ctx, store.NewID(), "kimse@ornek.com", t0); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("olmayan kullanıcı: %v", err)
	}
}

func testPhotos(t *testing.T, s store.Store) {
	ctx := context.Background()
	a := mustUser(t, s, "photo-a")
	b := mustUser(t, s, "photo-b")
	if _, err := s.Photo(ctx, a.ID, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("fotoğraf yokken: %v", err)
	}
	google := store.Photo{UserID: a.ID, Data: []byte("google-jpeg"), ContentType: "image/jpeg", Source: store.PhotoSourceGoogle,
		SourceKey: store.PhotoSourceKey("https://lh3.googleusercontent.com/a/x=s96-c"), UpdatedAt: t0}
	if ok, err := s.PutPhoto(ctx, google); !ok || err != nil {
		t.Fatalf("ilk Google fotoğrafı: %v %v", ok, err)
	}
	got, err := s.Photo(ctx, a.ID, true)
	if err != nil || !bytes.Equal(got.Data, google.Data) || got.Version != store.PhotoVersion(google.Data) ||
		got.Source != store.PhotoSourceGoogle || got.SourceKey != google.SourceKey || !got.HasImage() {
		t.Fatalf("okunan: %+v %v", got, err)
	}
	if meta, _ := s.Photo(ctx, a.ID, false); meta.Data != nil || meta.Version != got.Version {
		t.Fatalf("resimsiz okuma baytları getirmemeli: %+v", meta)
	}
	// Google fotoğrafı yenilenir.
	google.Data = []byte("google-jpeg-2")
	if ok, err := s.PutPhoto(ctx, google); !ok || err != nil {
		t.Fatalf("Google yenileme: %v %v", ok, err)
	}
	// Kullanıcının yüklediği fotoğraf Google'ın fotoğrafını ezer; sonra Google yazamaz.
	mine := store.Photo{UserID: a.ID, Data: []byte("benim-jpeg"), ContentType: "image/jpeg", Source: store.PhotoSourceUser, UpdatedAt: t0}
	if ok, err := s.PutPhoto(ctx, mine); !ok || err != nil {
		t.Fatalf("kullanıcı fotoğrafı: %v %v", ok, err)
	}
	if ok, err := s.PutPhoto(ctx, google); ok || err != nil {
		t.Fatalf("kullanıcının seçimi ezilmemeli: %v %v", ok, err)
	}
	if got, _ := s.Photo(ctx, a.ID, true); !bytes.Equal(got.Data, mine.Data) || got.Source != store.PhotoSourceUser {
		t.Fatalf("kullanıcı fotoğrafı kalmalı: %+v", got)
	}
	// B, A'nın fotoğrafını göremez ve silemez.
	if _, err := s.Photo(ctx, b.ID, true); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("B'nin fotoğrafı yok: %v", err)
	}
	if err := s.RemovePhoto(ctx, b.ID, t0); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Photo(ctx, a.ID, true); !got.HasImage() {
		t.Fatal("B'nin kaldırması A'yı etkilememeli")
	}
	// B fotoğrafını kaldırdı (hiç yoktu): karar saklanır, Google yazamaz.
	if ok, _ := s.PutPhoto(ctx, store.Photo{UserID: b.ID, Data: []byte("g"), Source: store.PhotoSourceGoogle, UpdatedAt: t0}); ok {
		t.Fatal("kaldırılan fotoğrafın yerine Google yazılmamalı")
	}
	if got, err := s.Photo(ctx, b.ID, true); err != nil || got.HasImage() || got.Source != store.PhotoSourceUser || got.Data != nil {
		t.Fatalf("kaldırma kararı: %+v %v", got, err)
	}
	// A kaldırır: resim gider, karar kalır.
	if err := s.RemovePhoto(ctx, a.ID, t0); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Photo(ctx, a.ID, true); got.HasImage() || len(got.Data) != 0 {
		t.Fatalf("kaldırılan resim: %+v", got)
	}
	// Hesap silinince fotoğraf da gider.
	if _, err := s.PutPhoto(ctx, mine); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUserData(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Photo(ctx, a.ID, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("hesap silinince fotoğraf silinmeli: %v", err)
	}
	if _, err := s.Photo(ctx, b.ID, false); err != nil {
		t.Fatalf("B'nin kaydı kalmalı: %v", err)
	}
}
