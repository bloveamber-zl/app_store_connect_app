package permissions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	StatusSafe    = "safe"
	StatusWide    = "wide"
	StatusMissing = "missing"
	StatusUnknown = "unknown"
)

type Item struct {
	Path   string `json:"path"`
	Mode   string `json:"mode"`
	Wanted string `json:"wanted"`
	Issue  string `json:"issue,omitempty"`
}

type Result struct {
	Status string `json:"status"`
	Items  []Item `json:"items"`
	Error  string `json:"error,omitempty"`
}

func CheckProject(root string) Result {
	checks := map[string]os.FileMode{
		root:                        0o700,
		filepath.Join(root, ".asc"): 0o700,
		filepath.Join(root, "env"):  0o600,
		filepath.Join(root, ".asc", "config.json"): 0o600,
	}
	result := Result{Status: StatusSafe}
	for path, wanted := range checks {
		info, err := os.Stat(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				result.Status = StatusMissing
				result.Items = append(result.Items, Item{Path: path, Wanted: modeString(wanted), Issue: "missing"})
				continue
			}
			return Result{Status: StatusUnknown, Error: err.Error()}
		}
		mode := info.Mode().Perm()
		item := Item{Path: path, Mode: modeString(mode), Wanted: modeString(wanted)}
		if mode&0o077 != 0 {
			item.Issue = "group_or_other_access"
			if result.Status == StatusSafe {
				result.Status = StatusWide
			}
		}
		result.Items = append(result.Items, item)
	}
	return result
}

func FixProject(root string) error {
	if err := os.Chmod(root, 0o700); err != nil {
		return err
	}
	ascDir := filepath.Join(root, ".asc")
	if err := os.MkdirAll(ascDir, 0o700); err != nil {
		return err
	}
	for path, mode := range map[string]os.FileMode{
		ascDir:                     0o700,
		filepath.Join(root, "env"): 0o600,
		filepath.Join(root, ".asc", "config.json"): 0o600,
	} {
		if err := chmodIfExists(path, mode); err != nil {
			return err
		}
	}
	return nil
}

func chmodIfExists(path string, mode os.FileMode) error {
	if err := os.Chmod(path, mode); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func modeString(mode os.FileMode) string {
	return fmt.Sprintf("%04o", mode.Perm())
}
