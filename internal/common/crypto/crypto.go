// Package crypto provides AES-256-GCM helpers. Keys are supplied by the caller;
// no key is embedded in the binary.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

// nonceSize is the GCM nonce length (12 bytes for GCM).
const nonceSize = 12

// aesEncrypt encrypts plaintext with AES-256-GCM.
// key must be 32 bytes. Returns nonce (12 bytes) + ciphertext.
func aesEncrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	// Seal appends to nonce: nonce + ciphertext + auth tag.
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// aesDecrypt decrypts data in the nonce (12 bytes) + ciphertext format.
// key must be 32 bytes.
func aesDecrypt(data, key []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("ciphertext is empty")
	}
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short: %d bytes, need at least %d", len(data), nonceSize)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	return plaintext, nil
}

// EncryptWithKey encrypts plaintext with an explicit 32-byte AES-256 key.
func EncryptWithKey(plaintext, key []byte) ([]byte, error) {
	return aesEncrypt(plaintext, key)
}

// DecryptWithKey decrypts data with an explicit 32-byte AES-256 key.
func DecryptWithKey(data, key []byte) ([]byte, error) {
	return aesDecrypt(data, key)
}
