package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tursucu/yabidi/api/internal/photo"
)

// ErrInvalidToken kimlik token'ı doğrulanamadı. Nedeni istemciye söylenmez.
var ErrInvalidToken = errors.New("auth: geçersiz kimlik token'ı")

// Kabul edilen saat kayması.
const clockLeeway = 60 * time.Second

// IdentityClaims doğrulanmış kimlik bilgileri. Ad ve resim yalnızca Google'dan
// gelir (kapsam "openid email profile"): name, given_name, family_name ve
// picture. Picture yalnızca Google'ın resim sunucusundaki https adresidir
// (photo.GooglePictureURL); değilse boş kalır. Apple kimlik token'ı ad ve
// resim taşımaz (Apple adı yalnızca ilk yetkilendirmede istemciye verir).
type IdentityClaims struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
	GivenName     string
	FamilyName    string
	Picture       string
}

// AppleVerifier Sign in with Apple kimlik token'ını doğrular.
type AppleVerifier struct {
	JWKS     *JWKS
	BundleID string
	Now      func() time.Time
}

// AppleIssuer Apple token'larının iss değeri.
const AppleIssuer = "https://appleid.apple.com"

// Verify imzayı (Apple JWKS, RS256), iss, aud (bundle id), exp ve nonce'u
// denetler. nonce iddiası hex(SHA256(rawNonce)) olmalıdır: iOS istemcisi
// isteğe SHA256'lı değeri koyar, bize ham değeri yollar.
func (v *AppleVerifier) Verify(ctx context.Context, raw, rawNonce string) (IdentityClaims, error) {
	if rawNonce == "" {
		return IdentityClaims{}, fmt.Errorf("%w: nonce yok", ErrInvalidToken)
	}
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(raw, claims, keyFunc(ctx, v.JWKS),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(AppleIssuer),
		jwt.WithAudience(v.BundleID),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(clockLeeway),
		jwt.WithTimeFunc(nowFunc(v.Now)),
	)
	if err != nil {
		return IdentityClaims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	nonce, _ := claims["nonce"].(string)
	sum := sha256.Sum256([]byte(rawNonce))
	want := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(strings.ToLower(nonce)), []byte(want)) != 1 {
		return IdentityClaims{}, fmt.Errorf("%w: nonce eşleşmedi", ErrInvalidToken)
	}
	id, err := identity(claims)
	if err != nil {
		return IdentityClaims{}, err
	}
	// Apple ad ve resim iddiası vermez; gelse de kullanılmaz (ad istek gövdesindeki fullName'dir).
	id.Name, id.GivenName, id.FamilyName, id.Picture = "", "", "", ""
	return id, nil
}

// GoogleVerifier Google ID token'ını doğrular.
type GoogleVerifier struct {
	JWKS      *JWKS
	ClientIDs []string
	Now       func() time.Time
}

// Verify imzayı (Google JWKS, RS256), iss, aud (istemci kimliklerinden
// biri), exp ve email_verified'ı denetler.
func (v *GoogleVerifier) Verify(ctx context.Context, raw string) (IdentityClaims, error) {
	// Boş listeyle jwt kütüphanesi aud denetimini atlar; bu yüzden açıkça reddet.
	if len(v.ClientIDs) == 0 {
		return IdentityClaims{}, fmt.Errorf("%w: GOOGLE_CLIENT_IDS boş", ErrInvalidToken)
	}
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(raw, claims, keyFunc(ctx, v.JWKS),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(v.ClientIDs...),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(clockLeeway),
		jwt.WithTimeFunc(nowFunc(v.Now)),
	)
	if err != nil {
		return IdentityClaims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	iss, _ := claims["iss"].(string)
	if iss != "accounts.google.com" && iss != "https://accounts.google.com" {
		return IdentityClaims{}, fmt.Errorf("%w: iss", ErrInvalidToken)
	}
	id, err := identity(claims)
	if err != nil {
		return IdentityClaims{}, err
	}
	if !id.EmailVerified {
		return IdentityClaims{}, fmt.Errorf("%w: e-posta doğrulanmamış", ErrInvalidToken)
	}
	// Resim yalnızca Google'ın resim sunucusundan (https, …googleusercontent.com); başka adres yok sayılır.
	if pic, ok := photo.GooglePictureURL(id.Picture); ok {
		id.Picture = pic
	} else {
		id.Picture = ""
	}
	return id, nil
}

func keyFunc(ctx context.Context, jwks *JWKS) jwt.Keyfunc {
	return func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, errors.New("kid yok")
		}
		return jwks.Key(ctx, kid)
	}
}

func nowFunc(f func() time.Time) func() time.Time {
	if f == nil {
		return time.Now
	}
	return f
}

func identity(claims jwt.MapClaims) (IdentityClaims, error) {
	sub, _ := claims["sub"].(string)
	if sub == "" || len(sub) > 255 {
		return IdentityClaims{}, fmt.Errorf("%w: sub", ErrInvalidToken)
	}
	email, _ := claims["email"].(string)
	verified := false
	switch v := claims["email_verified"].(type) {
	case bool:
		verified = v
	case string:
		verified = v == "true"
	}
	if len(email) > 320 {
		email = ""
	}
	return IdentityClaims{
		Subject: sub, Email: email, EmailVerified: verified,
		Name:       claimText(claims, "name", 200),
		GivenName:  claimText(claims, "given_name", 200),
		FamilyName: claimText(claims, "family_name", 200),
		Picture:    claimText(claims, "picture", 2048),
	}, nil
}

// claimText metin iddiasıdır; yoksa, metin değilse ya da max bayttan uzunsa boş.
// Adların temizlenmesi ve 50 karaktere kısaltılması store.ApplyProfile'dadır.
func claimText(claims jwt.MapClaims, key string, max int) string {
	v, _ := claims[key].(string)
	if len(v) > max {
		return ""
	}
	return v
}
