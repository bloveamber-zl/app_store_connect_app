package history_test

import (
	"path/filepath"
	"testing"

	"asc-ipa-uploader/internal/history"
)

func TestAppendAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".asc-uploader", "history.json")
	record := history.Record{
		ProjectName:  "clawmate",
		AppIDMasked:  "******1657",
		IPAFileName:  "clawmate.ipa",
		IPAVersion:   "1.2.3",
		IPABuild:     "26",
		Status:       history.StatusSuccess,
		LogPath:      "/tmp/upload.log",
		ASCExitCode:  0,
		ErrorSummary: "",
	}

	if err := history.Append(path, record); err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	got, err := history.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
	if got[0].ProjectName != record.ProjectName || got[0].Status != record.Status {
		t.Fatalf("record mismatch: got %#v want %#v", got[0], record)
	}
}

func TestLoadMissingReturnsEmpty(t *testing.T) {
	got, err := history.Load(filepath.Join(t.TempDir(), "history.json"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("len = %d, want 0", len(got))
	}
}
