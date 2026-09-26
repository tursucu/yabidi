// Package auth Apple ve Google ile girişi, e-postayla kodlu girişi, kendi
// erişim/yenileme token'larımızı ve geliştirici token'ını yönetir.
//
// Erişim token'ı: HS256 JWT, 15 dakika; sub=kullanıcı kimliği, sid=oturum,
// aud "yabidi-app", iss "api.yabidi.com". Yenileme token'ı: 32 rastgele bayt
// (base64url), 60 gün; veritabanında yalnızca SHA-256 özeti durur. Her
// yenilemede döndürülür; döndürülmüş bir token tekrar gelirse tüm aile iptal
// edilir.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/otp"
	"github.com/tursucu/yabidi/api/internal/sender"
	"github.com/tursucu/yabidi/api/internal/store"
)

// Token iddiaları.
const (
	Issuer   = "api.yabidi.com"
	Audience = "yabidi-app"
)

var (
	// ErrInvalidRefresh yenileme token'ı yok, süresi dolmuş ya da iptal edilmiş.
	ErrInvalidRefresh = errors.New("auth: geçersiz yenileme token'ı")
	// ErrRefreshReused döndürülmüş token tekrar kullanıldı; aile iptal edildi.
	ErrRefreshReused = errors.New("auth: yenileme token'ı tekrar kullanıldı")
	// ErrUnauthorized erişim token'ı geçersiz.
	ErrUnauthorized = errors.New("auth: yetkisiz")
)

// Service giriş ve token işlemleri.
type Service struct {
	Store      store.Identity
	Apple      *AppleVerifier
	Google     *GoogleVerifier
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	// Codes ve Mailer e-postayla kodlu giriş içindir; Mailer nil ise uç 503 döner.
	Codes  *otp.Service
	Mailer sender.Mailer
	// DevToken boş değilse (yalnızca APP_ENV=dev) sabit geliştirici kullanıcısına eşlenir.
	DevToken string
	Now      func() time.Time
	Logger   *slog.Logger

	devMu   sync.Mutex
	devUser store.ID
}

// Meta oturumla saklanan istemci bilgisi.
type Meta struct {
	UserAgent string
}

// UserInfo yanıttaki kullanıcı özeti.
type UserInfo struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName,omitempty"`
	Email       string `json:"email,omitempty"`
	Provider    string `json:"provider"`
}

// TokenResponse giriş ve yenileme yanıtı.
type TokenResponse struct {
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	ExpiresIn    int64    `json:"expiresIn"`
	User         UserInfo `json:"user"`
}

// AppleRequest POST /v1/auth/apple gövdesi.
type AppleRequest struct {
	IdentityToken     string `json:"identityToken"`
	RawNonce          string `json:"rawNonce"`
	AuthorizationCode string `json:"authorizationCode,omitempty"`
	FullName          *struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
	} `json:"fullName,omitempty"`
	Email string `json:"email,omitempty"`
}

// GoogleRequest POST /v1/auth/google gövdesi.
type GoogleRequest struct {
	IDToken string `json:"idToken"`
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// SignInApple Apple kimlik token'ını doğrular, kullanıcıyı bulur/açar ve token verir.
//
// authorizationCode v0'da kullanılmaz. Apple token iptali (hesap silmede
// zorunlu) .p8 anahtarıyla client secret üretmeyi ister; v1 işidir.
func (s *Service) SignInApple(ctx context.Context, req AppleRequest, meta Meta) (TokenResponse, error) {
	if req.IdentityToken == "" || len(req.IdentityToken) > 8192 || req.RawNonce == "" || len(req.RawNonce) > 256 {
		return TokenResponse{}, ErrInvalidToken
	}
	id, err := s.Apple.Verify(ctx, req.IdentityToken, req.RawNonce)
	if err != nil {
		return TokenResponse{}, err
	}
	// emailVerified token'daki email_verified'dır; istemcinin gövdede yolladığı
	// adres (token'da e-posta yokken) doğrulanmamış sayılır.
	profile := store.Profile{Email: id.Email, EmailVerified: id.EmailVerified}
	if profile.Email == "" && validEmail(req.Email) {
		profile.Email, profile.EmailVerified = req.Email, false
	}
	if req.FullName != nil {
		profile.DisplayName = clip(strings.TrimSpace(strings.TrimSpace(req.FullName.GivenName)+" "+strings.TrimSpace(req.FullName.FamilyName)), 100)
	}
	user, err := s.Store.UpsertUser(ctx, store.ProviderApple, id.Subject, profile, s.now())
	if err != nil {
		return TokenResponse{}, err
	}
	return s.issue(ctx, user, store.NewID(), meta)
}

// SignInGoogle Google ID token'ını doğrular, kullanıcıyı bulur/açar ve token verir.
func (s *Service) SignInGoogle(ctx context.Context, req GoogleRequest, meta Meta) (TokenResponse, error) {
	if req.IDToken == "" || len(req.IDToken) > 8192 {
		return TokenResponse{}, ErrInvalidToken
	}
	id, err := s.Google.Verify(ctx, req.IDToken)
	if err != nil {
		return TokenResponse{}, err
	}
	user, err := s.Store.UpsertUser(ctx, store.ProviderGoogle, id.Subject,
		store.Profile{Email: id.Email, EmailVerified: id.EmailVerified}, s.now())
	if err != nil {
		return TokenResponse{}, err
	}
	return s.issue(ctx, user, store.NewID(), meta)
}

// Refresh yenileme token'ını döndürür. Döndürülmüş bir token tekrar gelirse
// aile iptal edilir ve ErrRefreshReused döner.
func (s *Service) Refresh(ctx context.Context, refreshToken string, meta Meta) (TokenResponse, error) {
	if !validRefreshFormat(refreshToken) {
		return TokenResponse{}, ErrInvalidRefresh
	}
	sess, err := s.Store.SessionByTokenHash(ctx, hashToken(refreshToken))
	if errors.Is(err, store.ErrNotFound) {
		return TokenResponse{}, ErrInvalidRefresh
	}
	if err != nil {
		return TokenResponse{}, err
	}
	now := s.now()
	switch {
	case sess.RevokedAt != nil:
		return TokenResponse{}, ErrInvalidRefresh
	case sess.RotatedAt != nil:
		if err := s.Store.RevokeSessionFamily(ctx, sess.UserID, sess.FamilyID, now); err != nil {
			return TokenResponse{}, err
		}
		s.log().Warn("yenileme token'ı tekrar kullanıldı; aile iptal edildi", "userId", sess.UserID.Hex())
		return TokenResponse{}, ErrRefreshReused
	case !now.Before(sess.ExpiresAt):
		return TokenResponse{}, ErrInvalidRefresh
	}
	ok, err := s.Store.MarkSessionRotated(ctx, sess.UserID, sess.ID, now)
	if err != nil {
		return TokenResponse{}, err
	}
	if !ok {
		// Aynı token'la eşzamanlı ikinci yenileme: tekrar kullanım sayılır.
		if err := s.Store.RevokeSessionFamily(ctx, sess.UserID, sess.FamilyID, now); err != nil {
			return TokenResponse{}, err
		}
		return TokenResponse{}, ErrRefreshReused
	}
	user, err := s.Store.GetUser(ctx, sess.UserID)
	if err != nil {
		return TokenResponse{}, err
	}
	return s.issue(ctx, user, sess.FamilyID, meta)
}

// Logout yenileme token'ının ailesini iptal eder. Token bilinmese de hata
// dönmez (bilgi sızdırmamak için).
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if !validRefreshFormat(refreshToken) {
		return nil
	}
	sess, err := s.Store.SessionByTokenHash(ctx, hashToken(refreshToken))
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.Store.RevokeSessionFamily(ctx, sess.UserID, sess.FamilyID, s.now())
}

