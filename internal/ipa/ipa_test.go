package ipa_test

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"asc-ipa-uploader/internal/ipa"
	"howett.net/plist"
)

func TestScanProjectFindsIPAsSortedAndIgnoresToolDirs(t *testing.T) {
	root := t.TempDir()
	oldIPA := filepath.Join(root, "build", "old.ipa")
	newIPA := filepath.Join(root, "nested", "new.ipa")
	ignoredIPA := filepath.Join(root, "logs", "ignored.ipa")
	createIPA(t, oldIPA, "com.example.old", "1.0.0", "1")
	createIPA(t, newIPA, "com.example.new", "2.0.0", "2")
	createIPA(t, ignoredIPA, "com.example.ignored", "9.0.0", "9")

	oldTime := time.Now().Add(-2 * time.Hour)
	newTime := time.Now().Add(-1 * time.Hour)
	if err := os.Chtimes(oldIPA, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes old: %v", err)
	}
	if err := os.Chtimes(newIPA, newTime, newTime); err != nil {
		t.Fatalf("chtimes new: %v", err)
	}

	got, err := ipa.ScanProject(root)
	if err != nil {
		t.Fatalf("ScanProject() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %#v", len(got), got)
	}
	if got[0].FileName != "new.ipa" || got[1].FileName != "old.ipa" {
		t.Fatalf("unexpected order: %#v", got)
	}
	if got[0].BundleID != "com.example.new" || got[0].Version != "2.0.0" || got[0].BuildNumber != "2" {
		t.Fatalf("new IPA info mismatch: %#v", got[0])
	}
	if got[1].RelativePath != filepath.Join("build", "old.ipa") {
		t.Fatalf("old relative path = %q", got[1].RelativePath)
	}
}

func TestParseInfoReadsTopLevelAppPlist(t *testing.T) {
	ipaPath := filepath.Join(t.TempDir(), "demo.ipa")
	createIPA(t, ipaPath, "com.example.demo", "1.2.3", "42")

	bundleID, version, build, err := ipa.ParseInfo(ipaPath)
	if err != nil {
		t.Fatalf("ParseInfo() error = %v", err)
	}
	if bundleID != "com.example.demo" || version != "1.2.3" || build != "42" {
		t.Fatalf("got %q %q %q", bundleID, version, build)
	}
}

func TestValidateForUploadRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.ipa")
	link := filepath.Join(dir, "link.ipa")
	createIPA(t, target, "com.example.demo", "1.2.3", "42")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := ipa.ValidateForUpload(link); err == nil {
		t.Fatal("expected symlink to be rejected")
	}
}

func createIPA(t *testing.T, path, bundleID, version, build string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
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
		t.Fatalf("create plist entry: %v", err)
	}
	data, err := plist.Marshal(map[string]any{
		"CFBundleIdentifier":                       bundleID,
		"CFBundleShortVersionString":               version,
		"CFBundleVersion":                          build,
		"MinimumOSVersion":                         "17.0",
		"CFBundleSupportedPlatforms":               []string{"iPhoneOS"},
		"DTPlatformName":                           "iphoneos",
		"UIDeviceFamily":                           []int{1},
		"CFBundleExecutable":                       "Demo",
		"CFBundlePackageType":                      "APPL",
		"CFBundleDevelopmentRegion":                "en",
		"CFBundleInfoDictionaryVersion":            "6.0",
		"CFBundleName":                             "Demo",
		"CFBundleDisplayName":                      "Demo",
		"CFBundleSignature":                        "????",
		"LSRequiresIPhoneOS":                       true,
		"UIApplicationSceneManifest":               map[string]any{},
		"UIApplicationSupportsIndirectInputEvents": true,
	}, plist.XMLFormat)
	if err != nil {
		t.Fatalf("marshal plist: %v", err)
	}
	if _, err := entry.Write(data); err != nil {
		t.Fatalf("write plist: %v", err)
	}
}
