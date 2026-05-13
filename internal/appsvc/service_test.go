package appsvc_test

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asc-ipa-uploader/internal/appsvc"
	"asc-ipa-uploader/internal/envfile"
	"asc-ipa-uploader/internal/history"
	"asc-ipa-uploader/internal/settings"
	"howett.net/plist"
)

func TestBootstrapFirstRunWhenSettingsMissing(t *testing.T) {
	svc := newService(t, filepath.Join(t.TempDir(), "settings.json"))

	got, err := svc.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	if !got.FirstRun {
		t.Fatalf("FirstRun = false, want true: %#v", got)
	}
}

func TestSaveSettingsValidatesWorkspaceAndSetsDefaultBinary(t *testing.T) {
	root := t.TempDir()
	svc := newService(t, filepath.Join(t.TempDir(), "settings.json"))

	got, err := svc.SaveSettings(settings.Settings{WorkspaceRoot: root})
	if err != nil {
		t.Fatalf("SaveSettings() error = %v", err)
	}
	if got.ASCBinaryPath != filepath.Join(root, "asc_macos_arm64") {
		t.Fatalf("ASCBinaryPath = %q", got.ASCBinaryPath)
	}

	if _, err := svc.SaveSettings(settings.Settings{WorkspaceRoot: filepath.Join(root, "missing")}); err == nil {
		t.Fatal("expected invalid workspace to fail")
	}
}

func TestSaveSettingsRejectsDirectoryAsASCBinaryPath(t *testing.T) {
	root := t.TempDir()
	svc := newService(t, filepath.Join(t.TempDir(), "settings.json"))

	_, err := svc.SaveSettings(settings.Settings{WorkspaceRoot: root, ASCBinaryPath: root})
	if err == nil || !strings.Contains(err.Error(), "asc 二进制路径必须是可执行文件") {
		t.Fatalf("SaveSettings() error = %v, want executable file validation", err)
	}
}

func TestTestAuthRejectsDirectoryAsASCBinaryPath(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	if err := settings.NewStore(settingsPath).Save(settings.Settings{WorkspaceRoot: root, ASCBinaryPath: root}); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	svc := appsvc.New(appsvc.Options{SettingsStore: settings.NewStore(settingsPath)})

	_, err := svc.TestAuth("demo")
	if err == nil || !strings.Contains(err.Error(), "asc 二进制路径必须是可执行文件") {
		t.Fatalf("TestAuth() error = %v, want executable file validation", err)
	}
}

func TestScanProjectsAndIPAs(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	createIPA(t, filepath.Join(root, "demo", "nested", "demo.ipa"), "com.example.demo", "1.2.3", "42")
	svc := newConfiguredService(t, root)

	projects, err := svc.ScanProjects()
	if err != nil {
		t.Fatalf("ScanProjects() error = %v", err)
	}
	if len(projects) != 1 || projects[0].Name != "demo" {
		t.Fatalf("projects = %#v", projects)
	}
	ipas, err := svc.ScanIPAs("demo")
	if err != nil {
		t.Fatalf("ScanIPAs() error = %v", err)
	}
	if len(ipas) != 1 || ipas[0].Version != "1.2.3" || ipas[0].BuildNumber != "42" {
		t.Fatalf("ipas = %#v", ipas)
	}
}

func TestLoadProjectConfigRedactsPrivateKey(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	svc := newConfiguredService(t, root)

	got, err := svc.LoadProjectConfig("demo")
	if err != nil {
		t.Fatalf("LoadProjectConfig() error = %v", err)
	}
	if got.ASCAppID != "6759231657" || got.ASCKeyID != "KEY12345" || got.ASCIssuerID != "ISSUER" {
		t.Fatalf("config fields mismatch: %#v", got)
	}
	if got.ASCPrivateKey != "" {
		t.Fatalf("ASCPrivateKey = %q, want empty redacted value", got.ASCPrivateKey)
	}
	if !got.HasPrivateKey {
		t.Fatal("HasPrivateKey = false, want true")
	}
}

func TestSaveProjectPreservesExistingPrivateKeyWhenBlank(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	svc := newConfiguredService(t, root)

	if _, err := svc.SaveProject("demo", appsvc.ProjectConfig{
		ASCKeyID:      "NEWKEY",
		ASCIssuerID:   "NEWISSUER",
		ASCAppID:      "6759239999",
		ASCPrivateKey: "",
	}); err != nil {
		t.Fatalf("SaveProject() error = %v", err)
	}
	cfg, err := envfile.Load(filepath.Join(root, "demo", "env"))
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if !strings.Contains(cfg.ASCPrivateKey, "secret") {
		t.Fatalf("private key was not preserved: %q", cfg.ASCPrivateKey)
	}
	if cfg.ASCKeyID != "NEWKEY" || cfg.ASCIssuerID != "NEWISSUER" || cfg.ASCAppID != "6759239999" {
		t.Fatalf("fields not updated: %#v", cfg)
	}
}

func TestValidateUploadRequiresAuthAndBundleMatch(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	ipaPath := filepath.Join(root, "demo", "demo.ipa")
	createIPA(t, ipaPath, "com.example.other", "1.2.3", "42")
	svc := newConfiguredService(t, root)

	if _, err := svc.StartUpload(appsvc.UploadRequest{ProjectName: "demo", IPAPath: ipaPath}); err == nil || !strings.Contains(err.Error(), "认证") {
		t.Fatalf("expected auth gate error, got %v", err)
	}
	if _, err := svc.TestAuth("demo"); err != nil {
		t.Fatalf("TestAuth() error = %v", err)
	}
	if _, err := svc.StartUpload(appsvc.UploadRequest{ProjectName: "demo", IPAPath: ipaPath}); err == nil || !strings.Contains(err.Error(), "Bundle ID") {
		t.Fatalf("expected bundle mismatch, got %v", err)
	}
}

