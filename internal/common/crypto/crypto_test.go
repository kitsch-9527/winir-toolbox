package crypto

import (
	"bytes"
	"testing"
)

var testKey = []byte("0123456789abcdef0123456789abcdef") // 32 bytes, test only

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	plaintext := []byte("hello, this is a secret config file content")

	ciphertext, err := EncryptWithKey(plaintext, testKey)
	if err != nil {
		t.Fatalf("EncryptWithKey failed: %v", err)
	}

	if bytes.Equal(ciphertext, plaintext) {
		t.Error("ciphertext equals plaintext -- no encryption occurred")
	}

	decrypted, err := DecryptWithKey(ciphertext, testKey)
	if err != nil {
		t.Fatalf("DecryptWithKey failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypted text = %q, want %q", string(decrypted), string(plaintext))
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	plaintext := []byte("data encrypted with original key")
	ciphertext, err := EncryptWithKey(plaintext, testKey)
	if err != nil {
		t.Fatalf("EncryptWithKey failed: %v", err)
	}

	wrongKey := []byte("abcdef0123456789abcdef0123456789")
	if _, err := DecryptWithKey(ciphertext, wrongKey); err == nil {
		t.Error("expected error with a wrong key, got nil")
	}

	tampered := make([]byte, len(ciphertext))
	copy(tampered, ciphertext)
	if len(tampered) > 0 {
		tampered[len(tampered)-1] ^= 0xFF
	}
	if _, err := DecryptWithKey(tampered, testKey); err == nil {
		t.Error("expected error when decrypting tampered ciphertext, got nil")
	}
}

func TestEncryptEmptyData(t *testing.T) {
	ciphertext, err := EncryptWithKey([]byte{}, testKey)
	if err != nil {
		t.Fatalf("EncryptWithKey empty data failed: %v", err)
	}

	decrypted, err := DecryptWithKey(ciphertext, testKey)
	if err != nil {
		t.Fatalf("DecryptWithKey empty ciphertext failed: %v", err)
	}

	if len(decrypted) != 0 {
		t.Errorf("decrypted length = %d, want 0", len(decrypted))
	}
}

func TestDecryptInvalidData(t *testing.T) {
	if _, err := DecryptWithKey([]byte{0x01, 0x02, 0x03}, testKey); err == nil {
		t.Error("expected error for data too short, got nil")
	}
	if _, err := DecryptWithKey(nil, testKey); err == nil {
		t.Error("expected error for nil data, got nil")
	}
}
