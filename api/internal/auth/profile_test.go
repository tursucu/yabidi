package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Ad, profil fotoğrafı ve e-posta değişikliği (docs/decisions/auth-and-notifications.md §1).

// fakePhotos Google resmini indirir gibi yapar; istenen adresleri tutar.
type fakePhotos struct {
	mu   sync.Mutex
	data []byte
	err  error
	urls []string
}

func (f *fakePhotos) Fetch(_ context.Context, url string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.urls = append(f.urls, url)
	return f.data, f.err
}

func (f *fakePhotos) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.urls)
}

func testJPEG(t *testing.T, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const googlePic = "https://lh3.googleusercontent.com/a/ACg8ocJ_ayse=s96-c"

func namedGoogleClaims() map[string]any {
	c := googleClaims()
	c["name"], c["given_name"], c["family_name"], c["picture"] = "Ayşe Yılmaz", "Ayşe", "Yılmaz", googlePic
	return c
}

func TestGoogleClaimsParsed(t *testing.T) {
	f := newFixture(t)
	id, err := f.svc.Google.Verify(context.Background(), f.google.sign(t, "google-1", namedGoogleClaims()))
	if err != nil {
		t.Fatal(err)
	}
	if id.Name != "Ayşe Yılmaz" || id.GivenName != "Ayşe" || id.FamilyName != "Yılmaz" || id.Picture != googlePic {
		t.Fatalf("iddialar: %+v", id)
	}
	// Resim yalnızca Google'ın resim sunucusundan; başka adres ve biçimsiz iddia yok sayılır, giriş sürer.
	for _, pic := range []any{"http://lh3.googleusercontent.com/a/x", "https://evil.example/ayse.jpg",
		"https://lh3.googleusercontent.com.evil.example/a", 42, strings.Repeat("x", 3000)} {
		c := namedGoogleClaims()
		c["picture"] = pic
		id, err := f.svc.Google.Verify(context.Background(), f.google.sign(t, "google-1", c))
		if err != nil || id.Picture != "" || id.GivenName != "Ayşe" {
			t.Errorf("%v: %+v %v", pic, id, err)
		}
	}
	// Apple ad ve resim iddiası taşımaz; taşısa da kullanılmaz.
	ac := appleClaims("n")
	ac["given_name"], ac["picture"] = "Sahte", googlePic
	aid, err := f.svc.Apple.Verify(context.Background(), f.apple.sign(t, "apple-1", ac), "n")
	if err != nil || aid.GivenName != "" || aid.Picture != "" {
		t.Fatalf("Apple: %+v %v", aid, err)
	}
}

func TestGoogleSignInStoresNameAndPhoto(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	fp := &fakePhotos{data: testJPEG(t, color.RGBA{200, 30, 30, 255})}
	f.svc.Photos = fp
	signIn := func(c map[string]any) store.User {
		t.Helper()
		resp, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", c)}, Meta{})
		if err != nil {
			t.Fatal(err)
		}
		id, _ := store.ParseID(resp.User.ID)
		u, err := f.svc.Store.GetUser(ctx, id)
		if err != nil || resp.User.DisplayName != u.DisplayName {
			t.Fatalf("yanıttaki ad kayıttakiyle aynı olmalı: %+v %+v %v", resp.User, u, err)
		}
		return u
	}
	u := signIn(namedGoogleClaims())
	if u.GivenName != "Ayşe" || u.FamilyName != "Yılmaz" || u.DisplayName != "Ayşe Yılmaz" {
		t.Fatalf("ad: %+v", u)
	}
	p, err := f.svc.Store.Photo(ctx, u.ID, true)
	if err != nil || !p.HasImage() || p.Source != store.PhotoSourceGoogle || p.ContentType != "image/jpeg" ||
		p.SourceKey != store.PhotoSourceKey(googlePic) || fp.calls() != 1 {
		t.Fatalf("Google fotoğrafı: %+v %v (%d indirme)", p, err, fp.calls())
	}
	if img, err := jpeg.Decode(bytes.NewReader(p.Data)); err != nil || img.Bounds().Dx() != 96 {
		t.Fatalf("saklanan resim yeniden kodlanmış JPEG olmalı: %v", err)
	}
	// Aynı resim adresi: yeniden indirilmez.
	signIn(namedGoogleClaims())
	if fp.calls() != 1 {
		t.Fatalf("aynı adres yeniden indirilmemeli: %d", fp.calls())
	}
	// Google'da resim değişti: her girişte yenilenir.
	const newPic = "https://lh3.googleusercontent.com/a/ACg8ocJ_yeni=s96-c"
	fp.data = testJPEG(t, color.RGBA{30, 30, 200, 255})
	c := namedGoogleClaims()
	c["picture"] = newPic
	signIn(c)
	if q, _ := f.svc.Store.Photo(ctx, u.ID, false); fp.calls() != 2 || q.Version == p.Version {
		t.Fatalf("değişen resim yenilenmeli: %+v (%d indirme)", q, fp.calls())
	}
	// Adı Google'da değişse de dolu ad ezilmez.
	c = namedGoogleClaims()
	c["given_name"], c["family_name"], c["picture"] = "Başka", "Ad", newPic
	if again := signIn(c); again.GivenName != "Ayşe" || again.FamilyName != "Yılmaz" || fp.calls() != 2 {
		t.Fatalf("dolu ad korunmalı, aynı resim indirilmemeli: %+v (%d indirme)", again, fp.calls())
	}
	// Kullanıcı kendi fotoğrafını seçti: Google'ın resmi indirilmez.
	mine := store.Photo{UserID: u.ID, Data: []byte("benim"), Source: store.PhotoSourceUser, UpdatedAt: testNow}
	if _, err := f.svc.Store.PutPhoto(ctx, mine); err != nil {
		t.Fatal(err)
	}
	c = namedGoogleClaims()
	c["picture"] = "https://lh3.googleusercontent.com/a/ACg8ocJ_ucuncu=s96-c"
	signIn(c)
	if q, _ := f.svc.Store.Photo(ctx, u.ID, true); fp.calls() != 2 || string(q.Data) != "benim" {
		t.Fatalf("kullanıcının fotoğrafı korunmalı: %d indirme, %q", fp.calls(), q.Data)
	}
}

func TestGooglePhotoFailureNeverBreaksSignIn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for name, fp := range map[string]*fakePhotos{
		"indirme hatası": {err: errors.New("zaman aşımı")},
		"resim değil":    {data: []byte("<html>hata</html>")},
	} {
		f.svc.Photos = fp
		c := namedGoogleClaims()
		c["sub"] = "sub-" + name
		resp, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", c)}, Meta{})
		if err != nil || resp.AccessToken == "" || resp.User.DisplayName != "Ayşe Yılmaz" {
			t.Fatalf("%s: giriş sürmeli: %v", name, err)
		}
		id, _ := store.ParseID(resp.User.ID)
		if _, err := f.svc.Store.Photo(ctx, id, false); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("%s: fotoğraf yazılmamalı: %v", name, err)
		}
	}
	// Fotoğraf indirici yoksa (ya da resim iddiası yoksa) hiç denenmez.
	f.svc.Photos = nil
	if _, err := f.svc.SignInGoogle(ctx, GoogleRequest{IDToken: f.google.sign(t, "google-1", namedGoogleClaims())}, Meta{}); err != nil {
		t.Fatal(err)
	}
}

