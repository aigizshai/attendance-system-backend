package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// NormalizeAndHashFingerprint – дополнительная нормализация, если нужно
func NormalizeAndHashFingerprint(raw string) string {
	hash := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(hash[:])
}
