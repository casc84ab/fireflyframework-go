package webhookscore

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// computeHMACHex is a small helper used by tests and the pipeline to
// compute hex-encoded HMAC-SHA256 signatures.
func computeHMACHex(key, msg []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(msg)
	return hex.EncodeToString(mac.Sum(nil))
}
