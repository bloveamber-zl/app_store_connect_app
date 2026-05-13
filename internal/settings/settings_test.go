package settings_test

import (
	"path/filepath"
	"testing"

	"asc-ipa-uploader/internal/settings"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := settings.NewStore(filepath.Join(dir, ".asc-ipa-uploader", "settings.json"))
	input := settings.Settings{
		WorkspaceRoot:       "/Volumes/bloveAmber/Users/Shared/ipa",
		ASCBinaryPath:       "/Volumes/bloveAmber/Users/Shared/ipa/asc_macos_arm64",
		LastSelectedProject: "clawmate",
		Theme:               "codex-dark",
	}

	if err := store.Save(input); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != input {
		t.Fatalf("settings mismatch: got %#v want %#v", got, input)
	}
}

func TestLoadMissingReturnsEmptySettings(t *testing.T) {
	store := settings.NewStore(filepath.Join(t.TempDir(), ".asc-ipa-uploader", "settings.json"))

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Theme != "codex-dark" {
		t.Fatalf("Theme = %q, want codex-dark", got.Theme)
	}
}
