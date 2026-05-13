package ipa

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"howett.net/plist"
)

type Info struct {
	Path         string `json:"path"`
	RelativePath string `json:"relativePath"`
	FileName     string `json:"fileName"`
	BundleID     string `json:"bundleId"`
	Version      string `json:"version"`
	BuildNumber  string `json:"buildNumber"`
	SizeBytes    int64  `json:"sizeBytes"`
	ModifiedAt   string `json:"modifiedAt"`
	ParseError   string `json:"parseError,omitempty"`
	IsSymlink    bool   `json:"isSymlink"`
}

var ignoredDirs = map[string]struct{}{
	".asc":          {},
	".asc-uploader": {},
	"logs":          {},
	".git":          {},
	"node_modules":  {},
	"Pods":          {},
	"DerivedData":   {},
}

func ScanProject(root string) ([]Info, error) {
	var out []Info
	err := filepath.WalkDir(root, func(current string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if _, ignored := ignoredDirs[entry.Name()]; ignored && current != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".ipa") {
			return nil
		}

		info, scanErr := statInfo(root, current)
		if scanErr != nil {
			return scanErr
		}
		bundleID, version, build, parseErr := ParseInfo(current)
		info.BundleID = bundleID
		info.Version = version
		info.BuildNumber = build
		if parseErr != nil {
			info.ParseError = parseErr.Error()
		}
		out = append(out, info)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].ModifiedAt > out[j].ModifiedAt
	})
	return out, nil
}

func ParseInfo(ipaPath string) (bundleID, version, buildNumber string, err error) {
	reader, err := zip.OpenReader(ipaPath)
	if err != nil {
		return "", "", "", fmt.Errorf("open IPA: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.FileInfo().IsDir() || !isTopLevelAppInfoPlist(file.Name) {
			continue
		}
		return readInfoPlist(file)
	}
	return "", "", "", fmt.Errorf("missing Info.plist in IPA")
}

func ValidateForUpload(ipaPath string) error {
	info, err := os.Lstat(ipaPath)
	if err != nil {
		return fmt.Errorf("failed to stat IPA: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to read symlink %q", ipaPath)
	}
	if info.IsDir() {
		return fmt.Errorf("IPA path is a directory")
	}
	return nil
}

func statInfo(root, current string) (Info, error) {
	lstat, err := os.Lstat(current)
	if err != nil {
		return Info{}, err
	}
	relative, err := filepath.Rel(root, current)
	if err != nil {
		relative = current
	}
	return Info{
		Path:         current,
		RelativePath: relative,
		FileName:     filepath.Base(current),
		SizeBytes:    lstat.Size(),
		ModifiedAt:   lstat.ModTime().UTC().Format(time.RFC3339),
		IsSymlink:    lstat.Mode()&os.ModeSymlink != 0,
	}, nil
}

func isTopLevelAppInfoPlist(name string) bool {
	cleaned := path.Clean(name)
	if !strings.HasPrefix(cleaned, "Payload/") || !strings.HasSuffix(cleaned, "/Info.plist") {
		return false
	}
	dir := path.Dir(cleaned)
	if !strings.HasSuffix(dir, ".app") {
		return false
	}
	return path.Dir(dir) == "Payload"
}

func readInfoPlist(file *zip.File) (bundleID, version, buildNumber string, err error) {
	reader, err := file.Open()
	if err != nil {
		return "", "", "", fmt.Errorf("open Info.plist: %w", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", "", "", fmt.Errorf("read Info.plist: %w", err)
	}
	var payload map[string]any
	decoder := plist.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&payload); err != nil {
		return "", "", "", fmt.Errorf("decode Info.plist: %w", err)
	}
	return coerce(payload["CFBundleIdentifier"]), coerce(payload["CFBundleShortVersionString"]), coerce(payload["CFBundleVersion"]), nil
}

func coerce(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case []byte:
		return strings.TrimSpace(string(v))
	case fmt.Stringer:
		return strings.TrimSpace(v.String())
	default:
		if v == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint(v))
	}
}
