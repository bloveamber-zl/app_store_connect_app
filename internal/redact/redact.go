package redact

import (
	"regexp"
	"strings"
)

var (
	privateKeyBlockRE = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)
	ascPrivateKeyRE   = regexp.MustCompile(`(?s)ASC_PRIVATE_KEY=(?:"[^"]*"|'[^']*'|[^\s]+)`)
	bearerRE          = regexp.MustCompile(`(?i)Authorization:\s*Bearer\s+[A-Za-z0-9._~+/=-]+`)
	jwtRE             = regexp.MustCompile(`eyJ[A-Za-z0-9_-]*\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)
)

func Secrets(input string) string {
	out := privateKeyBlockRE.ReplaceAllString(input, "[PRIVATE_KEY_REDACTED]")
	out = ascPrivateKeyRE.ReplaceAllString(out, `ASC_PRIVATE_KEY="[REDACTED]"`)
	out = bearerRE.ReplaceAllString(out, "Authorization: Bearer [REDACTED]")
	out = jwtRE.ReplaceAllString(out, "[JWT_REDACTED]")
	return out
}

func MaskID(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) <= 4 {
		return "****"
	}
	return "******" + trimmed[len(trimmed)-4:]
}
