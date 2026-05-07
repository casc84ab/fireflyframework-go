package web

import (
	"regexp"
	"strings"
)

// piiPatterns are the canonical PII regexes scrubbed before logs leave
// a service. Order matters — most specific first.
var piiPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"email", regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)},
	{"iban", regexp.MustCompile(`\b[A-Z]{2}[0-9]{2}[A-Z0-9]{10,30}\b`)},
	{"card", regexp.MustCompile(`\b(?:\d[ -]*?){12,19}\b`)},
	{"phone", regexp.MustCompile(`\+[1-9][0-9]{6,14}\b`)},
}

// MaskPII replaces PII fragments in s with redaction placeholders of the
// form [REDACTED:<kind>]. Use this when emitting structured logs that
// might contain user-supplied free-form text.
func MaskPII(s string) string {
	out := s
	for _, p := range piiPatterns {
		out = p.re.ReplaceAllString(out, "[REDACTED:"+p.name+"]")
	}
	return out
}

// MaskMap returns a shallow copy of m with all string-valued entries
// run through [MaskPII] and keys matching one of the well-known
// sensitive names (password, token, secret, authorization, cookie)
// fully replaced.
func MaskMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		if isSensitiveKey(k) {
			out[k] = "[REDACTED]"
			continue
		}
		switch vv := v.(type) {
		case string:
			out[k] = MaskPII(vv)
		case map[string]any:
			out[k] = MaskMap(vv)
		default:
			out[k] = v
		}
	}
	return out
}

func isSensitiveKey(k string) bool {
	lk := strings.ToLower(k)
	for _, needle := range []string{"password", "secret", "token", "authorization", "cookie", "api_key", "apikey", "private_key"} {
		if strings.Contains(lk, needle) {
			return true
		}
	}
	return false
}