func TestAppleNameOnlyOnFirstAuthorization(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first := AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("a1")), RawNonce: "a1"}
	first.FullName = &struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
	}{" Ayşe ", "Yılmaz"}
	resp, err := f.svc.SignInApple(ctx, first, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	id, _ := store.ParseID(resp.User.ID)
	u, _ := f.svc.Store.GetUser(ctx, id)
	if u.GivenName != "Ayşe" || u.FamilyName != "Yılmaz" || u.DisplayName != "Ayşe Yılmaz" {
		t.Fatalf("ilk yetkilendirmedeki ad: %+v", u)
	}
	// Sonraki girişlerde Apple ad vermez; ad silinmez. Resim hiç yoktur.
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("a2")), RawNonce: "a2"}, Meta{}); err != nil {
		t.Fatal(err)
	}
	if u, _ := f.svc.Store.GetUser(ctx, id); u.DisplayName != "Ayşe Yılmaz" {
		t.Fatalf("ad korunmalı: %+v", u)
	}
	if _, err := f.svc.Store.Photo(ctx, id, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Apple fotoğraf vermez: %v", err)
	}
}

func TestEmailChange(t *testing.T) {
	f, m, now := emailFixture(t)
	ctx := context.Background()
	login := func(addr string) store.User {
		t.Helper()
		u, err := f.svc.Store.UpsertUser(ctx, store.ProviderEmail, addr, store.Profile{Email: addr, EmailVerified: true}, *now)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	e := login("eski@ornek.com")
	other := login("dolu@ornek.com")

	if err := f.svc.StartEmailChange(ctx, e.ID, " Yeni@Ornek.com ", ""); err != nil {
		t.Fatal(err)
	}
	code := m.changeCode("yeni@ornek.com")
	if len(code) != 6 || m.code("yeni@ornek.com") != "" {
		t.Fatalf("değişiklik kodu ayrı e-postayla gitmeli: %v %v", m.changes, m.codes)
	}
	// Kod kullanıcıya bağlıdır: başka hesap aynı kodla adresi alamaz.
	if _, err := f.svc.VerifyEmailChange(ctx, other.ID, "yeni@ornek.com", code); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("başka kullanıcının kodu: %v", err)
	}
	// Giriş kodu yerine geçmez.
	if _, err := f.svc.VerifyEmail(ctx, "yeni@ornek.com", code, Meta{}); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("değişiklik kodu girişte geçmemeli: %v", err)
	}
	u, err := f.svc.VerifyEmailChange(ctx, e.ID, "yeni@ornek.com", code)
	if err != nil || u.Email != "yeni@ornek.com" || u.ProviderSub != "yeni@ornek.com" || !u.EmailVerified {
		t.Fatalf("değişiklik: %+v %v", u, err)
	}
	// Kod tek kullanımlık; yeni adres artık girişte aynı hesabı bulur.
	if _, err := f.svc.VerifyEmailChange(ctx, e.ID, "yeni@ornek.com", code); !errors.Is(err, otp.ErrCodeInvalid) {
		t.Fatalf("kullanılmış kod: %v", err)
	}
	*now = now.Add(2 * time.Minute)
	if err := f.svc.StartEmail(ctx, "yeni@ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	resp, err := f.svc.VerifyEmail(ctx, "yeni@ornek.com", m.code("yeni@ornek.com"), Meta{})
	if err != nil || resp.User.ID != e.ID.Hex() {
		t.Fatalf("yeni adresle giriş aynı hesap olmalı: %+v %v", resp.User, err)
	}
	// Aynı adres: kod gönderilmez.
	if err := f.svc.StartEmailChange(ctx, e.ID, "yeni@ornek.com", ""); !errors.Is(err, ErrEmailUnchanged) {
		t.Fatalf("aynı adres: %v", err)
	}
	// Başka e-posta hesabının adresi: kod gider (varlık sızmaz), doğrulamada 409.
	if err := f.svc.StartEmailChange(ctx, e.ID, "dolu@ornek.com", ""); err != nil {
		t.Fatalf("başvuruda hesap varlığı söylenmemeli: %v", err)
	}
	if _, err := f.svc.VerifyEmailChange(ctx, e.ID, "dolu@ornek.com", m.changeCode("dolu@ornek.com")); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("alınmış adres: %v", err)
	}
	if u, _ := f.svc.Store.GetUser(ctx, e.ID); u.Email != "yeni@ornek.com" {
		t.Fatalf("reddedilen değişiklik yazılmamalı: %+v", u)
	}
	// Apple kullanıcısı: yalnızca iletişim adresi değişir, giriş değişmez.
	resp, err = f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("c")), RawNonce: "c"}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	aid, _ := store.ParseID(resp.User.ID)
	if err := f.svc.StartEmailChange(ctx, aid, "dolu@ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(2 * time.Minute) // aynı adrese yeni kod için bekleme süresi
	a, err := f.svc.VerifyEmailChange(ctx, aid, "dolu@ornek.com", m.changeCode("dolu@ornek.com"))
	if err != nil || a.Email != "dolu@ornek.com" || !a.EmailSetByUser || a.ProviderSub != "001234.apple-user" {
		t.Fatalf("Apple iletişim adresi: %+v %v", a, err)
	}
	if _, err := f.svc.SignInApple(ctx, AppleRequest{IdentityToken: f.apple.sign(t, "apple-1", appleClaims("d")), RawNonce: "d"}, Meta{}); err != nil {
		t.Fatal(err)
	}
	if a, _ := f.svc.Store.GetUser(ctx, aid); a.Email != "dolu@ornek.com" {
		t.Fatalf("Apple girişi seçilen adresi ezmemeli: %+v", a)
	}
	// Geçersiz adres, sağlayıcı yok.
	if err := f.svc.StartEmailChange(ctx, e.ID, "bozuk", ""); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("geçersiz adres: %v", err)
	}
	f.svc.Mailer = nil
	if err := f.svc.StartEmailChange(ctx, e.ID, "baska@ornek.com", ""); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("sağlayıcı yok: %v", err)
	}
	// Test sunucusu (OTP_TEST_CODE): e-posta gitmez, sabit kod geçer.
	f.svc.Codes.TestCode = "246810"
	if err := f.svc.StartEmailChange(ctx, e.ID, "test@ornek.com", ""); err != nil {
		t.Fatal(err)
	}
	if u, err := f.svc.VerifyEmailChange(ctx, e.ID, "test@ornek.com", "246810"); err != nil || u.Email != "test@ornek.com" {
		t.Fatalf("test kodu: %+v %v", u, err)
	}
}

