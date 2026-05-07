package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// ErrCipherText is returned for malformed ciphertext (too short, wrong
// nonce, tag mismatch, etc.).
var ErrCipherText = errors.New("firefly/utils: invalid ciphertext")

// DeriveKey256 returns a 32-byte AES key derived from passphrase via
// SHA-256. For production use, prefer a real KDF (scrypt/argon2id) —
// this helper exists for parity with the Java/.NET helpers that wrap
// short integration secrets.
func DeriveKey256(passphrase string) []byte {
	sum := sha256.Sum256([]byte(passphrase))
	return sum[:]
}

// EncryptAESGCM encrypts plaintext under a 16/24/32-byte key with a
// random 12-byte nonce. The returned []byte is nonce || ciphertext.
func EncryptAESGCM(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonce, plaintext, nil)
	return append(nonce, ct...), nil
}

// DecryptAESGCM reverses EncryptAESGCM. Returns ErrCipherText for any
// malformed input.
func DecryptAESGCM(key, payload []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(payload) < gcm.NonceSize() {
		return nil, ErrCipherText
	}
	nonce, ct := payload[:gcm.NonceSize()], payload[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCipherText, err)
	}
	return pt, nil
}

// EncodeBase64 encodes b with the URL-safe alphabet (no padding).
func EncodeBase64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// DecodeBase64 decodes a URL-safe base64 string (with or without padding).
func DecodeBase64(s string) ([]byte, error) {
	if pad := len(s) % 4; pad != 0 {
		return base64.RawURLEncoding.DecodeString(s)
	}
	return base64.URLEncoding.DecodeString(s)
}
