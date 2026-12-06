package fs

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
)

// FileHash computes the hash of a file. Supported algos: md5, sha1, sha256.
// Returns empty string when algo is "none" or empty.
func FileHash(path, algo string) (string, error) {
	switch algo {
	case "", "none":
		return "", nil
	case "md5", "sha1", "sha256":
		// ok
	default:
		return "", fmt.Errorf("unsupported hash algorithm: %s", algo)
	}

	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var h hash.Hash
	switch algo {
	case "md5":
		h = md5.New()
	case "sha1":
		h = sha1.New()
	case "sha256":
		h = sha256.New()
	}

	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
