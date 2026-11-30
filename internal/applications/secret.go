package applications

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// GenerateSecret creates a high-entropy opaque secret and its hashed form.
// The plaintext is returned once for display; only the hash is persisted.
func GenerateSecret() (plaintext, prefix, hash string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	plaintext = "sp_" + hex.EncodeToString(b)
	prefix = plaintext[:len("sp_")+8]
	sum := sha256.Sum256([]byte(plaintext))
	hash = hex.EncodeToString(sum[:])
	return plaintext, prefix, hash
}

// HashSecret hashes a presented secret for constant-time comparison.
func HashSecret(plaintext string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plaintext)))
	return hex.EncodeToString(sum[:])
}