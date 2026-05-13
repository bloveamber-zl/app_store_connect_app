package project_test

import (
	"os"
	"path/filepath"
	"testing"

	"asc-ipa-uploader/internal/envfile"
	"asc-ipa-uploader/internal/project"
)

func TestScanWorkspaceClassifiesProjects(t *testing.T) {
	root := t.TempDir()
	writeValidProject(t, root, "configured")
	if err := os.Mkdir(filepath.Join(root, "unconfigured"), 0o755); err != nil {
		t.Fatalf("mkdir unconfigured: %v", err)
	}
	broken := filepath.Join(root, "broken")
	if err := os.Mkdir(broken, 0o755); err != nil {
		t.Fatalf("mkdir broken: %v", err)
	}
	if err := os.WriteFile(filepath.Join(broken, "env"), []byte(`ASC_PRIVATE_KEY="unterminated`), 0o600); err != nil {
		t.Fatalf("write broken env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "asc_macos_arm64"), []byte("binary"), 0o755); err != nil {
		t.Fatalf("write binary: %v", err)
	}

	got, err := project.ScanWorkspace(root)
	if err != nil {
		t.Fatalf("ScanWorkspace() error = %v", err)
	}
	statuses := map[string]project.Status{}
	for _, item := range got {
		statuses[item.Name] = item.Status
	}
	if len(statuses) != 3 {
		t.Fatalf("projects = %#v", got)
	}
	if statuses["configured"] != project.StatusUntested {
		t.Fatalf("configured status = %q", statuses["configured"])
	}
	if statuses["unconfigured"] != project.StatusUnconfigured {
		t.Fatalf("unconfigured status = %q", statuses["unconfigured"])
	}
	if statuses["broken"] != project.StatusConfigError {
		t.Fatalf("broken status = %q", statuses["broken"])
	}
}

func TestCreateOrUpdateWritesProjectFiles(t *testing.T) {
	root := t.TempDir()
	got, err := project.CreateOrUpdate(root, "clawmate", envfile.Config{
		ASCKeyID:        "KEY12345",
		ASCIssuerID:     "ISSUER",
		ASCPrivateKey:   "-----BEGIN PRIVATE KEY-----\nkey\n-----END PRIVATE KEY-----",
		ASCAppID:        "6759231657",
		ASCDefaultOutput: "json",
	})
	if err != nil {
		t.Fatalf("CreateOrUpdate() error = %v", err)
	}
	if got.Status != project.StatusUntested {
		t.Fatalf("Status = %q", got.Status)
	}
	projectPath := filepath.Join(root, "clawmate")
	for _, path := range []string{
		filepath.Join(projectPath, "env"),
		filepath.Join(projectPath, ".asc", "config.json"),
		filepath.Join(projectPath, ".asc-uploader"),
		filepath.Join(projectPath, "logs"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s: %v", path, err)
		}
	}
	cfg, err := envfile.Load(filepath.Join(projectPath, "env"))
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if cfg.ASCConfigPath != filepath.Join(projectPath, ".asc", "config.json") {
		t.Fatalf("ASCConfigPath = %q", cfg.ASCConfigPath)
	}
	if cfg.ASCBypassKeychain != "1" {
		t.Fatalf("ASCBypassKeychain = %q", cfg.ASCBypassKeychain)
	}
}

func writeValidProject(t *testing.T, root, name string) {
	t.Helper()
	projectPath := filepath.Join(root, name)
	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		t.Fatalf("mkdir project: %v", err)
	}
	env := `ASC_APP_ID="6759231657"
ASC_KEY_ID="A5XXXX"
ASC_ISSUER_ID="issuer-1"
ASC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----
abc
-----END PRIVATE KEY-----"
`
	if err := os.WriteFile(filepath.Join(projectPath, "env"), []byte(env), 0o600); err != nil {
		t.Fatalf("write env: %v", err)
	}
}
