package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultDirName  = ".asc-ipa-uploader"
	defaultFileName = "settings.json"
	defaultTheme    = "codex-dark"
)

type Settings struct {
	WorkspaceRoot       string `json:"workspaceRoot"`
	ASCBinaryPath       string `json:"ascBinaryPath"`
	LastSelectedProject string `json:"lastSelectedProject,omitempty"`
	Theme               string `json:"theme"`
}

type Store struct {
	path string
}

func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, defaultDirName, defaultFileName), nil
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Load() (Settings, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return normalize(Settings{}), nil
		}
		return Settings{}, err
	}

	var out Settings
	if err := json.Unmarshal(data, &out); err != nil {
		return Settings{}, err
	}
	return normalize(out), nil
}

func (s *Store) Save(next Settings) error {
	next = normalize(next)
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(s.path, data, 0o600)
}

func normalize(in Settings) Settings {
	in.WorkspaceRoot = strings.TrimSpace(in.WorkspaceRoot)
	in.ASCBinaryPath = strings.TrimSpace(in.ASCBinaryPath)
	in.LastSelectedProject = strings.TrimSpace(in.LastSelectedProject)
	in.Theme = strings.TrimSpace(in.Theme)
	if in.Theme == "" {
		in.Theme = defaultTheme
	}
	return in
}
