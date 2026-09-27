package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/i18n"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/store/memstore"
)

// E-postanın dili: giriş kodunda isteğin Accept-Language'i (ilk tr, fr ya da
// en; yoksa en); e-posta değişikliğinde profildeki dil, yoksa Accept-Language.
func TestEmailLanguage(t *testing.T) {
	f, m, now := emailFixture(t)
	ctx := context.Background()
	for addr, c := range map[string]struct {
		locale string
		want   i18n.Lang
	}{
		"fr@ornek.com": {"fr-CA", i18n.FRCA},
		"tr@ornek.com": {"tr-TR", i18n.TR},
		"en@ornek.com": {"", i18n.EN},
	} {
		if err := f.svc.StartEmail(ctx, addr, c.locale); err != nil {
			t.Fatal(err)
		}
		if got := m.lang(addr); got != c.want {
			t.Errorf("%s: %q, beklenen %q", addr, got, c.want)
		}
	}

	// E-posta değişikliği: profildeki dil isteğin dilinden önce gelir.
	st := f.svc.Store.(*memstore.Store)
	user := func(sub, locale string) store.ID {
		t.Helper()
		u, err := st.UpsertUser(ctx, store.ProviderApple, sub, store.Profile{}, *now)
		if err != nil {
			t.Fatal(err)
		}
		if locale != "" {
			if _, _, err := st.ApplyFinanceChanges(ctx, u.ID, store.FinanceChanges{Profile: &store.FinanceProfilePatch{Locale: &locale}}, *now); err != nil {
				t.Fatal(err)
			}
		}
		return u.ID
	}
	for _, c := range []struct {
		profile, request, addr string
		want                   i18n.Lang
	}{
		{"tr-TR", "en-US", "a@ornek.com", i18n.TR},
		{"fr-CA", "", "b@ornek.com", i18n.FRCA},
		{"", "fr-FR", "c@ornek.com", i18n.FR},
		{"", "", "d@ornek.com", i18n.EN},
	} {
		id := user("dil-"+c.addr, c.profile)
		if err := f.svc.StartEmailChange(ctx, id, c.addr, c.request); err != nil {
			t.Fatal(err)
		}
		if got := m.lang(c.addr); got != c.want {
			t.Errorf("değişiklik %s (profil %q, istek %q): %q, beklenen %q", c.addr, c.profile, c.request, got, c.want)
		}
	}
}

// Uçlar dili Accept-Language başlığından okur.
func TestHandlerEmailLanguageFromHeader(t *testing.T) {
	f, m, _ := emailFixture(t)
	h := &Handler{Service: f.svc}
	post := func(fn http.HandlerFunc, addr, header string, ctx context.Context) int {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"`+addr+`"}`)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		if header != "" {
			req.Header.Set("Accept-Language", header)
		}
		rec := httptest.NewRecorder()
		fn(rec, req)
		return rec.Code
	}
	ctx := context.Background()
	if code := post(h.EmailStart, "baslik@ornek.com", "de-DE, tr-TR;q=0.8, en;q=0.5", ctx); code != http.StatusNoContent || m.lang("baslik@ornek.com") != i18n.TR {
		t.Fatalf("giriş: %d %q", code, m.lang("baslik@ornek.com"))
	}
	if code := post(h.EmailStart, "baslıksız@ornek.com", "", ctx); code != http.StatusBadRequest {
		t.Fatalf("geçersiz adres: %d", code)
	}
	if code := post(h.EmailStart, "bos@ornek.com", "", ctx); code != http.StatusNoContent || m.lang("bos@ornek.com") != i18n.EN {
		t.Fatalf("başlıksız: %d %q", code, m.lang("bos@ornek.com"))
	}
	u, err := f.svc.Store.UpsertUser(ctx, store.ProviderApple, "baslik", store.Profile{}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	authed := httpx.WithPrincipal(ctx, httpx.Principal{UserID: u.ID})
	if code := post(h.EmailChangeStart, "yeni-baslik@ornek.com", "fr-CA,fr;q=0.9", authed); code != http.StatusNoContent || m.lang("yeni-baslik@ornek.com") != i18n.FRCA {
		t.Fatalf("değişiklik: %d %q", code, m.lang("yeni-baslik@ornek.com"))
	}
}
