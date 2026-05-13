package permissions_test

import (
	"os"
	"path/filepath"
	"testing"

	"asc-ipa-uploader/internal/permissions"
)

func TestCheckProjectDetectsSafeAndWideModes(t *testing.T) {
	root := t.TempDir()
	envPath := filepath.Join(root, "env")
	ascDir := filepath.Join(root, ".asc")
	configPath := filepath.Join(ascDir, "config.json")
	if err := os.MkdirAll(ascDir, 0o700); err != nil {
		t.Fatalf("mkdir .asc: %v", err)
	}
	if err := os.WriteFile(envPath, []byte("ASC_APP_ID=1\n"), 0o600); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatalf("chmod root: %v", err)
	}

	got := permissions.CheckProject(root)
	if got.Status != permissions.StatusSafe {
		t.Fatalf("Status = %q, want safe: %#v", got.Status, got)
	}

	if err := os.Chmod(envPath, 0o644); err != nil {
		t.Fatalf("chmod env wide: %v", err)
	}
	got = permissions.CheckProject(root)
	if got.Status != permissions.StatusWide {
		t.Fatalf("Status = %q, want wide: %#v", got.Status, got)
	}
}

func TestFixProjectTightensKnownPaths(t *testing.T) {
	root := t.TempDir()
	envPath := filepath.Join(root, "env")
	ascDir := filepath.Join(root, ".asc")
	configPath := filepath.Join(ascDir, "config.json")
	if err := os.MkdirAll(ascDir, 0o755); err != nil {
		t.Fatalf("mkdir .asc: %v", err)
	}
	if err := os.WriteFile(envPath, []byte("ASC_APP_ID=1\n"), 0o644); err != nil {
		t.Fatalf("write env: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if err := permissions.FixProject(root); err != nil {
		t.Fatalf("FixProject() error = %v", err)
	}
	for path, want := range map[string]os.FileMode{
		root:       0o700,
		ascDir:     0o700,
		envPath:    0o600,
		configPath: 0o600,
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Fatalf("%s mode = %o, want %o", path, got, want)
		}
	}
}
