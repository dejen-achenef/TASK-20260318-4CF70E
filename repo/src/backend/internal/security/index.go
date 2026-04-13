package security

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func BuildSecureIndex(value, pepper string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	sum := sha256.Sum256([]byte(normalized + ":" + pepper))
	return hex.EncodeToString(sum[:])
}