func TestUploadWritesHistoryAndRedactedLog(t *testing.T) {
	root := t.TempDir()
	writeProject(t, root, "demo", "com.example.demo")
	ipaPath := filepath.Join(root, "demo", "demo.ipa")
	createIPA(t, ipaPath, "com.example.demo", "1.2.3", "42")
	svc := newConfiguredService(t, root)
	if _, err := svc.TestAuth("demo"); err != nil {
		t.Fatalf("TestAuth() error = %v", err)
	}

	got, err := svc.StartUpload(appsvc.UploadRequest{ProjectName: "demo", IPAPath: ipaPath})
	if err != nil {
		t.Fatalf("StartUpload() error = %v", err)
	}
	if got.Status != history.StatusSuccess {
		t.Fatalf("Status = %q", got.Status)
	}
	if strings.Contains(got.Log, "secret") {
		t.Fatalf("secret leaked in result log:\n%s", got.Log)
	}
	records, err := svc.LoadHistory("demo")
	if err != nil {
		t.Fatalf("LoadHistory() error = %v", err)
	}
	if len(records) != 1 || records[0].IPAVersion != "1.2.3" || records[0].IPABuild != "42" {
		t.Fatalf("history = %#v", records)
	}
	logData, err := os.ReadFile(records[0].LogPath)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if strings.Contains(string(logData), "secret") {
		t.Fatalf("secret leaked in log file:\n%s", string(logData))
	}
}

func newService(t *testing.T, settingsPath string) *appsvc.Service {
	t.Helper()
	return appsvc.New(appsvc.Options{
		SettingsStore: settings.NewStore(settingsPath),
		Runner:        appsvc.NewASCRunner(fakeASC(t)),
	})
}

func newConfiguredService(t *testing.T, root string) *appsvc.Service {
	t.Helper()
	settingsPath := filepath.Join(t.TempDir(), "settings.json")
	svc := newService(t, settingsPath)
	if _, err := svc.SaveSettings(settings.Settings{
		WorkspaceRoot: root,
		ASCBinaryPath: fakeASC(t),
	}); err != nil {
		t.Fatalf("SaveSettings() error = %v", err)
	}
	return svc
}

func writeProject(t *testing.T, root, name, bundleID string) {
	t.Helper()
	projectPath := filepath.Join(root, name)
	configPath := filepath.Join(projectPath, ".asc", "config.json")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o700); err != nil {
		t.Fatalf("mkdir config: %v", err)
	}
	if err := os.WriteFile(configPath, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	env := envfile.Config{
		ASCConfigPath:     configPath,
		ASCKeyID:          "KEY12345",
		ASCIssuerID:       "ISSUER",
		ASCPrivateKey:     "-----BEGIN PRIVATE KEY-----\nsecret\n-----END PRIVATE KEY-----",
		ASCAppID:          "6759231657",
		ASCBypassKeychain: "1",
		ASCDefaultOutput:  "json",
		UnknownLines:      []string{`EXPECTED_BUNDLE_ID="` + bundleID + `"`},
	}
	if err := envfile.Save(filepath.Join(projectPath, "env"), env); err != nil {
		t.Fatalf("save env: %v", err)
	}
}

func createIPA(t *testing.T, path, bundleID, version, build string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir ipa: %v", err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create ipa: %v", err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	defer writer.Close()
	entry, err := writer.Create("Payload/Demo.app/Info.plist")
	if err != nil {
		t.Fatalf("create plist: %v", err)
	}
	data, err := plist.Marshal(map[string]any{
		"CFBundleIdentifier":         bundleID,
		"CFBundleShortVersionString": version,
		"CFBundleVersion":            build,
	}, plist.XMLFormat)
	if err != nil {
		t.Fatalf("marshal plist: %v", err)
	}
	if _, err := entry.Write(data); err != nil {
		t.Fatalf("write plist: %v", err)
	}
}

func fakeASC(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake_asc.sh")
	script := `#!/usr/bin/env bash
set -euo pipefail
bundle="com.example.demo"
for item in ${UNKNOWN_EXPECTED_BUNDLE_ID:-}; do :; done
if [[ "${1:-}" == "--version" ]]; then echo "asc fake 1.0.0"; exit 0; fi
case "$*" in
  "auth status --validate --output json")
    echo "{\"status\":\"ok\",\"private\":\"${ASC_PRIVATE_KEY}\"}"
    ;;
  apps\ view*)
    echo "{\"data\":{\"id\":\"${ASC_APP_ID}\",\"attributes\":{\"bundleId\":\"${bundle}\",\"name\":\"Demo App\"}}}"
    ;;
  builds\ uploads\ list*)
    echo "{\"data\":[]}"
    ;;
  builds\ upload*)
    echo "uploading ${ASC_PRIVATE_KEY}"
    echo "{\"uploaded\":true}"
    ;;
  *)
    echo "unexpected args: $*" >&2
    exit 9
    ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatalf("write fake asc: %v", err)
	}
	return path
}

var _ = context.Background