// Authenticate Bearer token'ı doğrular: önce dev token (yalnızca dev), sonra
// erişim JWT'si ve oturumun iptal edilmemiş olması.
func (s *Service) Authenticate(ctx context.Context, token string) (httpx.Principal, error) {
	if s.DevToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.DevToken)) == 1 {
		id, err := s.devUserID(ctx)
		if err != nil {
			return httpx.Principal{}, err
		}
		return httpx.Principal{UserID: id, Provider: store.ProviderDev}, nil
	}
	claims := &accessClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return s.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(10*time.Second),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil {
		return httpx.Principal{}, ErrUnauthorized
	}
	userID, err := store.ParseID(claims.Subject)
	if err != nil {
		return httpx.Principal{}, ErrUnauthorized
	}
	sid, err := store.ParseID(claims.SessionID)
	if err != nil {
		return httpx.Principal{}, ErrUnauthorized
	}
	active, err := s.Store.SessionActive(ctx, userID, sid, s.now())
	if err != nil {
		return httpx.Principal{}, err
	}
	if !active {
		return httpx.Principal{}, ErrUnauthorized
	}
	return httpx.Principal{UserID: userID, Provider: claims.Provider, SessionID: sid}, nil
}

func (s *Service) devUserID(ctx context.Context) (store.ID, error) {
	s.devMu.Lock()
	defer s.devMu.Unlock()
	if !s.devUser.IsZero() {
		// deleteMyAccount kaydı silmiş olabilir; o zaman yeniden açılır.
		_, err := s.Store.GetUser(ctx, s.devUser)
		if err == nil {
			return s.devUser, nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return store.ID{}, err
		}
	}
	u, err := s.Store.UpsertUser(ctx, store.ProviderDev, "dev-user", store.Profile{DisplayName: "Geliştirici"}, s.now())
	if err != nil {
		return store.ID{}, err
	}
	s.devUser = u.ID
	return u.ID, nil
}

type accessClaims struct {
	SessionID string `json:"sid"`
	Provider  string `json:"prv,omitempty"`
	jwt.RegisteredClaims
}

// issue yeni oturum kaydı açar ve iki token'ı üretir.
func (s *Service) issue(ctx context.Context, user store.User, familyID store.ID, meta Meta) (TokenResponse, error) {
	now := s.now()
	refresh, err := randomToken()
	if err != nil {
		return TokenResponse{}, err
	}
	sess := store.Session{
		ID:        store.NewID(),
		UserID:    user.ID,
		FamilyID:  familyID,
		TokenHash: hashToken(refresh),
		CreatedAt: now,
		ExpiresAt: now.Add(s.RefreshTTL),
		UserAgent: clip(meta.UserAgent, 200),
	}
	if err := s.Store.CreateSession(ctx, sess); err != nil {
		return TokenResponse{}, err
	}
	claims := accessClaims{
		SessionID: sess.ID.Hex(),
		Provider:  user.Provider,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   user.ID.Hex(),
			Audience:  jwt.ClaimStrings{Audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.AccessTTL)),
		},
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Secret)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("erişim token'ı: %w", err)
	}
	return TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(s.AccessTTL / time.Second),
		User:         userInfo(user),
	}, nil
}

func userInfo(u store.User) UserInfo {
	return UserInfo{ID: u.ID.Hex(), DisplayName: u.DisplayName, Email: u.Email, Provider: u.Provider}
}

func (s *Service) log() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func validRefreshFormat(t string) bool {
	if len(t) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(t)
	return err == nil
}

func validEmail(e string) bool {
	return len(e) > 3 && len(e) <= 320 && strings.Count(e, "@") == 1 && !strings.ContainsAny(e, " \t\r\n<>")
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
