package redact_test

import (
	"strings"
	"testing"

	"asc-ipa-uploader/internal/redact"
)

func TestRedactSecrets(t *testing.T) {
	input := `ASC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----
abc-secret
-----END PRIVATE KEY-----"
Authorization: Bearer eyJhbGciOiJFUzI1NiJ9.abc.def
token=eyJhbGciOiJFUzI1NiJ9.abc.def`

	got := redact.Secrets(input)
	for _, leaked := range []string{"abc-secret", "Bearer ey", "PRIVATE KEY-----"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("redacted output leaked %q: %s", leaked, got)
		}
	}
	for _, want := range []string{`ASC_PRIVATE_KEY="[REDACTED]"`, "Authorization: Bearer [REDACTED]", "[JWT_REDACTED]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("redacted output missing %q: %s", want, got)
		}
	}
}

func TestMaskID(t *testing.T) {
	cases := map[string]string{
		"6759231657": "******1657",
		"A5XX":       "****",
		"":           "",
	}
	for input, want := range cases {
		if got := redact.MaskID(input); got != want {
			t.Fatalf("MaskID(%q) = %q, want %q", input, got, want)
		}
	}
}