func TestEmailChangeHandlers(t *testing.T) {
	f, m, now := emailFixture(t)
	h := &Handler{Service: f.svc}
	ctx := context.Background()
	u, _ := f.svc.Store.UpsertUser(ctx, store.ProviderEmail, "ben@ornek.com", store.Profile{Email: "ben@ornek.com", EmailVerified: true}, *now)
	if _, err := f.svc.Store.UpsertUser(ctx, store.ProviderEmail, "dolu@ornek.com", store.Profile{Email: "dolu@ornek.com", EmailVerified: true}, *now); err != nil {
		t.Fatal(err)
	}
	do := func(fn http.HandlerFunc, userID store.ID, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		if !userID.IsZero() {
			req = req.WithContext(httpx.WithPrincipal(req.Context(), httpx.Principal{UserID: userID}))
		}
		rec := httptest.NewRecorder()
		fn(rec, req)
		return rec
	}
	errCode := func(rec *httptest.ResponseRecorder) string {
		var b struct {
			Error struct{ Code string } `json:"error"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &b)
		return b.Error.Code
	}
	if rec := do(h.EmailChangeStart, store.ID{}, `{"email":"yeni@ornek.com"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("oturumsuz: %d", rec.Code)
	}
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"ben@ornek.com"}`); rec.Code != http.StatusBadRequest || errCode(rec) != "email_unchanged" {
		t.Fatalf("aynı adres: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"bozuk"}`); errCode(rec) != "invalid_email" {
		t.Fatalf("geçersiz adres: %s", rec.Body)
	}
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"dolu@ornek.com"}`); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("başvuru: %d %s", rec.Code, rec.Body)
	}
	// Bekleme süresi: 429 + Retry-After.
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"dolu@ornek.com"}`); rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("bekleme süresi: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.EmailChangeVerify, u.ID, `{"email":"dolu@ornek.com","code":"000000"}`); errCode(rec) != "code_invalid" &&
		m.changeCode("dolu@ornek.com") != "000000" {
		t.Fatalf("yanlış kod: %s", rec.Body)
	}
	rec := do(h.EmailChangeVerify, u.ID, `{"email":"dolu@ornek.com","code":"`+m.changeCode("dolu@ornek.com")+`"}`)
	if rec.Code != http.StatusConflict || errCode(rec) != "email_taken" {
		t.Fatalf("alınmış adres: %d %s", rec.Code, rec.Body)
	}
	*now = now.Add(2 * time.Minute)
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"Yeni@Ornek.com"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("yeni başvuru: %d %s", rec.Code, rec.Body)
	}
	rec = do(h.EmailChangeVerify, u.ID, `{"email":"yeni@ornek.com","code":"`+m.changeCode("yeni@ornek.com")+`"}`)
	var out EmailChangeResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Email != "yeni@ornek.com" || !out.EmailVerified {
		t.Fatalf("doğrulama: %d %s", rec.Code, rec.Body)
	}
	// Silinmiş hesabın süresi dolmamış token'ı: 401.
	if err := f.svc.Store.(interface {
		DeleteUserData(context.Context, store.ID) error
	}).DeleteUserData(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if rec := do(h.EmailChangeStart, u.ID, `{"email":"son@ornek.com"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("silinmiş hesap: %d %s", rec.Code, rec.Body)
	}
}
