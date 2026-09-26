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
)

// ErrInvalidToken kimlik token'ı doğrulanamadı. Nedeni istemciye söylenmez.
var ErrInvalidToken = errors.New("auth: geçersiz kimlik token'ı")

// Kabul edilen saat kayması.
const clockLeeway = 60 * time.Second

// IdentityClaims doğrulanmış kimlik bilgileri.
type IdentityClaims struct {
	Subject       string
	Email         string
	EmailVerified bool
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
	return identity(claims)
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
	return IdentityClaims{Subject: sub, Email: email, EmailVerified: verified}, nil
}
