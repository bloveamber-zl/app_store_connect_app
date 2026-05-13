package envfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ASCConfigPath      string
	ASCKeyID           string
	ASCIssuerID        string
	ASCPrivateKey      string
	ASCAppID           string
	ASCBypassKeychain  string
	ASCDefaultOutput   string
	UnknownLines       []string
	ParseWarning       string
	OriginalHadContent bool
}

func Parse(data string) (Config, error) {
	var cfg Config
	cfg.OriginalHadContent = strings.TrimSpace(data) != ""

	entries, err := parseEntries(data)
	if err != nil {
		return Config{}, err
	}
	for _, entry := range entries {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			cfg.UnknownLines = append(cfg.UnknownLines, entry)
			continue
		}
		key = strings.TrimSpace(key)
		value = unquote(strings.TrimSpace(value))
		switch key {
		case "ASC_CONFIG_PATH":
			cfg.ASCConfigPath = value
		case "ASC_KEY_ID":
			cfg.ASCKeyID = value
		case "ASC_ISSUER_ID":
			cfg.ASCIssuerID = value
		case "ASC_PRIVATE_KEY":
			cfg.ASCPrivateKey = value
		case "ASC_APP_ID":
			cfg.ASCAppID = value
		case "ASC_BYPASS_KEYCHAIN":
			cfg.ASCBypassKeychain = value
		case "ASC_DEFAULT_OUTPUT":
			cfg.ASCDefaultOutput = value
		default:
			cfg.UnknownLines = append(cfg.UnknownLines, entry)
		}
	}
	return cfg, nil
}

func Render(existing Config, managed Config) string {
	unknown := existing.UnknownLines
	if len(managed.UnknownLines) > 0 {
		unknown = managed.UnknownLines
	}

	lines := []string{
		renderLine("ASC_CONFIG_PATH", managed.ASCConfigPath),
		renderLine("ASC_KEY_ID", managed.ASCKeyID),
		renderLine("ASC_ISSUER_ID", managed.ASCIssuerID),
		renderLine("ASC_PRIVATE_KEY", managed.ASCPrivateKey),
		renderLine("ASC_APP_ID", managed.ASCAppID),
		renderLine("ASC_BYPASS_KEYCHAIN", defaultString(managed.ASCBypassKeychain, "1")),
		renderLine("ASC_DEFAULT_OUTPUT", defaultString(managed.ASCDefaultOutput, "json")),
	}
	lines = append(lines, unknown...)
	return strings.Join(lines, "\n") + "\n"
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return Parse(string(data))
}

func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	rendered := Render(Config{UnknownLines: cfg.UnknownLines}, cfg)
	return os.WriteFile(path, []byte(rendered), 0o600)
}

func parseEntries(data string) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
	var entries []string
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !hasUnclosedQuote(line) {
			entries = append(entries, line)
			continue
		}
		var b strings.Builder
		b.WriteString(line)
		closed := false
		for i++; i < len(lines); i++ {
			b.WriteByte('\n')
			b.WriteString(lines[i])
			if !hasUnclosedQuote(b.String()) {
				closed = true
				break
			}
		}
		if !closed {
			return nil, fmt.Errorf("unterminated quoted value")
		}
		entries = append(entries, b.String())
	}
	return entries, nil
}

func hasUnclosedQuote(value string) bool {
	var quote rune
	escaped := false
	for _, r := range value {
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		if quote == 0 && (r == '"' || r == '\'') {
			quote = r
			continue
		}
		if quote != 0 && r == quote {
			quote = 0
		}
	}
	return quote != 0
}

func unquote(value string) string {
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func renderLine(key, value string) string {
	return key + "=" + quote(value)
}

func quote(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
