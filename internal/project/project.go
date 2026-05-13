package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"asc-ipa-uploader/internal/envfile"
	"asc-ipa-uploader/internal/permissions"
	"asc-ipa-uploader/internal/redact"
)

type Status string

const (
	StatusUnconfigured Status = "unconfigured"
	StatusConfigError  Status = "config_error"
	StatusUntested     Status = "untested"
	StatusAuthPassed   Status = "auth_passed"
)

type Project struct {
	Name              string             `json:"name"`
	Path              string             `json:"path"`
	Status            Status             `json:"status"`
	AppIDMasked       string             `json:"appIdMasked,omitempty"`
	KeyIDMasked       string             `json:"keyIdMasked,omitempty"`
	PermissionSummary permissions.Result `json:"permissionSummary"`
	ConfigError       string             `json:"configError,omitempty"`
}

func ScanWorkspace(root string) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	projects := make([]Project, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(root, entry.Name())
		projects = append(projects, inspect(entry.Name(), path))
	}
	sort.SliceStable(projects, func(i, j int) bool {
		return strings.ToLower(projects[i].Name) < strings.ToLower(projects[j].Name)
	})
	return projects, nil
}

func CreateOrUpdate(root, name string, cfg envfile.Config) (Project, error) {
	projectPath := filepath.Join(root, name)
	ascDir := filepath.Join(projectPath, ".asc")
	for _, dir := range []string{
		projectPath,
		ascDir,
		filepath.Join(projectPath, ".asc-uploader"),
		filepath.Join(projectPath, "logs"),
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return Project{}, err
		}
	}

	configPath := filepath.Join(ascDir, "config.json")
	if err := ensureConfig(configPath); err != nil {
		return Project{}, err
	}

	envPath := filepath.Join(projectPath, "env")
	existing := envfile.Config{}
	if current, err := envfile.Load(envPath); err == nil {
		existing = current
	} else if !os.IsNotExist(err) {
		return Project{}, err
	}
	cfg.ASCConfigPath = configPath
	if strings.TrimSpace(cfg.ASCBypassKeychain) == "" {
		cfg.ASCBypassKeychain = "1"
	}
	if strings.TrimSpace(cfg.ASCDefaultOutput) == "" {
		cfg.ASCDefaultOutput = "json"
	}
	rendered := envfile.Render(existing, cfg)
	if err := os.WriteFile(envPath, []byte(rendered), 0o600); err != nil {
		return Project{}, err
	}
	_ = permissions.FixProject(projectPath)
	return inspect(name, projectPath), nil
}

func inspect(name, path string) Project {
	item := Project{
		Name:              name,
		Path:              path,
		Status:            StatusUnconfigured,
		PermissionSummary: permissions.CheckProject(path),
	}
	envPath := filepath.Join(path, "env")
	cfg, err := envfile.Load(envPath)
	if err != nil {
		if os.IsNotExist(err) {
			return item
		}
		item.Status = StatusConfigError
		item.ConfigError = err.Error()
		return item
	}
	item.Status = StatusUntested
	item.AppIDMasked = redact.MaskID(cfg.ASCAppID)
	item.KeyIDMasked = redact.MaskID(cfg.ASCKeyID)
	return item
}

func ensureConfig(path string) error {
	if _, err := os.Stat(path); err == nil {
		return os.Chmod(path, 0o600)
	} else if !os.IsNotExist(err) {
		return err
	}
	data, err := json.MarshalIndent(map[string]any{}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}
