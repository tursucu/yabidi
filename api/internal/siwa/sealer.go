package siwa

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/tursucu/yabidi/api/internal/store"
)

// Sealer yenileme token'larını saklamadan önce şifreler: AES-256-GCM, anahtar
// TOKEN_ENCRYPTION_KEY (32 bayt). Ek veri (AAD) kullanıcı kimliğidir: şifreli
// token başka kullanıcının kaydına taşınırsa açılmaz. Biçim "v1." +
// base64url(nonce || şifreli metin); önek, anahtar değişimi için sürümdür.
type Sealer struct{ aead cipher.AEAD }

const sealedPrefix = "v1."

// ErrOpen token açılamadı: anahtar değişmiş ya da kayıt bozulmuş.
var ErrOpen = errors.New("siwa: şifreli token açılamadı")

// NewSealer 32 baytlık anahtarla kurar.
func NewSealer(key []byte) (*Sealer, error) {
	if len(key) != 32 {
		return nil, errors.New("siwa: şifreleme anahtarı 32 bayt olmalı")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Sealer{aead: aead}, nil
}

func aad(userID store.ID) []byte { return []byte("yabidi/siwa/refresh/v1\x00" + userID.Hex()) }

// Seal token'ı kullanıcıya bağlı olarak şifreler.
func (s *Sealer) Seal(userID store.ID, plaintext string) (string, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := s.aead.Seal(nonce, nonce, []byte(plaintext), aad(userID))
	return sealedPrefix + base64.RawURLEncoding.EncodeToString(out), nil
}

// Open şifreli token'ı açar; açılamazsa ErrOpen.
func (s *Sealer) Open(userID store.ID, sealed string) (string, error) {
	raw, ok := strings.CutPrefix(sealed, sealedPrefix)
	if !ok {
		return "", ErrOpen
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(data) < s.aead.NonceSize()+s.aead.Overhead() {
		return "", ErrOpen
	}
	nonce, ct := data[:s.aead.NonceSize()], data[s.aead.NonceSize():]
	plain, err := s.aead.Open(nil, nonce, ct, aad(userID))
	if err != nil {
		return "", ErrOpen
	}
	return string(plain), nil
}
