package envfile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asc-ipa-uploader/internal/envfile"
)

const sampleEnv = `ASC_APP_ID="6759231657"
ASC_KEY_ID="A5XXXX"
ASC_ISSUER_ID="issuer-1"
ASC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----
abc
-----END PRIVATE KEY-----"
HTTP_PROXY="http://127.0.0.1:8888"
`

func TestParseManagedAndUnknownFields(t *testing.T) {
	cfg, err := envfile.Parse(sampleEnv)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.ASCAppID != "6759231657" {
		t.Fatalf("ASCAppID = %q", cfg.ASCAppID)
	}
	if cfg.ASCKeyID != "A5XXXX" {
		t.Fatalf("ASCKeyID = %q", cfg.ASCKeyID)
	}
	if cfg.ASCIssuerID != "issuer-1" {
		t.Fatalf("ASCIssuerID = %q", cfg.ASCIssuerID)
	}
	if !strings.Contains(cfg.ASCPrivateKey, "BEGIN PRIVATE KEY") || !strings.Contains(cfg.ASCPrivateKey, "abc") {
		t.Fatalf("ASCPrivateKey not parsed: %q", cfg.ASCPrivateKey)
	}
	if len(cfg.UnknownLines) != 1 || cfg.UnknownLines[0] != `HTTP_PROXY="http://127.0.0.1:8888"` {
		t.Fatalf("UnknownLines = %#v", cfg.UnknownLines)
	}
}

func TestRenderManagedFieldsAndPreservesUnknownLines(t *testing.T) {
	existing, err := envfile.Parse(sampleEnv)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	rendered := envfile.Render(existing, envfile.Config{
		ASCConfigPath:     "/tmp/project/.asc/config.json",
		ASCKeyID:          "NEWKEY",
		ASCIssuerID:       "issuer-2",
		ASCPrivateKey:     "-----BEGIN PRIVATE KEY-----\nnew\n-----END PRIVATE KEY-----",
		ASCAppID:          "1234567890",
		ASCBypassKeychain: "1",
		ASCDefaultOutput:  "json",
	})

	for _, want := range []string{
		`ASC_CONFIG_PATH="/tmp/project/.asc/config.json"`,
		`ASC_KEY_ID="NEWKEY"`,
		`ASC_ISSUER_ID="issuer-2"`,
		`ASC_APP_ID="1234567890"`,
		`ASC_BYPASS_KEYCHAIN="1"`,
		`ASC_DEFAULT_OUTPUT="json"`,
		`HTTP_PROXY="http://127.0.0.1:8888"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("rendered env missing %q:\n%s", want, rendered)
		}
	}
	if !strings.Contains(rendered, "-----BEGIN PRIVATE KEY-----\nnew\n-----END PRIVATE KEY-----") {
		t.Fatalf("rendered private key missing newlines:\n%s", rendered)
	}
}

func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "env")
	cfg := envfile.Config{
		ASCConfigPath:     "/tmp/project/.asc/config.json",
		ASCKeyID:          "KEY",
		ASCIssuerID:       "ISSUER",
		ASCPrivateKey:     "-----BEGIN PRIVATE KEY-----\nkey\n-----END PRIVATE KEY-----",
		ASCAppID:          "APP",
		ASCBypassKeychain: "1",
		ASCDefaultOutput:  "json",
		UnknownLines:      []string{`ASC_UPLOAD_TIMEOUT="10m"`},
	}
	if err := envfile.Save(path, cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat env: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 600", got)
	}
	got, err := envfile.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.ASCKeyID != cfg.ASCKeyID || got.ASCPrivateKey != cfg.ASCPrivateKey {
		t.Fatalf("round trip mismatch: got %#v want %#v", got, cfg)
	}
}
