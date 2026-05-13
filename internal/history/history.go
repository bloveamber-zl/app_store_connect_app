package history

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	StatusSuccess  = "success"
	StatusFailed   = "failed"
	StatusCanceled = "canceled"
)

type Record struct {
	ProjectName  string `json:"projectName"`
	AppIDMasked  string `json:"appIdMasked"`
	IPAFileName  string `json:"ipaFileName"`
	IPAVersion   string `json:"ipaVersion"`
	IPABuild     string `json:"ipaBuild"`
	Status       string `json:"status"`
	LogPath      string `json:"logPath"`
	ASCExitCode  int    `json:"ascExitCode"`
	ErrorSummary string `json:"errorSummary"`
}

func Load(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Record{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Record{}, nil
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func Append(path string, record Record) error {
	records, err := Load(path)
	if err != nil {
		return err
	}
	records = append(records, record)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}
